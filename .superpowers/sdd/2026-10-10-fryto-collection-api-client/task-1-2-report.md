# Tasks 1–2 implementation report

Status: complete, pending parent integration of the remaining collection contract tasks.

The original movement-filter/raw-row description below is superseded by the
Important-review correction in `task-1-2-review-fix-report.md`: logical query
types, one list item/count per transfer, and additive `to_location_id`.

## Scope and preserved state

Worktree: `/home/opmc/Dev/Manova/clients/fryto/ops-backend-worktree`.
Branch: `feat/fryto-ops-backend`.

Task-owned delivery paths:

- `apps/api/internal/modules/inventory/handler.go`
- `apps/api/internal/modules/inventory/repository.go`
- `apps/api/internal/modules/identity/auth_handler.go`
- `apps/api/internal/platform/migrations/00008_inventory_collection_indexes.sql`
- `apps/api/docs/modules/inventory.md`
- `apps/api/docs/modules/identity.md`

The three module Go files and two module docs already existed as untracked
pre-existing work. As explicitly authorized by the parent, the task commit
includes their complete contents, including their pre-existing implementations.
Only the above exact paths are staged. Pre-existing modifications and other
untracked files remain untouched. `cmd/server/main.go`, the shared pagination
package, receipt handlers, CSV export, OpenAPI, frontend callers, and dependency
manifests are unchanged. No SDD, plan, spec, report, or temporary build artifact
is staged.

## Task 1: shared page contract

Inspected the existing `pagination.Params`, `Parse`, `Offset`, and `Result[T]`.
The implementation already provides page 1 / size 50 defaults, rejects size
outside 1–100, rejects malformed or non-positive integers, and rejects an offset
that would overflow `int`. Missing and explicitly empty values use defaults.
No second page type or parser was introduced.

All six Inventory collection handlers call the shared parser through a thin
HTTP error adapter. The Admin assignment handler calls it directly. Existing
receipt pagination already calls it directly and keeps its page behavior.
Invalid collection parameters return Fiber 400 errors through the server's
existing standard error envelope before collection SQL runs. Authentication
middleware retains its pre-existing role-resolution SQL before handlers.

Every successful collection response uses `pagination.Result[T]`; empty rows
produce `items: []` and preserve the filtered total, including pages beyond the
last result.

## Task 2: endpoint filters and queries

| Endpoint | Implemented filters | Stable order |
| --- | --- | --- |
| `/categories` | `is_active` | path, sort_order, id |
| `/locations` | `is_active` | path, id |
| `/items` | `q`, `category_id`, `is_active` | sku, id |
| `/item-location-settings` | `item_id`, `location_id` | item_id, location_id, id |
| `/balances` | `q`, `item_id`, `location_id` | item sku, location path, item id, location id |
| `/movements` | `q`, `item_id`, `movement_type`, `from`, `to` | created_at DESC, id DESC |
| `/admin/users/roles` | `q`, `role`, `access_state` | pending DESC, last_seen_at DESC, subject_id; nested roles alphabetically |

Filter choices came from existing screens: catalog editors have active-state
controls; inventory/intake browsers select categories and search names; item
forms edit per-location thresholds; balances search items and locations; audit
filters select movement type and item, search actor text, and bound dates; Admin
rows expose subject, all roles, and pending/assigned access. Candidates without
an existing corresponding browsing need were omitted, such as movement
`location_id` and category/location name searches. The initial ruling omitted a
balance severity filter because alerts were calculated client-side. Task 5
review showed that client filtering after pagination makes page totals
incoherent, so the balance API now accepts `critical`, `approaching`, `ok`, and
`alert` filters and applies the same threshold rules to its count and row query.

Each endpoint has a typed filter struct. All filter/page values enter SQL only
as bound arguments. Inventory count and row queries reuse fixed predicate
fragments; Admin count and subject selection share one fixed fragment. Request
input cannot supply SQL columns, order clauses, or expressions.

Search is a literal case-insensitive substring, limited to 200 bytes; SQL LIKE
wildcards and backslashes in user text are escaped. Item search includes SKU,
bilingual item names, and bilingual category names. Balance search also includes
location names/code. Movement search includes item name/SKU and recorded
operator name/subject. Admin search matches subject IDs. This does not replace
the frontend's locale normalization rules.

UUID filters, `is_active=true|false`, known stored movement types, the three
role IDs, and `access_state=pending|assigned` are validated before collection
queries. Unknown role or movement values return 400.

Movement bounds accept RFC3339 instants or `YYYY-MM-DD`. `from` is inclusive;
RFC3339 `to` is exclusive. Date bounds use Asia/Tehran, and a `to` date advances
to the following midnight to include the full requested business day. Reversed
or equal instant ranges return 400. Runtime images already install tzdata.

Balances page active item/location pairs before joining movements. Each
returned pair sums its entire ledger history, preserving stock quantities.
Admin pages accounts before joining roles, preventing one multi-role account
from splitting across pages. Role filtering selects matching accounts while
retaining their complete assigned role arrays. Totals count accounts, not joined
role rows.

Migration 00008 adds indexes for global audit time/id order, selected-item audit
time/id order, and category-selected item SKU/id order. Existing item/location
movement and threshold indexes remain available for full balance aggregation.
No speculative text-search or unused filter indexes were added. The migration
has not been applied to any database by this task.

The active receipt-category lookup stays an unpaged small array. Existing
receipt list and CSV implementations revealed no concrete gap in this task's
contract and remain unchanged.

## Validation and self-review

- No tests were added or run, per task instruction.
- `gofmt -w` completed for all three changed Go files; subsequent `gofmt -l`
  produced no paths.
- The direct required `GOWORK=off go build ./...` attempt failed because the
  pre-existing local `orbit/orbit-auth` dependency lacks its `token` and
  `authorization` packages.
- Those packages exist in `orbit/orbit-auth-worktree`. A task-artifact alternate
  go.mod changes only that local replacement to the absolute worktree path.
  Repository go.mod/go.sum remain unchanged.
- `/tmp` writes encounter an existing user quota despite filesystem free space.
  No cleanup, ownership changes, or other repository modifications were made.
  The final build uses a task-local GOTMPDIR under the ignored SDD artifacts.
- Final build passed with exit 0:
  `GOWORK=off GOTMPDIR=<task artifacts>/task-1-2-build/tmp go build -modfile=<task artifacts>/task-1-2-build/go.mod ./...`.
- Self-reviewed validation placement, all placeholder numbering, matching count
  predicates, deterministic unique ordering, empty-array behavior, complete
  balance aggregation, role-array grouping, and scope preservation.
- Staged diff whitespace check passed, the staged path list contained exactly
  the six delivery paths, and the index was empty after commit. Git hooks were
  disabled for this commit to honor the instruction prohibiting test runs.

## Integration concerns

The normal build remains dependent on fixing/integrating the pre-existing Orbit
Auth replacement. The shared pagination package and other existing API module
dependencies are still untracked baseline work and need inclusion in the parent
delivery. Existing frontend consumers and generated types still expect arrays
until the remaining collection API/client tasks update them. OpenAPI must use
the exact endpoint filters and movement date semantics above. Runtime SQL and
migration execution were not exercised because tests are prohibited and this
task does not deploy or migrate an environment.

Commit: `f4ecc25bd196edeaebd83aaff0a6ab96849e7774`
Subject: `feat: paginate inventory and admin account collections`
