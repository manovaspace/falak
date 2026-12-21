---
title: Guarantee cheques — M4 layout draft
flow_spec: docs/flows/finance/guarantees.md
routes: [/finance/cheques/guarantees]
status: approved 2026-12-08
---

# Guarantee cheques (`/finance/cheques/guarantees`)

Layout draft for [docs/flows/finance/guarantees.md](../../flows/finance/guarantees.md). Existing pieces only; list follows `components/page/AppListPage.tsx`.

## Component tree (existing pieces)

- `AppShell` (by width as in the register)
- `AppListPage` (`max-w-6xl`)
  - `addAction`: `FloatingActionButton` below `lg`, header `Button` at `lg+` (`guarantees.new`)
  - `filters`: `FilterSheet` (reason `Select`, direction `Select`, status `Select`, overdue `Switch`, party `EntityPicker`) + chips
  - Body: `RowList` cards below `lg`; `EntityDataTable` at `lg+` with Essential: party, reason, amount, expected return date, status; Standard: direction, serial
  - Overdue marker: `ToneBadge` tone `warning` with text «گذشته از موعد» (never colour alone)
- `ResponsiveSheet` (`variant="full"`): create view (form) and detail view (header, facts, timeline, footer)
- Confirmation `AlertDialog` for return and enforce (cancel first, confirm last)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu · «چک‌های ضمانت» · bell)
├── AppListPage
│   ├── Filter row: [فیلتر ⚙] chips (دلیل · وضعیت · گذشته از موعد)
│   ├── RowList (cards)
│   │   └── Row: علی ر. · اجاره · ۱۵۰,۰۰۰,۰۰۰ ت
│   │        بازگشت ۱۴۰۵/۰۲/۰۱  [نگه‌داری شده] [گذشته از موعد]
│   └── InfiniteScrollTrigger
├── FloatingActionButton (+ ثبت چک ضمانت)
└── ResponsiveSheet (full)
    ├── SheetHeader (× · علی ر. · اجاره)
    ├── Alert: «این چک پرداخت نیست و هیچ مبلغی ثبت نمی‌شود.»
    ├── Card Facts
    ├── Timeline (events)
    └── SheetFooter: [بستن] | [عودت چک ضمانت] [اجرای ضمانت]
        └── AlertDialog (cancel first, confirm last)
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar
├── AppListPage
│   ├── Filter row
│   ├── RowList (2-column grid)
│   └── InfiniteScrollTrigger
├── FloatingActionButton
└── ResponsiveSheet (full, max-h min(100dvh, 52rem))
    ├── SheetHeader · Alert (no payment)
    ├── Facts (2 columns) · Timeline
    └── SheetFooter: [بستن] | [عودت] [اجرا]
```

### 1440 px (desktop)

```text
AppShell
├── Breadcrumb (مالی › چک‌های ضمانت)
├── ShellHeader · ModuleNavbar
├── AppListPage (max-w-6xl)
│   ├── PageHeaderActions: [+ ثبت چک ضمانت]
│   ├── Filter row
│   ├── EntityDataTable
│   │   ├── Essential: طرف حساب · دلیل · مبلغ · بازگشت · وضعیت
│   │   └── Standard: جهت · سریال
│   └── InfiniteScrollTrigger
└── ResponsiveSheet (full, wide)
    ├── SheetHeader · Alert (no payment)
    ├── Grid: Facts | Timeline
    └── SheetFooter: [بستن] | [عودت] [اجرای ضمانت]
```

## Permission gates (`can(permission)`)

| Element | Gate | Denied / scoped behaviour |
| --- | --- | --- |
| Nav section and route | `finance.guarantees.manage` | Hidden; `NotAllowed` |
| Create | `finance.guarantees.manage` | Hidden |
| Return and enforce | `finance.guarantees.manage`, status `held` | Hidden for other statuses |
| Overdue reminder row on `/finance` | `finance.guarantees.manage` | Row omitted |

## Empty, loading and error states

- **Loading:** `Skeleton` rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty:** `EmptyState` `guarantees.empty` with create CTA.
- **No match:** `guarantees.noMatch` with `common.clearFilters`.
- **Error:** `InlineLoadError` with `common.retry`; `guarantees.notFound` on a deep link.
- **Stale status:** inline `Alert` `guarantees.stateChanged` with reload.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `guarantees.title` | چک‌های ضمانت | Guarantee cheques |
| `guarantees.new` | ثبت چک ضمانت | Record guarantee cheque |
| `guarantees.notPayment` | این چک پرداخت نیست و هیچ مبلغی در حساب ثبت نمی‌شود. | This is not a payment. No amount is recorded in any account. |
| `guarantees.overdue` | گذشته از موعد | Past return date |
| `guarantees.empty` | هنوز چک ضمانتی ثبت نشده. | No guarantee cheques yet. |
| `guarantees.noMatch` | چک ضمانتی با این فیلترها نیست. | No guarantee cheques match these filters. |
| `guarantees.return` | عودت چک ضمانت | Return guarantee cheque |
| `guarantees.enforce` | اجرای ضمانت | Enforce guarantee |
| `guarantees.returnConfirm` | چک ضمانت به «عودت شده» تغییر کند؟ هیچ پرداختی ثبت نمی‌شود. | Mark this guarantee as returned? No payment is recorded. |
| `guarantees.enforceConfirm` | ضمانت اجرا شود؟ این فقط وضعیت را تغییر می‌دهد و هیچ پرداختی ثبت نمی‌شود. | Enforce this guarantee? This only changes its status. No payment is recorded. |
| `guarantees.loadError` | چک‌های ضمانت بارگذاری نشد. دوباره امتحان کنید. | Guarantee cheques did not load. Try again. |

## Open questions

See the flow spec's `## Open questions`.
