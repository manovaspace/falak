# Fryto Backend Completion Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the approved Fryto Ops backend independently buildable, integration-verified, deployable to the Manova development environment, and ready for a controlled production-readiness review.

**Architecture:** Keep the existing Go/Fiber modular monolith, PostgreSQL database, private S3-compatible object storage, Orbit Auth, and generated OpenAPI client. Complete and release shared Orbit/UI dependencies first, then pin them in Fryto, verify the backend against real service boundaries, and deploy only to the already-approved development environment. Production provisioning remains a separate gated phase.

**Tech Stack:** Go 1.26, Fiber, PostgreSQL, Goose, Cloudflare R2/S3 API, Orbit Auth, Orbit Observability, OpenAPI 3, `@hey-api/openapi-ts`, Next.js, Bun 1.4.

**Spec:** `handbook/docs/clients/fryto/products/ops/backend-architecture.md`; operational contract: `clients/fryto/ops-backend-worktree/DEPLOYMENT.md`.

## Current State

The Fryto implementation and PostgreSQL CI are committed on `feat/fryto-ops-backend`; draft PR [manovaspace/fryto-ops#34](https://github.com/manovaspace/fryto-ops/pull/34) is open. Independent review's PostgreSQL coverage findings and the extension-install race fix are addressed. Hosted CI run `38272180194` passed PostgreSQL integration tests, vet, build, and OpenAPI at `ec062f9`; its non-fatal setup-go cache warning is corrected in the current branch and awaits rerun. Independent final review is pending. The architecture guide says inventory cutover, receipts, collection contracts, generated client, and Orbit Observability integration are implemented. The older `2026-10-09-fryto-ops-backend.md` plan maps its stale checklist to implementation and release/deployment gaps.

Design System implementation PR #16 and release PR #17 are merged; publishing succeeded for `@manovaspace/ui@0.4.0` and `@manovaspace/devtools@0.0.8`, with `@manovaspace/tokens@0.1.3` available. Fryto's web manifest and lock resolve UI and tokens by published semver. Orbit Auth implementation PR #19 and release PR #20 are merged; corrected tag `v0.1.1` at `a29826ccd34391687f3d2456f1463717c9bcf43a` pins Notifications and Observability to immutable module versions. The module and GHCR publish workflow run `38271528560` succeeded. Fryto now pins that tag, removes local Go replacements, and builds the API from its own module directory. The web app still uses the Orbit versioning workspace package from the Manova checkout. A dedicated database/login is provisioned in the local Manova development PostgreSQL service; the hosted development environment still needs its database credentials. Cloudflare denies R2 management because R2 is not enabled on the account, so no receipt bucket or S3 credentials exist yet. Production is not provisioned and must not be implied by a successful development rollout.

The new `.github/workflows/ci.yml` provisions an ephemeral PostgreSQL 18.4 service named `fryto_ops_test`, gates resets to that job, and runs integration tests, vet, build, and OpenAPI route/contract checks. Local validation exposed a parallel extension-install race and fixed it with a database-wide transaction advisory lock: `ltree` is installed in `public` only after the `_test` suffix guard, while each package test uses and drops a separate `fryto_test_<uuid>` schema. The uncached, default-concurrency full Go suite passed four times against four fresh PostgreSQL databases. Hosted CI run `38265540577` passed integration tests, vet, build, and OpenAPI checks at `762072d`.

## Global Constraints

- Keep one Fryto Ops API and one dedicated `fryto_ops` database per environment; do not create a database per module.
- Orbit owns authentication and shared permission evaluation. Fryto owns product role assignments and policy.
- Receipt files remain private, use opaque object keys, and are accessed only through authenticated API routes.
- Do not add receipt deletion until retention and audit expectations are approved; the accepted V1 contract covers create, read, update, download, and export.
- Keep CSV export complete for matching filters and spreadsheet-safe; UI pagination must not truncate exports.
- Keep OpenAPI as the HTTP source of truth and generate TypeScript output; never edit generated output by hand.
- Do not add People persistence, direct Google Sheets synchronization, multi-site tenancy, or a generic shared Go utility module in this completion slice.
- Keep development on Manova's shared PostgreSQL/R2 services with dedicated Fryto resources. Production must use product-isolated resources per environment.
- Never commit credentials, private signing keys, database URLs, or S3 secrets.
- Do not bypass repository quality or push hooks. If a hook blocks a worktree, resolve the approved checkout/toolchain path or record the blocker; do not force-push.
- Do not change public Caddy/DNS routing until the existing `fryto-ops.demo.manova.space` hostname's role is confirmed.

## Review Focus

- An authenticated Orbit account with no Fryto assignment must remain pending and receive no product permissions.
- Invalid or expired JWTs, missing `kid`, and unknown signing keys must fail closed without exposing key material.
- Failed object writes or failed metadata transactions must not leave a receipt pointing to a missing/partial file or orphan staged data.
- Invalid amount precision/denomination, quantity without a unit (or vice versa), invalid content, and purchase times around timezone boundaries must be rejected or normalized consistently.
- Receipt filters must match between paginated lists and unbounded CSV export; spreadsheet formula prefixes must remain inert.
- A fresh deployment with a missing database, unapplied migration, or unavailable object store must report unhealthy readiness and must not silently fall back to memory or local files.

---

## Phase 1 — Establish the real completion baseline

### Task 1: Reconcile the old implementation checklist with committed code — complete

**Files:**
- Modify: `docs/superpowers/plans/2026-10-09-fryto-ops-backend.md`
- Modify if needed: `handbook/docs/clients/fryto/products/ops/backend-architecture.md`
- Modify: `handbook/docs/clients/fryto/products/ops/overview.md`, `handbook/docs/clients/fryto/products/ops/workflow-rework-spec.md`, and `handbook/docs/clients/fryto/ports.md` if their current-state descriptions are stale
- Review: `apps/api/openapi/openapi.yaml`, `apps/api/docs/modules/*.md`, `DEPLOYMENT.md`, and generated client checks

**Interfaces:**
- Consumes: the committed implementation at `bc09b73` and later Fryto API commits.
- Produces: an accurate status map separating implemented, locally verified, dependency-blocked, and operationally pending work.

- [x] Map each old plan task to its implementation files/commit or an explicit remaining gap; do not mark a task complete from the architecture summary alone.
- [x] Update the old plan's checkboxes/status notes so it no longer presents implemented work as untouched or hides unresolved verification.
- [x] Reconcile port ownership using ADR-006 and the living `orbit-dev-ports` registry: Compose binds the API on host port `16000`, which is within Fryto's `16000–16999` block and uses the API purpose range. Register it in Fryto's `ports.md`; `o port list` is a separate suggestion tool and does not reserve ADR-006 ports.
- [x] Reconcile authentication scope: Orbit phone OTP remains the primary sign-in path and requires Orbit's SMS notifier to be configured in the environment. “Real SMS delivery” is out of scope for Fryto because Orbit owns delivery; existing Orbit email/password accounts retain the documented fallback. Do not add an SMS provider to Fryto.
- [x] Keep the architecture guide authoritative for boundaries and the deployment guide authoritative for operations; replace duplicated stale descriptions with links.
- [x] Confirm the new completion plan and the architecture guide agree on what is code-complete versus release-ready.

**Acceptance:** No current document says the receipts/auth/API work is both fully absent and implemented; each remaining item has one owner and a defined exit condition.

## Phase 2 — Release the shared dependencies Fryto consumes

### Task 2: Publish Orbit Auth token and authorization packages

**Current state:** Package implementation, docs, isolated build, tests, vet, and gofmt pass. Implementation PR [manovaspace/orbit-auth#19](https://github.com/manovaspace/orbit-auth/pull/19) and release PR [#20](https://github.com/manovaspace/orbit-auth/pull/20) are merged. Tag `v0.1.1` at `a29826ccd34391687f3d2456f1463717c9bcf43a` is downloadable, and its module metadata pins Orbit Notifications at `v0.0.0-20261012152124-9ae50b313aea` and Orbit Observability at `v0.0.0-20260918121116-350cbc7e6806` without local replacements. Fryto verified the released consumer module graph, tests, vet, and build with `GOWORK=off`. The `golang.org/x/net` security update is included.

**Files:**
- Review/modify: `orbit/orbit-auth/authorization/**`, `orbit/orbit-auth/token/**`, package docs, `go.mod`, and release metadata
- Branch currently held in: `orbit/orbit-auth-worktree` (`feat/orbit-authz`)

**Interfaces:**
- Produces: versioned Go APIs for RS256/JWKS token verification and framework-neutral permission evaluation, with product-owned role assignment semantics unchanged.

- [x] Resolve the exact-scope pre-push/worktree-path blocker using the registered Orbit Auth checkout and normal hooks; do not disable hooks.
- [ ] Review package docs and exported contracts; verify Go consumers can import both packages without Orbit Auth service internals.
- [x] Run the repository's declared format, vet, build, and focused package tests; record any environment-only blocker separately from code failures.
- [x] Add focused policy validation and RS256/JWKS verifier tests; full Orbit Auth tests, vet, and build pass with `GOWORK=off`.
- [x] Open and merge the Orbit Auth implementation and release PRs; the corrected `v0.1.1` Go module tag is published with immutable Notifications and Observability requirements.

**Acceptance:** A clean checkout can fetch the released module and build `token` and `authorization` without a local sibling replacement.

### Task 3: Publish the shared date/time picker

**Current state:** Public export, docs, Changeset, current-time regression test, package typecheck/build, and all UI tests pass. Implementation PR [manovaspace/design-system#16](https://github.com/manovaspace/design-system/pull/16) and release PR [#17](https://github.com/manovaspace/design-system/pull/17) are merged; publishing succeeded for `@manovaspace/ui@0.4.0`. Fryto now pins `@manovaspace/ui` at `^0.4.0`, whose public package includes the picker. `@manovaspace/tokens@0.1.3` remains the matching published token dependency.

**Files:**
- Review/modify: `manovaspace/design-system/packages/ui/src/composed/date-time-picker.tsx`, exports, package metadata, Changeset, and docs
- Branch currently held in: `manovaspace/design-system-worktree` (`feat/manova-datetime-picker`)

**Interfaces:**
- Produces: public `@manovaspace/ui` `DateTimePicker` accepting/emitting ISO-8601 instants, with localized Jalali/Gregorian display and an explicit timezone contract.

- [x] Resolve the worktree path restriction and required Bun 1.4 toolchain through the normal repository workflow; do not bypass pre-push checks.
- [x] Confirm labels, keyboard operation, date/time input behavior, timezone conversion, and public package exports through the UI package tests and typecheck.
- [x] Add and pass a regression test proving an unset picker initializes from the current local time in the configured timezone.
- [x] Check the shared design-system Figma library for the matching component/API. Search found no existing date/time picker component. The new shared code component is covered by PR #16; no Figma library change was made, so any visual-library counterpart remains a separate follow-up and is not implied by package publication.
- [x] Run the design-system's declared typecheck/build and UI package tests.
- [x] Open and merge the design-system implementation and release PRs; verify the published `@manovaspace/ui@0.4.0` package contains the picker and pin it in Fryto.

**Acceptance:** A clean Fryto dependency install can resolve the public picker export without importing an unpublished source path.

### Task 4: Resolve Orbit Observability's release status

**Current state:** The Go module proxy resolves the current Orbit Observability commit to `v0.0.0-20260918121116-350cbc7e6806`; no SemVer tag exists. Pin this immutable pseudo-version in Task 5; no additional release is needed for reproducible builds.

**Files:**
- Review: `orbit/orbit-observability/go.mod`, release metadata/tags, and `apps/api/go.mod`
- Modify: Fryto dependency files only if no suitable published version exists

**Interfaces:**
- Produces: a stable released Orbit Observability module version, or a documented release prerequisite equivalent to the Orbit Auth dependency.

- [x] Check whether the API's current Orbit Observability API is available as a published version and whether that version matches the imported symbols.
- [x] Record the immutable Go proxy pseudo-version; it is the reproducible source for this dependency while no SemVer tag exists.

**Acceptance:** The API has a reproducible, versioned source for every Orbit Go module it imports.

## Phase 3 — Make Fryto consume released contracts and verify the API

### Task 5: Pin dependencies and remove workspace-only build assumptions

**Files:**
- Modify: `apps/api/go.mod`, `apps/api/go.sum`
- Modify: `apps/api/Dockerfile`, root `Dockerfile` if applicable, `.dockerignore`, and dependency/workspace docs
- Modify: `package.json`, `bun.lock`, and UI package dependency metadata only as needed

**Interfaces:**
- Consumes: released Orbit Auth, Orbit Observability, and `@manovaspace/ui` versions from Tasks 2–4.
- Produces: Fryto builds that use versioned shared packages in isolated CI/container builds.

- [x] Pin Orbit Auth `v0.1.1` and Orbit Observability `v0.0.0-20260918121116-350cbc7e6806`; drop local Go replacements and verify the module graph without sibling source.
- [x] Remove sibling source copies from the API Docker build and remove the CI checkout step for workspace-replaced Orbit modules.
- [x] Pin `@manovaspace/ui@^0.4.0` and `@manovaspace/tokens@^0.1.3`; remove the design-system sibling paths from Fryto's Bun workspace and the source-build prehooks.
- [x] Regenerate `bun.lock` with the declared Bun 1.4.0 toolchain; frozen install succeeds.
- [ ] Build the complete web/API stack from a clean checkout/container context without sibling Manova repositories. The API image context is now isolated; the web Orbit versioning package remains a sibling workspace dependency.

**Acceptance:** `GOWORK=off go build ./...` succeeds for the API and the container build resolves only declared versioned dependencies.

### Task 6: Close API contract and database/object-store integration gaps

**Files:**
- Review/modify: `apps/api/internal/modules/{identity,inventory,receipts}/**`
- Review/modify: `apps/api/internal/platform/{database,migrations,pagination,storage}/**`
- Review/modify: `apps/api/openapi/openapi.yaml`, generated `openapi.json`, and generated TypeScript client
- Add or update focused Go integration tests and CI service definitions
- Create: `.github/workflows/ci.yml` with a disposable PostgreSQL service for the opt-in integration suites

**Interfaces:**
- Consumes: released shared modules and current OpenAPI contract.
- Produces: repeatable evidence that migration, authorization, receipt file lifecycle, list filters, and export behavior work across real adapter boundaries.

- [x] Add/complete receipt integration coverage for unsupported/oversized content, successful upload/download, metadata update, object-store failure, and DB failure cleanup. A delete route is outside the accepted V1 contract pending retention/audit policy.
- [x] Add PostgreSQL integration coverage for filtered/paginated category, location, item, and location-setting collections; balance filters and severity; movement type/search/date filters and transfer destination pairing; and dashboard totals/recent movements.
- [x] Add/complete migration coverage for a fresh PostgreSQL database and an upgrade from schema version 3 through the current version.
- [x] Add/complete role integration coverage for unauthenticated, pending, staff, manager, and admin principals on protected routes, including last-admin protection.
- [x] Add/complete receipt domain coverage for exact Toman-to-Rial conversion, amount and quantity validation, and `Asia/Tehran` date-filter boundaries. The shared picker separately tests current-time initialization and timezone behavior.
- [x] Add/complete pagination/filter/export coverage proving deterministic ID tie-break ordering, identical list/export filters, unbounded matching CSV results, and formula-safe cells.
- [x] Add/complete an S3 protocol fixture test for the production adapter's signed HEAD/PUT/GET/DELETE requests.
- [x] Configure `.github/workflows/ci.yml` with an ephemeral PostgreSQL 18.4 `fryto_ops_test` service and health check; scope `FRYTO_TEST_ALLOW_DB_RESET=true` to this job and run `go test ./...`. The integration helper rejects any database without the `_test` suffix before extension/schema changes and isolates each suite in a unique schema. A negative guard check against disposable `fryto_ops` fails before schema creation. Keep R2 behavior covered by the S3 protocol fixture; production-compatible R2 is exercised in Task 8.
- [x] Add CI steps for `go vet ./...`, `go build ./...`, and `make openapi-check`; local vet/build/OpenAPI checks pass. Frontend selfchecks, typecheck, lint, and production build passed in the existing frontend validation. Hosted CI run `38272180194` passed at `ec062f9`; the subsequent workflow sets its Go cache dependency path to `apps/api/go.sum`.
- [x] Run `make -C apps/api openapi-check`, `bun run api:check`, `GOWORK=off go build ./...`, `GOWORK=off go vet ./...`, `bun run typecheck`, `bun run lint`, and `bun run build` in their owning repo contexts. Go checks consume released Orbit Auth `v0.1.1` and the pinned Orbit Observability pseudo-version without a temporary modfile or local replacement.
- [x] Check OpenAPI and generated client consistency; `openapi-check` and `api:check` pass with no drift. Any future changes must still be made at source then regenerated.

**Acceptance:** CI proves the committed contract, generated client, and running route/query behavior agree; failure paths leave no broken receipt references or unauthorized access.

## Phase 4 — Provision and deploy the development environment

### Task 7: Provision isolated Fryto development resources

**Files:**
- Modify: `DEPLOYMENT.md`, create/update `.env.schema.yaml`, and relevant infrastructure provisioning docs/config
- Provision through approved Manova infrastructure: dedicated `fryto_ops` database and private development bucket

**Interfaces:**
- Produces: least-privilege database credentials and bucket-scoped S3 credentials supplied through host secrets, not Git.

- [x] Create the dedicated `fryto_ops` database and non-superuser application login on the local Manova development PostgreSQL service. The generated connection URL is in the ignored, mode-0600 Fryto worktree `.env`; the hosted development database still needs to be provisioned on its target environment.
- [ ] Create/confirm a private Fryto development bucket in Manova's S3-compatible service with scoped credentials and no public access. The Cloudflare account API currently returns error `10042` (“Please enable R2 through the Cloudflare Dashboard”); R2 activation and then a bucket-scoped Object Read & Write token are prerequisites. Keep the bucket private. See [Cloudflare R2 authentication](https://developers.cloudflare.com/r2/api/tokens/) and [S3 setup](https://developers.cloudflare.com/r2/get-started/s3/).
- [x] Add the root `.env.schema.yaml` contract for Compose's development variables; it contains only safe local defaults and no credentials.
- [ ] Populate the approved host environment and pass `o env check`; the local `.env` currently contains only the development database URL. The check correctly reports missing Orbit Auth gateway/JWKS, R2 endpoint/bucket/credentials, and private npm token.
- [ ] Confirm how development DB backups and receipt-object recovery are coordinated; document the restore procedure before production.
- [ ] Decide whether the existing `fryto-ops.demo.manova.space` hostname remains the dev URL or becomes a demo alias before any Caddy/DNS change.
- [ ] Confirm the development login path from Task 1 is available end-to-end; do not mark sign-in smoke checks complete while OTP delivery is only documented but not configured.

**Acceptance:** `docker compose config` resolves with non-secret sample values; real credentials remain external; DB and bucket ownership are environment-specific. The local development database is ready, while hosted DB provisioning, R2 activation/bucket credentials, and the host environment remain pending.

### Task 8: Deploy and smoke-test Fryto Ops in development

**Files:**
- Modify if required: `.github/workflows/**` or existing CI/deploy workflow, `DEPLOYMENT.md`, and deployment-specific manifests
- Deploy: Fryto Ops web and API Compose services; Caddy changes only after Task 7's hostname decision

**Interfaces:**
- Consumes: released dependencies, passing CI, provisioned dev DB/bucket, Orbit Auth gateway/JWKS, and existing access controls.
- Produces: a running development instance with no mock persistence or public receipt access.

- [ ] Confirm Orbit Auth gateway reachability, JWKS URL/key rotation behavior, OTP delivery, and cookie security settings from the API/web containers.
- [ ] Apply migrations explicitly, bootstrap the first Admin through the documented command, then verify pending-user assignment and role revocation.
- [ ] Smoke-test receipt upload, metadata edit, authenticated download, category/date filters, pagination, and full filtered CSV export.
- [ ] Smoke-test Inventory API-backed reads/writes and ensure no browser mock/localStorage import is used for Inventory or Receipts.
- [ ] Confirm readiness failure when PostgreSQL or object storage is unavailable and verify logs do not contain secrets or receipt bytes.
- [ ] Record deployed commit, migration version, environment name, rollback steps, and observed issues in the deployment record.

**Acceptance:** Development users can sign in, receive only assigned Fryto permissions, persist/retrieve receipts, and export matching records through the deployed app.

## Phase 5 — Production-readiness gate (separate from dev completion)

### Task 9: Establish recovery and access-recovery operations before production

**Files:**
- Modify: `DEPLOYMENT.md` and the approved operations/runbook location
- Provision only after production environment approval: product-isolated PostgreSQL and private environment bucket

- [ ] Define production backup cadence, retention, restore verification cadence, and recovery objectives with the owner; do not invent RPO/RTO values.
- [ ] Prove a coordinated database/object restore in a non-production environment and document operator steps.
- [ ] Document admin recovery, signing-key/JWKS rotation, credential rotation, migration rollback limits, and incident access.
- [ ] Provision product-isolated production database and a separate private bucket only after the production rollout is approved.
- [ ] Record monitoring/alert ownership for readiness, database connectivity, object-store errors, and failed login/authorization patterns.

**Acceptance:** Production remains blocked until recovery and access-recovery procedures have been exercised and reviewed.

## Delivery Order and Merge Gates

1. Reconcile the stale checklist and establish the exact remaining code gaps.
2. Pin released Orbit Auth `v0.1.1` with resolvable Notifications and Observability requirements; the published DateTimePicker is available in `@manovaspace/ui@0.4.0`.
3. Finish validating isolated API image builds; the Orbit versioning package remains a separate web workspace release gate.
4. Complete CI integration coverage and contract checks; open/update the Fryto PR.
5. Provision development DB/bucket, deploy, and complete smoke checks.
6. Merge Fryto after review and passing checks; remove only worktrees whose branch work is merged or otherwise safely transferred.
7. Keep production readiness as a distinct approval gate; do not block a validated dev MVP on unapproved production infrastructure.

## Explicitly Deferred

- People/payroll persistence and server-side People roles.
- Direct Google Sheets synchronization; CSV export remains the approved analytics handoff.
- Inventory workflow UX redesign and Figma review; that remains a separate approved-design gate and is not required to complete the backend contract.
- Multi-site tenancy, arbitrary filter DSL, cursor pagination without measured need, custom role editor, and generic shared Go platform libraries.
- Production deployment until resource isolation, recovery objectives, and access recovery are approved.
