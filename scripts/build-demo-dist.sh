#!/usr/bin/env bash
# Assemble the ADR-044 demo build tree in dist/.
#
# Output layout (streamed to the deploy gate as `tar -C dist -cz .`):
#   dist/api/falak-api        all-in-one API binary
#   dist/api/falak-migrate    static Go migration binary
#   dist/api/falak-storage-reconcile  storage inventory and baseline command
#   dist/api/falak-identity   split identity service
#   dist/api/falak-expenses   split expenses service
#   dist/api/falak-inventory  split inventory service
#   dist/api/falak-mcp        read-only MCP server
#   dist/console/apps/console/server.js
#                             Next.js standalone server for the staff console (port 10103)
#   dist/console/node_modules traced runtime dependencies of the standalone build
#   dist/console/apps/console/.next/static   client assets copied from the build
#   dist/console/apps/console/public         static files, when the app has any
#   dist/console/apps/console/.next/cache    empty; tmpfs mount point in the container
#
# The workflow runs this script, then the SSH deploy. The deploy gate caps the
# gzipped tarball (`tar -C dist -cz .`) at 200 MiB; this script fails before
# streaming when that stream is larger.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
dist="$root/dist"
limit=$((200 * 1024 * 1024))

fail() {
  echo "build-demo-dist: $*" >&2
  exit 1
}

command -v go >/dev/null 2>&1 || fail "go is not installed"
command -v tar >/dev/null 2>&1 || fail "tar is not installed"
command -v bun >/dev/null 2>&1 || fail "bun is not installed"
command -v node >/dev/null 2>&1 || fail "node is not installed"

# Link-time identity for the API binaries (read by apps/api/internal/versioning).
version="$(sed -n 's/.*"\.": *"\([^"]*\)".*/\1/p' "$root/.release-please-manifest.json" 2>/dev/null | head -n1 || true)"
[[ -n "$version" ]] || fail "could not read release version from .release-please-manifest.json"
commit="${GITHUB_SHA:-$(git -C "$root" rev-parse HEAD 2>/dev/null || true)}"
commit="${commit:0:7}"
[[ -n "$commit" ]] || commit="unknown"
built_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
module="github.com/manovaspace/falak/apps/api/internal/versioning"
ldflags="-s -w -X ${module}.releaseVersion=${version} -X ${module}.buildCommit=${commit} -X ${module}.buildTimestamp=${built_at}"
printf 'build-demo-dist: version=%s commit=%s built_at=%s\n' "$version" "$commit" "$built_at"

echo "build-demo-dist: building API binaries and staff console in parallel"
rm -rf -- "$dist"
mkdir -p -- "$dist/api"
log_dir="$(mktemp -d)"
trap 'rm -rf -- "$log_dir"' EXIT

pids=()
names=()
logs=()

start_job() {
  local name="$1"
  local log="$log_dir/${#pids[@]}-${name}.log"
  shift
  names+=("$name")
  logs+=("$log")
  (
    "$@"
  ) >"$log" 2>&1 &
  pids+=("$!")
}

build_go() {
  local out="$1"
  local pkg="$2"
  cd "$root/apps/api"
  GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="$ldflags" -o "$out" "$pkg"
}

build_console() {
  cd "$root"
  bun install --frozen-lockfile
  NEXT_STANDALONE=1 NEXT_TELEMETRY_DISABLED=1 API_INTERNAL_URL=http://api:10101 \
    bun run --cwd apps/console build
}

start_job "falak-api" build_go "$dist/api/falak-api" ./cmd/server
start_job "falak-migrate" build_go "$dist/api/falak-migrate" ./cmd/migrate
start_job "falak-storage-reconcile" build_go "$dist/api/falak-storage-reconcile" ./cmd/storage-reconcile
start_job "falak-identity" build_go "$dist/api/falak-identity" ./cmd/identity
start_job "falak-expenses" build_go "$dist/api/falak-expenses" ./cmd/expenses
start_job "falak-inventory" build_go "$dist/api/falak-inventory" ./cmd/inventory
start_job "falak-mcp" build_go "$dist/api/falak-mcp" ./cmd/mcp
start_job "console" build_console

failed=0
for i in "${!pids[@]}"; do
  status=0
  wait "${pids[$i]}" || status=$?
  echo "=== build-demo-dist: ${names[$i]} (exit $status) ==="
  cat "${logs[$i]}"
  if ((status != 0)); then
    failed=1
  fi
done
((failed == 0)) || fail "one or more build jobs failed"

console_src="$root/apps/console"
[[ -d "$console_src/.next/standalone" ]] || fail "console build has no .next/standalone output"
[[ -d "$console_src/.next/static" ]] || fail "console build has no .next/static output"
mkdir -p -- "$dist/console/apps/console/.next"
cp -a -- "$console_src/.next/standalone/." "$dist/console/"
cp -a -- "$console_src/.next/static" "$dist/console/apps/console/.next/static"
if [[ -d "$console_src/public" ]]; then
  cp -a -- "$console_src/public" "$dist/console/apps/console/public"
fi
mkdir -p -- "$dist/console/apps/console/.next/cache"
[[ -f "$dist/console/apps/console/server.js" ]] || fail "console build has no apps/console/server.js in the standalone output"

# The tarball must not carry environment files or secrets into /srv/demo.
while IFS= read -r -d '' env_file; do
  rm -f -- "$env_file"
done < <(find "$dist" \( -name ".env" -o -name ".env.*" \) -print0)

# The container runs as uid 1000 and the gate extracts with --no-same-owner.
chmod -R a+rX "$dist"

size="$(tar -C "$dist" -cz . | wc -c)"
size="${size//[[:space:]]/}"
if ((size > limit)); then
  fail "compressed dist is $size bytes, over the 200 MiB gate cap ($limit bytes)"
fi
printf 'build-demo-dist: compressed dist is %s bytes (%s MiB), under the %s byte cap\n' "$size" "$((size / 1024 / 1024))" "$limit"
