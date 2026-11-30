package main

import (
	"bufio"
	"bytes"
	"io"
	"log"
	"mime"
	"net"
	"net/mail"
	"os"
	"strings"
	"testing"
)

// relaisFactice : serveur SMTP sans mot de passe ni chiffrement, comme le
// relais d'e-mails de pi-appliance (EHLO sans STARTTLS) ; « refus » est la
// réponse donnée après DATA (vide : 250).
type relaisFactice struct {
	ln     net.Listener
	refus  string
	recus  chan string
	rcptTo chan string
}

func nouveauRelais(t *testing.T, refus string) *relaisFactice {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	r := &relaisFactice{ln: ln, refus: refus, recus: make(chan string, 4), rcptTo: make(chan string, 4)}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go r.servir(c)
		}
	}()
	return r
}

func (r *relaisFactice) servir(c net.Conn) {
	defer c.Close()
	l := bufio.NewReader(c)
	io.WriteString(c, "220 relais factice\r\n")
	for {
		ligne, err := l.ReadString('\n')
		if err != nil {
			return
		}
		verbe := strings.ToUpper(strings.Fields(ligne + " x")[0])
		switch verbe {
		case "EHLO", "HELO":
			io.WriteString(c, "250 pi-appliance\r\n")
		case "MAIL", "RSET", "NOOP":
			io.WriteString(c, "250 ok\r\n")
		case "RCPT":
			r.rcptTo <- strings.TrimSpace(ligne)
			io.WriteString(c, "250 ok\r\n")
		case "DATA":
			io.WriteString(c, "354 terminez par une ligne avec un point\r\n")
			var b bytes.Buffer
			for {
				x, err := l.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimRight(x, "\r\n") == "." {
					break
				}
				b.WriteString(strings.TrimPrefix(x, "."))
			}
			if r.refus != "" {
				io.WriteString(c, r.refus+"\r\n")
				continue
			}
			r.recus <- b.String()
			io.WriteString(c, "250 envoyé\r\n")
		case "QUIT":
			io.WriteString(c, "221 au revoir\r\n")
			return
		default:
			io.WriteString(c, "502 commande inconnue\r\n")
		}
	}
}

func (r *relaisFactice) config() config {
	h, p, _ := net.SplitHostPort(r.ln.Addr().String())
	return config{SMTPHote: h, SMTPPort: p, Expediteur: "nautilink@moulard.org"}
}

// TestEnvoiMailParLeRelais : l'e-mail d'invitation tel que le serveur
// l'écrit passe par un relais comme celui de pi-appliance, sujet et texte
// lisibles (TODO-4.22).
func TestEnvoiMailParLeRelais(t *testing.T) {
	r := nouveauRelais(t, "")
	sujet := "NautiLink : Gaëlle Navigatrice vous invite à suivre ses navigations"
	texte := "Bonjour,\n\nPour accepter, ouvrez ce lien :\n\nhttps://exemple.org/nautilink/invitation?jeton=abc\n\n.ligne qui commence par un point\n"
	if err := envoyerMail(r.config(), "lea@exemple.org", sujet, texte); err != nil {
		t.Fatalf("envoi : %v", err)
	}
	if rcpt := <-r.rcptTo; !strings.Contains(rcpt, "<lea@exemple.org>") {
		t.Fatalf("destinataire : %s", rcpt)
	}
	m, err := mail.ReadMessage(strings.NewReader(<-r.recus))
	if err != nil {
		t.Fatal(err)
	}
	s, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
	if err != nil || s != sujet {
		t.Fatalf("sujet : %q %v", s, err)
	}
	if m.Header.Get("From") != "NautiLink <nautilink@moulard.org>" || !strings.HasPrefix(m.Header.Get("Content-Type"), "text/plain; charset=utf-8") {
		t.Fatalf("en-têtes : %v", m.Header)
	}
	corps, _ := io.ReadAll(m.Body)
	if got := strings.ReplaceAll(string(corps), "\r\n", "\n"); got != texte {
		t.Fatalf("texte : %q", got)
	}
}

// TestCourrielJournalise : chaque envoi est inscrit dans les journaux
// techniques, réussi ou refusé avec la réponse du relais (limite de
// 60 e-mails par heure du Pi, relais non ouvert…), sans l'adresse entière.
func TestCourrielJournalise(t *testing.T) {
	var journal bytes.Buffer
	log.SetOutput(&journal)
	defer log.SetOutput(os.Stderr)
	for _, c := range []struct{ refus, attendu string }{
		{"", "remis au relais"},
		{"451 envoi impossible pour le moment : trop d'e-mails envoyés dans l'heure, réessayez plus tard", "non envoyé : 451 envoi impossible"},
	} {
		journal.Reset()
		r := nouveauRelais(t, c.refus)
		cfg := r.config()
		a := &app{cfg: cfg, mailSynchrone: true}
		a.envoyer = func(dest, sujet, texte string) error { return envoyerMail(cfg, dest, sujet, texte) }
		a.courriel("lea@exemple.org", "NautiLink : Gaëlle vous invite à suivre ses navigations", "Bonjour\n")
		j := journal.String()
		if !strings.Contains(j, "e-mail « NautiLink : Gaëlle vous invite à suivre ses navigations » (@exemple.org) "+c.attendu) {
			t.Fatalf("journal : %s", j)
		}
		if strings.Contains(j, "lea@") {
			t.Fatalf("adresse entière dans le journal : %s", j)
		}
	}
	a := &app{cfg: config{}, mailSynchrone: true}
	a.envoyer = func(dest, sujet, texte string) error { return envoyerMail(config{}, dest, sujet, texte) }
	journal.Reset()
	a.courriel("lea@exemple.org", "Essai", "Bonjour\n")
	if !strings.Contains(journal.String(), "relais d'e-mails non réglé (NAUTILINK_SMTP_HOTE)") {
		t.Fatalf("sans relais : %s", journal.String())
	}
}
