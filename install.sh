#!/usr/bin/env bash
# ARTEX installer: compile and run locally (requires an existing PostgreSQL instance)
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)"

info(){ printf '\033[36m[*]\033[0m %s\n' "$*"; }
ok(){   printf '\033[32m[+]\033[0m %s\n' "$*"; }
warn(){ printf '\033[33m[!]\033[0m %s\n' "$*"; }
die(){  printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }
ask(){  local p="$1" d="${2:-}" a; read -rp "$p${d:+ [$d]}: " a; echo "${a:-$d}"; }

echo "=============================="
echo "  ARTEX Install (Local Build)"
echo "=============================="

# ── Database Connection (requires existing PostgreSQL) ───
DB_HOST="$(ask 'Database host' 127.0.0.1)"
DB_PORT="$(ask 'Database port' 5432)"
DB_USER="$(ask 'Database user' artex)"
DB_PASS="$(ask 'Database password' '')"
DB_NAME="$(ask 'Database name' artex)"
DB_SSL="$(ask 'sslmode (disable/require)' disable)"

# ── Generate config.json ─────────────────────────────────
cat > config.json <<JSON
{
  "database": {
    "host": "${DB_HOST}",
    "port": ${DB_PORT},
    "user": "${DB_USER}",
    "password": "${DB_PASS}",
    "dbname": "${DB_NAME}",
    "sslmode": "${DB_SSL}"
  }
}
JSON
ok "Generated config.json"

# ── Environment Check & Build ────────────────────────────
command -v go >/dev/null 2>&1 || die "Go not found; please install Go (>=1.26): https://go.dev/dl/"
ok "Go: $(go version)"

# Embedding the frontend requires npm to build static assets
if command -v npm >/dev/null 2>&1; then
  info "Building frontend static assets..."
  ( cd web && npm ci && npm run build:static )
  rm -rf server/webui/dist && cp -r web/out server/webui/dist
  info "Building single binary with embedded frontend..."
  CGO_ENABLED=0 go build -tags embedui -trimpath -o artex ./cmd/artex
else
  warn "npm not found: building backend WITHOUT embedded frontend (run 'cd web && npm run dev' separately)"
  CGO_ENABLED=0 go build -o artex ./cmd/artex
fi
ok "Build complete -> ./artex"

info "Starting... (Ctrl-C to exit)"
./artex
