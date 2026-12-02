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
| `GET` | `/api/v1/reports/cash` | `at`, `site`, `format` | Derived cash balance per money account at `at` (or current), in IRR minor units |
| `GET` | `/api/v1/reports/cash.csv` | `at`, `site` | CSV export of cash balances |
| `GET` | `/api/v1/reports/totals` | `group_by`, `from`, `to`, `site`, `unit`, `format` | Grouped totals by `site`, `category`, `recorder`, or `nature` |
| `GET` | `/api/v1/reports/totals.csv` | `group_by`, `from`, `to`, `site`, `unit` | CSV export of grouped totals |

- Date filters (`from`, `to`, `at`) accept `YYYY-MM-DD` (interpreted in `Asia/Tehran`, with `to` treated as end-of-day exclusive on period queries and `at` treated as end-of-day inclusive on cash queries) or RFC 3339 instants.
- `unit` defaults to `TOMAN` (exact `IRR / 10`), accepts `IRR` (minor units), or any reference unit configured for the organization (e.g. `USD`, `GOLD_18K_GRAM`). Reference-unit reports sum stored `equivalent_amount` snapshots directly without recomputing from current rates, and count entries with stale or missing snapshots in `valuation_warnings`.

## Profit & loss rules (Money doc §3)

- Fixed sections: `sales` (`in`), `sales_refunds` (`sales`, `out`), `net_sales`, `cost_of_sales` (`out`, offset by `in` supplier refunds), `gross_profit`, `staff`, `operating`, `operating_profit`, `other_income`, `tax`, `net_profit`.
- Tenant categories appear as rows inside each section; behavior depends only on the closed `nature` and entry `type`.
- `food_cost_percent = (cost_of_sales / net_sales) * 100` and `labor_cost_percent = (staff / net_sales) * 100` (2 decimal places, `null` when `net_sales <= 0`).
- Outside-profit entries (`assets`, `owner`, `financing`, `held_for_others`, `transfer`) never alter `net_profit` and are summarized under `outside_profit`.
- Reversal entries (`type = 'reversal'`) negate the effect of the reversed original entry. Unposted `draft` and `void` entries are excluded.

## Access & masking (IAM doc §6, §7)

- **Site scope:** Callers with site-scoped `reports.read` receive only entries, accounts, and day closes within their granted sites (org-wide records with `site_id = NULL` are excluded). Querying another site explicitly with `?site=` returns `403 forbidden`.
- **Payroll masking:** Callers lacking `people.payroll.read` or `people.manage` still receive section and category aggregates (`staff.total`, `staff.rows`), while per-person breakdowns (`staff.by_person`) are omitted (`staff.payroll_masked = true`) and `totals?group_by=recorder` folds payroll entries into a single `masked:payroll` bucket without exposing individual recorders.
