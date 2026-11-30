package main

import (
	"bufio"
	"context"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Consommation du système (TODO-7.4, RG-ADM-10, D-202) : toutes les 5
// minutes, le serveur relève le processeur (part du temps occupé depuis le
// relevé précédent, d'après /proc/stat), la mémoire (part utilisée, d'après
// MemTotal et MemAvailable de /proc/meminfo) et le disque (part occupée du
// système de fichiers du serveur), en %, et les garde 30 jours. Dans le
// conteneur, /proc donne les chiffres de tout le Pi.

const (
	pasMesureSysteme   = 5 * time.Minute
	dureeMesureSysteme = "30 days"
)

type compteursProcesseur struct{ occupe, total uint64 }

// mesureurSysteme : sources des mesures (remplacées dans les essais) et
// compteurs du processeur au relevé précédent.
type mesureurSysteme struct {
	procStat, procMeminfo, cheminDisque string
	disque                              func(chemin string) (float64, error)

	mu        sync.Mutex
	precedent *compteursProcesseur
	dernier   time.Time
}

func nouveauMesureur() *mesureurSysteme {
	return &mesureurSysteme{procStat: "/proc/stat", procMeminfo: "/proc/meminfo", cheminDisque: "/", disque: partDisque}
}

// lireProcesseur : première ligne « cpu » de /proc/stat ; inactif = idle +
// iowait.
func lireProcesseur(chemin string) (compteursProcesseur, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return compteursProcesseur{}, err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		champs := strings.Fields(s.Text())
		if len(champs) < 5 || champs[0] != "cpu" {
			continue
		}
		var c compteursProcesseur
		for i, v := range champs[1:] {
			n, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				return c, fmt.Errorf("%s : %w", chemin, err)
			}
			c.total += n
			if i != 3 && i != 4 { // idle, iowait
				c.occupe += n
			}
		}
		return c, nil
	}
	return compteursProcesseur{}, fmt.Errorf("%s : ligne cpu absente", chemin)
}

// lireMemoire : part de la mémoire utilisée, en %.
func lireMemoire(chemin string) (float64, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	valeurs := map[string]float64{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		champs := strings.Fields(s.Text())
		if len(champs) >= 2 {
			if v, err := strconv.ParseFloat(champs[1], 64); err == nil {
				valeurs[strings.TrimSuffix(champs[0], ":")] = v
			}
		}
	}
	total, dispo := valeurs["MemTotal"], valeurs["MemAvailable"]
	if total <= 0 {
		return 0, fmt.Errorf("%s : MemTotal absent", chemin)
	}
	return 100 * (total - dispo) / total, nil
}

func borne(v float64) float64 { return math.Max(0, math.Min(100, v)) }

// mesurerSysteme : tâche de fond ; un relevé toutes les 5 minutes, mesures de
// plus de 30 jours effacées. Une mesure illisible est laissée vide.
func (a *app) mesurerSysteme(ctx context.Context) error {
	m := a.systeme
	m.mu.Lock()
	defer m.mu.Unlock()
	maintenant := a.maintenant()
	if !m.dernier.IsZero() && maintenant.Sub(m.dernier) < pasMesureSysteme-10*time.Second {
		return nil
	}
	m.dernier = maintenant
	var processeur, memoire, disque *float64
	if c, err := lireProcesseur(m.procStat); err == nil {
		if p := m.precedent; p != nil && c.total > p.total {
			v := borne(100 * float64(c.occupe-p.occupe) / float64(c.total-p.total))
			processeur = &v
		}
		m.precedent = &c
	}
	if v, err := lireMemoire(m.procMeminfo); err == nil {
		v = borne(v)
		memoire = &v
	}
	if v, err := m.disque(m.cheminDisque); err == nil {
		v = borne(v)
		disque = &v
	}
	if _, err := a.b.pool.Exec(ctx, `INSERT INTO mesures_systeme (le, processeur, memoire, disque) VALUES ($1, $2, $3, $4)
		ON CONFLICT (le) DO NOTHING`, maintenant, processeur, memoire, disque); err != nil {
		return err
	}
	_, err := a.b.pool.Exec(ctx, "DELETE FROM mesures_systeme WHERE le < $1::timestamptz - $2::interval", maintenant, dureeMesureSysteme)
	return err
}

// ------------------------------------------------------------------ graphiques

// pointSysteme : moyenne d'une heure.
type pointSysteme struct {
	Heure  time.Time
	Valeur float64
}

// graphiqueSysteme : courbe d'une mesure sur 30 jours, en SVG rendu par le
// serveur (pas de script : politique de sécurité du contenu) ; une bulle
// (title) par heure au survol.
type graphiqueSysteme struct {
	Titre, Actuel string
	Trace         string // points de la polyline
	Zones         []zoneSysteme
	Graduations   []graduation
	Dates         []graduation
}

type zoneSysteme struct {
	X, Largeur float64
	Bulle      string
}

type graduation struct {
	Pos   float64
	Texte string
}

type jourSysteme struct {
	Jour                                 string
	Processeur, Memoire, Disque          string
	ProcesseurMax, MemoireMax, DisqueMax string
}

type historiqueSysteme struct {
	Graphiques []graphiqueSysteme
	Jours      []jourSysteme
	Vide       bool
}

const (
	largeurGraphique = 720.0
	hauteurGraphique = 160.0
	margeGauche      = 44.0
	margeBas         = 22.0
	margeHaut        = 8.0
	margeDroite      = 24.0
)

func pourcent(v *float64) string {
	if v == nil {
		return "—"
	}
	return strconv.Itoa(int(math.Round(*v))) + " %"
}

// graphique : courbe des moyennes horaires sur la fenêtre [debut, fin].
func graphique(titre string, points []pointSysteme, actuel *float64, debut, fin time.Time, zone *time.Location) graphiqueSysteme {
	g := graphiqueSysteme{Titre: titre, Actuel: pourcent(actuel)}
	duree := fin.Sub(debut).Seconds()
	larg := largeurGraphique - margeGauche - margeDroite
	haut := hauteurGraphique - margeBas - margeHaut
	x := func(t time.Time) float64 { return margeGauche + larg*t.Sub(debut).Seconds()/duree }
	y := func(v float64) float64 { return margeHaut + haut - haut*v/100 }
	for _, v := range []float64{0, 50, 100} {
		g.Graduations = append(g.Graduations, graduation{y(v), strconv.Itoa(int(v)) + " %"})
	}
	for j := 0; j <= 30; j += 10 {
		t := debut.Add(time.Duration(j) * 24 * time.Hour)
		g.Dates = append(g.Dates, graduation{x(t), t.In(zone).Format("02/01")})
	}
	var b strings.Builder
	largeurHeure := larg * 3600 / duree
	for i, p := range points {
		if i > 0 {
			b.WriteByte(' ')
		}
		px := x(p.Heure.Add(30 * time.Minute))
		fmt.Fprintf(&b, "%.1f,%.1f", px, y(p.Valeur))
		v := p.Valeur
		g.Zones = append(g.Zones, zoneSysteme{X: px - largeurHeure/2, Largeur: largeurHeure,
			Bulle: p.Heure.In(zone).Format("02/01 15:04") + " : " + pourcent(&v)})
	}
	g.Trace = b.String()
	return g
}

// historique : graphiques du tableau de bord de l'espace administrateur et
// tableau par jour (moyenne et maximum), heures de Paris.
func (a *app) historique(ctx context.Context) (historiqueSysteme, error) {
	var h historiqueSysteme
	zone, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		zone = time.UTC
	}
	fin := a.maintenant()
	debut := fin.Add(-30 * 24 * time.Hour)
	lignes, err := a.b.pool.Query(ctx, `SELECT date_trunc('hour', le), avg(processeur), avg(memoire), avg(disque)
		FROM mesures_systeme WHERE le >= $1 GROUP BY 1 ORDER BY 1`, debut)
	if err != nil {
		return h, err
	}
	series := make([][]pointSysteme, 3)
	for lignes.Next() {
		var t time.Time
		v := make([]*float64, 3)
		if err := lignes.Scan(&t, &v[0], &v[1], &v[2]); err != nil {
			lignes.Close()
			return h, err
		}
		for i := range v {
			if v[i] != nil {
				series[i] = append(series[i], pointSysteme{t, *v[i]})
			}
		}
	}
	if err := lignes.Err(); err != nil {
		return h, err
	}
	actuels := make([]*float64, 3)
	err = a.b.pool.QueryRow(ctx, `SELECT
		(SELECT processeur FROM mesures_systeme WHERE processeur IS NOT NULL ORDER BY le DESC LIMIT 1),
		(SELECT memoire FROM mesures_systeme WHERE memoire IS NOT NULL ORDER BY le DESC LIMIT 1),
		(SELECT disque FROM mesures_systeme WHERE disque IS NOT NULL ORDER BY le DESC LIMIT 1)`).Scan(&actuels[0], &actuels[1], &actuels[2])
	if err != nil {
		return h, err
	}
	h.Vide = len(series[0])+len(series[1])+len(series[2]) == 0
	for i, titre := range []string{"Processeur", "Mémoire", "Disque"} {
		h.Graphiques = append(h.Graphiques, graphique(titre, series[i], actuels[i], debut, fin, zone))
	}
	jours, err := a.b.pool.Query(ctx, `SELECT to_char(le AT TIME ZONE 'Europe/Paris', 'DD/MM/YYYY'),
		avg(processeur), avg(memoire), avg(disque), max(processeur), max(memoire), max(disque)
		FROM mesures_systeme WHERE le >= $1 GROUP BY 1, date_trunc('day', le AT TIME ZONE 'Europe/Paris')
		ORDER BY date_trunc('day', le AT TIME ZONE 'Europe/Paris') DESC`, debut)
	if err != nil {
		return h, err
	}
	defer jours.Close()
	for jours.Next() {
		var j jourSysteme
		v := make([]*float64, 6)
		if err := jours.Scan(&j.Jour, &v[0], &v[1], &v[2], &v[3], &v[4], &v[5]); err != nil {
			return h, err
		}
		j.Processeur, j.Memoire, j.Disque = pourcent(v[0]), pourcent(v[1]), pourcent(v[2])
		j.ProcesseurMax, j.MemoireMax, j.DisqueMax = pourcent(v[3]), pourcent(v[4]), pourcent(v[5])
		h.Jours = append(h.Jours, j)
	}
	return h, jours.Err()
}
