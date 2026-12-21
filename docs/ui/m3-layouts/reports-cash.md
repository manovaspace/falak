---
title: Cash per account report — M3 layout draft
flow_spec: docs/flows/finance/reports-cash.md
routes: [/finance/reports]
status: approved 2026-12-08
---

# Cash per account (`/finance/reports?tab=cash`)

Layout draft for [docs/flows/finance/reports-cash.md](../../flows/finance/reports-cash.md). Uses `AppListPage` + `AdaptiveEntityTable` (`RowList` below `lg`, `EntityDataTable` from `lg`) inside `/finance/reports`.

## Component tree (existing pieces)

- `AppShell` (same header/nav as `/finance/reports`)
- `Tabs` (`سود و زیان` · `نقدینگی حساب‌ها` (active) · `جمع‌بندی`)
- Summary `Stat` card (`total_balance_minor` in `currency`, account count)
- Toolbar: `FilterSheet` (`at` via `OptionalWheelDatePicker`, `site` via `Select`) + removable chips, `Button` «خروجی CSV» (unit switch hidden; see API gaps)
- `AdaptiveEntityTable` (`max-w-6xl`):
  - `< lg`: `RowList` (`variant="flush"`) of `Row` cards: `label`, `kind` `ToneBadge`, «صندوق انعام» badge when `is_tip_box`, `site_name`, `balance_minor_units` (`DataValue`), `last_reconciled_at`
  - `>= lg`: `EntityDataTable` with Essential columns (`label`, `kind`, `site_name`, `balance_minor_units`) and Standard (`hidden lg:table-cell`: `currency`, `last_reconciled_at`, `is_active`)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu · «گزارش‌های مالی» · bell)
├── Tabs: [سود و زیان | نقدینگی | جمع‌بندی]
├── Filter row: [فیلتر ⚙] chips (تاریخ · مرکز) · [CSV]
├── Stat: مجموع نقدینگی (تومان) · تعداد حساب
└── RowList (1 column)
    ├── Row: صندوق سالن [صندوق] ···· ۱۲,۵۰۰,۰۰۰ ت
    │        شعبه مرکزی · آخرین مغایرت: ۱۴۰۵/۰۹/۱۲
    └── Row: …
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar
├── Tabs: [سود و زیان | نقدینگی | جمع‌بندی]
├── Filter row: [فیلتر ⚙] chips · [خروجی CSV]
├── Stat: مجموع نقدینگی · تعداد حساب
└── RowList (2-column card grid)
```

### 1440 px (desktop)

```text
AppShell
├── Breadcrumb (مالی › گزارش‌های مالی)
├── ShellHeader · ModuleNavbar
├── Container (max-w-6xl)
│   ├── Tabs: [سود و زیان | نقدینگی | جمع‌بندی]
│   ├── Filter row: [فیلتر ⚙] chips · [خروجی CSV]
│   ├── Stat: مجموع نقدینگی · تعداد حساب
│   └── EntityDataTable
│       ├── Essential: حساب · نوع · مرکز · موجودی
│       └── Standard: ارز · آخرین مغایرت · وضعیت
```

## Permission gates (`can(permission)` / manifest)

| Element | Gate | Denied / scoped behaviour |
| --- | --- | --- |
| Tab and `/finance/reports` | `reports.read` + `finance` module | Hidden; route shows `NotAllowed` |
| Accounts list | Server site scope | Only permitted site accounts returned |

## Empty, loading and error states

- **Loading:** `Skeleton` Stat and rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty:** `EmptyState` (`reports.emptyCash`).
- **Error:** `InlineLoadError` with `common.retry`.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `reports.tabCash` | نقدینگی حساب‌ها | Cash per account |
| `reports.totalCash` | مجموع نقدینگی | Total cash |
| `reports.lastReconciled` | آخرین مغایرت‌گیری | Last reconciled |
| `reports.tipBox` | صندوق انعام | Tip box |
| `reports.emptyCash` | حسابی در دسترس نیست. | No money accounts in scope. |

## Open questions

See [docs/flows/finance/reports-cash.md](../../flows/finance/reports-cash.md#open-questions).
