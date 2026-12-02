package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Alerte de retard des positions automatiques (RG-NOT-09, D-210, D-217,
// D-218, TODO-4.27) : pendant une navigation, le serveur attend chaque
// position à son échéance, l'heure de réception de la dernière position
// (au début, celle du début) plus la fréquence en vigueur ; 10 minutes
// après l'échéance sans position reçue (une position « GPS non disponible »
// ne compte pas), il envoie une seule alerte jusqu'à la position suivante :
// e-mail aux amis cochés « E-mail » (mêmes destinataires que l'e-mail SOS),
// copie au navigateur, et notification push non désactivable aux amis qui
// suivent la navigation. Elle remplace la notification « position en
// retard » de D-84. La fin et la clôture automatique l'arrêtent.

// margeRetard : délai après l'échéance (RG-NOT-09).
const margeRetard = 10 * time.Minute

// alertesDeRetard : tâche de chaque minute.
func (a *app) alertesDeRetard(ctx context.Context) error {
	t := a.maintenant()
	lignes, err := a.b.pool.Query(ctx, `SELECT n.id::text, d.derniere FROM navigations n
		CROSS JOIN LATERAL (SELECT coalesce(max(e.recu_le), n.creee_le) AS derniere FROM evenements e
			WHERE e.navigation_id = n.id AND e.latitude IS NOT NULL AND e.supprime_le IS NULL) d
		WHERE n.fin_enregistree IS NULL AND n.supprimee_le IS NULL AND n.cloture_automatique_le IS NULL
		AND d.derniere + make_interval(mins => n.frequence_minutes + $2) < $1
		AND (n.retard_push_le IS NULL OR n.retard_push_le < d.derniere)`, t, int(margeRetard/time.Minute))
	if err != nil {
		return err
	}
	type retard struct {
		id       string
		derniere time.Time
	}
	retards, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (retard, error) {
		var r retard
		err := l.Scan(&r.id, &r.derniere)
		return r, err
	})
	if err != nil {
		return err
	}
	for _, r := range retards {
		// Marquée d'abord : une seule alerte, même si un envoi échoue (les
		// e-mails sont relancés par leur file, RG-NOT-08).
		if _, err := a.b.pool.Exec(ctx, "UPDATE navigations SET retard_push_le = $2 WHERE id = $1", r.id, t); err != nil {
			return err
		}
		if err := a.alerteDeRetard(ctx, r.id, r.derniere); err != nil {
			log.Printf("navigation %s : alerte de retard : %v", r.id, err)
		}
	}
	return nil
}

// derniereConnue : dernière position connue d'une navigation, pour l'alerte.
type derniereConnue struct {
	lat, lon float64
	heure    time.Time
	choisie  bool // choisie sur la carte (RG-WEB-05, D-212)
}

// derniereDe : dernière position connue de la navigation ; nulle sans
// position.
func (a *app) derniereDe(ctx context.Context, navigation string) (*derniereConnue, error) {
	var p derniereConnue
	err := a.b.pool.QueryRow(ctx, `SELECT latitude, longitude, coalesce(heure_position, heure_acquisition), position_choisie FROM evenements
		WHERE navigation_id = $1 AND latitude IS NOT NULL AND longitude IS NOT NULL AND supprime_le IS NULL
		ORDER BY coalesce(heure_position, heure_acquisition) DESC LIMIT 1`, navigation).Scan(&p.lat, &p.lon, &p.heure, &p.choisie)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// alerteDeRetard : e-mails et notifications push d'une alerte.
func (a *app) alerteDeRetard(ctx context.Context, id string, derniere time.Time) error {
	n, err := a.navigation(ctx, a.b.pool, id)
	if err != nil {
		return err
	}
	a.noterActionServeur(ctx, n.navigateur, "Alerte de retard envoyée") // RG-ADM-12, D-222
	d := donneesSos{decalage: n.decalage, nomNavigation: n.nom}
	if err := a.b.pool.QueryRow(ctx, "SELECT nom, email, langue, coalesce(telephone, '') FROM utilisateurs WHERE id = $1", n.navigateur).
		Scan(&d.navigateur, &d.emailNav, &d.lng, &d.telNav); err != nil {
		return err
	}
	d.chef = chefDeBord(n, d.navigateur)
	if d.bateau, err = lireBateau(a.b.pool.QueryRow(ctx, "SELECT "+colonnesBateau+" FROM bateaux WHERE id = $1", n.bateau)); err != nil {
		return err
	}
	pos, err := a.derniereDe(ctx, id)
	if err != nil {
		return err
	}
	sujet, texte := texteRetard(d, n, derniere, pos, a.cfg.AdressePublique)
	dests, err := a.destinatairesSos(ctx, n.navigateur, &n.id, n.alertees)
	if err != nil {
		return err
	}
	for _, x := range dests {
		a.courriel(x, sujet, texte)
	}
	if d.emailNav != "" {
		liste := strings.Join(dests, ", ")
		if liste == "" {
			liste = enLangue(d.lng, "aucun ami avec e-mail", "no friend with an e-mail address")
		}
		a.courriel(d.emailNav, enLangue(d.lng, "Copie — ", "Copy — ")+sujet,
			enLangue(d.lng, "Copie de l'alerte de retard, envoyée par e-mail à : ", "Copy of the overdue alert, sent by e-mail to: ")+liste+"\n\n"+texte)
	}
	if a.push.actif() {
		h := heureEnvoyee(derniere, n.decalage, false)
		bateau, qui := d.bateau.Nom, d.navigateur
		a.notifier(n.navigateur, &n.id, "retard", func(l string) (string, string) {
			return enLangue(l, "Retard — ", "Overdue — ") + bateau,
				enLangue(l, "Aucune position de "+qui+" depuis "+h+".", "No position from "+qui+" since "+h+".")
		})
	}
	return nil
}

// texteRetard : e-mail de l'alerte de retard, au format adapté de l'e-mail
// SOS (RG-NOT-09) : procédure en tête, bateau, personnes à bord, chef de
// bord, dernière position connue avec son heure et son lien Google Maps,
// lien vers la page de la navigation ; langue du navigateur.
func texteRetard(d donneesSos, n navLigne, derniere time.Time, pos *derniereConnue, adresse string) (string, string) {
	l, b := d.lng, d.bateau
	h := heureEnvoyee(derniere, d.decalage, true)
	sujet := enLangue(l, "Retard — "+b.Nom+" : aucune position de "+d.navigateur+" depuis "+h,
		"Overdue — "+b.Nom+": no position from "+d.navigateur+" since "+h)
	var s strings.Builder
	s.WriteString(procedureSos(l, d.navigateur, d.telNav) + "\n\n")
	s.WriteString(enLangue(l, "ALERTE DE RETARD : aucune position de ", "OVERDUE ALERT: no position from ") + d.navigateur +
		enLangue(l, " reçue depuis ", " received since ") + h + enLangue(l, " (fréquence prévue : ", " (planned frequency: ") +
		libelleFrequenceLangue(l, n.frequence) + ").\n\n")
	ligne := func(fr, en, v string) {
		if strings.TrimSpace(v) != "" {
			s.WriteString(enLangue(l, fr, en) + " : " + v + "\n")
		}
	}
	ligne("Bateau", "Boat", b.Nom)
	ligne("Type", "Type", b.Type)
	ligne("Immatriculation", "Registration", b.Immatriculation)
	ligne("Personnes à bord", "People on board", fmt.Sprint(n.personnes))
	ligne("Chef de bord", "Skipper", d.chef)
	s.WriteString("\n")
	if pos == nil {
		s.WriteString(enLangue(l, "Aucune position connue.\n", "No known position.\n"))
	} else {
		s.WriteString(enLangue(l, "Dernière position connue :\n", "Last known position:\n"))
		s.WriteString(fmt.Sprintf("%.5f, %.5f", pos.lat, pos.lon) + enLangue(l, " (acquise le ", " (acquired on ") +
			heureEnvoyee(pos.heure, d.decalage, true) + ")" + suffixeChoisie(l, pos.choisie) + "\n" + fmt.Sprintf("https://www.google.com/maps?q=%.5f,%.5f", pos.lat, pos.lon) + "\n")
	}
	if adresse != "" {
		s.WriteString("\n" + enLangue(l, "Navigation « ", "Trip “") + d.nomNavigation + enLangue(l, " » : ", "”: ") +
			adresse + "/navigations/" + n.id + "\n")
	}
	s.WriteString("\nNautiLink — " + enLangue(l, "Version bêta", "Beta version") + "\n")
	return sujet, s.String()
}

// libelleFrequenceLangue : fréquence en clair, en français (RG-NAV-05) ou
// en minutes en anglais.
func libelleFrequenceLangue(l string, minutes int) string {
	if l == "en" {
		return fmt.Sprintf("%d min", minutes)
	}
	return libelleFrequence(minutes)
}
