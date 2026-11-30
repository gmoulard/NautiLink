package main

import (
	"strings"
	"testing"
	"time"
)

// TestInvitationExpireEtRenvoi : une invitation non acceptée expire au bout
// d'un mois ; « Renvoyer l'invitation » tant que l'ami n'a pas de compte
// (RG-PAR-05, D-197, TODO-4.17).
func TestInvitationExpireEtRenvoi(t *testing.T) {
	e := nouvelEssai(t)
	nav := e.compte("nav@exemple.org", "Navigateur")
	e.verifier("nav@exemple.org")
	jLea := e.compte("lea@exemple.org", "Léa")

	code, k := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "perimetre": "navigateur"})
	if code != 201 || k["etatInvitation"] != "envoyee" {
		t.Fatalf("ami invité : %d %v", code, k)
	}
	lea := k["id"].(string)
	if txt := e.courrier.dernier(t, "lea@exemple.org"); !strings.Contains(txt, "valable un mois") {
		t.Fatalf("durée absente de l'e-mail : %q", txt)
	}
	_, l := e.liste("GET", "/invitations", nav, nil)
	expire, _ := time.Parse(time.RFC3339, l[0]["expireLe"].(string))
	if d := time.Until(expire); d < 27*24*time.Hour || d > 32*24*time.Hour {
		t.Fatalf("expiration à un mois : %v", l[0]["expireLe"])
	}
	jeton := jetonDuTexte(t, e.courrier.dernier(t, "lea@exemple.org"))

	// Le mois passé : état « expiree », lien refusé avec un message qui
	// invite à demander une nouvelle invitation.
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE invitations SET expire_le = now() - interval '1 second'"); err != nil {
		t.Fatal(err)
	}
	if c := contactParEmail(e, nav, "lea@exemple.org"); c["etatInvitation"] != "expiree" {
		t.Fatalf("état expiré : %v", c)
	}
	if _, l := e.liste("GET", "/invitations", nav, nil); l[0]["etat"] != "expiree" {
		t.Fatalf("invitation expirée : %v", l[0])
	}
	if code, r := e.appel("POST", "/invitations/acceptation", jLea, map[string]any{"jetonInvitation": jeton}); code != 410 ||
		r["code"] != "invitation_expiree" || !strings.Contains(r["message"].(string), "Demandez à Navigateur de vous en envoyer une nouvelle") {
		t.Fatalf("lien expiré : %d %v", code, r)
	}
	page := e.navigateur().envoyer("GET", "/nautilink/invitation?jeton="+jeton, nil)
	if page.Code != 410 || !strings.Contains(page.Body.String(), "de vous en envoyer une nouvelle") {
		t.Fatalf("page du lien expiré : %d %s", page.Code, page.Body.String())
	}

	// Léa a un compte (rattachée, RG-CTC-06) : pas de renvoi.
	if code, r := e.appel("POST", "/contacts/"+lea+"/renvoi-invitation", nav, nil); code != 409 || r["code"] != "ami_avec_compte" {
		t.Fatalf("renvoi à un ami qui a un compte : %d %v", code, r)
	}

	// Ami sans compte, invité par téléphone : renvoi par le même canal,
	// nouvelle invitation valable un mois, l'ancienne annulée.
	_, k = e.appel("POST", "/contacts", nav, map[string]any{"nom": "Max", "telephone": "06 12 34 56 78", "perimetre": "navigateur"})
	max := k["id"].(string)
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE invitations SET expire_le = now() - interval '1 second' WHERE contact_id = $1", max); err != nil {
		t.Fatal(err)
	}
	code, i := e.appel("POST", "/contacts/"+max+"/renvoi-invitation", nav, nil)
	if code != 201 || i["canal"] != "telephone" || i["etat"] != "envoyee" || !strings.Contains(i["lien"].(string), "jeton=") {
		t.Fatalf("renvoi par téléphone : %d %v", code, i)
	}
	if n := e.compter("SELECT count(*) FROM invitations WHERE contact_id = $1 AND etat = 'annulee'", max); n != 1 {
		t.Fatalf("ancienne invitation annulée : %d", n)
	}
	if c := contactParID(e, nav, max); c["etatInvitation"] != "envoyee" {
		t.Fatalf("état après renvoi : %v", c)
	}
	// Ami jamais invité : rien à renvoyer.
	_, k = e.appel("POST", "/contacts", nav, map[string]any{"nom": "Zoé", "email": "zoe@exemple.org", "inviter": false})
	if code, r := e.appel("POST", "/contacts/"+k["id"].(string)+"/renvoi-invitation", nav, nil); code != 409 || r["code"] != "sans_invitation" {
		t.Fatalf("renvoi sans invitation : %d %v", code, r)
	}

	// Application web : « Renvoyer l'invitation » dans la liste des amis,
	// par e-mail.
	_, k = e.appel("POST", "/contacts", nav, map[string]any{"nom": "Paul", "email": "paul@exemple.org", "perimetre": "navigateur"})
	paul := k["id"].(string)
	web := e.webConnecte("nav@exemple.org")
	liste := web.envoyer("GET", "/nautilink/contacts", nil).Body.String()
	if !strings.Contains(liste, "/contacts/"+paul+"/renvoi") || strings.Contains(liste, "/contacts/"+lea+"/renvoi") {
		t.Fatalf("bouton « Renvoyer l'invitation » : %s", liste)
	}
	n0 := e.courrier.nombre()
	rec := web.envoyer("POST", "/nautilink/contacts/"+paul+"/renvoi", map[string]string{})
	if rec.Code != 303 || !strings.Contains(rec.Header().Get("Location"), "ok=renvoyee") {
		t.Fatalf("renvoi Web : %d", rec.Code)
	}
	if e.courrier.nombre() <= n0 || !strings.Contains(e.courrier.dernier(t, "paul@exemple.org"), "vous invite") {
		t.Fatal("nouvelle invitation par e-mail non envoyée")
	}
}

func contactParID(e *essai, jeton, id string) map[string]any {
	e.t.Helper()
	_, l := e.appel("GET", "/contacts", jeton, nil)
	for _, c := range l["contacts"].([]any) {
		if c.(map[string]any)["id"] == id {
			return c.(map[string]any)
		}
	}
	e.t.Fatalf("contact %s absent", id)
	return nil
}
