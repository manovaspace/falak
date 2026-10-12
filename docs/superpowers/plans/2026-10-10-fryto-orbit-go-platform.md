# Fryto Orbit Go Platform Alignment Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` or `superpowers:executing-plans` to implement this plan task-by-task.

**Goal:** Align Fryto's Go API with existing Orbit observability and keep non-trivial workflows behind small application boundaries.

**Architecture:** Reuse `orbit-observability` at the process boundary with a Fryto-owned Fiber adapter. Keep config, database, migrations, pagination, and S3 code in `internal/platform`; introduce application use cases only for multi-step movement and receipt file workflows.

**Tech Stack:** Go, Fiber, PostgreSQL, Orbit Observability, Orbit Auth.

**Spec:** `docs/superpowers/specs/2026-10-10-fryto-manova-api-foundations-design.md`

## Global Constraints

- Reuse Orbit Auth and Orbit Observability; keep Fiber dependencies out of shared Orbit packages.
- Keep platform adapters product-local; do not create `orbit-go-common`.
- Keep simple CRUD direct; introduce use cases only for multi-step invariants and orchestration.
- Preserve Orbit as authentication/identity owner and Fryto as role-assignment owner.
- Do not add or run tests unless separately requested.

## Review Focus

- Shutdown and startup failures must flush/close observability resources and database connections; inspect process cleanup ordering.
- Request logging must not include receipt contents, credentials, tokens, or secret configuration; inspect log fields at the Fiber bridge.
- Context cancellation must propagate through DB and storage operations; inspect new use-case interfaces and adapters.
- Movement transactions and receipt upload cleanup behavior must remain unchanged when code crosses the application boundary; compare existing invariants before/after.
- Shared Orbit modules must not acquire Fiber or Fryto imports; inspect module dependency graphs and `go.mod`.

---

### Task 1: Inspect and document the existing Orbit Observability API

**Files:**
- Read: `orbit/orbit-observability/AGENTS.md` and package docs in the Orbit checkout.
- Modify: `apps/api/docs/modules/platform.md`

**Interfaces:**
- Produces: an adapter design based on released/exported Orbit APIs, not guessed interfaces.

- [ ] Read Orbit Observability package contract, lifecycle, logger/tracer configuration, and versioning guidance.
- [ ] Confirm Fryto can consume the current module version for isolated builds; record pin/update needs without changing product behavior.
- [ ] Document which concerns Orbit owns and which Fiber adapter concerns remain in Fryto.

### Task 2: Integrate process observability and Fiber request context

**Files:**
- Modify: `apps/api/cmd/server/main.go`
- Modify: `apps/api/go.mod`
- Modify: `apps/api/go.sum`
- Create or modify: `apps/api/internal/platform/observability/` only if a dedicated adapter package keeps composition smaller
- Modify: `apps/api/docs/modules/platform.md`

**Interfaces:**
- Consumes: Orbit Observability API established in Task 1.
- Produces: process logger/tracer lifecycle and Fiber request logging/trace context bridge owned by Fryto.

- [ ] Replace standard `log.Printf` and Fiber's default request logger usage with structured Orbit-backed logging for server lifecycle and requests.
- [ ] Propagate request ID/trace context across Fiber into database and storage operations where supported.
- [ ] Keep sensitive values and receipt payloads out of logs; expose health/readiness independently of optional exporter availability.
- [ ] Ensure graceful shutdown closes observability before/after dependent resources in the correct order.
- [ ] Keep Fiber imports inside Fryto packages only.

### Task 3: Add application boundaries around movement batches

**Files:**
- Modify: `apps/api/internal/modules/inventory/movement_batches.go`
- Modify: `apps/api/internal/modules/inventory/handler.go`
- Modify: `apps/api/internal/modules/inventory/repository.go`
- Modify: `apps/api/internal/modules/inventory/doc.go`
- Modify: `apps/api/docs/modules/inventory.md`

**Interfaces:**
- Produces: a context-aware application operation for creating movement batches; HTTP handlers decode/validate transport data and map application errors.

- [ ] Move orchestration and invariants into the inventory application boundary without changing transaction ownership, idempotency, lock ordering, or ledger rules.
- [ ] Keep Fiber and raw SQL details out of domain rules; repository remains the persistence boundary.
- [ ] Leave simple catalog CRUD handlers on their existing direct path.

### Task 4: Add application boundary around receipt file lifecycle

**Files:**
- Modify: `apps/api/internal/modules/receipts/handler.go`
- Create or modify: `apps/api/internal/modules/receipts/application.go` only if it clarifies the workflow boundary
- Modify: `apps/api/internal/modules/receipts/doc.go`
- Modify: `apps/api/docs/modules/receipts.md`

**Interfaces:**
- Produces: a context-aware receipt creation/update workflow coordinating metadata and private object storage; HTTP layer remains responsible for multipart parsing and response mapping.

- [ ] Extract only lifecycle coordination that handles upload, metadata persistence, and cleanup; retain existing validation, size limits, private object keys, and cleanup semantics.
- [ ] Keep database/storage adapter types out of public domain inputs where practical; do not introduce generic file orchestration abstractions.
- [ ] Keep CSV, simple receipt read queries, and unrelated handlers unchanged unless boundary extraction requires it.

### Task 5: Verify dependency and documentation boundaries

**Files:**
- Verify: `apps/api/go.mod`, `apps/api/internal/`, and affected module docs.

- [ ] Run `rtk proxy git diff --check` and Go formatting/build commands from the API repo; do not run tests.
- [ ] Inspect imports to confirm shared Orbit modules do not depend on Fiber/Fryto and simple CRUD remains direct.
- [ ] Review package docs for purpose, ownership, invariants, and allowed dependencies; remove duplicated prose from module docs where the source of truth is code/OpenAPI.
