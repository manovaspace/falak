---
title: Payslip detail sheet — M6 layout draft
flow_spec: docs/flows/people/payslips.md
routes: [/people/payroll]
status: approved 2026-12-08
---

# Payslip detail sheet (`/people/payroll`, one record sheet)

Layout draft for [docs/flows/people/payslips.md](../../flows/people/payslips.md) and the settlement step of [docs/flows/people/advances.md](../../flows/people/advances.md). One full `Sheet` for the record: detail, note edit, settlement and pay switch inside it, and it resets to detail on close. Footers put secondary actions first and the primary action last. Confirm dialogs put cancel first.

## Component tree (kit)

- `Sheet` (full, `SheetHeader`, `SheetTitle`, `SheetContent`, `SheetFooter`) — title = employee name
- Status `Badge` and period text
- Lines: `Table` (`TableRow`, `TableCell`) on desktop; `RowList`/`Row` on phone. Label from `kind` (base, allowance, work, KPI bonus, deduction), amount `DataValue` in Toman
- Totals: `Stat` (خالص) and `DataValue` rows (gross, deduction)
- Finance block: entry, payment, paid-at (no ids shown); `Alert` (warning) «تغییر کرده است» when `behind`
- Note: `Textarea` (draft only; 500 characters)
- Settlement: `AmountInput mode="digits"` in Toman, cap line; `Button` «ذخیرهٔ کسر»
- Pay step: `Select` money account (names), `Select` method (closed list), cash-to-pay `DataValue`
- Reason: `Textarea` (required for void, void payment)
- `ConfirmDialog` for approve, void, pay, reverse payment (cancel first, action last)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
Sheet (full)
SheetHeader: ← علی رضایی · آذر ۱۴۰۵ · [پیش‌نویس]
Stat: خالص ۹,۰۰۰,۰۰۰ تومان
RowList
  Row: حقوق پایه            ۶,۰۰۰,۰۰۰
  Row: کار ساعتی            ۲,۸۰۰,۰۰۰
  Row: پاداش KPI            ۱,۲۰۰,۰۰۰
  Row: کسر                  (۱,۰۰۰,۰۰۰)
Alert (warning, only if behind): تغییر کرده است
Card کسر از پیش‌پرداخت: [۱,۰۰۰,۰۰۰ تومان]  مانده: ۳,۰۰۰,۰۰۰
SheetFooter (sticky): [انصراف] [ذخیرهٔ کسر]   (44 px, secondary first)
```

### 768 px (tablet)

```text
Sheet (full, two columns)
  Left: Table of lines; Stat خالص
  Right: Note Textarea; settlement Card; finance Card
SheetFooter: [باطل] [انصراف] [تأیید فیش]
```

### 1440 px (desktop)

```text
Sheet (full, max-w-3xl content)
  Table: خط | نوع | مبلغ
  Side column: Stat خالص · finance state · settlement
  Footer: [باطل] ... [انصراف] [ادامه به پرداخت]
```

## Actions by status

| Status | Shown | Hidden |
| --- | --- | --- |
| `draft` | Note edit, settlement, approve (`finance.entries.write`), void (`finance.entries.void`) | Pay, reverse payment |
| `approved` | Pay (`finance.payments.record`), void | Note, settlement |
| `paid` | Reverse payment (`finance.payments.void`) | Pay, settlement |
| `void` | Read only | All actions |

## Permission gates

| Element | Gate | Denied or missing behaviour |
| --- | --- | --- |
| Sheet | `people.payroll.read` | Refused before the sheet opens |
| Note, settlement, generate | `people.manage` | Hidden |
| Approve | `finance.entries.write` | Hidden |
| Void | `finance.entries.void` | Hidden |
| Pay | `finance.payments.record` on the account's site | Hidden; account picker lists only payable accounts |
| Reverse payment | `finance.payments.void` on the site | Hidden |

## Empty, loading and error states

- **Loading:** `Skeleton` lines and `Skeleton` Stat, delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty (no lines):** not expected; if the server sends none, `EmptyState` «ردیفی در این فیش نیست.»
- **Error (load):** `Alert` (destructive) with `Button` «تلاش دوباره» inside the sheet.
- **Error (action):** `Alert` inside the sheet with the refusal copy from the flow spec; the sheet stays open and the input is kept.
- **Masked:** the sheet is refused to a viewer without `people.payroll.read`; no amount is rendered. G4 means a manage-only caller may still receive amounts in the response; the UI renders nothing for them.
- **Refused:** `EmptyState` «به این بخش دسترسی ندارید» inside the sheet.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `payslips.lineBase` | حقوق پایه | Base pay |
| `payslips.lineAllowance` | اضافه‌پرداخت | Allowance |
| `payslips.lineWork` | کار ساعتی یا روزمزد | Hourly or daily work |
| `payslips.lineKpi` | پاداش KPI | KPI bonus |
| `payslips.lineDeduction` | کسر | Deduction |
| `payslips.behind` | بعد از تأیید، اطلاعات کارمند تغییر کرده است. برای به‌روز شدن فیش را دوباره بسازید. | The employee changed after approval. Regenerate the payslip to update it. |
| `payslips.settlementCap` | حداکثر {amount} تومان (کمتر از خالص و مانده) | Up to {amount} Toman (below net and the open balance) |
| `payslips.cashToPay` | پرداخت نقدی | Cash to pay |
| `payslips.reasonRequired` | دلیل را بنویسید. | Write a reason. |
| `payslips.confirmApprove` | فیش تأیید شود؟ بعد از تأیید، فیش ویرایش نمی‌شود. | Approve this payslip? It cannot be edited after approval. |
| `payslips.confirmPay` | {amount} تومان از {account} پرداخت شود؟ | Pay {amount} Toman from {account}? |

## Open questions

See [docs/flows/people/payslips.md](../../flows/people/payslips.md#open-questions) and [docs/flows/people/advances.md](../../flows/people/advances.md#open-questions).
