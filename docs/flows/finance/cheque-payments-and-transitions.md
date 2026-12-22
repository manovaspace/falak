---
id: finance/cheque-payments-and-transitions
module: finance
personas: [owner, admin, site_manager, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/finance/cheques, /finance/transactions]
permissions: [finance.cheques.read, finance.cheques.write, finance.cheques.settle, finance.cheques.cancel, finance.payments.record, finance.accounts.read, parties.read, discrepancies.read, finance.entries.read]
entitlement: finance
status: "approved 2026-12-08"
---

# Pay by cheque and cheque transitions (پرداخت با چک و تغییر وضعیت)

> M4 flow spec and layout (#608, slices 3 and 4 of #456). Owner-approved 2026-12-08. Copy keys use the `cheques.*` and `chequePay.*` prefixes. Layout: [docs/ui/m4-layouts/cheque-payments-and-transitions.md](../../ui/m4-layouts/cheque-payments-and-transitions.md). Source: [money model section 18.3 to 18.7](../../design/2026-11-26-money-domain-model.md#183-how-a-cheque-relates-to-payments-and-obligations), [ADR-086](../../decisions/086-cheques.md), `apps/api/internal/modules/expenses/cheque_machine.go`, `apps/api/openapi/openapi.yaml`.

## Job
Pay or receive money by cheque from the payment sheet I already use, and move a cheque through its real-world steps (Sayad, delivery, deposit, clearing, bounce, return) with only the fields each step needs.

## Entry points
- Payment sheet (`PaymentSheet`, opened from an transaction or a bill) with method «چک» selected.
- Cheque sheet (see [finance/cheques-register](cheques-register.md)): footer action for the current status, and the «ثبت چک جایگزین» action.
- Discrepancy link for a bounced cheque (`discrepancy_id`).

## Steps

### A. Pay by cheque (payment sheet)
1. The payment sheet keeps its existing fields. Method «چک» reveals a picker that depends on the payment direction:
   - **Issued (we pay):** pick a drafted leaf from an active book (`GET /api/v1/cheques?direction=issued&status=drafted`). The amount is locked to the leaf amount and the money account is locked to the leaf's account.
   - **Transfer to a supplier:** pick a received cheque that has already been transferred to us (status `transferred`, see transfer below). The API accepts an outgoing payment only for a `transferred` received cheque.
   - **Received (customer pays us):** pick a received cheque in status `received` or `confirmed` or `deposited`. The amount and money account are locked.
2. Submit records the payment with `cheque_id`. The cheque status does not change by the payment itself; status changes use section B.
3. A cheque can be linked to one active payment per direction. A second link returns `cheque_already_linked_to_payment` (409); show it inline and keep the picker open.

### B. Transitions (cheque sheet)
1. The footer shows only the actions allowed for the current status (table below). Each action opens a `Dialog` form with only the fields it needs, then posts `POST /api/v1/cheques/{id}/transitions` with `kind` and `expected_version`.
2. On 200 the sheet reloads the cheque and events; the status badge and timeline update in place.
3. **Bounce** (issued from `delivered`, received from `deposited`) asks in order: bounce date (`bounce_date`, default today Tehran), reason (required), certificate (optional: attach a file first, then pick it; see Rules), bank fee (optional: amount plus fee category or fee account), follow-up note (`follow_up_note`) and follow-up date (`follow_up_on`).
4. **Replacement** («ثبت چک جایگزین») is available on a cheque that can be returned (issued `delivered` or `bounced`, received `received`, `confirmed` or `bounced`). It opens the create sheet with `replaces_cheque_id` set, `replace_reason` optional (the API default text applies when empty). The API moves the old cheque to `returned` in the same request; there is no separate return step for a replacement.
5. **Owner-only reverse bounce** («اصلاح: ثبت برگشت پس از پاس شدن») appears only on an issued cheque in `cleared` for the organization owner. It posts `POST /api/v1/cheques/{id}/reverse-bounce` with a required reason and the same optional bounce fields as bounce.
6. **Follow-up** on a bounced cheque (`PATCH /api/v1/cheques/{id}/follow-up`) updates the note, the follow-up date and the certificate link without a status change.

## States
- **Loading:** the picker shows a list skeleton; the transition form shows field skeletons until the cheque is loaded.
- **Empty picker:** no drafted leaf → `chequePay.noLeaves` with a link to cheque books (when `finance.cheque_books.manage` is held). No eligible received cheque → `chequePay.noReceived`.
- **Error:** submit failures stay inline and keep typed values:
  - `cheque_invalid_transition` (409): the status changed; reload and show `cheques.stateChanged`.
  - `version_conflict` (409): reload and show `cheques.versionConflict`.
  - `cheque_duplicate_sayad_id` (409) on register: inline under the Sayad field.
  - `cheque_sayad_id_required` (400) on register: Sayad field required.
  - `reason_required` (400): inline under reason.
  - `cheque_owner_required` (403): the reverse action is hidden for non-owners; if reached, show `cheques.ownerOnly`.
  - `cheque_bank_fee_category_not_found` (400): show `chequeBounce.noFeeCategory` with the fee category field focused.
  - `cheque_certificate_attachment_invalid` (400): the certificate must belong to this cheque; re-pick.
  - `period_closed` (403): show `cheques.periodClosed`.
- **Saving:** footer disabled; closing the sheet is refused while a request is in flight.

## Rules

### Actions by status (mirror of `cheque_machine.go`)

| Direction | Status | Footer actions (permission) | Fields asked |
| --- | --- | --- | --- |
| issued | drafted | «ثبت در صیاد» register (write); «ابطال برگ» cancel (cancel) | register: 16-digit Sayad ID. cancel: reason |
| issued | registered | «ثبت تحویل» deliver (write); cancel (cancel) | cancel: reason |
| issued | delivered | «ثبت پاس شدن» clear (settle); «ثبت برگشت» bounce (settle); «عودت» return (settle) | clear: none. bounce: bounce block. return: reason |
| issued | bounced | «عودت» return (settle); «پیگیری» follow-up (write or settle) | return: reason. follow-up: note and date |
| issued | cleared | owner reverse bounce (settle, owner role) | reason; bounce fields optional |
| received | received | «تایید در صیاد» confirm (write); «عودت» return (settle) | confirm: none. return: reason |
| received | confirmed | «واگذاری به بانک» deposit (write); «انتقال» transfer (settle); «عودت» return (settle) | deposit: deposit account (optional in API). transfer: supplier party (optional). return: reason |
| received | deposited | «ثبت وصول» clear (settle); «ثبت برگشت» bounce (settle) | clear: none. bounce: bounce block |
| received | bounced | «عودت» return (settle); «پیگیری» follow-up | return: reason. follow-up: note and date |
| any | cancelled, returned, transferred | none (read-only) | none |

- **Permissions.** Write: register, deliver, confirm, deposit. Settle: clear, bounce, transfer, return, reverse bounce. Cancel: cancel. A user without the permission does not see the action.
- **Bounce fields are bounce-only.** The API refuses bounce fields on other kinds; the UI sends them only with `kind: bounce`.
- **Reason.** Required (`reason_required`) for bounce, cancel, return and reverse bounce; at most 1000 characters.
- **Deposit account.** `money_account_id` is accepted only on deposit. The picker lists active accounts for the cheque's site.
- **Transfer and payment order.** On `POST /api/v1/cheques/{id}/transitions` with `kind: transfer`, the caller can either transition alone (with optional `party_id`) and record the `out` payment later via `POST /api/v1/payments`, or pass `supplier_payment` (`counterparty_party_id`, optional `payment_detail_id`, `amount`, `paid_at`, `reference`, `note`, `idempotency_key`, `allocations`) to transfer the confirmed received cheque and create/allocate the supplier `out` payment in one atomic transaction.
- **Bounce side effects the user sees.** A bank fee creates an `operating` entry in the bank fee category. A bounce opens a `cheque_bounced` discrepancy; the sheet links it with `discrepancy_id`.
- **A bounce reopens the bill or receivable; the payment row stays.** `store_payments.go` (`settledPaymentChequeCondition` and `committedPaymentChequeCondition`) counts a linked payment as settled or committed only while the cheque is in an active status. A bounced cheque is excluded, so the bill or receivable reopens (money model 18.5). Bounce does not void the payment row (`voided_at` stays empty). The payment stays listed on the bill, the cheque sheet and the payment list, marked «چک برگشتی؛ محاسبه نمی‌شود» with the cheque serial, and is not included in paid or settled totals. A new payment linked to a bounced cheque is refused (`ErrChequePaymentNotAllowed`, returned as `cheque_invalid_transition`, 409). Voiding the payment stays a separate action for users with `finance.payments.void`; the bounce does not do it.
- **Certificate.** The certificate is uploaded first with `POST /api/v1/cheques/{id}/attachments` (kind `non_payment_certificate`, PDF or image), then its id is sent with the bounce. If the bounce fails, the uploaded file stays on the cheque; the sheet says so.
- **Sayad is manual.** No transition calls Sayad. The Sayad ticks on the cheque sheet are set by register and confirm only.
- **Money moves at clearing.** Payment links and clearing have the effects of ADR-086 section "Payments, obligations and balances"; the UI copy says a pending cheque does not change the bank balance.
- **Copy.** Persian is default. Labels for statuses follow the register spec.

## API gaps
- **The existing payment endpoint cannot link a cheque.** The payment sheet posts to `POST /api/v1/expenses/{id}/payments` (`RecordTransactionPaymentInput`), which has no `cheque_id`. Cheque linkage needs `POST /api/v1/payments` (`FinancePaymentCreate`, which has `cheque_id` and `allocations`) or the entry payment with `cheque_id` (`ImmediateEntryPaymentInput`). The payment sheet's submit path changes for method «چک». Recommended API change: add optional `cheque_id` to `RecordTransactionPaymentInput` so the sheet keeps one endpoint.
- **Cheque picker cannot filter linked cheques.** `Cheque` has no link to its payment, so unlinked leaves are found only by status. Linked leaves appear and fail on submit.
- **Owner-only action has no permission key.** `reverse-bounce` requires the organization `owner` role (`IsOrganizationOwner`); the UI cannot check it with `can(permission)`. Needs `allowed_actions` on `Cheque` or a dedicated key.
- **No `allowed_actions` on `Cheque`.** The footer table above mirrors the state machine and can drift from the server. Recommended: add `allowed_actions` to the cheque payload as `FinancePayment` already has.
- **Transfer records supplier payment in one step when `supplier_payment` is sent.** `POST /api/v1/cheques/{id}/transitions` (`kind: transfer`) preserves two-step backward compatibility when `supplier_payment` is omitted, and atomically creates/allocates the supplier `out` payment when `supplier_payment` is provided (requiring `finance.payments.record`).
- **Certificate kind for bounce.** The certificate is an attachment with kind `non_payment_certificate`; no kind exists for the cheque photos or the Sayad screenshot (see register gaps).
- **`cheque_bank_fee_category_not_found`.** The fee category is looked up by a fixed name when `bank_fee_category_id` is omitted; the UI cannot show which category will be used. Recommended: return the resolved category in the bounce response or list it.

## Acceptance
- Given method «چک» on an issued payment, when I pick a drafted leaf, then the amount and account are locked to that leaf and submit sends `cheque_id`.
- Given a leaf already linked to an active payment, when I submit, then the sheet shows `cheque_already_linked_to_payment` and stays open.
- Given a delivered issued cheque, when I open its sheet, then the footer shows clear, bounce and return, and no register or confirm action.
- Given a bounce with a fee and no certificate, when I submit, then the request carries bounce fields and no certificate id, and a discrepancy link appears after reload.
- Given a bounce with a reason left empty, when I submit, then the reason field shows `reason_required` and no request is sent.
- Given a cleared issued cheque and a non-owner user, when I open the sheet, then the reverse-bounce action is hidden.
- Given a replacement on a delivered cheque, when I submit the new cheque, then the old cheque shows `returned` after reload.
- Given a cashier, when I open a cheque, then no transition action is shown.

## Screens
- Payment sheet with method «چک» and the cheque sheet footer (layout: [m4-layouts/cheque-payments-and-transitions](../../ui/m4-layouts/cheque-payments-and-transitions.md))
- Storybook: `none yet`

## Open questions
- Should transfer and the supplier payment be one action («انتقال به تامین‌کننده»), creating the transfer and the out payment together? Recommended default: two steps until the API gap is decided.
- Should a bounce require a certificate when the reason is a bank code? Recommended default: optional, as the owner asked.
- Should the bank fee default to the fee category without a picker? Recommended default: yes, with the category name shown read-only.
- Should the reverse-bounce action be shown to the Developer role? Recommended default: no; the API allows only the owner role.
