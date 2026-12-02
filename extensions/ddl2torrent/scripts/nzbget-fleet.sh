#!/usr/bin/env bash
# NZBGet extension / notification script → Fleet NZB Bridge webhook.
# Set in NZBGet (ScriptDir) and configure:
#   FLEET_HOOK_URL    e.g. http://127.0.0.1:8080/api/v1/hooks/org.fleet.ddl2torrent
#   FLEET_HOOK_TOKEN  webhook token (sent as Authorization: Bearer)
#
# NZBGet exports NZBPP_* / NZBNP_* style variables depending on event.
# This script handles post-process (NZBPP_DIRECTORY) and falls back to NZBNA_DIRECTORY.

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

FINAL_DIR="${NZBPP_DIRECTORY:-${NZBNA_DIRECTORY:-}}"
NAME="${NZBPP_NZBNAME:-${NZBNA_NZBNAME:-}}"
CATEGORY="${NZBPP_CATEGORY:-${NZBNA_CATEGORY:-}}"

if [[ -z "${FINAL_DIR}" ]]; then
  echo "NZBGet directory env missing" >&2
  exit 1
fi
if [[ -z "${NAME}" ]]; then
  NAME="$(basename "${FINAL_DIR}")"
fi

PAYLOAD=$(printf '%s' "{
  \"source\": \"nzbget\",
  \"path\": $(python3 -c 'import json,sys; print(json.dumps(sys.argv[1]))' "${FINAL_DIR}"),
  \"name\": $(python3 -c 'import json,sys; print(json.dumps(sys.argv[1]))' "${NAME}"),
  \"category\": $(python3 -c 'import json,sys; print(json.dumps(sys.argv[1]))' "${CATEGORY}")
}")

curl -fsS -X POST \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${FLEET_HOOK_TOKEN}" \
  -d "${PAYLOAD}" \
  "${FLEET_HOOK_URL}"
