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

if git rev-parse --verify origin/main >/dev/null 2>&1; then
  merge_base="$(git merge-base HEAD origin/main 2>/dev/null || true)"
  if [[ -n "$merge_base" ]]; then
    behind="$(git rev-list --count "${merge_base}..origin/main" 2>/dev/null || echo 0)"
    if (( behind > 0 )); then
      echo "prepush: warning: branch base is ${behind} commit(s) behind local origin/main (${merge_base:0:8}); rebase onto origin/main if PR conflicts" >&2
    fi
  fi
fi

changed=""
for range in "$@"; do
  words=()
  read -r -a words <<<"$range" || true
  changed+="$(git log --name-only --pretty=format: "${words[@]}")"$'\n'
done
changed="$(sed '/^$/d' <<<"$changed" | sort -u)"

ts=false
go=false
seed_db=false
while IFS= read -r f; do
  [[ -n "$f" ]] || continue
  case "$f" in
    apps/api/openapi/*) ts=true ;;
    apps/api/cmd/seed/*|apps/api/internal/platform/migrations/*|apps/api/internal/modules/*|apps/api/internal/app/*)
      go=true
      seed_db=true
      ;;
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

  if [[ "$seed_db" == true ]]; then
    if [[ -n "${FALAK_TEST_DATABASE_URL:-}" ]]; then
      echo "==> GOWORK=off go test -count=1 ./cmd/seed/..."
      GOWORK=off go test -count=1 ./cmd/seed/...
    elif command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1 && docker image inspect postgres:18-alpine >/dev/null 2>&1; then
      pg_name="falak-prepush-pg-$$"
      cleanup_pg() { docker rm -fv "$pg_name" >/dev/null 2>&1 || true; }
      trap cleanup_pg EXIT
      docker run -d --name "$pg_name" -p 127.0.0.1::5432 \
        -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=falak_test \
        postgres:18-alpine >/dev/null
      pg_port="$(docker port "$pg_name" 5432/tcp | head -n 1 | sed 's/.*://')"
      for _ in $(seq 30); do
        if docker logs "$pg_name" 2>&1 | grep -q "PostgreSQL init process complete" && \
           docker exec "$pg_name" pg_isready -h 127.0.0.1 -U postgres -d falak_test >/dev/null 2>&1; then
          break
        fi
        sleep 1
      done
      echo "==> GOWORK=off go test -count=1 ./cmd/seed/... (ephemeral postgres:18-alpine)"
      FALAK_TEST_DATABASE_URL="postgres://postgres:postgres@127.0.0.1:${pg_port}/falak_test?sslmode=disable" \
        FALAK_TEST_ALLOW_DB_RESET=true \
        GOWORK=off go test -count=1 ./cmd/seed/...
      cleanup_pg
      trap - EXIT
    else
      echo "prepush: skipping DB-backed cmd/seed check (set FALAK_TEST_DATABASE_URL or pull postgres:18-alpine)"
    fi
  fi
fi

if [[ "$ts" == false && "$go" == false ]]; then
  echo "prepush: no TypeScript or Go paths changed, nothing to test"
fi
