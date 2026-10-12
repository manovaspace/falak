# Fryto Ops Backend Implementation Plan

> **For agentic workers:** Execute task-by-task after plan approval. Keep the approved architecture spec open while implementing.

> **Status (2026-10-11): Superseded for execution.** The implementation described below has largely landed, but this plan's unchecked boxes do not represent current status. Use [the completion plan](2026-10-11-fryto-backend-completion.md) for remaining work and its exit criteria. This status map is based on the current Fryto branch and the dependency worktree references below; deployment and release are not implied complete.

| Original task | Current status | Evidence / remaining work |
| --- | --- | --- |
| 0. Orbit Auth authorization | Implemented on its separate topic branch; not yet released | Publish and pin the public `authorization` and `token` packages through the normal Orbit Auth release path (completion plan Task 2). |
| 1. API platform boundary | Implemented in Fryto | `apps/api/internal/platform/{config,database,http,migrations}` and server wiring; reproducible build/verification remains in completion plan Task 6. |
| 2. Database and Inventory persistence | Implemented in Fryto | PostgreSQL repositories and sequential migrations under `apps/api/internal`; integration verification remains in completion plan Task 6. |
| 3. Orbit Auth and Fryto roles | Implemented in Fryto against the unreleased Orbit Auth packages | `apps/api/internal/modules/identity`, route permission checks, and role assignment tooling; release/build isolation remains in completion plan Tasks 2 and 5. |
| 3a. Shared date/time picker | Implemented on its separate design-system topic branch; not yet released | Publish the package and validate the public contract before Fryto pins it (completion plan Task 3). |
| 4. Receipts API | Implemented in Fryto | `apps/api/internal/modules/receipts`, S3 adapter, migrations, OpenAPI, and generated client; integration/failure-path coverage remains in completion plan Task 6. |
| 5. Receipts UI | Implemented in Fryto | Receipt pages and API client are present; shared picker release/pinning and full isolated build checks remain in completion plan Tasks 3, 5, and 6. |
| 6. Local development and operations | Compose and deployment documentation implemented; environment not provisioned | Dedicated dev database, private bucket, host secrets, and dev deployment remain in completion plan Tasks 7–8. |

The API is registered on host port `16000` under ADR-006's Fryto block; the web app uses `16001`. The Fryto deployment guide owns operational configuration. Orbit Auth owns OTP delivery; no SMS provider is implemented by Fryto.

**Goal:** Turn the existing Go/Fiber scaffold into a documented PostgreSQL backend with real Orbit Auth login, server-enforced roles, and a complete Receipts flow; leave clear module seams for the later Inventory and People data migration.

**Architecture:** Keep one deployable API as a modular monolith. Orbit Auth owns authentication and a reusable, framework-neutral authorization package; Fryto owns Fryto role assignments and policy. Each domain owns its rules, persistence adapter, routes, and migrations; `internal/platform` owns cross-module infrastructure only.

**Tech Stack:** Go 1.26, Fiber v2, PostgreSQL, `database/sql` with pgx, Goose migrations, committed OpenAPI, generated TypeScript client, persistent file-volume adapter.

**Spec:** `handbook/docs/clients/fryto/products/ops/backend-architecture.md`

## Global Constraints

- Use Go/Fiber in the existing `apps/api`; do not add a second backend service.
- Use PostgreSQL and one `fryto_ops` database per environment; development uses the shared Manova/Orbit PostgreSQL cluster, production uses product-isolated PostgreSQL per environment.
- Keep module-owned tables and migrations in one Fryto Ops database and one sequential migration stream.
- Do not create schema during server startup or fall back to in-memory persistence if PostgreSQL is unavailable.
- Domain and application packages must not import Fiber or SQL driver types.
- Never authorize from `X-Operator-*`, request-body user IDs, or client-stored roles.
- Receipts owns its data and files; modules do not write directly to another module's tables.
- OpenAPI is the HTTP contract; generated TypeScript is not hand-edited.
- Do not create a new public Orbit library until a second consumer validates its contract.
- Use the shared Orbit Auth authorization package for permission evaluation; keep product roles, role assignments, and permission maps in the product that owns them.
- Orbit Auth signs RS256 access tokens with a `kid`; the gateway publishes a JWKS and product APIs use the documented `orbit-auth/token` verifier to validate issuer, subject, and expiry without receiving the private key.
- All product UI components use public `@manovaspace/ui` wrappers around shadcn/Radix components; product code does not import primitive or date-picker packages directly.
- Preserve the existing user edit in `clients/fryto/ops/AGENTS.md` while reconciling its localStorage-only rules with this backend direction.

## Review Focus

- Missing or unreachable PostgreSQL: startup must fail clearly; it must never serve fake in-memory writes.
- Unauthenticated or insufficiently privileged requests: protected routes must fail closed, even when caller-supplied identity headers or JSON fields are present.
- Invalid money, quantity/unit combinations, category IDs, or upload metadata: reject before persistence with a stable client error.
- Interrupted or failed file writes: do not create a receipt row pointing at a missing or partial file.
- CSV values containing commas, quotes, newlines, or formula-leading characters: produce valid, spreadsheet-safe output.

## Planned File Map

- `apps/api/cmd/server/main.go`: process entry point and dependency wiring only.
- `apps/api/internal/platform/config/`: validated environment configuration.
- `apps/api/internal/platform/database/`: PostgreSQL connection lifecycle and readiness check.
- `apps/api/internal/platform/http/`: Fiber construction, common middleware, and graceful shutdown.
- `apps/api/internal/platform/migrations/`: Goose migration embedding and runner.
- `apps/api/internal/modules/identity/`: trusted principal, Fryto role assignments, permission checks, and auth-provider port.
- `apps/api/internal/modules/inventory/`: current API inventory routes and PostgreSQL adapter, without changing the browser-localStorage product flow in this plan.
- `apps/api/internal/modules/receipts/`: receipt domain, use cases, repository, file-storage port/adapter, HTTP handlers, and CSV export.
- `apps/api/openapi/openapi.yaml`: canonical API contract.
- `apps/api/Dockerfile`: API image for the Ops deployment.
- `apps/api/migrations/`: ordered, module-owned schema changes in one migration stream.
- `docker-compose.yml`: web/API service wiring and persistent receipt-file volume; database URL comes from host environment.
- `AGENTS.md`, `DEPLOYMENT.md`, `README.md`: current rules, local setup, and deploy/backup notes.
- `orbit/orbit-auth/authorization/`: public, framework-neutral reusable authorization policy and evaluator package, documented for Go consumers.
- `manovaspace/design-system/packages/ui/src/composed/date-time-picker.tsx`: shared shadcn-based date/time picker with Jalali display and ISO instant contract.

## Tasks

### Task 0: Add reusable authorization logic to Orbit Auth

**Files:**
- Create `orbit/orbit-auth/authorization/doc.go`, `policy.go`, and `README.md`.
- Modify `orbit/orbit-auth/README.md` to document the public authorization package separately from the auth service.

**Interfaces:**
- `type Role string`, `type Permission string`.
- `type Policy map[Role][]Permission`.
- `NewEvaluator(policy Policy) (*Evaluator, error)` validates role and permission identifiers and builds an immutable evaluator.
- `(*Evaluator).Allows(roles []Role, permission Permission) bool` evaluates any assigned role; it performs no I/O and imports no framework or persistence packages.

- [ ] Document that Orbit owns shared authorization semantics, while product services own role assignments and product-specific policies.
- [ ] Implement deterministic permission evaluation and reject invalid/empty policy entries.
- [ ] Acceptance: `go build ./...` succeeds in `orbit/orbit-auth`; exported package docs explain integration and explicitly state that product data is not stored in Orbit Auth.

### Task 1: Establish the API platform boundary

**Files:**
- Create `apps/api/internal/platform/config/config.go` and `doc.go`.
- Create `apps/api/internal/platform/database/postgres.go` and `doc.go`.
- Create `apps/api/internal/platform/http/server.go` and `doc.go`.
- Modify `apps/api/cmd/server/main.go`.
- Modify `apps/api/internal/middleware/error_envelope.go`.
- Modify `AGENTS.md` to retire the absolute “No API routes” rule and document the approved backend boundary.

**Interfaces:**
- `config.Load() (config.Config, error)` validates `DATABASE_URL`, `PORT`, and receipt storage directory; secrets are never logged.
- `database.Open(ctx, cfg) (*sql.DB, error)` opens and pings PostgreSQL, configures pool limits, and returns an error rather than an in-memory store.
- `http.NewServer(deps) *fiber.App` registers common middleware and health/readiness routes; module route registration is explicit.

- [ ] Replace direct environment reads in `main.go` with validated configuration and dependency wiring.
- [ ] Remove wildcard CORS and caller-controlled request IDs; trust/generate request IDs and expose configured allowed origins.
- [ ] Make health report process liveness and database readiness separately, without leaking the connection string.
- [ ] Add graceful shutdown and close the database pool on exit.
- [ ] Update `AGENTS.md` while preserving its existing workflow/archive-link edits.
- [ ] Acceptance: `go build ./...` succeeds from `apps/api`; server startup without PostgreSQL fails with a clear configuration/connectivity error.

### Task 2: Make database schema and inventory persistence explicit

**Files:**
- Create `apps/api/internal/platform/migrations/migrate.go` and `doc.go`.
- Create `apps/api/migrations/00001_inventory.sql` (or Goose-compatible paired migration files).
- Create `apps/api/internal/modules/inventory/{doc.go,repository.go,handler.go}` and focused PostgreSQL adapter files as needed.
- Modify `apps/api/internal/store/store.go`, `apps/api/internal/handlers/inventory.go`, and `apps/api/cmd/seed/main.go`.

**Interfaces:**
- `migrations.Up(ctx, db) error` applies embedded, versioned migrations explicitly.
- Inventory module registration accepts its repository interface and exposes current inventory endpoints.
- Seed command inserts demo data only; schema ownership stays with migrations.

- [ ] Move DDL out of `SeedDatabase` into Goose migrations and keep demo data as an explicit seed operation.
- [ ] Remove silent memory fallback and the parallel in-memory data implementation from production API construction.
- [ ] Move existing inventory route/repository ownership under `modules/inventory` without changing its HTTP response shapes in this task.
- [ ] Keep inventory database queries and current schema behavior intact; document any schema correction as a migration.
- [ ] Acceptance: `go build ./...` succeeds; migration status and seed command have separate, documented invocations.

### Task 3: Integrate Orbit Auth and enforce real Fryto roles

**Files:**
- Create `apps/api/internal/modules/identity/{doc.go,principal.go,permissions.go,authorizer.go,handler.go,repository.go}`.
- Create `apps/api/internal/platform/auth/orbit_auth.go` for Orbit Auth JWT verification and gRPC login/refresh integration.
- Add login/refresh/logout endpoints to the Ops API and update web authentication provider and login screen.
- Add admin-only Fryto role assignment API and UI; bootstrap the first Admin through a documented one-time CLI command.
- Modify inventory route registration to apply explicit permissions to writes and catalog management.
- Add identity/role tables through a module-owned migration.

**Interfaces:**
- `Principal` contains the verified Orbit Auth subject; no client-supplied display name or role is trusted.
- `Authorizer.Require(permission)` rejects missing principals with 401 and insufficient roles with 403, using `orbit-auth/authorization` for permission evaluation.
- Fryto role assignments map provider subjects to fixed `admin`, `manager`, or `staff` roles.
- Orbit Auth login uses the existing OTP/password service; the UI keeps access tokens in memory and stores refresh tokens only in HttpOnly cookies set by the Ops API.

- [ ] Use the shared Orbit Auth authorization evaluator with a Fryto-owned role-permission map.
- [ ] Apply checks to protected routes; remove `X-Operator-*`, body identity, and sessionStorage persona values as authorization sources.
- [ ] Implement permissions: Admin manages Fryto users/roles and inventory catalog and can perform all Ops actions; Manager manages receipts/exports and routine inventory workflows; Staff can perform only permitted inventory workflows.
- [ ] Require explicit admin role assignment; an authenticated Orbit user with no Fryto role receives a pending-access response.
- [ ] Add login, logout, refresh, current-session, and admin role-management UI states; do not auto-select a demo persona.
- [ ] Acceptance: `go build ./...` succeeds; route permission map is documented alongside the identity module.

### Task 3a: Add the shared date/time picker to Manova UI

**Files:**
- Create `manovaspace/design-system/packages/ui/src/composed/date-time-picker.tsx` and package `doc` comments if required by local conventions.
- Modify `manovaspace/design-system/packages/ui/src/composed/index.ts`, `packages/ui/src/index.ts`, and `packages/ui/package.json`.
- Add a Changesets patch release note.

**Interfaces:**
- `DateTimePicker` accepts a nullable ISO-8601 instant and emits an ISO-8601 instant; the shared component handles localized Jalali/Gregorian display and date/time selection.
- Use the shared Button, Popover, Input, calendar icon, and semantic tokens. Keep the date-library dependency private to `@manovaspace/ui`.

- [ ] Build a keyboard-accessible popover picker using the Abshodeh Jalali picker as interaction reference and the existing shadcn-based shared wrappers for structure/styling.
- [ ] Default selected time is the current time; callers can pass a default/current value and a configured time zone.
- [ ] Acceptance: `bun run --filter @manovaspace/ui typecheck` succeeds and `bun run --filter @manovaspace/ui build` produces the public exports.

### Task 4: Build the Receipts domain and persistence vertical slice

**Files:**
- Create `apps/api/internal/modules/receipts/{doc.go,domain.go,service.go,repository.go,handler.go}` plus PostgreSQL and file-storage adapters.
- Create receipt/category migrations under `apps/api/migrations/`.
- Create `apps/api/openapi/openapi.yaml` and canonical JSON output.
- Generate the TypeScript API client in the agreed web package location.

**Interfaces:**
- `Receipt` stores ID, optional title, predefined category ID, exact paid amount, optional quantity and unit, optional notes, user-selected `purchase_at` (defaults to current time), verified uploader subject, upload timestamp, and file metadata.
- Money stores ISO currency code, input denomination, exact entered decimal, and normalized amount in currency minor units. Seed IRR named Rial plus a Toman denomination factor of 10; include effective-dated currency exchange-rate records for future rates, but do not convert currencies in the first release.
- `FileStore` exposes `Put(ctx, stream, metadata) (ObjectKey, error)`, `Open(ctx, ObjectKey) (io.ReadCloser, error)`, and `Delete(ctx, ObjectKey) error`.
- `ReceiptRepository` supports create/get/list/update and filtered CSV export inputs; file paths never come from the client.
- Receipt endpoints require `receipts.write` or `receipts.read`; CSV requires `receipts.export`.

- [ ] Implement category listing, receipt create/list/get/update, authenticated upload/download, and CSV export.
- [ ] Validate category ownership, currency/denomination conversion, amount precision/range, optional quantity/unit pairing, accepted file types and configured size limit.
- [ ] Require an ISO-8601 purchase instant, default it to server `now`, and display/edit it in `Asia/Tehran` using the shared `DateTimePicker`.
- [ ] Store file bytes through a persistent volume adapter using opaque generated object keys; clean up staged files if metadata persistence fails.
- [ ] Produce spreadsheet-safe CSV with stable headers and documented encoding/date/decimal behavior.
- [ ] Generate the TypeScript client from OpenAPI and remove duplicate hand-maintained receipt DTOs.
- [ ] Acceptance: `go build ./...` succeeds and generated client output matches the committed OpenAPI contract.

### Task 5: Build the Receipts UI and connect it to the real API

**Files:**
- Create receipt pages/components under `apps/web/src/app/receipts/` and `apps/web/src/components/receipts/`.
- Modify `apps/web/src/app/persistent-providers.tsx`, auth components, `apps/web/src/i18n/messages/{en,fa}.ts`, and web API client wiring.
- Modify `packages/core/src/api/client.ts` only to remove superseded receipt/mock API duplication; keep inventory and People storage behavior scoped to their later migration.

- [ ] Add a receipt list, create/edit form, upload preview, details/download action, category selection, amount entry labeled Rial with clear Toman denomination, quantity/unit, notes, and purchase date/time.
- [ ] Add CSV export action with permission-aware visibility, relying on backend authorization for enforcement.
- [ ] Make empty, loading, invalid-file, upload-failure, success, no-access, and expired-session states clear in Persian/English and RTL/LTR.
- [ ] Use `@manovaspace/ui` wrappers for all fields, dialogs, popovers, and date/time controls; no third-party primitive imports in the product app.
- [ ] Acceptance: `bun run typecheck` and `bun run build` succeed in Fryto Ops.

### Task 6: Wire local development and document operations

**Files:**
- Create `apps/api/Dockerfile` and `apps/api/.dockerignore`.
- Modify `docker-compose.yml`, `.env.example` (or the repository's selected environment template), `DEPLOYMENT.md`, and `README.md`.
- Add module `doc.go` comments and operational notes for receipts and migrations.

- [ ] Add API service wiring and persistent receipt storage volume; keep PostgreSQL endpoint and credentials in environment configuration.
- [ ] Configure development to use the dedicated `fryto_ops` database on the shared Manova/Orbit development cluster; document required DB/user provisioning without committing secrets.
- [ ] Document production topology as product-isolated PostgreSQL per environment, backup/restore expectations for database and files, migration command, and rollback limitations.
- [ ] Document module ownership and the rule for promoting reusable Go packages to Orbit libraries only after a second consumer exists.
- [ ] Acceptance: `docker compose config` resolves with documented sample non-secret environment values; API and web service names/ports are documented.

## Decisions Requiring Input Before the Affected Tasks

The plan records the user's choices: Orbit Auth for authentication; shared Orbit authorization logic with product-owned role assignments; Rial label with Toman entry; editable purchase date/time defaulting to now; one PDF/JPEG/PNG file per receipt with a configurable 10 MiB limit.

## Execution Order

Tasks 1 and 2 establish a real database-backed foundation. Task 3 must be completed before exposing any protected receipt or inventory write route. Task 4 depends on the identity contract and the currency/date answers above. Task 5 follows the service configuration settled in Tasks 1–4.
