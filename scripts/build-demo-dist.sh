#!/usr/bin/env bash
# Assemble the ADR-044 demo build tree in dist/.
#
# Output layout (streamed to the deploy gate as `tar -C dist -cz .`):
#   dist/api/fryto-api   static Go API binary
#   dist/api/migrate     static Go migration binary
#   dist/web/server.js   Next.js standalone server
#   dist/web/.next/...   standalone build + copied static assets
#   dist/web/.next/cache empty tmpfs mountpoint (see deploy/demo docker-compose)
#   dist/web/public/...  copied public assets
#   dist/web/node_modules traced standalone dependencies
#
# The web app must be built first, with the values that are inlined at build
# time:
#   cd apps/web
#   NEXT_STANDALONE=1 \
#     API_INTERNAL_URL=http://api:16000 \
#     NEXT_PUBLIC_DEV_QUICK_LOGIN=1 \
#     bun run build
#
# The workflow runs that build, then this script, then the SSH deploy. The
# deploy gate caps the tarball at 200 MiB; this script fails before streaming
# when dist/ is larger.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
dist="$root/dist"
web="$root/apps/web"
standalone="$web/.next/standalone"
limit=$((200 * 1024 * 1024))

fail() {
  echo "build-demo-dist: $*" >&2
  exit 1
}

command -v go >/dev/null 2>&1 || fail "go is not installed"
command -v tar >/dev/null 2>&1 || fail "tar is not installed"
[[ -f "$standalone/apps/web/server.js" ]] ||
  fail "apps/web/.next/standalone/apps/web/server.js is missing; build the web app with NEXT_STANDALONE=1 first"

echo "build-demo-dist: building API binaries"
rm -rf -- "$dist"
mkdir -p -- "$dist/api" "$dist/web"
(
  cd "$root/apps/api"
  GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o "$dist/api/fryto-api" ./cmd/server
  GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o "$dist/api/migrate" ./cmd/migrate
)

echo "build-demo-dist: assembling Next standalone tree"
# The standalone root keeps the app under apps/web and a Bun-style
# node_modules tree beside it. Flatten apps/web to dist/web so the container
# can run `node /app/web/server.js`, and put the traced node_modules next to
# the server so `require("next")` still resolves.
cp -a -- "$standalone/node_modules" "$dist/web/node_modules"
while IFS= read -r -d '' entry; do
  name="${entry##*/}"
  [[ "$name" == "node_modules" ]] && continue
  cp -a -- "$entry" "$dist/web/"
done < <(find "$standalone/apps/web" -mindepth 1 -maxdepth 1 -print0)

# App-level node_modules entries point at the standalone root with a
# ../../../node_modules/ prefix; rewrite them relative to dist/web/node_modules.
if [[ -d "$standalone/apps/web/node_modules" ]]; then
  while IFS= read -r -d '' entry; do
    name="${entry##*/}"
    if [[ -L "$entry" ]]; then
      target="$(readlink -- "$entry")"
      case "$target" in
        ../../../node_modules/*) target="./${target#../../../node_modules/}" ;;
      esac
      ln -s -- "$target" "$dist/web/node_modules/$name"
    else
      cp -a -- "$entry" "$dist/web/node_modules/$name"
    fi
  done < <(find "$standalone/apps/web/node_modules" -mindepth 1 -maxdepth 1 -print0)
fi

# Next standalone does not copy these; the server expects them under .next/static
# and public next to server.js.
mkdir -p -- "$dist/web/.next"
cp -a -- "$web/.next/static" "$dist/web/.next/static"
cp -a -- "$web/public" "$dist/web/public"

# Compose mounts tmpfs paths under /app inside the read-only bind, and the
# container runtime must create them in the image layer it cannot write. They
# have to exist in the artifact already, otherwise `docker create` fails with
# "mkdirat ...: read-only file system". This list must cover every /app/*
# tmpfs entry in deploy/demo/docker-compose.yml, for every service (today only
# web mounts one: /app/web/.next/cache).
app_tmpfs=(
  "web/.next/cache"
)
for mountpoint in "${app_tmpfs[@]}"; do
  mkdir -p -- "$dist/$mountpoint"
done

# The tarball must not carry environment files or secrets into /srv/demo.
while IFS= read -r -d '' env_file; do
  rm -f -- "$env_file"
done < <(find "$dist" \( -name ".env" -o -name ".env.*" \) -print0)

# The container runs as uid 1000 and the gate extracts with --no-same-owner.
chmod -R a+rX "$dist"

# Fail here rather than at container create on the host if an /app tmpfs
# mountpoint did not make it into the artifact.
for mountpoint in "${app_tmpfs[@]}"; do
  [[ -d "$dist/$mountpoint" ]] ||
    fail "tmpfs mountpoint /app/$mountpoint is missing from dist"
done

size="$(du -sb -- "$dist" | cut -f1)"
if ((size > limit)); then
  fail "dist is $size bytes, over the 200 MiB gate cap ($limit bytes)"
fi
printf 'build-demo-dist: dist is %s bytes (%s MiB)\n' "$size" "$((size / 1024 / 1024))"
