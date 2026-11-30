package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func imageEssai(t *testing.T, largeur, hauteur int, format string) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, largeur, hauteur))
	var b bytes.Buffer
	var err error
	if format == "png" {
		err = png.Encode(&b, im)
	} else {
		err = jpeg.Encode(&b, im, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestFormatFond : JPEG ou PNG de 600 pixels de large au moins.
func TestFormatFond(t *testing.T) {
	if typ, err := formatFond(imageEssai(t, 1000, 2000, "jpeg")); err != nil || typ != "image/jpeg" {
		t.Fatalf("JPEG : %q %v", typ, err)
	}
	if typ, err := formatFond(imageEssai(t, 600, 400, "png")); err != nil || typ != "image/png" {
		t.Fatalf("PNG : %q %v", typ, err)
	}
	if _, err := formatFond(imageEssai(t, 599, 2000, "jpeg")); err == nil || !strings.Contains(err.Error(), "599 pixels") {
		t.Fatalf("trop petite : %v", err)
	}
	if _, err := formatFond([]byte("GIF89a pas une image")); err == nil {
		t.Fatal("format inconnu accepté")
	}
}

// TestFondEcran : avec PostgreSQL : fond d'écran du compte posé, lu,
// remplacé et retiré par l'API et par la page « Paramètres » de
// l'Application web ; version dans les paramètres ; classe fond-perso sur
// les pages ; image par défaut sans fond (RG-PRM-08, D-202).
func TestFondEcran(t *testing.T) {
	e := nouvelEssai(t)
	jeton := e.compte("nav@exemple.org", "Paul")
	e.confirmerEmail("nav@exemple.org")
	envoyer := func(methode, typ string, corps []byte, entetes ...string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(methode, "/nautilink/api/v1/fond-ecran", bytes.NewReader(corps))
		req.Header.Set("Authorization", "Bearer "+jeton)
		if typ != "" {
			req.Header.Set("Content-Type", typ)
		}
		for i := 0; i+1 < len(entetes); i += 2 {
			req.Header.Set(entetes[i], entetes[i+1])
		}
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		return rec
	}
	if rec := envoyer("GET", "", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("sans fond : %d", rec.Code)
	}
	if _, p := e.appel("GET", "/parametres", jeton, nil); p["fondEcranVersion"] != nil {
		t.Fatalf("version sans fond : %v", p["fondEcranVersion"])
	}
	web := e.webConnecte("nav@exemple.org")
	if rec := web.envoyer("GET", "/nautilink/fond-ecran", nil); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/nautilink/static/canette-mer.jpg" {
		t.Fatalf("Web sans fond : %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if page := web.envoyer("GET", "/nautilink/parametres", nil).Body.String(); strings.Contains(page, "fond-perso") ||
		!strings.Contains(page, "Format de l'image") || strings.Contains(page, "Revenir à l'image par défaut") {
		t.Fatalf("paramètres sans fond : %s", page)
	}

	// Refus : type, format, taille.
	if rec := envoyer("PUT", "image/gif", []byte("GIF89a")); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("GIF : %d", rec.Code)
	}
	if rec := envoyer("PUT", "image/jpeg", imageEssai(t, 300, 600, "jpeg")); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("trop petite : %d", rec.Code)
	}
	if rec := envoyer("PUT", "image/jpeg", make([]byte, tailleFondMax+10)); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("trop grosse : %d", rec.Code)
	}

	// Pose par l'API.
	jpg := imageEssai(t, 1000, 2000, "jpeg")
	if rec := envoyer("PUT", "image/jpeg", jpg); rec.Code != http.StatusNoContent {
		t.Fatalf("pose : %d %s", rec.Code, rec.Body.String())
	}
	rec := envoyer("GET", "", nil)
	if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), jpg) || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("lecture : %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if r2 := envoyer("GET", "", nil, "If-None-Match", rec.Header().Get("ETag")); r2.Code != http.StatusNotModified {
		t.Fatalf("revalidation : %d", r2.Code)
	}
	_, p := e.appel("GET", "/parametres", jeton, nil)
	v1, _ := p["fondEcranVersion"].(string)
	if v1 == "" {
		t.Fatalf("version absente : %v", p)
	}
	page := web.envoyer("GET", "/nautilink/parametres", nil).Body.String()
	if !strings.Contains(page, `<body class="fond-perso">`) || !strings.Contains(page, "Revenir à l'image par défaut") {
		t.Fatalf("paramètres avec fond : %s", page)
	}
	if rec := web.envoyer("GET", "/nautilink/fond-ecran", nil); rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), jpg) {
		t.Fatalf("Web avec fond : %d", rec.Code)
	}

	// Remplacement depuis l'Application web (PNG) : nouvelle version ;
	// refus affiché sur la page.
	formulaire := func(fichier []byte) *httptest.ResponseRecorder {
		t.Helper()
		var corps bytes.Buffer
		mp := multipart.NewWriter(&corps)
		f, _ := mp.CreateFormFile("image", "fond.png")
		f.Write(fichier)
		mp.Close()
		req := httptest.NewRequest("POST", "/nautilink/parametres/fond-ecran", &corps)
		req.Header.Set("Content-Type", mp.FormDataContentType())
		for _, c := range web.cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		return rec
	}
	if rec := formulaire(imageEssai(t, 800, 1600, "png")); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/nautilink/parametres?ok=fond#fond-ecran" {
		t.Fatalf("pose Web : %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := formulaire([]byte("pas une image")); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "Choisissez une image JPEG ou PNG") {
		t.Fatalf("refus Web : %d", rec.Code)
	}
	if rec := envoyer("GET", "", nil); rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("après remplacement : %q", rec.Header().Get("Content-Type"))
	}
	if _, p := e.appel("GET", "/parametres", jeton, nil); p["fondEcranVersion"] == v1 {
		t.Fatal("version inchangée après remplacement")
	}

	// Retrait depuis l'Application web, puis par l'API (sans effet).
	if rec := web.envoyer("POST", "/nautilink/parametres/fond-ecran/retrait", map[string]string{}); rec.Code != http.StatusSeeOther {
		t.Fatalf("retrait Web : %d", rec.Code)
	}
	if rec := envoyer("GET", "", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("après retrait : %d", rec.Code)
	}
	if rec := envoyer("DELETE", "", nil); rec.Code != http.StatusNoContent {
		t.Fatalf("retrait API : %d", rec.Code)
	}
}
