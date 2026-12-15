#!/usr/bin/env bash
# Validate deploy/domains.env and print the backend .env assignments derived
# from it. Output is one KEY=VALUE per line; diagnostics go to stderr.
set -euo pipefail

file="${1:-}"
[ -n "$file" ] || { echo "usage: render-domains.sh <domains.env>" >&2; exit 2; }
[ -f "$file" ] || { echo "domains file not found: $file" >&2; exit 1; }

declare -A domains=()
while IFS= read -r raw || [[ -n "$raw" ]]; do
  line="${raw%$'\r'}"
  [[ "$line" =~ ^[[:space:]]*$ ]] && continue
  [[ "$line" =~ ^[[:space:]]*# ]] && continue
  [[ "$line" == export\ * ]] && line="${line#export }"
  [[ "$line" == *=* ]] || { echo "invalid line in $file: $line" >&2; exit 1; }
  key="${line%%=*}"
  value="${line#*=}"
  key="${key#"${key%%[![:space:]]*}"}"
  key="${key%"${key##*[![:space:]]}"}"
  value="${value#"${value%%[![:space:]]*}"}"
  value="${value%"${value##*[![:space:]]}"}"
  [[ "$key" =~ ^[A-Z][A-Z0-9_]*$ ]] || { echo "invalid key in $file: $key" >&2; exit 1; }
  domains["$key"]="$value"
done < "$file"

required=(PARENT_DOMAIN WORKSPACE_HOST API_HOST MQTT_HOST COLLAB_HOST FILES_HOST RTC_HOST TURN_HOST TRAEFIK_HOST)
for key in "${required[@]}"; do
  value="${domains[$key]:-}"
  [ -n "$value" ] || { echo "missing $key in $file" >&2; exit 1; }
  [[ "$value" =~ ^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$ ]] || {
    echo "$key is not a lowercase FQDN without scheme, port or path: $value" >&2
    exit 1
  }
  [ "${#value}" -le 253 ] || { echo "$key is longer than 253 characters" >&2; exit 1; }
  [[ "${value,,}" != *onecamp* ]] || { echo "$key must not contain the upstream product name: $value" >&2; exit 1; }
done

parent="${domains[PARENT_DOMAIN]}"
declare -A seen=()
for key in WORKSPACE_HOST API_HOST MQTT_HOST COLLAB_HOST FILES_HOST RTC_HOST TURN_HOST TRAEFIK_HOST; do
  host="${domains[$key]}"
  [[ "$host" == *".$parent" ]] || { echo "$key must be a subdomain of $parent: $host" >&2; exit 1; }
  [ -z "${seen[$host]:-}" ] || { echo "duplicate hostname: $host" >&2; exit 1; }
  seen["$host"]=1
done

workspace="${domains[WORKSPACE_HOST]}"
api="${domains[API_HOST]}"
mqtt="${domains[MQTT_HOST]}"
collab="${domains[COLLAB_HOST]}"
files="${domains[FILES_HOST]}"
rtc="${domains[RTC_HOST]}"
turn="${domains[TURN_HOST]}"
traefik="${domains[TRAEFIK_HOST]}"

cat <<EOF
PARENT_DOMAIN=$parent
WORKSPACE_HOST=$workspace
API_HOST=$api
MQTT_HOST=$mqtt
COLLAB_HOST=$collab
FILES_HOST=$files
RTC_HOST=$rtc
TURN_HOST=$turn
TRAEFIK_HOST=$traefik
BACKEND_DOMAIN=$api
FE_DOMAIN=$parent
FE_HOST_DOMAIN=$workspace
EMQX_WS_DOMAIN=$mqtt
MINO_DOMAIN=$files
collab_WS_DOMAIN=$collab
LIVEKIT_DOMAIN=$rtc
TURN_DOMAIN=$turn
TRAEFIK_DOMAIN=$traefik
MINIO_HOST=$files
MINIO_SSL=true
MQTT_DOMAIN=$mqtt
MQTT_WS_URL=wss://$mqtt/mqtt
ALLOWED_DOMAINS=$parent
EOF
