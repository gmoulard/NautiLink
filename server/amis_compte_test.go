package main

import (
	"strings"
	"testing"
	"time"
)

// TestAmiRattacheAuCompte : une adresse e-mail désigne une seule personne
// (RG-CTC-06, D-197, TODO-4.16).
func TestAmiRattacheAuCompte(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	lea := e.compte("lea@exemple.org", "Léa")
	idLea := e.id(lea)

	// Un seul compte par adresse, majuscules comprises (migration 17).
	if _, err := e.a.b.pool.Exec(t.Context(), `INSERT INTO utilisateurs (email, nom, langue, avertissement_version,
		avertissement_accepte_le) VALUES ('Lea@Exemple.org', 'Double', 'fr', 'x', now())`); !estDoublon(err) {
		t.Fatalf("doublon d'adresse accepté : %v", err)
	}

	// Ajout par l'API, adresse écrite autrement : rattaché au compte, sans
	// accès tant que l'invitation n'est pas acceptée (RG-CTC-04).
	code, k := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": " LEA@exemple.org ",
		"perimetre": "navigateur"})
	if code != 201 || k["utilisateurId"] != idLea || k["etatInvitation"] != "envoyee" {
		t.Fatalf("ami rattaché : %d %v", code, k)
	}
	if n := e.compter("SELECT count(*) FROM acces WHERE ami_id = $1", idLea); n != 0 {
		t.Fatalf("accès sans acceptation : %d", n)
	}
	// Sans compte à cette adresse : pas de rattachement ; rattaché quand
	// l'adresse d'un compte est saisie ensuite.
	_, max := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Max", "telephone": "06 12 34 56 78", "inviter": false})
	if max["utilisateurId"] != nil {
		t.Fatalf("ami sans adresse rattaché : %v", max)
	}
	tom := e.compte("tom@exemple.org", "Tom")
	if code, m := e.appel("PATCH", "/contacts/"+max["id"].(string), nav, map[string]any{"email": "tom@exemple.org"}); code != 200 || m["utilisateurId"] != e.id(tom) {
		t.Fatalf("ami rattaché à la modification : %d %v", code, m)
	}
	// Par POST /v1/invitations, sans contact donné.
	zoe := e.compte("zoe@exemple.org", "Zoé")
	if code, r := e.appel("POST", "/invitations", nav, map[string]any{"canal": "email", "email": "zoe@exemple.org", "perimetre": "navigateur"}); code != 201 {
		t.Fatalf("invitation : %d %v", code, r)
	}
	if c := contactParEmail(e, nav, "zoe@exemple.org"); c["utilisateurId"] != e.id(zoe) {
		t.Fatalf("invité rattaché : %v", c)
	}
	// Par l'Application web.
	web := e.webConnecte("nav@exemple.org")
	e.compte("ana@exemple.org", "Ana")
	if rec := web.envoyer("POST", "/nautilink/contacts", map[string]string{"nom": "Ana", "email": "ana@exemple.org", "perimetre": "navigateur"}); rec.Code != 303 {
		t.Fatalf("ajout Web : %d", rec.Code)
	}
	if c := contactParEmail(e, nav, "ana@exemple.org"); c["utilisateurId"] == nil {
		t.Fatalf("ami ajouté par le Web non rattaché : %v", c)
	}

	// E-mail de début : un ami rattaché qui n'a pas encore accepté
	// l'invitation le reçoit toujours à l'adresse de sa fiche (RG-NOT-02).
	n0 := e.courrier.nombre()
	if _, code, r := e.naviguer(nav, bateau, tel, time.Now().Add(-time.Hour), nil); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	if txt := e.courrier.texte(n0, "lea@exemple.org", "démarré"); strings.Contains(txt, "demandez à") || !strings.Contains(txt, "/desabonnement") {
		t.Fatalf("e-mail de début à un ami rattaché sans accès : %q", txt)
	}
}
