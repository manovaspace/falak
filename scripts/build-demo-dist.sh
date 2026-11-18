#!/usr/bin/env bash
# Assemble the ADR-044 demo build tree in dist/.
#
# Output layout (streamed to the deploy gate as `tar -C dist -cz .`):
#   dist/api/falak-api        all-in-one API binary
#   dist/api/falak-migrate    static Go migration binary
#   dist/api/falak-identity   split identity service
#   dist/api/falak-expenses   split expenses service
#   dist/api/falak-inventory  split inventory service
#   dist/deploy/health.sh     deploy health gate (checks /readyz on every API process)
#
# The workflow runs this script, then the SSH deploy. The deploy gate caps the
# tarball at 200 MiB; this script fails before streaming when dist/ is larger.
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

echo "build-demo-dist: building API binaries"
rm -rf -- "$dist"
mkdir -p -- "$dist/api"
(
  cd "$root/apps/api"
  GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="$ldflags" \
    -o "$dist/api/falak-api" ./cmd/server
  GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="$ldflags" \
    -o "$dist/api/falak-migrate" ./cmd/migrate
  GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="$ldflags" \
    -o "$dist/api/falak-identity" ./cmd/identity
  GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="$ldflags" \
    -o "$dist/api/falak-expenses" ./cmd/expenses
  GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="$ldflags" \
    -o "$dist/api/falak-inventory" ./cmd/inventory
)

mkdir -p -- "$dist/deploy"
install -m 755 "$root/deploy/demo/health.sh" "$dist/deploy/health.sh"

# The tarball must not carry environment files or secrets into /srv/demo.
while IFS= read -r -d '' env_file; do
  rm -f -- "$env_file"
done < <(find "$dist" \( -name ".env" -o -name ".env.*" \) -print0)

# The container runs as uid 1000 and the gate extracts with --no-same-owner.
chmod -R a+rX "$dist"

size="$(du -sb -- "$dist" | cut -f1)"
if ((size > limit)); then
  fail "dist is $size bytes, over the 200 MiB gate cap ($limit bytes)"
fi
printf 'build-demo-dist: dist is %s bytes (%s MiB)\n' "$size" "$((size / 1024 / 1024))"
