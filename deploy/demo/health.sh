#!/usr/bin/env bash
# Deploy health gate for the Falak demo.
#
# The deploy gate runs this as `health_cmd` after the switch (services.conf:
# health_cmd=/srv/demo/falak/current/deploy/health.sh), retrying every 2 s until
# its deadline. It passes only when every API process answers /readyz, which
# checks PostgreSQL and object storage.
#
# Ports come from the host binds in deploy/demo/docker-compose.yml:
#   api 10101, identity 10108, inventory 10110, expenses 10111 (ADR-058 block 2).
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

if ((failed)); then
  exit 1
fi
echo "health: all API processes ready"
