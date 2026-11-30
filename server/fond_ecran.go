package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/jpeg" // formats acceptés pour le fond d'écran
	_ "image/png"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Fond d'écran personnel (TODO-4.21, RG-PRM-08, D-202) : chaque compte peut
// poser son image, gardée par le serveur et reprise par l'Application web et
// l'application mobile à la place de canette-mer.jpg, à la largeur de
// l'écran sur un fond bleu clair. JPEG ou PNG, 5 Mo au plus, 600 pixels de
// large au moins. Sans image : canette-mer.jpg.

const (
	tailleFondMax    = 5 << 20 // 5 Mo
	largeurFondMin   = 600     // pixels
	versionFondNulle = ""
)

var errFondFormat = errInvalide("Choisissez une image JPEG ou PNG, de 5 Mo au plus et de 600 pixels de large au moins.")

// fondEcran : image et date de modification ; vide sans image.
func (a *app) fondEcran(ctx context.Context, utilisateur string) ([]byte, string, time.Time, error) {
	var contenu []byte
	var typ string
	var le time.Time
	err := a.b.pool.QueryRow(ctx, "SELECT contenu, type, modifie_le FROM fonds_ecran WHERE utilisateur_id = $1", utilisateur).
		Scan(&contenu, &typ, &le)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", time.Time{}, nil
	}
	return contenu, typ, le, err
}

// versionFond : date de modification de l'image en millisecondes, donnée
// avec les paramètres (fondEcranVersion) pour que l'application ne relise
// l'image que quand elle change ; vide sans image.
func (a *app) versionFond(ctx context.Context, utilisateur string) (string, error) {
	var le time.Time
	err := a.b.pool.QueryRow(ctx, "SELECT modifie_le FROM fonds_ecran WHERE utilisateur_id = $1", utilisateur).Scan(&le)
	if errors.Is(err, pgx.ErrNoRows) {
		return versionFondNulle, nil
	}
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(le.UnixMilli(), 10), nil
}

// poserFond : vérifie le format (contenu décodé, pas seulement le type
// annoncé) puis remplace l'image du compte.
func (a *app) poserFond(ctx context.Context, utilisateur string, image io.Reader) error {
	donnees, err := io.ReadAll(io.LimitReader(image, tailleFondMax+1))
	if err != nil {
		return errFondFormat
	}
	if len(donnees) > tailleFondMax {
		return &erreurAPI{http.StatusRequestEntityTooLarge, "invalide", "Image trop grosse (5 Mo au plus).", 0}
	}
	typ, err := formatFond(donnees)
	if err != nil {
		return err
	}
	_, err = a.b.pool.Exec(ctx, `INSERT INTO fonds_ecran (utilisateur_id, contenu, type) VALUES ($1, $2, $3)
		ON CONFLICT (utilisateur_id) DO UPDATE SET contenu = EXCLUDED.contenu, type = EXCLUDED.type,
			modifie_le = greatest(now(), fonds_ecran.modifie_le + interval '1 millisecond')`, utilisateur, donnees, typ)
	return err
}

func formatFond(donnees []byte) (string, error) {
	c, format, err := image.DecodeConfig(bytes.NewReader(donnees))
	if err != nil || (format != "jpeg" && format != "png") {
		return "", errFondFormat
	}
	if c.Width < largeurFondMin {
		return "", errInvalide("Image trop petite : " + strconv.Itoa(c.Width) + " pixels de large, 600 au moins (1000 ou plus conseillés).")
	}
	return "image/" + format, nil
}

func (a *app) retirerFond(ctx context.Context, utilisateur string) error {
	_, err := a.b.pool.Exec(ctx, "DELETE FROM fonds_ecran WHERE utilisateur_id = $1", utilisateur)
	return err
}

// ecrireFond : l'image, revalidée à chaque affichage (no-cache, ETag).
func ecrireFond(w http.ResponseWriter, r *http.Request, contenu []byte, typ string, le time.Time) {
	etag := `"` + strconv.FormatInt(le.UnixMilli(), 10) + `"`
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Content-Length", strconv.Itoa(len(contenu)))
	_, _ = w.Write(contenu)
}

func (a *app) routesFondEcran(mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/fond-ecran", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		contenu, typ, le, err := a.fondEcran(r.Context(), s.utilisateur)
		if err != nil {
			return err
		}
		if contenu == nil {
			return errIntrouvable()
		}
		ecrireFond(w, r, contenu, typ, le)
		return nil
	}))
	mux.HandleFunc("PUT "+v+"/fond-ecran", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		ct := r.Header.Get("Content-Type")
		if !strings.HasPrefix(ct, "image/jpeg") && !strings.HasPrefix(ct, "image/png") {
			return &erreurAPI{http.StatusUnsupportedMediaType, "invalide", "L'image doit être au format JPEG ou PNG.", 0}
		}
		if err := a.poserFond(r.Context(), s.utilisateur, r.Body); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	mux.HandleFunc("DELETE "+v+"/fond-ecran", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if err := a.retirerFond(r.Context(), s.utilisateur); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
}

// routesWebFondEcran : l'image de la page (lue par la feuille de style,
// body.fond-perso), sa pose et son retrait depuis « Paramètres ».
func (a *app) routesWebFondEcran(mux *http.ServeMux, c string) {
	mux.HandleFunc("GET "+c+"/fond-ecran", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		contenu, typ, le, err := a.fondEcran(r.Context(), s.utilisateur)
		if err != nil {
			return err
		}
		if contenu == nil {
			http.Redirect(w, r, c+"/static/canette-mer.jpg", http.StatusFound)
			return nil
		}
		ecrireFond(w, r, contenu, typ, le)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/parametres/fond-ecran", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		f, _, err := r.FormFile("image")
		if err == nil {
			defer f.Close()
			err = a.poserFond(r.Context(), s.utilisateur, f)
		} else {
			err = errFondFormat
		}
		if err != nil {
			d.Erreur = messageFond(err)
			w.WriteHeader(http.StatusUnprocessableEntity)
			return a.pageParametres(w, r, s, d)
		}
		http.Redirect(w, r, c+"/parametres?ok=fond#fond-ecran", http.StatusSeeOther)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/parametres/fond-ecran/retrait", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if err := a.retirerFond(r.Context(), s.utilisateur); err != nil {
			return err
		}
		http.Redirect(w, r, c+"/parametres?ok=fond-retire#fond-ecran", http.StatusSeeOther)
		return nil
	}))
}

func messageFond(err error) string {
	var e *erreurAPI
	if errors.As(err, &e) {
		return e.message
	}
	return errFondFormat.Error()
}

func init() {
	messages["fond"] = "Fond d'écran enregistré : il remplace l'image par défaut sur le Web et dans l'application."
	messages["fond-retire"] = "Fond d'écran retiré : l'image par défaut est revenue."
}
