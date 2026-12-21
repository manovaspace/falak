---
id: finance/reports-cash
module: finance
personas: [owner, admin, site_manager, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/finance/reports]
permissions: [reports.read]
entitlement: finance
status: "approved 2026-12-08"
---

# Cash per account report (نقدینگی حساب‌ها)

> M3 flow spec and layout draft (#541, #455). Nothing here is owner-approved. Copy keys use the `reports.*` prefix and are added to `apps/web/src/lib/i18n.tsx` during implementation. Layout: [docs/ui/m3-layouts/reports-cash.md](../../ui/m3-layouts/reports-cash.md). Design and API source: [money model section 7](../../design/2026-11-26-money-domain-model.md#7-money-accounts-and-balances), `apps/api/internal/modules/reports/handler.go`, `apps/api/openapi/openapi.yaml`.

## Job
See the balance of every permitted money account (cash box, bank, POS, petty cash, tip box) as of now or a chosen date, filtered by site, and export CSV.

## Entry points
- `/finance/reports` tab «نقدینگی حساب‌ها» (`?tab=cash`).
- Direct URL `/finance/reports?tab=cash&at=...&site=...`.

## Steps
1. **Open the Cash tab.** Calls `GET /api/v1/reports/cash` with optional `at` (default: now) and `site` (default: all permitted sites).
2. **Filter.** `FilterSheet` holds: as-of date (`at` via Jalali `OptionalWheelDatePicker`) and site (`site`, permitted sites only). Active filters show as removable chips.
3. **Summary `Stat`.** Shows `total_balance_minor` in `currency` (`TOMAN` / `IRR`) and account count.
4. **Account list (`AdaptiveEntityTable`).**
   - Below `lg`: `RowList` cards showing `label`, `kind` badge (plus «صندوق انعام» badge when `is_tip_box`), `site_name`, `balance_minor_units`, and `last_reconciled_at` (with `last_reconciled_diff_minor` when non-zero).
   - From `lg`: `EntityDataTable` with Essential columns (label, kind, site, balance) and Standard columns (`hidden lg:table-cell`: currency, last reconciled, active status).
5. **Export CSV.** Action «خروجی CSV» downloads `GET /api/v1/reports/cash.csv` with active `at` and `site` parameters.

## States
- **Loading:** `Skeleton` summary card and rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty:** no permitted accounts renders `EmptyState` (`reports.emptyCash`).
- **Error:** renders `InlineLoadError` with `common.retry`. A `403` renders `NotAllowed`.

## Rules
- **No unit switch on Cash.** `GET /api/v1/reports/cash` returns balances in the account's native currency (`currency` / `total_balance_minor`) and does not accept `unit` (`USD`, `GOLD_18K_GRAM`). The unit switch is hidden on the Cash tab until the API supports it.
- **Site scope:** The server filters accounts to the caller's permitted sites.

## API gaps
- `GET /api/v1/reports/cash` does not accept `unit` (`USD` / `GOLD_18K_GRAM`) and does not return converted equivalents (tracked in draft issue #1124).

## Acceptance
- Given an owner, when I open the Cash tab at 390, 768, and 1440 px, then I see the total cash balance and every active/inactive account with its balance and last reconciliation date.
- Given a site manager scoped to one site, when I open the Cash tab, then only that site's accounts appear and the unit switch is hidden.
- Given I pick an `at` date in `FilterSheet`, when applied, then the report reloads balances as of that date and updates the CSV export link.

## Screens
- `/finance/reports?tab=cash` at 390, 768, 1440 (layout: [m3-layouts/reports-cash](../../ui/m3-layouts/reports-cash.md))
- Storybook: `none yet`

## Open questions
- Should Cash per account also support the `USD` / `GOLD_18K_GRAM` unit switch (needs #1124), or stay in Toman/native currency only? Recommended default: keep Toman/native currency for v1 and evaluate unit conversion in #1124.
- Should inactive accounts (`is_active = false`) be shown by default or hidden behind a filter toggle? Recommended default: hide zero-balance inactive accounts or show with an «غیرفعال» badge; show all by default when non-zero.
