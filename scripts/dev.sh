#!/usr/bin/env bash
# scripts/dev.sh - Local development runner for tokensheep-newapi
# Starts Go backend API and React frontend dev server with graceful shutdown.
set -euo pipefail

export PATH="$HOME/.bun/bin:/opt/homebrew/bin:/usr/local/bin:$PATH"

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

PORT="${DEV_WEB_PORT:-5173}"
MODE="${1:-all}"

# Ensure embedded frontend placeholder exists
if [ ! -f "web/dist/index.html" ]; then
  mkdir -p "web/dist"
  printf '<!DOCTYPE html><html><head><meta charset="utf-8"><title>Tokensheep API</title></head><body><div id="root">Tokensheep API placeholder</div></body></html>\n' > "web/dist/index.html"
fi

start_api() {
  echo "--> Starting API server (go run main.go)..."
  go run main.go
}

start_web() {
  echo "--> Starting Web frontend (http://localhost:$PORT)..."
  cd web
  if [ ! -d "node_modules" ]; then
    bun install
  fi
  bun run dev -- --host 0.0.0.0 --port "$PORT"
}

case "$MODE" in
  api|backend)
    start_api
    ;;
  web|frontend)
    start_web
    ;;
  all)
    echo "Starting both backend API and frontend dev servers..."
    trap 'kill $(jobs -p) 2>/dev/null || true' EXIT SIGINT SIGTERM
    start_api &
    API_PID=$!
    start_web &
    WEB_PID=$!
    wait $API_PID $WEB_PID
    ;;
  *)
    echo "Usage: $0 [all|api|web]"
    exit 1
    ;;
esac
