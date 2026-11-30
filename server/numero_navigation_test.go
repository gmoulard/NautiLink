package main

import (
	"strings"
	"testing"
	"time"
)

// TestNumeroNavigation : avec PostgreSQL : numéro de chaque navigation pour
// son bateau, dans l'ordre de démarrage, jamais réutilisé après une
// suppression ; changement de bateau : le numéro suivant du nouveau bateau ;
// dans l'API, le log de nav et la page de la navigation (RG-NAV-40, D-197).
func TestNumeroNavigation(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Paul", "Alizé")
	t0 := time.Now().Add(-10 * time.Hour).Truncate(time.Second)
	naviguer := func(debut time.Time, terminer bool) (string, float64) {
		t.Helper()
		id := uuid(t)
		d := demarrage(bateau, tel, debut, 47.7, -3.36)
		d["debut"].(map[string]any)["id"] = uuid(t)
		code, r := e.appel("PUT", "/navigations/"+id, nav, d)
		if code != 201 {
			t.Fatalf("démarrage : %d %v", code, r)
		}
		if terminer {
			fin := map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(debut.Add(time.Hour)), "numeroOrdre": 2}
			if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, fin); code != 200 {
				t.Fatalf("fin : %d %v", code, r)
			}
		}
		numero, _ := r["numero"].(float64)
		return id, numero
	}
	n1, num1 := naviguer(t0, true)
	n2, num2 := naviguer(t0.Add(2*time.Hour), true)
	n3, num3 := naviguer(t0.Add(4*time.Hour), true)
	if num1 != 1 || num2 != 2 || num3 != 3 {
		t.Fatalf("numéros : %v %v %v", num1, num2, num3)
	}
	// Navigation 3 supprimée définitivement, navigation 1 dans la corbeille :
	// les numéros restent, et le 3 n'est pas redonné.
	if _, err := e.a.b.pool.Exec(t.Context(), "DELETE FROM navigations WHERE id = $1", n3); err != nil {
		t.Fatal(err)
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE navigations SET supprimee_le = now() WHERE id = $1", n1); err != nil {
		t.Fatal(err)
	}
	n4, num4 := naviguer(t0.Add(6*time.Hour), false)
	if num4 != 4 {
		t.Fatalf("après une suppression : %v", num4)
	}
	if _, r := e.appel("GET", "/navigations/"+n2, nav, nil); r["numero"] != 2.0 {
		t.Fatalf("navigation 2 : %v", r["numero"])
	}
	_, l := e.appel("GET", "/navigations", nav, nil)
	numeros := map[string]any{}
	for _, x := range l["navigations"].([]any) {
		m := x.(map[string]any)
		numeros[m["id"].(string)] = m["numero"]
		if d, _ := m["destination"].(map[string]any); d["texte"] != "Glénan" {
			t.Fatalf("liste sans la destination (log de nav de l'application, TODO-5.17) : %v", m)
		}
	}
	if numeros[n2] != 2.0 || numeros[n4] != 4.0 {
		t.Fatalf("liste : %v", numeros)
	}
	web := e.webConnecte("nav@exemple.org")
	page := web.envoyer("GET", "/nautilink/", nil).Body.String()
	if !strings.Contains(page, "n° 4 · ") || !strings.Contains(page, "n° 2 · ") {
		t.Fatalf("log de nav sans les numéros : %s", page)
	}
	if page := web.envoyer("GET", "/nautilink/navigations/"+n2, nil).Body.String(); !strings.Contains(page, "<dt>Numéro</dt><dd>2</dd>") {
		t.Fatalf("page de la navigation sans son numéro : %s", page)
	}
	// Changement de bateau : numéro suivant du nouveau bateau.
	_, b2 := e.appel("POST", "/bateaux", nav, map[string]any{"nom": "Mistral", "type": "voilier"})
	if code, r := e.appel("PATCH", "/navigations/"+n2, nav, map[string]any{"bateauId": b2["id"]}); code != 200 || r["numero"] != 1.0 {
		t.Fatalf("changement de bateau : %d %v", code, r["numero"])
	}
	if code, r := e.appel("PATCH", "/navigations/"+n2, nav, map[string]any{"nom": "Mistral — Groix"}); code != 200 || r["numero"] != 1.0 {
		t.Fatalf("autre modification : %d %v", code, r["numero"])
	}
	// Navigation en cours : le bateau ne se change pas, ni par l'API ni par
	// la page « Modification » de l'Application web (RG-NAV-22, D-199).
	if code, r := e.appel("PATCH", "/navigations/"+n4, nav, map[string]any{"bateauId": b2["id"]}); code != 409 || r["code"] != "navigation_en_cours" {
		t.Fatalf("bateau changé pendant la navigation : %d %v", code, r)
	}
	rec := web.envoyer("POST", "/nautilink/navigations/"+n4+"/modification", map[string]string{"nom": "Alizé — Glénan", "bateauId": b2["id"].(string)})
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), `role="alert">La destination, le bateau et les heures se modifient une fois la navigation terminée.`) {
		t.Fatalf("bateau changé pendant la navigation depuis le Web : %d %s", rec.Code, rec.Body.String())
	}
	if _, r := e.appel("GET", "/navigations/"+n4, nav, nil); r["bateau"].(map[string]any)["id"] != bateau || r["numero"] != 4.0 {
		t.Fatalf("navigation en cours modifiée : %v %v", r["bateau"], r["numero"])
	}
	// Une fois terminée, elle change de bateau et prend le numéro suivant du
	// nouveau bateau ; revenue sur son premier bateau, elle n'y reprend pas
	// son ancien numéro (D-199).
	fin := map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(t0.Add(7 * time.Hour)), "numeroOrdre": 2}
	if code, r := e.appel("PUT", "/navigations/"+n4+"/fin", nav, fin); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}
	if code, r := e.appel("PATCH", "/navigations/"+n4, nav, map[string]any{"bateauId": b2["id"]}); code != 200 || r["numero"] != 2.0 {
		t.Fatalf("navigation terminée changée de bateau : %d %v", code, r["numero"])
	}
	if code, r := e.appel("PATCH", "/navigations/"+n4, nav, map[string]any{"bateauId": bateau}); code != 200 || r["numero"] != 5.0 {
		t.Fatalf("retour sur le premier bateau : %d %v", code, r["numero"])
	}
}
