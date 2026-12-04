# Discrepancies module

`internal/modules/discrepancies` owns cross-module mismatch records, tolerance
rules, source-based self-closing, and the discrepancy inbox API
([ADR-084](../../../../docs/decisions/084-discrepancies.md)).

## Ownership

- Schema `discrepancies` holds three tenant-isolated tables under forced
  row-level security (`app.org_id`):
  - `discrepancies.discrepancies`: persistent records across the nine closed
    kinds (`quantity_short`, `quantity_over`, `price_variance`,
    `unbilled_receive`, `cash_over_short`, `settlement_mismatch`,
    `reconciliation_difference`, `cheque_bounced`, `asset_count_difference`),
    status (`open|resolved|dismissed`), optional `site_id` referencing
    `structure.sites` (nullable for org-level accounts), expected/actual/difference/unit,
    `detected_at`, `assigned_role`, optional `assignee_subject` and `due_on`,
    and resolution fields (`resolution_kind`, `resolution_note`,
    `resolved_by_subject`, `resolved_at`).
  - `discrepancies.discrepancy_refs`: one or more `source` references and zero
    or more `resulting` references (`refs.Ref`).
  - `discrepancies.tolerances`: per-item or per-category percent and/or
    absolute thresholds with unit.
- `discrepancies` is core cross-module infrastructure (not gated on a module
  entitlement), matching `identity`, `structure`, and `parties`.
- Default owner roles per kind (`DefaultOwnerRole`) are defined in code:
  - `supervisor`: `quantity_short`, `quantity_over`, `unbilled_receive`
  - `accountant`: `price_variance`, `settlement_mismatch`, `reconciliation_difference`, `cheque_bounced`
  - `site_manager`: `cash_over_short`, `asset_count_difference`
- Permissions registered in the catalog:
  - `discrepancies.read` (org or site scoped; list, summary, and detail)
  - `discrepancies.resolve` (org or site scoped; resolve and dismiss, implies `discrepancies.read`)
  - Granted by default to `developer`, `owner`, `admin`, and `site_manager`.

## Tolerance & Lifecycle Rules

- `WithinTolerance(expected, actual, tol)` uses exact rational arithmetic:
  - Returns `true` when `expected == actual`.
  - When neither `percent` nor `absolute_amount` is set, any non-zero difference returns `false`.
  - When both `percent` and `absolute_amount` are set, returns `true` when `|actual - expected|` is within either allowance.
- Status transitions:
  - `open` → `resolved` requires non-empty `resolution_kind` (and optional note / `resulting_refs`).
  - `open` → `dismissed` requires non-empty `reason` (stored in `resolution_note`).
  - `resolved` and `dismissed` are terminal; further resolve or dismiss attempts return `409 Conflict` (`discrepancy_already_closed`).
- Self-closing: `CloseBySource` / `CloseBySourceTx` closes only `open` discrepancies matching that source `refs.Ref`, attaches `closingRef` as a `resulting` ref with `resolution_kind = 'auto_closed'`, and is idempotent when called repeatedly.

## Ports & Boundaries (ADR-052, ADR-082)

- Other modules never query `discrepancies.*` SQL directly; they call `discrepancies.Port` (`Open`, `OpenTx`, `CloseBySource`, `CloseBySourceTx`, `Resolve`, `Dismiss`, `Reassign`).
- `discrepancies` never queries another module's tables directly; optional cross-module reference summaries use `refs.Describer`, recipient lookup uses `discrepancies.RecipientResolver` (backed by `identity`), and notifications use `discrepancies.Notifier` (backed by `notifications`).

## Notifications & Ageing

- Opening a discrepancy notifies active, non-expired members who may resolve it at that site (`discrepancies.resolve` covering `site_id`), or the explicit `assignee_subject` when set. `OpenTx` passes `database.WithTx` to `Notifier.Notify` so rolled-back transactions leave no phantom notifications.
- Reassigning an open discrepancy notifies the new `assignee_subject` or active holders of the new `assigned_role` covering that site.
- `AgeingRunner` runs every 24h (matching `identity.ExpiryRunner`) across organizations and emits `discrepancy_overdue` notifications for open discrepancies with `due_on < current_tehran_date`, deduplicated per day via `dedup_key = "discrepancy_overdue:<id>:<YYYY-MM-DD>"`.

## API Routes

| Method | Path | Permission | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/v1/discrepancies` | `discrepancies.read` | Paginated inbox filtered by `status`, `kind`, `site_id`, `module`, `assignee`, `due`, `due_before`, `overdue` |
| `GET` | `/api/v1/discrepancies/summary` | `discrepancies.read` | Open counts per module and per site within caller's site scope |
| `GET` | `/api/v1/discrepancies/:id` | `discrepancies.read` | Fetch one discrepancy with `source_refs` and `resulting_refs` (site-checked) |
| `POST` | `/api/v1/discrepancies/:id/resolve` | `discrepancies.resolve` | Resolve an open discrepancy with `resolution_kind` (site-checked) |
| `POST` | `/api/v1/discrepancies/:id/dismiss` | `discrepancies.resolve` | Dismiss an open discrepancy with required `reason` (site-checked) |
| `POST` | `/api/v1/discrepancies/:id/reassign` | `discrepancies.resolve` | Reassign an open discrepancy to a role or subject (site-checked) |

## Purchase discrepancies (#622, ADR-084)

Bill lines and receives raise four of the nine kinds. The rules are in
[money design section 15.1](../../../../docs/design/2026-11-26-money-domain-model.md)
(with sections 11 and 12). Expenses calls this module through the
`ReceiveDiscrepancies` port described in [expenses.md](expenses.md#purchase-discrepancy-hooks-622-adr-084).

### Kinds and where they are computed

| Kind | Computed in | Opened from |
| --- | --- | --- |
| `quantity_short`, `quantity_over` | `CompareQuantity` (`quantity.go`), called by `ReconcileBillLine` (`reconcile.go`) | `reconcileBillLine` (`expenses/discrepancy_reconcile.go`) |
| `price_variance` | `ComparePrice` (`quantity.go`), called by `ReconcileBillLine` | `reconcileBillLine` |
| `unbilled_receive` | `OpenUnbilledReceive` (`unbilled.go`) | `SweepUnbilledReceives` (`expenses/discrepancy_reconcile.go`) |

Closing is in `ReconcileSource` and `reconcileSourceTx` (`reconcile.go`), and in `CloseUnbilledReceive` (`unbilled.go`). `WithinTolerance` is in `tolerance.go`. `itemTolerance` (`reconcile.go`) reads the item tolerance only.

### Tolerance and unit order

1. The billed quantity is multiplied by the factor (stock units per supplier unit) before any comparison. The adapter passes no factor, so the factor is `1` (`DefaultConversionFactor`) and the unit is the literal `unit`.
2. The converted quantity is compared with the received quantity. A percentage of the expected quantity or an absolute amount is allowed; either one passes. Without a tolerance the match must be exact.
3. The price is compared with its baseline under the same item tolerance.

### Self-close and accepted variances

- A judgement closes open records of the same source that have another kind or difference. The closing receive or bill line becomes a `resulting` ref, with `resolution_kind = 'auto_closed'`.
- An open record with the same kind and difference is kept.
- An accepted record (resolved by hand, not `auto_closed`) with the same difference is not reopened (`acceptedWithDifference`).
- Accepting a `quantity_short`, `quantity_over` or `price_variance` with `explained` needs a non-empty note (`Resolve`, `store_postgres.go`).

### Daily unbilled sweep

- `AgeingRunner.RunOnce` (`ageing.go`) runs `sweepUnbilled` before the overdue notifications.
- `internal/app/run.go` starts the runner every 24 hours, only in `ModeAll` with Postgres access, and calls `WithUnbilledSweeper(expenseStore)`.
- For each organization, `SweepUnbilledReceives` (expenses) opens records for receives with `received_at` at or before `asOf` minus 7 days (`UnbilledReceiveGraceDays`), that are not voided and have an uncovered stock line. The actor is `system`. Opening is idempotent.
- The discrepancies package also defines `UnbilledGraceDays` (`unbilled.go`). The sweep does not read it.

### Adapter

`internal/app/discrepancy_adapter.go` (`discrepancyReceiveAdapter`) implements `expenses.ReceiveDiscrepancies` over `PostgresStore`. It maps expense facts to discrepancy inputs and builds the closing refs. `run.go` wires it with `WithReceiveDiscrepancies`.

### Open choices

| Choice | Current behaviour | Where |
| --- | --- | --- |
| Source types | Quantity and price use separate source types, `document_line` and `document_line_price` | `reconcile.go` constants |
| Units and conversion | No bill-line unit or supplier conversion table. Factor is 1, unit is literal | `discrepancy_adapter.go`, `discrepancyUnit` in `discrepancy_reconcile.go` |
| Accepting a variance | Resolution `explained` with a required note | `Resolve`, `IsVarianceKind` (`types.go`) |
| Accepted variance reopen | Same difference is not reopened. An auto-closed one may reopen | `acceptedWithDifference` (`reconcile.go`) |
| Unbilled grace | Constant of 7 days, no per-organization override | `UnbilledReceiveGraceDays` |
| Pending receive | Quantity is skipped while a bill-first allocation is pending or failed | `ReceivedKnown` in `reconcileBillLine` |
| Tolerance scope | Per item only; category tolerance is not consulted | `itemTolerance` (`reconcile.go`) |

### Known gaps

Not done in #622. Tracked in manovaspace/falak issue #658, except where noted.

- Integration tests for self-close on a second receive and on replay are not written. Only `quantity_test.go` exists.
- Reconciliation SQL is raw SQL (`openBySourceSQL`, `acceptedSQL` in `reconcile.go`). `AGENTS.md` asks for sqlc.
- No describer for `document_line` or `document_line_price`. The expenses describer has no case for them. `receive_batch` is described by inventory (`internal/modules/inventory/store_describer.go`).
- `UpdateEntry` (`expenses/store_entries.go`) does not re-judge price. `UpdateExpense` does.
- `UnlinkReceipt` does not reopen `unbilled_receive`. The next daily sweep does, and only if the receive is past the 7-day grace.
- A missing conversion does not open a discrepancy, because there is no conversion table.
- Nothing has been compiled or tested yet (manovaspace/falak issue #656).

Found while writing, not in the list above:

- `LinkReceipts` closes the unbilled record of each linked receive (`closeUnbilledAfterCommit`), even when other stock lines of that receive stay uncovered. `SweepUnbilledReceives` sums all lines of the receive, so a later sweep reopens it with the full quantity.
- The unbilled close uses the closing ref `expenses/expense_line`, while bill-line refs use `finance/document_line`.
- The daily sweep runs only in `ModeAll`.
- `ErrResolutionNoteRequired` says the note is required for `written_off` and `dismissed` only. An `explained` variance also needs one.
