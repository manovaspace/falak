---
title: Set engagement rate sheet — M6 layout draft
flow_spec: docs/flows/people/work-logs.md
routes: [/people/staff/[id]]
status: draft, pending owner approval
---

# Set engagement rate sheet (`/people/staff/[id]`, rate sheet)

Layout draft for the rate step in [docs/flows/people/work-logs.md](../../flows/people/work-logs.md). One `Sheet`. Opens from the rate block of [employee-party](employee-party.md). Owner only (`people.manage` and `people.payroll.read`).

## Component tree (kit)

- `Sheet` (`SheetHeader` «تنظیم نرخ», `SheetContent`, `SheetFooter`)
- `Field` نوع همکاری (read-only `Badge`: ساعتی or روزمزد)
- `AmountInput mode="digits"` in Toman, unit «تومان»; the form sends Toman × 10
- `Alert` (info): «نرخ جدید فقط از تاریخ مشخص‌شده اعمال می‌شود. نرخ قبلی تغییر نمی‌کند.»
- `WheelDatePicker` تاریخ اعمال (Jalali)
- `Alert` (destructive) for refusals
- `Button` «انصراف» (secondary) and «ثبت نرخ» (primary)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
Sheet (full)
SheetHeader: ← تنظیم نرخ
Badge: ساعتی
Field نرخ (تومان در ساعت): [ ۳۵۰,۰۰۰ ]        (AmountInput, 44 px)
Field از تاریخ:            [۱ دی ۱۴۰۵]        (WheelDatePicker)
Alert (info): نرخ قبلی تغییر نمی‌کند.
SheetFooter: [انصراف]  [ثبت نرخ]
```

### 768 px (tablet)

```text
Sheet (side, half width)
  Field نرخ | Field از تاریخ (two columns)
  Alert (info)
  SheetFooter: [انصراف] [ثبت نرخ]
```

### 1440 px (desktop)

```text
Sheet (side, max-w-md)
  Same as 768 in one column
```

## Permission gates

| Element | Gate | Denied or missing behaviour |
| --- | --- | --- |
| Sheet | `people.manage` and `people.payroll.read` | Not opened; the rate block is not shown |
| Submit | Same | Refused by the server if missing |

## Empty, loading and error states

- **Loading:** not applicable; the sheet opens with the engagement type from the page. The rate history cannot be loaded (G7) and the sheet says so.
- **Empty (no hourly or daily type):** `EmptyState` «این نوع همکاری نرخ ساعتی یا روزمزدی ندارد.» Submit disabled.
- **Validation:** amount must be a whole positive Toman; decimal typing is blocked by the digits mode and checked again before submit.
- **Error (submit):** `Alert` (destructive) with the refusal copy; the values are kept.
- **Masked:** not applicable; the sheet is only for viewers who hold the rate permissions.
- **Refused:** `EmptyState` «به این بخش دسترسی ندارید».

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `workLog.setRate` | تنظیم نرخ | Set rate |
| `workLog.rateUnitHour` | تومان در ساعت | Toman per hour |
| `workLog.rateUnitShift` | تومان در شیفت | Toman per shift |
| `workLog.rateEffective` | از تاریخ | Effective from |
| `workLog.rateNote` | نرخ جدید فقط از تاریخ مشخص‌شده اعمال می‌شود. نرخ قبلی تغییر نمی‌کند. | The new rate applies from the date chosen. The previous rate does not change. |
| `workLog.refusedFractionalRate` | نرخ باید تومان کامل باشد. | The rate must be a whole number of Toman. |
| `workLog.refusedRateDate` | برای این تاریخ نرخ ثبت شده است. | A rate already exists for this date. |
| `workLog.rateHistoryUnavailable` | تاریخچهٔ نرخ هنوز نمایش داده نمی‌شود. | Rate history is not shown yet. |

## Open questions

See [docs/flows/people/work-logs.md](../../flows/people/work-logs.md#open-questions) (G7 rate history).
