# Falak deployment environments

Falak (Fryto is tenant #1) shares Manova's VPS with other demo services and selected production
services. Environments are separated by hostname, Compose configuration, and
host port; they do not require a dedicated VPS each. Shared Caddy owns public
routing and TLS.

## Rollout phases

| Environment | Initial status | Hostname | Host port | Compose |
| --- | --- | --- | --- | --- |
| Dev | Initial hosted environment | `fryto.falak.demo.manova.space` (web, Vercel) and `api.falak.demo.manova.space` (API) | `10101` API; `10102` local web dev only | `docker-compose.yml` |
| Staging | Not provisioned | To be assigned | To be allocated | To be added when needed |
| Production | Not provisioned for Falak | To be assigned | To be allocated | To be added when needed |

The tenant web host is a DNS-only CNAME `*.falak.demo` to Vercel (wildcard, one
record for all tenants), so the web app is served by Vercel, deployed by
[`.github/workflows/vercel.yml`](.github/workflows/vercel.yml), and no longer by
a container on the shared server. The API host is
`api.falak.demo.manova.space`, routed by shared Caddy to host port `10101`. The
demo hostname does not imply a separate VPS. Other production workloads may share that server
while keeping their own routes and Compose services.

## Tenant hosts

Each tenant has its own host, `<slug>.falak.<env>` (ADR-060). The demo environment uses
`*.falak.demo.manova.space`. Nothing in the repository publishes these hosts: the steps below
change DNS and Vercel and are done by the owner, after the Orbit Auth slug change, the Orbit
gateway lookup and this repository's tenant entry are deployed.

1. **Check the chain first.** `GET https://api.falak.demo.manova.space/api/v1/public/tenants/fryto`
   must answer 200 with the organization id, name, slug and branding. A 503 means the gateway or
   Orbit Auth has not been deployed with slugs yet; a 404 means the organization has another slug
   (rename it with `PUT /api/v1/orgs/{org_id}/slug` as the owner).
2. **Tenant host routing and per-host TLS on Vercel.** `manova.space` is hosted on Cloudflare
   (`hank.ns.cloudflare.com`, `marlowe.ns.cloudflare.com`), so Vercel cannot write DNS-01 records
   for `*.falak.demo.manova.space` (`vercel certs issue "*.falak.demo.manova.space"` fails with
   `Failed to set DNS record for manova.space (400)` and `ns1.vercel-dns.com` refuses
   `_acme-challenge.falak.demo.manova.space`). Instead, route wildcard traffic with a DNS-only
   CNAME in Cloudflare and issue per-host HTTP-01 certificates on Vercel:

   | Record | Name | Value |
   | --- | --- | --- |
   | `CNAME` | `*.falak.demo` | `6a2000f96eb87308.vercel-dns-017.com` (DNS-only, never proxied) |

   Set `VERCEL_TOKEN`, `VERCEL_PROJECT_ID` (and `VERCEL_TEAM_ID` if under a team) in
   `/srv/demo/falak/env/demo.env` so `POST /api/v1/staff/tenants` automatically attaches
   `<slug>.falak.demo.manova.space` to the Vercel project via `POST /v10/projects/{id}/domains`
   and triggers HTTP-01 certificate issuance. A failed attach does not fail the
   creation: the answer is `201` with `domain.status` set to `failed`. Use the
   tenant page's register domain button, or `POST /api/v1/staff/tenants/{id}/domain`,
   to retry. For manual recovery outside the console, run:

   ```bash
   vercel domains add <slug>.falak.demo.manova.space
   vercel certs issue <slug>.falak.demo.manova.space
   ```
3. **Web environment.** `API_INTERNAL_URL` (already set) is what the edge proxy calls for the tenant
   lookup. `NEXT_PUBLIC_TENANT_HOST_SUFFIXES` is optional; the default covers
   `.falak.demo.manova.space`, `.falak.manova.space` and `.localhost`.
4. **Verify.** `https://fryto.falak.demo.manova.space/login` shows the branded sign-in page; an
   unknown label such as `https://nobody.falak.demo.manova.space/` answers 404.

The API host moved to `api.falak.demo.manova.space`; tenancy comes from the access token, never
from the API hostname.

## Dev routing

- Compose maps host port `10102` to the web container's port `3000`.
- Compose runs the Go API on host port `10101`; web requests under `/api/v1`
  are rewritten internally to the API container. The browser keeps one origin
  for the HttpOnly refresh cookie and API calls.
- Both host ports are in Falak's ADR-058 block 2, `10100–10149`: `10101` for the API
  and `10102` for the web app. Each API process listens on its own block port
  inside its container.
- Caddy's source fragment is
  `clients/manova/manova-infra/caddy/falak-api.caddy`; shared Caddy routes the
  API hostname `api.falak.demo.manova.space` to host port `10101` with no
  edge auth; sign-in is Orbit Auth in the app. Shared Caddy is a container: it
  reaches the host as `host.docker.internal` (`172.18.0.1`, the gateway of the
  `orbit-infra_default` bridge). Publish product ports on `172.18.0.1`, not on
  `0.0.0.0`: Docker inserts its DNAT rules ahead of the host firewall, so a
  `0.0.0.0` publish is reachable from the internet regardless of the firewall
  rules, while `172.18.0.1` is host-local to the shared bridge.
- Live Caddy is managed through `/opt/orbit-infra`; the product repo does not
  own or reload the shared Caddy process.

### Hosted demo runtime

The demo follows the ADR-044 demo runtime. GitHub builds the API binaries, the
host only unpacks the build into `/srv/demo/falak/releases/<sha>` and
restarts containers that mount `current` read-only. The systemd units that ran
the demo before the Falak rename are retired: do not start, restart or
re-enable them.

- **Branch.** There is no `demo` branch. Every push to `main` deploys. The deploy does not wait
  for `CI` (ADR-076); a failed build deploys nothing.
- **Build and deploy.** [`.github/workflows/demo.yml`](.github/workflows/demo.yml) runs on
  every push to `main` (or as a manual run from `main`) and deploys that commit, building it
  itself. It builds `apps/api` (`cmd/server` → `falak-api`, `cmd/migrate` → `falak-migrate`),
  assembles the API-only `dist/` with
  [`scripts/build-demo-dist.sh`](scripts/build-demo-dist.sh), refuses a tree over
  200 MiB, and streams it over SSH as `falak demo <sha>`. The deploy key is
  a forced-command key; the host holds no GitHub token and never compiles a
  demo. The web app is not part of this tarball: it is deployed to Vercel by
  [`.github/workflows/vercel.yml`](.github/workflows/vercel.yml). That workflow deploys the web
  app straight on the push to `main` without waiting for CI, so the web app can lead the API by
  the few minutes CI takes.
- **Host layout.** `/srv/demo/falak/releases/<sha>` holds each release and
  `current` is the symlink to the active one, the only path the containers
  mount. The gate keeps three releases.
  - `/srv/demo/falak/docker-compose.yml` is rendered from
    [`deploy/demo/docker-compose.yml`](deploy/demo/docker-compose.yml).
  - `/srv/demo/falak/env/demo.env` (mode `600`) holds the API environment
    and sits outside the mount. It sets `DATABASE_URL`, `BUS_TRANSPORT`,
    `CORS_ALLOWED_ORIGINS`, `S3_*`, `COOKIE_SECURE` and `DEPLOYMENT_ENVIRONMENT=dev`.
    Never commit it.
  - **Host dependencies.** The shared service addresses are set in
    [`deploy/demo/docker-compose.yml`](deploy/demo/docker-compose.yml), not in `demo.env`.
    The `x-preview-env` anchor is merged into `environment:` of `api`, `identity`,
    `expenses` and `inventory`, and `environment` overrides `env_file`, so the older
    values for these keys in `demo.env` no longer apply and should be removed. The anchor sets:
    `ORBIT_AUTH_GATEWAY_URL` = `http://manova-preview-gateway-1:10001`,
    `ORBIT_JWKS_URL` = `http://manova-preview-gateway-1:10001/.well-known/jwks.json`,
    `BUS_NATS_URL` = `nats://manova-preview-nats-1:4222`,
    `TENANT_URL_TEMPLATE` = `https://{slug}.falak.demo.manova.space` and
    `GOOGLE_REDIRECT_URI` = `https://auth.falak.demo.manova.space/api/v1/sso/google/callback`.
    These come from the preview Orbit Auth stack: Compose project `manova-preview` on the
    external `manova-preview` network. Its gateway publishes no host port. Use the full container
    names; the short names `gateway` and `nats` exist on another network.
    `orbit-auth` at the commit pinned in `apps/api/go.mod` (345cc44) accepts plain HTTP for a
    single-label container name, so the JWKS URL is plain HTTP. The services still mount the host
    CA bundle read-only for `STAFF_JWKS_URL`, which is HTTPS. PostgreSQL is
    `manova-postgres:5432` on `manova-db`. Splitting the services means
    identity, inventory and expenses all need the bus; a stale `BUS_NATS_URL`
    stops them and Caddy then answers 502 for `/api/v1/*`.
- **Compose project.** The demo runs as Compose project `falak-demo` on the network
  `demo-falak`; the deploy gate's service name is `falak`.
- **Containers.** Compose project `falak-demo` defines six services. The `console` service is described in [Staff console on the demo](#staff-console-on-the-demo). The other five run from the same
  `current/api` directory (`/app/api`, read-only): `migrate` runs `falak-migrate up` and exits
  before the others start; `api` (`falak-api`, port 10101) is the fallback process that serves branding and
  the version routes only, and publishes `172.18.0.1:10101` for shared Caddy; `identity` (`falak-identity`, port 10108) owns users,
  roles and the internal API the other two call; `expenses` (`falak-expenses`, port 10111) and
  `inventory` (`falak-inventory`, port 10110) call identity at `http://identity:10108`. Each of
  `api`, `identity`, `expenses` and `inventory` publishes only on `172.18.0.1`. `migrate`,
  `identity`, `api`, `expenses` and `inventory` join the external `manova-db` network, where
  `manova-postgres:5432` is reachable; Postgres publishes only a loopback host
  port, so `DATABASE_URL` must use the network name
  (`postgres://falak:…@manova-postgres:5432/falak`). `api`, `identity`, `expenses` and
  `inventory` join the external `manova-preview` network to reach the preview Orbit Auth
  gateway (`manova-preview-gateway-1:10001`) and NATS (`manova-preview-nats-1:4222`).
  `api` also joins `manova-prod` for Garage (see the `S3_ENDPOINT` note below); the other
  services do not. Each service has a read-only root,
  the `current/api` mount read-only, tmpfs caches, no capabilities,
  `no-new-privileges` and a memory cap (API, identity, expenses and inventory 256 MB or 192 MB,
  migrate 128 MB).
- **Rollback.** `ssh deploy@<host> "falak rollback demo"` moves `current`
  to the previous release and recreates the containers. Run
  `templates/demo/verify-demo.sh falak` in `orbit-infra` to prove the
  read-only mount, memory cap and rollback contract.
- **Gate registration.** `/etc/deploy-gate/services.conf` holds
  `falak demo falak max_bytes=209715200 health_timeout=90 health_cmd=/srv/demo/falak/current/deploy/health.sh`.
  The release carries `deploy/health.sh` (from `deploy/demo/health.sh`), which
  the gate runs from the host every 2 s until its deadline. It passes only when
  all four API processes (10101 api, 10108 identity, 10110 inventory, 10111
  expenses) answer `/readyz`, which pings PostgreSQL and object storage; on a
  failure the gate restores the previous release. It polls `172.18.0.1`
  because the processes bind there only; polling the public hostname would
  also test DNS and Caddy and turn a Caddy problem into a failed deploy. A
  release older than this script has no `deploy/health.sh`, so a rollback past
  it fails its health check: switch the line back to
  `health_url=http://172.18.0.1:10101/readyz` first.
- **Shutdown.** On SIGTERM each process stops HTTP, then the expenses writer
  stops its outbox relay after the batch in flight and drains the rows the last
  requests committed, all within 20 s. Compose gives every container a 25 s
  stop grace period. `DB_MAX_OPEN_CONNS` and `DB_MAX_IDLE_CONNS` size each
  process's pool (default 20 and 5).
- Orbit Auth is required for sign-in. `ORBIT_AUTH_GATEWAY_URL` and `ORBIT_JWKS_URL`
  point at the preview gateway, set in `deploy/demo/docker-compose.yml` (see Host
  dependencies). The gateway serves public keys from
  `JWT_PUBLIC_KEYS_DIR`; Falak caches the JWKS and verifies RS256 tokens by
  `kid`. Keep the signing private key only in Orbit Auth. Never commit key
  material. People sign in with a username, email or mobile number and a password, or
  with Google ([accounts and access](docs/accounts-and-access.md)). Phone one-time codes are
  not a sign-in method until Orbit's SMS notifier is connected ([ADR-062](docs/decisions/062-central-sign-in-host.md), C7).
  Falak does not implement SMS delivery. Existing Orbit email/password accounts remain available.
- Provision the dedicated `falak` development database and its `falak` login
  role on the shared PostgreSQL cluster and set `DATABASE_URL` in the demo env
  file. The `migrate` service in `deploy/demo/docker-compose.yml` sets
  `APP_DB_ROLE=falak`, the role that migrations 00030, 00034 and 00035 grant to. The `migrate`
  service applies the schema before the API starts; the API refuses to start on
  an unmigrated schema. The `migrate` service also receives the non-secret
  `DEFAULT_ORG_ID=461c9ad2-afef-4f6c-810c-0a828a51c23f` from
  `deploy/demo/docker-compose.yml`, the Fryto organization id that migration
  `00019` uses to backfill existing rows; it is not stored in the host env file.
  To run it by hand:
  `docker compose --project-directory /srv/demo/falak run --rm migrate`.
  Migration `00036` (the Falak rename) must be applied by the database owner,
  not by the `falak` role; see
  [`apps/api/docs/migrations.md`](apps/api/docs/migrations.md#00036-falak-rename).
  Bootstrap the first Admin with
  `go run ./cmd/assign-role -subject <orbit-subject> -role admin` from
  `apps/api` against the demo database (the demo tarball ships `falak-api`,
  `falak-migrate`, `falak-identity`, `falak-expenses` and `falak-inventory`).
- Expense files use the self-hosted Garage store on the Manova VPS (see
  `handbook/docs/clients/manova/object-storage.md`). Create the bucket and a
  bucket-scoped key there, then set `S3_ENDPOINT` (`http://garage:3900`),
  `S3_REGION` (`garage`), `S3_BUCKET`, `S3_ACCESS_KEY_ID` and
  `S3_SECRET_ACCESS_KEY` in the API env file. Garage is the
  `manova-prod-garage-1` container (Compose service `garage`) on the external
  `manova-prod` network, with its S3 API on container port `3900`. It publishes
  no host port; the demo `api` service joins `manova-prod` and resolves
  `garage` on that network, while `migrate` does not. Never commit
  these values. Keep public access disabled.
- Expense objects use opaque `expenses/{uuid}` keys for new uploads; objects written before the rename keep their stored `receipts/{uuid}` keys. They are streamed through
  authenticated API routes. Configure object retention/versioning and include
  the bucket in the same recovery plan as PostgreSQL. Verify that a restore
  recovers both metadata and files before production use.
- Inventory, expenses, role assignments, and People use PostgreSQL. localStorage
  is not an authorization boundary. Existing browser Inventory mock data is not
  imported at cutover.
- The API image builds from `apps/api` and uses released Go modules, including
  the Orbit Auth version in `apps/api/go.mod`; it does not require a sibling Orbit checkout.

### Sign-in

- The demo signs in against the **preview** Orbit Auth (database `auth_preview`), never
  production. Demo accounts are preview accounts; do not use production accounts on the demo.
- Preview mail goes to Mailpit, not to real mailboxes. Open an invitation from the link the
  members page or the console offers to copy, or from the message in Mailpit.
- The demo needs the `manova-preview` stack up (gateway and NATS) to start. The API loads the
  JWKS when it starts, and Compose refuses to start if the `manova-preview` network is missing.
- Quick sign-in buttons on the demo login page come from `DEMO_FAST_LOGIN_ACCOUNTS` in
  `/srv/demo/falak/env/demo.env`: a JSON object of role to `{identifier, password}`, for
  example `{"owner":{"identifier":"+98…","password":"…"}}`. One button appears per role. The
  browser names only the role; the API signs in with the stored password, so the password never
  reaches the page. The API refuses to start with this variable set when
  `DEPLOYMENT_ENVIRONMENT` is `production` or `prod`. Unset it, or leave it out, to remove the
  buttons. A role needs a preview account that exists in `auth_preview` with the same
  identifier and password.

### Staff console on the demo

- Host `https://console.falak.demo.manova.space`. The container is `console` in the
  `falak-demo` Compose project. It listens on port 10103, published on `172.18.0.1`.
- Caddy site: manova-infra `caddy/falak-console.caddy`. It proxies to `172.18.0.1:10103`
  and is IP-restricted like the internal hosts.
- DNS: a DNS-only A record `console.falak.demo` points to the VPS. It overrides the
  `*.falak.demo` Vercel wildcard.
- The host and Keycloak are reachable only from the allowed staff addresses (`DEV_ALLOWED_IP`).
  The console cannot run on Vercel because its server calls the Keycloak token endpoint.
- Keycloak, realm `staff`:
  - Public client `falak-console`, standard flow and PKCE.
  - Redirect URI `https://console.falak.demo.manova.space/auth/callback`.
  - Default client scopes: `basic`, `profile`, `email`, `groups`. `basic` adds the `sub` claim; without it the console treats every sign-in as signed out.
  - An audience mapper adds `falak-staff-api`.
  - A realm-roles mapper writes `realm_access.roles`.
  - Realm role `staff` is granted to group `admins`. The Falak API requires that role.
- Falak API env, `/srv/demo/falak/env/demo.env`:
  - `STAFF_JWKS_URL=https://identity.internal.manova.space/realms/staff/protocol/openid-connect/certs`
  - `STAFF_ISSUER=https://identity.internal.manova.space/realms/staff`
  - `STAFF_AUDIENCE=falak-staff-api`
- Preview gateway env, `/srv/environments/preview/.env`:
  - `STAFF_OIDC_ISSUER` = the same issuer.
  - `STAFF_OIDC_AUDIENCE=falak-staff-api`
  - `STAFF_OIDC_ALLOWED_GROUPS=admins`
  - The API forwards the staff token to the gateway for tenant creation and owner invitations.
- The demo deploy installs the console with the API. It comes from the same release tarball.
- `/srv/demo/falak/docker-compose.yml` is not copied by the deploy gate. Each release carries
  its compose file as `deploy/docker-compose.yml`, and `deploy/health.sh` fails the deploy while
  the host file differs from it. When `deploy/demo/docker-compose.yml` changes, the deploy fails
  until the host copy is updated. Copy `deploy/demo/docker-compose.yml` from the commit being
  deployed to `/srv/demo/falak/docker-compose.yml` (mode `644`), then redeploy that commit. A failed
  release is removed by the gate, so take the file from the commit, not from `releases/`.

### What runs for a change

CI and the deploys skip the parts a change does not touch
([`scripts/ci/changes.sh`](scripts/ci/changes.sh) sets the flags).

| Workflow | Runs when |
| --- | --- |
| CI `check` (TypeScript gate) | A Renovate pull request changes a path outside `apps/api/`, anything under `apps/api/openapi/`, or a shared path (`.github/`, `scripts/ci/`, root `package.json`, `bun.lock`, `bunfig.toml`, `.npmrc`, `biome.json`, `apps/api/.env.schema.yaml`). |
| CI `go` and `go-integration` | A Renovate pull request changes `apps/api/`, `deploy/`, `scripts/build-demo-dist.sh`, `Dockerfile`, `docker-compose.yml` or a shared path. |
| `demo` (API and console deploy) | A run changes `apps/api/`, `apps/console/`, `packages/`, `deploy/`, `scripts/build-demo-dist.sh`, `Dockerfile`, `docker-compose.yml` or a shared path since the last commit the demo deployed. |
| `Vercel` (web deploy) | A run changes `apps/web/`, `packages/`, `apps/api/openapi/`, `openapi-ts.config.ts` or a shared path since the last commit deployed on that branch. |

CI runs only on release and Renovate pull requests and on manual runs (ADR-076); a push to `main` runs no CI. Release pull requests and manual runs run every gate, deploys included. Renovate pull requests run only the gates their paths need.
The deploys compare against the last commit actually deployed, so a skipped or failed deploy is caught up by the next one.

## Adding staging or production later

For each new environment:

1. Choose its hostname and access policy.
2. Allocate a distinct Manova host port with `o port alloc` and record it in
   the handbook page `handbook/docs/clients/manova/products/falak/services.md`.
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
