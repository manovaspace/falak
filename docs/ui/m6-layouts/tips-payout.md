---
title: Tips payout page — M6 layout draft
flow_spec: docs/flows/finance/tips-payout.md
routes: [/finance/tips]
status: approved 2026-12-08
---

# Tips payout (`/finance/tips`)

Layout draft for [docs/flows/finance/tips-payout.md](../../flows/finance/tips-payout.md). Replaces the minimal page of 2026-12-05 with the list shape (decision 2026-11-24, Q1). Cash and shared payouts open in a `ConfirmDialog` or a `Sheet`; no toast. Kit components only.

## Component tree (kit)

- `ShellHeader` / `MobileTopBar` (experimental), title «انعام»
- `Select` مرکز (`ListPage` filter row; permitted sites)
- `Stat` مانده صندوق مشترک (`shared_minor`, Toman)
- `ListPage` (experimental template): `SearchInput` (count in placeholder) and list of holders
- Holders: `RowList` / `Row` below `lg`; `EntityDataTable` from `lg`
  - columns: نام (party name), مانده (Toman, `DataValue`), action
  - row action «پرداخت نقدی» (`Button`, only with `sales.tips.payout`)
- Shared action `Button` «پرداخت از صندوق مشترک» → shared `Sheet`
- Shared `Sheet`: `Checkbox` list of recipients (`MultiSelect` on phone), `SegmentedControl` تقسیم [برابر | بر اساس ساعت], `Select` دوره (Jalali month; shown for hours), `Alert` with the result list after success
- `ConfirmDialog` for cash and food (cancel first)
- `Alert` (destructive) for load and refusal messages

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
MobileTopBar (menu · «انعام» · bell)
Select مرکز: [شعبه مرکزی ▾]
Stat: مانده صندوق مشترک ۳,۰۰۰,۰۰۰ تومان     [پرداخت از صندوق مشترک]
SearchInput: جستجوی نام (۴ نفر)
RowList
  Row: علی رضایی         ۱,۲۰۰,۰۰۰ ت   [پرداخت نقدی]
  Row: مریم احمدی        ۰ ت          (no action)
```

### 768 px (tablet)

```text
MobileTopBar
Toolbar: Select مرکز · SearchInput · [پرداخت از صندوق مشترک]
Stat row: مانده صندوق مشترک
RowList (2-column card grid)
```

### 1440 px (desktop)

```text
ShellHeader · ModuleNavbar
Container (max-w-6xl)
  Toolbar: Select مرکز · SearchInput · [پرداخت از صندوق مشترک]
  Stat: مانده صندوق مشترک
  EntityDataTable
    Essential: نام · مانده · عملیات
```

## Shared payout sheet (390 and 1440)

```text
Sheet (full on phone; side on desktop)
SheetHeader: ← پرداخت از صندوق مشترک
MultiSelect گیرندگان: [علی ✓] [مریم ✓] [رضا ]
SegmentedControl: [برابر | بر اساس ساعت]
Select دوره (only for hours): [آذر ۱۴۰۵ ▾]
Alert (info): تقسیم بر اساس ساعت کار این ماه انجام می‌شود. مبلغ هر نفر بعد از پرداخت نمایش داده می‌شود.
SheetFooter: [انصراف] [پرداخت]
```

## Permission gates

| Element | Gate | Denied or missing behaviour |
| --- | --- | --- |
| Route | `sales.day_close.read` at the site | Refused: «به این بخش دسترسی ندارید» |
| Pay row action | `sales.tips.payout` at the site | Hidden (read-only list) |
| Shared pay button and sheet | `sales.tips.payout` | Hidden |
| Site picker | `structure.sites.read` | Single site, no picker |

## Empty, loading and error states

- **Loading:** `Skeleton` Stat and rows, delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty (no balance at the site):** `EmptyState` «انعامی برای این مرکز ثبت نشده است.» Controls hidden.
- **Empty (shared pool zero):** Stat shows 0 with the text «صندوق مشترک خالی است.»
- **Error (balances):** `Alert` (destructive) «موجودی انعام بارگذاری نشد.» with `Button` «تلاش دوباره».
- **Error (pay):** `Alert` inside the dialog or sheet with the refusal copy from the flow spec; the dialog stays open.
- **Masked:** tip balances are not payroll data, so they are not masked. Without `sales.tips.payout` the balances are shown and the pay controls are hidden (read-only).
- **Refused:** `EmptyState` «به این بخش دسترسی ندارید» without `sales.day_close.read`.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `tips.title` | انعام | Tips |
| `tips.shared` | مانده صندوق مشترک | Shared pool balance |
| `tips.balance` | مانده انعام | Tip balance |
| `tips.payCash` | پرداخت نقدی | Pay in cash |
| `tips.payShared` | پرداخت از صندوق مشترک | Pay from shared pool |
| `tips.confirmCash` | {amount} تومان به {name} پرداخت شود؟ | Pay {amount} Toman to {name}? |
| `tips.split` | تقسیم | Split |
| `tips.splitEqual` | برابر | Equal |
| `tips.splitHours` | بر اساس ساعت | By hours |
| `tips.resultTitle` | پرداخت ثبت شد | Payout recorded |
| `tips.emptySite` | انعامی برای این مرکز ثبت نشده است. | No tips recorded for this site. |
| `tips.emptyShared` | صندوق مشترک خالی است. | The shared pool is empty. |
| `tips.noNameFallback` | نام ثبت نشده | Name not recorded |
| `tips.refusedNoBalance` | این نفر مانده انعام ندارد. | This person has no tip balance. |
| `tips.refusedNoHours` | برای این دوره ساعت کاری ثبت نشده است. تقسیم برابر را انتخاب کنید. | No work hours are logged for this period. Choose an equal split. |
| `tips.refusedNoTipBox` | صندوق انعام این مرکز تعریف نشده است. | This site has no tip box. |

## Open questions

See [docs/flows/finance/tips-payout.md](../../flows/finance/tips-payout.md#open-questions).
