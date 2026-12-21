---
title: Cheque register — M4 layout draft
flow_spec: docs/flows/finance/cheques-register.md
routes: [/finance/cheques]
status: approved 2026-12-08
---

# Cheque register (`/finance/cheques`)

Layout draft for [docs/flows/finance/cheques-register.md](../../flows/finance/cheques-register.md). Existing pieces only; the list follows `components/page/AppListPage.tsx` (the list pattern in this repo; there is no `ListPage.tsx`).

## Component tree (existing pieces)

- `AppShell`
  - `< lg`: `MobileTopBar` (menu, module icon, `cheques.title`, shell bell) and `ModuleNavbar`
  - `>= lg`: `Breadcrumb` (`finance.title` → `cheques.title`), `ShellHeader`, `ModuleNavbar`
- `AppListPage` (`max-w-6xl`)
  - `addAction`: `FloatingActionButton` below `lg` (`cheques.newReceived`), header `Button` at `lg+`
  - Direction switch: `Tabs` with «چک‌های پرداختنی» (issued, default) and «چک‌های دریافتنی» (received)
  - `search`: hidden (no search API, see flow gaps)
  - `filters`: `FilterSheet` (status for the chosen direction, money account `Select`, due-date range via `OptionalWheelDatePicker` × 2) + removable chips row
  - Body (`AdaptiveEntityTable`):
    - `< lg`: `RowList` (`variant="flush"`) of `Row` cards: counterparty, amount, Jalali due date, `ToneBadge` status
    - `>= lg`: `EntityDataTable` with Essential columns: counterparty, amount, due date, status; Standard (`hidden lg:table-cell`): serial, bank, money account
  - `InfiniteScrollTrigger` / `cheques.showMore`
- `ResponsiveSheet` (`variant="full"`), opened by row, `addAction`, or `?open=<id>`
  - Detail view: `SheetHeader` (close, title = serial and counterparty), `Alert` for bounce or closed state, `Card` sections: Facts, Sayad ticks, Bounce block (bounced only), Attachments, Timeline (`RowList variant="inset"`)
  - Create view (received): `Card` form with `Input`, `AmountInput`, `Select` / `EntityPicker`, `WheelDatePicker`, `Textarea`
  - `SheetFooter`: secondary (`common.cancel` or `common.back`), primary last (create submit, or the status's first action; other actions sit in an `IconButton` menu)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu · «چک‌ها» · bell)
├── AppListPage
│   ├── Tabs: [پرداختنی | دریافتنی]
│   ├── Filter row: [فیلتر ⚙] chips (وضعیت · حساب · سررسید)
│   ├── RowList (cards, 1 column)
│   │   ├── Row: فرهاد ک.  ············ ۲۵,۰۰۰,۰۰۰ ت
│   │   │        سررسید ۱۴۰۵/۰۳/۱۲   [ثبت در صیاد]
│   │   └── Row: …
│   └── InfiniteScrollTrigger
├── FloatingActionButton (+ ثبت چک دریافتی, received tab only)
└── ResponsiveSheet (full, 100dvh)
    ├── SheetHeader (× · serial · counterparty)
    ├── Alert (bounced / closed notice, when present)
    ├── Card Facts (single column, label/value pairs)
    ├── Card Sayad (two ticks: ثبت در صیاد · تایید در صیاد)
    ├── Card Bounce (bounced only)
    ├── Card Attachments (list, add · download · remove)
    ├── Card Timeline (events, newest last)
    └── SheetFooter (sticky): [بستن] | [primary action]  ⋯ (other actions)
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar
├── AppListPage
│   ├── Tabs: [پرداختنی | دریافتنی]
│   ├── Filter row (chips wrap)
│   ├── RowList (2-column card grid)
│   └── InfiniteScrollTrigger
├── FloatingActionButton
└── ResponsiveSheet (full, max-h min(100dvh, 52rem))
    ├── SheetHeader
    ├── Facts grid (2 columns) · Sayad ticks (2 columns)
    ├── Bounce block · Attachments (2 columns)
    ├── Timeline
    └── SheetFooter: [بستن] | [primary]  ⋯
```

### 1440 px (desktop)

```text
AppShell
├── Breadcrumb (مالی › چک‌ها)
├── ShellHeader · ModuleNavbar
├── AppListPage (max-w-6xl)
│   ├── PageHeaderActions: [+ ثبت چک دریافتی] (received tab)
│   ├── Tabs: [پرداختنی | دریافتنی]
│   ├── Filter row (FilterSheet · chips)
│   ├── EntityDataTable
│   │   ├── Essential: طرف حساب · مبلغ · سررسید · وضعیت
│   │   └── Standard: سریال · بانک · حساب
│   └── InfiniteScrollTrigger
└── ResponsiveSheet (full, wide bottom panel)
    ├── SheetHeader
    ├── Grid: Facts (left) · Sayad ticks + Bounce block (right)
    ├── Attachments · Timeline (2 columns)
    └── SheetFooter: [بستن] | [primary]  ⋯
```

## Permission gates (`can(permission)`)

| Element | Gate | Denied / scoped behaviour |
| --- | --- | --- |
| Nav section and `/finance/cheques` | `finance.cheques.read` | Hidden; route shows `NotAllowed` |
| `addAction` and create form | `finance.cheques.write` | Hidden |
| Attachment add / edit / remove | `finance.cheques.write` or `finance.cheques.settle` | Download only |
| Footer actions | per status: see the flow spec table | Hidden when permission missing |
| Discrepancy link on bounce | `discrepancies.read` | Hidden |
| Money account filter options | `finance.accounts.read` | Filter hidden |

## Empty, loading and error states

- **Loading:** `Skeleton` rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash); sheet shows form skeletons.
- **Empty (issued):** `EmptyState` with `cheques.emptyIssued` and the create CTA hidden (issued cheques come from books).
- **Empty (received):** `EmptyState` with `cheques.emptyReceived` and the create CTA when `finance.cheques.write`.
- **No match:** `EmptyState` with `cheques.noMatch` and `common.clearFilters`.
- **Error:** `InlineLoadError` with `common.retry`; a 404 on a deep link shows `cheques.notFound` with a link to the list.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `cheques.title` | چک‌ها | Cheques |
| `cheques.tabIssued` | چک‌های پرداختنی | Cheques we pay |
| `cheques.tabReceived` | چک‌های دریافتنی | Cheques we receive |
| `cheques.newReceived` | ثبت چک دریافتی | Record received cheque |
| `cheques.emptyIssued` | هنوز چک پرداختنی‌ای ثبت نشده. ابتدا دسته چک را ثبت کنید. | No cheques to pay yet. Add a cheque book first. |
| `cheques.emptyReceived` | هنوز چکی دریافت نکرده‌اید. | No received cheques yet. |
| `cheques.noMatch` | با این فیلترها چکی پیدا نشد. | No cheques match these filters. |
| `cheques.notFound` | این چک پیدا نشد؛ شاید حذف شده باشد. | This cheque was not found. |
| `cheques.loadError` | چک‌ها بارگذاری نشد. دوباره امتحان کنید. | Cheques did not load. Try again. |
| `cheques.sayadRegistered` | ثبت در صیاد | Registered in Sayad |
| `cheques.sayadConfirmed` | تایید در صیاد | Confirmed in Sayad |

## Open questions

See the flow spec's `## Open questions`. Layout questions for the owner: whether the status action is a primary button or sits in the menu when a cheque has two actions.
