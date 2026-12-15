#!/usr/bin/env bash
# Install or upgrade a self-hosted deployment from the prebuilt GitHub Release
# assets. Fresh install:  ./install-release.sh admin@example.com
# Upgrade: unpack the new bundle over the existing install directory and run
#          the same command again.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

EMAIL_ARG="${1:-${EMAIL:-}}"
if [ -z "$EMAIL_ARG" ]; then
  echo "usage: ./install-release.sh <admin-email>" >&2
  exit 2
fi

[ -f deploy/release.env ] || { echo "missing deploy/release.env" >&2; exit 1; }
[ -f deploy/images.env ] || { echo "missing deploy/images.env" >&2; exit 1; }
[ -f deploy/SHA256SUMS ] || { echo "missing deploy/SHA256SUMS" >&2; exit 1; }
command -v docker >/dev/null 2>&1 || { echo "Docker is required and was not found in PATH." >&2; exit 1; }
command -v curl >/dev/null 2>&1 || { echo "curl is required to download release images." >&2; exit 1; }

# Generated and validated by the release workflow: scalar values and an array.
# shellcheck disable=SC1091
. deploy/release.env

CACHE="$ROOT/.release-images"
mkdir -p "$CACHE"

for asset in "${ASSET_NAMES[@]}"; do
  destination="$CACHE/$asset"
  if [ ! -f "$destination" ]; then
    url="https://github.com/${RELEASE_REPO}/releases/download/${RELEASE_TAG}/${asset}"
    echo "downloading $asset"
    curl -fL --retry 5 --retry-all-errors --retry-delay 2 -o "$destination" "$url"
  fi
done

echo "verifying image archives"
(cd "$CACHE" && sha256sum -c "$ROOT/deploy/SHA256SUMS")

for asset in "${ASSET_NAMES[@]}"; do
  echo "loading $asset"
  gunzip -c "$CACHE/$asset" | docker load
done

if [ -f .env ]; then
  echo "existing installation detected; applying updates"
  make apply-domains apply-images
  make update REBUILD=1
else
  echo "fresh installation"
  make install EMAIL="$EMAIL_ARG"
fi
