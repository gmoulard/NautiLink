# NautiLink — Versions et compatibilité

Gestion des versions des trois composants de NautiLink et matrice de compatibilité ([D-128](07-decisions.md#d-128)). Mise à jour : 2026-11-28.

## 1. Composants et numéro de version

| Composant | Contenu | Version dans | Construit par |
|-----------|---------|--------------|---------------|
| **Serveur** | API, Application web, espace administrateur (`server/`) | [`server/VERSION`](../server/VERSION) | workflow « Serveur » (`.github/workflows/serveur.yml`) |
| **Application** | Application Flutter : Android (APK), iPhone (IPA), démonstration Web (`app/`) | `version:` de [`app/pubspec.yaml`](../app/pubspec.yaml), partie avant « + » | workflow « Site GitHub Pages » (`.github/workflows/pages.yml`) |
| **Site** | Site de présentation (`site/`) | [`site/VERSION`](../site/VERSION) | workflow « Site GitHub Pages » |

Les trois composants partent de la version **0.0.1** (2026-11-25).

- **Format** : `MAJEUR.MINEUR.CORRECTIF` ([versionnage sémantique](https://semver.org/lang/fr/)) :
  - **correctif** : correction sans changement de comportement attendu ;
  - **mineur** : nouvelle fonction compatible avec les autres composants de la matrice ;
  - **majeur** : rupture de compatibilité (API, format de données) ; tant que le majeur vaut 0, une rupture peut aussi passer par le mineur.
- **Changer de version** : un commit qui modifie le fichier de version du composant **et** la [matrice](#3-matrice-de-compatibilite) (nouvelle ligne).
- **Build** : numéro d'exécution du workflow qui a construit le livrable (`github.run_number`), propre à chaque workflow. Deux constructions de la même version se distinguent par leur build et leur commit.
- **Commit** : SHA du commit construit, affiché sur 7 caractères avec un lien vers GitHub.

- **iPhone** ([D-191](07-decisions.md#d-191), qui remplace [D-155](07-decisions.md#d-155)) : l'IPA non signée de la vraie application (`nautilink-ios-non-signe.ipa`) est reconstruite dans les mêmes cas que l'APK (changement de `app/` sur `main`), avec la même version et le même build ; plus d'IPA de démonstration.
- **Production pendant la bêta** ([D-145](07-decisions.md#d-145)) : la dernière construction de la vraie application publiée sur le site (version de `app/pubspec.yaml`, build du workflow).
- **Démonstration V0** ([D-144](07-decisions.md#d-144)) : terminée, figée au commit `8ac9c1a`, en version 0.0.1 ; le workflow « Site GitHub Pages » la reconstruit toujours depuis ce commit (`DEMO_V0_COMMIT`), quel que soit l'état de `app/`. Sa version ne change plus ; la version de `app/pubspec.yaml` est celle de la vraie application.

## 2. Affichage

Pied de page de toutes les pages du site et de l'espace administrateur (et de la démonstration V0, figée : D-144) :

> Tous droits réservés · https://github.com/gmoulard/NautiLink · V0.0.1 · build 12 · commit 93b0f97

Pied de page de l'Application web et de tous les écrans de l'application mobile (Android, iPhone) : l'adresse du dépôt est remplacée par le lien « NautiLink » vers le site de présentation <https://gmoulard.github.io/NautiLink/> ([D-149](07-decisions.md#d-149) ; fait sur l'application mobile et sur l'Application web, TODO-3.19). Il porte aussi le lien « Mémo sécurité en mer » ([D-166](07-decisions.md#d-166), RG-SOS-22) ; sur l'application mobile, il suit le contenu de la page, sous les boutons (TODO-5.12) :

> Tous droits réservés · [NautiLink](https://gmoulard.github.io/NautiLink/) · V0.0.1 · build 13 · commit 7ace1f5

- **Licence** : tous droits réservés ([`LICENSE`](../LICENSE)).
- **Site** : version de `site/VERSION`, build et commit de l'exécution qui a reconstruit le site. La page « Télécharger » donne en plus la version, le build et le commit de l'APK et de l'IPA publiés (`downloads/COMMITS.txt` : `fichier commit version build`).
- **Application** : valeurs fournies à la construction (`--dart-define=NAUTILINK_VERSION`, `NAUTILINK_BUILD`, `NAUTILINK_COMMIT`) ; « version locale » pour une construction sur un poste. Le numéro de build sert aussi de `versionCode` Android et de `CFBundleVersion` iPhone (`--build-number`).
- **Serveur** : valeurs posées dans le binaire par l'image Docker (`-ldflags`), « build local » hors image ; aussi données par `nautilink-server version`, `GET <chemin>/api/sante` (`version`, `build`, `commit`) et la supervision de l'espace administrateur.

## 3. Matrice de compatibilité

Une ligne par combinaison publiée ; la plus récente en haut. L'API est décrite par [`api/openapi.yaml`](api/openapi.yaml), dont la version (`info.version`) est celle du contrat, distincte de celle du serveur.

| Date | Serveur | API | Application | Site | Compatibilité |
|------|---------|-----|-------------|------|---------------|
| 2026-11-30 | 0.2.7 | 0.2.1 (proposition) | 0.5.7 (vraie application, APK et IPA, iPhone seulement) ; démonstration 0.0.1 figée | 0.0.9 | TODO-6.21 : look de l'Application web (photo du voilier en en-tête, fond d'eau, boutons bleus, aperçu de la log de nav à droite) ; compatibilité inchangée. |
| 2026-11-30 | 0.2.6 | 0.2.1 (proposition) | 0.5.7 (vraie application, APK et IPA, iPhone seulement ; `Info.plist` avec `NSLocationAlwaysAndWhenInUseUsageDescription`, TODO-10.11) ; démonstration 0.0.1 figée | 0.0.9 | TODO-3.24 : premier bouton de l'en-tête du site « Utiliser » au lieu de « Télécharger » ; compatibilité inchangée. |
| 2026-11-29 | 0.2.6 | 0.2.1 (proposition) | 0.5.7 (vraie application, APK et IPA, iPhone seulement) ; démonstration 0.0.1 figée | 0.0.8 | [D-196](07-decisions.md#d-196) : gestion des abonnements dans « Utilisateurs » de l'espace administrateur (RG-ADM-09) ; paramètre `abonnement` de `GET /v1/admin/utilisateurs` et canal `administration` ajoutés à l'API, sans changement pour l'application ni le Web. Mêmes compatibilités que la ligne suivante. |
| 2026-11-28 | 0.2.5 | 0.2.1 (proposition) | 0.5.7 (vraie application, APK et IPA, iPhone seulement) ; démonstration 0.0.1 figée | 0.0.8 | [D-195](07-decisions.md#d-195), TODO-10.10 : politique de confidentialité, section `#confidentialite` du site 0.0.8 (menu et pied de page) ; lien « Confidentialité » en pied de page de l'application 0.5.7 et de l'Application web (serveur 0.2.5, qui renvoie aussi vers l'assistance dans l'e-mail de suppression du compte). API inchangée : mêmes compatibilités que la ligne suivante. |
| 2026-11-28 | 0.2.4 | 0.2.1 (proposition) | 0.5.6 (vraie application, APK et IPA, iPhone seulement : plus d'iPad) ; démonstration 0.0.1 figée | 0.0.7 | [D-195](07-decisions.md#d-195), TODO-10.10 : « Supprimer mon compte » (RG-CPT-14) : route `POST /v1/compte/suppression` et champ `avecMotDePasse` du profil (API 0.2.1), « Mon compte » de l'Application web, écran « Assistance » de l'application. Ajouts seulement : l'application 0.5.5 marche avec le serveur 0.2.4 (sans le bouton) ; l'application 0.5.6 avec un serveur 0.2.3 affiche le bouton mais la suppression y échoue (« Introuvable »), sans rien effacer sur le téléphone. |
| 2026-11-28 | 0.2.3 | 0.2.0 (proposition) | 0.5.5 (vraie application, APK et IPA ; iPhone aussi envoyée à App Store Connect quand les secrets Apple sont posés) ; démonstration 0.0.1 figée | 0.0.7 | [D-194](07-decisions.md#d-194), TODO-10.9 : identifiant iPhone `org.moulard.nautilink` (Android inchangé), droits des notifications push et de la connexion Apple, `ITSAppUsesNonExemptEncryption` ; le serveur 0.2.3 attend par défaut cet identifiant pour les achats App Store et les notifications APNs (`NAUTILINK_APPLE_BUNDLE`, aucun achat ni notification iPhone en service avant). Mêmes routes de l'API : compatible avec l'application 0.5.4 et le serveur 0.2.2. Site 0.0.7 : blocs « Télécharger dans l'App Store » prêts, retirés tant que `site/app-store.txt` ne donne pas d'adresse. |
| 2026-11-28 | 0.2.2 | 0.2.0 (proposition) | 0.5.4 (vraie application, APK et IPA) ; démonstration 0.0.1 figée | 0.0.6 | [D-193](07-decisions.md#d-193), TODO-3.23 : page du mémo sécurité pour les applications `memo.html` (identique à la copie hors ligne, fabriquée par `app/outils/copier-memo.sh`), vers laquelle renvoie aussi `securite.html` ; lien « Mémo sécurité en mer » de l'application 0.5.4 et de l'Application web (serveur 0.2.2) vers elle ; « Tarifs » sans « Les prix ne sont pas encore fixés ». Mêmes routes de l'API. |
| 2026-11-28 | 0.2.1 | 0.2.0 (proposition) | 0.5.3 (vraie application, APK et IPA) ; démonstration 0.0.1 figée | 0.0.5 | Site vitrine sur une seule page à sections ([D-192](07-decisions.md#d-192), TODO-3.23) : `site/index.html` (`#installer`, `#tarifs`, `#securite`, `#faq`, `#a-propos`, `#avertissement`), anciennes pages en renvois vers leur section. Mémo sécurité de l'application tiré des sections `#securite` et `#avertissement` (`app/outils/copier-memo.sh`, RG-SOS-22). Application 0.5.3 et serveur 0.2.1 : liens vers les sections du site (abonnement, mémo, avertissement), sur `nautilink.moulard.org` ; mêmes routes de l'API, compatibles avec l'application 0.5.2 et le serveur 0.2.0 (les anciennes adresses restent valables). |
| 2026-11-28 | 0.2.0 | 0.2.0 (proposition) | 0.5.2 (vraie application, APK et IPA) ; démonstration 0.0.1 figée | 0.0.4 | Page « Télécharger » : installation de l'IPA sur iPhone sans compte Apple payant (Sideloadly ou AltStore, identifiant Apple gratuit, à renouveler tous les 7 jours), TODO-10.8, [D-191](07-decisions.md#d-191). L'IPA de la vraie application est de nouveau reconstruite à chaque changement de `app/` ; plus d'IPA de démonstration. |
| 2026-11-28 | 0.2.0 | 0.2.0 (proposition) | 0.5.2 (vraie application) ; démonstration 0.0.1 figée | 0.0.3 | Deuxième atelier du look ([D-190](07-decisions.md#d-190), TODO-5.16) : plus de décor « Isobares » ; après « Terminer la navigation », récapitulatif de la navigation dans l'application (fiche, carte, journal de bord, « Retour à l'accueil ») au lieu de la page de l'Application web, avec les données du téléphone sans Internet. Application seule : mêmes routes de l'API (page et journal de la navigation déjà lus par la vue ami) ; compatible avec le serveur 0.2.0. |
| 2026-11-27 | 0.2.0 | 0.2.0 (proposition) | 0.5.1 (vraie application) ; démonstration 0.0.1 figée | 0.0.3 | Que des amis ([D-186](07-decisions.md#d-186), [D-187](07-decisions.md#d-187), [D-188](07-decisions.md#d-188), TODO-4.15) : plus de compatibilité avec les applications d'avant la 0.5.1. API : champs de rôle des contacts refusés (422, tout champ inconnu l'est), ajout sans invitation par `inviter: false`, une liste `amis` (avec `suit`) sur la page d'une navigation, routes `/v1/navigations/{id}/amis…`, filtres `role=ami`, champ `ami` des accès ; migration 16 : colonnes renommées (`invite`, `avec_telephone`, `ami_id`), sans perte de données. Textes de l'application, de l'Application web et du site sans « suiveur » ni « contact SOS » ; menu « Mes amis en mer ». Le serveur 0.2.0 demande l'application 0.5.1 ; l'application 0.5.1 demande le serveur 0.2.0. |
| 2026-11-27 | 0.1.1 | 0.1.0 (proposition) | 0.5.0 (vraie application, APK à reconstruire à la demande de l'utilisateur du 2026-11-27) ; démonstration 0.0.1 figée | 0.0.2 | Look du 2026-11-27 ([D-178](07-decisions.md#d-178), TODO-3.21, TODO-5.14) : bandeau photo du bateau, isobares, plus de bandeau bêta (lien « Version bêta » du pied de page), écrans d'accueil, de démarrage et de navigation revus ; amis sans cases « Suiveur » ni « Contact SOS » et rejoindre une navigation d'un autre téléphone du compte (TODO-5.15, [D-176](07-decisions.md#d-176), [D-177](07-decisions.md#d-177), [D-184](07-decisions.md#d-184)) : opération `rejoindre` et champs `appareilId`, `telephonesRejoints` du serveur 0.1.1 (TODO-4.14) ; plus d'anciens champs `suiveur` et `contactSos` envoyés. Application web du serveur : bandeau bêta retiré, lien « Version bêta » et lien « NautiLink » vers le site vitrine (même version du serveur, image `:latest`). IPA non reconstruite (D-155). |
| 2026-11-27 | 0.1.1 | 0.1.0 (proposition) | 0.4.0 (vraie application) ; démonstration 0.0.1 figée | 0.0.2 | Correctif de l'écran « Réglages » : clé d'API de Météo-France acceptée sans en-tête (D-175). Mêmes routes de l'API ; compatible avec l'application 0.4.0. |
| 2026-11-27 | 0.1.0 | 0.1.0 (proposition) | 0.4.0 (vraie application) ; démonstration 0.0.1 figée | 0.0.2 | Nouvelle version du serveur et de l'Application web : écran « Réglages » de l'espace administrateur pour le code d'accès à Météo-France (TODO-7.2, RG-ADM-08, D-174 ; migration 14 de la base, appliquée au démarrage), en plus de la météo du départ et de l'arrivée (TODO-4.10) et du champ `meteoMarine` (TODO-4.11). Mêmes routes de l'API : compatible avec l'application 0.4.0 et les plus anciennes. IPA non reconstruite (D-155). |
| 2026-11-27 | 0.0.1 | 0.1.0 (proposition) | 0.4.0 (vraie application, APK reconstruit à la demande de l'utilisateur du 2026-11-27) ; démonstration 0.0.1 figée | 0.0.2 | « Incident - avarie » dans la fenêtre de « NOTE » (TODO-5.11, D-165) et bouton « Début de navigation » au-dessus des personnes alertées (TODO-5.13) : événement `incident` déjà accepté par le serveur 0.0.1. Le serveur 0.0.1 (nouvelle construction) ajoute la météo du départ et de l'arrivée (TODO-4.10) et le champ `meteoMarine` (TODO-4.11), ignorés par les applications plus anciennes. IPA non reconstruite (D-155). |
| 2026-11-26 | 0.0.1 | 0.1.0 (proposition) | 0.3.0 (vraie application, APK publié le 2026-11-26 à la demande de l'utilisateur) ; démonstration 0.0.1 figée | 0.0.2 | Identité graphique du 2026-11-26 ([D-157](07-decisions.md#d-157)) : apparence seulement, compatible avec le serveur 0.0.1. IPA non reconstruite (D-155). |
| 2026-11-26 | 0.0.1 | 0.1.0 (proposition) | 0.2.0 (vraie application) ; démonstration 0.0.1 figée | 0.0.2 | Remarques de relecture de l'application Android (TODO-5.12) : écrans seulement, mêmes routes du serveur ; le sélecteur « SMS » du démarrage reste sur le téléphone. Compatible avec le serveur 0.0.1. |
| 2026-11-26 | 0.0.1 | 0.1.0 (proposition) | 0.1.0 (vraie application) ; démonstration 0.0.1 figée | 0.0.2 | Vraie application complète (SMS, vue suiveur, notifications push, achats, connexion Google et Apple), branchée sur le serveur : routes de navigation, contacts, SOS et synchronisation du serveur 0.0.1 ; notifications push, achats intégrés et reprise d'un téléphone par un autre compte demandent le serveur du même commit (pas encore de nouvelle version publiée du serveur). Démonstration V0 terminée, figée au commit `8ac9c1a` en version 0.0.1 et toujours publiée par le site (D-144). Le site 0.0.2 présente les deux. |
| 2026-11-25 | 0.0.1 | 0.1.0 (proposition) | 0.0.1 | 0.0.1 | Point de départ. L'application 0.0.1 est le prototype de démonstration sur données d'exemple : elle n'appelle pas le serveur, toute version du serveur convient. Le site 0.0.1 publie l'application 0.0.1 (APK, IPA, démonstration Web). |

Quand l'application appellera le serveur, la colonne « Compatibilité » donnera la version minimale du serveur exigée par chaque version de l'application, et inversement la plus ancienne application que le serveur accepte encore.

## 4. Images du serveur

Le workflow « Serveur » publie `ghcr.io/gmoulard/nautilink-serveur` avec quatre étiquettes à chaque construction :

| Étiquette | Exemple | Usage |
|-----------|---------|-------|
| `<version>-<build>` | `0.0.1-13` | Immuable : une construction précise, pour revenir à une version connue. |
| `<version>` | `0.0.1` | Dernière construction de cette version. |
| `<sha court>` | `93b0f97` | Construction d'un commit. |
| `latest` | | Dernière construction ; étiquette de [`server/compose.yaml`](../server/compose.yaml), téléchargée à chaque démarrage (`pull_policy: always`, [D-173](07-decisions.md#d-173)). |

Pour déployer ([D-173](07-decisions.md#d-173)) : pousser sur `main` (le workflow « Serveur » publie `latest`), puis, sur le Pi, redémarrer le service (« Reconstruire » dans sa fiche, ou `docker compose pull && docker compose up -d`) : `pull_policy: always` télécharge la dernière image. Une nouvelle version change `server/VERSION` et la matrice dans le même commit. Pour revenir à une construction précise, poser son étiquette `<version>-<build>` dans `server/compose.yaml`.
