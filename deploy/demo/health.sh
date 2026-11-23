#!/usr/bin/env bash
# Deploy health gate for the Falak demo.
#
# The deploy gate runs this as `health_cmd` after the switch (services.conf:
# health_cmd=/srv/demo/falak/current/deploy/health.sh), retrying every 2 s until
# its deadline. It passes only when every API process answers /readyz, which
# checks PostgreSQL and object storage, and the staff console answers HTTP.
#
# The console passes on any status from 200 to 499: /auth/session answers 401
# without a session cookie, which is healthy. A 000 (no connection) or a 5xx fails.
#
# Ports come from the host binds in deploy/demo/docker-compose.yml:
#   api 10101, identity 10108, inventory 10110, expenses 10111 (ADR-058 block 2),
#   console 10103.
set -euo pipefail

host="${FALAK_HEALTH_HOST:-172.18.0.1}"
processes=(
  "api 10101"
  "identity 10108"
  "inventory 10110"
  "expenses 10111"
)

failed=0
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
echo "health: all API processes ready, console answering"
