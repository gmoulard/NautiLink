package main

import "slices"

// caseAmiJSON : cases d'un ami à l'écran de démarrage (RG-NAV-25, D-210,
// TODO-4.26), gardées par le serveur avec la navigation. « Alerte
// seulement », cochée par défaut : l'ami ne reçoit ni les e-mails ni les SMS
// des positions automatiques ; il reçoit tous les autres messages selon ses
// cases « E-mail » et « SMS ». Le serveur n'envoie aucun e-mail de position
// automatique aux amis (seulement au navigateur, RG-NOT-06) ; les SMS
// partent du téléphone Android, qui lit ces cases.
type caseAmiJSON struct {
	ContactID string `json:"contactId"`
	// AlerteSeulement : absente, cochée.
	AlerteSeulement *bool `json:"alerteSeulement"`
	// Email : absente, celle de personnesAlertees (cochée sans liste).
	Email *bool `json:"email"`
	// Sms : nulle quand le support ne l'affiche pas (Application web,
	// RG-WEB-01).
	Sms *bool `json:"sms"`
}

// normaliserCases : cases complétées (« Alerte seulement » et « E-mail »
// cochées par défaut) ; sans liste personnesAlertees, celle des amis cochés
// « E-mail ».
func (d *demarrageJSON) normaliserCases() error {
	if d.CasesAmis == nil {
		return nil
	}
	vrai := true
	cases := []caseAmiJSON{}
	vus := map[string]bool{}
	for _, c := range *d.CasesAmis {
		if !estUUID(c.ContactID) {
			return errInvalide("Personne alertée invalide.")
		}
		if vus[c.ContactID] {
			continue
		}
		vus[c.ContactID] = true
		if c.AlerteSeulement == nil {
			c.AlerteSeulement = &vrai
		}
		if c.Email == nil {
			e := d.PersonnesAlertees == nil || slices.Contains(*d.PersonnesAlertees, c.ContactID)
			c.Email = &e
		}
		cases = append(cases, c)
	}
	d.CasesAmis = &cases
	if d.PersonnesAlertees == nil {
		alertees := []string{}
		for _, c := range cases {
			if *c.Email {
				alertees = append(alertees, c.ContactID)
			}
		}
		d.PersonnesAlertees = &alertees
	}
	return nil
}
