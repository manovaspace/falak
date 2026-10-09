# Fryto Ops deployment environments

Fryto Ops shares Manova's VPS with other demo services and selected production
services. Environments are separated by hostname, Compose configuration, and
host port; they do not require a dedicated VPS each. Shared Caddy owns public
routing and TLS.

## Rollout phases

| Environment | Initial status | Hostname | Host port | Compose |
| --- | --- | --- | --- | --- |
| Dev | Initial hosted environment | To confirm whether the existing route is the dev URL | `16001` | `docker-compose.yml` |
| Staging | Not provisioned | To be assigned | To be allocated | To be added when needed |
| Production | Not provisioned for Fryto Ops | To be assigned | To be allocated | To be added when needed |

The current `fryto-ops.demo.manova.space` route points to host port `16001` on
the shared server. Its hostname does not imply a separate VPS. Whether it stays
the dev URL or becomes a demo alias should be decided before changing Caddy or
DNS. Other production workloads may share that server while keeping their own
routes and Compose services.

## Dev routing

- Compose maps host port `16001` to the web container's port `3000`.
- Caddy's source fragment is
  `clients/manova/manova-infra/caddy/fryto-ops.caddy`; shared Caddy routes the
  hostname to host port `16001` and applies HTTP Basic Auth.
- Live Caddy is managed through `/opt/orbit-infra`; the product repo does not
  own or reload the shared Caddy process.
- The persona picker is a local demo gate. Inventory and People data live in
  browser localStorage. This deployment is not production-grade multi-user
  storage or payroll security.

## Adding staging or production later

For each new environment:

1. Choose its hostname and access policy.
2. Allocate a distinct Manova host port with `o port alloc` and record it in
   Fryto's ports documentation.
3. Add an environment-specific Compose project/configuration and a host-side
   environment file. Keep secrets on the host.
4. Add the corresponding Caddy route in `manova-infra`, pointing only to that
   environment's upstream.
5. Document health checks, rollout, and rollback before enabling the route.

Do not add placeholder production routes or reuse dev's writable volumes,
ports, secrets, or browser storage assumptions when those environments are
first provisioned.
