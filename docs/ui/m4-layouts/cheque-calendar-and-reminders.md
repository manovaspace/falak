---
title: Cheque calendar and reminders — M4 layout draft
flow_spec: docs/flows/finance/cheque-calendar-and-reminders.md
routes: [/finance/cheques/calendar, /finance]
status: approved 2026-12-08
---

# Cheque calendar and reminders

Layout draft for [docs/flows/finance/cheque-calendar-and-reminders.md](../../flows/finance/cheque-calendar-and-reminders.md). Two surfaces: the calendar page (A) and the reminder strip on `/finance` (B). The calendar is a date-grouped row list at every width; there is no month grid.

## Component tree (existing pieces)

### A. Calendar (`/finance/cheques/calendar`)
- `AppShell` (by width)
- `AppListPage` (`max-w-6xl`); no `addAction`
  - Summary `Card`: `Stat` × 3 (current balance, prior due issued, opening balance for the range)
  - Filter: `Select` account or site (one at a time), `OptionalWheelDatePicker` from and to, chips
  - Body: one `RowList` per day; each day is a group header (`DataValue` Jalali date and weekday) with `Row`s for issued and received cheques and a day footer (`Stat`: issued due, received total, balance after issued)
  - `InfiniteScrollTrigger` for later ranges (`chequeCalendar.showMore`)

### B. Reminder strip (`/finance`)
- `AppShell`; `ModuleNavbar` above the finance tile grid
- Strip: `RowList variant="inset"` with a heading (`reminders.title`); one `Row` per non-zero kind, each with a count `Badge`, a short label and a chevron link
- Rows hidden when zero; whole strip hidden when every row is zero

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
A. /finance/cheques/calendar
├── MobileTopBar (menu · «سررسید چک‌ها» · bell)
├── Summary Card: مانده فعلی · سررسیدهای قبل · مانده ابتدای بازه
├── Filter row: [حساب ▾] [از ۱۴۰۵/۰۴/۰۱] [تا …] chips
├── Day group: شنبه ۱۴۰۵/۰۴/۰۲
│   ├── Row: پرداختنی · حسن م. · AB123 · ۲۵,۰۰۰,۰۰۰ ت
│   ├── Row: دریافتنی · علی ر. · ۴۰,۰۰۰,۰۰۰ ت
│   └── Footer: پرداختنی ۲۵م · دریافتنی ۴۰م · مانده بعد از چک‌ها ۱۲۰م
├── Day group: یکشنبه ۱۴۰۵/۰۴/۰۳ …
└── InfiniteScrollTrigger

B. /finance (reminder strip above tiles)
├── MobileTopBar
├── Strip (inset RowList) «یادآور چک»
│   ├── Row [۲] چک پرداختنی سه روز آینده با کسری مانده  ›
│   ├── Row [۱] چک دریافتنی امروز که واگذار نشده  ›
│   └── (hidden when zero)
└── Finance tile grid
```

### 768 px (tablet)

```text
A. Calendar
├── MobileTopBar / ShellHeader
├── Summary Card (3 Stats in one row)
├── Filter row (account and dates in one row)
├── Day groups in a 2-column grid (each group keeps its own rows)
└── InfiniteScrollTrigger

B. /finance
├── Strip (inset RowList, full width, rows stacked)
└── Finance tile grid (2 columns)
```

### 1440 px (desktop)

```text
A. Calendar
├── Breadcrumb (مالی › سررسید چک‌ها) · ShellHeader · ModuleNavbar
├── Summary Card (3 Stats, right-aligned balances)
├── Filter row
├── Day groups as full-width rows; each day shows a compact table:
│   ├── Essential: نوع · طرف حساب · سریال · مبلغ · وضعیت
│   └── Standard: حساب · سایت
└── InfiniteScrollTrigger

B. /finance
├── Breadcrumb · ShellHeader · ModuleNavbar
├── Strip (inset RowList, max-w-6xl, rows with counts)
└── Finance tile grid (3 columns)
```

## Permission gates (`can(permission)`)

| Element | Gate | Denied / scoped behaviour |
| --- | --- | --- |
| Calendar route | `finance.cheques.read` | `NotAllowed` |
| Account filter options | `finance.accounts.read` | Site filter only |
| Site filter options | `structure.sites.read` | Account filter only |
| Guarantee reminder row | `finance.guarantees.manage` | Row omitted (no text) |
| Strip | `finance.cheques.read` | Strip not rendered |

## Empty, loading and error states

- **Calendar loading:** day-group skeletons delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Calendar empty:** `EmptyState` `chequeCalendar.empty` with the range shown; no create action.
- **Calendar error:** `InlineLoadError` with `common.retry`.
- **Out-of-scope filter:** filter resets and shows `chequeCalendar.scopeReset`.
- **Strip loading:** nothing rendered until data resolves (no placeholder rows).
- **Strip empty:** not rendered; no empty copy.
- **Strip error:** single line `reminders.loadError` with `common.retry`; tiles still render.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `chequeCalendar.title` | سررسید چک‌ها | Cheque calendar |
| `chequeCalendar.balanceNow` | مانده فعلی | Current balance |
| `chequeCalendar.priorDue` | سررسیدهای قبل از این بازه | Due before this range |
| `chequeCalendar.openingBalance` | مانده ابتدای بازه | Opening balance |
| `chequeCalendar.afterCheques` | مانده بعد از چک‌های پرداختنی | Balance after cheques we pay |
| `chequeCalendar.empty` | در این بازه چکی سررسید نمی‌شود. | No cheques fall due in this range. |
| `chequeCalendar.scopeReset` | فیلتر به حساب‌ها یا سایت‌های مجاز شما برگشت. | The filter was reset to the accounts and sites you can see. |
| `chequeCalendar.rangeClamped` | بازه به حداکثر مجاز کوتاه شد. | The range was shortened to the maximum allowed. |
| `reminders.title` | یادآور چک | Cheque reminders |
| `reminders.issuedShort` | چک پرداختنی سه روز آینده، با کسری مانده در حساب | Cheques we pay due in 3 days, short on balance |
| `reminders.receivedToday` | چک دریافتی امروز که هنوز واگذار نشده | Received cheques due today, not deposited |
| `reminders.delivered` | چک تحویل‌شده که در صیاد ثبت نشده | Delivered cheques not yet registered in Sayad |
| `reminders.guarantees` | ضمانت‌های گذشته از موعد | Guarantees past their return date |
| `reminders.loadError` | یادآورها بارگذاری نشد. | Reminders did not load. |

## Open questions

See the flow spec's `## Open questions`. Layout question: whether the calendar summary stays sticky on phones (recommended default: no, it scrolls away).
