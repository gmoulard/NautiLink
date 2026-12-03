#!/usr/bin/env bash
# Écrit « true » si la construction du commit courant doit être publiée dans
# une release GitHub, « false » sinon (D-228) : une release seulement quand le
# code de l'application (app/) a changé depuis la dernière release, pas pour
# un changement du seul mémo, du site, des workflows ou des fichiers .md de
# app/ (documentation).
#
# Dernière release : étiquette app-v<version>-<build> au build le plus élevé
# (dépôt cloné en entier, étiquettes comprises). Si elle est déjà sur le commit
# courant, l'autre workflow d'application vient de la créer : « true », pour y
# ajouter son fichier. Aucune release : « true ».
set -euo pipefail

derniere=$(git tag -l 'app-v*' | sort -t- -k3,3 -n -r | head -n 1)
if [ -z "$derniere" ]; then
  echo true; exit 0
fi
if [ "$(git rev-list -n 1 "$derniere")" = "$(git rev-parse HEAD)" ]; then
  echo true; exit 0
fi
if git diff --quiet "$derniere" HEAD -- app/ ':(exclude,glob)app/**/*.md'; then
  echo "Aucun changement de app/ depuis $derniere : pas de release" >&2
  echo false
else
  echo "app/ changé depuis $derniere : release" >&2
  echo true
fi
