---
title: Pay by cheque and cheque transitions — M4 layout draft
flow_spec: docs/flows/finance/cheque-payments-and-transitions.md
routes: [/finance/cheques, /finance/expenses]
status: draft, pending owner approval
---

# Pay by cheque and transitions

Layout draft for [docs/flows/finance/cheque-payments-and-transitions.md](../../flows/finance/cheque-payments-and-transitions.md). Two surfaces: the existing `PaymentSheet` with a cheque picker (A), and the cheque sheet footer plus transition dialogs (B).

## Component tree (existing pieces)

### A. `PaymentSheet` with method «چک»
- `ResponsiveSheet` (`variant="full"`, existing payment sheet)
  - Method `Button` group: cash · card · transfer · **cheque** (`aria-pressed`)
  - When cheque: `PickerTrigger` → `Dialog` with `RowList` of eligible cheques (`Row`: serial, counterparty, amount, due date); amount and money account `read-only`
  - Existing fields unchanged: amount, paid-at, reference, note; footer `common.cancel` then submit

### B. Cheque sheet transitions
- Cheque `ResponsiveSheet` (from the register) with `SheetFooter`: secondary first; primary = first allowed action; remaining actions in `DropdownMenu` (`⋯`)
- Transition `Dialog` (one per kind), fields only for that kind:
  - **Register:** Sayad ID `Input` (16 digits, `ltr`)
  - **Deliver / confirm / clear:** no fields, confirm only
  - **Deposit:** deposit account `Select` (optional)
  - **Transfer:** supplier `EntityPicker` (optional)
  - **Cancel / return / reverse:** reason `Textarea` (required)
  - **Bounce:** bounce date `WheelDatePicker`, reason `Textarea` (required), certificate (`Input` file, uploaded first; list of certificates already on the cheque), bank fee `AmountInput` + fee category `Select` or fee account `Select`, follow-up `Textarea` and follow-up date
- `AlertDialog` used only for the owner reverse-bounce (risky): cancel first, confirm last
- Replacement: create view of the register sheet with `replaces_cheque_id` banner

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
A. PaymentSheet (method: چک)
├── SheetHeader (× · ثبت پرداخت)
├── Method buttons: [نقد] [کارت] [انتقال] [چک ✓]
├── PickerTrigger: «انتخاب چک» → RowList
│   └── Row: سریال ۱۲۳۴۵۶ · حسن م. · ۲۵,۰۰۰,۰۰۰ ت · سررسید ۱۴۰۵/۰۴/۰۱
├── amount (locked) · حساب (locked)
├── paid-at · reference · note
└── SheetFooter: [انصراف] | [ثبت پرداخت]

B. Cheque sheet (issued, delivered)
├── SheetHeader (× · سریال · طرف حساب · status badge)
├── Facts · Sayad ticks · Attachments · Timeline
└── SheetFooter: [عودت ⋯] | [ثبت پاس شدن]   ⋯ menu: [ثبت برگشت] [ثبت چک جایگزین]
    └── Dialog «ثبت برگشت»: تاریخ برگشت · دلیل* · گواهی عدم پرداخت (فایل) · کارمزد · پیگیری
```

### 768 px (tablet)

```text
A. PaymentSheet
├── SheetHeader
├── Method buttons (one row)
├── Two columns: [PickerTrigger + RowList] | [amount · حساب · paid-at]
├── reference · note
└── SheetFooter: [انصراف] | [ثبت پرداخت]

B. Cheque sheet
├── SheetHeader
├── Two columns: Facts | Sayad ticks + Bounce block
├── Attachments | Timeline
└── SheetFooter: [عودت ⋯] | [primary]
    └── Transition Dialog: max-w 2xl, two-column fields
```

### 1440 px (desktop)

```text
A. PaymentSheet (wide)
├── SheetHeader
├── Grid: [method · picker (RowList table)] | [amount · حساب · paid-at · reference · note]
└── SheetFooter: [انصراف] | [ثبت پرداخت]

B. Cheque sheet (wide)
├── SheetHeader · status badge
├── Grid: Facts | Sayad ticks · Bounce block · discrepancy link
├── Attachments | Timeline (table)
└── SheetFooter: [عودت] [ثبت برگشت] ⋯ [ثبت چک جایگزین]
    └── Dialogs open centred, same fields as 768
```

## Permission gates (`can(permission)`)

| Element | Gate | Denied / scoped behaviour |
| --- | --- | --- |
| Method «چک» | `finance.payments.record` | Method hidden for payments without the key |
| Cheque picker | `finance.cheques.read` | Method disabled with hint `chequePay.needsRead` |
| Register, deliver, confirm, deposit | `finance.cheques.write` | Action hidden |
| Clear, bounce, transfer, return, replacement | `finance.cheques.settle` | Action hidden |
| Cancel | `finance.cheques.cancel` | Action hidden |
| Owner reverse bounce | `finance.cheques.settle` and organization owner role (API) | Hidden for everyone else; no permission key exists (see flow gaps) |
| Discrepancy link | `discrepancies.read` | Hidden |
| Bank fee account `Select` | `finance.accounts.read` | Field hidden; fee category only |

## Empty, loading and error states

- **Picker loading:** list skeleton inside the dialog.
- **No drafted leaves:** `EmptyState` `chequePay.noLeaves` with link to books when permitted.
- **No received cheques:** `EmptyState` `chequePay.noReceived`.
- **Submit errors:** inline `Alert` under the affected field; typed values kept. `cheque_already_linked_to_payment` keeps the picker open.
- **Stale status:** `Alert` `cheques.stateChanged` with reload action.
- **Owner-only:** `Alert` `cheques.ownerOnly` if the action is somehow reached.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `chequePay.method` | چک | Cheque |
| `chequePay.pickIssued` | انتخاب برگ چک | Choose a cheque leaf |
| `chequePay.pickReceived` | انتخاب چک دریافتی | Choose a received cheque |
| `chequePay.noLeaves` | برگ چک آماده‌ای نیست. ابتدا دسته چک را ثبت کنید. | No cheque leaves ready. Add a cheque book first. |
| `chequePay.noReceived` | چک دریافتی‌ای برای این پرداخت نیست. | No received cheque to use here. |
| `chequePay.bouncedListed` | چک برگشتی؛ محاسبه نمی‌شود | Bounced cheque; not counted |
| `chequePay.lockedNote` | مبلغ و حساب از روی چک گرفته شده است. | Amount and account come from the cheque. |
| `cheques.actions.register` | ثبت در صیاد | Register in Sayad |
| `cheques.actions.deliver` | ثبت تحویل | Record delivery |
| `cheques.actions.clear` | ثبت پاس شدن | Record clearing |
| `cheques.actions.bounce` | ثبت برگشت | Record bounce |
| `cheques.actions.return` | عودت چک | Return cheque |
| `cheques.actions.confirm` | تایید در صیاد | Confirm in Sayad |
| `cheques.actions.deposit` | واگذاری به بانک | Deposit to bank |
| `cheques.actions.transfer` | انتقال در صیاد | Transfer in Sayad |
| `cheques.actions.cancel` | ابطال برگ | Cancel leaf |
| `cheques.actions.replace` | ثبت چک جایگزین | Record replacement cheque |
| `cheques.actions.reverseBounce` | اصلاح: ثبت برگشت پس از پاس شدن | Correct: record bounce after clearing |
| `cheques.reasonRequired` | دلیل را بنویسید. | Enter a reason. |
| `chequeBounce.noFeeCategory` | دسته‌بندی «کارمزد بانک» فعال نیست. یک دسته بسازید یا دسته‌ای انتخاب کنید. | The bank fee category is not set up. Create it or choose one. |
| `cheques.stateChanged` | وضعیت این چک تغییر کرده است. صفحه به‌روز شد. | This cheque has changed. The page has been refreshed. |
| `cheques.ownerOnly` | فقط مالک سازمان می‌تواند این کار را انجام دهد. | Only the organization owner can do this. |
| `cheques.periodClosed` | دوره مالی این تاریخ بسته است. | The financial period for this date is closed. |

Actions use verbs. Titles of destructive dialogs name the consequence; the cancel button is always first.

## Open questions

See the flow spec's `## Open questions`. Layout question: whether the bounce dialog should be a multi-step sheet on phones (recommended default: one scrollable dialog, since the fields are few).
