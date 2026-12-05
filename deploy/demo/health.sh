#!/usr/bin/env bash
# Deploy health gate for the Falak demo.
#
# The deploy gate runs this as `health_cmd` after the switch (services.conf:
# health_cmd=/srv/demo/falak/current/deploy/health.sh), retrying every 2 s until
# its deadline. It passes only when the host compose file matches this release,
# every API process answers /readyz, which checks PostgreSQL and object storage,
# and the staff console answers HTTP.
#
# The gate never copies the compose file out of the release, so the host file
# /srv/demo/falak/docker-compose.yml must equal this release's deploy/docker-compose.yml.
# When it differs the check fails and the gate restores the previous release.
#
# The console passes on any status from 200 to 499: /auth/session answers 401
# without a session cookie, which is healthy. A 000 (no connection) or a 5xx fails.
#
# Ports come from the host binds in deploy/demo/docker-compose.yml:
#   api 10101, identity 10108, inventory 10110, expenses 10111 (ADR-058 block 2),
#   console 10103.
set -euo pipefail

host="${FALAK_HEALTH_HOST:-172.18.0.1}"
demo_home="${FALAK_DEMO_HOME:-/srv/demo/falak}"
release="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
processes=(
  "api 10101"
  "identity 10108"
  "inventory 10110"
  "expenses 10111"
)

failed=0

if [[ ! -f "$release/deploy/docker-compose.yml" ]]; then
  echo "health: release has no deploy/docker-compose.yml" >&2
  failed=1
elif ! cmp -s -- "$release/deploy/docker-compose.yml" "$demo_home/docker-compose.yml"; then
  echo "health: $demo_home/docker-compose.yml differs from this release's deploy/docker-compose.yml; install the release copy on the host" >&2
  failed=1
fi

for entry in "${processes[@]}"; do
  read -r name port <<<"$entry"
  if ! curl -fsS --max-time 5 -o /dev/null "http://$host:$port/readyz"; then
    echo "health: $name (:$port) /readyz failed" >&2
    failed=1
  fi
done

console_code="$(curl -sS --max-time 5 -o /dev/null -w '%{http_code}' "http://$host:10103/auth/session" || true)"
if [[ ! "$console_code" =~ ^[0-9]{3}$ ]] || ((console_code < 200 || console_code > 499)); then
  echo "health: console (:10103) /auth/session answered ${console_code:-none}" >&2
  failed=1
fi

if ((failed)); then
  exit 1
fi
echo "health: compose file matches release, all API processes ready, console answering"
