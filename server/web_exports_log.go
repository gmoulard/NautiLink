package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Exports CSV et YAML du log de nav d'un bateau (TODO-6.24, RG-WEB-14,
// D-202) : « Exporter en CSV » et « Exporter en YAML » sous « Log de nav de
// <bateau> » ; une ligne par navigation du bateau que l'utilisateur voit
// dans son log de nav (les siennes hors corbeille, celles qu'il suit), dans
// l'ordre du log : en cours d'abord, puis de la plus récente à la plus
// ancienne. CSV pour les tableurs comme RG-WEB-09 (point-virgule, marque
// UTF-8) ; YAML avec les mêmes informations, heures en UTC.

// logDuBateau : toutes les navigations du bateau visibles par l'utilisateur,
// toutes les pages de la liste ; introuvable s'il n'en voit aucune.
func (a *app) logDuBateau(ctx context.Context, utilisateur, bateau string) ([]navigationJSON, error) {
	var l []navigationJSON
	for decalage := 0; ; {
		page, suivant, err := a.navigations(ctx, utilisateur, "", "", bateau, decalage)
		if err != nil {
			return nil, err
		}
		l = append(l, page...)
		if suivant == 0 {
			break
		}
		decalage = suivant
	}
	if len(l) == 0 {
		return nil, errIntrouvable()
	}
	return l, nil
}

func heureUTC(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func libelleEtat(etat string) string {
	if etat == "en_cours" {
		return "en cours"
	}
	return "terminée"
}

// exportLogCSV : une ligne par navigation.
func exportLogCSV(navs []navigationJSON) []byte {
	var b bytes.Buffer
	b.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&b)
	w.Comma = ';'
	_ = w.Write([]string{"Numéro", "Nom", "État", "Début", "Début UTC", "Fin", "Fin UTC", "Lieu de départ", "Lieu d'arrivée",
		"Destination", "Durée (minutes)", "Distance (milles)", "Distance (mètres)"})
	for _, n := range navs {
		numero, fin := "", ""
		if n.Numero > 0 {
			numero = strconv.Itoa(n.Numero)
		}
		if n.Fin != nil {
			fin = heureWeb(*n.Fin, n.decalage)
		}
		_ = w.Write([]string{numero, n.Nom, libelleEtat(n.Etat), heureWeb(n.Debut, n.decalage), heureUTC(&n.Debut), fin, heureUTC(n.Fin),
			lieuTexte(n.LieuDepart), lieuTexte(n.LieuArrivee), strings.TrimSpace(n.destinationTexte), strconv.Itoa(n.DureeMinutes),
			decimal(n.DistanceMetres/1852, 1), strconv.FormatFloat(n.DistanceMetres, 'f', 0, 64)})
	}
	w.Flush()
	return b.Bytes()
}

// exportLogYAML : mêmes informations que le CSV, heures en UTC.
func exportLogYAML(navs []navigationJSON) []byte {
	y := &yaml{}
	y.b.WriteString("# Log de nav NautiLink d'un bateau : une entrée par navigation. Heures en UTC (ISO 8601).\n")
	y.bloc(0, "bateau")
	y.texte(1, "nom", navs[0].Bateau.Nom)
	y.bloc(0, "navigations")
	for _, n := range navs {
		y.b.WriteString("  - nom: " + chaineYAML(n.Nom) + "\n")
		if n.Numero > 0 {
			y.champ(2, "numero", strconv.Itoa(n.Numero))
		}
		y.champ(2, "etat", n.Etat)
		y.champ(2, "debut", heureUTC(&n.Debut))
		y.champ(2, "fin", heureUTC(n.Fin))
		y.lieu(2, "lieuDepart", n.LieuDepart)
		y.lieu(2, "lieuArrivee", n.LieuArrivee)
		y.texte(2, "destination", strings.TrimSpace(n.destinationTexte))
		y.champ(2, "dureeMinutes", strconv.Itoa(n.DureeMinutes))
		y.champ(2, "distanceMetres", strconv.FormatFloat(n.DistanceMetres, 'f', 0, 64))
	}
	return y.b.Bytes()
}

// nomDeFichier : nom du bateau en minuscules, sans accents ni espaces, pour
// le nom du fichier exporté (« log-de-nav-petit-pingouin.csv »).
var sansAccents = strings.NewReplacer("à", "a", "â", "a", "ä", "a", "á", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"î", "i", "ï", "i", "í", "i", "ô", "o", "ö", "o", "ó", "o", "ù", "u", "û", "u", "ü", "u", "ú", "u", "ÿ", "y", "ñ", "n", "œ", "oe", "æ", "ae")

func nomDeFichier(s string) string {
	var b strings.Builder
	tiret := false
	for _, r := range sansAccents.Replace(strings.ToLower(s)) {
		switch {
		case r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
			tiret = false
		case !tiret && b.Len() > 0:
			b.WriteByte('-')
			tiret = true
		}
	}
	if t := strings.TrimSuffix(b.String(), "-"); t != "" {
		return t
	}
	return "bateau"
}

func (a *app) routesWebExportsLog(mux *http.ServeMux, c string) {
	export := func(extension, typeMedia string, produire func([]navigationJSON) []byte) {
		mux.HandleFunc("GET "+c+"/log/{bateau}/"+extension, a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
			if !estUUID(r.PathValue("bateau")) {
				return errIntrouvable()
			}
			navs, err := a.logDuBateau(r.Context(), s.utilisateur, r.PathValue("bateau"))
			if err != nil {
				return err
			}
			doc := produire(navs)
			w.Header().Set("Content-Type", typeMedia)
			w.Header().Set("Content-Disposition", `attachment; filename="log-de-nav-`+nomDeFichier(navs[0].Bateau.Nom)+`.`+extension+`"`)
			w.Header().Set("Cache-Control", "private, no-store")
			w.Header().Set("Content-Length", strconv.Itoa(len(doc)))
			_, _ = w.Write(doc)
			return nil
		}))
	}
	export("csv", "text/csv; charset=utf-8", exportLogCSV)
	export("yaml", "application/yaml; charset=utf-8", exportLogYAML)
}
