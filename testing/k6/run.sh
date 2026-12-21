#!/usr/bin/env bash
#
# Runner reproduzibel untuk benchmark k6 DataFlow.
# Wajib: BASE_URL, EMAIL, PASSWORD (password tidak di-commit).
# Contoh:
#   export BASE_URL=http://127.0.0.1:8081
#   export EMAIL=user@example.com
#   export PASSWORD="$(cat /path/to/secret)"
#   ./testing/k6/run.sh smoke
#   ./testing/k6/run.sh load5
#   ./testing/k6/run.sh load10   # hanya jika resource aman
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCENARIO="${1:-smoke}"
export BASE_URL="${BASE_URL:-http://127.0.0.1:8081}"
export MAX_PAGES="${MAX_PAGES:-5}"

if [[ -z "${EMAIL:-}" || -z "${PASSWORD:-}" ]]; then
  echo "ERROR: EMAIL dan PASSWORD harus di-set (jangan di-commit)." >&2
  exit 2
fi

if ! command -v k6 >/dev/null 2>&1; then
  echo "ERROR: k6 tidak ditemukan di PATH." >&2
  exit 2
fi

echo "== DataFlow k6 ${SCENARIO} =="
echo "BASE_URL=${BASE_URL}"
echo "MAX_PAGES=${MAX_PAGES}"
echo "EMAIL=${EMAIL}"
echo

exec k6 run \
  --env SCENARIO="${SCENARIO}" \
  --env BASE_URL="${BASE_URL}" \
  --env EMAIL="${EMAIL}" \
  --env PASSWORD="${PASSWORD}" \
  --env MAX_PAGES="${MAX_PAGES}" \
  "${SCRIPT_DIR}/dataflow-load.js"