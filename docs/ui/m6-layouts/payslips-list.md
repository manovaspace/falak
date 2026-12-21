---
title: Payslips list — M6 layout draft
flow_spec: docs/flows/people/payslips.md
routes: [/people/payroll]
status: approved 2026-12-08
---

# Payslips list (`/people/payroll`)

Layout draft for [docs/flows/people/payslips.md](../../flows/people/payslips.md). Kit components only. The list uses the kit `ListPage` template: `RowList` / `Row` below `lg`, `EntityDataTable` from `lg`.

## Component tree (kit)

- `ShellHeader` / `MobileTopBar` (experimental), title «حقوق»
- `ListPage` (experimental template): search (`SearchInput`), `FilterSheet` (period select, status), count in the search placeholder
- Period: `Select` of Jalali months (last 24 months, default current, `Asia/Tehran`) inside the filter sheet. No kit month picker exists (kit gap, see the owner review)
- Action row: `Button` «ساخت فیش‌های دوره» (`people.manage`)
- Generation summary: `Alert` (inline, info or warning) with counts
- `FloatingActionButton` below `lg` for generate
- `RowList` (`variant="flush"`) of `Row` cards below `lg`; `EntityDataTable` from `lg`
- Each row opens the payslip detail `Sheet` (see [payslip-detail](payslip-detail.md))
- `Badge` for status: پیش‌نویس, تأییدشده, پرداخت‌شده, باطل

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
MobileTopBar (menu · «حقوق» · bell)
SearchInput: جستجوی کارمند (۱۲ فیش)           [فیلتر ⚙]
Chips: آذر ۱۴۰۵ ✕
Alert (after generate): ۸ فیش ساخته شد · ۱ قفل · ۲ بدون اتصال
RowList
  Row: علی رضایی                [پیش‌نویس]
       خالص ۹,۰۰۰,۰۰۰ تومان
  Row: مریم احمدی               [تأییدشده]
       خالص ۷,۲۰۰,۰۰۰ تومان
FAB: ساخت فیش‌ها
```

### 768 px (tablet)

```text
MobileTopBar
Toolbar row: SearchInput · [فیلتر ⚙] · [ساخت فیش‌های دوره]
Alert (summary)
RowList (2-column card grid)
```

### 1440 px (desktop)

```text
ShellHeader · ModuleNavbar
Container (max-w-6xl)
  Toolbar: SearchInput · period Select · [ساخت فیش‌های دوره]
  Alert (summary, full width)
  EntityDataTable
    Essential: کارمند · وضعیت · خالص (تومان)
    Standard (lg only): پایه · اضافه · کسر · به‌روز شده
```

## Permission gates

| Element | Gate | Denied or missing behaviour |
| --- | --- | --- |
| Route | `people.payroll.read` | Refused: «به این بخش دسترسی ندارید» |
| Generate button | `people.manage` | Hidden |
| Row action (open sheet) | `people.payroll.read` | Row is not a link for a viewer without read |
| Approve, void, pay buttons in the sheet | per flow spec | Hidden, not disabled |

## Empty, loading and error states

- **Loading:** `Skeleton` rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty:** `EmptyState` «هنوز فیشی برای این ماه نیست. با «ساخت فیش‌های دوره» شروع کنید.» Generate is the only action.
- **Empty (no linked staff):** `EmptyState` «کارمندی برای ساخت فیش نیست.»
- **Error:** `Alert` (destructive) with `Button` «تلاش دوباره». Generation errors stay in the toolbar area as inline `Alert`; no toast.
- **Masked:** not applicable on this route; a viewer without payroll read is refused and sees no row at all.
- **Refused:** `EmptyState` with «به این بخش دسترسی ندارید».

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `payslips.title` | حقوق | Payroll |
| `payslips.generate` | ساخت فیش‌های دوره | Generate payslips |
| `payslips.summary` | {created} فیش ساخته شد · {locked} قفل · {unlinked} بدون اتصال · {inactive} غیرفعال | {created} created · {locked} locked · {unlinked} unlinked · {inactive} inactive |
| `payslips.empty` | هنوز فیشی برای این ماه نیست. با «ساخت فیش‌های دوره» شروع کنید. | No payslips for this month yet. Start with Generate payslips. |
| `payslips.noLinked` | کارمندی برای ساخت فیش نیست. | No employees to pay. |
| `payslips.status.draft` | پیش‌نویس | Draft |
| `payslips.status.approved` | تأییدشده | Approved |
| `payslips.status.paid` | پرداخت‌شده | Paid |
| `payslips.status.void` | باطل | Void |
| `payslips.net` | خالص | Net |

## Open questions

See [docs/flows/people/payslips.md](../../flows/people/payslips.md#open-questions) and the owner review.
