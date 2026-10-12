# Fryto and Manova API Foundations

**Status:** Draft for user review
**Date:** 2026-10-10

## Purpose

Close the remaining API, shared-platform, and documentation gaps in Fryto Ops
without introducing a generic framework or replacing the approved stack. The
work should make growing collections safe to browse, make the HTTP contract
usable by generated clients, reuse Orbit capabilities where they already
exist, and keep product documentation concise without discarding decisions or
requirements.

## Approved context

- Fryto Ops is a single-site product built as a Go/Fiber modular monolith.
- PostgreSQL is authoritative for Inventory, Receipts, identity, and roles.
- Orbit Auth owns sign-in and token issuance. Fryto owns its product roles and
  assignments.
- Receipt files use Manova's private S3-compatible object storage, with a
  private bucket and scoped key per product environment.
- People remains browser-local until its payroll rules and access policy are
  approved.
- Use `@hey-api/openapi-ts`; do not add Orval.
- Prefer the simplest design that supports current one-site usage and a
  credible path to production. Do not create a generic cross-product Go
  package before its public contract has a real second consumer.

## Current gaps

1. Only `GET /receipts` has server-side pagination and filters. Inventory
   catalog, threshold, balance, movement, and Admin role-list endpoints return
   unbounded arrays. The UI currently loads Inventory as a full snapshot.
2. Fryto's OpenAPI file has no stable `operationId`s and omits many response
   and error schemas. The generator emits model types only; API operations and
   some response types remain handwritten. The shared Manova OpenAPI guide
   requires a five-plugin Hey API stack even when a product does not use
   runtime schemas or TanStack Query.
3. Fryto uses Orbit Auth's shared token and authorization packages but does not
   use the existing Orbit Observability package. Its server uses Fiber logging
   and the standard `log` package. Some workflows have handler-to-repository
   calls without a separate use-case layer.
4. Product docs repeat architecture and implementation details across the
   overview, workflow spec, backend architecture, API module docs, PRDs, and
   agent instructions. Older design material was removed from active paths;
   unique information must be preserved in an archive or its new authoritative
   home before shortening or removing it.

## Design

### 1. Collection API

Use a common response for growing or user-browsed resource lists:

```json
{
  "items": [],
  "page": 1,
  "page_size": 50,
  "total": 0
}
```

- `page` is one-based, defaults to `1`; `page_size` defaults to `50` and is
  capped at `100`.
- Use deterministic server ordering with a unique tie-breaker. Do not expose
  arbitrary SQL sort expressions. Add indexes for common filters and order.
- Keep the small active receipt-category lookup as an unpaged array.
- Page and filter categories, locations, items, item-location settings,
  balances, movements, receipts, and the Admin account/role list.
- Use endpoint-specific OpenAPI query parameters and Go validation. Examples:
  `q`, `category_id`, `is_active`, `item_id`, `location_id`,
  `movement_type`, `role`, `access_state`, `from`, and `to`. Only expose filters
  that serve a real screen or report. Bind all values as SQL parameters.
- Preserve current receipt semantics and matching CSV filters. CSV export
  streams all rows matching its filters; it does not use the UI page limit.
- Keep offset pagination for the current single-site product. Add cursor
  pagination only if measured collection size makes deep offsets costly.
- Fryto is not in production, so list-response shape changes do not need a
  compatibility bridge. Deploy the API and UI contract together.

The web client must stop downloading movement history just to render dashboard
counts or recent activity. Use narrow aggregate/recent queries for dashboard
read models, and paginated requests for browsable lists. Do not fetch every
page in sequence to recreate the existing unbounded snapshot.

### 2. OpenAPI and generated TypeScript client

OpenAPI remains the HTTP source of truth. The spec must include stable unique
`operationId`s, typed query parameters, request and response schemas, and the
standard error envelope. Export canonical JSON from the committed YAML as
specified by Manova's OpenAPI workflow.

Use `@hey-api/openapi-ts` with generated TypeScript types, a Fetch client, and
SDK functions. Keep the Orbit Auth refresh/retry behavior in a small injected
Fetch adapter; the SDK must not own product authentication state. Generated
operations should replace handwritten URLs and duplicated response types
incrementally. Do not hand-edit generated files.

Update the shared Manova OpenAPI guide so the required Hey API core is types,
Fetch client, and SDK. Make Zod and TanStack Query plugins optional based on
actual runtime-validation and query-cache needs. A product should not add a
second client generator or a query-state framework only to satisfy codegen.
Preserve a generated-code drift check and route/contract parity check as
automated quality gates, implemented through the repository's allowed
verification workflow.

### 3. Orbit Go reuse and Fryto architecture

- Continue using `orbit-auth/token` and `orbit-auth/authorization` as shared
  Go libraries; pin a released module before isolated product builds.
- Adopt the existing `orbit-observability` capability in the API for
  structured logs, tracing, and process lifecycle. Keep any Fiber bridge inside
  Fryto so Orbit's library does not depend on Fiber.
- Keep Fryto configuration, database connection, migration stream, pagination
  parsing, and S3 adapter in `apps/api/internal/platform`. They are product
  implementation details, not public Orbit libraries today.
- Do not create `orbit-go-common`. Promote a narrow package only after a second
  API has the same need and both consumers can agree on its stable contract.
- Keep direct handler-to-repository calls for simple CRUD. Put multi-step
  invariants and orchestration, especially movement batches and receipt file
  lifecycle, behind explicit application use cases as they change; keep Fiber
  and SQL types out of domain rules.

### 4. Documentation consolidation

Use one source of truth per concern:

| Concern | Authoritative location |
| --- | --- |
| Product scope, personas, and business rules | Fryto PRD |
| Architecture, ownership, and cross-module decisions | Ops backend architecture guide |
| HTTP paths, filters, schemas, statuses | `apps/api/openapi/openapi.yaml` |
| Package invariants and setup details | Go `doc.go` and focused API module docs |
| Deployment, secrets, backup and restore | `DEPLOYMENT.md` |
| Short product summary and links | Ops overview |

Remove repeated implementation explanations from secondary docs and replace
them with links to the authoritative section. Before removing or compressing
any existing document, compare its unique requirements and decisions with the
authoritative sources. Move unique historical material to a dated archive and
link it; never silently discard it. Keep generated docs and API schemas out of
the prose architecture document.

## Workstreams

1. **Manova contract/codegen convention:** simplify the Hey API plugin policy,
   retaining the core generator and making optional plugins need-based.
2. **Fryto API and client:** add common paging and endpoint filters, document
   every query in OpenAPI, generate and adopt typed operations, and update the
   browsable UI and dashboard reads.
3. **Fryto Go platform alignment:** integrate Orbit Observability, retain
   product-local platform adapters, and introduce application use cases only
   around non-trivial workflows.
4. **Documentation cleanup:** audit affected docs, consolidate duplicated
   material, and archive unique superseded content.

## Acceptance criteria

- Every growing or user-browsed list has bounded server paging and typed,
  documented filters; fixed option lists remain intentionally small.
- Each paginated endpoint returns the same page envelope and stable ordering.
- The UI uses server queries for long lists and obtains dashboard summaries
  without loading the entire movement ledger.
- OpenAPI fully describes operation IDs, request parameters, success/error
  payloads, and paging. Generated SDK types are the UI contract for those
  operations.
- Manova's documented Hey API policy matches the generator approach used by
  products and does not require unused runtime dependencies.
- Fryto reuses Orbit Auth and Orbit Observability without extracting a
  grab-bag common package; business rules remain module-owned.
- Docs have clear ownership, no conflicting current-state descriptions, and
  no unique requirement or decision is lost during consolidation.

## Out of scope

- Multi-site tenancy, People persistence, or changing People payroll rules.
- Direct Google Sheets synchronization.
- A general-purpose filter DSL, arbitrary sorting, or premature cursor paging.
- A shared generic Go platform module for configuration, databases, storage,
  migrations, or pagination.
- Replacing Fiber, PostgreSQL, Orbit Auth, or the approved private object store.
