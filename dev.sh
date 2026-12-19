#!/usr/bin/env bash
# Development mode: runs backend (:8787) + traffic proxy (:8788) alongside frontend dev server (:5173).
# Frontend proxies /api to the backend; press Ctrl-C to stop both.
#
# For single-binary (embedded frontend) mode, see the "Single Binary" section in README.md.
set -euo pipefail
cd "$(dirname "$0")"

# Terminate all child processes in this process group on exit (backend + frontend).
cleanup() { kill 0 2>/dev/null || true; }
trap cleanup EXIT INT TERM

# Backend (plain go run without embedded frontend); concurrent worker count is configured in System Settings.
go run ./cmd/artex -addr :8787 -proxy 127.0.0.1:8788 &

# Frontend hot-reload dev server (/api proxied to :8787).
( cd web && npm run dev ) &

echo "[dev] Backend :8787 / Proxy :8788 / Frontend http://localhost:5173  (Ctrl-C to exit)"
wait
