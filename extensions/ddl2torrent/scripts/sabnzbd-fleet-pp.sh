#!/usr/bin/env bash
# SABnzbd post-processing script → Fleet NZB Bridge webhook.
# Configure in SABnzbd → Scripts, and set env (or edit defaults below):
#   FLEET_HOOK_URL    e.g. http://127.0.0.1:8080/api/v1/hooks/org.fleet.ddl2torrent
#   FLEET_HOOK_TOKEN  webhook token (sent as Authorization: Bearer)
#
# SABnzbd passes: $1=final dir, $2=nzb name, $3=job name, $5=category (classic PP API).

set -euo pipefail

FLEET_HOOK_URL="${FLEET_HOOK_URL:-}"
FLEET_HOOK_TOKEN="${FLEET_HOOK_TOKEN:-}"
if [[ -z "${FLEET_HOOK_URL}" ]]; then
  echo "FLEET_HOOK_URL is required" >&2
  exit 1
fi
if [[ -z "${FLEET_HOOK_TOKEN}" ]]; then
  echo "FLEET_HOOK_TOKEN is required" >&2
  exit 1
fi

FINAL_DIR="${1:-}"
NZB_NAME="${2:-}"
JOB_NAME="${3:-}"
CATEGORY="${5:-}"

if [[ -z "${FINAL_DIR}" ]]; then
  echo "final directory argument missing" >&2
  exit 1
fi

NAME="${JOB_NAME:-${NZB_NAME}}"
if [[ -z "${NAME}" ]]; then
  NAME="$(basename "${FINAL_DIR}")"
fi

PAYLOAD=$(printf '%s' "{
  \"source\": \"sabnzbd\",
  \"path\": $(python3 -c 'import json,sys; print(json.dumps(sys.argv[1]))' "${FINAL_DIR}"),
  \"name\": $(python3 -c 'import json,sys; print(json.dumps(sys.argv[1]))' "${NAME}"),
  \"nzbName\": $(python3 -c 'import json,sys; print(json.dumps(sys.argv[1]))' "${NZB_NAME}"),
  \"category\": $(python3 -c 'import json,sys; print(json.dumps(sys.argv[1]))' "${CATEGORY}")
}")

curl -fsS -X POST \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${FLEET_HOOK_TOKEN}" \
  -d "${PAYLOAD}" \
  "${FLEET_HOOK_URL}"
