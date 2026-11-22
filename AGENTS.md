---
see_also:
  - handbook/docs/clients/manova/products/falak/overview.md
  - handbook/docs/clients/manova/products/falak/architecture.md
  - handbook/docs/clients/manova/products/falak/tenancy-and-access.md
  - handbook/docs/clients/manova/products/falak/web-requirements.md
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

Falak — operations SaaS platform owned by Manova (inventory, finance, and tenant operations). Fryto is tenant #1. Inventory, identity, roles, and expenses use the Go API and PostgreSQL; People (payroll and KPI records) is a separately subscribed module stored on the API as one versioned document per organization. Follows Goldstein/Abshodeh (`~/Dev/abshodeh`) UI/UX conventions and `@manovaspace/ui` design system. Bun monorepo: `apps/web` + `packages/core` + `packages/people`, with a modular Go API in `apps/api`.

## Product constraints

**Mobile and tablet first, together; desktop second.** Design and verify every screen at 390 px and 768 px before 1440 px. Tables become lists/cards below `md`, multi-step flows use full-screen sheets below `md`, touch targets are ≥ 44×44 px, no hover-only affordances.

**Finance and Expenses domain boundary (ADR-052, ADR-053).** `finance` owns expenses, payments, and expense categories; `inventory` owns stock, items, locations, and movements. They are two bounded modules in one deployable, interacting strictly across Go port interfaces with no direct cross-module SQL queries. Expense lines exist as a relational table (`expense_lines`), with organization capability `expense_lines_enabled` controlling UI and validation. Keep expense data access behind typed API clients, and preserve module boundaries.

Rules, verification checklist and the expenses boundary: [`docs/PRODUCT-CONSTRAINTS.md`](docs/PRODUCT-CONSTRAINTS.md) and the handbook page `handbook/docs/clients/manova/products/falak/web-requirements.md`.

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

- Next.js 16 App Router (`apps/web`) — `en`/`fa` via Settings (localStorage); no `next-intl`. English is a labelled beta: login, shell and navigation, Home, the inventory list, the movement wizard, Activity and Settings are translated; catalog editing, People, Reports, Team internals and expenses stay Persian.
- `@falak/core` — inventory domain + typed API client (workspace package)
- Web data layer (`apps/web/src/lib/data`) — TanStack Query over the typed client; `useStore()` merges API inventory (items, categories, locations, balances, operators) with the API-backed People document. Inventory and expenses are never persisted in the browser; screens write through `CatalogActions` and the async movement wizards.
- `@falak/people` — payroll / KPI domain; the records live on the API (`GET/PUT /api/v1/people/state`, one versioned document per organization, optimistic concurrency, entitlement `people`, permission `people.manage`). The package no longer reads records an older build saved in the browser; that one-time import was removed with no migration shim.
- `@manovaspace/tokens` / `@manovaspace/ui` use published semver packages (`@manovaspace/tokens@^1.0.0`, `@manovaspace/ui@^1.0.0`)
- `@manovaspace/versioning` is self-contained in `packages/versioning` (Open Commons package)
- Biome, Tailwind 4, TypeScript, Bun 1.4 · Node ≥24

## Non-negotiables

1. **Zero raw inline styles or hex codes** — never use `style={{ color: ... }}` or hardcoded hex. Use Tailwind semantic tokens (`bg-card`, `border-border`, `text-foreground`).
2. **Import UI from `@manovaspace/ui` only** — never import raw primitives or third-party icons (`lucide-react`, `react-icons`) directly in apps. Before writing UI, read `apps/web/node_modules/@manovaspace/ui/dist/agents/index.md`.
3. **Bilingual Persian/English consistency** — all user-visible numerals on `fa` pages must render in Persian (`۰-۹`) via `<DataValue>`, `DecimalInput`, and `formatLocaleNumber`.
4. **Adaptive Shell (Desktop + Mobile)** — mobile and tablet first, verified at 390 px and 768 px before 1440 px. `NavRail` appears from `lg`, `ShellHeader` at every width, and thumb navigation in the bottom bar below `lg`. No phone mock-up frame on desktop.
5. **Entity Browser standard** — all directories, tables, movement ledgers, catalog screens, and employee lists must use `EntityBrowser` with search, filter chips, and empty states.
6. **Persistence boundaries** — Inventory, expenses, identity, and role assignments use the authenticated API and PostgreSQL. People is API-backed (`people` schema, one versioned document per organization) and never persisted in the browser; do not add in-memory Inventory fallback or treat client state as authorization.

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
- Each tenant is its own origin, so `localStorage` (expense drafts, locale, remembered organization) and the refresh cookie (`falak_refresh`, host-only) are isolated per tenant without further work.

## Default theme and tenant branding

The built-in default theme is the neutral `@manovaspace/tokens` palette (primary `#2563eb`). Fryto's brand colours (Anabi `#B82132` and the rest) are tenant data, set per tenant in Settings → Brand (`settings.branding.manage`), not built into the app.

## Access

Orbit Auth owns authentication and signs access tokens. Falak stores Orbit subject-to-role assignments and evaluates product permissions through the reusable Orbit Auth authorization package. The browser holds access tokens in memory and refresh tokens only in an HttpOnly cookie. User-selected roles and operator headers are never trusted.

| Role | Permissions |
| --- | --- |
| Developer | Everything, including assigning Admin and Developer roles |
| Owner | Admin, plus `users.admins.manage` (assign admin and developer roles) and `settings.modules.manage` (turn modules on or off) |
| Admin | User/role assignment (not Admin or Developer), catalog management, inventory workflows, expenses and exports |
| Supervisor | Inventory workflows, adjustments and all movements. No expenses or user management |
| Staff | Permitted inventory workflows on own movements. No expenses or user management |

The source of truth is `apps/api/internal/modules/identity/permissions.go`. The
database check constraint in migration 00009 must match it. Dev accounts and
seed data are described in `apps/api/docs/dev-data.md`.

The first Admin of tenant #1 (Fryto) is bootstrapped with `go run ./cmd/assign-role -subject <orbit-subject> -role admin` from `apps/api`, after migrations. Users sign in through Orbit Auth once; their verified subject appears in Settings as pending. Admins can assign or revoke roles there. A signed-in Orbit account without a Falak role can see only the pending-access screen.

### Inventory persistence

Inventory is API-backed. The old browser mock-data reset and import paths were removed; the API seed command is an explicit, idempotent development bootstrap and never imports localStorage.

Demo web: [`fryto.falak.demo.manova.space`](https://fryto.falak.demo.manova.space) — served by Vercel with no edge auth; the Go API is `api.falak.demo.manova.space` behind shared Caddy. Sign-in is Orbit Auth in the app. See the handbook pages `handbook/docs/clients/manova/products/falak/services.md` and `handbook/docs/clients/manova/products/falak/tenancy-and-access.md`.

## Deployment environments

- Falak initially has one hosted environment: **dev**, with the API on Manova's shared VPS alongside demos and selected production services and the web app on Vercel.
- The tenant web host `*.falak.demo.manova.space` is a DNS-only wildcard CNAME to Vercel, so it no longer routes to host port `10102`; the demo deploy tarball is API only. `.github/workflows/vercel.yml` deploys the web app. The Go API is `api.falak.demo.manova.space` behind shared Caddy on host port `10101`; this is not a dedicated demo machine.
- Shared Caddy configuration lives in `clients/manova/manova-infra/caddy/falak-api.caddy`; Caddy ownership and reloads stay in `manova-infra`.
- Staging and production are future environments. Do not add their routes, ports, or secrets until they are provisioned.
- When another environment is added, give it its own hostname, allocated host port, Compose project/configuration, and environment config; route it through shared Caddy to its matching upstream. Keep Caddy ownership in `manova-infra`.
- Inventory, expenses, role assignments, and People are PostgreSQL-backed. Expense files use a private environment-specific bucket on Manova's shared S3-compatible service with bucket-scoped credentials. Back up the database and objects under one recovery plan. Do not treat localStorage as a security boundary.
- See [`DEPLOYMENT.md`](DEPLOYMENT.md).

## Docs

| Topic | Path |
| --- | --- |
| Frontend architecture (current implementation, under redesign) | `docs/FRONTEND_ARCHITECTURE.md` |
| Accounts, invitations and access | `docs/accounts-and-access.md` |
| Falak overview | `handbook/docs/clients/manova/products/falak/overview.md` |
| Falak architecture | `handbook/docs/clients/manova/products/falak/architecture.md` |
| Tenancy and access | `handbook/docs/clients/manova/products/falak/tenancy-and-access.md` |
| Web requirements | `handbook/docs/clients/manova/products/falak/web-requirements.md` |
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
- [ ] Docs updated in `handbook/docs/clients/manova/products/falak/` if specs or UX changed

## Do / don't


- **UI System & Design Tokens (Abshodeh / Goldstein standard)**:
  - Always import UI from `@manovaspace/ui` and tokens from `@manovaspace/tokens`.
  - **Zero Raw Inline Styles**: Never use ad-hoc `style={{ color: "var(--primary)" }}` or `style={{ borderColor: ... }}`. Always use standard Tailwind semantic tokens: `bg-card`, `border-border`, `text-foreground`, `text-muted-foreground`, `bg-surface-sunken`, `bg-primary`.
  - **Adaptive Shell (Desktop + Mobile)**: Mobile and tablet first, verified at 390 px and 768 px before 1440 px. `ShellHeader` sits at every width; from `lg` it pairs with the `@manovaspace/ui` `NavRail` and a wide fluid content area (`max-w-7xl`), and below `lg` the layout adds greasy-thumb bottom navigation and the 4-Action Wizard. Never frame desktop as a phone mock-up.
  - **Entity Browser Standard**: All directories, balance tables, movement audit logs, and catalog screens MUST follow the `EntityBrowser` pattern (`@manovaspace/ui`): search toolbar, filter chips, responsive data table, and empty states.
  - **Persian/Bilingual Conventions**: All user-visible numerals on `fa` pages MUST render in Persian numerals (`۰-۹`) using `<DataValue>`, `DecimalInput`, and `formatLocaleNumber`, with clean Latin numbers (`0-9`) in API and state.
  - **Typography Tokens**: Vazirmatn is the only webfont loaded. Every `--font-*` role in `public/theme.json` must resolve to `var(--font-vazirmatn)`; `--font-mono` is only for machine-readable ASCII. Never apply `font-mono` to labels, numbers, dates or Persian text — an unloaded family falls back to the system font and breaks consistency.
  - **Storage Compatibility**: Cold-chain storage requirements (`icebox` ❄️, `fridge` 🧊, `ambient` 📦) must be verified when assigning items to storage capabilities.
- Import domain/storage from `@falak/core` — not duplicated under the app.
- Expense, identity, and role APIs are implemented in Go/Fiber. Apply schema changes with `DEFAULT_ORG_ID=461c9ad2-afef-4f6c-810c-0a828a51c23f APP_DB_ROLE=falak go run ./cmd/migrate` (see [`apps/api/docs/migrations.md`](apps/api/docs/migrations.md)); the server does not create schema or fall back to memory.
- PostgreSQL is mandatory for API startup. Inventory is API-backed; The People document is API-backed; the client never decides authorization.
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

History (`/inventory/history`) filters live in the URL; item selection uses the dedicated `/inventory/history/items` picker page.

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
