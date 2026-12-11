#!/usr/bin/env bash
# ADR-076 local test step: manovaspace/ci ci/prepush.sh calls this with the pushed ranges as args.
# Runs the fast CI checks for the paths the push changes: TypeScript (check:ui, typecheck, test, selfcheck)
# when a path outside apps/api/ changed, and gofmt, go vet and go test for apps/api when apps/api/
# changed. Never installs, never reaches the network; build, database, vulnerability and
# migration checks stay in CI.
#
# Usage: scripts/prepush.sh <range> [<range>...]
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

changed=""
for range in "$@"; do
  words=()
  read -r -a words <<<"$range" || true
  changed+="$(git log --name-only --pretty=format: "${words[@]}")"$'\n'
done
changed="$(sed '/^$/d' <<<"$changed" | sort -u)"

ts=false
go=false
while IFS= read -r f; do
  [[ -n "$f" ]] || continue
  case "$f" in
    apps/api/openapi/*) ts=true ;;
    apps/api/*) go=true ;;
    *) ts=true ;;
  esac
done <<<"$changed"

if [[ "$ts" == true ]]; then
  if [[ ! -d node_modules ]]; then
    echo "prepush: node_modules missing, skipping TypeScript checks (run bun install to test locally)"
  else
    echo "==> bun run check:ui"
    bun run check:ui
    echo "==> bun run typecheck"
    bun run typecheck
    echo "==> bun run test"
    bun run test
    echo "==> bun run selfcheck"
    bun run selfcheck
  fi
fi

if [[ "$go" == true ]]; then
  if [[ -z "${GOTMPDIR:-}" ]]; then
    # /tmp is a small tmpfs on the dev host; link steps need disk.
    GOTMPDIR="${XDG_CACHE_HOME:-$HOME/.cache}/go-tmp"
    mkdir -p "$GOTMPDIR"
    export GOTMPDIR
  fi
  cd apps/api
  echo "==> gofmt"
  unformatted="$(gofmt -l .)"
  if [[ -n "$unformatted" ]]; then
    echo "prepush: gofmt found unformatted files:" >&2
    printf '%s\n' "$unformatted" >&2
    exit 1
  fi
  echo "==> GOWORK=off go vet ./..."
  GOWORK=off go vet ./...
  if command -v golangci-lint >/dev/null 2>&1; then
    echo "==> GOWORK=off golangci-lint run ./..."
    GOWORK=off golangci-lint run ./...
  fi
  echo "==> GOWORK=off go test ./..."
  GOWORK=off go test ./...
fi

if [[ "$ts" == false && "$go" == false ]]; then
  echo "prepush: no TypeScript or Go paths changed, nothing to test"
fi
