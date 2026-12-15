# MCP Server-Side Aggregation, Uniform Filtering, and Consistency Design

**Date:** 2026-12-15  
**Status:** In Progress  
**Issue:** [manovaspace/falak#1403](https://github.com/manovaspace/falak/issues/1403)  
**Scope:** `apps/api/internal/modules/mcp/` and supporting read/report ports in `expenses`, `reports`, `inventory`, `assets`, `sales`, `discrepancies`, `parties`, and `people`

---

## 1. Context and Problem Statement

Falak's MCP server (`apps/api/internal/modules/mcp/`) is already strong on authentication, RBAC, site/location scoping, sensitivity masking (`payroll`, `party_sensitive`, `inventory_cost`, `assets_cost`), Jalali date normalization, untrusted-data framing, and append-only auditing (`identity.mcp_audit`).

However, its **query, filtering, and aggregation layer** is uneven across modules. Whenever a user asks a question that requires grouping, role-based filtering, sorting, or top-N ranking outside the narrow set of existing report dimensions, the LLM has no server-side aggregation tool and falls back to `search_entries` (or other list tools), performing filtering, joins, sorting, and arithmetic inside its context window.

### Observed Incident (Fryto, 2026-12-15)

- **Prompt:** *"۳ تا از پر خرج ترین تامین کننده‌های فرایتو رو بهم بگو"* (Top 3 highest-spend suppliers for Fryto).
- **Audit trace (`identity.mcp_audit`, `2026-12-15 06:40:21`–`06:40:27 UTC`):**
  - `whoami` (`row_count = 1`)
  - `search_entries` (`row_count = 45`)
  - `find_party` (`row_count = 6`)
  - `supplier_balances` (`row_count = 5`)
  - `search_entries` (`row_count = 0`)
  - `find_party` (`row_count = 18`)
- **Database verification (`expenses.expenses`):** Fryto has 45 `posted` `out` entries (`voided_at IS NULL`) and 3 `draft` `out` entries. The MCP server returned all 45 posted entries.
- **LLM failure mode:** While scanning 45 raw JSON entries in context, the model:
  1. Dropped one of the 6 `پروتئین پگاه` invoices (`خرید مرغ و بال قارن (هفته سوم)` — `8,500,000` تومان).
  2. Mis-added the 5 invoices it kept (`55,300,000` تومان reported as `54,300,000` تومان; actual total is **`63,800,000` تومان** across 6 invoices).

This is a structural limitation, not a one-off prompt issue. At 51+ entries, `MaxPageSize = 50` (`apps/api/internal/modules/mcp/types.go`) also introduces silent truncation unless the caller paginates across every page.

---

## 2. Current State Audit Across All MCP Tools

Reviewing `apps/api/internal/modules/mcp/tools_catalog.go`, `tools_finance.go`, and `types.go` shows four systemic gaps:

### 2.1 Incomplete Aggregation Layer (Math in LLM Context)

| Domain / Tool | Current Aggregation Support | Missing Capabilities |
| --- | --- | --- |
| **Finance (`totals_summary`)** | `group_by`: `category`, `site`, `recorder`, `nature` | Missing `party`, `month`, `payment_status`; no `type` (`out`/`in`/`transfer`), `party_role`, `sort_by`, or `limit` (top-N) |
| **Finance (`unpaid_purchases`)** | Lists unpaid bills + open AP | No summary totals, no `counterparty_party_id`, no `site_id`, no `sort_by`/`limit` for largest/most-overdue |
| **Finance (`supplier_balances`)** | Open/current-account balances only | Often confused with historical spend; no `sort_by`/`limit` |
| **Cheques (`cheques`)** | Lists cheques or due reminders | No `summary` mode (totals/counts by `direction`, `status`, `party`, due window) |
| **Inventory (`stock_levels`)** | Lists balances by item/location/status | No `summary` mode (counts by threshold status, total valuation when `inventory.cost.read` is held) |
| **Inventory (`recent_movements`)** | Has `include_summary` | Good baseline; lacks `group_by` (`item`, `location`, `movement_type`) and `sort_by`/`limit` |
| **Sales (`sales_day_closes`)** | `mode="summary"` calls `/day-closes/summary` (only returns `UnclosedPreviousCount`) | No real revenue/count aggregation, lacks `unit` normalization and `sort_by`/`limit` |
| **Assets (`assets`)** | Lists assets, reminders, or counts | No `summary` mode (counts and total value by `status`, `site`, `category`) |
| **People (`people_payslips`, `people_work_logs`)** | Lists records for one Jalali `period` | No summary mode (payroll totals by site/period, multi-month comparison) |

### 2.2 Inconsistent Filtering and Missing Server-Side Sorting

- **No `sort_by` / `sort_dir` / `limit` on any list or summary tool.** Questions like "top 3", "largest 5", "oldest overdue", or "most recent 10" force the model to fetch pages and sort in context.
- **No `party_role` filter on `search_entries` or reports, plus 6 pre-existing MCP↔API schema mismatches:**
  - `find_party.role` advertises `["supplier", "employee", "owner", "customer", "other"]`, while `parties` stores `["supplier", "staff", "customer", "landlord", "owner", "courier", "authority"]`.
  - `supplier_balances.direction` advertises `["payables", "receivables"]` and gates on `parties.read`, while `/api/v1/current-accounts` expects `["business_owes", "party_owes", "settled"]` and requires `finance.entries.read`.
  - `recent_movements.movement_type` omits `intake` and `adjust`, while `inventory` accepts `["intake", "transfer", "usage", "waste", "adjust"]`.
  - `sales_day_closes` advertises `status: ["draft", "closed", "approved"]` and sends `q`, while `sales` expects `status: ["open", "closed"]` and `search`.
  - `assets` advertises `status: ["active", "maintenance", "retired", "disposed"]` and sends `q`, while `assets` expects `["in_service", "in_repair", "idle", "disposed", "lost"]` and ignores `q`.
  - `discrepancies` advertises `status: ["open", "resolved", "ignored"]` and sends `source_module`, while `discrepancies` expects `["open", "resolved", "dismissed", "all"]` and `module`.
- **Broken pagination on `unpaid_purchases`:** `tools_finance.go` fires 3 separate requests (`unpaid`, `partial`, `overdue`) and concatenates them in Go, breaking `page`, `page_size`, and `total` (`overdue` is already a subset of `unpaid`/`partial`).
- **Inconsistent `site_id` support.** `site_id` is absent from `unpaid_purchases`, `list_expense_drafts`, `people_payslips`, `people_work_logs`, and ignored by `cheques` when `reminders=false` (even though `cheque_lists.sql` already supports site filtering).
- **Inconsistent date and status filters.** `unpaid_purchases`, `discrepancies`, and `assets` have no `from`/`to` filters; `search_entries` does not expose `record_status`, `nature`, or `sort`.

### 2.3 Inconsistent Monetary Units

- `totals_summary` and `profit_and_loss` accept `unit` (`TOMAN` / `IRR`, default `TOMAN`) and set `DataEnvelope.CurrencyUnit`.
- `search_entries`, `unpaid_purchases`, `supplier_balances`, `cheques`, `sales_day_closes`, `assets`, and `people_payslips` forward raw API JSON where `*_minor_units` is in IRR (`10 × Toman`) and `entered_amount` may be in Toman, increasing 10× unit errors and mental arithmetic mistakes.

### 2.4 Silent Pagination Ceiling

- `clampPage` (`types.go`) enforces `DefaultPageSize = 20` and `MaxPageSize = 50`.
- `DataEnvelope` does not enforce a uniform `meta.pagination` object (`page`, `page_size`, `total`, `has_more`) across list tools, so clients cannot reliably tell whether a list response is complete or truncated.

---

## 3. Target Architecture (4-Layer Hardening)

### Layer 1: Server-Side Aggregation & Ranking (Zero LLM Math)

Every domain that supports numerical or ranking questions must expose a server-side summary/aggregate path (Go report engine or SQL `SUM`/`COUNT`/`GROUP BY`/`ORDER BY`/`LIMIT`) through the owning module's existing port/HTTP interface (respecting ADR-052/053 module boundaries — no cross-schema SQL joins from `mcp`, and preserving ADR-088 ledger journal parity in `reports`).

1. **Finance Aggregation (`totals_summary` extension + `spend_by_party` tool):**
   - Extend `totals_summary` (`/api/v1/reports/totals`, gated by `reports.read`):
     - `group_by`: `["category", "party", "site", "recorder", "nature", "month", "payment_status"]`
     - `type`: `["out", "in", "transfer"]` (optional)
     - `nature`: `["operating", "capital", "settlement", "owner_draw", "adjustment"]` (optional)
     - `party_role`: `["supplier", "staff", "customer", "landlord", "owner", "courier", "authority"]`
     - `category_id`, `site_id`, `from`, `to` (Gregorian or Jalali)
     - `sort_by`: `["total_desc", "total_asc", "count_desc"]`
     - `limit`: integer (default `20`, max `50`)
     - `unit`: `["TOMAN", "IRR"]` (default `TOMAN`)
     - Preserve `masked:payroll` invariant (exclude/mask payroll entries when caller lacks `people.payroll.read`) and ADR-088 ledger journal parity (`ledger_source.go`).
   - Add `spend_by_party` backed by `/api/v1/expenses/spend-by-party` (gated by `finance.entries.read`, registered in `app/payroll_route_classification_test.go`):
     - Accessible to `SiteManager` (who holds `finance.entries.read` but not `reports.read`), enforcing `siteScopeFor` and hiding/masking payroll entries when caller lacks `people.payroll.read`.
     - Resolves effective party (`COALESCE(counterparty_party_id, person_party_id)`), filters `record_status = 'posted' AND voided_at IS NULL`, and returns `party_id`, `party_name`, `party_roles`, `total_amount`, `total_minor_units`, `entry_count`.
2. **Cheques (`cheques` `mode="summary"`):**
   - Add `mode: ["list", "reminders", "summary"]` (keeping `reminders: true` backward-compatible), backed by `/api/v1/cheques/summary`.
   - Summary returns total count and total amount grouped by `direction` (`issued` / `received`) and `status` with `due_from`/`due_to`, `site_id`, and `unit`.
3. **Inventory (`stock_levels` `mode="summary"`):**
   - Add `mode: ["list", "summary"]` returning item counts by threshold status (`out`, `low`, `ok`) and by `location_id` (counts only; inventory valuation is not yet modeled).
4. **Sales, Assets, and People Summaries:**
   - `sales_day_closes`: add a real revenue/count summary endpoint (`/api/v1/sales/day-closes/revenue-summary`) for `mode="summary"`, plus `unit`, `sort_by`, and `limit` to `mode="list"`.
   - `assets`: add `mode="summary"` (`/api/v1/assets/summary`: counts and total cost by `status` and `site_id`, masking cost unless `assets.cost.read` is held).
   - `people_payslips`: add `mode="summary"` (payroll totals by `period` / status, respecting `people.payroll.read`, plus optional `site_id` via `parties` engagement lookup).

### Layer 2: Uniform Filter & Sort Contract Across All List Tools

Standardize parameter names and semantics across `tools_catalog.go`:

- **Shared scope & entity filters:** `site_id`, `location_id`, `party_id`, `party_role`, `category_id`, `status`, `q`.
- **Shared date filters:** `from` and `to` (accepting Gregorian or Jalali `YYYY-MM-DD`) on all time-bounded tools (`search_entries`, `unpaid_purchases`, `discrepancies`, `recent_movements`, `sales_day_closes`, `totals_summary`, `profit_and_loss`), and `due_from`/`due_to` where due-date semantics apply (`cheques`, `unpaid_purchases`).
- **Shared sorting & slicing:** `sort_by`, `sort_dir` (`asc`/`desc`), `page`, `page_size` (or `limit` on summaries).
- **Synced enums & query parameter mappings across existing tools:**
  - `find_party.role`: `["supplier", "staff", "customer", "landlord", "owner", "courier", "authority"]`
  - `supplier_balances.direction`: `["business_owes", "party_owes", "settled"]` (gated on `finance.entries.read`)
  - `recent_movements.movement_type`: `["intake", "transfer", "usage", "waste", "adjust"]`
  - `sales_day_closes.status`: `["open", "closed"]` and map `q` -> `search`
  - `assets.status`: `["in_service", "in_repair", "idle", "disposed", "lost"]` and wire `q` in `assets` store/handler
  - `discrepancies.status`: `["open", "resolved", "dismissed", "all"]` and map `source_module` -> `module`
- **Single-query `unpaid_purchases`:** Support comma-separated `payment_status=unpaid,partial` on `/api/v1/entries` so `unpaid_purchases` no longer merges 3 separate HTTP calls.
- **Explicit status/nature/sort filtering on `search_entries`:** expose `record_status` (`posted` default, or `draft`/`void`/`all`), `nature`, `sort`, and `from`/`to`.

### Layer 3: Uniform `DataEnvelope` Units & Pagination Metadata

1. **Money unit consistency:**
   - Support `unit` (`TOMAN` default, or `IRR`) on all monetary read tools (`search_entries`, `unpaid_purchases`, `supplier_balances`, `cheques`, `sales_day_closes`, `assets`, `people_payslips`), attaching `display_amount` + `display_unit` only when the underlying currency is `IRR` (or IRR-denominated minor units).
2. **Standardized pagination envelope (`DataEnvelope.Meta["pagination"]`):**
   - Every paginated list tool populates:
     ```json
     "pagination": {
       "page": 1,
       "page_size": 20,
       "total": 45,
       "has_more": true
     }
     ```
   - Callers never have to infer whether 20 or 50 rows is the full dataset.

### Layer 4: Strict Tool-Routing Instructions & Regression Evals

1. **Server `instructions` (`server.go`) and tool descriptions (`tools_catalog.go`):**
   - **Rule 1 (No LLM math):** Any question asking for totals, sums, counts, averages, or top-N rankings **must** call a summary/aggregate tool (`totals_summary`, `spend_by_party`, `profit_and_loss`, or `mode="summary"`), never `search_entries` or list tools.
   - **Rule 2 (Spend vs. Balance):** Clarify that `supplier_balances` returns *unpaid/open current-account balances* (بدهی/طلبکار), whereas `totals_summary` / `spend_by_party` returns *historical spend/inflow totals*.
   - **Rule 3 (Pagination check):** When using list tools, always inspect `meta.pagination.has_more` before treating results as complete.
2. **Regression tests (`apps/api/internal/modules/mcp/tools_test.go` + integration suite):**
   - Verify `spend_by_party` / `totals_summary(group_by="party", type="out", party_role="supplier", sort_by="total_desc", limit=3)` against the seeded Fryto corpus returns:
     1. `پروتئین پگاه`: `63,800,000` تومان (`6` invoices)
     2. `تجهیزات آشپزخانه صنعتی آرتا`: `38,500,000` تومان (`2` posted invoices; `3,800,000` draft excluded)
     3. `بسته‌بندی نوین`: `16,150,000` تومان (`4` invoices; updated `2,150,000` amount used)
     and excludes `مالک ملک شعبه قارن` (`45,000,000` rent).
   - Verify RBAC/sensitivity enforcement on the new aggregations (e.g., `payroll` entries excluded when caller lacks `people.payroll.read`, `inventory_cost` / `assets_cost` masked when caller lacks cost permissions, site scoping enforced).

---

## 4. Phased Implementation Plan

### Phase 1: Finance Aggregation & Envelope Consistency (Fixes the Immediate Gap)
1. **Reports/Expenses backend:** Add party-grouped aggregation support to `/api/v1/reports/totals` (or `/api/v1/reports/by-party`) with `type`, `party_role`, `site_id`, `category_id`, `from`, `to`, `sort_by`, `limit`, and `unit`, respecting existing category masking and site scoping.
2. **MCP finance tools (`tools_catalog.go`, `tools_finance.go`):**
   - Extend `totals_summary` (and/or add `spend_by_party`) with `group_by="party"`, `party_role`, `type`, `sort_by`, and `limit`.
   - Add `site_id`, `counterparty_party_id`, `from`, `to`, `sort_by` to `unpaid_purchases`.
   - Add `meta.pagination` (`page`, `page_size`, `total`, `has_more`) to `search_entries`, `unpaid_purchases`, and `supplier_balances`.
3. **Tests:** Unit tests in `tools_test.go` + integration test on the Fryto seed corpus.

### Phase 2: Cross-Module Filtering, Summaries, and Unit Normalization
1. **Cheques:** Add `mode="summary"` and wire `site_id` for `list` mode as well as `reminders`.
2. **Inventory & Assets:** Add `mode="summary"` to `stock_levels` and `assets` (preserving `inventory_cost` and `assets_cost` sensitivity checks).
3. **Sales & People:** Add `unit`, `sort_by`, `limit` to `sales_day_closes`; add `site_id` and `mode="summary"` to `people_payslips`.
4. **Parties & Uniform Envelope:** Sync `find_party` `role` enum with all DB roles; standardize `unit` (`TOMAN` / `IRR`) and `meta.pagination` across all list/monetary read tools.

### Phase 3: Routing Guardrails & End-to-End Verification
1. Update `server.go` `instructions` and all tool descriptions in `tools_catalog.go` with explicit routing rules.
2. Run `go test ./internal/modules/mcp/...` and full API/integration checks, then validate with live `@falak` MCP queries against the Fryto demo environment.
