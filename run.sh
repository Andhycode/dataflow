#!/usr/bin/env bash
#
# Production runner DataFlow (native Linux, tanpa Docker).
# Build frontend, build backend, lalu jalankan API dengan APP_ENV=production
# dari direktori backend agar path ../frontend/dist tepat.
#
# Pemakaian (dari root repository):
#   ./run.sh           # lokal saja (http://127.0.0.1:8080/)
#   ./run.sh --share   # lokal + Cloudflare Quick Tunnel
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FRONTEND_DIR="${SCRIPT_DIR}/frontend"
BACKEND_DIR="${SCRIPT_DIR}/backend"
API_BIN="${BACKEND_DIR}/bin/api"

LOCAL_HOST="127.0.0.1"
LOCAL_PORT="8080"
LOCAL_URL="http://${LOCAL_HOST}:${LOCAL_PORT}/"
LOCAL_TARGET="http://${LOCAL_HOST}:${LOCAL_PORT}"

SHARE_MODE=0
BACKEND_PID=""
TUNNEL_PID=""
TUNNEL_LOG=""

fail() {
  echo "ERROR: $*" >&2
  exit 1
}

usage() {
  cat <<'EOF'
Pemakaian: ./run.sh [--share]
  (tanpa opsi)  Build lalu jalankan DataFlow production secara lokal.
  --share       Jalankan DataFlow lokal sekaligus Cloudflare Quick Tunnel.
  -h, --help    Tampilkan bantuan ini.
EOF
}

if (( $# > 1 )); then
  usage >&2
  fail "terlalu banyak argumen."
fi
if (( $# == 1 )); then
  case "$1" in
    --share) SHARE_MODE=1 ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; fail "opsi tidak dikenal: $1" ;;
  esac
fi

for cmd in node npm go; do
  command -v "${cmd}" >/dev/null 2>&1 || fail "dependency '${cmd}' tidak ditemukan di PATH."
done

if (( SHARE_MODE == 1 )) && ! command -v cloudflared >/dev/null 2>&1; then
  cat >&2 <<'EOF'
ERROR: cloudflared tidak ditemukan di PATH, sehingga mode --share tidak dapat dijalankan.

Instruksi instalasi (Linux x86_64/amd64, tanpa sudo):
  mkdir -p "$HOME/.local/bin"
  curl -L --fail -o "$HOME/.local/bin/cloudflared" \
    https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-amd64
  chmod +x "$HOME/.local/bin/cloudflared"
  export PATH="$HOME/.local/bin:$PATH"

Alternatif: pasang paket resmi Cloudflare untuk distribusi Linux Anda,
lalu pastikan perintah `cloudflared` tersedia di PATH.
EOF
  exit 1
fi

[[ -f "${FRONTEND_DIR}/package.json" ]] || fail "frontend/package.json tidak ditemukan."
[[ -f "${BACKEND_DIR}/go.mod" ]] || fail "backend/go.mod tidak ditemukan."
[[ -d "${FRONTEND_DIR}/node_modules" ]] || fail "frontend/node_modules belum ada. Jalankan sekali: cd frontend && npm ci"

if [[ ! -f "${BACKEND_DIR}/.env" ]]; then
  if [[ -z "${DATABASE_URL:-}" || -z "${JWT_SECRET:-}" ]]; then
    fail "backend/.env tidak ditemukan dan DATABASE_URL/JWT_SECRET tidak diset di environment. Salin dari backend/.env.example."
  fi
fi

print_url() {
  local label="$1"
  local url="$2"
  # Teks biasa sebagai fallback, lalu tautan OSC 8 yang bisa diklik di terminal.
  printf '%-12s: %s\n' "$label" "$url"
  printf '  klik      : \033]8;;%s\033\\%s\033]8;;\033\\\n' "$url" "$url"
}

stop_process() {
  local pid="$1"
  local timeout="${2:-5}"
  [[ -n "${pid}" ]] || return 0

  if kill -0 "${pid}" 2>/dev/null; then
    kill -TERM "${pid}" 2>/dev/null || true
    local ticks=0
    local max_ticks=$(( timeout * 10 ))
    while kill -0 "${pid}" 2>/dev/null && (( ticks < max_ticks )); do
      sleep 0.1
      ticks=$(( ticks + 1 ))
    done
    if kill -0 "${pid}" 2>/dev/null; then
      kill -KILL "${pid}" 2>/dev/null || true
    fi
  fi
  wait "${pid}" 2>/dev/null || true
}

cleanup() {
  local rc=$?
  trap - EXIT INT TERM

  if [[ -n "${TUNNEL_PID}" ]]; then
    stop_process "${TUNNEL_PID}" 3
    TUNNEL_PID=""
  fi
  if [[ -n "${BACKEND_PID}" ]]; then
    stop_process "${BACKEND_PID}" 15
    BACKEND_PID=""
  fi
  if [[ -n "${TUNNEL_LOG}" && -f "${TUNNEL_LOG}" ]]; then
    rm -f "${TUNNEL_LOG}"
  fi

  exit "${rc}"
}

wait_for_backend() {
  local deadline=$(( SECONDS + 20 ))
  while (( SECONDS < deadline )); do
    if ! kill -0 "${BACKEND_PID}" 2>/dev/null; then
      return 1
    fi
    if (exec 3<>"/dev/tcp/${LOCAL_HOST}/${LOCAL_PORT}") 2>/dev/null; then
      # Pastikan proses backend sendiri tetap hidup (bukan port milik proses lain
      # saat backend gagal bind).
      sleep 0.2
      kill -0 "${BACKEND_PID}" 2>/dev/null && return 0
      return 1
    fi
    sleep 0.2
  done
  return 1
}

detect_tunnel_url() {
  grep -Eoi 'https://[a-z0-9-]+\.trycloudflare\.com' "${TUNNEL_LOG}" 2>/dev/null | head -n 1 || true
}

echo "==> [1/3] Build frontend (npm run build)"
(cd "${FRONTEND_DIR}" && npm run build)

echo "==> [2/3] Build backend (go build)"
mkdir -p "${BACKEND_DIR}/bin"
(cd "${BACKEND_DIR}" && go build -o bin/api ./cmd/api)

if (( SHARE_MODE == 0 )); then
  echo "==> [3/3] Menjalankan DataFlow (APP_ENV=production, cwd=backend)"
  echo
  print_url "URL lokal" "${LOCAL_URL}"
  echo
  echo "Tekan Ctrl+C untuk menghentikan server dengan bersih."

  cd "${BACKEND_DIR}"
  export APP_ENV=production
  exec "${API_BIN}"
fi

trap cleanup EXIT
trap 'echo; echo "Sinyal berhenti diterima, menghentikan DataFlow dan tunnel..."; exit 0' INT TERM

echo "==> [3/3] Menjalankan backend dan Cloudflare Quick Tunnel"
(
  cd "${BACKEND_DIR}"
  export APP_ENV=production
  exec "${API_BIN}"
) &
BACKEND_PID=$!

if ! wait_for_backend; then
  if kill -0 "${BACKEND_PID}" 2>/dev/null; then
    echo "ERROR: backend tidak siap di ${LOCAL_URL} dalam batas waktu. Tunnel tidak dijalankan." >&2
  else
    echo "ERROR: backend gagal dimulai. Tunnel tidak dijalankan." >&2
  fi
  exit 1
fi

echo
echo "DataFlow lokal siap:"
print_url "URL lokal" "${LOCAL_URL}"

TUNNEL_LOG="$(mktemp "${TMPDIR:-/tmp}/dataflow-cloudflared.XXXXXX.log")" \
  || fail "gagal membuat temporary log cloudflared."

echo
echo "==> Menjalankan Cloudflare Quick Tunnel..."
cloudflared tunnel --url "${LOCAL_TARGET}" >"${TUNNEL_LOG}" 2>&1 &
TUNNEL_PID=$!

PUBLIC_URL=""
deadline=$(( SECONDS + 30 ))
while (( SECONDS < deadline )); do
  if ! kill -0 "${BACKEND_PID}" 2>/dev/null; then
    echo "ERROR: backend berhenti sebelum tunnel siap. Menghentikan tunnel." >&2
    exit 1
  fi
  PUBLIC_URL="$(detect_tunnel_url)"
  if [[ -n "${PUBLIC_URL}" ]]; then
    break
  fi
  if ! kill -0 "${TUNNEL_PID}" 2>/dev/null; then
    break
  fi
  sleep 0.2
done

if [[ -z "${PUBLIC_URL}" ]]; then
  if kill -0 "${TUNNEL_PID}" 2>/dev/null; then
    echo "ERROR: URL trycloudflare.com tidak terdeteksi dalam 30 detik. Menghentikan cloudflared." >&2
  else
    echo "ERROR: Cloudflare Quick Tunnel gagal dimulai." >&2
  fi
  if [[ -s "${TUNNEL_LOG}" ]]; then
    echo "--- output cloudflared terakhir ---" >&2
    tail -n 10 "${TUNNEL_LOG}" >&2 || true
    echo "----------------------------------" >&2
  fi
  stop_process "${TUNNEL_PID}" 3
  TUNNEL_PID=""
  echo "Aplikasi lokal tetap berjalan di ${LOCAL_URL}" >&2
else
  echo
  echo "Cloudflare Quick Tunnel aktif:"
  print_url "URL publik" "${PUBLIC_URL}"
  echo
  echo "PERINGATAN: URL Quick Tunnel bersifat publik bagi siapa pun yang memilikinya."
  echo "            Ini bukan autentikasi; tetap gunakan login aplikasi dan jangan pakai data sensitif."
fi

echo
echo "Tekan Ctrl+C untuk menghentikan DataFlow dan tunnel."

while kill -0 "${BACKEND_PID}" 2>/dev/null; do
  if [[ -n "${TUNNEL_PID}" ]] && ! kill -0 "${TUNNEL_PID}" 2>/dev/null; then
    wait "${TUNNEL_PID}" 2>/dev/null || true
    TUNNEL_PID=""
    echo "PERINGATAN: tunnel Cloudflare berhenti; aplikasi lokal tetap berjalan di ${LOCAL_URL}" >&2
  fi
  sleep 0.5
done

backend_rc=0
wait "${BACKEND_PID}" || backend_rc=$?
BACKEND_PID=""
echo "ERROR: backend berhenti tak terduga (exit ${backend_rc})." >&2
exit 1
