# Design Specification: Falak System Admin Console (`apps/console`)
> Status (2026-11-23): the console signs in with Keycloak and is deployed on the demo at console.falak.demo.manova.space.

**Date:** 2026-11-10  
**Status:** Reviewed 2026-11-10 (corrections applied; see section 6)  
**Target:** `clients/manova/falak` (`apps/console`, `apps/api`)  
**Decisions Reference:** ADR-061 Falak platform administration (handbook `docs/orbit/decisions/061-falak-platform-administration.md`, on branch `docs/adr-061-falak-platform` until merged), ADR-055 Metering and entitlement projection (`055-metering-and-entitlements.md`), ADR-058 dev port allocation

---

## 1. Problem Statement & Objectives

Falak operates as a multi-tenant SaaS platform where customer organizations have their own dedicated subdomains (`<slug>.falak.<env>`). While tenant owners manage internal organization settings (`/org/*`) and toggle enabled modules allowed by their plan, platform staff (the system owner) currently lack a unified web interface to:
1. View all customer tenants, their subscription status, and active module allocations.
2. Assign or modify tenant subscriptions (switching plans like `pilot`, `standard`, `pro`, adjusting subscription status `active`/`trial`/`suspended`).
3. Enforce and override billable meter quotas (`seats`, `active_items`, `receipts_per_month`, `storage_bytes`).
4. Review, approve, or decline pending module upgrade requests submitted by tenant owners via the module launcher.
5. Track and audit every administrative action with a mandatory reason.

Currently, operators rely on direct backend CLI invocations (`cmd/entitlements`, `cmd/assign-role`). 

This specification defines the first version of the dedicated **Staff Console** (`apps/console`), implementing the mandate of accepted **ADR-061** with complete fidelity to the Goldstein/Abshodeh design system standards and `@manovaspace/ui`.

---

## 2. Architecture & Monorepo Foundation

### 2.1 Application Placement
* **Location**: `clients/manova/falak/apps/console`
* **Port Allocation**: Port **10103** (slot +3 "admin" of Falak's `10100–10149` block, per ADR-058; api `10101`, web `10102`).
* **Host**: Served on `console.falak.<env>` (e.g., `console.falak.demo.manova.space` in deployment, `console.localhost:10103` in development).
* **Package Identity**: `@falak/console` within the Bun monorepo.
* **Stack**: Next.js 16 (App Router), Tailwind CSS v4, TypeScript, Biome, `@tanstack/react-query`.
* **Shared Dependencies**: Published semver packages `@manovaspace/tokens` and `@manovaspace/ui`.

### 2.2 Design System & Non-Negotiables
* **Neutral Theme**: Always utilizes the neutral `@manovaspace/tokens` palette (primary `#2563eb`). It **never** loads or reflects tenant-specific custom branding colors.
* **Zero Raw Inline Styles**: Pure Tailwind semantic utility tokens (`bg-card`, `border-border`, `text-foreground`, `bg-surface-sunken`).
* **Adaptive Navigation Shell**:
  * **Desktop (`≥lg`)**: Fixed `ShellHeader` paired with `@manovaspace/ui` `NavRail` on the side.
  * **Tablet & Mobile (`<lg`)**: Bottom navigation bar with touch targets $\ge 44 \times 44\text{ px}$.
* **Typography & Bilingual Standard**:
  * Vazirmatn web font throughout.
  * Persian (`fa`, default) and English (`en`) support.
  * Numbers rendered in Persian numerals (`۰-۹`) in UI via `<DataValue>` and clean Latin numbers (`0-9`) in state and network payloads.

### 2.3 Authentication & Staff Identity
* Authenticates platform staff via Keycloak staff identity (ADR-061). The API today verifies only Orbit tokens through `ORBIT_JWKS_URL`; it has no Keycloak verifier and no staff claim. A staff verifier (`STAFF_JWKS_URL`, issuer, audience, and a required `staff` role claim) is part of this work. A tenant Orbit token must never pass the staff middleware.
* Local development uses a dev staff token minted by a dev-only helper. No header bypass such as `X-Staff-Dev` exists: it would be a forgeable staff credential. The staff routes are not mounted when `DEPLOYMENT_ENVIRONMENT` is production and no staff JWKS URL is configured.
* Staff routes are separate from tenant routes and the API accepts them only with a staff token (ADR-061: same gateway, staff identity, recorded reason).
* The console **has no secondary role editor** for tenants; tenant roles and product permissions stay strictly inside tenant boundaries.

---

## 3. Core Screens & Component Specifications

### 3.1 Shell Layout & Navigation
* **Top Header (`ShellHeader`)**:
  * Falak Platform Console logo and badge (`Staff Console`).
  * Environment indicator (`dev`, `demo`, `prod`).
  * Staff user profile button with sign-out.
  * Language toggle (`فا` / `EN`).
* **Sidebar Navigation (`NavRail`)**:
  1. 🏢 **Tenants** (`/tenants`): Tenant directory, search, filter, and management detail.
  2. 📥 **Upgrade Requests** (`/requests`): Triage inbox for tenant module requests, with pending badge counter.
  3. 📋 **Plan Catalog** (`/plans`): Read-only plan catalog (see 3.5).
  4. 📜 **Staff Audit Log** (`/audit`): Timeline of staff actions and recorded reasons. Needs a staff audit read endpoint (see 4).

### 3.2 Tenants Directory (`/tenants`)
Follows the canonical `@manovaspace/ui` **`EntityBrowser`** pattern:
* **Toolbar & Filters**:
  * Search input matching tenant slug or display name.
  * Status filter chips: `All`, `Active`, `Trial`, `Suspended`.
  * Plan filter chips: `All`, `Pilot`, `Standard`, `Pro`. Chips are built from `GET /staff/plans`, not hard-coded: the only plan in the database is `pilot`.
* **Responsive Data Table (`≥md`)**:
  * **Tenant**: Display name + vanity slug (`slug.falak.*`). Falak stores neither today; Orbit Auth owns them (see 4.2).
  * **Plan**: Plan badge (e.g., `Pilot`, `Standard`).
  * **Status**: Semantic badge (`active` = success, `trial` = warning, `suspended` = destructive).
  * **Active Modules**: Icon pills from `@manovaspace/ui` icons (no emoji) for inventory, finance and people.
  * **Created / Started**: Locale-formatted date.
  * **Action**: "Manage" button navigating to `/tenants/[id]`.
* **Adaptive Mobile List (`<md`)**: Compact card representation with essential badges and tap-to-manage action.

### 3.3 Tenant Detail & Management (`/tenants/[id]`)
Provides end-to-end administration for a single tenant:
1. **Tenant Summary**: Display name, slug, tenant entry URL, creation timestamp, and quick status toggle.
2. **Subscription & Plan Panel**:
   * Current plan, active status, started date, and ends date.
   * Action: **"Change Plan / Status"** button opening a modal dialog:
     * Plan selector (`pilot`, `standard`, etc.)
     * Status selector (`active`, `trial`, `suspended`)
     * Expiration date picker (`ends_at`)
     * **Mandatory reason text field** (minimum 3 characters, enforced before submit).
3. **Meter Quotas & Limits Panel**:
   * Displays the 4 meters from ADR-055 (`seats`, `active_items`, `receipts` per month, `storage_bytes`) with usage from `metering.org_usage_projections` against the effective limit (plan limit, or the tenant override). An empty limit means unlimited.
   * Action: set or clear a per-tenant override with a recorded reason. Overrides need new storage (see 4.2). Enforcement of `403 plan_limit_reached` does not exist in the code yet; it is out of scope here and tracked separately, so until it lands the panel states that limits are not enforced.
4. **Module Matrix & Direct Toggles**:
   * Displays all 3 modules with the launcher states `enabled`, `available`, `not_in_plan`.
   * Staff can enable or disable a module the plan allows. A module outside the plan cannot be enabled (the store refuses it: enabled modules are always a subset of the plan). To grant it, staff change the plan first; there is no override around the plan.
   * Every toggle needs a reason.
5. **Open Requests Section**: Displays any active module upgrade requests for this specific tenant with one-click resolution.

### 3.4 Upgrade Requests Inbox (`/requests`)
* Triage queue for upgrade requests submitted by tenant owners via the Launcher:
  * Filter chips: `Open` (with count badge), `Approved`, `Declined`, `All`.
  * Table/Card list with:
    * Tenant name and slug
    * Requested module icon and title
    * Requesting user identifier & date
    * Tenant's note explaining their need
  * **Actions**:
    * **Approve**: Dialog to select target plan or confirm module enable, with an optional resolution note and a mandatory reason. Approving a request does not change the plan or enable the module (migration 00040). If the module is outside the plan, the dialog sends the staff to change the plan first, then enable the module. Resolve, plan change and enable are separate writes and separate audit rows.
    * **Decline**: Dialog requiring rejection note explaining reason to the tenant owner.

### 3.5 Plan Catalog Overview (`/plans`)
* Read-only overview of `entitlements.plans`: key, English and Persian name, allowed modules, the four limits, active flag. The runtime role has SELECT only on this table, so plans change by migration or `cmd/entitlements plan set`, not from the console. Adding a plan is therefore not a console feature.

---

## 4. API Endpoints & Contracts (`apps/api`)

The API exposes dedicated staff routes under `/api/v1/staff/*`, protected by a staff authenticator. They reuse `entitlements.PostgresStore` (`SetSubscription`, `Enable`, `Disable`, `ListModuleRequests`, `ResolveModuleRequest`, `ListPlans`, `ListSubscriptions`); the console adds no second write path. Store calls already take an `org_id` and set the row-level-security context per transaction.

| Method | Path | Request Body | Response | Audit Log Action |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/staff/tenants` | None | `{ items: TenantSummary[], total: number }` | — |
| `GET` | `/api/v1/staff/tenants/:id` | None | `TenantDetail` | — |
| `PUT` | `/api/v1/staff/tenants/:id/subscription` | `{ plan_key: string, status: string, ends_at?: string, reason: string }` | `TenantDetail` | `subscription.changed` (existing) |
| `PUT` | `/api/v1/staff/tenants/:id/limits` | `{ limits: { seats, active_items, receipts_per_month, storage_bytes }, reason: string }` (null field = clear the override) | `TenantDetail` | `limits.overridden` (new) |
| `POST` | `/api/v1/staff/tenants/:id/modules/:key/toggle` | `{ enabled: boolean, reason: string }` | `TenantDetail` | `module.enabled` / `module.disabled` (existing; actor `staff:<sub>`) |
| `POST` | `/api/v1/staff/tenants` | `{ name, slug?, owner_phone? \| owner_email?, plan_key?, idempotency_key, reason }` | `{ tenant, owner_invite, invite_url?, invite_token? }`, `no-store` | `staff.tenant.create`, `staff.owner.invite` (added 2026-11-22) |
| `GET` | `/api/v1/staff/tenants/:id/owners` | None | `{ members, pending_invites }`, contacts masked | — |
| `POST` | `/api/v1/staff/tenants/:id/owner-invites` | `{ owner_phone? \| owner_email?, reason }` | `{ owner_invite, invite_url?, invite_token? }`, `no-store` | `staff.owner.invite` (added 2026-11-22) |
| `POST` | `/api/v1/staff/tenants/:id/domain` | `{ reason }` | `{ domain }` (`registered`, `failed` or `skipped`), `200` | `staff.tenant.domain_retry` (added 2026-12-07) |
| `GET` | `/api/v1/staff/requests` | Query: `status` | `{ items: ModuleRequestItem[], total: number }` | — |
| `POST` | `/api/v1/staff/requests/:id/resolve` | `{ status: "approved" \| "declined", resolution_note?: string, reason: string }` | `ModuleRequestItem` | `module.request_resolved` (existing) |
| `GET` | `/api/v1/staff/plans` | None | `{ items: PlanItem[] }` | — |
| `GET` | `/api/v1/staff/audit` | Query: `org_id?`, `action?`, cursor | `{ items: AuditItem[], next }` | — |

List endpoints use the repository's cursor pagination (`internal/platform/pagination`). Error codes: `400 reason_required`, `404 tenant_not_found`, `409 module_not_in_plan`, `401`/`403` for staff auth.

### 4.1 Strict Audit Requirements
* Every write request must provide a non-empty `reason` ($\ge 3$ characters). Missing or blank reasons return `400 reason_required`.
* All writes commit in the same transaction to `identity.iam_audit` via `iamaudit.InsertTx(ctx, tx, orgID, Entry)`, capturing actor (`staff:<subject>`), `org_id`, action, target, before and after. The table has no `reason` column and `Entry` has no reason field, so migration 00042 adds `reason text NOT NULL DEFAULT ''` and `Entry.Reason`.
* Staff reads across tenants need a `SECURITY DEFINER` reader, as `entitlements.list_org_subscriptions()` does, because `iam_audit` has FORCE row-level security.

### 4.2 Tenant identity and limit storage (gaps in the first draft)
* **Name and slug.** Falak's DB holds only `org_id` (`provisioning.orgs`). Orbit Auth owns name and slug; the provisioning consumer receives `org_name` in the lifecycle event but discards it, and the tenant resolver works by slug only. Decision: migration 00042 adds `name` and `slug` to `provisioning.orgs`, written by the consumer on provision and rename events; existing rows are backfilled once by an operator command. Staff search then runs on Falak's own table.
* **Limit overrides.** `entitlements.plans` holds the only limits. Migration 00042 adds `entitlements.org_limit_overrides` (org_id PK, four nullable limits, `changed_by`, `reason`, `updated_at`) with the same FORCE RLS and a `SECURITY DEFINER` list reader. The effective limit is override first, then plan.
* **Requests list.** `entitlements.list_module_requests()` exists (migration 00040) and is the console read path.

---

## 5. Verification & Testing Strategy

1. **Backend Integration Tests (`apps/api`)**:
   * Verify staff routes refuse requests without staff authorization (`401` / `403`).
   * Verify staff writes fail without `reason` (`400 reason_required`).
   * Verify updating subscription, resolving requests, and toggling modules write correct records and audit log entries.
2. **Frontend Typecheck & Lint (`apps/console`)**:
   * `bun run typecheck` passes with zero errors.
   * `bun run lint` passes Biome checks.
   * Verify zero cross-boundary imports and zero raw inline hex codes.
3. **Responsive UI Verification**:
   * Verified at 390 px (mobile), 768 px (tablet), and 1440 px (desktop).


---

## 6. Review log (2026-11-10)

Fixed in this revision: invented audit table and function names (`iam_audit_log`, `iamaudit.Record`), invented action names, missing audit `reason` storage, no storage for limit overrides, an emergency module toggle that contradicted the plan-subset rule, approve semantics that implied it enables the module, the `X-Staff-Dev` header bypass, missing staff token verification, undefined tenant name and slug source, hard-coded plan chips with one plan in the database, emoji icons against the design system, `total` on cross-tenant lists, missing audit read endpoint, and a broken ADR link.

Open: enforcement of `plan_limit_reached` (not implemented; separate issue), Keycloak realm, client and staff role provisioning (infrastructure), console deployment (compose service, Caddy host, CI) and handbook port registration. The same spec also exists in `handbook/docs/superpowers/specs/`; keep one copy once this merges.
