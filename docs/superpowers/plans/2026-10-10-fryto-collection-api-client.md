# Fryto Collection API and Client Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` or `superpowers:executing-plans` to implement this plan task-by-task.

**Goal:** Replace unbounded Fryto collection reads with typed, filtered pages and generated API operations.

**Architecture:** Add a shared page envelope and validated endpoint-specific queries to the existing modular Go API. OpenAPI remains the HTTP contract; generated Hey API operations replace handwritten request paths, while the web app requests pages for browsable screens and narrow summaries for the dashboard.

**Tech Stack:** Go, Fiber, PostgreSQL, OpenAPI 3, `@hey-api/openapi-ts`, TypeScript, Next.js.

**Spec:** `docs/superpowers/specs/2026-10-10-fryto-manova-api-foundations-design.md`

## Global Constraints

- Fryto is not in production; deploy API and UI contract changes together without a compatibility bridge.
- Use `{ items, page, page_size, total }`; `page` is one-based, `page_size` defaults to `50` and is capped at `100`.
- Use deterministic ordering with a unique tie-breaker, endpoint-specific typed filters, and SQL-bound values.
- Keep active receipt-category lookup unpaged; CSV exports all matching filtered rows, independent of UI page size.
- Use `@hey-api/openapi-ts`; never hand-edit generated files and do not add Orval.
- Do not add or run tests unless separately requested; use code generation, formatting, type/build, and static contract checks only.

## Review Focus

- Invalid, zero, negative, oversized, or malformed page/filter values must fail predictably or use documented defaults; confirm behavior in query parsing and static contract review.
- Equal sort keys must not cause rows to move between pages; verify each list query appends a unique tie-breaker.
- Empty collections and pages beyond `total` must return a stable envelope; inspect every list handler's response path.
- CSV with filters must include all matching rows and must not stop at `page_size`; inspect export query reuse and stream behavior.
- Dashboard counts/recent activity must not regress to sequentially fetching every page; inspect dashboard data flow after cutover.

---

### Task 1: Define shared pagination parsing and response contract

**Files:**
- Modify: `apps/api/internal/platform/pagination/pagination.go`
- Modify: `apps/api/internal/modules/inventory/handler.go`
- Modify: `apps/api/internal/modules/receipts/handler.go`

**Interfaces:**
- Produces: validated `Page` input (`Number`, `Size`, `Offset`) and shared paged response metadata used by module handlers.

- [ ] Confirm or extend the existing pagination package so absent values produce page `1`, size `50`, and size is capped/rejected consistently at `100` per the approved contract.
- [ ] Ensure malformed query values return the standard error envelope and do not reach SQL.
- [ ] Inspect all callers and document the exact parse behavior in the package comment or module docs.

### Task 2: Page inventory and admin collection queries

**Files:**
- Modify: `apps/api/internal/modules/inventory/repository.go`
- Modify: `apps/api/internal/modules/inventory/handler.go`
- Modify: `apps/api/internal/modules/identity/auth_handler.go` (assignment list implementation)
- Modify: `apps/api/cmd/server/main.go` (admin route composition if required)
- Modify: `apps/api/internal/platform/migrations/` only for indexes required by actual filters/order

**Interfaces:**
- Consumes: pagination contract from Task 1.
- Produces: page/filter query handling for categories, locations, items, item-location settings, balances, movements, and Admin assignments.

- [ ] Add typed endpoint-specific filters only where the current screens/reports use them; implement `q`, category/activity, item/location, movement type, role/access state, and date bounds where applicable.
- [ ] Bind every filter and pagination value through SQL parameters; keep count and row queries semantically aligned.
- [ ] Add stable default ordering with a unique ID/time tie-breaker and only indexes that support the selected query paths.
- [ ] Leave the active receipt-category lookup as a small array.
- [ ] Update module docs only for the resulting contract; detailed HTTP schemas belong in OpenAPI.

### Task 3: Page receipt lists and retain complete filtered CSV exports

**Files:**
- Modify: `apps/api/internal/modules/receipts/handler.go`
- Modify: `apps/api/docs/modules/receipts.md`

**Interfaces:**
- Consumes: shared page contract from Task 1 and existing receipt filters.
- Produces: paginated receipt list; CSV query that shares filters but ignores page bounds.

- [ ] Keep existing receipt search/category/date filter semantics while using common page metadata for list reads.
- [ ] Keep CSV results complete for the active filters and stream them without applying list pagination.
- [ ] Verify stable receipt ordering and ensure count and data use identical filter predicates.

### Task 4: Complete OpenAPI operations and response schemas

**Files:**
- Modify: `apps/api/openapi/openapi.yaml`
- Create: `apps/api/openapi/openapi.json` via canonical exporter
- Create: `apps/api/cmd/openapi-export/main.go`
- Create: `apps/api/cmd/openapi-check/main.go`
- Create: `apps/api/internal/httpapi/routes.go` to share route composition with the checker
- Create: `apps/api/Makefile`
- Create: `scripts/check-generated-api.mjs`
- Modify: `openapi-ts.config.ts`
- Modify: `package.json`
- Modify: `packages/core/package.json`
- Modify: `packages/core/src/api/generated/` via generator only

**Interfaces:**
- Consumes: implemented API query parameters and envelopes from Tasks 1–3.
- Produces: stable unique `operationId`s, typed list params/responses, error schemas, generated Fetch client and SDK.

- [ ] Add stable unique operation IDs to every public operation and describe parameters, success responses, request bodies, and standard errors.
- [ ] Add `make openapi` in `apps/api/Makefile` to validate the YAML and export deterministic `openapi/openapi.json`; generate types, Fetch client, and SDK from the committed contract.
- [ ] Keep Zod and TanStack Query plugins optional; do not add either runtime dependency unless the actual app adopts it.
- [ ] Add `go run ./cmd/openapi-check` to compare the Fiber route table produced by shared `internal/httpapi/routes.go` composition with OpenAPI path/method/operation IDs.
- [ ] Add `bun run api:check` using `scripts/check-generated-api.mjs` to regenerate into a temporary directory and compare generated files without modifying the working tree.
- [ ] Do not introduce test files for these gates; keep them as explicit validation commands.
- [ ] Replace handwritten operations in `packages/core/src/api/client.ts` with generated SDK calls behind the existing injected authenticated request boundary.

### Task 5: Move browsable UI lists to server queries

**Files:**
- Modify: `packages/core/src/api/client.ts`
- Modify: `apps/web/src/components/ops/ops-provider.tsx`
- Modify: `apps/web/src/app/audit/page.tsx`
- Modify: `apps/web/src/app/balances/page.tsx`
- Modify: catalog, locations, alerts, and movement list consumers identified by `rtk rg -n 'getInventorySnapshot|state\.movements' apps/web packages/core/src`

**Interfaces:**
- Consumes: generated SDK operations and page types from Task 4.
- Produces: paged list API methods and screen state that can request the current page/filter set.

- [ ] Keep lightweight catalog lookups available to forms that require current options; move long browsable catalogs to server-filtered page requests.
- [ ] Change audit/movement browsing and balances to request page/filter state from the API instead of assuming a complete in-memory collection.
- [ ] Remove any full movement-ledger download from initial provider hydration.
- [ ] Preserve existing search/filter UX, empty/loading states, bilingual labels, and auth refresh/retry injection.

### Task 6: Replace dashboard full-ledger reads with summary queries

**Files:**
- Modify: `apps/api/internal/modules/inventory/handler.go`
- Modify: `apps/api/internal/modules/inventory/repository.go`
- Modify: `apps/api/openapi/openapi.yaml`
- Modify: `apps/web/src/app/page.tsx`
- Modify: `apps/web/src/components/ops/ops-provider.tsx`
- Regenerate: `packages/core/src/api/generated/`

**Interfaces:**
- Produces: typed dashboard summary and bounded recent-activity response(s); dashboard no longer depends on all movement rows.

- [ ] Add only the aggregate counts and recent rows required by the current dashboard; bound recent activity with a small server default/maximum.
- [ ] Generate SDK operations from OpenAPI and use them on the dashboard.
- [ ] Confirm no dashboard code fetches all pages to recreate counts or recent activity.

### Task 7: Static contract and build review

**Files:**
- Verify: API OpenAPI, generated client, API modules, and affected web screens.

- [ ] Run canonical OpenAPI export and generated-code drift check.
- [ ] Run Go formatting/build and frontend formatting/typecheck/build commands documented by the repos; do not run tests.
- [ ] Review OpenAPI paths against registered routes and verify all paged lists use the common envelope, typed filters, and stable ordering.
- [ ] Run `rtk proxy git diff --check` in each affected worktree and inspect the final changed-file list.
