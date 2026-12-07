# Reports module

`internal/modules/reports` computes profit and loss by nature, cash per money account, and grouped totals from posted finance entries, payments, transfers, and optional sales day closes (Money doc §3, §16, §27.1; IAM doc §7).

## Ownership & boundaries (ADR-052)

- `reports` owns no SQL tables and never queries `expenses.*`, `sales.*`, `structure.*`, `parties.*`, `rates.*`, or `identity.*` tables directly (`internal/modules/boundary_test.go` enforces this).
- Cross-module reads go through Go port interfaces defined in `internal/modules/reports/ports.go` and wired in `internal/httpapi/routes.go`:
  - `FinanceReader` (`expenses/reports_port.go`): posted entries (`in`, `out`, `transfer`, `reversal`) with category natures, entry-level site allocations, current valuation snapshots, recorder/person names, derived money-account balances, and configured valuation units.
  - `SalesReader` (`sales/reports_port.go`): optional day-close status counts and channel revenue totals when the `sales` entitlement is enabled.
  - `StructureReader` (`structure`): active/inactive organization sites for site label resolution.

## Endpoints

All routes live under `/api/v1/reports/*`, require the `finance` module entitlement (`403 module_not_enabled` when disabled), and require `reports.read` (`org` or `site` scope via `MiddlewareAnyScopedAcrossSites`):

| Method | Path | Query params | Description |
| --- | --- | --- | --- |
| `GET` | `/api/v1/reports/profit-and-loss` | `from`, `to`, `site`, `unit`, `format` | Fixed P&L by nature, food/labor cost %, outside-profit cash flows, valuation warnings, and optional `sales_summary` |
| `GET` | `/api/v1/reports/profit-and-loss.csv` | `from`, `to`, `site`, `unit` | CSV export of the P&L report |
| `GET` | `/api/v1/reports/cash` | `at`, `site`, `unit`, `format` | Derived cash balance per money account at `at` (or current), in the account currency only (IRR minor units) |
| `GET` | `/api/v1/reports/cash.csv` | `at`, `site`, `unit` | CSV export of cash balances (same currency-only rule) |
| `GET` | `/api/v1/reports/totals` | `group_by`, `from`, `to`, `site`, `unit`, `format` | Grouped totals by `site`, `category`, `recorder`, or `nature` |
| `GET` | `/api/v1/reports/totals.csv` | `group_by`, `from`, `to`, `site`, `unit` | CSV export of grouped totals |

- Date filters (`from`, `to`, `at`) accept `YYYY-MM-DD` (interpreted in `Asia/Tehran`, with `to` treated as end-of-day exclusive on period queries and `at` treated as end-of-day inclusive on cash queries) or RFC 3339 instants.
- On profit-and-loss and totals, `unit` defaults to `TOMAN` (exact `IRR / 10`), accepts `IRR` (minor units), or any reference unit configured for the organization (e.g. `USD`, `GOLD_18K_GRAM`). Reference-unit reports sum stored `equivalent_amount` snapshots directly without recomputing from current rates, and count entries with stale or missing snapshots in `valuation_warnings`.
- The cash report is currency-only. `unit` may be omitted or set to `IRR` or `TOMAN` (case-insensitive); any other value, including a reference unit such as `USD`, returns `400 unit_not_supported` with the message "The cash report shows money in the account currency only." A cash count is not a valuation, so the cash report never converts to a reference unit.
- `reports.read` (org-wide or site-scoped) also reads `GET /api/v1/reference-units`, so the report unit switch works for a reports-only role. It does not grant `GET /api/v1/rate-quotes` or other finance reads.

## Profit & loss rules (Money doc §3)

- Fixed sections: `sales` (`in`), `sales_refunds` (`sales`, `out`), `net_sales`, `cost_of_sales` (`out`, offset by `in` supplier refunds), `gross_profit`, `staff`, `operating`, `operating_profit`, `other_income`, `tax`, `net_profit`.
- Tenant categories appear as rows inside each section; behavior depends only on the closed `nature` and entry `type`.
- `food_cost_percent = (cost_of_sales / net_sales) * 100` and `labor_cost_percent = (staff / net_sales) * 100` (2 decimal places, `null` when `net_sales <= 0`).
- Outside-profit entries (`assets`, `owner`, `financing`, `held_for_others`, `transfer`) never alter `net_profit` and are summarized under `outside_profit`.
- Reversal entries (`type = 'reversal'`) negate the effect of the reversed original entry. Unposted `draft` and `void` entries are excluded.

## Access & masking (IAM doc §6, §7)

- **Site scope:** Callers with site-scoped `reports.read` receive only entries, accounts, and day closes within their granted sites (org-wide records with `site_id = NULL` are excluded). Querying another site explicitly with `?site=` returns `403 forbidden`.
- **Payroll masking:** Callers lacking `people.payroll.read` still receive section and category aggregates (`staff.total`, `staff.rows`), while per-person breakdowns (`staff.by_person`) are omitted (`staff.payroll_masked = true`) and `totals?group_by=recorder` folds payroll entries into a single `masked:payroll` bucket without exposing individual recorders.

## Report source flag (ledger, ADR-088 slice 4)

- The tenant flag `reports.source` is the row `ledger.report_settings.report_source` (migration `00105`). Values: `entries` (default; a missing row also reads `entries`) and `ledger`. Any other stored value reads as `entries`.
- `entries` is the entry-based path described above. `ledger` computes the same report shapes from the posted journal (`ledger.journal_entries` and `ledger.journal_lines`), read through the `LedgerReader` port (`ledger/store/report_reads.go`). Routes, parameters and JSON are unchanged.
- On the `ledger` path, amounts, natures (through the chart in `ledger/report_accounts.go`), entry type (`in` when the nature line is a credit, `out` when a debit), sites, transfers, reversal pairing (a reversal and the entry it reverses are both dropped, as are superseded versions and voided entries) and money-account balances come from journal lines.
- The journal does not carry category, recorder, person name, site allocations or valuation snapshots. Those stay on the entries port and are joined by entry id (`EntriesFromJournal`). Category and recorder totals therefore still depend on the entries port.
- Balance views (`reports.AccountBalances`, `SiteBalances`, `PartyBalances`) are read-only functions over the journal. Debit minus credit is the net: positive is a debit balance. Money accounts read as in minus out, the same sign as the entry-based cash report.
- Parity: `TestLedgerReportParityOnFrytoFixture` (integration, needs `FALAK_TEST_DATABASE_URL`) compares every report body from both paths on the Fryto fixture. `TestEntriesFromJournalMapsNaturesAndSigns` and related tests cover the mapping without a database.
- No API writes the flag yet. Switching it is an operator database change until an owner-facing setting is designed.
