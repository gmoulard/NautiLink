package main

import (
	"strings"
	"testing"
)

// TestProcedureSos : procédure à suivre en tête de l'e-mail SOS, avant tout
// le reste, en français et en anglais, sans numéro s'il n'est pas connu ;
// copie au navigateur : la liste des adresses d'abord (RG-SOS-07,
// RG-SOS-17, D-210, D-217, TS-SOS-22).
func TestProcedureSos(t *testing.T) {
	d := donneesSos{navigateur: "Paul", telNav: "+33611223344", bateau: bateauJSON{Nom: "Alizé"}}
	_, texte := texteSos(d, "")
	if !strings.HasPrefix(texte, "Appelez d'abord Paul au +33611223344, puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS).\n\nALERTE SOS") {
		t.Fatalf("e-mail SOS : %q", texte)
	}
	sujet, copie := copieSos(d, []string{"lea@exemple.org"}, "SOS", texte)
	if sujet != "Copie — SOS" || !strings.HasPrefix(copie, "Copie de votre alerte SOS, envoyée par e-mail à : lea@exemple.org\n\nAppelez d'abord Paul") {
		t.Fatalf("copie : %q", copie)
	}
	d.telNav, d.lng = "", "en"
	if _, texte := texteSos(d, ""); !strings.HasPrefix(texte, "First call Paul, then, if there is no answer, alert the rescue services: VHF channel 16 or 196 (CROSS).\n\nSOS ALERT") {
		t.Fatalf("e-mail SOS en anglais, sans numéro : %q", texte)
	}
	if p := procedureSos("fr", "Paul", " "); p != "Appelez d'abord Paul, puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS)." {
		t.Fatalf("sans numéro : %q", p)
	}
}
