#!/usr/bin/env bash
# scripts/verify.sh - Full verification suite for tokensheep-newapi
# Used by dev-pm and worker agents to ensure baseline red-to-green compliance.
set -euo pipefail

# Prefer nvm Node 22 when present: Homebrew Node 26 installs a global
# `localStorage` that shadows jsdom's, breaking web unit tests.
NODE22_BIN="$HOME/.nvm/versions/node/v22.21.0/bin"
if [ -d "$NODE22_BIN" ]; then
  export PATH="$HOME/.bun/bin:$NODE22_BIN:/opt/homebrew/bin:/usr/local/bin:$PATH"
else
  export PATH="$HOME/.bun/bin:/opt/homebrew/bin:/usr/local/bin:$PATH"
fi

# `C`/`POSIX`/unset locales make Node's Intl format currency with a space
# ("$ 0.6"), while the web tests and existing snapshots expect "$0.6".
case "${LANG:-}" in
  "" | C | POSIX) export LANG=en_US.UTF-8 ;;
esac
case "${LC_ALL:-}" in
  "" | C | POSIX) export LC_ALL=en_US.UTF-8 ;;
esac

# jsdom workers are memory- and CPU-heavy: the default (ncpu-1) fan-out makes
# several 5s UI tests time out on a loaded machine. Two stays stable; override
# with VITEST_MAX_WORKERS when the box is idle.
export VITEST_MAX_WORKERS="${VITEST_MAX_WORKERS:-2}"

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

MODE="${1:-all}"

echo "=================================================="
echo " Running tokensheep-newapi verification (mode: $MODE)"
echo " Repo: $REPO_ROOT"
echo "=================================================="

# Step 0: Ensure embedded frontend placeholder exists
if [ ! -f "web/dist/index.html" ]; then
  echo "--> Ensuring embedded placeholder: web/dist/index.html"
  mkdir -p "web/dist"
  printf '<!DOCTYPE html><html><head><meta charset="utf-8"><title>Tokensheep API</title></head><body><div id="root">Tokensheep API placeholder</div></body></html>\n' > "web/dist/index.html"
fi

verify_backend() {
  echo ""
  echo "==> 1. Testing root Go module..."
  root_module=$(GOWORK=off go list -m)
  root_packages=$(GOWORK=off go list -e ./... | grep -vxF "$root_module")
  GOWORK=off go test $root_packages

  echo ""
  echo "==> 2. Building & testing independent relaykit module..."
  (
    cd relaykit
    GOWORK=off go build ./...
    GOWORK=off go test ./...
  )

  echo ""
  echo "==> 3. Verifying Go binary build..."
  go build -o /dev/null .
  echo "Backend tests & build passed cleanly!"
}

verify_frontend() {
  echo ""
  echo "==> 4. Verifying frontend (web/)..."
  if ! command -v bun >/dev/null 2>&1; then
    echo "Error: bun not found in PATH." >&2
    exit 1
  fi

  (
    cd web
    echo "--> Running TypeScript typecheck (tsgo -b)..."
    bun run typecheck

    if [ "$MODE" != "quick" ]; then
      echo "--> Running Vitest unit tests..."
      bun run test
    else
      echo "--> Skipping Vitest in quick mode."
    fi
  )
  echo "Frontend checks passed cleanly!"
}

case "$MODE" in
  backend|go)
    verify_backend
    ;;
  frontend|web)
    verify_frontend
    ;;
  all|quick)
    verify_backend
    verify_frontend
    ;;
  *)
    echo "Usage: $0 [all|quick|backend|frontend]"
    exit 1
    ;;
esac

echo ""
echo "=================================================="
echo " All verifications PASSED for tokensheep-newapi!"
echo "=================================================="
