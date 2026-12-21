---
id: finance/reports-totals
module: finance
personas: [owner, admin, site_manager, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/finance/reports]
permissions: [reports.read, people.payroll.read]
entitlement: finance
status: "approved 2026-12-08"
---

# Totals report (جمع‌بندی)

> M3 flow spec and layout draft (#541, #455). Nothing here is owner-approved. Copy keys use the `reports.*` prefix and are added to `apps/web/src/lib/i18n.tsx` during implementation. Layout: [docs/ui/m3-layouts/reports-totals.md](../../ui/m3-layouts/reports-totals.md). Design and API source: [money model section 16](../../design/2026-11-26-money-domain-model.md#16-valuation-snapshot-usd-gold-and-other-units), `apps/api/internal/modules/reports/handler.go`, `apps/api/openapi/openapi.yaml`.

## Job
Compare total inflows, outflows, and net amounts grouped by site, category, recorder, or nature in Toman, USD, or 18k gold, and export CSV.

## Entry points
- `/finance/reports` tab «جمع‌بندی» (`?tab=totals`).
- Direct URL `/finance/reports?tab=totals&group_by=site&from=...&to=...&site=...&unit=...`.

## Steps
1. **Open the Totals tab.** Calls `GET /api/v1/reports/totals` with `group_by=site` (default), `unit=TOMAN`, and active period.
2. **Choose grouping.** A `SegmentedControl` switches `group_by` between:
   - `site` (مرکز)
   - `category` (دسته‌بندی)
   - `recorder` (ثبت‌کننده)
   - `nature` (ماهیت)
3. **Switch unit.** Shared `SegmentedControl` switches `unit` between `TOMAN`, `USD`, and `GOLD_18K_GRAM` (see `reports-profit-and-loss.md`).
4. **Filter.** `FilterSheet` holds: date range (`from`, `to` via Jalali `OptionalWheelDatePicker` × 2) and site (`site`, permitted sites only). Active filters show as removable chips.
5. **Summary KPIs.** Top `Stat` cards show `total_in`, `total_out`, `total_net`, and `entry_count`.
6. **Valuation warnings.** When `valuation_warnings.stale_count > 0` or `missing_count > 0`, an `Alert` shows the counts and `missing_irr_minor`.
7. **Grouped rows (`AdaptiveEntityTable`).**
   - Below `lg`: `RowList` cards showing localized label (`label_fa` / `label_en` / `label`), `nature` badge (when present), `in_amount`, `out_amount`, `net_amount`, and `entry_count`. Masked groups (`masked = true`) show a masked badge and `masked_count`.
   - From `lg`: `EntityDataTable` with Essential columns (group label, in, out, net) and Standard columns (`hidden lg:table-cell`: entry count, nature, stale/missing counts).
8. **Export CSV.** Action «خروجی CSV» downloads `GET /api/v1/reports/totals.csv` with active `group_by`, `from`, `to`, `site`, and `unit`.

## States
- **Loading:** `Skeleton` summary cards and table rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty:** `groups.length == 0` renders `EmptyState` (`reports.emptyTotals`).
- **Error:** renders `InlineLoadError` with `common.retry`. A `403` renders `NotAllowed`.

## Rules
- **Permission and scope:** Requires `reports.read`. Site-scoped callers see only their permitted sites.
- **Payroll masking:** Without `people.payroll.read`, groups containing payroll entries set `masked = true` and `masked_count`.

## API gaps
- Same `GET /api/v1/reference-units` permission gap as P&L (tracked in draft issue #1124).

## Acceptance
- Given an owner, when I open the Totals tab and switch `group_by` between `site`, `category`, `recorder`, and `nature`, then the table reloads with the matching grouped buckets and totals.
- Given I switch `unit` to `GOLD_18K_GRAM`, then amounts update to grams of 18k gold with `valuation_warnings` shown when snapshots are stale or missing.

## Screens
- `/finance/reports?tab=totals` at 390, 768, 1440 (layout: [m3-layouts/reports-totals](../../ui/m3-layouts/reports-totals.md))
- Storybook: `none yet`

## Open questions
- Default `group_by` on first open: `site` (matches API default, recommended) or `category`?
