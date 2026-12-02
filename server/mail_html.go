package main

import (
	"crypto/rand"
	"encoding/hex"
	"html"
	"mime/quotedprintable"
	"strings"
)

// Apparence des e-mails du serveur (D-215, TODO-4.29) : logo NautiLink en
// image jointe au message (cid), pied de page avec le lien vers le site.

// cidLogo : Content-ID du logo joint.
const cidLogo = "logo@nautilink.org"

// piedMailTexte : pied de page du texte brut.
const piedMailTexte = "\n--\nNautiLink · https://nautilink.org\n"

// logoMail : logo de l'Application web (web/static/logo-nautilink.png).
func logoMail() []byte {
	b, _ := fichiersWeb.ReadFile("web/static/logo-nautilink.png")
	return b
}

func frontiereMail() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return "nautilink-" + hex.EncodeToString(b)
}

// htmlMail : version HTML : logo et nom en tête, texte tel quel (adresses
// en liens), pied de page avec le lien vers le site.
func htmlMail(texte string) string {
	var corps strings.Builder
	for i, ligne := range strings.Split(strings.TrimRight(texte, "\n"), "\n") {
		if i > 0 {
			corps.WriteString("<br>\n")
		}
		for j, mot := range strings.Split(ligne, " ") {
			if j > 0 {
				corps.WriteString(" ")
			}
			e := html.EscapeString(mot)
			if strings.HasPrefix(mot, "https://") || strings.HasPrefix(mot, "http://") {
				corps.WriteString(`<a href="` + e + `">` + e + `</a>`)
			} else {
				corps.WriteString(e)
			}
		}
	}
	return `<!DOCTYPE html>
<html><head><meta charset="utf-8"></head>
<body style="font-family:Arial,Helvetica,sans-serif;font-size:15px;color:#0b2540">
<p><img src="cid:` + cidLogo + `" alt="NautiLink" width="48" height="48" style="vertical-align:middle"> <strong style="font-size:20px;vertical-align:middle">NautiLink</strong></p>
<p>` + corps.String() + `</p>
<hr style="border:none;border-top:1px solid #ccd">
<p style="font-size:13px;color:#556">NautiLink · <a href="https://nautilink.org">nautilink.org</a></p>
</body></html>
`
}

// enQuotedPrintable : partie codée en quoted-printable (lignes courtes,
// accents gardés), fins de ligne CRLF.
func enQuotedPrintable(s string) string {
	var b strings.Builder
	w := quotedprintable.NewWriter(&b)
	_, _ = w.Write([]byte(strings.ReplaceAll(s, "\n", "\r\n")))
	_ = w.Close()
	return b.String()
}
