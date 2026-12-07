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

## Purchase discrepancies (#622, #658, ADR-084)

Bill lines and receives raise four of the nine kinds. The rules are in
[money design section 15.1](../../../../docs/design/2026-11-26-money-domain-model.md)
(with sections 11 and 12). Expenses calls this module through the
`ReceiveDiscrepancies` port described in [expenses.md](expenses.md#purchase-discrepancy-hooks-622-658-adr-084).

### Kinds and where they are computed

| Kind | Computed in | Judged from |
| --- | --- | --- |
| `quantity_short`, `quantity_over` | `CompareQuantity` (`quantity.go`), called by `ReconcileBillLine` (`reconcile.go`) | `reconcileBillLine` (`expenses/discrepancy_reconcile.go`) |
| `price_variance` | `ComparePrice` (`quantity.go`), called by `ReconcileBillLine` | `reconcileBillLine` |
| `unbilled_receive` | `JudgeUnbilledReceive` (`unbilled.go`) | `judgeUnbilledReceipt`, `SweepUnbilledReceives` (`expenses/discrepancy_reconcile.go`) |

Opening and closing use one judgement per source: `ReconcileSource` and `reconcileSourceTx` (`reconcile.go`) make the open records of a source match the desired state. `WithinTolerance` is in `tolerance.go`. `itemTolerance` (`reconcile.go`) reads the item tolerance only. Reconciliation queries are sqlc (`queries/discrepancies.sql`).

### Tolerance and unit order

1. The billed quantity is multiplied by the factor (stock units per supplier unit) before any comparison. The adapter passes no factor, so the factor is `1` (`DefaultConversionFactor`) and the unit is the literal `unit`.
2. The converted quantity is compared with the received quantity. A percentage of the expected quantity or an absolute amount is allowed; either one passes. Without a tolerance the match must be exact.
3. The price is compared with its baseline under the same item tolerance.

### Self-close and accepted variances

- A judgement closes open records of the same source that have another kind or difference. The closing receive or bill line becomes a `resulting` ref, with `resolution_kind = 'auto_closed'`.
- An open record with the same kind and difference is kept.
- An accepted record (resolved by hand, not `auto_closed`) with the same difference is not reopened (`acceptedWithDifference`).
- Accepting a `quantity_short`, `quantity_over` or `price_variance` with `explained` needs a non-empty note. `Resolve` (`store_postgres.go`) refuses it otherwise with `ErrResolutionNoteRequired`.

### Unbilled receives

- An unbilled record is judged for a receive that is past the grace period (`UnbilledReceiveGraceDays`, 7 days), not voided, and has at least one stock line with no active link. The difference is the uncovered quantity only, summed over the uncovered lines.
- The judgement runs at once after a link (`judgeUnbilledAfterLink`), after an unlink (`judgeUnbilledAfterUnlink`), after a bill void and after a payroll entry void through its payslip (`judgeReleasedReceiptsAfterCommit`, the payslip path returns it as an after-commit step) and after a receive is voided (`reconcileVoidedReceiveAfterCommit`). Each runs after the commit and is best effort.
- A receive whose stock lines are all covered closes its record, with the bill line as the resulting ref (`finance/document_line`).
- `AgeingRunner.RunOnce` (`ageing.go`) runs `sweepUnbilled` before the overdue notifications. `internal/app/run.go` starts the runner every 24 hours, only in `ModeAll` with Postgres access, and calls `WithUnbilledSweeper(expenseStore)`. `SweepUnbilledReceives` opens records for receives past grace, with the actor `system`. It is the backstop for receives that age past grace without any change.

### Adapter

`internal/app/discrepancy_adapter.go` (`discrepancyReceiveAdapter`) implements `expenses.ReceiveDiscrepancies` over `PostgresStore`. It maps expense facts to discrepancy inputs and builds the closing refs: `finance/document_line` for a bill line, `inventory/receive_batch` for a receive. `run.go` wires it with `WithReceiveDiscrepancies`.

### Describer

`expenses/describer.go` answers `finance/document_line` and `finance/document_line_price`. A caller with finance entry access gets the bill's path (`/expenses/<id>`) and the line's label. Other callers, unknown lines and non-out bills get a restricted summary. `inventory/receive_batch` is described by inventory (`internal/modules/inventory/store_describer.go`). `expenses/expense_line`, the legacy closing ref of records closed before #658, is answered by `LegacyLineDescriber` (`expenses/describer_legacy.go`) as the bill line with the same id.

### Open choices

| Choice | Current behaviour | Where |
| --- | --- | --- |
| Source types | Quantity and price use separate source types, `document_line` and `document_line_price` | `reconcile.go` constants |
| Units and conversion | No bill-line unit or supplier conversion table. Factor is 1, unit is literal. A missing conversion does not open a record, which ADR-084 requires. Tracked in [#675](https://github.com/manovaspace/falak/issues/675) | `discrepancy_adapter.go`, `discrepancyUnit` in `discrepancy_reconcile.go` |
| No `missing_conversion` kind | Not added. ADR-084 fixes the closed set at nine kinds | money design section 15.1 |
| Unbilled reopen | Immediate on unlink, bill void and partial link. Daily sweep backs it up | `judgeUnbilledAfterUnlink`, `SweepUnbilledReceives` |
| Accepting a variance | Resolution `explained` with a required note | `Resolve`, `IsVarianceKind` (`types.go`) |
| Accepted variance reopen | Same difference is not reopened. An auto-closed one may reopen | `acceptedWithDifference` (`reconcile.go`) |
| Unbilled grace | Constant of 7 days, no per-organization override | `UnbilledReceiveGraceDays` |
| Pending receive | Quantity is skipped while a bill-first allocation is pending or failed | `ReceivedKnown` in `reconcileBillLine` |
| Payable | A short line owes the received quantity times the bill unit price. The bill total stays as billed; the shortfall is stored as `payable_reduction_minor_units` and refreshed by the reconcile ([#674](https://github.com/manovaspace/falak/issues/674)) | `payable.go`, `ReconcileBillLinesAfterCommit` |
| Tolerance scope | Per item only; category tolerance is not consulted | `itemTolerance` (`reconcile.go`) |
| Line replacement | A line keeps its id when the edit sends it, so its records stay on it. A stored line the edit drops has its open quantity and price records dismissed after the commit, with the reason `bill line removed from the bill`. | `replaceExpenseLinesTracked` and `dismissRemovedBillLinesAfterCommit` (`expenses/store_postgres.go`, `expenses/discrepancy_reconcile.go`) |
| Payslip void | Releases receipts and judges them after commit, the same way expense void does. | `VoidEntryTx`, `judgeReleasedReceiptsAfterCommit` (`expenses/payslip_finance.go`) |
| Receive visibility | A caller with `discrepancies.read` or `finance.entries.read` but no inventory receive access gets the label, status and path of a `receive_batch`, only when one of those grants covers every site the receive touched. Other callers get the restricted summary. [#679](https://github.com/manovaspace/falak/issues/679) | `inventory/store_describer.go` |
| Legacy refs | Unbilled records closed before #658 name `expenses/expense_line` with the bill line id. The describer maps it to `finance/document_line` with the same id, so the same grant decides it and the ref is not backfilled. Other `expenses` refs stay restricted. [#678](https://github.com/manovaspace/falak/issues/678) | `LegacyLineDescriber` (`expenses/describer_legacy.go`), registered in `run.go` |

### Known gaps

Deferred from #658 to the triage issues linked above:

- Closed in [#858](https://github.com/manovaspace/falak/issues/858): `expenses/describer.go`, `expenses/receive.go` and `expenses/reports_port.go` have no raw SQL. Their static statements are sqlc queries in `expenses/queries/`. The `store_*.go` files have none either (cleanup tracked in [#673](https://github.com/manovaspace/falak/issues/673) and [#821](https://github.com/manovaspace/falak/issues/821)).

### Tests

- `apps/api/internal/app/purchase_discrepancies_integration_test.go` runs the real adapter with the expenses and discrepancies stores: self-close on a second receive, replay idempotency, accepted variance with and without a note, unlink reopen (past and inside grace), a partial link, a bill void and a price re-judge on `UpdateEntry`.
- `apps/api/internal/modules/expenses/describer_bill_line_integration_test.go` covers the bill-line describer.
- `apps/api/internal/modules/discrepancies/quantity_test.go` covers tolerance and comparison.
