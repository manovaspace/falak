# Design Specification: Falak System Admin Console (`apps/console`)

**Date:** 2026-11-10  
**Status:** In Review  
**Target:** `clients/manova/falak` (`apps/console`, `apps/api`)  
**Decisions Reference:** [ADR-061: Falak platform administration](handbook/docs/orbit/decisions/061-falak-platform-administration.md), [ADR-055: Metering & entitlements](handbook/docs/orbit/decisions/055-metering-and-entitlements.md)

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
* **Port Allocation**: Port **10103** (within Falak's ADR-058 allocated port block `10100–10149`).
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
* Authenticates platform staff via Keycloak Staff SSO (`staff` role/claim).
* Local development supports a mocked staff identity header (`X-Staff-Dev: true`) or dev session when running against local API.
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
  3. 📋 **Plan Catalog** (`/plans`): Global plan templates and quota defaults.
  4. 📜 **Staff Audit Log** (`/audit`): Timeline of staff actions and recorded reasons.

### 3.2 Tenants Directory (`/tenants`)
Follows the canonical `@manovaspace/ui` **`EntityBrowser`** pattern:
* **Toolbar & Filters**:
  * Search input matching tenant slug or display name.
  * Status filter chips: `All`, `Active`, `Trial`, `Suspended`.
  * Plan filter chips: `All`, `Pilot`, `Standard`, `Pro`.
* **Responsive Data Table (`≥md`)**:
  * **Tenant**: Display name + vanity slug (`slug.falak.*`).
  * **Plan**: Plan badge (e.g., `Pilot`, `Standard`).
  * **Status**: Semantic badge (`active` = success, `trial` = warning, `suspended` = destructive).
  * **Active Modules**: Visual icon pills (📦 Inventory, 🧾 Finance, 👥 People).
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
   * Displays the 4 meters from ADR-055: `Seats`, `Active Items`, `Receipts / Month`, `Storage (MB/GB)`.
   * Action: Override custom tenant limits with recorded reason.
4. **Module Matrix & Direct Toggles**:
   * Displays all 3 product modules (`inventory`, `finance`, `people`).
   * State badges: `Enabled` (green), `Available in Plan` (muted), `Not In Plan` (locked).
   * Direct staff emergency toggle button with reason prompt.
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
    * **Approve**: Dialog to select target plan or confirm module enable, with optional staff resolution note + mandatory reason.
    * **Decline**: Dialog requiring rejection note explaining reason to the tenant owner.

### 3.5 Plan Catalog Overview (`/plans`)
* Read-only overview of global plans declared in the database (`entitlements.plans`):
  * Key, English name, Persian name, allowed modules, default limits, active status.

---

## 4. API Endpoints & Contracts (`apps/api`)

The API exposes dedicated staff routes under `/api/v1/staff/*`, protected by a Staff Authenticator:

| Method | Path | Request Body | Response | Audit Log Action |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/staff/tenants` | None | `{ items: TenantSummary[], total: number }` | — |
| `GET` | `/api/v1/staff/tenants/:id` | None | `TenantDetail` | — |
| `PUT` | `/api/v1/staff/tenants/:id/subscription` | `{ plan_key: string, status: string, ends_at?: string, reason: string }` | `TenantDetail` | `subscription.changed` |
| `PUT` | `/api/v1/staff/tenants/:id/limits` | `{ limits: Limits, reason: string }` | `TenantDetail` | `limits.overridden` |
| `POST` | `/api/v1/staff/tenants/:id/modules/:key/toggle` | `{ enabled: boolean, reason: string }` | `TenantDetail` | `module.staff_toggle` |
| `GET` | `/api/v1/staff/requests` | Query: `status` | `{ items: ModuleRequestItem[], total: number }` | — |
| `POST` | `/api/v1/staff/requests/:id/resolve` | `{ status: "approved" \| "declined", resolution_note?: string, reason: string }` | `ModuleRequestItem` | `module_request.resolved` |
| `GET` | `/api/v1/staff/plans` | None | `{ items: PlanItem[] }` | — |

### 4.1 Strict Audit Requirements
* Every write request must provide a non-empty `reason` ($\ge 3$ characters). Missing or blank reasons return `400 reason_required`.
* All writes commit to `identity.iam_audit_log` via `iamaudit.Record` capturing:
  * Actor: Staff identity
  * Tenant: `org_id`
  * Action: Audit event type
  * Reason: Human-readable explanation
  * Before / After state payload.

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
