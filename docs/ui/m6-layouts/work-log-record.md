---
title: Record work log sheet — M6 layout draft
flow_spec: docs/flows/people/work-logs.md
routes: [/people/work-logs]
status: draft, pending owner approval
---

# Record work log sheet (`/people/work-logs`, record sheet)

Layout draft for the record step in [docs/flows/people/work-logs.md](../../flows/people/work-logs.md). One `Sheet` (full on phone, dialog from `md` as a `Sheet` side panel on desktop). Footer: secondary first, primary last. No toast on success: the sheet closes and the new row shows in the list.

## Component tree (kit)

- `Sheet` (`SheetHeader`, `SheetTitle` «ثبت ساعت», `SheetContent`, `SheetFooter`)
- `Select` site (permitted sites only; hidden when there is one site)
- `Combobox` person (engagements at the site; names only; G8)
- `WheelDatePicker` date (Jalali, default today in `Asia/Tehran`)
- Hourly: two `Input` fields (hours, minutes); the form stores minutes
- Daily: `Input` shifts with a stepper (1 to 10)
- `Textarea` note (500 characters)
- `Alert` (destructive) inline for refusals
- `Button` «انصراف» (secondary, left) and «ثبت» (primary, right)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
Sheet (full)
SheetHeader: ← ثبت ساعت
Field مرکز:        [شعبه مرکزی ▾]
Field کارمند:      [علی رضایی ▾]   (names only)
Field تاریخ:       [۱۶ آذر ۱۴۰۵]  (WheelDatePicker)
Field ساعت:        [ ۷ ] ساعت  [ ۳۰ ] دقیقه     (hourly)
  or Field شیفت:   [ − ] ۱ [ + ]                 (daily)
Field یادداشت:     [Textarea]
SheetFooter: [انصراف]  [ثبت]     (44 px each)
```

### 768 px (tablet)

```text
Sheet (side, half width)
  Two columns: مرکز | کارمند ; تاریخ | ساعت
  Textarea full width
  SheetFooter: [انصراف] [ثبت]
```

### 1440 px (desktop)

```text
Sheet (side, max-w-md)
  Same as 768 in one column
  SheetFooter: [انصراف] [ثبت]
```

## Permission gates

| Element | Gate | Denied or missing behaviour |
| --- | --- | --- |
| Sheet | `people.work_logs.record` | Not opened |
| Site picker | Permitted sites only | Only permitted sites listed |
| Submit | `people.work_logs.record` at the chosen site | Submit disabled; server refusal shown |

## Empty, loading and error states

- **Loading (picker):** `Skeleton` in the person `Combobox`.
- **Empty (no person at site):** `EmptyState` «کارمند ساعتی یا روزمزدی در این مرکز نیست.» Submit disabled.
- **Validation:** minutes 1 to 1440 (hourly) and shifts 1 to 10 (daily) checked before submit; copy under the field.
- **Error (submit):** `Alert` (destructive) inside the sheet with the refusal copy from the flow spec. The entered values are kept.
- **Masked:** no money fields exist in this sheet, so nothing is masked. The rate is never shown.
- **Refused:** `EmptyState` «در این مرکز ثبت ساعت ندارید» when no site is permitted.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `workLog.hours` | ساعت | Hours |
| `workLog.minutes` | دقیقه | Minutes |
| `workLog.shiftsLabel` | تعداد شیفت | Shifts |
| `workLog.person` | کارمند | Employee |
| `workLog.site` | مرکز | Site |
| `workLog.date` | تاریخ | Date |
| `workLog.note` | یادداشت | Note |
| `workLog.minutesRange` | ساعت باید بین ۱ دقیقه و ۲۴ ساعت باشد. | Time must be between 1 minute and 24 hours. |
| `workLog.shiftsRange` | شیفت باید بین ۱ و ۱۰ باشد. | Shifts must be between 1 and 10. |
| `workLog.refusedDayTaken` | برای این کارمند در این روز ساعت یا شیفت ثبت شده است. | This employee already has time logged for this day. |
| `workLog.refusedInvalid` | ثبت انجام نشد. نوع همکاری، نرخ و تاریخ این کارمند را بررسی کنید. | Could not record. Check the employee's engagement, rate and date. |

## Open questions

See [docs/flows/people/work-logs.md](../../flows/people/work-logs.md#open-questions).
