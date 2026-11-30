package main

import (
	"strings"
	"testing"
	"time"
)

// TestInvitationsAccepteesALaCreation : à la création d'un compte, une fois
// son adresse confirmée, les invitations en attente envoyées à cette adresse
// sont acceptées (RG-PAR-12, D-197, TODO-4.18).
func TestInvitationsAccepteesALaCreation(t *testing.T) {
	e := nouvelEssai(t)
	inviteur := func(email, nom string) string {
		j := e.compte(email, nom)
		e.verifier(email)
		return j
	}
	anne := inviteur("anne@exemple.org", "Anne")
	bob := inviteur("bob@exemple.org", "Bob")
	carl := inviteur("carl@exemple.org", "Carl")
	dana := inviteur("dana@exemple.org", "Dana")
	// Anne : invitation en attente, périmètre navigateur, adresse écrite en
	// majuscules. Bob : invitation expirée. Carl : invitation annulée.
	// Dana : invitation par téléphone seulement, ami avec la même adresse.
	e.appel("POST", "/contacts", anne, map[string]any{"nom": "Léa", "email": "LEA@exemple.org", "perimetre": "navigateur"})
	e.appel("POST", "/contacts", bob, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "perimetre": "navigateur"})
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE invitations SET expire_le = now() - interval '1 second' WHERE navigateur_id = $1", e.id(bob)); err != nil {
		t.Fatal(err)
	}
	e.appel("POST", "/contacts", carl, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "perimetre": "navigateur"})
	_, l := e.liste("GET", "/invitations", carl, nil)
	if code, _ := e.appel("DELETE", "/invitations/"+l[0]["id"].(string), carl, nil); code != 204 {
		t.Fatalf("annulation : %d", code)
	}
	_, kd := e.appel("POST", "/contacts", dana, map[string]any{"nom": "Léa", "telephone": "06 12 34 56 78", "perimetre": "navigateur"})
	if code, _ := e.appel("PATCH", "/contacts/"+kd["id"].(string), dana, map[string]any{"email": "lea@exemple.org"}); code != 200 {
		t.Fatalf("adresse ajoutée : %d", code)
	}

	// Compte créé par e-mail : rien tant que l'adresse n'est pas confirmée.
	n0 := e.courrier.nombre()
	lea := e.compte("lea@exemple.org", "Léa")
	idLea := e.id(lea)
	if n := e.compter("SELECT count(*) FROM acces WHERE ami_id = $1", idLea); n != 0 {
		t.Fatalf("accès avant la confirmation de l'adresse : %d", n)
	}
	lien := e.courrier.texte(n0, "lea@exemple.org", "confirmez")
	if code, r := e.appel("POST", "/compte/verification", "", map[string]any{"jeton": jetonDuTexte(t, lien)}); code != 204 {
		t.Fatalf("confirmation : %d %v", code, r)
	}
	_, recus := e.liste("GET", "/acces?role=ami", lea, nil)
	if len(recus) != 1 || recus[0]["navigateur"].(map[string]any)["nom"] != "Anne" || recus[0]["perimetre"] != "navigateur" {
		t.Fatalf("accès reçus : %v", recus)
	}
	if c := contactParEmail(e, anne, "lea@exemple.org"); c["etatInvitation"] != "acceptee" || c["utilisateurId"] != idLea {
		t.Fatalf("ami d'Anne : %v", c)
	}
	if !strings.Contains(e.courrier.dernier(t, "anne@exemple.org"), "a accepté votre invitation") {
		t.Fatal("copie « nouvel accès » au navigateur absente")
	}
	// Invitation expirée, annulée ou par téléphone : pas d'accès ; l'ami de
	// même adresse est tout de même rattaché (RG-CTC-06).
	for _, j := range []string{bob, carl, dana} {
		if _, d := e.liste("GET", "/acces?role=navigateur", j, nil); len(d) != 0 {
			t.Fatalf("accès donné sans invitation valable : %v", d)
		}
		if c := contactParEmail(e, j, "lea@exemple.org"); c["utilisateurId"] != idLea {
			t.Fatalf("ami non rattaché : %v", c)
		}
	}

	// Compte créé par Google, adresse vérifiée : accepté dès la création.
	e.appel("POST", "/contacts", anne, map[string]any{"nom": "Max", "email": "max@exemple.org", "perimetre": "navigateur"})
	f := nouveauFournisseurEssai(t)
	e.a.verificateurs["google"] = &verificateurIdentite{nom: "google", emetteurs: []string{"https://accounts.google.com"},
		adresseCles: f.srv.URL, clients: []string{"client-nautilink"}}
	rev := map[string]any{"iss": "https://accounts.google.com", "aud": "client-nautilink", "sub": "g-max",
		"email": "max@exemple.org", "email_verified": true, "name": "Max", "exp": time.Now().Add(time.Hour).Unix()}
	code, s := e.appel("POST", "/sessions", "", map[string]string{"fournisseur": "google", "jetonIdentite": f.jeton(rev),
		"avertissementVersion": versionAvertissement})
	if code != 200 {
		t.Fatalf("compte Google : %d %v", code, s)
	}
	if _, recus := e.liste("GET", "/acces?role=ami", s["jetonAcces"].(string), nil); len(recus) != 1 {
		t.Fatalf("accès du compte Google : %v", recus)
	}
	// Adresse non vérifiée par le fournisseur : rien.
	e.appel("POST", "/contacts", anne, map[string]any{"nom": "Zoé", "email": "zoe@exemple.org", "perimetre": "navigateur"})
	rev["sub"], rev["email"], rev["email_verified"] = "g-zoe", "zoe@exemple.org", false
	code, s = e.appel("POST", "/sessions", "", map[string]string{"fournisseur": "google", "jetonIdentite": f.jeton(rev),
		"avertissementVersion": versionAvertissement})
	if code != 200 {
		t.Fatalf("compte Google non vérifié : %d %v", code, s)
	}
	if _, recus := e.liste("GET", "/acces?role=ami", s["jetonAcces"].(string), nil); len(recus) != 0 {
		t.Fatalf("accès sans adresse vérifiée : %v", recus)
	}
}
