package main

import (
	"testing"
	"time"
)

// TestFinImmobile : fin à l'heure choisie après la proposition de fin d'une
// navigation immobile (RG-NAV-24, D-233, TS-NAV-47) : durée jusqu'à cette
// heure, positions et notes postérieures effacées (y compris pour l'ami qui
// suit, par le curseur du journal), alertes SOS et PAN gardées ; sans
// effacerApres, rien n'est effacé.
func TestFinImmobile(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	t0 := time.Now().Add(-4 * time.Hour).Truncate(time.Second)
	id, _, _ := e.naviguer(nav, bateau, tel, t0, nil)
	lea := e.compte("lea@exemple.org", "Léa")
	e.suivre(nav, lea, "lea@exemple.org", "navigateur", "")

	envoyer := func(c map[string]any) string {
		t.Helper()
		ev := uuid(t)
		if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+ev, nav, c); code != 201 {
			t.Fatalf("événement %v : %d %v", c["type"], code, r)
		}
		return ev
	}
	envoyer(position(uuid(t), t0.Add(30*time.Minute), 2, 47.70, -3.36))
	envoyer(position(uuid(t), t0.Add(time.Hour), 3, 47.75, -3.40)) // dernier mouvement
	apres := envoyer(position(uuid(t), t0.Add(2*time.Hour), 4, 47.75, -3.40))
	note := envoyer(map[string]any{"type": "note", "texte": "Au mouillage", "heureAcquisition": heure(t0.Add(150 * time.Minute)), "numeroOrdre": 5})
	inc := envoyer(map[string]any{"type": "incident", "texte": "Safran endommagé", "heureAcquisition": heure(t0.Add(160 * time.Minute)),
		"origine": "android", "numeroOrdre": 6})
	if code, r := e.appel("PUT", "/alertes-sos/"+uuid(t), nav, alerteSos(bateau, id, t0.Add(170*time.Minute), true)); code != 201 {
		t.Fatalf("SOS : %d %v", code, r)
	}
	_, j := e.appel("GET", "/navigations/"+id+"/evenements", lea, nil)
	curseur, _ := j["curseur"].(string)

	fin := map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(t0.Add(time.Hour)), "origine": "android",
		"effacerApres": true}
	code, n := e.appel("PUT", "/navigations/"+id+"/fin", nav, fin)
	if code != 200 || n["etat"] != "terminee" || n["dureeMinutes"] != 60.0 {
		t.Fatalf("fin à l'heure du dernier mouvement : %d %v", code, n)
	}
	_, j = e.appel("GET", "/navigations/"+id+"/evenements", lea, nil)
	types := map[string]int{}
	for _, ev := range j["evenements"].([]any) {
		types[ev.(map[string]any)["type"].(string)]++
	}
	if types["position_automatique"]+types["position_manuelle"] != 2 || types["note"] != 0 || types["incident"] != 1 ||
		types["sos"] != 1 || types["fin"] != 1 {
		t.Fatalf("journal après la fin : %v", types)
	}
	if e.compter("SELECT count(*) FROM evenements WHERE id = $1 AND supprime_le IS NULL", inc) != 1 {
		t.Fatal("incident (PAN) effacé")
	}
	// L'ami qui suit reçoit les identifiants effacés.
	_, j = e.appel("GET", "/navigations/"+id+"/evenements?depuis="+curseur, lea, nil)
	effaces := map[string]bool{}
	for _, s := range j["supprimes"].([]any) {
		effaces[s.(string)] = true
	}
	if !effaces[apres] || !effaces[note] || effaces[inc] {
		t.Fatalf("identifiants effacés : %v", j["supprimes"])
	}
	// Renvoi de la même fin : reconnu.
	if code, _ := e.appel("PUT", "/navigations/"+id+"/fin", nav, fin); code != 200 {
		t.Fatalf("renvoi : %d", code)
	}

	// Fin ordinaire (« Terminer la navigation » touché à la main) : rien
	// d'effacé, même avec des éléments après l'heure de fin.
	t1 := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	id2, _, _ := e.naviguer(nav, bateau, tel, t1, nil)
	if code, _ := e.appel("PUT", "/navigations/"+id2+"/evenements/"+uuid(t), nav, position(uuid(t), t1.Add(time.Hour), 2, 47, -3)); code != 201 {
		t.Fatal("position de la deuxième navigation")
	}
	if code, _ := e.appel("PUT", "/navigations/"+id2+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin",
		"heureAcquisition": heure(t1.Add(30 * time.Minute))}); code != 200 {
		t.Fatal("fin ordinaire")
	}
	if e.compter("SELECT count(*) FROM evenements WHERE navigation_id = $1 AND supprime_le IS NOT NULL", id2) != 0 {
		t.Fatal("fin ordinaire : éléments effacés")
	}
}
