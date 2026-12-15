#!/usr/bin/env bash
# Download, verify and start the optional code execution sandbox on demand.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

[ -f .env ] || { echo "Install the stack first." >&2; exit 1; }
[ -f deploy/release.env ] || { echo "missing deploy/release.env" >&2; exit 1; }
[ -f deploy/SHA256SUMS-code-runner ] || { echo "missing deploy/SHA256SUMS-code-runner" >&2; exit 1; }
command -v docker >/dev/null 2>&1 || { echo "Docker is required." >&2; exit 1; }
command -v curl >/dev/null 2>&1 || { echo "curl is required." >&2; exit 1; }

# Generated and validated by the release workflow.
# shellcheck disable=SC1091
. deploy/release.env

asset="${CODE_RUNNER_ASSET:-}"
[ -n "$asset" ] || { echo "CODE_RUNNER_ASSET is missing from deploy/release.env" >&2; exit 1; }

cache="$ROOT/.release-images"
mkdir -p "$cache"
destination="$cache/$asset"
if [ ! -f "$destination" ]; then
  url="https://github.com/${RELEASE_REPO}/releases/download/${RELEASE_TAG}/${asset}"
  echo "downloading $asset"
  curl -fL --retry 5 --retry-all-errors --retry-delay 2 -o "$destination" "$url"
fi

echo "verifying $asset"
(cd "$cache" && sha256sum -c "$ROOT/deploy/SHA256SUMS-code-runner")

echo "loading $asset"
gunzip -c "$destination" | docker load

make code-runner-up
