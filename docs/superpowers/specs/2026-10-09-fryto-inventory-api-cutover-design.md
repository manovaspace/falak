# Fryto Inventory API Cutover

**Status:** Draft for review  
**Date:** 2026-10-09  
**Scope:** Move the Inventory module from browser-local persistence to the
existing Fryto Ops Go API and PostgreSQL database.

## Intent and constraints

Fryto Ops already has a PostgreSQL-backed inventory module, Orbit Auth
integration, and product-owned role assignments. The web Inventory workflows
still read and write a browser-local `OpsState`. This cutover makes the API the
single source of truth so catalog and stock movements work consistently across
authorized users and devices.

The existing localStorage state is demo/mock data. It will not be imported into
PostgreSQL. Inventory code will stop reading and writing that state after the
API cutover. The People module remains browser-local in this slice and stays a
separate future backend module.

The current user-facing inventory rules remain authoritative: balances are
derived from immutable movements; receive, transfer, waste, consume, and adjust
retain their approved behavior; cost capture remains out of scope. Use the
existing Go/Fiber modular monolith, PostgreSQL database, OpenAPI contract,
Orbit token verifier, and shared authorization evaluator. Do not add a second
service or a generic snapshot table/API.

## Chosen approach

Start from PostgreSQL data after migrations and the explicit development seed
command. Do not automatically import browser storage and do not maintain
dual-write or offline write behavior. A disconnected or unauthorized client
must show an error and must not silently write locally.

This avoids treating mutable, per-browser demo state as trusted operational
data. It also avoids conflict resolution between local and server changes. If
legacy browser data is needed for reference, the old client bundle can be
retained during rollout; it is not a supported data migration path.

This preproduction UI and API have no external compatibility contract. The
cutover does not need adapters for browser state or unused API client methods.
Once a database migration may have been applied, preserve its data and evolve
the schema only through new sequential migrations.

## API and domain boundary

The `internal/modules/inventory` module owns catalog and stock persistence.
Handlers translate HTTP requests into module operations; PostgreSQL remains the
only inventory persistence adapter. The browser keeps inventory presentation
and existing domain calculations where they are useful, but it does not own
authoritative state or authorization.

The API must cover the workflows the UI currently exposes:

- Read categories, locations, active items, item/location thresholds, balances,
  and movement history.
- Create and update categories, locations, items, and item/location threshold
  settings through catalog-management permissions. Use soft deactivation where
  historical movements reference an entity; do not delete referenced ledger
  data.
- Record receive, consume, waste, physical-count adjustment, and transfer
  operations. A multi-item receive and the two sides of a transfer are each
  committed atomically. Validate item/location compatibility, positive input
  quantities, available balances for outbound actions, and movement-specific
  required fields inside the API.
- Derive balances from the append-only movement ledger. Never accept a client
  balance as a write.
- Attribute every movement to the verified Orbit subject. Ignore any
  client-supplied operator identity or role.

Keep stable HTTP DTOs in OpenAPI and regenerate the TypeScript client from that
contract. Preserve the product's canonical state conventions: API quantities
are numeric machine values, timestamps are ISO instants, and display
localization stays in the UI.

Every route is protected by the existing identity middleware. Catalog writes
require `inventory.catalog.manage`; operational writes require
`inventory.write`; reads require `inventory.read`. Admin, Manager, and Staff
grants remain defined by the Fryto-owned policy. UI visibility is only a
convenience; API authorization is mandatory.

## Web integration

Replace `OpsProvider`'s `loadState` / `saveState` localStorage lifecycle with an
API-backed inventory repository. It obtains the current in-memory access token
from the existing auth provider, calls same-origin `/api/v1` endpoints, and
loads catalog, balances, and movement history before marking Inventory ready.
Mutations update server state first, then refresh or reconcile the client view.

All Inventory screens use this provider/repository. They define loading, empty,
request-failure, permission-denied, and expired-session states. Mutations never
fall back to `@fryto/ops-core` localStorage. People keeps its independent provider
and storage adapter.

The Data page must not keep local-only Inventory import, reset, or reseed
actions after cutover. The database seed command is the supported development
bootstrap path; it is not a reset operation. Preserve People-specific controls
and state. Do not add a general-purpose database reset endpoint. A
server-backed Inventory backup/export can be scoped separately if operational
needs require it.

## Seed and deployment behavior

Schema migration remains explicit and separate from server startup. The
existing inventory seed command remains the only demo-data bootstrap in this
slice; extend it only as needed to provide the catalog and records required by
the UI. Make it idempotent. Normal server startup must not seed or reset data.

Compose continues to route the web app to the same Ops API. Inventory requests
use the same browser origin and authentication/session behavior as receipts and
identity.

## Out of scope

- Importing browser localStorage into PostgreSQL.
- Moving People/payroll/KPI persistence to the API.
- Offline writes, local/server synchronization, or multi-site inventory.
- Inventory costing, purchasing, receipts-to-stock integration, or analytics.
- A generic bulk database replacement or production reset API.
- Changing the approved Inventory UX, permissions, or movement rules.

## Acceptance criteria

- Inventory catalog, workflow, balance, and history screens use PostgreSQL API
  data and no longer read or write the Inventory localStorage key.
- All five stock workflows persist server-side with transactional grouping where
  required, and balances remain ledger-derived.
- Catalog and movement mutations fail closed for missing or insufficient
  permissions; operator identity always comes from the verified token subject.
- API and TypeScript contracts are generated or checked from committed OpenAPI.
- Network failures never result in local-only writes; UI exposes a recoverable
  error state.
- The development seed is explicit and repeatable. People localStorage behavior
  remains intact.
- Documentation describes the cutover, seed/bootstrap procedure, permissions,
  and removal of browser-backed Inventory state.
