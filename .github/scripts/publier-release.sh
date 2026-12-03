#!/usr/bin/env bash
# Publie les fichiers de l'application dans la release GitHub de leur
# construction (D-228), pour les workflows « AppAndroidAPK » et « AppIphoneIPA ».
#
#   publier-release.sh <dossier>   fichiers *.apk ou *.ipa du dossier
#
# Variables : VERSION (version de app/pubspec.yaml), BUILD (nombre de commits
# de main, le même pour l'APK et l'IPA d'un commit, D-217), GITHUB_SHA,
# GH_REPO, GH_TOKEN (droit contents: write), RUN_URL (exécution, pour les notes).
#
# Release « Application <version> (build <build>) », étiquette
# app-v<version>-<build> sur le commit construit : le premier des deux
# workflows la crée, le second y ajoute son fichier. Elle est marquée « latest »
# sauf si une release d'un build plus récent l'est déjà. SHA256SUMS.txt est
# recalculé sur tous les .apk et .ipa de la release. Les deux workflows ne
# passent pas en même temps sur une même étiquette (concurrence du job
# « release »).
set -euo pipefail

dossier=${1:?dossier des fichiers}
: "${VERSION:?}" "${BUILD:?}" "${GITHUB_SHA:?}" "${GH_REPO:?}"
etiquette="app-v$VERSION-$BUILD"
titre="Application $VERSION (build $BUILD)"

shopt -s nullglob
fichiers=("$dossier"/*.apk "$dossier"/*.ipa)
if [ ${#fichiers[@]} -eq 0 ]; then
  echo "::error::Aucun fichier .apk ou .ipa dans $dossier"
  exit 1
fi

# Build de la release « latest » actuelle (aucune : 0).
dernier=$(gh release view --json tagName --jq .tagName 2>/dev/null || true)
dernier_build=0
if [[ "$dernier" =~ ^app-v.+-([0-9]+)$ ]]; then
  dernier_build=${BASH_REMATCH[1]}
fi

if gh release view "$etiquette" >/dev/null 2>&1; then
  echo "Release $etiquette déjà créée : fichiers ajoutés"
else
  notes="Version $VERSION, build $BUILD, construite à partir du commit $GITHUB_SHA.

Installation sur Android et sur iPhone : section « Télécharger et installer l'application mobile » du README (https://github.com/$GH_REPO#télécharger-et-installer-lapplication-mobile).

Empreintes SHA-256 : SHA256SUMS.txt. Construction : ${RUN_URL:-}"
  if [ "$BUILD" -ge "$dernier_build" ]; then latest=--latest; else latest=--latest=false; fi
  # Création concurrente par l'autre workflow : la release existe alors.
  gh release create "$etiquette" --target "$GITHUB_SHA" --title "$titre" --notes "$notes" "$latest" \
    || gh release view "$etiquette" >/dev/null
  echo "Release $etiquette créée ($latest)"
fi

gh release upload "$etiquette" "${fichiers[@]}" --clobber

# Empreintes de tous les fichiers de la release (les siens et ceux de l'autre workflow).
sommes=$(mktemp -d)
cp "${fichiers[@]}" "$sommes/"
gh release download "$etiquette" -D "$sommes" -p '*.apk' -p '*.ipa' --skip-existing
(cd "$sommes" && sha256sum -- *.apk *.ipa 2>/dev/null > SHA256SUMS.txt || true; cat SHA256SUMS.txt)
gh release upload "$etiquette" "$sommes/SHA256SUMS.txt" --clobber
rm -rf "$sommes"
echo "https://github.com/$GH_REPO/releases/tag/$etiquette"
