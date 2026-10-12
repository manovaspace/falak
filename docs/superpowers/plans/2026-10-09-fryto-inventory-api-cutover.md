# Fryto Inventory API Cutover Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox syntax for tracking.

**Goal:** Make PostgreSQL the source of truth for Fryto Ops Inventory and remove its browser-local persistence path.

**Architecture:** Extend the existing Go/Fiber inventory module and its PostgreSQL schema with the fields and operations required by the current Inventory domain. Expose the contract in OpenAPI, then route web reads and mutations through the authenticated same-origin API. Keep People persistence separate.

**Tech Stack:** Go 1.26, Fiber v2, PostgreSQL, Goose, OpenAPI 3.1, Next.js 16, TypeScript, Bun, `@manovaspace/ui`.

**Spec:** `docs/superpowers/specs/2026-10-09-fryto-inventory-api-cutover-design.md`

## Global Constraints

- Do not import existing browser localStorage inventory data into PostgreSQL.
- PostgreSQL is the only authoritative Inventory persistence adapter after cutover.
- Do not silently write locally when the API is unavailable or authorization fails.
- Keep Orbit Auth as the identity provider; derive the movement actor from the verified subject.
- Keep catalog roles and grants in Fryto; enforce every permission in the API.
- Preserve append-only movement history and derive balances from movements.
- Keep schema changes in new sequential Goose migrations; do not rewrite migrations that may already be applied.
- Keep People/payroll/KPI storage in its existing independent localStorage provider.
- Keep cost capture out of the Inventory UI and HTTP DTOs.
- Keep API DTOs in OpenAPI and generate TypeScript contract types from the committed specification.
- Preserve approved Inventory movement behavior and bilingual display conventions.

## Review Focus

- Concurrent outbound movements against the same item/location must not overdraw stock; serialize the validation and insert transaction.
- Receive allocations and transfer pairs must commit completely or leave no movement rows.
- Stale clients must not overwrite newer catalog data or balances through whole-state replacement.
- Catalog deactivation must preserve items, locations, and categories referenced by movement history.
- Expired sessions, missing permissions, and network failures must not fall back to browser writes.

## File Map

- `apps/api/internal/platform/migrations/00004_inventory_catalog.sql`: additive category/location/item metadata and indexes needed by the UI.
- `apps/api/internal/models/models.go`: API/domain DTOs for current inventory entities and movement commands.
- `apps/api/internal/modules/inventory/repository.go`: PostgreSQL catalog queries, movement transactions, balance reads, and idempotent development seed.
- `apps/api/internal/modules/inventory/handler.go`: route registration, request validation, permission enforcement, and response translation.
- `apps/api/openapi/openapi.yaml`: catalog and movement command contract.
- `apps/api/docs/modules/inventory.md`: module boundaries, endpoint map, and movement invariants.
- `packages/core/src/api/client.ts`: authenticated same-origin client and generated API types.
- `apps/web/src/components/ops/ops-provider.tsx`: server-backed Inventory loading and mutation state.
- Existing Inventory pages and catalog editors: replace whole-state local mutation with explicit API-backed actions and async states.
- `apps/web/src/app/data/page.tsx`: remove browser-backed Inventory import/reset/reseed actions while retaining People controls and any supported server-backed export.
- Existing Inventory local storage modules: remove runtime use and stale initialization from the web app; retain only domain rules still used by API/UI.
- `README.md`, `AGENTS.md`, `DEPLOYMENT.md`: document server-backed inventory and development bootstrap.

## Tasks

### Task 1: Extend the inventory schema and API contract

**Files:**
- Create `apps/api/internal/platform/migrations/00004_inventory_catalog.sql`.
- Modify `apps/api/internal/models/models.go`.
- Modify `apps/api/internal/modules/inventory/{repository.go,handler.go,doc.go}`.
- Modify `apps/api/openapi/openapi.yaml`.
- Modify `apps/api/docs/modules/inventory.md`.

**Interfaces:**
- Catalog DTOs preserve the current `@fryto/ops-core` category, location, item, and per-location threshold fields, excluding browser-only metadata and cost fields.
- `POST /api/v1/movements/batches` accepts one workflow command and persists its movement rows atomically. A command carries a stable client request ID for retry safety.
- Catalog create/update/deactivate operations use entity-specific routes; there is no whole-inventory snapshot replacement endpoint.
- Item movement transactions lock affected item rows in sorted UUID order before validating derived balances, preventing concurrent overdraw and lock-order deadlocks.
- Transfer writes paired `TRANSFER_OUT` / `TRANSFER_IN` entries sharing one generated reference. Receive allocation rows share a reference and one DB transaction.
- `inventory.catalog.manage`, `inventory.write`, and `inventory.read` protect their matching routes.

- [x] Add additive migrations for category hierarchy/active state, location workflow metadata, item storage/image/threshold metadata, UI category slugs, movement idempotency, and reason codes. Preserve existing rows and use sequential Goose Down migrations.
- [x] Add repository methods for category/location/item reads and writes, item/location threshold settings, balances, movement history, and atomic movement batches.
- [x] Validate references and movement-specific fields before insert. Lock item/location rows in deterministic order, compute balances in the transaction, reject overdrafts, then insert all movement rows or roll back.
- [x] Attribute actors from the verified subject and ignore operator fields from the request.
- [x] Add authenticated handler routes and stable 400/401/403/404/409 responses.
- [x] Extend OpenAPI with request/response schemas, route permissions, and error responses. Keep cost fields out of public DTOs.
- [x] Keep `cmd/seed` as an idempotent development bootstrap; server startup remains migration/seed-free.
- [x] Build the Go API against the local Orbit Auth feature worktree and run `git diff --check`.

### Task 2: Generate contract types and add an authenticated Inventory client

**Files:**
- Modify root `package.json` and `bun.lock` for the repository's OpenAPI generator if needed.
- Create OpenAPI generator config and generated TypeScript types under `packages/core/src/api/generated/`.
- Modify `packages/core/src/api/client.ts`.
- Modify the API client construction point under `apps/web/src/components/ops/`.

**Interfaces:**
- `OpsApiClient` uses `/api/v1` same-origin paths and receives the current access token per request; it never stores a token or operator identity.
- Generated types are produced from `apps/api/openapi/openapi.yaml`; hand-written code contains only transport/error handling and domain-to-DTO mapping.
- API errors expose HTTP status and the server's stable error message to providers/forms.

- [x] Add the repository-standard OpenAPI generator and reproducible `api:generate` script; generated files include a provenance header.
- [x] Add typed client methods for inventory snapshot reads, catalog writes, threshold updates, movement history, and movement batches.
- [x] Attach bearer authorization and JSON content headers as needed; normalize non-2xx responses.
- [x] Keep requests same-origin through the Next rewrite and preserve refresh-cookie behavior.
- [x] Run OpenAPI generation, web typecheck, and `git diff --check`.

### Task 3: Replace Inventory provider persistence with API actions

**Files:**
- Modify `apps/web/src/components/ops/ops-provider.tsx`.
- Modify `apps/web/src/app/page.tsx` and `apps/web/src/app/wizard/page.tsx`.
- Modify `apps/web/src/components/movements/movement-form.tsx` and wizard workflow components.
- Modify `apps/web/src/components/admin/{category-tree-editor.tsx,location-tree-editor.tsx,item-catalog-editor.tsx}`.
- Modify inventory list, audit, catalog, location, and dashboard reads where they access `OpsState`.

**Interfaces:**
- `OpsContextValue` exposes canonical server-backed state plus `ready`, `error`, `refresh`, `saveCategory`, `saveLocation`, `saveItem`, `deactivate*`, `saveLocationThreshold`, and `recordMovementBatch` actions.
- Each mutation returns `Promise<void>` and updates provider state only after the API confirms success.
- Movement forms send intent-based commands; they do not submit client-computed balances or actor fields.

- [x] Load catalog, balances, and movement history from the API with loading, error, retry, and session handling.
- [x] Replace dashboard and audit local persistence reads with the server-backed provider state.
- [x] Send receive, transfer, consume, waste, and physical-count adjustment commands to the batch endpoint; await success before closing workflows or showing success feedback.
- [x] Replace category, location, item, and threshold edits with entity-specific API actions.
- [x] Remove remaining Inventory page calls to `setState(OpsState)`; no client screen can overwrite a whole server snapshot.
- [x] Keep state unchanged on mutation failures and show recoverable feedback.
- [ ] Run web typecheck, web build, and `git diff --check` (typecheck and diff check pass; web build not run because the shared worktree mount is full).

### Task 4: Remove browser-backed Inventory controls and document cutover

**Files:**
- Modify `apps/web/src/app/data/page.tsx` and `apps/web/src/app/persistent-providers.tsx`.
- Modify `packages/core/src/storage/` exports/initialization only where no runtime consumer remains.
- Modify `README.md`, `AGENTS.md`, `DEPLOYMENT.md`, and `apps/api/docs/modules/inventory.md`.

**Interfaces:**
- Inventory export, if retained, reads a server snapshot and requires `inventory.read`; inventory import/reset/reseed controls are removed from the browser.
- `PeopleProvider` and People data controls remain unchanged.
- The web app does not call `loadState`, `saveState`, or `ensureSeeded` for Inventory at runtime.

- [x] Remove Inventory localStorage seeding and mutation from `OpsProvider`; leave People storage independent.
- [x] Remove browser-only Inventory import, reset, and reseed controls; preserve People reset controls. Export uses the API snapshot.
- [x] Remove obsolete Inventory localStorage key/runtime adapters and public exports; retain pure domain helpers used by workflows.
- [x] Update product docs with the no-import cutover, migrations, seed, permissions, and API-required behavior.
- [ ] Run OpenAPI generation, Go build, web typecheck/build, and `git diff --check` (generation, Go build, typecheck, and diff check pass; web build not run because the shared worktree mount is full).

## Execution Notes

- Work in the existing `feat/fryto-ops-backend` isolated worktree. Preserve unrelated changes already present in the canonical Ops checkout.
- Do not add or run test suites unless the user explicitly requests testing. Build, typecheck, OpenAPI generation, and diff checks are the verification commands for this task.
- No compatibility shim is required for browser state or unused pre-cutover API client methods. Once a migration may have been applied, preserve database data and evolve schema only through new migrations.
