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
