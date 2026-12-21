---
title: Totals report — M3 layout draft
flow_spec: docs/flows/finance/reports-totals.md
routes: [/finance/reports]
status: approved 2026-12-08
---

# Totals report (`/finance/reports?tab=totals`)

Layout draft for [docs/flows/finance/reports-totals.md](../../flows/finance/reports-totals.md). Uses `SegmentedControl` for `group_by` and `unit`, `Stat` cards, and `AdaptiveEntityTable`.

## Component tree (existing pieces)

- `AppShell` (same header/nav as `/finance/reports`)
- `Tabs` (`سود و زیان` · `نقدینگی حساب‌ها` · `جمع‌بندی` (active))
- Controls:
  - `SegmentedControl` for `group_by` (`مرکز` `site` · `دسته‌بندی` `category` · `ثبت‌کننده` `recorder` · `ماهیت` `nature`)
  - `SegmentedControl` for `unit` (`تومان` · `دلار` · `طلای ۱۸`)
  - `FilterSheet` (`from`, `to` via `OptionalWheelDatePicker` × 2, `site` via `Select`) + removable chips, `Button` «خروجی CSV»
- `Alert` (warning, when `valuation_warnings.stale_count > 0` or `missing_count > 0`)
- Summary `Stat` strip (`total_in`, `total_out`, `total_net`, `entry_count`)
- `AdaptiveEntityTable` (`max-w-6xl`):
  - `< lg`: `RowList` (`variant="flush"`) of `Row` cards: localized `label` (`label_fa` / `label_en`), `nature` badge (when present), `in_amount`, `out_amount`, `net_amount`, `entry_count`, masked badge when `masked = true`
  - `>= lg`: `EntityDataTable` with Essential columns (group label, `in_amount`, `out_amount`, `net_amount`) and Standard (`hidden lg:table-cell`: `entry_count`, `nature`, `stale_count` / `missing_count`)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu · «گزارش‌های مالی» · bell)
├── Tabs: [سود و زیان | نقدینگی | جمع‌بندی]
├── SegmentedControl (group_by): [مرکز | دسته | ثبت‌کننده | ماهیت]
├── SegmentedControl (unit): [تومان | دلار | طلای ۱۸]
├── Filter row: [فیلتر ⚙] chips · [CSV]
├── Alert (valuation_warnings, when > 0)
├── Stat grid (2 × 2: ورودی · خروجی · خالص · تعداد)
└── RowList (1 column)
    ├── Row: شعبه مرکزی ····· خالص: ۴۵,۰۰۰,۰۰۰ ت
    │        ورودی: ۶۰,۰۰۰,۰۰۰ · خروجی: ۱۵,۰۰۰,۰۰۰ · ۱۲۰ ثبت
    └── Row: …
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar
├── Tabs: [سود و زیان | نقدینگی | جمع‌بندی]
├── Controls: group_by SegmentedControl · unit SegmentedControl
├── Filter row: [فیلتر ⚙] chips · [خروجی CSV]
├── Alert (valuation_warnings, when > 0)
├── Stat grid (4 columns)
└── RowList (2-column card grid)
```

### 1440 px (desktop)

```text
AppShell
├── Breadcrumb (مالی › گزارش‌های مالی)
├── ShellHeader · ModuleNavbar
├── Container (max-w-6xl)
│   ├── Tabs: [سود و زیان | نقدینگی | جمع‌بندی]
│   ├── Controls bar: group_by · unit · [فیلتر ⚙] · [خروجی CSV]
│   ├── Alert (valuation_warnings, when > 0)
│   ├── Stat grid (4 columns)
│   └── EntityDataTable
│       ├── Essential: گروه · ورودی · خروجی · خالص
│       └── Standard: تعداد ثبت · ماهیت · هشدار نرخ
```

## Permission gates (`can(permission)` / manifest)

| Element | Gate | Denied / scoped behaviour |
| --- | --- | --- |
| Tab and `/finance/reports` | `reports.read` + `finance` module | Hidden; route shows `NotAllowed` |
| Payroll groups | `people.payroll.read` | Server sets `masked: true`; UI shows masked badge |

## Empty, loading and error states

- **Loading:** `Skeleton` Stat cards and rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty:** `EmptyState` (`reports.emptyTotals`) with `common.clearFilters`.
- **Error:** `InlineLoadError` with `common.retry`.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `reports.tabTotals` | جمع‌بندی | Totals |
| `reports.groupBySite` | مرکز | Site |
| `reports.groupByCategory` | دسته‌بندی | Category |
| `reports.groupByRecorder` | ثبت‌کننده | Recorder |
| `reports.groupByNature` | ماهیت | Nature |
| `reports.totalIn` | مجموع ورودی | Total in |
| `reports.totalOut` | مجموع خروجی | Total out |
| `reports.totalNet` | خالص | Net |
| `reports.emptyTotals` | موردی برای جمع‌بندی یافت نشد. | No totals in this period. |

## Open questions

See [docs/flows/finance/reports-totals.md](../../flows/finance/reports-totals.md#open-questions).
