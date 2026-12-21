---
id: finance/reports-profit-and-loss
module: finance
personas: [owner, admin, site_manager, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/finance/reports]
permissions: [reports.read, people.payroll.read]
entitlement: finance
status: "approved 2026-12-08"
---

# Profit and loss report and unit switch (سود و زیان)

> M3 flow spec and layout draft (#541, #455). Nothing here is owner-approved. Copy keys use the `reports.*` prefix and are added to `apps/web/src/lib/i18n.tsx` during implementation. Layout: [docs/ui/m3-layouts/reports-profit-and-loss.md](../../ui/m3-layouts/reports-profit-and-loss.md). Design and API source: [money model section 3](../../design/2026-11-26-money-domain-model.md#3-natures-the-closed-set), [section 16](../../design/2026-11-26-money-domain-model.md#16-valuation-snapshot-usd-gold-and-other-units), `apps/api/internal/modules/reports/handler.go`, `apps/api/openapi/openapi.yaml`.

## Job
Read the business profit and loss for a period and site in Toman, USD, or 18k gold, see food cost % and labor cost %, inspect outside-profit cash flows, and export CSV.

## Entry points
- `/finance` tile «گزارش‌های مالی» (Financial reports) → `/finance/reports` (default tab: «سود و زیان»).
- Finance module navigation section «گزارش‌ها» (`reports` section in `apps/web/src/modules/finance/manifest.ts`, permission `reports.read`).
- Direct URL `/finance/reports?tab=pnl&from=...&to=...&site=...&unit=...`.

## Steps
1. **Open `/finance/reports`.** The page loads `GET /api/v1/reports/profit-and-loss` with `unit=TOMAN` (default) and the active period filter (default: current Jalali month in `Asia/Tehran`).
2. **Switch unit (Toman, USD, gold).** A `SegmentedControl` at the top of the report switches `unit` between `TOMAN` (تومان), `USD` (دلار), and `GOLD_18K_GRAM` (طلای ۱۸ عیار) (from `GET /api/v1/reference-units` when permitted, or the default three options). Changing the unit updates the URL query (`unit=`) and re-fetches the report.
3. **Filter.** `FilterSheet` holds: date range (`from`, `to` via Jalali `OptionalWheelDatePicker` × 2) and site (`site`, permitted sites only). Active filters show as removable chips.
4. **Summary KPIs.** Top `Stat` cards show: net sales (`sales.net`), gross profit (`gross_profit`) with `food_cost_percent`, operating profit (`operating_profit`) with `labor_cost_percent`, and net profit (`net_profit`).
5. **Fixed P&L sections.** Below the KPIs, collapsible `Card` sections follow the closed ten-nature structure:
   - **فروش (Sales):** `sales.gross`, minus `sales.refunds`, equals `sales.net`, plus category rows (`sales.rows`, `sales.refund_rows`). When `sales_summary` is present (sales module enabled), show a compact line with `closed_count`, `open_count`, and `open_total_minor`.
   - **بهای مواد (Cost of sales):** `cost_of_sales.total` and category rows.
   - **سود ناخالص (Gross profit):** `gross_profit` and `food_cost_percent`.
   - **پرسنل (Staff):** `staff.total` and category rows. If `staff.payroll_masked` is `true`, show a masked notice with `staff.masked_count`; if `false` (`people.payroll.read` held), also show `staff.by_person`.
   - **هزینه‌های جاری (Operating):** `operating.total` and category rows.
   - **سود عملیاتی (Operating profit):** `operating_profit` and `labor_cost_percent`.
   - **سایر درآمدها و مالیات (Other income & tax):** `other_income.total`, `tax.total`, and category rows.
   - **سود خالص (Net profit):** `net_profit`.
6. **Outside-profit cash flows.** A separate `Card` («جریان‌های خارج از سود و زیان») lists `outside_profit` buckets (`assets`, `owner`, `financing`, `held_for_others`, `transfers`) with `in`, `out`, and `net`.
7. **Valuation warnings.** When `valuation_warnings.stale_count > 0` or `valuation_warnings.missing_count > 0` (on `USD` or `GOLD_18K_GRAM`), an `Alert` shows how many entries have stale (>24h) or missing rate snapshots (`missing_irr_minor` excluded).
8. **Export CSV.** Action «خروجی CSV» downloads `GET /api/v1/reports/profit-and-loss.csv` with the active `from`, `to`, `site`, and `unit` query parameters.

## States
- **Loading:** `Skeleton` KPI cards and section rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty:** `entry_count == 0` across all sections renders `EmptyState` (`reports.emptyPeriod`) with `common.clearFilters` when filtered.
- **Error:** failure renders `InlineLoadError` with `common.retry`. A `403` renders `NotAllowed` (or structured refusal sentence when scoped).
- **Masked payroll:** when `staff.payroll_masked` is `true`, `staff.by_person` is absent and masked category rows show `reports.payrollMasked`.

## Rules
- **Permission and scope:** `GET /api/v1/reports/profit-and-loss` requires `reports.read` and is site-scoped by the server. The UI never computes totals client-side; it renders server strings (`DataValue` with `decimals` and Persian digits on `fa`).
- **Closed natures:** The section order is fixed (Money doc §3). Tenant categories appear only as rows inside their nature's section.
- **Unit switch:** Supported values on the API are `TOMAN`, `IRR`, and configured reference units (`USD`, `GOLD_18K_GRAM`).

## API gaps
- `GET /api/v1/reference-units` requires `finance.entries.read` or `finance.entries.read.own`, not `reports.read`. A caller with `reports.read` only cannot load dynamic unit metadata and must fall back to the static `[TOMAN, USD, GOLD_18K_GRAM]` list (tracked in draft issue #1124).

## Acceptance
- Given an owner, when I open `/finance/reports` at 390, 768, and 1440 px, then the P&L tab loads `TOMAN` figures with Persian digits and the four KPI cards.
- Given I switch the unit control to `USD`, when the report reloads, then all amounts update to USD with `valuation_warnings` shown if any entry has a stale or missing snapshot.
- Given an accountant without `people.payroll.read`, when I open P&L, then `staff.by_person` is hidden and masked rows show the masked notice.
- Given a user without `reports.read`, when I open `/finance/reports`, then `NotAllowed` renders and the nav item is hidden.

## Screens
- `/finance/reports` (P&L tab) at 390, 768, 1440 (layout: [m3-layouts/reports-profit-and-loss](../../ui/m3-layouts/reports-profit-and-loss.md))
- Storybook: `none yet`

## Open questions
- Default period on first open: current Jalali month (recommended) or last 30 days?
- Should `/finance/reports` use tabs (`سود و زیان` | `نقدینگی حساب‌ها` | `جمع‌بندی`) on one route or three separate routes? Recommended default: one `/finance/reports` route with `Tabs` so the shared site/date/unit mental model stays in one place.
- Should `IRR` (ریال) be offered in the unit switch alongside `TOMAN`, `USD`, `GOLD_18K_GRAM`? Recommended default: no, keep Toman as the local currency unit per Falak conventions.
