---
see_also:
  - handbook/docs/clients/manova/products/falak/overview.md
  - handbook/docs/clients/manova/products/falak/architecture.md
  - handbook/docs/clients/manova/products/falak/tenancy-and-access.md
  - handbook/docs/clients/manova/products/falak/modules/inventory.md
  - handbook/docs/clients/manova/products/falak/modules/finance.md
  - handbook/docs/clients/manova/products/falak/modules/people.md
  - handbook/docs/clients/manova/products/falak/services.md
  - handbook/docs/clients/fryto/overview.md
  - handbook/docs/orbit/guides/client-ui-conventions.md
  - handbook/docs/orbit/guides/locale-data-display.md
  - handbook/docs/orbit/guides/orbit-design-tokens.md
  - handbook/docs/orbit/guides/orbit-frontend-setup.md
---

# falak

Falak — operations SaaS platform owned by Manova (inventory, finance, and tenant operations). Fryto is tenant #1. Inventory, identity, roles, and expenses use the Go API and PostgreSQL; People (payroll and KPI records) is a separately subscribed module stored on the API. Its config and KPI records sit in one versioned state document per organization; payslips, work logs, engagement rates and advance settlements are relational tables. UI is built on the `@manovaspace/ui` kit; the UI rules are in [`docs/ui/rules.md`](docs/ui/rules.md). Bun monorepo: `apps/web` + `packages/core` + `packages/people`, with a modular Go API in `apps/api`.

## Product constraints

**Mobile and tablet first, together; desktop second.** All UI rules: [`docs/ui/rules.md`](docs/ui/rules.md).

## Finance and expenses boundary (ADR-052, ADR-053)

Finance and expenses are an active, bounded module — not a pending separation. `finance` owns expenses, payments and expense categories; `inventory` owns stock, items, locations and movements. They are two bounded modules in one deployable.

- **Cross-module access goes through Go port interfaces.** An expense references inventory items but never writes inventory tables. Do not query or join another module's tables directly; a new cross-module read needs a port method and a contract test.
- **The `inventory` and `finance` entitlement keys are the product boundary.** They gate screens and routes. Service extraction remains a later deploy decision, made possible by the ports, not a rewrite.
- **Expense data access stays behind typed API clients** — the hooks in `apps/web/src/features/finance/api/` (`expenses.ts`, `entries.ts`, `attachments.ts`) in the web app. Inventory, expenses and identity remain API/PostgreSQL-backed.
- **`expense_lines` is a real relational table.** Expense lines alter totals, tax calculations, reports and inventory movements, so they are not stored in the optional `extras` JSON. The organization capability `expense_lines_enabled` toggles UI presentation and API line-item validation; the table stays intact for every tenant.
- **Optional fields are configuration, not schema.** Required fields stay relational columns; optional fields live in a validated `extras` JSON column carrying a schema version, checked against a per-organization allowlist. No per-tenant DDL.
- **Expense work is active.** Do not describe expenses as paused or pending separation.

## Commands

```bash
bun install
bun run dev         # API (http://localhost:10101) and web (http://localhost:10102) together
bun run dev:api     # Go API only (apps/api, port 10101)
bun run dev:web     # @falak/web only (http://localhost:10102)
bun run dev:console # @falak/console only (http://localhost:10103)
bun run build
bun run start
bun run typecheck
bun run lint
bun run format
bun run selfcheck   # @falak/core domain and mocked API asserts
bun run test        # web, console and package tests (bun test apps/web/src apps/console/src packages/core/src packages/people/src)
bun run clean
```

Dev server runs on **port 10102**.

## Stack

- Next.js 16 App Router (`apps/web`) — `en`/`fa` via Settings (localStorage); no `next-intl`. Persian is the default; English is a full translation with the same keys (`apps/web/src/lib/i18n.test.ts`).
- `@falak/core` — inventory domain + typed API client (workspace package)
- Web data layer (`apps/web/src/features/<name>/api` and `model`) — TanStack Query over the typed client, keys built on `shared/query-keys.ts`; `useInventoryStore()` (`features/inventory/use-inventory-store.ts`) returns what the role may see and the inventory writes; expense writes come from `useExpenseActions()`. Inventory and expenses are never persisted in the browser; screens write through `CatalogActions` and the async movement wizards.
- `@falak/people` — payroll / KPI domain; the records live on the API. The state document (`GET/PUT /api/v1/people/state`, one per organization, optimistic concurrency) holds config and KPI records. Payslips, work logs, engagement rates and advance settlements are relational tables in the `people` schema. Entitlement `people`, permissions `people.manage` and `people.payroll.read`. The package no longer reads records an older build saved in the browser; that one-time import was removed with no migration shim.
- `@manovaspace/tokens` (major 2, `^2.0.0`) and `@manovaspace/ui` (major 1, `^1.21.0`) are published semver packages. The ranges match `apps/web/package.json`.
- `@falak/web-shared` (`packages/web-shared`) — shared i18n provider (`@falak/web-shared/i18n`) and token generation (`@falak/web-shared/tokens`) for `apps/web` and `apps/console`. It depends on `@manovaspace/tokens`.
- `@manovaspace/versioning` is self-contained in `packages/versioning` (Open Commons package)
- Biome, Tailwind 4, TypeScript, Bun 1.4 · Node ≥24

## Non-negotiables

1. **Read the UI truth first.** Before any UI work read [`docs/ui/rules.md`](docs/ui/rules.md), [`docs/ui/decisions.md`](docs/ui/decisions.md) and the flow spec in [`docs/flows/`](docs/flows/README.md). Record every new owner decision in `docs/ui/decisions.md` the day it is made, then update the rule.
2. **Code and rules agree.** When code and `docs/ui/rules.md` disagree, fix one of them in the same pull request. `docs/archive/` is history, never a spec.
3. **Kit first.** A UI gap is fixed in `@manovaspace/ui`, released, then adopted. Import UI only from `@manovaspace/ui`, icons only through `components/Icon.tsx`; read `apps/web/node_modules/@manovaspace/ui/dist/agents/index.md` before writing UI.
4. **Tokens only.** Semantic Tailwind tokens; no hex, no raw palette classes, no inline `style` except computed widths.
5. **Phone and tablet first.** Verify at 390 and 768 px before 1440 px, RTL at every width, 44 px touch targets.
6. **Copy lives in the catalogs.** Every string is in `apps/web/src/lib/i18n.tsx` in `fa` and `en`; Persian digits on `fa` pages via `DataValue` / `localizeDigits`.
7. **One pattern per page type.** Lists render through `components/page/AppListPage.tsx`; flows open in sheets; no toasts.
8. **Persistence boundaries** — Inventory, expenses, identity, and role assignments use the authenticated API and PostgreSQL. People is API-backed (`people` schema: the versioned state document plus relational payslips, work logs, rates and advance settlements) and never persisted in the browser; do not add in-memory Inventory fallback or treat client state as authorization.

## Engineering gotchas

- **Monorepo packages:** `@falak/core` and `@manovaspace/versioning` are located inside `packages/*`, enabling completely self-contained builds in Vercel, Docker, or offline environments.
- **Authentication:** Orbit Auth owns real sign-in. People sign in with a username, email or mobile number and a password (the web app sends a mobile number as an E.164 `identifier`), or with Google through the hand-off in ADR-062. Accounts, invitations and access rules are in `docs/accounts-and-access.md`. The API proxies sign-in to the Orbit gateway (`ORBIT_AUTH_GATEWAY_URL`) and sets the refresh cookie itself: `falak_refresh`, `Path=/api/v1`, `HttpOnly`, `Secure` (when `COOKIE_SECURE`), `SameSite=Strict`, no `Domain`, so it is host-only and the web rewrite keeps it same-origin. The web app keeps the access token in memory only and restores the session from that cookie. Access tokens carry the `org` claim and nothing else about roles; a token without one is refused with `403 org_required` (there is no default tenant: `DEFAULT_ORG_ID` is read only by the migration backfill, the operator commands and the explicit `TENANCY_FALLBACK=on` escape hatch). A successful Orbit sign-in does not grant Falak access until an Admin assigns a role. Sign-in, OTP request and OTP verify are rate limited in the identity module (`AuthLimits`): 30 requests a minute per client address, 5 failed attempts per identifier and 3 OTP sends per identifier in 15 minutes. The client address comes from `X-Forwarded-For` only when `TRUST_PRIVATE_PROXIES=true` (behind the shared Caddy); logout revokes the refresh token by rotating it.
- **Domain separation:** Never import `@falak/people` into `@falak/core`. Core manages inventory and cold-chain storage; People manages payroll and KPIs.
- **API process modes:** the demo runs four API processes: `apps/api/cmd/all` on `10101` plus the split `cmd/identity` on `10108`, `cmd/inventory` on `10110` and `cmd/expenses` on `10111`, each with its own database connection. Caddy (`manova-infra/caddy/falak-api.caddy`) routes disjoint `/api/v1/*` prefixes to the split processes and everything else (branding, version routes) to `cmd/all`; `/internal/*` is never public. `cmd/server` is a thin alias for `cmd/all`. Expenses tables live in schema `expenses`, identity tables in `identity` and inventory tables in `inventory`; split processes resolve identity through `IDENTITY_MODE`. Module wiring is in `internal/app`; modules never read another module's tables. See `apps/api/docs/migrations.md` for the named rollbacks.


## Tenant hosts

One host per tenant: `<slug>.falak.<env>` (decision of 2026-11-07; modules live inside Falak, not on their own hosts). The slug is owned by Orbit Auth (`organizations.slug`).

- `apps/web/src/proxy.ts` (Next 16's `middleware`) maps the `Host` header to a tenant before any page renders, through `GET /api/v1/public/tenants/{slug}` (`API_INTERNAL_URL`). A host that names no tenant (the apex, plain `localhost`) is served exactly as before. An unknown tenant is a 404 page, a failed lookup a 503 page, a retired slug a 307 to the current host; nothing ever falls back to a default tenant. Any client-sent `x-falak-tenant-*` header is removed first.
- Suffixes come from `NEXT_PUBLIC_TENANT_HOST_SUFFIXES` (comma separated, leading dot), default `.falak.demo.manova.space`, `.falak.manova.space`, `.localhost` (`fryto.localhost:10102` in development). Exactly one label may precede a suffix and it must be a valid, unreserved slug (`lib/tenant/host.ts`; the reserved list mirrors orbit-auth).
- The sign-in page is branded from the public tenant answer (`useHostTenant`). After sign-in `loadOrgs` reconciles the host with the session: a member is switched to the host's organization, a non-member gets the "not a member" screen (`NotTenantMember`, gate `not-a-member`) and nothing loads. **The host only selects and brands; it never authorizes.** The API still scopes every request by the access token's `org` claim.
- Each tenant is its own origin, so `localStorage` and the refresh cookie (`falak_refresh`, host-only) are isolated per tenant without further work. `localStorage` holds only per-viewer conveniences: the locale (`falak-locale`), the remembered organization per subject, the last sign-in method, list page sizes and the tenant branding cache. Expense drafts are server-side (`/api/v1/expenses/drafts`); the web app does not write them to browser storage.

## Default theme and tenant branding

The built-in default theme is the neutral `@manovaspace/tokens` palette (primary `#2563eb`). Fryto's brand colours (Anabi `#B82132` and the rest) are tenant data, set per tenant in Settings → Brand (`settings.branding.manage`), not built into the app.

## Access

Orbit Auth owns authentication and signs access tokens. Falak stores Orbit subject-to-role assignments and evaluates product permissions through the reusable Orbit Auth authorization package. The browser holds access tokens in memory and refresh tokens only in an HttpOnly cookie. User-selected roles and operator headers are never trusted.

A summary per role. Each role holds only what its row lists.

| Role | Permissions |
| --- | --- |
| Developer | Manova-only. The Owner set plus `system.manage` and `movements.read.own`. Hidden from tenant role lists; tenants cannot grant it; granted only by the staff path, `cmd/assign-role`. |
| Owner | The Admin set plus `users.admins.manage` (assign owner and admin roles) and `settings.modules.manage` (turn modules on or off). |
| Admin | Every module area: finance (entries, payments and voids, accounts, cheques, periods, history), inventory (catalog, receive, adjust, movements), sales day closes and channels, assets, parties (including sensitive reads and payment details), discrepancies, imports, people, reports, sites, branding, and IAM (roles, assignments, invites, suspend, audit). Cannot assign owner or admin roles. |
| Site manager | Finance entries, payments and voids, transfers, accounts (read, reconcile), cheques and guarantees; inventory (catalog, cost, balances, adjust, receive, movements); sales day closes; assets (read, write, move, dispose, counts, cost); parties (read, write); discrepancies; site-scoped assignments, roles read, invites and suspend; sites read; people work logs. |
| Accountant | Finance entries, payments and voids, export, categories, history and restore, accounts, cheques and guarantees; reports; sites; sales day close read; discrepancies read; assets (read, cost, history); party names read. No inventory, IAM or user management. |
| Cashier | Own finance entries only (`finance.entries.read.own`, `finance.entries.write.own`); sales day closes (read, write, finalize); sites read; party names read. No void, no transfers, no standalone payments. |
| Supervisor | Inventory (catalog read, balances, adjust, receive, write, all movements); discrepancies read; assets (read, move, history). No finance, sales or user management. |
| Staff | Inventory catalog read, inventory write, receive, and own movements. No finance, sales or user management. |

The source of truth is `apps/api/internal/modules/identity/permissions.go` (eight
code-seeded system roles synced by `SyncSystemRoles`). The full role-by-permission
matrix is in `docs/product/permissions-visibility.md`. Dev accounts and
seed data are described in `apps/api/docs/dev-data.md`.

The first Admin of tenant #1 (Fryto) is bootstrapped with `go run ./cmd/assign-role -subject <orbit-subject> -role admin` from `apps/api`, after migrations. Users sign in through Orbit Auth once; their verified subject appears in Settings as pending. Owners and Admins can assign or revoke roles there; only an Owner assigns the Owner and Admin roles. A signed-in Orbit account without a Falak role can see only the pending-access screen.

### Inventory persistence

Inventory is API-backed. The old browser mock-data reset and import paths were removed; the API seed command is an explicit, idempotent development bootstrap and never imports localStorage.

Demo web: [`fryto.falak.demo.manova.space`](https://fryto.falak.demo.manova.space) — served by Vercel with no edge auth; the Go API is `api.falak.demo.manova.space` behind shared Caddy. Sign-in is Orbit Auth in the app. See the handbook pages `handbook/docs/clients/manova/products/falak/services.md` and `handbook/docs/clients/manova/products/falak/tenancy-and-access.md`.

## Deployment environments

- Falak initially has one hosted environment: **dev**, with the API on Manova's shared VPS alongside demos and selected production services and the web app on Vercel.
- The tenant web host `*.falak.demo.manova.space` is a DNS-only wildcard CNAME to Vercel, so it no longer routes to host port `10102`; the demo deploy tarball is API only. `.github/workflows/vercel.yml` deploys the web app. The Go API is `api.falak.demo.manova.space` behind shared Caddy on host port `10101`; this is not a dedicated demo machine.
- The API attaches each new tenant host to the Vercel web project for TLS issuance. It does this only when `VERCEL_TOKEN` and `VERCEL_PROJECT_ID` are set; `VERCEL_TEAM_ID` is optional and needed only for a team project. Setting only one of the two is rejected. Names and descriptions are in `apps/api/.env.schema.yaml`; the parsing is `VercelFromEnv` in `apps/api/internal/platform/config/config.go`. Set the values in the environment, never in the repository.
- Shared Caddy configuration lives in `clients/manova/manova-infra/caddy/falak-api.caddy`; Caddy ownership and reloads stay in `manova-infra`.
- Staging and production are future environments. Do not add their routes, ports, or secrets until they are provisioned.
- When another environment is added, give it its own hostname, allocated host port, Compose project/configuration, and environment config; route it through shared Caddy to its matching upstream. Keep Caddy ownership in `manova-infra`.
- Inventory, expenses, role assignments, and People are PostgreSQL-backed. Expense files use a private environment-specific bucket on Manova's shared S3-compatible service with bucket-scoped credentials. Back up the database and objects under one recovery plan. Do not treat localStorage as a security boundary.
- See [`DEPLOYMENT.md`](DEPLOYMENT.md).

## Docs

| Topic | Path |
| --- | --- |
| Frontend architecture (current implementation) | `docs/FRONTEND_ARCHITECTURE.md` |
| Accounts, invitations and access | `docs/accounts-and-access.md` |
| Falak overview | `handbook/docs/clients/manova/products/falak/overview.md` |
| Falak architecture | `handbook/docs/clients/manova/products/falak/architecture.md` |
| Tenancy and access | `handbook/docs/clients/manova/products/falak/tenancy-and-access.md` |
| UI rules | `docs/ui/rules.md` |
| UI and product decisions (dated) | `docs/ui/decisions.md` |
| Flow specs | `docs/flows/README.md` |
| Archived plans and specs (history only) | `docs/archive/` |
| Inventory module | `handbook/docs/clients/manova/products/falak/modules/inventory.md` |
| Finance module | `handbook/docs/clients/manova/products/falak/modules/finance.md` |
| People module | `handbook/docs/clients/manova/products/falak/modules/people.md` |
| Services | `handbook/docs/clients/manova/products/falak/services.md` |
| Fryto tenant profile | `handbook/docs/clients/fryto/overview.md` |
| Orbit frontend setup | `handbook/docs/orbit/guides/orbit-frontend-setup.md` |

## Structure

```
falak/
├── apps/web/           # @falak/web — Next.js UI (port 10102)
│   └── src/app|components|lib
├── apps/api/           # modular Go/Fiber API (port 10101; PostgreSQL + private S3-compatible storage)
├── apps/console/       # @falak/console — internal staff console, Next.js (port 10103)
├── packages/core/      # @falak/core — Inventory domain and API client
├── packages/people/    # @falak/people — employees, payroll math, KPI evaluations
├── packages/web-shared/ # @falak/web-shared — shared i18n provider and token generation for web and console
├── packages/versioning/ # @manovaspace/versioning — shared build identity and system diagnostic utilities
├── Dockerfile          # image (npm @manovaspace/*; no workspace dependencies)
└── docker-compose.yml  # host 10102 → container 3000
```

## Session pre-flight

1. `o port list` — confirm port 10102
2. `bun run selfcheck` — verify core domain and mocked API asserts pass before making edits
3. `git log --oneline -6 origin/main` — inspect recent commits

## Definition of done

- [ ] `bun run selfcheck` exits 0 (core domain, persona, and mocked API asserts)
- [ ] `bun run test` exits 0 (web locale, normalized search, back-navigation and data-layer asserts)
- [ ] `bun run typecheck` exits 0
- [ ] `bun run lint` exits 0
- [ ] `bun run build` exits 0
- [ ] `bun run check:ui` exits 0
- [ ] UI changes: attach the `bun run ui:gallery` contact sheet for changed routes
- [ ] UI or flow changed: `docs/ui/rules.md`, `docs/ui/decisions.md` and the flow spec in `docs/flows/` updated in the same pull request

## Issue workflow

Work is tracked in GitHub Issues (`manovaspace/falak`). Labels show the state of an issue:

- `draft`: needs refinement or an owner decision. Agents do not pick it up.
- `ready`: a solid spec (context, behaviour, acceptance, files, dependencies). Agents pick it up.
- `in-progress`: being worked on. At most three issues workspace-wide.
- `blocked`: waiting on something outside the session.
- `stale`: paused for a long time.

A closed issue is done. `triage` and `backlog` are deprecated; do not use them.

## Do / don't


- **Storage compatibility:** items carry a storage condition (`icebox`, `fridge`, `ambient`); the API refuses a movement into a location that cannot hold it (`StorageMismatch`, `apps/api/internal/modules/inventory/movement_batches.go`).
- Import domain/storage from `@falak/core` — not duplicated under the app.
- Expense, identity, and role APIs are implemented in Go/Fiber. Apply schema changes with `DEFAULT_ORG_ID=461c9ad2-afef-4f6c-810c-0a828a51c23f APP_DB_ROLE=falak go run ./cmd/migrate` (see [`apps/api/docs/migrations.md`](apps/api/docs/migrations.md)); the server does not create schema or fall back to memory.
- PostgreSQL is mandatory for API startup. Inventory is API-backed; People data is API-backed; the client never decides authorization.
- Prefer npm semver for `@manovaspace/*` outside the Manova workspace `workspace:` co-dev path.
- Do not mix payroll/KPI entities into `@falak/core`; People is a sibling module (see the handbook page `handbook/docs/clients/manova/products/falak/modules/people.md`).
- GitHub: `https://github.com/manovaspace/falak` (private)

## Verification

```bash
bun install
bun run selfcheck          # core domain, persona, and mocked API asserts
bun run test               # web: locale-tag, normalized search, back-navigation, data layer
bun run typecheck
bun run lint
bun run build
cd apps/api && GOWORK=off go build ./...
```

<!-- manova:conventions v1 — generated from manovaspace/ci conventions/core.md; edit it there -->
## Shared conventions

These rules apply to every Manova repository. They are copied from `manovaspace/ci` (`conventions/core.md`); change them there, not here.

### Delivery

1. Never push to `main`. Every change goes on a topic branch (`feat/<name>`, `fix/<name>`, `refactor/<name>`, `docs/<name>`, `chore/<name>`) and reaches `main` through a pull request.
2. One pull request does one thing. An unrelated problem you find on the way becomes an issue, not part of this change.
3. Pull request titles and commit messages follow Conventional Commits (`feat:`, `fix:`, `docs:`, `refactor:`, `chore:`, `test:`; `!` for a breaking change). Releases are computed from them.
4. Merge with squash once the checks are green. Do not use `--no-verify`; if you ever must, say so in the pull request.

### Checks

5. CI runs `manovaspace/ci@v1`. Run the same gate locally before you push; a red check is fixed, not skipped.
6. Tool versions (Go, Node, Bun, linters) come from `ci/versions.env` in `manovaspace/ci`. Do not pin a different version in this repository.
7. A behaviour change comes with a test that fails without it. Do not delete or weaken a test to make a change pass.

### Secrets

8. Never commit a secret, token, password, private key or `.env` file. Commit `.env.example` with placeholders instead.
9. Never print a secret in logs, test output, error messages or pull requests. Read secrets from the environment or a file at run time.

### Runtime

10. Containers talk to each other by name on a Docker network. Do not publish a port on the host unless a person or a host process needs it, and then bind `127.0.0.1`, never `0.0.0.0`.
11. Configuration comes from the environment. A service with a missing required setting refuses to start; it never falls back to a built-in secret or a development default in production.
12. Port numbers come from the workspace port registry. Do not invent a port.

### Documentation

13. This repository explains itself: `README.md` says how to set up, run, test and deploy it; `AGENTS.md` holds its binding rules; repository decisions live in `docs/decisions/`.
14. Write plain, short sentences. Keep exact names, paths, commands and versions. Do not document what the code already says.
<!-- /manova:conventions -->
