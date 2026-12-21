---
title: Employee as a party — M6 layout draft
flow_spec: docs/flows/people/employee-party.md
routes: [/people/staff/[id]]
status: approved 2026-12-08
---

# Employee as a party (`/people/staff/[id]`)

Layout draft for [docs/flows/people/employee-party.md](../../flows/people/employee-party.md). Uses kit components only, from `@manovaspace/ui` (`dist/agents/index.md`). The page title sits in the shell header (no duplicate `h1`).

## Component tree (kit)

- `ShellHeader` (desktop) or `MobileTopBar` (experimental, below `lg`), title «کارمند»
- `Breadcrumb` (desktop only): کارکنان › name
- `Tabs` (`TabsList`, `TabsTrigger`, `TabsContent`): «خلاصه» (active) · «حقوق» · «ساعت» (hourly and daily only)
- Party block `Card` (`CardHeader`, `CardTitle`, `CardContent`):
  - name, `Badge` (active / inactive), staff role label
  - `Field` rows (`DataValue` for dates): نوع همکاری, مرکز, از تاریخ, تا تاریخ
  - link «پروندهٔ طرف حساب» (`Button` variant link) — shown with `parties.read`
  - `Alert` (info) «در انتظار اتصال» when no party link (G1)
- Account block `Card` (needs `finance.entries.read`): `Stat` مانده (owed), link «حساب جاری»; `Button` «ثبت پیش‌پرداخت» → advance sheet
- Pay block `Card`: `DataValue` rows base wage, allowances, deductions, KPI, net (local, from the People document) and the payslip status `Badge` for the period
- Rate block `Card` (hourly and daily only): current rate unknown (G7); `Button` «تنظیم نرخ» → rate sheet
- Hours block (hourly and daily only): `RowList` of logs for the month (hours only), link «ثبت ساعت» → work logs
- Advances list: part of the account statement; no separate list (G13)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
MobileTopBar (back · «کارمند» · bell)
Tabs: [خلاصه | حقوق | ساعت]
Card: علی رضایی  [فعال]
      کارمند · نوع همکاری: ساعتی · مرکز: شعبه مرکزی
      از ۱۴۰۵/۰۱/۰۱       [پروندهٔ طرف حساب ›]
Card: حساب
      Stat: مانده (تومان) ۱۲,۰۰۰,۰۰۰          [ثبت پیش‌پرداخت]  (44 px)
Card: حقوق دورهٔ آذر ۱۴۰۵  [پیش‌نویس]
      پایه · اضافه · کسر · خالص
Card: نرخ ساعتی  [تنظیم نرخ]
RowList: ساعت این ماه (ساعت و شیفت فقط)
```

### 768 px (tablet)

```text
MobileTopBar
Tabs: [خلاصه | حقوق | ساعت]
Grid 2 columns:
  Card party (left) | Card account (right)
  Card pay (left)   | Card rate and hours (right)
```

### 1440 px (desktop)

```text
ShellHeader · Breadcrumb (کارکنان › علی رضایی)
Container (max-w-5xl)
  Tabs: [خلاصه | حقوق | ساعت]
  Grid 3 columns: Card party | Card account | Card pay
  Card rate + hours (full width below)
```

## Permission gates (`can(permission)` and the People manifest)

| Element | Gate | Denied or missing behaviour |
| --- | --- | --- |
| Route and all tabs | `people.manage` and `people.payroll.read` | Refused: `NotAllowed` copy «به این بخش دسترسی ندارید» |
| Account block | `finance.entries.read` | Block absent |
| Party link | `parties.read` | Link absent |
| Engagement type edit | `parties.write` | Read-only type with a note |
| Advance button | `finance.entries.write` and `finance.payments.record` | Button hidden |
| Rate button | `people.manage` and `people.payroll.read` | Button hidden (always, on this route) |
| Hours block | `people.work_logs.record` at the site | Hours block absent |

## Empty, loading and error states

- **Loading:** `Skeleton` card bodies, delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty (no party link):** `Alert` «این کارمند هنوز به طرف حساب وصل نیست. با ذخیرهٔ دوبارهٔ کارمند، اتصال ساخته می‌شود.» Advance, rate and hours actions disabled.
- **Empty (no engagement):** «نوع همکاری ثبت نشده است.» Hours tab hidden.
- **Error:** `Alert` (destructive) «اطلاعات کارمند بارگذاری نشد.» with `Button` «تلاش دوباره». Each block loads on its own.
- **Masked:** not applicable on this route; the route is refused to a viewer without payroll read. The account block is absent, not masked, without `finance.entries.read`.
- **Refused:** `EmptyState` with «به این بخش دسترسی ندارید». A `module_not_enabled` answer shows «این بخش برای سازمان شما فعال نیست».

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `employeeParty.notLinked` | این کارمند هنوز به طرف حساب وصل نیست. با ذخیرهٔ دوبارهٔ کارمند، اتصال ساخته می‌شود. | This employee is not linked to a party yet. Save the employee again to link it. |
| `employeeParty.engagementType` | نوع همکاری | Engagement type |
| `employeeParty.viewParty` | پروندهٔ طرف حساب | View party |
| `employeeParty.owed` | مانده | Balance |
| `employeeParty.setRate` | تنظیم نرخ | Set rate |
| `employeeParty.hours` | ساعت این ماه | Hours this month |
| `employeeParty.noHours` | برای این ماه ساعتی ثبت نشده است. | No hours logged this month. |
| `employeeParty.typeHourly` | ساعتی | Hourly |
| `employeeParty.typeDaily` | روزمزد | Daily |

## Open questions

See [docs/flows/people/employee-party.md](../../flows/people/employee-party.md#open-questions) and the owner review.
