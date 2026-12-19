#!/usr/bin/env bash
# ARTEX updater: rebuild binary locally.
# No manual DB migration needed — artex idempotently runs schema.sql on every startup
# (including ADD COLUMN / CREATE INDEX IF NOT EXISTS), so "restart = migrate".
# Data (./data, ./skills) is unaffected.
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)"

info(){ printf '\033[36m[*]\033[0m %s\n' "$*"; }
ok(){   printf '\033[32m[+]\033[0m %s\n' "$*"; }
warn(){ printf '\033[33m[!]\033[0m %s\n' "$*"; }
die(){  printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }
ask(){  local p="$1" d="${2:-}" a; read -rp "$p${d:+ [$d]}: " a; echo "${a:-$d}"; }

# ── Optional: Pull latest code ───────────────────────────
sync_repo(){
  [ -d .git ] && command -v git >/dev/null 2>&1 || { warn "Not a git working tree, skipping git pull"; return; }
  [ "$(ask 'Pull latest code (git pull --ff-only)? (y/n)' y)" = y ] || return
  if ! git pull --ff-only; then
    warn "git pull could not fast-forward (local changes or diverged branch) — resolve manually and retry; continuing with current code"
  fi
}

echo "=============================="
echo "  ARTEX Update (Local Build)"
echo "=============================="

command -v go >/dev/null 2>&1 || die "Go not found; please install Go (>=1.26): https://go.dev/dl/"
[ -f config.json ] || warn "config.json not found — for first-time setup, use ./install.sh instead"
ok "Go: $(go version)"

sync_repo

if command -v npm >/dev/null 2>&1; then
  info "Rebuilding frontend static assets..."
  ( cd web && npm ci && npm run build:static )
  rm -rf server/webui/dist && cp -r web/out server/webui/dist
  info "Rebuilding single binary with embedded frontend..."
  CGO_ENABLED=0 go build -tags embedui -trimpath -o artex ./cmd/artex
else
  warn "npm not found: building backend WITHOUT embedded frontend (run 'cd web && npm run dev' separately)"
  CGO_ENABLED=0 go build -o artex ./cmd/artex
fi
ok "Build complete -> ./artex"
warn "Restart any running artex process for changes to take effect (schema migrates automatically on startup)"
