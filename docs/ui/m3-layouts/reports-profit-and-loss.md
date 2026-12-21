---
title: Profit and loss report and unit switch — M3 layout draft
flow_spec: docs/flows/finance/reports-profit-and-loss.md
routes: [/finance/reports]
status: approved 2026-12-08
---

# Profit and loss report (`/finance/reports`)

Layout draft for [docs/flows/finance/reports-profit-and-loss.md](../../flows/finance/reports-profit-and-loss.md). Uses only kit page templates and components (`@manovaspace/ui`) and Falak wrappers.

## Component tree (existing pieces)

- `AppShell`
  - `< lg`: `MobileTopBar` (menu, module icon, `reports.title`, shell bell) and `ModuleNavbar`
  - `>= lg`: `Breadcrumb` (`finance.title` → `reports.title`), `ShellHeader`, `ModuleNavbar`
- Page container (`max-w-7xl`)
  - Report tab switch: `Tabs` (`سود و زیان` · `نقدینگی حساب‌ها` · `جمع‌بندی`)
  - Toolbar row: `SegmentedControl` for unit (`تومان` · `دلار` · `طلای ۱۸`), `FilterSheet` trigger (`from`, `to` via `OptionalWheelDatePicker` × 2, `site` via `Select`) + removable filter chips, and `Button` «خروجی CSV»
  - `Alert` (warning, only when `valuation_warnings.stale_count > 0` or `missing_count > 0`)
  - KPI strip: 4 `Stat` cards (`sales.net`, `gross_profit` + `food_cost_percent`, `operating_profit` + `labor_cost_percent`, `net_profit`)
  - Fixed P&L sections: `Card` + `Collapsible` rows (`RowList variant="flush"`):
    - Sales (`gross`, `refunds`, `net`, category rows, optional `sales_summary`)
    - Cost of sales (`total`, category rows)
    - Staff (`total`, category rows, masked notice or `by_person` rows)
    - Operating (`total`, category rows)
    - Other income & Tax (`other_income`, `tax`, category rows)
  - Outside-profit `Card` (`assets`, `owner`, `financing`, `held_for_others`, `transfers` with `in`, `out`, `net`)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu · «گزارش‌های مالی» · bell)
├── Tabs: [سود و زیان | نقدینگی | جمع‌بندی]
├── SegmentedControl: [تومان | دلار | طلای ۱۸]
├── Filter row: [فیلتر ⚙] chips (بازه تاریخ · مرکز) · [CSV]
├── Alert (valuation_warnings, when > 0)
├── Stat grid (2 columns × 2 rows)
│   ├── Stat: فروش خالص        ├── Stat: سود ناخالص (٪ مواد)
│   ├── Stat: سود عملیاتی (٪)  └── Stat: سود خالص
├── Collapsible Cards (1 column, stacked)
│   ├── Card فروش (gross / refunds / net + category RowList)
│   ├── Card بهای مواد
│   ├── Card پرسنل (masked Alert or by_person)
│   ├── Card هزینه‌های جاری
│   ├── Card سایر درآمدها و مالیات
│   └── Card جریان‌های خارج از سود و زیان
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar
├── Tabs: [سود و زیان | نقدینگی | جمع‌بندی]
├── Controls row: [تومان | دلار | طلای ۱۸] · [فیلتر ⚙] · [خروجی CSV]
├── Filter chips (wrapping row)
├── Alert (valuation_warnings, when > 0)
├── Stat grid (2 columns × 2 rows)
├── Collapsible Cards (1 column, category rows show 2-column label + DataValue)
└── Card جریان‌های خارج از سود و زیان (2-column bucket grid)
```

### 1440 px (desktop)

```text
AppShell
├── Breadcrumb (مالی › گزارش‌های مالی)
├── ShellHeader · ModuleNavbar
├── Container (max-w-7xl)
│   ├── Tabs: [سود و زیان | نقدینگی | جمع‌بندی]
│   ├── Controls bar: [تومان | دلار | طلای ۱۸] · [فیلتر ⚙] chips · [خروجی CSV]
│   ├── Alert (valuation_warnings, when > 0)
│   ├── Stat grid (4 columns × 1 row)
│   ├── P&L Cards (2-column grid on desktop: P&L sections left/main, outside_profit + sales_summary right)
```

## Permission gates (`can(permission)` / manifest)

| Element | Gate | Denied / scoped behaviour |
| --- | --- | --- |
| Nav section and `/finance/reports` | `reports.read` + `finance` module | Hidden; route shows `NotAllowed` |
| `staff.by_person` and unmasked payroll rows | `people.payroll.read` | Server sets `payroll_masked: true`; UI shows masked notice |
| `site` filter options | Caller's permitted sites | Restricted to permitted sites |

## Empty, loading and error states

- **Loading:** `Skeleton` Stat cards and section rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty:** `EmptyState` (`reports.emptyPeriod`) with `common.clearFilters`.
- **Error:** `InlineLoadError` with `common.retry`.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `reports.title` | گزارش‌های مالی | Financial reports |
| `reports.tabPnl` | سود و زیان | Profit & loss |
| `reports.unitToman` | تومان | Toman |
| `reports.unitUsd` | دلار | USD |
| `reports.unitGold` | طلای ۱۸ | 18k Gold |
| `reports.exportCsv` | خروجی CSV | Export CSV |
| `reports.netSales` | فروش خالص | Net sales |
| `reports.grossProfit` | سود ناخالص | Gross profit |
| `reports.operatingProfit` | سود عملیاتی | Operating profit |
| `reports.netProfit` | سود خالص | Net profit |
| `reports.outsideProfit` | جریان‌های خارج از سود و زیان | Outside profit (cash flow) |
| `reports.payrollMasked` | جزئیات حقوق بدون دسترسی حقوق و دستمزد مخفی است. | Payroll details are hidden without payroll permission. |
| `reports.emptyPeriod` | در این بازه ثبتی وجود ندارد. | No entries in this period. |

## Open questions

See [docs/flows/finance/reports-profit-and-loss.md](../../flows/finance/reports-profit-and-loss.md#open-questions).
