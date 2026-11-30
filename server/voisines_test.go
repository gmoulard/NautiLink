package main

import (
	"strings"
	"testing"
	"time"
)

// TestNavigationsVoisines : avec PostgreSQL : navigations précédente et
// suivante du même bateau, dans l'ordre du début, parmi celles que
// l'utilisateur voit (RG-WEB-13, D-202) : dans l'API (précédente et suivante
// du détail) et sur la page de l'Application web (flèche droite vers la
// précédente, flèche gauche vers la suivante) ; corbeille et autre bateau
// écartés ; un ami ne voit que celles qu'il suit.
func TestNavigationsVoisines(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Paul", "Alizé")
	t0 := time.Now().Add(-20 * time.Hour).Truncate(time.Second)
	terminee := func(debut time.Time) string {
		t.Helper()
		fin := debut.Add(time.Hour)
		id, code, r := e.naviguer(nav, bateau, tel, debut, &fin)
		if code != 201 {
			t.Fatalf("démarrage : %d %v", code, r)
		}
		return id
	}
	n1 := terminee(t0)
	n2 := terminee(t0.Add(2 * time.Hour))
	n3 := terminee(t0.Add(4 * time.Hour))
	n4 := terminee(t0.Add(6 * time.Hour))
	// Navigation d'un autre bateau, entre n2 et n3 : écartée.
	_, b2 := e.appel("POST", "/bateaux", nav, map[string]any{"nom": "Mistral", "type": "voilier"})
	autre := terminee(t0.Add(3 * time.Hour))
	if code, r := e.appel("PATCH", "/navigations/"+autre, nav, map[string]any{"bateauId": b2["id"]}); code != 200 {
		t.Fatalf("changement de bateau : %d %v", code, r)
	}
	// n3 dans la corbeille : sautée, et sans voisines elle-même.
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE navigations SET supprimee_le = now() WHERE id = $1", n3); err != nil {
		t.Fatal(err)
	}
	voisines := func(jeton, id string) (string, string) {
		t.Helper()
		code, r := e.appel("GET", "/navigations/"+id, jeton, nil)
		if code != 200 {
			t.Fatalf("détail %s : %d %v", id, code, r)
		}
		p, _ := r["precedenteId"].(string)
		s, _ := r["suivanteId"].(string)
		return p, s
	}
	for _, c := range []struct{ id, precedente, suivante string }{
		{n1, "", n2}, {n2, n1, n4}, {n4, n2, ""}, {n3, "", ""}} {
		if p, s := voisines(nav, c.id); p != c.precedente || s != c.suivante {
			t.Errorf("navigateur, %s : précédente %q suivante %q, attendues %q %q", c.id, p, s, c.precedente, c.suivante)
		}
	}
	// Page de l'Application web : flèche gauche (suivante), flèche droite
	// (précédente) ; aucune en bout de log.
	web := e.webConnecte("nav@exemple.org")
	page := web.envoyer("GET", "/nautilink/navigations/"+n2, nil).Body.String()
	if !strings.Contains(page, `href="/nautilink/navigations/`+n4+`" rel="next" title="Navigation suivante"><span aria-hidden="true">←</span>`) ||
		!strings.Contains(page, `href="/nautilink/navigations/`+n1+`" rel="prev" title="Navigation précédente">Précédente <span aria-hidden="true">→</span>`) {
		t.Fatalf("page sans les flèches : %s", page)
	}
	if page := web.envoyer("GET", "/nautilink/navigations/"+n4, nil).Body.String(); strings.Contains(page, `rel="next"`) || !strings.Contains(page, `rel="prev"`) {
		t.Fatal("dernière navigation : flèche gauche affichée ou flèche droite absente")
	}
	// Un ami qui suit seulement n1 et n4 : n1 et n4 voisines entre elles.
	ami := e.compte("ami@exemple.org", "Léa")
	e.confirmerEmail("ami@exemple.org")
	e.suivre(nav, ami, "ami@exemple.org", "navigation", n1)
	e.suivre(nav, ami, "ami@exemple.org", "navigation", n4)
	if p, s := voisines(ami, n1); p != "" || s != n4 {
		t.Errorf("ami, n1 : précédente %q suivante %q", p, s)
	}
	if p, s := voisines(ami, n4); p != n1 || s != "" {
		t.Errorf("ami, n4 : précédente %q suivante %q", p, s)
	}
}
