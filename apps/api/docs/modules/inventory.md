# Inventory module

`internal/modules/inventory` owns the catalog, locations, stock
thresholds, immutable movement ledger, and derived balances. Item logos
(`internal/modules/itemlogos`) are catalog art served from object storage. Since
migration `00018` the module owns schema `inventory`, and every query qualifies
`inventory.<table>`. The module does not own connection setup, auth, expense
tables, or server startup migrations.

Every catalog, location, threshold, reason, balance and movement query is
filtered by the request's `org_id`, and every insert writes it. The store reads
the organization with `tenancy.MustOrg(ctx)`: authenticated requests get it from
the Orbit access token (or the configured fallback), while `cmd/seed` and the
demo seed add it explicitly with `tenancy.WithOrg`. Transactions open through
`database.BeginTx`, which sets `app.org_id` before any statement runs. A row in
another organization is invisible and by-id access returns `ErrNotFound`.

Item logos store new uploads under `<org_id>/item-logos/<slug>.svg`. A legacy
`item-logos/<slug>.svg` object stays readable through `inventory.items`: the
logo route asks the item row which organization owns the slug and only falls
back to the shared key for that organization. Existing objects are never moved.

## Service shape

`cmd/inventory` runs inventory and item logos as their own process with its own
database connection and object-storage configuration. Its public routes are the
inventory and `/api/v1/item-logos/:slug` routes below; it does not serve
identity, admin, expense or auth routes. Identity roles and display names come
through the identity client port: `IDENTITY_MODE=inproc` (the default) reads the
identity tables in-process, and `IDENTITY_MODE=http` calls the identity
service's internal API with `IDENTITY_URL` and `IDENTITY_INTERNAL_TOKEN`.
`cmd/all` keeps every module in one process and always uses the in-process
strategy. Because the web app talks to one API base URL, the split processes
still need a gateway or route table at the edge; deployments keep using
`cmd/all` until one exists. The environment contract and the
`inventory-schema-rollback` are in [migrations.md](../migrations.md).

## HTTP contract

All routes are under `/api/v1` and require a verified Orbit access token.

[OpenAPI](../../openapi/openapi.yaml) is the HTTP source of truth;
[route registration](../../internal/modules/inventory/handler.go) names each
required permission. Public DTOs do
not contain client-supplied roles, operator identities, or cost data. The
verified Orbit subject is the only movement actor.

### Collection behavior

Inventory GET collections use the [shared pagination contract](../../internal/platform/pagination/pagination.go)
described in OpenAPI. Invalid page values and overflowing offsets return the
standard 400 envelope before list SQL.
An empty page returns `items: []` with the full filtered total.

Filters reflect the catalog active-state controls, item/category browser,
per-location threshold editor, balance search, and audit type/item/actor/date
controls. Categories accept `is_active`; locations accept `is_active`, `q`, and
`sort`; items accept `q`, `category_id`, `is_active`, `status`, and `sort`;
item-location settings accept `item_id` and `location_id`; balances accept `q`,
`item_id`, and `location_id`; movements accept `q`, `item_id`, `movement_type`,
`from`, and `to`. UUIDs, booleans, sort values, status values, movement types,
and dates are validated before list SQL; an unknown `sort` or `status` is a 400.
Search is a case-insensitive `search_norm` substring (maximum 200 bytes; `fryto_norm` before 00036),
including both stored languages and their Arabic/Persian letter and digit
forms. Movement search also matches the recorded operator name/subject and the
identity display name, which is resolved through the identity client port
rather than a join against `identity.access_subjects`.

Location-scoped roles narrow reads that span locations. `balances`, `movements`
and `item-location-settings` ask the identity port for the locations where the
principal holds the route's read permission and add one `location_id = ANY(...)`
predicate; they never call `Check` per row. A transfer matches when either its
source or destination is allowed. An explicit `location_id` outside the
principal's scope is 403. Writes check the permission on every location the
request names, so a transfer needs it on both source and destination.
Organization-wide grants keep the old unfiltered behavior.

`GET /items` sorts by `name_asc`, `name_desc`, `stock_desc`, or `stock_asc`,
where stock is the item's total across active locations, and filters by
item-level `status`: `out` when the total is at or below zero, `low` when it is
positive and at or below the item's own `min_threshold`, matching the previous
inventory screen. Per-location `item_location_settings` overrides apply only to
the balances endpoint and never inflate the item-level threshold. The response
adds `status_counts` (`all`, `low`, `out`) for the
current search and category filters; it ignores the status filter and page
bounds so the filter chips keep stable numbers. `GET /locations` sorts by
`name_asc`, `name_desc`, `items_desc`, or `items_asc`, where items counts the
distinct items with a non-zero stock balance at the location. Every new sort
ends with the row id so paging is deterministic.

Movement `from` is inclusive and `to` is exclusive for RFC3339 instants.
`YYYY-MM-DD` bounds use Asia/Tehran; a `to` date includes the entire business
day. Reversed or empty instant ranges return 400.

Movement filtering uses the audit UI's logical `movement_type` values:

| Filter | Stored ledger types selected |
| --- | --- |
| `intake` | `INBOUND` |
| `transfer` | `TRANSFER_OUT`, with its paired destination resolved |
| `usage` | `OUTBOUND`, `CONSUME` |
| `waste` | `WASTE` |
| `adjust` | `ADJUSTMENT` |

`GET /movements` pages displayed operations. Each transfer is one item, represented
by its `TRANSFER_OUT` row; `TRANSFER_IN` rows are never separate list items.
`total` and `page_size` count operations, including when no type filter is set.
The response item's `movement_type` retains the stored ledger discriminator and
signed `quantity`. A transfer additionally includes `to_location_id` (UUID),
resolved from its paired incoming row in the full ledger using batch/item IDs,
or reference/item IDs for legacy rows without a batch. This lookup is independent
of date/search filters and page bounds. The outgoing row's `location_id` is the
source; clients use `to_location_id` directly instead of searching another page
for a `TRANSFER_IN` row. The extra field is omitted on non-transfer items.
The movement batch write response continues to return its complete ledger rows.

SQL parameters bind all values and page bounds; count and row queries share
predicates and ordering includes unique IDs. Balances page active item/location
pairs before summing their complete ledger history. The active expense-category
option lookup remains a small unpaged array. OpenAPI and the generated client
must describe and consume these page responses in the collection contract slice.

## Application and persistence boundary

`Handler.CreateMovementBatch` decodes the HTTP body and maps module errors to
HTTP responses. It calls `MovementBatchApplication.Create` with
`c.UserContext()` and the verified Orbit subject. The application validates the
command and actor, hashes the unchanged request payload, and prepares the full
ledger write through a small transaction read contract. Storage compatibility,
physical-count deltas, supported precision, and stock availability rules contain
no Fiber or SQL details. Catalog CRUD and read handlers continue to call `Store`
directly.

`Store.recordMovementBatch` owns the database transaction, request reservation
and replay, append-only inserts, and commit/rollback. Its transaction adapter
locks all sorted item IDs, reads active item/category requirements, then locks
all sorted location IDs before workflow reads and validation. The application
prepares rows in request order and checks their running balances before the
repository inserts any ledger rows. An identical retry returns the original
batch without rerunning catalog and balance validation; a different payload or
actor keeps the existing conflict behavior.
Every persistence call receives the application caller's context.

## Movement invariants

- Balances are sums of the append-only `stock_movements` ledger. They are never
  accepted as a write.
- Every command includes a stable client `request_id`. The API stores its
  payload hash and actor so an identical retry returns its original result;
  reusing that ID with a different request or actor returns `409`.
- The API locks affected item and location rows in sorted ID order before
  validating balances. This serializes concurrent writes for an item and avoids
  deadlocks from inconsistent lock ordering.
- Receive allocations and paired transfer entries commit as one database
  transaction. Validation failure leaves no partial movement rows.
- Waste and consume cannot overdraw a location. Adjustments accept a
  non-negative physical count and record the difference from the current
  ledger-derived balance. Waste reason codes are validated and persisted with
  each ledger row.
- Catalog rows use soft deactivation. Categories with active child categories
  or active items cannot be deactivated; locations with active children or
  non-zero balances cannot be deactivated.

## Data and migrations

Inventory tables and extensions are owned by the sequential Goose migration
stream. Migrations 00004–00006 extend the catalog, preserve existing category
and item IDs while adding UI category slugs, and add idempotent movement batches
and reason codes. They do not rewrite earlier migrations. The API refuses to
serve when migrations are missing; it never creates schema or seeds data at
startup. Migration 00008 adds indexes for ledger time/id pages, item-specific
ledger pages, and category-specific SKU/id item pages. Migration 00018 moves the
inventory tables into schema `inventory`; the store and sqlc queries use the
qualified names, so `search_path` is not a dependency.

`go run ./cmd/seed` is an explicit, idempotent development bootstrap. It is not
a reset command and it never imports browser localStorage. The Inventory UI
uses the API as its only persistence adapter. People is API-backed too: one
versioned document per organization in `people.org_state`.

## Bill-first purchase consumer (`#620`, ADR-082)

- **Port.** `Store.ValidateReceive` (`internal/modules/inventory/receive.go`) is read-only: item and category active, location active, item storage requirement compatible with the location's capability. It returns the refusal code and the location's site.
- **Consume.** `ApplyPurchaseEvent` handles `finance.purchase.posted` and `finance.purchase.voided`. One envelope is one transaction: `inbox.Claim` on `inventory.processed_events` first, then for each allocation a receive batch with `request_id` = the deterministic UUIDv5 from `internal/platform/refs`, one inbound movement, one `inventory.links` row (`receive_batch` matches `expense_line`) and the outcome event. A refused allocation writes no batch and emits `inventory.receive.refused` with the code. A replayed envelope, or an allocation whose `request_id` already has a batch, writes nothing.
- **Void.** `finance.purchase.voided` writes a tombstone per line to `inventory.voided_purchase_lines` and sets `unlinked_at` on the line's links (`unlinked_reason = bill_voided`). It never changes a batch or a movement. A posted event that arrives after the void records nothing for a tombstoned line.
- **Ordering.** Both consumers take the advisory lock `inventory.purchase:<org>:<bill>` (`pg_advisory_xact_lock`) before they claim the envelope, so a posted and a void event for one bill serialize.
- **Allocation index.** The index is the position in the event's allocation list; client values are not read.
- **Ledger.** Receive batches write their movement through `appendLedgerTx`, the same writer the manual receive path uses (operator display name, batch reference, exact quantity). Plan item limits do not apply to a receive: it adds no item.
- **Wiring.** `internal/app/purchase_consumers.go` subscribes the consumer in `all` and `inventory` modes. The outbox relay runs in `inventory` mode too, so outcome events leave that process.
- **Inbox.** `internal/platform/inbox` owns the claim; `internal/platform/outbox/envelope.go` builds the cross-module envelope (`metadata.org_id`, `metadata.actor_subject`, `metadata.schema = v1`).

## Receive first: supplier and invoice later (`00094_receive_first.sql`, `#621`, ADR-082)

- **Request.** `POST /api/v1/movements/batches` with `action: receive` accepts `supplier_party_id` (optional) and `invoice_later` (optional). Both are refused on every other action. The supplier must be an active party with the `supplier` role; the check goes through the `SupplierDirectory` port (`internal/modules/inventory/supplier.go`, adapted in `internal/httpapi/supplier_port.go`). Inventory never reads the parties tables.
- **Picker.** `GET /api/v1/inventory/suppliers?q=&limit=` lists active suppliers by name, for a holder of `inventory.receive`. It returns `id` and `name` only.
- **Answer.** A receive answer carries `supplier: { name }` and `invoice_later`. No party identifier, payment detail or price is in the answer.
- **Replay.** A request whose `request_id` is already recorded answers the original batch (same body, else 409) before the supplier is checked, so a supplier deactivated after the first call does not refuse the replay.
- **Event.** An invoice-later receive writes `inventory.receive.recorded` in the same transaction as its stock, with the batch as correlation id and no `expense_id`. Its payload is `batch_id`, `site_id`, `supplier_party_id`, `received_at` and the stock rows. Finance tells it from a bill-first outcome by the missing `expense_id`.
- **One site.** Every row of an invoice-later receive must sit on one site; a split receive is refused with `invalid_request` (400) before stock moves.
- **Columns.** `inventory.inventory_movement_batches` gains `supplier_party_id` (plain uuid, no foreign key) and `invoice_later` (`CHECK` that it implies `action = 'receive'`).
- **Describer.** `DescribeMany` answers `inventory` / `receive_batch` refs with a label, `received` or `awaiting_invoice`, and the movements path. A caller with `inventory.receive` or `movements.read.all` gets the full label with the line count. A caller with `discrepancies.read` or `finance.entries.read` gets only the date label (`Receive · <date>`), the status and the path, and only when one of those grants covers every site the batch moved stock into (a batch with no stock movement is visible to an organization-wide grant only). Every other caller gets the restricted summary. The summary never shows quantities, items or the supplier (#679).
