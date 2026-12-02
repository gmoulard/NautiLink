package main

import (
	"net/http"
	"testing"
	"time"
)

// RG-ADM-12, RG-DON-02, D-213 : dernière connexion, dernière activité, hits
// par compte et par jour, actions métier avec leur support.
func TestActiviteDesComptes(t *testing.T) {
	e := nouvelEssai(t)
	ctx := t.Context()

	jeton, bateau, tel := e.marin("marin@exemple.org", "Marin", "Alizé")
	id := e.id(jeton)
	fin := time.Now()
	e.naviguer(jeton, bateau, tel, fin.Add(-time.Hour), &fin)
	// Échec : rien de noté.
	if code, _ := e.appel("PATCH", "/bateaux/"+bateau, jeton, map[string]any{"nom": ""}); code < 400 {
		t.Fatalf("bateau sans nom accepté : %d", code)
	}
	web := e.webConnecte("marin@exemple.org")
	if rec := web.envoyer("POST", "/nautilink/deconnexion", map[string]string{}); rec.Code != http.StatusSeeOther {
		t.Fatalf("déconnexion : %d", rec.Code)
	}

	// Hits : comptés en mémoire, écrits par la tâche de fond, sans détail.
	if n := e.compter("SELECT count(*) FROM hits_jour"); n != 0 {
		t.Fatalf("hits écrits avant la tâche : %d", n)
	}
	if err := e.a.enregistrerHits(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM hits_jour WHERE utilisateur_id = $1", id); n != 1 {
		t.Fatalf("lignes de hits : %d", n)
	}
	if n := e.compter("SELECT nombre FROM hits_jour WHERE utilisateur_id = $1", id); n < 6 {
		t.Fatalf("hits : %d", n)
	}
	if n := e.compter("SELECT count(*) FROM utilisateurs WHERE id = $1 AND derniere_activite IS NOT NULL AND derniere_connexion IS NOT NULL", id); n != 1 {
		t.Fatal("dernière connexion ou dernière activité absente")
	}

	type ligne struct{ action, support string }
	lignes, err := e.a.b.pool.Query(ctx, "SELECT action, support FROM actions_compte WHERE utilisateur_id = $1 ORDER BY id", id)
	if err != nil {
		t.Fatal(err)
	}
	var vues []ligne
	for lignes.Next() {
		var l ligne
		if err := lignes.Scan(&l.action, &l.support); err != nil {
			t.Fatal(err)
		}
		vues = append(vues, l)
	}
	attendues := []ligne{{"Connexion", "android"}, {"Bateau ajouté", "android"}, {"Téléphone associé changé", "android"},
		{"Navigation démarrée", "android"}, {"Navigation terminée", "android"}, {"Connexion", "web"}, {"Déconnexion", "web"}}
	if len(vues) != len(attendues) {
		t.Fatalf("actions : %v", vues)
	}
	for i := range attendues {
		if vues[i] != attendues[i] {
			t.Fatalf("action %d : %v, attendu %v (%v)", i, vues[i], attendues[i], vues)
		}
	}

	// Purge : hits au-delà d'un an, actions au-delà de 30 jours.
	if _, err := e.a.b.pool.Exec(ctx, `INSERT INTO hits_jour VALUES ($1, current_date - 400, 5), ($1, current_date - 300, 7);
		`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := e.a.b.pool.Exec(ctx, `INSERT INTO actions_compte (utilisateur_id, le, action, support)
		VALUES ($1, now() - interval '31 days', 'Ancienne', 'web')`, id); err != nil {
		t.Fatal(err)
	}
	if err := e.a.purgerActivite(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM hits_jour WHERE utilisateur_id = $1", id); n != 2 {
		t.Fatalf("hits après la purge : %d", n)
	}
	if n := e.compter("SELECT count(*) FROM actions_compte WHERE action = 'Ancienne'"); n != 0 {
		t.Fatal("action de plus de 30 jours gardée")
	}
}
