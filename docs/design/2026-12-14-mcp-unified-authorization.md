---
title: Read-only MCP server and unified authorization layer
status: accepted
date: 2026-12-14
scope: falak (identity, mcp, reports, expenses, inventory, parties), orbit-auth, orbit-api-gateway, manova-infra
related: ADR-060, ADR-062, ADR-089, ADR-090, ADR-091, 2026-11-27-iam-design.md
issue: manovaspace/falak#1355
---

# Read-only MCP server and unified authorization layer

Status: **accepted 2026-12-14** (v1 Phases 1–3 `#1356`–`#1358`, context-auth refactor `#1359`/`#1368`, `#1373`, controlled write staging `#1371`, and staff MCP tools `#1370` implemented on `main`; `#1369` deferred). Records [manovaspace/falak#1355](https://github.com/manovaspace/falak/issues/1355).

## 1. Goal and non-goals

1. **v1 goal:** Ship a read-only Model Context Protocol (MCP) server so Falak owners and managers can query their organization from ChatGPT and Gemini web apps with **identical effective permissions, scopes, masking, and module entitlements** as the Falak web app.
2. **Long-term architecture goal:** Define one unified authorization layer shared by the web app, `/api/v1`, MCP, and future SDKs/integrations, using OAuth 2.1 + PKCE (`S256`), RFC 9728 Protected Resource Metadata, RFC 8707 audience-bound tokens, immediate user/admin connection revocation, and full two-layer auditing.
3. **Out of scope for v1:** Public developer portal/API keys/webhooks and building service accounts (`2026-11-27-iam-design.md` §11). Controlled write staging (`create_expense_draft`, `mcp:write`, org ceiling, human confirmation) shipped in `#1371`.

## 2. Owner decisions (2026-12-14)

| Topic | Decision / Direction |
|---|---|
| **1. Access scope** | Per-user MCP allowance managed by owners/admins in IAM; each allowed user connects their own assistant via OAuth sign-in. |
| **2. Delegated scopes** | None. Effective MCP permissions equal the user's live Falak IAM permissions (roles, site/location scopes, `.own`, masking, entitlements). v1 enforces a global read-only cap. |
| **3. Credential shape** | OAuth 2.1 authorization code + PKCE (`S256`) connect flow (sign in, pick organization, approve). No pasted API keys. |
| **3b. Visibility & revocation** | **Both** users themselves (self-service `/me` "Connected AI assistants") and owners/admins (IAM/Members, respecting role hierarchy) can list and revoke connections. Revocation takes effect **immediately** on the next MCP call. |
| **3c. Allowance mechanism** | Direction: follow Falak's existing IAM cleanly. **Recommended:** pure IAM role permission (`ScopeOrg`, `RiskHigh`, `Privileged: false`) + dedicated add-on system role (`mcp_user`), no separate per-member toggle table. |
| **4. Audit scope** | **Audit everything in MCP:** connection/allowance lifecycle changes and every MCP tool call (allowed and denied), with strict redaction so masked fields are never leaked in audit logs. |
| **5. Host topology** | **Recommended:** single dedicated MCP host (`https://mcp.falak.<env>`) behind VPS Caddy, matching ADR-060 H7. |

## 3. Orbit Auth investigation (confirmed & unknowns resolved)

Checked against `clients/manova/falak` `main` (`c56d2898`), `orbit/orbit-auth` (`58c46c5`), `orbit/orbit-api-gateway` (`912b448`), `orbit/orbit-infra`, `clients/manova/manova-infra`, and GitHub open PRs/issues on 2026-12-14.

### 3.1 Confirmed baseline

- **Service topology:** `orbit-auth` (gRPC auth core) sits behind `orbit-api-gateway` (public REST edge). Falak reaches it via `ORBIT_AUTH_GATEWAY_URL` and `ORBIT_JWKS_URL`.
- **No third-party OAuth 2.1 AS exists today:** Neither `orbit-auth` nor `orbit-api-gateway` implements `/authorize`, `/token` (for authorization codes), consent, client registry, RFC 8414 metadata, or CIMD/DCR. The only OAuth flow is `orbit-auth` acting as an OIDC client of Google.
- **Browser refresh tokens are cookie-only in Falak:** `POST /api/v1/auth/refresh` (`apps/api/internal/modules/identity/auth_handler.go:218, 487`) and `POST /api/v1/session/org` (`org_handler.go:40`) depend on the HttpOnly `falak_refresh` cookie.
- **Access tokens:** RS256 signed by `orbit-auth` (`iss: "orbit-auth"`, `sub`, `iat`, `exp`, optional `org` UUID). Lifetime: 15 minutes access, 30 days rotating refresh token families (`orbit-auth/internal/domain/auth.go:27-30`, `migrations/022_refresh_token_families.sql`).

### 3.2 Resolution of Orbit Auth unknowns

| # | Unknown | Finding & evidence | Architectural consequence |
|---|---|---|---|
| **1** | **Unpublished/private OAuth work in `orbit-auth`, `orbit-api-gateway`, or `orbit-infra`?** | **None.** GitHub `manovaspace/orbit-auth` has only open PR #139 / issue #138 (RFC 6238 TOTP step-up). `manovaspace/orbit-api-gateway` has only issue #83 (staff org routes), zero open PRs. `manovaspace/orbit-infra` has zero open issues/PRs; local `orbit/orbit-infra` OAuth references are solely `oauth2-proxy` + Keycloak for internal staff SSO (`core/docker-compose.yml`, `core/caddy/Caddyfile`, `core/keycloak/realm-staff.json`). | All third-party OAuth 2.1 AS work is net-new and must be designed and phased explicitly. |
| **2** | **Why `/.well-known/*` returns 404 on `auth.falak.demo.manova.space` and where Falak fetches JWKS in deployment?** | Verified in `handbook/docs/clients/manova/products/falak/deployment.md` (lines 130–141, 185–189): in demo, Falak containers join the external `manova-preview` Docker network and fetch JWKS internally via `ORBIT_JWKS_URL=http://manova-preview-gateway-1:10001/.well-known/jwks.json` (`orbit-auth/token/access.go:276-294` allows plain HTTP only for single-label container names). Meanwhile `auth.falak.demo.manova.space` is matched by the `*.falak.demo` CNAME to Vercel (`handbook/docs/clients/manova/products/falak/domains.md:19`), and `apps/web/next.config.ts:161-168` only rewrites `/api/v1/:path*`, so `/.well-known/*` hits Next.js and returns HTML 404. | Internal Falak verification via `manova-preview-gateway-1` is intentional. Exposing public `/.well-known/oauth-authorization-server` and `/oauth/*` on `auth.falak.<env>` requires routing `auth.falak.<env>` to VPS Caddy / gateway (while preserving `/api/v1/sso/google/callback`). |
| **3** | **Can Orbit API tokens (`oat_`) carry an org, and are they for delegated users or service accounts?** | `orbit-auth/internal/infrastructure/postgres/migrations/003_password_api_tokens.sql:8-18` defines `api_tokens(id, user_id, name, prefix, token_hash, scopes, expires_at, revoked_at, created_at)` with **no `org_id` column**. `ValidateApiToken` (`orbit-auth/api/proto/auth/v1/auth.proto:110-117`) returns `user_id` and `scopes` only. `ADR-016` defines `oat_` tokens as static bearer keys for API clients / future service accounts. | **Do not** use `oat_` API tokens for ChatGPT/Gemini user delegation. Keep `oat_` tokens for future service accounts (`2026-11-27-iam-design.md` §11) and use OAuth 2.1 authorization code + PKCE + JWT access tokens + rotating refresh families for MCP. |
| **4** | **Can Orbit Auth access tokens carry `aud` (RFC 8707) and `client_id` without breaking existing verifiers?** | **Yes, wire-compatible — with a mandatory security check.** `AccessClaims` (`orbit-auth/token/access.go:39-42`) embeds `jwt.RegisteredClaims` (which already has `Audience` and `ID`/`jti`). `ParseAccessToken` (`access.go:222-256`) verifies `RS256`, `exp`, `iat`, `iss == "orbit-auth"`, and `sub`, and is used across `orbit-auth/internal/infrastructure/grpc/auth.go:164`, `waypoint-api/internal/httpapi/auth.go:81`, and `falak/apps/api/internal/modules/identity/identity.go:310,418`. Because `ParseAccessToken` does **not** check `jwt.WithAudience(...)`, existing verifiers will not crash on tokens with `aud`, **but** neither do they automatically reject wrong-audience tokens. | Add optional `aud`, `client_id` (or `azp`), `scope`, and `conn_id` (`jti`) claims to `AccessClaims`. Enforce strict audience validation in **both** servers: `mcp.falak.<env>` requires `aud` contains `https://mcp.falak.<env>`; public `/api/v1` middleware rejects tokens carrying `aud = https://mcp.falak.<env>` so MCP tokens cannot hit write endpoints directly. |
| **5** | **Do ChatGPT and Gemini require predefined clients, CIMD, or DCR?** | MCP authorization spec (2025-11-25) mandates OAuth 2.1 + PKCE (`S256`), RFC 9728 Protected Resource Metadata, and RFC 8707 Resource Indicators (`aud`), and prefers **CIMD** (`draft-ietf-oauth-client-id-metadata-document`) over unauthenticated DCR (RFC 7591). OpenAI Apps SDK supports CIMD, DCR, or predefined OAuth clients with `S256` PKCE. Google Connected Apps (`developers.google.com/connected-apps/mcp/oauth`) supports DCR or manual Client ID/Secret pre-registration with `S256` PKCE and redirect URIs under `https://oauth-redirect.googleusercontent.com/...`. | Support **predefined allowlisted clients** (for Gemini manual Client ID/Secret and known connectors) plus **CIMD** (HTTPS URL `client_id` metadata fetch with strict SSRF guards, exact `client_id == url`, and exact `redirect_uri` match). **Defer open unauthenticated DCR** to avoid DB spam and client impersonation risks. |

## 4. Architecture decisions

### 4.1 MCP server placement: Option C (Option A for v1)

- **v1 (Option A — thin MCP layer over internal/verified `/api/v1`):** Run the MCP server on its own ADR-058 port inside Falak's `10100–10149` block, translating MCP tool calls into calls against Falak's existing HTTP handlers/endpoints. This structurally guarantees 100% parity with the web app (entitlements, RBAC, contained scopes, `.own`, masking, money units, structured refusals).
- **Why Option B (in-process over shared use cases) is blocked today:** Auditing the candidate v1 handlers shows that **every module's masking and record-level scope filtering depends directly on `fiber.Ctx`** (`c.Locals("principal")` / `c.Locals("checker")`), not `context.Context`:
  - `apps/api/internal/modules/reports/handler.go:433,460` (`siteScopeFor(c fiber.Ctx, ...)`, `canUnmaskPayroll(c fiber.Ctx)`)
  - `apps/api/internal/modules/expenses/mask.go:74` (`maskExpenseForCaller(c fiber.Ctx, ...)`) and `money_accounts.go:147` (`canUnmaskMoneyAccountIdentifiers(c fiber.Ctx)`)
  - `apps/api/internal/modules/expenses/site_scope.go:221` (`requireSiteEntryAccess(c fiber.Ctx, ...)`)
  - `apps/api/internal/modules/inventory/mask.go:34` (`canReadInventoryCost(c fiber.Ctx)`) and `handler.go:747,792` (`stockScopeFor`, `balancesReadAllowed`)
  - `apps/api/internal/modules/parties/mask.go:13` (`canUnmaskSensitiveFiber(c fiber.Ctx)`)
- **Long-term (Option C — Hybrid):** Refactor those helpers to read from `context.Context` via `identity.ContextHasPermission`, `identity.AllowedSites`, and `identity.AllowedLocations` (`identity/identity.go:105-156`) when building shared Go use cases for SDKs and in-process transports.

### 4.2 Token audience & global read-only boundary (RFC 8707 compliance)

To satisfy RFC 8707 ("no raw token passthrough") and Core Requirement #5 (an MCP token cannot perform writes even if sent directly to `/api/v1`):

1. **Client → `mcp.falak.<env>`:** Sends `Authorization: Bearer <mcp_jwt>` where `aud` = `https://mcp.falak.<env>`, `scope` = `mcp:read`, `org` = `<org_uuid>`, `sub` = `<user_uuid>`, `client_id` = `<client>`, `conn_id` = `<grant_uuid>`.
2. **`mcp.falak.<env>` validation:** Verifies RS256 signature via Orbit JWKS, enforces `aud` contains `https://mcp.falak.<env>`, enforces `mcp:read` scope, verifies active user/org/membership state, checks `conn_id` is not revoked, and checks the user's Falak MCP allowance (`settings.mcp.use`).
3. **Public `/api/v1` protection:** Falak's public HTTP authentication middleware rejects tokens carrying `aud = https://mcp.falak.<env>` (so an MCP token leaked to a client cannot be replayed against `POST/PUT/PATCH/DELETE /api/v1/...`).
4. **MCP → Falak API internal call:** Option A calls Falak API over the private Docker network (internal service boundary or allowlisted read-only internal adapter) passing verified `(sub, org, conn_id, client_id)` and channel attribution `via: mcp:<client>`, executing only `GET` read paths while a global v1 read-only guard refuses all mutations.

### 4.3 Authorization server location: Option 1 (Orbit Auth core + Falak consent & allowance)

Orbit Auth (`deployment.md:188-189`) exclusively holds the RS256 JWT signing private keys and owns refresh token families; Falak exclusively holds product role assignments (`settings.mcp.use`). Neither repo alone has both.

- **Orbit Auth (`orbit-auth` + `orbit-api-gateway`) owns:**
  - OAuth client registry (predefined clients + CIMD resolver/cache).
  - `oauth_connections` table (`id`, `user_id`, `org_id`, `client_id`, `client_name`, `scopes`, `created_at`, `last_used_at`, `revoked_at`, `revoked_by`).
  - Authorization code issuance & PKCE (`S256`) + `resource` (RFC 8707) validation (`oauth_codes`, single-use, short TTL).
  - Refresh token family rotation bound to `connection_id` (reuse revokes the entire family and connection).
  - JWT minting with `org`, `aud`, `client_id`, `scope`, `conn_id`.
  - OAuth 2.1 endpoints (`/.well-known/oauth-authorization-server`, `/oauth/token`, `/oauth/revoke`) and connection management/revocation gRPC/gateway APIs.
- **Falak (`api.falak.<env>` / `auth.falak.<env>`) owns:**
  - The browser login + organization selector + consent UI (using Falak's existing sign-in methods: password or Google via `auth.falak.<env>`).
  - Checking active org membership + Falak MCP allowance (`settings.mcp.use`) before showing consent — if denied, showing the structured refusal naming who can grant access (`fixable_by`).
  - Requesting Orbit Auth to mint the authorization code upon user approval, and writing `mcp.connection.created` to `identity.iam_audit`.

### 4.4 Host topology (Q5 recommendation)

- **Single dedicated MCP host:** `https://mcp.falak.<env>` (`mcp.falak.demo.manova.space` in demo, `mcp.falak.manova.space` in production), served by VPS Caddy (own A record + Cloudflare DNS-01 TLS cert, matching `api.falak.demo.manova.space`) routing to the MCP service port in Falak's ADR-058 block (`10100–10149`).
- **Why not tenant hosts (`<slug>.falak.<env>`):**
  1. Preserves ADR-060 H7 ("One API host. Tenancy comes from the token, never from the API host") and future custom tenant domains (H8).
  2. Gives ChatGPT and Gemini a single canonical MCP endpoint URL and RFC 9728 `resource` / `aud` identifier across all organizations.
  3. Avoids Vercel Next.js proxy hops, serverless streaming timeouts (Streamable HTTP / SSE), and per-tenant `vercel certs issue` steps (`domains.md`).
- **Mandatory prerequisites caught in code:**
  1. Add `"mcp"` to `RESERVED_LABELS` in `apps/web/src/lib/tenant/host.ts:22-56` and `reservedSlugs` in `orbit-auth/internal/domain/slug.go:27-34` (today `"mcp"` matches `^[a-z][a-z0-9-]{1,28}[a-z0-9]$` and could be claimed by a tenant).
  2. Route `auth.falak.<env>` directly to VPS Caddy / gateway for OAuth AS endpoints (`/.well-known/oauth-authorization-server`, `/oauth/*`) while keeping `/api/v1/sso/google/callback` working seamlessly.

## 5. Unified authorization layer & MCP allowance (3c)

### 5.1 One authorization decision point

Every request (web `/api/v1`, MCP tool call, or future SDK/in-process call) passes through the same ordered gate:

1. **Token & channel:** Valid Orbit RS256 token via JWKS; `aud` matches the receiving server; extract `(sub, org, client_id, conn_id, scope)`. Missing `org` → `403 org_required`.
2. **Lifecycle states (`identity.States`):** Account active (`401 invalid_token` if disabled), org provisioned (`403 org_not_provisioned`) and active (`403 org_suspended`), membership active (`403 member_suspended` / `403 membership_removed`).
3. **MCP gate (when channel is MCP):**
   - `conn_id` is active (`revoked_at IS NULL`) — **checked live on every request** (short TTL or event-invalidated lookup, fail-closed) so user/admin revocation is immediate.
   - Caller holds the MCP allowance permission in `org`.
   - Global v1 read-only guard: `scope` contains `mcp:read` and any mutation is rejected before routing.
4. **Module entitlement (`entitlements.RequireModule`):** Disabled module → `403 module_not_enabled`.
5. **Permission & contained scope (`identity.Authorizer`):** `Check` / `AllowedSites` / `AllowedLocations` (`org ⊃ site ⊃ location`) + `.own` record filter.
6. **Field masking & response shaping:** `inventory.cost.read`, `parties.sensitive.read`, `people.payroll.read` applied identically to web responses.

### 5.2 MCP allowance in Falak IAM (Q3c recommendation)

Stick strictly to Falak's role-based IAM ([ADR-089](https://github.com/manovaspace/falak/blob/main/docs/decisions/089-iam.md)) — **role permission only, no separate per-member toggle table**:

- **Permission spec:**
  - Key: `settings.mcp.use` (uses existing core `settings` module per ADR-089 §3.1; alternative `integrations.mcp.use` if `integrations` is registered as a core module).
  - `Scopes: []ScopeType{ScopeOrg}`
  - `Risk: RiskHigh` (audit reason required when editing custom roles or assignments)
  - **`Privileged: false`** — critical because `requirePrivilegedGrant` (`apps/api/internal/modules/identity/iam_handler.go:1215`) restricts `Privileged: true` permissions to holders of `users.admins.manage` (Owner/Developer only), which would block Admins from granting MCP access. `ScopeOrg` and omitting the key from `site_manager` already prevent site managers and non-admins from granting it.
- **Role distribution:**
  - Included by default in system roles `owner`, `admin`, and `developer`.
  - Omitted from `site_manager`, `accountant`, `cashier`, `supervisor`, and `staff` by default.
  - Seed a single-permission add-on system role `mcp_user` (holding only `settings.mcp.use`). Because Falak supports multiple role assignments per subject (`identity.role_assignments`), Owners/Admins can grant or revoke MCP access to any individual member in one assignment (including optional `expires_at`), with full `iam_audit`, `iam.review.read`, `GET /api/v1/me/capabilities`, structured `403` (`fixable_by`), and `POST /api/v1/me/access-requests` support.

## 6. Two-layer audit & immediate revocation (3b, 4)

### 6.1 Connection visibility & immediate revocation (Q3b)

- **User self-service (`/me` → "Connected AI assistants"):** Lists the caller's connections in the active org (`client_name`, `connected_at`, `last_used_at`, `status`) and allows revoking any connection.
- **Organization governance (`/org/mcp`):** Owners and admins manage MCP write settings, inspect and revoke organization connections, and read the MCP audit log. The route is listed in the org overview and manifest.
- **Owner/Admin governance (IAM / Members):** Owners and Admins (holding `iam.members.suspend` or `iam.assignments.manage`, respecting hierarchy so Admins cannot revoke Owner/Developer connections) can list and revoke any member's connections.
- **Offboarding / suspension / role removal:** Suspending or removing a member (`iam.members.suspend` / removal), revoking their MCP role assignment, or revoking a connection immediately invalidates their MCP access on the very next tool call.

### 6.2 Two-layer append-only audit (Q4)

Because `identity.iam_audit` (`00026_iam_audit.sql`, `iamaudit/audit.go`) is a low-volume governance log readable by `iam.audit.read` (`RiskLow` in `permissions.go:408-416`), while an AI chat session can generate dozens of read calls—some touching `RiskHigh` masked fields (`people.payroll.read`, `parties.sensitive.read`)—MCP auditing uses two coordinated append-only, org-isolated (`FORCE ROW LEVEL SECURITY`) tables:

1. **Governance & lifecycle (`identity.iam_audit`):**
   - Allowance grants/revocations (existing `assignment.*` / `role.*` actions).
   - `mcp.connection.created` (actor, client, connection ID, org).
   - `mcp.connection.revoked` (actor — self, admin, or `system:token-reuse` — target member, connection ID, reason).
2. **Every MCP tool call (`identity.mcp_audit`):**
   - Append-only trigger (`BEFORE UPDATE OR DELETE` raises exception, matching `00026_iam_audit.sql`), RLS policy on `app.org_id`.
   - Columns: `id`, `org_id`, `created_at`, `actor_subject`, `client_id`, `connection_id`, `channel` (`'mcp'`), `tool_name`, `underlying_route`, `permission_checked`, `filter_summary` (`jsonb` — query params/site/date range only), `outcome` (`'allowed' | 'denied' | 'error'`), `refusal_code`, `sensitive_unmasked` (`text[]` — e.g. `['payroll']`, `['party_sensitive']`, `['inventory_cost']`), `record_count`, `duration_ms`, `request_id`.
   - **Privacy boundary:** Never store access/refresh tokens, cookies, raw response bodies, or unmasked `RiskHigh` values (salaries, national codes, IBANs, card numbers) in `mcp_audit`, so `iam.audit.read` holders never gain indirect access to masked data.

## 7. Finalized v1 read-only tool catalog & parity matrix

### 7.1 Verified endpoint, entitlement, scope, and masking map

Every candidate v1 tool maps to verified `/api/v1` endpoints:

| Tool | Endpoint(s) | Module gate (`httpapi/routes.go`) | Route permission(s) | Handler/store scope & masking (`apps/api`) |
|---|---|---|---|---|
| `whoami` | `GET /api/v1/auth/session`, `GET /api/v1/me/capabilities` | Core | Authenticated member (`MiddlewareVerified` / `Middleware("")`) | Returns active `org`, roles, `scoped_permissions`, enabled modules, field visibility states. |
| `cash_position` | `GET /api/v1/reports/cash` (`at`, `site`/`site_id`, `unit`) | `finance` (`routes.go:1226`) | `reports.read` (`reports/handler.go:33`) | `siteScopeFor` filters accounts to allowed sites (`reports/handler.go:212`); `rejectCashUnit` allows `IRR` or `TOMAN` only (`handler.go:185`). |
| `list_money_accounts` | `GET /api/v1/money-accounts`, `GET /api/v1/money-accounts/{id}` | `finance` (`routes.go:418`) | `finance.accounts.read` (`expenses/handler.go:242-248`) | `siteScopeFor` / `requireSitePermission`; masks `AccountNumber`, `CardNumber`, `IBAN` to last-4 unless `parties.sensitive.read` (`money_accounts.go:147,275`). |
| `unpaid_purchases` | `GET /api/v1/entries` (`type=out`, `payment_status` in `unpaid`/`partial`/`overdue`) | `finance` (`routes.go:418`) | `finance.entries.read` or `.own` (`expenses/handler.go:142`) | `entryReadScopeFor` narrows sites + `.own` (`entries.go:218`); `maskEntriesForCaller` redacts payroll rows unless `people.payroll.read` (`expenses/mask.go:74`). |
| `search_entries` | `GET /api/v1/entries`, `GET /api/v1/entries/{id}` | `finance` (`routes.go:418`) | `finance.entries.read` or `.own` (`expenses/handler.go:141-142,184`) | Same as above; single-entry `getEntry` checks `requireTransferSitesAccess` on both transfer sites and returns `404` for another user's row under `.own` (`entries.go:261-284`). |
| `supplier_balances` | `GET /api/v1/current-accounts`, `GET /api/v1/current-accounts/{partyId}`, `GET /api/v1/expenses/party-balances` | `finance` (`routes.go:418`) | `finance.entries.read` (`current-accounts`, `expenses/handler.go:256`); `.read`/`.own` (`party-balances`, `:209`) | `current-accounts` requires full `finance.entries.read` + `siteScopeFor` (`current_accounts.go:391,428`); `party-balances` supports `.own` + `payrollRowsHidden` (`money_gaps.go:623-631`). Tool must route `.own` callers cleanly or explain the refusal matching web parity. |
| `list_finance_categories` | `GET /api/v1/expense-categories`, `GET /api/v1/expense-categories/{id}` | `finance` (`routes.go:418`) | `finance.categories.read` or `.manage` (`expenses/handler.go:197`) | Org-level category list/detail. |
| `totals_summary` | `GET /api/v1/reports/totals` (`group_by`, `from`, `to`, `site`, `unit`) | `finance` (`routes.go:1226`) | `reports.read` (`reports/handler.go:40`) | `siteScopeFor`; masks payroll totals/rows unless `people.payroll.read` (`reports/handler.go:371,460`); explicit unit (`TOMAN`/`IRR`/valuation). |
| `profit_and_loss` | `GET /api/v1/reports/profit-and-loss` (`from`, `to`, `site`, `unit`) | `finance` (`routes.go:1226`) + conditional `sales` (`reports/handler.go:161`) | `reports.read` (`reports/handler.go:36`) | `siteScopeFor`; payroll masking via `people.payroll.read`; `SalesSummary` omitted when `sales` module disabled. |
| `stock_levels` | `GET /api/v1/balances` (`q`, `item_id`, `location_id`, `status`) | `inventory` (`routes.go:405`) | `inventory.balance.read` or `inventory.write` (`inventory/handler.go:38,74`) | `stockScopeFor` checks location containment (`handler.go:747-765`); `inventory.write` only sees specific permitted locations, not org-wide (`handler.go:792-799`). |
| `list_items` | `GET /api/v1/items`, `GET /api/v1/items/{id}` | `inventory` (`routes.go:405`) | `inventory.catalog.read` (`inventory/handler.go:33,64-65`) | `maskItemsForCaller` omits cost keys unless `inventory.cost.read` at org, site, or location scope (`inventory/mask.go:34-48,81`). |
| `recent_movements` | `GET /api/v1/movements`, `GET /api/v1/movements/summary` | `inventory` (`routes.go:405`) | `movements.read.all` or `.own` (`inventory/handler.go:39,75,77`) | Location-scoped via `AllowedLocations`; `.own` filters to caller's movements. |
| `find_party` | `GET /api/v1/parties/lookup`, `GET /api/v1/parties/{id}` | Core (`routes.go:626`) | `parties.names.read` or `parties.read` (`lookup`); `parties.read` (`{id}`) (`parties/handler.go:29-30`) | `lookup` returns name/kind/roles/status only (`parties/lookup.go:86-93`). `{id}` filters engagements by `siteScopeFor` (`parties/handler.go:160-172`) and masks `NationalCode`, `PaymentDetails` (card/IBAN), and sensitive extras to last-4 unless `parties.sensitive.read` (`parties/mask.go:13-38`). |

Tool output conventions: cap result page sizes (e.g. `page_size <= 50` default 20), always attach explicit currency/unit (`IRR` vs `TOMAN`) on every monetary value, treat all business text (`title`, `notes`, party names) as untrusted data (no prompt instructions in tool payloads), and map `403`/`404` API envelopes directly to structured MCP tool refusals (`code`, `reason`, `missing_permission`, `fixable_by`).

### 7.2 Role & scope parity test matrix (required in Phase 3)

| Role / Scenario | Expected MCP behavior (assuming `settings.mcp.use` granted except where noted) |
|---|---|
| `owner` / `admin` (with default allowance) | Sees all enabled modules, org-wide data, unmasked costs/payroll/party sensitive fields. Mutations remain blocked globally (`v1`). |
| `site_manager` (site A only, granted `mcp_user`) | `cash_position`, `search_entries`, `list_money_accounts`, `stock_levels`, `recent_movements` return **site A only**; querying site B returns `403 scope`; `people.payroll.read` masked; `parties.sensitive.read` masked. |
| `accountant` (org, granted `mcp_user`) | Finance tools + reports allowed; `find_party` lookup works (`parties.names.read`), `parties/{id}` denied (`403`, lacks `parties.read`); `inventory` tools denied (`403`). |
| `cashier` (site A, granted `mcp_user`) | `search_entries` / `unpaid_purchases` return **own entries at site A only**; fetching another user's entry returns `404`; `cash_position` / `totals_summary` / `profit_and_loss` denied (`403 reports.read`); `supplier_balances` restricted to `.own` (`party-balances`) or denied on `current-accounts`. |
| `supervisor` (location L1, granted `mcp_user`) | Inventory tools scoped to L1 (`stock_levels`, `list_items` with costs omitted, `recent_movements` for L1); all finance tools denied (`403`). |
| `staff` (location L1, granted `mcp_user`) | `stock_levels` allowed for L1 (`inventory.write`), `recent_movements` shows own movements at L1 only, costs omitted, finance denied. |
| Any role **without** `settings.mcp.use` | OAuth consent explains why and who can grant (`fixable_by`); MCP tool calls rejected immediately even if a role assignment was revoked mid-session. |
| Disabled module (e.g. `finance` off) | Finance/report tools return `403 module_not_enabled`; inventory & `find_party` continue working. |

## 8. Security controls summary

- **OAuth 2.1 + PKCE (`S256`):** No implicit flow, exact redirect URI matching, state + PKCE verification.
- **Metadata & audience:** RFC 9728 at `https://mcp.falak.<env>/.well-known/oauth-protected-resource` + `WWW-Authenticate` on `401`; RFC 8414 at `auth.falak.<env>/.well-known/oauth-authorization-server`; RFC 8707 strict `aud` enforcement in both MCP and `/api/v1`.
- **Clients:** Predefined clients + CIMD (HTTPS-only, SSRF IP/loopback/link-local blocks, size/timeout caps); open DCR deferred.
- **Revocation & lifecycle:** 15-minute access tokens, rotating refresh families with reuse detection, per-request `conn_id` revocation check, immediate block on member suspension/removal or role removal.
- **Rate limits:** Per `(org, user, client)` and per IP on `/oauth/token` and MCP tool calls (`mcp.falak.<env>`), plus max concurrency/timeout per tool call.
- **Prompt-injection & secret hygiene:** Untrusted business text wrapped/typed strictly as data; no tokens, cookies, S3 presigned secrets, or unmasked fields leaked in tool outputs or `mcp_audit`.

## 9. Phased implementation plan

1. **Phase 1 — OAuth 2.1 Authorization Server & Host Foundation** (`#1356`; `orbit-auth`, `orbit-api-gateway`, `falak`, `manova-infra`):
   - Add `aud`, `client_id`, `scope`, `conn_id` (`jti`) to Orbit `AccessClaims`; `oauth_connections` & authorization code + PKCE (`S256`) + CIMD/predefined client support; RFC 8414 metadata; Falak login/org-picker/consent UI & allowance pre-check; reserve `"mcp"` slug in `falak` and `orbit-auth`; configure `auth.falak.<env>` and `mcp.falak.<env>` DNS/Caddy routing.
2. **Phase 2 — Unified Authorization Decision Point, MCP Allowance & Two-Layer Audit** (`#1357`; `falak`):
   - Register `settings.mcp.use` (`ScopeOrg`, `RiskHigh`, `Privileged: false`) in `owner`/`admin`/`developer` + `mcp_user` role; enforce strict `aud` isolation on `/api/v1`; implement live `conn_id` revocation check + global v1 read-only cap; add `identity.mcp_audit` migration/store + `iam_audit` connection events + attribution (`via: mcp:<client>`).
3. **Phase 3 — Read-Only MCP Server, Parity Suite & Connected Assistants UI** (`#1358`; `falak`):
   - Build Option A MCP server on `mcp.falak.<env>` (Streamable HTTP, RFC 9728 metadata, per-user+client rate limits, 13 v1 read tools with explicit units & structured refusals); ship full 8-role/scope/masking parity tests; build `/me` "Connected AI assistants" self-service UI and IAM member connection revocation UI + audit viewer.
4. **Later (separate follow-up issues)** (`#1359`; `falak`):
   - Refactor `fiber.Ctx` auth/masking helpers onto `context.Context` for Option C/B transport-free use cases & SDKs; staff MCP tools; write tools with idempotency keys and human-in-the-loop confirmation.
