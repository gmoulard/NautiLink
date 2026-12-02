#!/usr/bin/env bash
# Vérifie les enregistrements DNS et le HTTPS du domaine nautilink.org
# (D-203, TODO-8.7, guide : docs/etudes/domaine-nautilink.md).
#
# Usage : outils/verifier-domaine.sh [domaine]
# Demande : dig (paquet dnsutils ou bind-utils) et curl.
# Sortie : une ligne par contrôle (OK, ERREUR, ATTENTION) ; code de retour 1
# s'il y a au moins une erreur. Dans GitHub Actions, le résultat est aussi
# écrit en tableau dans le résumé du workflow ($GITHUB_STEP_SUMMARY).
set -u

DOMAINE="${1:-nautilink.org}"
PAGES="gmoulard.github.io"
PI="vdl.moulard.org"
APP_CIBLE="https://${PI}/nautilink/"
RESOLVEUR="${RESOLVEUR:-8.8.8.8}"
IPV4_PAGES="185.199.108.153 185.199.109.153 185.199.110.153 185.199.111.153"
IPV6_PAGES="2606:50c0:8000::153 2606:50c0:8001::153 2606:50c0:8002::153 2606:50c0:8003::153"

for outil in dig curl; do
  if ! command -v "$outil" >/dev/null 2>&1; then
    echo "Il manque la commande $outil (paquet dnsutils ou bind-utils pour dig)." >&2
    exit 2
  fi
done

erreurs=0
tableau="| Contrôle | Résultat | Constaté | Que faire |\n|---|---|---|---|\n"

note() { # note <OK|ERREUR|ATTENTION> <contrôle> <constaté> <que faire>
  local etat="$1" quoi="$2" vu="$3" faire="$4" icone
  case "$etat" in
    OK) icone="✅" ;;
    ERREUR) icone="❌"; erreurs=$((erreurs + 1)) ;;
    *) icone="⚠️" ;;
  esac
  printf '%-9s %s\n          constaté : %s\n' "$etat" "$quoi" "${vu:-(rien)}"
  [ "$etat" = OK ] || printf '          à faire  : %s\n' "$faire"
  tableau+="| ${quoi} | ${icone} ${etat} | \`${vu:-(rien)}\` | ${faire} |\n"
}

q() { dig +short +time=5 +tries=2 "@${RESOLVEUR}" "$2" "$1" 2>/dev/null | sed 's/\.$//' | sort; }
liste() { tr '\n' ' ' | sed 's/ $//'; }

echo "Vérification de ${DOMAINE} (résolveur ${RESOLVEUR})"
echo

# 1. Site : A et AAAA du domaine nu vers GitHub Pages, et rien d'autre.
vu=$(q "$DOMAINE" A | liste)
attendu=$(echo "$IPV4_PAGES" | tr ' ' '\n' | sort | liste)
if [ "$vu" = "$attendu" ]; then
  note OK "A de ${DOMAINE} (GitHub Pages)" "$vu" ""
else
  note ERREUR "A de ${DOMAINE} (GitHub Pages)" "$vu" "Exactement 4 enregistrements A : ${IPV4_PAGES} ; supprimer tout autre A (page « parking » du registraire)."
fi

vu=$(q "$DOMAINE" AAAA | liste)
attendu=$(echo "$IPV6_PAGES" | tr ' ' '\n' | sort | liste)
if [ "$vu" = "$attendu" ]; then
  note OK "AAAA de ${DOMAINE} (GitHub Pages)" "$vu" ""
else
  note ERREUR "AAAA de ${DOMAINE} (GitHub Pages)" "$vu" "Exactement 4 enregistrements AAAA : ${IPV6_PAGES} ; supprimer tout autre AAAA."
fi

# 2. www : alias vers GitHub Pages.
vu=$(q "www.${DOMAINE}" CNAME | liste)
if [ "$vu" = "$PAGES" ]; then
  note OK "CNAME de www.${DOMAINE}" "$vu" ""
else
  note ERREUR "CNAME de www.${DOMAINE}" "$vu" "Un seul enregistrement : www en CNAME vers ${PAGES}. (aucun A pour www)."
fi

# 3. app : alias vers le Pi.
vu=$(q "app.${DOMAINE}" CNAME | liste)
if [ "$vu" = "$PI" ]; then
  note OK "CNAME de app.${DOMAINE}" "$vu" ""
else
  note ERREUR "CNAME de app.${DOMAINE}" "$vu" "Un seul enregistrement : app en CNAME vers ${PI}."
fi

# 4. E-mails : personne ne doit pouvoir écrire au nom du domaine.
vu=$(q "$DOMAINE" TXT | tr -d '"' | grep -i '^v=spf1' | liste)
if [ -n "$vu" ]; then
  note OK "SPF (TXT de ${DOMAINE})" "$vu" ""
else
  note ERREUR "SPF (TXT de ${DOMAINE})" "" "Ajouter @ en TXT : v=spf1 -all (tant qu'aucun e-mail ne part de ${DOMAINE})."
fi

vu=$(q "_dmarc.${DOMAINE}" TXT | tr -d '"' | liste)
if echo "$vu" | grep -qi '^v=DMARC1'; then
  note OK "DMARC (TXT de _dmarc.${DOMAINE})" "$vu" ""
else
  note ERREUR "DMARC (TXT de _dmarc.${DOMAINE})" "$vu" "Ajouter _dmarc en TXT : v=DMARC1; p=reject"
fi

# 5. CAA : facultatif.
vu=$(q "$DOMAINE" CAA | liste)
if [ -z "$vu" ]; then
  note ATTENTION "CAA de ${DOMAINE} (facultatif)" "" "Facultatif : @ en CAA 0 issue \"letsencrypt.org\"."
elif echo "$vu" | grep -q 'letsencrypt.org'; then
  note OK "CAA de ${DOMAINE} (facultatif)" "$vu" ""
else
  note ERREUR "CAA de ${DOMAINE} (facultatif)" "$vu" "Le CAA doit autoriser letsencrypt.org, sinon ni GitHub ni Traefik n'obtiennent de certificat."
fi

# 6. HTTPS : certificats valides et bonnes réponses.
entete() { curl -sS -o /dev/null --max-time 15 -w '%{http_code} %{redirect_url}' "$1" 2>&1 | tr '\n' ' ' | sed 's/ *$//' | head -c 300; }

vu=$(entete "https://${DOMAINE}/")
if [ "${vu%% *}" = 200 ] && curl -sS --max-time 15 "https://${DOMAINE}/" 2>/dev/null | grep -q NautiLink; then
  note OK "Site https://${DOMAINE}/" "$vu" ""
else
  note ERREUR "Site https://${DOMAINE}/" "$vu" "GitHub → dépôt NautiLink → Settings → Pages : Custom domain ${DOMAINE}, attendre « DNS check successful », puis cocher « Enforce HTTPS » (certificat : jusqu'à une heure)."
fi

vu=$(curl -sS -o /dev/null --max-time 15 -w '%{http_code} %{redirect_url}' "http://${DOMAINE}/" 2>&1 | tr '\n' ' ' | sed 's/ *$//' | head -c 300)
case "$vu" in
  "301 https://${DOMAINE}/"*) note OK "http://${DOMAINE}/ renvoyé vers HTTPS" "$vu" "" ;;
  *) note ERREUR "http://${DOMAINE}/ renvoyé vers HTTPS" "$vu" "GitHub → dépôt NautiLink → Settings → Pages : cocher « Enforce HTTPS »." ;;
esac

vu=$(entete "https://www.${DOMAINE}/")
case "$vu" in
  "301 https://${DOMAINE}/"*|"200 "*) note OK "https://www.${DOMAINE}/ (renvoi vers le site)" "$vu" "" ;;
  *) note ERREUR "https://www.${DOMAINE}/ (renvoi vers le site)" "$vu" "Vérifier le CNAME de www ; GitHub en fait le renvoi une fois le domaine personnalisé validé." ;;
esac

APP="https://app.${DOMAINE}/nautilink/"
vu=$(entete "https://app.${DOMAINE}/")
case "$vu" in
  "30"[1278]" ${APP}"*) note OK "https://app.${DOMAINE}/ (renvoi vers ${APP}, même domaine)" "$vu" "" ;;
  "30"[1278]" ${APP_CIBLE}"*) note ERREUR "https://app.${DOMAINE}/ (renvoi vers ${APP}, même domaine)" "$vu" "Le domaine part encore vers ${PI} : console pi-appliance → NautiLink → Hébergement, vider « Domaines renvoyés vers le service », et installer le compose.yaml du dépôt (labels Traefik de app.${DOMAINE}, D-204)." ;;
  *) note ERREUR "https://app.${DOMAINE}/ (renvoi vers ${APP}, même domaine)" "$vu" "Installer le compose.yaml du dépôt dans la console pi-appliance (labels Traefik de app.${DOMAINE}, D-204) ; certificat obtenu dès que le DNS mène au Pi." ;;
esac

# 7. Application web servie sous app.<domaine>, sans en sortir.
for chemin in "" "api/sante" "connexion"; do
  vu=$(curl -sS -L -o /dev/null --max-time 20 -w '%{http_code} %{url_effective}' "https://app.${DOMAINE}/${chemin}" 2>&1 | tr '\n' ' ' | sed 's/ *$//' | head -c 300)
  case "$vu" in
    "200 ${APP}${chemin}") note OK "https://app.${DOMAINE}/${chemin} (servi sous app.${DOMAINE})" "$vu" "" ;;
    *) note ERREUR "https://app.${DOMAINE}/${chemin} (servi sous app.${DOMAINE})" "$vu" "La page doit arriver sur ${APP}${chemin} : compose.yaml du dépôt installé ? service NautiLink démarré (console pi-appliance) ?" ;;
  esac
done

# 7 bis. Adresse du Pi, utilisée par l'application mobile (API) : publication
# sous le chemin /nautilink/ (case de la console pi-appliance).
for chemin in "" "api/sante"; do
  vu=$(curl -sS -o /dev/null --max-time 20 -w '%{http_code}' "${APP_CIBLE}${chemin}" 2>&1 | tr '\n' ' ' | sed 's/ *$//' | head -c 300)
  if [ "$vu" = 200 ]; then
    note OK "${APP_CIBLE}${chemin} (application mobile)" "$vu" ""
  else
    note ERREUR "${APP_CIBLE}${chemin} (application mobile)" "$vu" "Installer le compose.yaml du dépôt dans la console pi-appliance (label Traefik de vdl.moulard.org/nautilink/, D-204) ; ou cocher « Ce service marche sous le chemin /nautilink/ »."
  fi
done

# 8. Version annoncée par le serveur, comparée à server/VERSION du dépôt.
sante=$(curl -sS -L --max-time 20 "https://app.${DOMAINE}/nautilink/api/sante" 2>/dev/null | tr -d '\n' | head -c 300)
champ() { echo "$sante" | sed -nE "s/.*\"$1\":\"([^\"]*)\".*/\\1/p"; }
vu="$(champ version) (build $(champ build))"
attendue=$(cat "$(dirname "$0")/../server/VERSION" 2>/dev/null)
if [ -n "$attendue" ] && [ "${vu%% *}" = "$attendue" ] && echo "$sante" | grep -q '"base":"ok"'; then
  note OK "Version du serveur (dépôt : ${attendue}), base jointe" "$vu" ""
else
  note ATTENTION "Version du serveur (dépôt : ${attendue:-?}), base jointe" "${sante:-pas de réponse}" "Redémarrer NautiLink dans la console pi-appliance pour prendre la dernière image ; une construction peut encore être en cours (workflow « Serveur »)."
fi

echo
if [ "$erreurs" -eq 0 ]; then
  bilan="Tout est en ordre pour ${DOMAINE}."
else
  bilan="${erreurs} erreur(s) pour ${DOMAINE}. Les changements DNS peuvent mettre jusqu'à quelques heures à se propager : relancer plus tard avant de corriger."
fi
echo "$bilan"

if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  {
    echo "## Domaine ${DOMAINE}"
    echo
    printf '%b' "$tableau"
    echo
    echo "$bilan"
    echo
    echo "Guide : [docs/etudes/domaine-nautilink.md](../blob/main/docs/etudes/domaine-nautilink.md)"
  } >> "$GITHUB_STEP_SUMMARY"
fi

[ "$erreurs" -eq 0 ]
