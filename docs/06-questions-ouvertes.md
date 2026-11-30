# NautiLink — Questions ouvertes et études

Tout ce qui n'est pas encore décidé est ici, et seulement ici. Chaque question a un identifiant `Q-nn` stable, cité par les autres documents.

- **Priorité** : *bloquant* (à trancher avant de développer la fonction concernée), *lancement* (avant la mise en service), *plus tard*.
- **Proposition** : choix par défaut suggéré, **non validé**. Ne pas l'implémenter tant que le porteur du projet ne l'a pas confirmé.
- Quand une question est tranchée : ajouter une décision dans [07-decisions.md](07-decisions.md), reporter la règle dans [02-regles-metier.md](02-regles-metier.md) et les autres documents, puis supprimer la question d'ici (son identifiant n'est pas réutilisé). Le travail correspondant est suivi dans le [TODO](TODO.md).

## 1. Questions fonctionnelles

### <a id="q-93"></a>Q-93 — Texte des SMS ordinaires

- Priorité : avant la version Android réelle (TODO-5.4).
- Cas : les règles disent quand partent les SMS ordinaires (début, positions, notes, photos, notes vocales, fin : RG-SMS-01 à RG-SMS-03), ce qu'ils disent sans GPS (RG-SMS-04), et le lien d'une photo ou d'une note vocale (RG-SMS-05, RG-SMS-06, RG-SMS-09), mais pas leur texte. Le contenu des SMS SOS, lui, est fixé (RG-SOS-07, RG-SOS-08).
- Proposition (non validée) : une première ligne « NautiLink <bateau> — <type d'envoi> à <heure>. », l'heure selon RG-PRM-07 (types : « début de navigation », « position », « note », « photo », « note vocale », « fin de navigation ») ; puis, selon le type : « Destination : <destination>. » au début ; « Position <latitude>, <longitude> : <lien Google Maps> » ou « GPS NON DISPONIBLE » pour le début, les positions et la fin ; « Note : <texte> » ; « Photo : <lien> » ou « Note vocale : <lien> » vers l'élément dans la page de la navigation ; « Suivre la navigation : <lien de la page> » au début. Dans la langue du navigateur (RG-PRM-04). Le second SMS SOS commence par « SOS <bateau> (suite). ».
- Appliqué en attendant dans l'application (`app/lib/reel/sms_navigation.dart`, textes `sms…` de `app/lib/l10n/`).

### <a id="q-94"></a>Q-94 — SMS météo du début de navigation

- Priorité : bloquant pour TODO-4.20.
- Cas : [D-197](07-decisions.md#d-197) (point 7) décide qu'au démarrage, dès que le téléphone reçoit la météo relevée par le serveur ([RG-NAV-28](02-regles-metier.md#rg-nav-28)), il envoie aux amis du SMS de début un deuxième SMS avec la météo. Restent à décider :
  1. le réglage : un type de SMS propre « Météo du début » dans les paramètres généraux ([RG-SMS-02](02-regles-metier.md#rg-sms-02)), ou rattaché au type « Début » (il part quand le SMS de début part) ;
  2. le texte du SMS ;
  3. le délai au-delà duquel il ne part plus : le relevé est retenté pendant 1 heure, puis « Météo indisponible » ([RG-NAV-38](02-regles-metier.md#rg-nav-38)) ; le téléphone peut aussi être hors réseau au démarrage et ne recevoir la météo que bien plus tard ;
  4. sur iPhone (aucun SMS, [RG-IOS-02](02-regles-metier.md#rg-ios-02)) et pour une navigation démarrée sur l'Application web : rien, ou la météo ajoutée à l'e-mail de début.
- Proposition (non validée) : 1) rattaché au type « Début », sans nouvelle case ; 2) « NautiLink <bateau> — météo au départ à <heure> : vent <direction> <force> nœuds, mer <état>, pression <pression> hPa (Météo-France, modèle <modèle>). », l'heure du relevé selon [RG-PRM-07](02-regles-metier.md#rg-prm-07) ; 3) pas d'envoi si la météo arrive plus d'une heure après le début, ni avec « Météo indisponible » (pas de SMS sans météo) ; 4) rien sur iPhone ni sur l'Application web.

### <a id="q-95"></a>Q-95 — Numéro d'une navigation changée de bateau

- Priorité : avant la mise en service (TODO-6.19).
- Cas : [RG-NAV-40](02-regles-metier.md#rg-nav-40) numérote les navigations de chaque bateau (1, 2, 3… dans l'ordre de démarrage, [D-197](07-decisions.md#d-197), point 6) ; une navigation terminée peut être rattachée à un autre bateau du navigateur ([RG-NAV-22](02-regles-metier.md#rg-nav-22)). Son ancien numéro peut déjà exister sur le nouveau bateau.
- Options : 1) elle prend le numéro suivant du nouveau bateau (son ancien numéro reste libre sur l'ancien bateau) ; 2) elle garde son numéro, au risque de deux navigations du même numéro sur un bateau ; 3) les navigations du nouveau bateau sont renumérotées dans l'ordre de leur début (les numéros déjà affichés changent).
- Proposition (non validée) : 1), qui garde des numéros uniques et stables.
- Appliqué en attendant par le serveur (TODO-6.19).

### <a id="q-96"></a>Q-96 — Page d'une navigation en lecture seule : conduite, application mobile, phrase inachevée

- Priorité : avant la mise en service (TODO-6.20, TODO-5.18).
- Cas : [D-197](07-decisions.md#d-197) (point 5) met la page de la navigation en lecture seule, avec un lien « Modification » vers une page où tout se modifie ([RG-WEB-12](02-regles-metier.md#rg-web-12)). Restent à décider :
  1. pendant une navigation en cours, sur l'Application web, la conduite (« Envoyer un SOS », « Météo marine », « Envoyer position », note, photo, note vocale, « Terminer la navigation ») : sur la page en lecture, sur la page « Modification », ou sur les deux ;
  2. dans l'application mobile, quel écran devient « l'écran de la navigation » en lecture seule : l'application n'a pas d'écran de détail d'une navigation (« Navigations enregistrées » ouvre la page de l'Application web) ; l'écran de conduite d'une navigation en cours ne peut pas être en lecture seule ; le récapitulatif après la fin ([RG-NAV-13](02-regles-metier.md#rg-nav-13)) l'est déjà ;
  3. la fin de la demande, restée inachevée : « dans le detaile d'une nav, dans ».
- Proposition (non validée) : 1) la conduite reste sur la page de la navigation (c'est la page gardée ouverte en mer), la page « Modification » ne sert qu'aux corrections ; 2) un nouvel écran de détail dans l'application mobile, ouvert depuis « Navigations enregistrées » à la place de la page Web (informations en gras, carte, journal, comme le récapitulatif), avec le lien « Modification » vers un écran de modification (nom, chef de bord, destination, bateau, heures, textes du journal, ajout de notes et de photos, suppression) ; l'écran de conduite ne change pas ; 3) à compléter par l'utilisateur.
- Appliqué en attendant sur l'Application web (TODO-6.20) : point 1 de la proposition.

### <a id="q-97"></a>Q-97 — Lien vers AROME et heures sans UTC sur l'Application web

- Priorité : avant la mise en service (TODO-6.23).
- Cas : demande du 2026-11-30 sur la page d'une navigation en cours : « Ajouter les liens vers meteo france et vers Arome » ; « afficher les heures uniquement en local sans le préciser ». Le lien « Météo marine » vers Météo-France existe déjà ([RG-NAV-37](02-regles-metier.md#rg-nav-37)). Restent à décider :
  1. l'adresse du lien « AROME » : Météo-France ne publie pas de carte du modèle AROME en libre consultation repérée sur meteofrance.com (page « Météo marine » relue le 2026-11-30, sans lien vers AROME) ; des sites tiers en publient, par exemple Windy (<https://www.windy.com/?arome,<latitude>,<longitude>,9>, centré sur la dernière position, page ouverte le 2026-11-30) ou Meteociel (<https://www.meteociel.fr/modeles/arome.php>, page non relue : accès refusé lors de la vérification) ; le libellé du lien ;
  2. la portée de « heures en local sans le préciser » : [RG-PRM-07](02-regles-metier.md#rg-prm-07) et [D-151](07-decisions.md#d-151) donnent sur toute l'Application web et dans le PDF l'heure locale puis UTC (« 2026-11-26 14:32 (13:32 UTC) ») ; la demande vise-t-elle seulement la page d'une navigation en cours, toute l'Application web (log de nav, page, journal, alertes SOS, corbeille), le PDF aussi ? Et sans fuseau connu (navigation enregistrée avant RG-PRM-07, JavaScript désactivé), l'heure reste-t-elle en UTC avec la mention « UTC » ?
- Proposition (non validée) : 1) Windy sur le modèle AROME, centré sur la dernière position (sans position : la France entière), libellé « Prévision AROME », bouton à côté de « Météo marine », avec la mention « (modèle AROME de Météo-France, sur Windy) » ; 2) toute l'Application web et le PDF en heure locale seule (« 2026-11-26 14:32 »), la mention « UTC » gardée seulement quand le fuseau est inconnu ; les SMS, e-mails et notifications gardent l'heure locale puis UTC (RG-PRM-07, demande « envoyer en SMS les heures local + TU », déjà ainsi).

## 2. Études techniques

### <a id="q-09"></a>Q-09 — GPS en arrière-plan et batterie

- Priorité : bloquant.
- Étude : enregistrement GPS application en arrière-plan ou écran éteint, consommation de batterie, comportement selon les marques et versions d'Android, et sur iPhone (localisation en arrière-plan, règles de l'App Store).
- Étude documentaire Android : [gps-arriere-plan-android.md](etudes/gps-arriere-plan-android.md).
- Étude documentaire iPhone : [localisation-arriere-plan-iphone.md](etudes/localisation-arriere-plan-iphone.md).

### <a id="q-12"></a>Q-12 — Restrictions Android sur l'envoi de SMS

- Priorité : bloquant, à étudier en premier.
- Décidé (D-48) : exception « urgence » de Google Play pour les SMS SOS ; SMS ordinaires préremplis.
- Décidé (D-82) : les SMS de positions automatiques partent aussi automatiquement ; la demande de permission auprès de Google Play doit couvrir ce cas, avec le risque accepté d'un refus en dehors de l'exception « urgence » ; sans cette permission, positions au serveur seulement (D-91).
- Décidé (D-158) : avec la permission, tous les SMS de l'application partent automatiquement, invitations comprises ; la demande auprès de Google Play doit couvrir cet usage, hors de la seule exception « urgence ».
- Reste : lire la page officielle de Google Play et vérifier que l'exception existe et couvre NautiLink. Si elle est refusée, revenir vers l'utilisateur.
- Étude documentaire : [sms-mms-android.md](etudes/sms-mms-android.md) (voies possibles §3).

### <a id="q-13"></a>Q-13 — MMS

- Priorité : lancement.
- Décidé (D-49) : en cas d'échec, SMS avec le lien vers la photo.
- Reste : taille maximale des pièces jointes et compatibilité des opérateurs, à mesurer.
- Étude documentaire : [sms-mms-android.md](etudes/sms-mms-android.md#5-mms-todo-24).

### <a id="q-22"></a>Q-22 — Architecture et développement

- Priorité : bloquant.
- Décidé (D-58, D-59) : applications mobiles Android et iPhone en Flutter, un seul code ; serveur maison.
- Décidé (D-62) : serveur en Go, hébergé pendant la bêta sur un Raspberry Pi sous pi-appliance, base PostgreSQL ; base propre au service dans `server/compose.yaml` (D-130).
- Décidé (D-86) : photos et notes vocales stockées dans PostgreSQL ; notifications push par APNs pour l'iPhone et Firebase Cloud Messaging pour Android (contenu sur Android : D-92, RG-AND-08) ; sauvegardes de pi-appliance, chaque nuit, gardées 30 jours (RG-DON-02).
- Décidé (D-96) : [08-architecture.md](08-architecture.md) validé, propositions comprises (serveur virtuel dans l'Union européenne après la bêta, relais d'e-mails avec SPF, DKIM et DMARC, géocodage par Nominatim).
- Décidé (D-115) : API ([`api/openapi.yaml`](api/openapi.yaml)) et environnements de développement, de test et de production ([08-architecture.md §6](08-architecture.md#6-environnements)) validés.
- Reste : nom de l'hébergeur et date du passage après la bêta ; sauvegarde de la base du Pi ([Q-85](#q-85)), puis essai de restauration (TODO-3.11).

## 3. Données, sécurité, conformité

### <a id="q-85"></a>Q-85 — Sauvegarde de la base du Pi

- Priorité : avant la mise en service sur le Pi (TODO-3.7).
- Cas : depuis [D-130](07-decisions.md#d-130), la base est le service `base` de `server/compose.yaml` (volume `nautilink-base`) et non plus le PostgreSQL partagé de pi-appliance, sauvegardé chaque nuit. RG-DON-02 demande une sauvegarde quotidienne gardée 30 jours.
- Proposition (non validée) : vérifier d'abord si les sauvegardes de pi-appliance couvrent les volumes des services « Docker Compose libre » ; sinon, un service de sauvegarde dans `compose.yaml` qui fait chaque nuit un `pg_dump` de la base dans un second volume, en gardant les 30 derniers, et un essai de restauration (TODO-3.11).

## 4. Marque et interface

### <a id="q-26"></a>Q-26 — Nom et présence en ligne

- Priorité : lancement.
- À vérifier : disponibilité juridique du nom NautiLink, noms de domaine, comptes sur les réseaux sociaux.
- Étude : [nom NautiLink](etudes/nom-nautilink.md) (2026-11-25) : pas d'homonyme exact repéré parmi les applications ; quasi-homonyme Nauti-Link (conseil en cession d'entreprises du nautisme, France) ; bases de marques, domaines et comptes non consultés.
- Décidé (D-87) : le nom NautiLink est gardé, sous réserve des vérifications ci-dessous.
- Reste : consulter les bases de marques INPI, EUIPO et OMPI ; obtenir un avis juridique (cas Nauti-Link) ; puis réserver les domaines et les comptes libres.

### <a id="q-30"></a>Q-30 — Maquettes et accessibilité

- Priorité : bloquant pour le développement des écrans.
- Décidé (D-95) : WCAG 2.2 niveau AA (RG-PRM-05).
- Reste : validation des [maquettes](../site/designs/app.html) des écrans Android et Web.

## 5. Évolutions futures

### <a id="q-23"></a>Q-23 — Cartes marines du SHOM

- Priorité : lancement (demande de l'utilisateur du 2026-11-24, D-79).
- Étude : quelles données du SHOM sont gratuites et réutilisables sur la carte de la page d'une navigation (licence, clé d'accès, conditions d'affichage), et comment les superposer au fond OpenStreetMap et à OpenSeaMap (RG-NAV-29).
- Fait (2026-11-27) : [étude](etudes/shom-cartes.md) : cartes marines RasterMarine payantes (licence, redevance et contrat pour une réutilisation commerciale ; tuile refusée sans abonnement) ; couches thématiques (épaves, réglementation de la navigation…) servies sans clé par le WMTS public, licence à vérifier couche par couche.
- Proposition (non validée) : pas de cartes marines au lancement (devis au SHOM si souhaité) ; ajouter la couche « Épaves et obstructions » au-dessus d'OpenSeaMap si sa fiche de métadonnées confirme une licence ouverte, avec sa mention de source.

### <a id="q-27"></a>Q-27 — Autres langues

- Priorité : plus tard.
- Décidé (D-90) : français et anglais au lancement ; langue du téléphone par défaut, modifiable dans les paramètres ; messages envoyés aux amis dans la langue du navigateur (RG-PRM-03, RG-PRM-04).
- Essai dans le prototype (TODO-9.2) : textes des écrans dans `app/lib/l10n/app_fr.arb` (français, langue de référence) et `app_en.arb` (anglais), code généré par `flutter gen-l10n`.
- Décidé (D-93) : sur l'Application web, langue du navigateur Internet par défaut (RG-PRM-03).
- Reste : relecture de la traduction anglaise ; ajout d'autres langues après le lancement, sans gestion des langues dans l'espace administrateur (RG-ADM-04).

### <a id="q-28"></a>Q-28 — Versions multiples du Web

- Priorité : plus tard.
- Étude : déploiement et compatibilité de plusieurs versions de l'application Web, utilisateurs sur des versions différentes (RG-ADM-05).
- Fait (2026-11-27) : [étude](etudes/versions-web.md) : Application web servie par le serveur (toujours à sa version) ; contraintes d'une seconde instance (base commune, tâches de fond, migrations compatibles).
- Proposition (non validée) : une seule version en service ; pour une évolution risquée, une instance d'essai de la version suivante sur une adresse à part, même base, sans tâches de fond, ouverte aux administrateurs ; `/api/v1` gardée tant qu'une version mobile de la matrice l'utilise, rupture par `/api/v2`.
