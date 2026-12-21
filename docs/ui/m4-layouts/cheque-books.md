---
title: Cheque books — M4 layout draft
flow_spec: docs/flows/finance/cheque-books.md
routes: [/finance/cheques/books]
status: approved 2026-12-08
---

# Cheque books (`/finance/cheques/books`)

Layout draft for [docs/flows/finance/cheque-books.md](../../flows/finance/cheque-books.md). Existing pieces only; list follows `components/page/AppListPage.tsx`.

## Component tree (existing pieces)

- `AppShell` (`MobileTopBar` / `Breadcrumb` + `ShellHeader` by width, `ModuleNavbar`)
- `AppListPage` (`max-w-6xl`)
  - `addAction`: `FloatingActionButton` below `lg`, header `Button` at `lg+` (`chequeBooks.new`), only with `finance.cheque_books.manage`
  - `search`: hidden (no search API)
  - `filters`: `FilterSheet` (account `Select`, status `Select`: active / finished / cancelled) + chips
  - Body: `RowList` cards below `lg`; `EntityDataTable` at `lg+` with Essential: bank, series, serial range, leaves; Standard: account, status
  - `InfiniteScrollTrigger`
- `ResponsiveSheet` (`variant="full"`), opened by row or `?open=<id>`
  - Create view: `Card` form: account `Select`, bank code `Input`, series `Input`, first serial, leaf count (`Input` numeric, 1 to 1000), received on (`WheelDatePicker`), branch, note `Textarea`; live line «تا سریال …» (computed last serial)
  - Detail view: `SheetHeader`, `Card` facts, counts `Stat` row, `RowList variant="inset"` of leaves, `Alert` for closed notice, `SheetFooter`

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu · «دسته چک» · bell)
├── AppListPage
│   ├── Filter row: [فیلتر ⚙] chips (حساب · وضعیت)
│   ├── RowList (cards)
│   │   └── Row: بانک ملی · سری AB · ۱۰۰۰۰۱–۱۰۰۰۴۰  ۴۰ برگ  [فعال]
│   └── InfiniteScrollTrigger
├── FloatingActionButton (+ ثبت دسته چک)
└── ResponsiveSheet (full)
    ├── SheetHeader (× · سری AB · بانک ملی)
    ├── Stat row (برگ کل · ثبت‌شده · پاس‌شده · برگشتی)
    ├── Card Facts (حساب · بازه سریال · تاریخ دریافت)
    ├── RowList (leaves: سریال · وضعیت · سررسید · طرف حساب · مبلغ)
    └── SheetFooter: [بستن] | [پایان دسته] ⋯ [ابطال دسته]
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
    ├── SheetHeader
    ├── Facts (2 columns) · Stat row
    ├── RowList (leaves, 2-column)
    └── SheetFooter
```

### 1440 px (desktop)

```text
AppShell
├── Breadcrumb (مالی › دسته چک)
├── ShellHeader · ModuleNavbar
├── AppListPage (max-w-6xl)
│   ├── PageHeaderActions: [+ ثبت دسته چک]
│   ├── Filter row
│   ├── EntityDataTable
│   │   ├── Essential: بانک · سری · بازه سریال · برگ‌ها
│   │   └── Standard: حساب · وضعیت
│   └── InfiniteScrollTrigger
└── ResponsiveSheet (full, wide)
    ├── SheetHeader
    ├── Grid: Facts (left) · Stat row (right)
    ├── Leaves table (full width): سریال · وضعیت · سررسید · طرف حساب · مبلغ
    └── SheetFooter: [بستن] | [پایان دسته] ⋯ [ابطال دسته]
```

## Permission gates (`can(permission)`)

| Element | Gate | Denied / scoped behaviour |
| --- | --- | --- |
| Nav section and route | `finance.cheques.read` | Hidden; `NotAllowed` |
| Create, finish, cancel | `finance.cheque_books.manage` | Hidden |
| Leaf rows open the cheque sheet | `finance.cheques.read` | Rows not interactive without it |

## Empty, loading and error states

- **Loading:** `Skeleton` rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash); leaf skeletons in the sheet.
- **Empty:** `EmptyState` `chequeBooks.empty` with create CTA when permitted.
- **No match:** `chequeBooks.noMatch` with `common.clearFilters`.
- **Error:** `InlineLoadError` with `common.retry`; closed book shows the read-only notice.
- **Conflict:** inline `Alert` `chequeBooks.versionConflict` with reload.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `chequeBooks.title` | دسته چک | Cheque books |
| `chequeBooks.new` | ثبت دسته چک | Add cheque book |
| `chequeBooks.empty` | هنوز دسته چکی ثبت نشده. دسته‌ای را که از بانک گرفته‌اید ثبت کنید. | No cheque books yet. Add the book you got from the bank. |
| `chequeBooks.noMatch` | دسته‌ای با این فیلترها پیدا نشد. | No cheque books match these filters. |
| `chequeBooks.closedNotice` | این دسته بسته شده است؛ برگ جدیدی به آن اضافه نمی‌شود. چک‌های موجود بدون تغییر ماندند. | This book is closed. No new leaves can be added. Existing cheques are unchanged. |
| `chequeBooks.finish` | پایان دسته | Mark as finished |
| `chequeBooks.cancel` | ابطال دسته | Cancel book |
| `chequeBooks.cancelConfirm` | دسته ابطال شود؟ برگ‌های آن بدون تغییر می‌مانند. | Cancel this book? Its leaves stay unchanged. |
| `chequeBooks.serialOverlap` | این بازه سریال با دسته‌ای دیگر از همین بانک و سری تداخل دارد. | This serial range overlaps another book from the same bank and series. |
| `chequeBooks.loadError` | دسته‌های چک بارگذاری نشد. دوباره امتحان کنید. | Cheque books did not load. Try again. |

## Open questions

See the flow spec's `## Open questions`.
