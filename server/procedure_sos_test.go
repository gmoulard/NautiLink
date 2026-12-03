package main

import (
	"strings"
	"testing"
)

// TestProcedureSos : en tête de l'e-mail SOS, en gras, le texte du message
// puis la procédure à suivre, avant le tableau du bateau, en français et en
// anglais, sans numéro s'il n'est pas connu ; copie au navigateur : la
// liste des adresses d'abord, titre « COPIE » (RG-SOS-07, RG-SOS-17,
// RG-NOT-10, D-210, D-217, D-227, TS-SOS-22).
func TestProcedureSos(t *testing.T) {
	d := donneesSos{navigateur: "Paul", telNav: "+33611223344", bateau: bateauJSON{Nom: "Alizé"}}
	_, texte := texteSos(d, "")
	alerte, proc, bateau := strings.Index(texte, "ALERTE SOS"),
		strings.Index(texte, "\n\nAppelez d'abord Paul au +33611223344, puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS).\n"),
		strings.Index(texte, "Bateau : Alizé")
	if alerte != 0 || proc < 0 || bateau < proc {
		t.Fatalf("e-mail SOS : %q", texte)
	}
	sujet, copie := copieSos(d, []string{"lea@exemple.org"}, "")
	if sujet != "Nautilink COPIE - Alizé - SOS SOS SOS" || !strings.HasPrefix(copie.texte(), "Copie de votre alerte SOS, envoyée par e-mail à : lea@exemple.org\n\nALERTE SOS") {
		t.Fatalf("copie : %q %q", sujet, copie.texte())
	}
	d.telNav, d.lng = "", "en"
	if sujet, texte := texteSos(d, ""); sujet != "Nautilink - Alizé - SOS SOS SOS" ||
		!strings.Contains(texte, "\n\nFirst call Paul, then, if there is no answer, alert the rescue services: VHF channel 16 or 196 (CROSS).\n") ||
		!strings.HasPrefix(texte, "SOS ALERT") {
		t.Fatalf("e-mail SOS en anglais, sans numéro : %q %q", sujet, texte)
	}
	if p := procedureSos("fr", "Paul", " "); p != "Appelez d'abord Paul, puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS)." {
		t.Fatalf("sans numéro : %q", p)
	}
}
