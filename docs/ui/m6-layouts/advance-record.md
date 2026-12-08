---
title: Record advance sheet — M6 layout draft
flow_spec: docs/flows/people/advances.md
routes: [/people/staff/[id]]
status: draft, pending owner approval
---

# Record advance sheet (`/people/staff/[id]`, advance sheet)

Layout draft for [docs/flows/people/advances.md](../../flows/people/advances.md). One `Sheet`, opened from the account block of [employee-party](employee-party.md). The party is fixed (shown, not picked).

## Component tree (kit)

- `Sheet` (`SheetHeader` «ثبت پیش‌پرداخت», `SheetContent`, `SheetFooter`)
- `Field` کارمند (read-only name)
- `Stat` مانده فعلی (owed; hidden without `finance.entries.read`)
- `AmountInput mode="digits"` مبلغ (تومان), with `quick` preset chips
- `Select` حساب (accounts the caller may pay from at that site; names only)
- `Select` روش پرداخت (closed list: نقدی, حوالهٔ بانکی, …)
- `WheelDateTimePicker` زمان پرداخت (default now, Asia/Tehran)
- `Textarea` یادداشت (500 characters)
- `Alert` (destructive) for refusals
- `Button` «انصراف» and «ثبت پیش‌پرداخت»

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
Sheet (full)
SheetHeader: ← ثبت پیش‌پرداخت
Field کارمند: علی رضایی
Stat: مانده فعلی ۱۲,۰۰۰,۰۰۰ تومان     (hidden without finance.entries.read)
AmountInput: مبلغ (تومان) [ ۳,۰۰۰,۰۰۰ ]  chips: [۱M] [۲M] [۵M]
Select حساب: [صندوق اصلی ▾]
Select روش: [نقدی ▾]
WheelDateTimePicker: زمان پرداخت [۱۶ آذر ۱۴۰۵ ۱۴:۰۰]
Textarea یادداشت
SheetFooter: [انصراف]  [ثبت پیش‌پرداخت]
```

### 768 px (tablet)

```text
Sheet (side, half width)
  Row: کارمند | مانده فعلی
  Row: مبلغ | حساب
  Row: روش | زمان پرداخت
  Textarea full width
  SheetFooter: [انصراف] [ثبت پیش‌پرداخت]
```

### 1440 px (desktop)

```text
Sheet (side, max-w-md)
  One column, as 390 without the chips row
```

## Permission gates

| Element | Gate | Denied or missing behaviour |
| --- | --- | --- |
| Sheet | `people.manage`, `people.payroll.read` | Not opened |
| Owed figure | `finance.entries.read` | Hidden |
| Account picker | `finance.payments.record` on the site | Only payable accounts listed |
| Submit | `finance.entries.write` and `finance.payments.record` | Server refusal shown |

## Empty, loading and error states

- **Loading:** `Skeleton` in the owed `Stat` only; the form stays usable.
- **Error (owed figure):** text «مانده نمایش داده نشد.» with `Button` «تلاش دوباره» in the `Stat` area; the form stays usable.
- **Empty (no payable account):** `EmptyState` «حسابی برای پرداخت از این مرکز ندارید.» Submit disabled.
- **Validation:** amount must be a whole positive Toman (digits mode; a decimal cannot be typed). Copy under the field.
- **Error (submit):** `Alert` (destructive) with the refusal copy; values kept.
- **Masked:** the owed figure is absent for a viewer without `finance.entries.read` (not masked; the route is not returned).
- **Refused:** `EmptyState` «به این بخش دسترسی ندارید» when People permissions are missing; the server refuses the submit when the finance keys are missing.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `advance.title` | ثبت پیش‌پرداخت | Record advance |
| `advance.amount` | مبلغ (تومان) | Amount (Toman) |
| `advance.account` | حساب | Account |
| `advance.method` | روش پرداخت | Payment method |
| `advance.paidAt` | زمان پرداخت | Paid at |
| `advance.owed` | مانده فعلی | Current balance |
| `advance.owedUnavailable` | مانده نمایش داده نشد. | Balance not shown. |
| `advance.amountRule` | مبلغ باید تومان کامل و بیشتر از صفر باشد. | The amount must be a whole Toman and more than zero. |
| `advance.noAccount` | حسابی برای پرداخت از این مرکز ندارید. | You have no account to pay from at this site. |
| `advance.refusedCategory` | دستهٔ پیش‌پرداخت در سازمان تعریف نشده است. | The organisation has no advance category yet. |
| `advance.refusedNotStaff` | این طرف حساب کارمند نیست. ابتدا کارمند را وصل کنید. | This party is not an employee. Link the employee first. |

## Open questions

See [docs/flows/people/advances.md](../../flows/people/advances.md#open-questions).
