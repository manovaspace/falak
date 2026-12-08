---
id: people/advances
module: people
personas: [owner, admin]
devices: [phone, tablet, desktop]
routes: [/people/staff/[id], /people/payroll]
permissions: [people.manage, people.payroll.read, finance.entries.write, finance.payments.record, finance.entries.read]
entitlement: people
status: "draft, pending owner approval"
---

# Staff advances (پیش‌پرداخت کارمند)

> M6 flow spec and layout draft (#548, milestone #458). Nothing here is owner-approved. Copy keys use the `advance.*` prefix. Layouts: [m6-layouts/advance-record](../../ui/m6-layouts/advance-record.md) and the settlement step of [m6-layouts/payslip-detail](../../ui/m6-layouts/payslip-detail.md). Design and API source: [People module, staff advances](../../../apps/api/docs/modules/people.md#staff-advances), [money model sections 3 and 7](../../design/2026-11-26-money-domain-model.md), `apps/api/internal/modules/people/advance_handler.go`.

## Job
I give a staff member money before pay. The business records it as an advance the person owes back. On the next payslip I take back part of it, and the rest stays on the person's account.

## Entry points
- Button «ثبت پیش‌پرداخت» on the employee page ([employee-party](employee-party.md)) in the account block. The party is fixed from the page.
- Settlement field on a draft payslip in the payslip detail sheet ([payslips](payslips.md)).

## Steps
1. **Record an advance.** Open the advance sheet from the employee page. The party is shown, not picked. The owner enters the amount in Toman, the money account (only accounts the caller may pay from at that site), the method (one of the closed payment methods, for example `cash` or `bank_transfer`), the paid-at date and time (default now), and an optional note.
2. Submit calls `POST /api/v1/people/advances` with `{party_id, amount_minor_units, money_account_id, method, paid_at, note}`. `201` returns `entry_id`, `payment_id`, `amount_minor_units`, `paid_at`. The sheet closes and the account block shows the new owed amount.
3. The server posts a financing `out` entry (category `staff_advance`) and a payment from the money account. The party's current account then owes the business the amount.
4. **Settle on a payslip.** On a draft payslip, the owner enters a settlement in Toman (`PUT /api/v1/people/payslips/{id}/advance-settlement`, `{version, amount_minor_units}`). Zero removes it. The settlement is at most the open amount and below the net pay. The cap shown is the lower of the two.
5. **Pay.** When the payslip is paid, the cash paid is the net pay less the settlement. The settlement posts a repayment entry and offsets the advance. Nothing is paid in cash for the settled part.
6. The account block (`GET /api/v1/current-accounts/{partyId}`) shows the remaining owed amount and the statement.

## States
- **Loading:** the amount field and the owed figure show `Skeleton` until `current-accounts` answers. The sheet can still be filled.
- **Empty (no advance yet):** account block: «پیش‌پرداختی ثبت نشده است.»
- **Empty (no money account at the caller's sites):** «حسابی برای پرداخت از این مرکز ندارید.» The submit is disabled.
- **Error (owed figure):** the owed line shows «مانده نمایش داده نشد.» with retry. The sheet still submits; the server enforces the limits.
- **Masked:** the owed figure is hidden (not masked) for a viewer without `finance.entries.read`, because the current-account route needs it. The advance sheet still works; the cap is not shown and the server refusal is shown instead.
- **Refused:** no `people.payroll.read` or `people.manage` on the page means the employee page is refused. Without `finance.entries.write` or `finance.payments.record` at the account's site, the submit is refused by the server (see Refusals).

## Rules
- Permissions to record: `people.manage`, `people.payroll.read`, `finance.entries.write` and `finance.payments.record` on the account's site. The amount limit of the account applies (the same check as a payslip payment, `amount_limit_exceeded`).
- The party must be linked to a People employee. An advance to a non-staff party is refused (`invalid_people_record`).
- Amounts are whole Toman. The form uses `AmountInput mode="digits"` and sends `Toman × 10` as a string. A non-whole or non-positive amount is refused by the server with `400 invalid_amount`, not `fractional_toman`. The copy says «مبلغ باید تومان کامل و بیشتر از صفر باشد» for both (see G12 and the owner review).
- A settlement is whole Toman, zero or more, below net pay, and no more than the open amount. The settlement is stored apart from the document lines, so regenerating a draft keeps it.
- Two payslips cannot settle the same advance; the server locks the party's balance during pay.
- Reversing a payment (on the payslip) also voids the repayment and offset payments. The settlement stays on the approved payslip, so the next pay settles it again.
- Not built: advance limits, loans with schedules or interest, and voiding an advance from People. The finance routes void it like any financing entry and refuse while a repayment is allocated.

## Refusals

| Operation | Status | Code | Copy |
| --- | --- | --- | --- |
| Record advance | 400 | `invalid_amount` | «مبلغ باید تومان کامل و بیشتر از صفر باشد.» (`advance.refusedAmount`, proposed) |
| Record advance | 400 | `invalid_id` | «حساب را انتخاب کنید.» (proposed) |
| Record advance | 400 | `invalid_people_record` | «این طرف حساب کارمند نیست. ابتدا کارمند را وصل کنید.» (proposed) |
| Record advance | 400 | `invalid_date` | «زمان پرداخت معتبر نیست.» (proposed) |
| Record advance | 403 | `amount_limit_exceeded` | «مبلغ از سقف مجاز شما بیشتر است.» (`access.reasonAmountLimit`, exists in the access draft) |
| Record advance | 403 | `forbidden` | «از این حساب در این مرکز پرداخت نمی‌کنید.» (proposed) |
| Record advance | 403 | `period_closed` | «دورهٔ مالی این تاریخ بسته است.» (`entryPeriodClosedError`, exists) |
| Record advance | 409 | `conflict` (category missing) | «دستهٔ پیش‌پرداخت در سازمان تعریف نشده است.» (proposed; see G12) |
| Settlement | 400 | `invalid_amount` | «مبلغ کسر از فیش باید تومان کامل و بیشتر یا برابر صفر باشد.» (proposed) |
| Settlement | 409 | `conflict` (more than owed) | «مبلغ بیشتر از مانده‌ای است که این کارمند بدهکار است.» (proposed; see G12) |
| Settlement | 409 | `payslip_not_draft` | «فقط فیش پیش‌نویس را می‌توان تغییر داد.» (`payslips.refusedNotDraft`, see [payslips](payslips.md)) |
| Settlement | 409 | `version_conflict` | «فیش بعد از خواندن تغییر کرده است. دوباره بارگذاری کنید.» (`payslips.refusedVersion`) |
| Any | 5xx | (none) | «کارش جور نشد. یه دفه دیگه امتحان کنین.» (`actionFailedFallback`, exists) |

## API gaps
- **G11. The owed amount is on another route.** `GET /api/v1/current-accounts/{partyId}` needs `finance.entries.read`. The advance route does not return the owed figure. A viewer without that key cannot see the cap.
- **G12. Refusal codes.** Advance amount refusals use `invalid_amount`, while the People state and rate refusals use `fractional_toman` for the same rule (#1105). The settlement cap and the missing advance category use the generic `conflict`. Proposed: `fractional_toman` for advances and settlements as well, and distinct codes for settlement over owed and for a missing category.
- **G1 (see [employee-party](employee-party.md)).** The party id is needed before the advance sheet can open. Until it exists, the sheet is disabled.
- **G13. No list of advances.** The statement on `current-accounts` shows the advances. A dedicated list is not built; it is not needed for M6.

## Acceptance
- Given an owner with the permissions at 768 on a linked employee, when they record an advance of 3,000,000 Toman from a cash box, then `POST` sends `amount_minor_units: "30000000"` and the account block shows the owed amount grown by 3,000,000 Toman.
- Given the owner types 1,000,000.5 Toman at 390, when they submit, then the form refuses the decimal before sending and shows the whole-Toman copy.
- Given an open advance of 3,000,000 Toman and a draft payslip with net 2,500,000 Toman at 1440, when the owner enters a settlement of 2,600,000 Toman, then the sheet refuses the amount as above the net pay.
- Given an approved payslip with a settlement of 1,000,000 Toman and net 4,000,000 Toman, when the owner opens the pay step, then the cash paid shown is 3,000,000 Toman.
- Given a viewer without `finance.entries.read` at 390, when they open the advance sheet, then no owed figure shows and the submit still works.

## Screens
- Advance sheet on `/people/staff/[id]` at 390, 768, 1440 (layout: [m6-layouts/advance-record](../../ui/m6-layouts/advance-record.md))
- Settlement step on the payslip detail sheet at 390, 768, 1440 (layout: [m6-layouts/payslip-detail](../../ui/m6-layouts/payslip-detail.md))
- Storybook: `none yet`

## Open questions
- Should advances be recorded only from the employee page? Recommended default: yes, from the employee page only; the payslip shows the settlement, not a new advance.
- Should a viewer without `finance.entries.read` be allowed to record an advance, with the cap hidden? Recommended default: yes, the server still enforces the limits; the cap is shown only when the key is held.
- Approve the G12 change (`fractional_toman` for advances). Recommended default: yes, one code for one rule.
