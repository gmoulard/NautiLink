# Actions réalisées

Actions de la [feuille de route](TODO.md) réalisées et validées (`[x]`), retirées du TODO pour le garder lisible. Mêmes numéros et mêmes sections que le TODO ; les identifiants renvoient aux [règles métier](../02-regles-metier.md) et au [journal des décisions](../07-decisions.md). Une action réalisée dont un point reste ouvert reste dans le TODO.

## 0. Ménage du dépôt

- [x] **TODO-0.1**: Fusion des deux cahiers des charges, noms de fichiers sans accents ni espaces, logo dans `docs/assets/`, liens du README corrigés (2026-11-24, D-24).
- [x] **TODO-0.2**: Règles métier numérotées `RG-…`, glossaire, questions ouvertes `Q-nn`, journal des décisions `D-nn`, `CLAUDE.md` (2026-11-24).
- [x] **TODO-0.3**: Feuille de route `TODO.md`, `Todo-done.md` et `Todo-ithem-for-todo.md` selon le modèle du skill `todo` (2026-11-24).

## 1. Décisions

- [x] **TODO-1.1**: Contradictions des documents d'origine arbitrées par l'utilisateur : SOS, contacts, partage, fréquence, destination, notes vocales, SMS, quota, journal, corbeille, connexion, abonnement (2026-11-24, D-01 à D-25).
- [x] **TODO-1.2**: SMS SOS non désactivables, SOS depuis l'accueil, invitation par téléphone depuis le Web, droits des suiveurs (2026-11-24, D-26 à D-29).
- [x] **TODO-1.3**: Suiveurs et contacts SOS : une seule liste, les deux cases cochées par défaut (2026-11-24, D-30).
- [x] **TODO-1.18**: Application iPhone ajoutée : navigateur et suiveur, aucun SMS, SOS par Internet, après Android, abonnement App Store (2026-11-24, D-31 à D-34).
- [x] **TODO-1.4**: Lieux et distance d'une navigation (2026-11-24, D-35).
- [x] **TODO-1.5**: Refus des SMS par un suiveur (2026-11-24, D-36).
- [x] **TODO-1.6**: Invitation sans expiration, annulable (2026-11-24, D-37).
- [x] **TODO-1.7**: Informations modifiables d'une navigation (2026-11-24, D-38).
- [x] **TODO-1.8**: Avertissement avant la clôture automatique (2026-11-24, D-39).
- [x] **TODO-1.11**: Photos : 20 par navigation, environ 1 Mo (2026-11-24, D-40).
- [x] **TODO-1.12**: Notifications par e-mail (2026-11-24, D-41).
- [x] **TODO-1.13**: Affichage du quota (2026-11-24, D-42).
- [x] **TODO-1.9**: Reprise après redémarrage : au lancement suivant (2026-11-24, D-51).
- [x] **TODO-1.10**: Nouvelles tentatives des SMS (2026-11-24, D-50).
- [x] **TODO-1.15**: Un seul profil d'administrateur (2026-11-24, D-47).
- [x] **TODO-1.16**: Conservation et export des données (2026-11-24, D-46).
- [x] **TODO-1.17**: Conformité au lancement (2026-11-24, D-45).
- [x] **TODO-1.22**: Copie au navigateur de tous les SMS et e-mails de notification (2026-11-24, D-55).
- [x] **TODO-1.23**: Avertissement bêta et responsabilité : texte, acceptation à la création du compte, rappel avant la première navigation (2026-11-24, D-56).
- [x] **TODO-1.24**: Prototype de démonstration, Flutter, serveur maison, iPhone « bientôt » (2026-11-24, D-57 à D-60).
- [x] **TODO-1.25**: Hébergement du serveur sur pi-appliance (ancienne question 37, 2026-11-24, D-62).
- [x] **TODO-1.19**: Changer les heures d'une navigation : quota sur les heures enregistrées, positions hors plage masquées du tracé (2026-11-25, D-83).
- [x] **TODO-1.20**: Position en retard : deux fois la fréquence, une seule notification (2026-11-25, D-84).
- [x] **TODO-1.21**: SMS de positions automatiques envoyés automatiquement, nouvelles tentatives pour les seuls SMS automatiques (2026-11-25, D-82).
- [x] **TODO-1.26**: Positions automatiques sans permission d'envoi de SMS : envoyées seulement au serveur (2026-11-25, D-91).
- [x] **TODO-1.27**: Notifications push du suiveur sur Android, les mêmes que sur iPhone (2026-11-25, D-92).
- [x] **TODO-1.14**: Prix et paiement de l'abonnement : 15 € payés une seule fois pour 10 ans (2026-11-25, D-94).

## 2. Études techniques

- [x] **TODO-2.6**: Fonctionnement hors connexion de chaque écran Android (2026-11-25, D-114, RG-COM-06).

## 3. Préparation du développement

- [x] **TODO-3.6**: Prototype de démonstration en Flutter, données d'exemple, sans serveur (`app/`, D-57, D-58) : démonstration V0 terminée (2026-11-26, D-144), figée au commit `8ac9c1a` en version 0.0.1 et toujours publiée sur le site (démonstration Web, APK, IPA).
- [x] **TODO-3.2**: API et formats de données, synchronisation Android ↔ serveur ↔ Web (2026-11-25, D-115 ; [`api/openapi.yaml`](../api/openapi.yaml)).
- [x] **TODO-3.1**: Architecture technique : [08-architecture.md](../08-architecture.md) validé avec ses propositions (2026-11-25, D-86, D-96).

## 4. Étape 1 — Serveur

- [x] **TODO-4.13**: Un seul type de contact, l'ami ([D-176](../07-decisions.md#d-176)) : réécrire le glossaire et les règles (RG-CON, RG-SMS-01, RG-SOS, RG-PAR, RG-NAV-25, RG-NAV-33), puis le serveur (`server/`) : plus de champs ni de libellés « suiveur » / « contact SOS » dans l'Application web et les e-mails ; un ami coché pour une navigation est alerté par les canaux cochés, SOS compris, et peut la suivre ; API compatible avec les applications mobiles déjà installées. Dépend de : aucune.
  - Critères d'acceptation : règles et glossaire cohérents (vérification des identifiants du CLAUDE.md vide) ; plus aucun « Suiveur » ni « Contact SOS » affiché par le serveur ; `gofmt -l .` vide, `go vet ./...` et `go test ./...` réussis ; scénarios de tests mis à jour.
  - Fait (2026-11-27) : glossaire (*ami* ; *suiveur* et *contact SOS* notés comme anciens termes), règles (RG-CPT-01, RG-NAV-25, RG-NAV-33, RG-SMS-01, RG-SOS, RG-CTC, RG-PAR, RG-PRM-04, RG-PRM-07, RG-NOT, RG-IOS, RG-AND, RG-WEB-02), cahier des charges, parcours, architecture, scénarios de tests et API (`docs/api/openapi.yaml`) réécrits ; serveur : plus de cases « Suiveur » et « Contact SOS » dans l'Application web (fiche, liste « Contacts », écran de démarrage qui liste tous les amis, page et PDF de la navigation avec une seule liste « Amis », vue « Comme ami », espace administrateur) ni dans les e-mails ; e-mail SOS à tous les amis dont l'e-mail est connu, sauf ceux décochés au démarrage ; `contactSos` rendu d'après le numéro, anciens champs `suiveur` et `contactSos` acceptés (plus de refus `contact_sos_sans_telephone`) ; essai `TestAucunRoleAffiche`, essais PostgreSQL mis à jour (PostgreSQL 16, réussis). Fait aussi (2026-11-27, [D-182](../07-decisions.md#d-182)) : e-mail de début aux amis sans compte, à l'adresse de leur fiche, avec « demandez à <navigateur> de vous décocher » (RG-NOT-02, `emailsDebut` de `server/sos.go`, essai `TestAlerteSos`). Reste : partie application mobile, dans TODO-5.15.
- [x] **TODO-4.14**: Plusieurs téléphones d'un même compte dans une navigation ([D-177](../07-decisions.md#d-177)) : règles (RG-NAV-03, RG-BAT-02, RG-BAT-05, RG-NAV-33) et serveur : un téléphone du compte rejoint la navigation en cours d'un bateau du compte et y envoie positions manuelles, notes, photos, notes vocales et SOS ; positions automatiques et fin réservées au téléphone qui a démarré ; plusieurs navigations en cours en même temps sur un même compte (bateaux et téléphones différents). Dépend de : aucune.
  - Critères d'acceptation : règles écrites ; API (`docs/api/openapi.yaml`) et serveur ; essais Go des deux cas (rejoindre ; deux navigations en parallèle) ; `go vet` et `go test` réussis.
  - Fait (2026-11-27) : règles RG-NAV-03, RG-NAV-33, RG-BAT-02, RG-BAT-05 et nouvelle [RG-NAV-39](../02-regles-metier.md#rg-nav-39), glossaire, scénarios TS-NAV-37 et TS-NAV-38 ; API : `PUT /v1/navigations/{id}/rejoindre` (et opération `rejoindre` de la file d'attente), champs `appareilId` et `telephonesRejoints` des navigations ; aucun envoi d'un téléphone du compte refusé (positions automatiques, fin : [D-182](../07-decisions.md#d-182), la navigation appartient au compte) ; serveur : `server/telephones.go`, migration 15 (table `navigations_rejointes`), un téléphone qui a rejoint ne démarre pas d'autre navigation ; essais `TestRejoindreNavigation` et `TestDeuxNavigationsEnParallele` (PostgreSQL 16, réussis). Constat avec deux vrais téléphones : critère de TODO-5.15.
- [x] **TODO-4.15**: Retirer la compatibilité avec les applications d'avant la 0.5.0 ([D-186](../07-decisions.md#d-186)) : serveur (`server/contacts.go`, `server/navigations.go` et le reste), API (`docs/api/openapi.yaml`), Application web et application mobile (`app/lib/reel/compte.dart`, `suivi_reel.dart`…) : plus de champs `suiveur` ni `contactSos`, une liste `amis`, ajout sans invitation par `inviter: false` ; règles et scénarios de tests à jour. Dépend de : aucune. Étendue par [D-187](../07-decisions.md#d-187) : plus aucun « suiveur » ni « contact SOS » affiché, dans l'API ni dans le code (historique et colonnes de la base exceptés).
  - Critères d'acceptation : `grep -rn "contactSos\|contactsSos\|\"suiveur\"" server app/lib docs/api` ne trouve plus que des mentions historiques ; essais Go et Flutter réussis, dont l'ajout d'un ami sans invitation avec une adresse non confirmée ; application 0.5.1 ou suivante.
  - Fait (2026-11-27) : D-186 : champs de rôle des contacts refusés par le serveur (tout champ inconnu, 422, message qui demande la mise à jour), absents des réponses ; ajout sans invitation par `inviter: false` (serveur ; l'application l'envoie quand l'adresse n'est pas confirmée) ; une liste `amis` (avec `suit`) sur la page d'une navigation, lue par l'application, l'Application web, l'export YAML et le PDF. D-187 : plus de « suiveur » ni de « contact SOS » dans les textes (application en français et en anglais, Application web, e-mails, site), l'API (`/v1/navigations/{id}/amis…`, `role=ami`, champ `ami` des accès, schéma `AmiNavigation`) et le code ; démonstration : plus de cases de rôle. D-188 : migration 16, colonnes renommées (`contacts.invite`, `contacts.avec_telephone`, `acces.ami_id`, `retraits_navigation.ami_id`), essayée sur une base à l'état de la migration 15 avec des lignes (`TestMigrationAmis`, données gardées) ; menu « Mes amis en mer » (« My friends at sea »). Règles RG-CTC-01, RG-CTC-04, RG-PAR-08, glossaire, scénarios TS-CTC-01, TS-CTC-04, TS-CTC-06, TS-CTC-07 ; essais Go (PostgreSQL compris) et Flutter réussis ; serveur 0.2.0, API 0.2.0, application 0.5.1, site 0.0.3. Restent des mentions voulues : l'essai des anciens champs refusés (`server/contacts_test.go`), les essais qui vérifient qu'aucun texte n'emploie les anciens rôles (`server/amis_test.go`, `app/test/amis_test.dart`), la base à l'état d'avant de `server/migration_amis_test.go` et les migrations déjà passées.
- [x] **TODO-4.23**: Demande du 2026-12-02 (boîte de réception, [RG-PAR-13](../02-regles-metier.md#rg-par-13), [D-207](../07-decisions.md#d-207), point 1) : le lien d'invitation (e-mail ou SMS) ouvre « Créer un compte » prérempli avec le nom, le téléphone et l'e-mail saisis par l'invitant, tout modifiable. Dépend de : aucune.
  - Critères d'acceptation : essai du serveur : la page de création ouverte depuis un lien d'invitation est préremplie ; un e-mail modifié n'empêche pas l'acceptation de l'invitation suivie ; `go test ./...` sans erreur.
  - Fait (2026-12-02) : sans session, `/invitation?jeton=…` ouvre « Créer un compte » (`server/web/inscription.html`) prérempli avec le nom, le téléphone et l'e-mail de la fiche de l'ami (`inviteDeLInvitation`, `server/contacts.go`), téléphone facultatif ajouté au formulaire dans ce cas ; le compte créé depuis cette page accepte l'invitation suivie par son jeton, quelle que soit l'adresse saisie (`server/web.go`) ; l'application mobile n'ouvre pas ces liens (ils mènent à l'Application web). Essai `TestInscriptionDepuisLInvitation` ; scénario [TS-PAR-15](../tests/scenarios-fonctionnels.md) ; API (`/v1/invitations/acceptation`) décrite. Essais Go avec PostgreSQL constatés dans le workflow « Serveur » (2026-12-02). Essai réel sur pi-appliance : avec TODO-4.24.

## 6. Étape 3 — Application web

- [x] **TODO-6.14**: Page de la navigation de l'Application web ([D-178](../07-decisions.md#d-178), [RG-WEB-08](../02-regles-metier.md#rg-web-08)) : « Météo marine » et « Terminer la navigation » en boutons turquoise ; plus de case à cocher : fenêtre de confirmation après le clic (`<dialog>` ouvert par `server/web/static/conduite.js`), page `server/web/fin.html` sans JavaScript (2026-11-27 ; rendus et confirmation constatés dans Chromium à 1280 et 390 px ; essais Go).
- [x] **TODO-6.15**: « Exporter en CSV » et « Exporter en YAML » sur la page d'une navigation de l'Application web ([D-180](../07-decisions.md#d-180), [RG-WEB-09](../02-regles-metier.md#rg-web-09)) : `server/web_exports.go`, `<chemin>/navigations/{id}/csv` et `/yaml`, mêmes droits que le PDF (2026-11-27 ; fichiers téléchargés dans Chromium et relus par un lecteur CSV et un lecteur YAML ; essais Go avec PostgreSQL, refus sans accès).
- [x] **TODO-6.16**: Plus de liste « Prochaines minutes récupérables » sur « Quota et abonnement » ([D-179](../07-decisions.md#d-179), [RG-ECO-09](../02-regles-metier.md#rg-eco-09) réécrite) : `server/web/quota.html`, `server/web_quota.go` et écran de l'application mobile (`app/lib/screens/home.dart`, textes retirés des `.arb`) ; l'API `GET /v1/quota` garde `prochainesMinutes` (2026-11-27 ; essais Go avec PostgreSQL et `flutter test` réussis, absence vérifiée dans les deux).
- [x] **TODO-6.17**: Menu de l'Application web en boutons bleu clair, bleu foncé pour la page ouverte (`aria-current`, `rubriqueDe` de `server/web.go`), « Se déconnecter » compris ; en-tête blanc, cartes arrondies, vagues et pied de page bleu foncé du site vitrine (`server/web/static/style.css`) ([D-178](../07-decisions.md#d-178), [RG-WEB-10](../02-regles-metier.md#rg-web-10)) (2026-11-27 ; rendus constatés dans Chromium à 1280 et 390 px, thèmes clair et sombre, sans défilement horizontal ; essais Go). Le bandeau « Version bêta » et les liens du pied de page restent à TODO-3.21.

## 8. Lancement

- [x] **TODO-8.1**: Fichiers du logo : redessin vectoriel validé, déclinaisons claire, sombre et monochrome, icônes Android, iPhone et Web ([`assets/logo/`](../assets/logo/), 2026-11-25, D-117).

## 9. Évolutions futures

- [x] **TODO-9.4**: ~~Application iOS.~~ Retiré le 2026-11-24 : l'application iPhone entre dans le périmètre (D-31), voir la section 10 du TODO.
- [x] **TODO-9.5**: ~~Serveur et plateforme Web installables depuis la marketplace de pi-appliance.~~ Tranché le 2026-11-24 (D-62) : le serveur central lui-même est sur pi-appliance, voir TODO-3.7.

## 10. Étape 5 — iPhone (15)

- [x] **TODO-10.1**: Notifications push du suiveur sur iPhone (2026-11-24, D-44).
