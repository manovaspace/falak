# Fryto Ops deployment environments

Fryto Ops shares Manova's VPS with other demo services and selected production
services. Environments are separated by hostname, Compose configuration, and
host port; they do not require a dedicated VPS each. Shared Caddy owns public
routing and TLS.

## Rollout phases

| Environment | Initial status | Hostname | Host port | Compose |
| --- | --- | --- | --- | --- |
| Dev | Initial hosted environment | To confirm whether the existing route is the dev URL | `16001` web, `16000` API | `docker-compose.yml` |
| Staging | Not provisioned | To be assigned | To be allocated | To be added when needed |
| Production | Not provisioned for Fryto Ops | To be assigned | To be allocated | To be added when needed |

The current `fryto-ops.demo.manova.space` route points to host port `16001` on
the shared server. Its hostname does not imply a separate VPS. Whether it stays
the dev URL or becomes a demo alias should be decided before changing Caddy or
DNS. Other production workloads may share that server while keeping their own
routes and Compose services.

## Dev routing

- Compose maps host port `16001` to the web container's port `3000`.
- Compose runs the Go API on host port `16000`; web requests under `/api/v1`
  are rewritten internally to the API container. The browser keeps one origin
  for the HttpOnly refresh cookie and API calls.
- Both host ports are registered in the Fryto client block: `16000` for the API
  and `16001` for the web app, following ADR-006 purpose ranges.
- Caddy's source fragment is
  `clients/manova/manova-infra/caddy/fryto-ops.caddy`; shared Caddy routes the
  hostname to host port `16001` with no edge auth; sign-in is Orbit Auth in the
  app. The Caddy container reaches host port `16001` through a host firewall
  rule for the Docker bridge (`172.16.0.0/12`).
- Live Caddy is managed through `/opt/orbit-infra`; the product repo does not
  own or reload the shared Caddy process.

### Hosted demo runtime

The live demo does not run through Compose today. Two systemd units on the shared
VPS own the two host ports:

| Unit | Command | Port |
| --- | --- | --- |
| `fryto-ops-api.service` | Go API, host binary | `16000` |
| `fryto-ops-web.service` | `next start --hostname 0.0.0.0 --port 16001` | `16001` |

- The web unit serves a **production build**. Rebuild before restarting:
  `API_INTERNAL_URL=http://127.0.0.1:16000 bun run build`, then
  `sudo systemctl restart fryto-ops-web.service`. The build must run on Node 24
  (`engines: node >=24`); the unit pins that binary too.
- Host builds use plain `next start`, so `NEXT_STANDALONE` stays unset. Only the
  container image sets `NEXT_STANDALONE=1`, because Next rejects `next start`
  when standalone output is enabled.
- Never run `bun run dev` from this checkout while the unit is active. Both bind
  `16001`, and the losing process logs `EADDRINUSE` in a restart loop. A dev
  server also leaves visitors on the boot spinner while Turbopack compiles: the
  same `/` load measured 13 s on `next dev` and 0.6 s on `next start`.
- The unit sets `API_INTERNAL_URL=http://127.0.0.1:16000`, so `/api/v1/*`
  rewrites reach the host API.
- `NODE_ENV=production` turns the dev-only quick login off. The demo opts back in
  with `NEXT_PUBLIC_DEV_QUICK_LOGIN=1` in `apps/web/.env.local`, because
  reviewers need to switch between the Developer, Admin, Supervisor and Staff
  personas. The flag is **inlined at build time**, so set it before
  `bun run build`; setting it only in the unit leaves the client bundle without
  the buttons. Only the literal `1` enables them.
  - The four buttons sign in as `09120000000`–`09120000003` with the fixed dev
    password. That only works where Orbit Auth seeds `AUTH_DEMO_USERS` and each
    subject holds its Fryto role (`DEMO_MODE=true`,
    `DEPLOYMENT_ENVIRONMENT=dev`). See
    [`apps/api/docs/dev-data.md`](apps/api/docs/dev-data.md).
  - Anyone who can reach the host can sign in as Developer with one click. The
    demo host has no edge auth, so never set this flag on an environment that
    holds real data.
- Memory is capped by the `memory.conf` drop-in (`MemoryHigh=1200M`,
  `MemoryMax=1536M`). A production server idles near 75 MB; the dev server held
  about 420 MB.
- Orbit Auth is required for sign-in. Set `ORBIT_AUTH_GATEWAY_URL` to the
  gateway reachable by the API container and `ORBIT_JWKS_URL` to the gateway's
  `/.well-known/jwks.json` endpoint. The gateway serves public keys from
  `JWT_PUBLIC_KEYS_DIR`; Fryto caches the JWKS and verifies RS256 tokens by
  `kid`. Keep the signing private key only in Orbit Auth. Never commit key
  material. The primary UI flow uses Orbit's mobile OTP channel, which must be
  enabled and connected to Orbit's configured SMS notifier. Fryto does not
  implement SMS delivery. Existing Orbit email/password accounts can use the
  fallback sign-in form.
- Provision the dedicated `fryto_ops` development database on the shared
  PostgreSQL cluster and set `FRYTO_OPS_DATABASE_URL`. Apply schema with
  `docker compose run --rm api /usr/local/bin/fryto-migrate`; the API refuses
  to start on an unmigrated schema. Bootstrap the first Admin with
  `docker compose run --rm api /usr/local/bin/fryto-assign-role -subject <orbit-subject> -role admin`.
- Receipt files use the self-hosted Garage store on the Manova VPS (see
  `handbook/docs/clients/manova/object-storage.md`). Create the bucket and a
  bucket-scoped key there, then set `S3_ENDPOINT` (`http://127.0.0.1:11130`),
  `S3_REGION` (`garage`), `S3_BUCKET`, `S3_ACCESS_KEY_ID` and
  `S3_SECRET_ACCESS_KEY` in the API env file. Never commit these values.
  Keep public access disabled.
- Receipt objects use opaque `receipts/{uuid}` keys and are streamed through
  authenticated API routes. Configure object retention/versioning and include
  the bucket in the same recovery plan as PostgreSQL. Verify that a restore
  recovers both metadata and files before production use.
- Inventory, receipts, and role assignments use PostgreSQL. People remains
  browser-local until its migration slice; localStorage is not an authorization
  boundary. Existing browser Inventory mock data is not imported at cutover.
- The API image builds from `apps/api` and uses released Go modules, including
  Orbit Auth `v0.1.1`; it does not require a sibling Orbit checkout.

## Adding staging or production later

For each new environment:

1. Choose its hostname and access policy.
2. Allocate a distinct Manova host port with `o port alloc` and record it in
   Fryto's ports documentation.
3. Add an environment-specific Compose project/configuration and a host-side
   environment file. Keep secrets on the host. Provision a separate private
   object bucket and scoped credentials for that environment.
4. Add the corresponding Caddy route in `manova-infra`, pointing only to that
   environment's upstream.
5. Document database and object-storage backups/restores, health checks,
   rollout, and rollback before enabling the route.

Do not add placeholder production routes or reuse dev's writable volumes,
ports, secrets, or browser storage assumptions when those environments are
first provisioned.
