---
id: finance/transaction-pay
module: finance
personas: [owner, admin, developer]
devices: [phone, tablet, desktop]
routes: [/finance/transactions]
permissions: [finance.entries.read, finance.payments.record, finance.payments.void]
entitlement: finance
status: current
---

# Record and void payment (ثبت و ابطال پرداخت)

## Job
Record money I paid against a purchase, or void a payment I entered by mistake.

## Entry points
- «ثبت پرداخت» (Record payment) in the footer of the transaction detail sheet. It shows only when `finance.payments.record` is held and the remaining amount is above zero.
- «برگشت پرداخت» (Void payment) on a payment row in the «پرداخت‌ها» (Payments) ledger of the detail sheet. It shows on each payment that is not voided, for holders of `finance.payments.void`.

## Steps
1. Open an transaction from `/finance/transactions`. The detail sheet shows «مبلغ خرید» (amount), «پرداخت‌شده» (paid), «باقی‌مانده» (remaining) and a progress bar with «٪ پرداخت شده».
2. Tap «ثبت پرداخت». The sheet «ثبت پرداخت» opens over the detail sheet.
3. «مبلغ پرداخت» (payment amount) defaults to the remaining amount. Quick chips: «مانده کامل» (full balance), «نصف» (half), «+۱ میلیون» (adds 1,000,000). Chips never go above the remaining amount. The hint «تا سقف باقی‌مانده خرید» shows the cap.
4. «تاریخ پرداخت» (payment date and time) defaults to now in `Asia/Tehran` (`WheelDateTimePicker`).
5. «روش پرداخت» (payment method): closed M1 method list (`cash`, `card_on_pos`, `card_to_card`, `bank_transfer`, `cheque`, `online_gateway`, `marketplace`, `wallet`, `other`; legacy `/api/v1/expenses/:id/payments` maps `card` / `transfer`).
6. Optional «شماره پیگیری» (reference) and «توضیح پرداخت» (note).
7. Tap «ثبت پرداخت» with the amount shown. On success the sheet closes and the ledger, the detail and the list refresh.
8. To void: tap «برگشت پرداخت» on a payment row. The sheet «ابطال پرداخت» (Void this payment) shows the payment's date and amount and a required «دلیل ابطال» (reason).
9. Type a reason of at least 3 characters, then tap «برگشت پرداخت» (red). On success the sheet closes. The row stays, struck through, with «باطل‌شده» (Voided) and «دلیل ابطال: ...».

## States
- **Ledger loading:** «در حال بارگذاری…» (Loading…).
- **Ledger empty:** «هنوز پرداختی برای این خرید ثبت نشده.»
- **Ledger error:** «تاریخچه پرداخت‌ها نیومد. یه دفه دیگه امتحان کنین.» with «تلاش دوباره».
- **Submitting:** the button shows a spinner. Closing is refused and a second tap is ignored.
- **Record error (sheet stays open):**
  - amount above remaining, or the server's `payment_exceeds_remaining`: «مبلغ از باقی‌مانده خرید بیشتر است.»
  - 409 conflict: «پرداخت ثبت نشد؛ مانده خرید به‌روز شد. مبلغ را دوباره بررسی کنید.» The balance refreshes.
  - rejected details: «اطلاعات پرداخت پذیرفته نشد؛ مبلغ و تاریخ پرداخت را بررسی کنید.»
  - anything else: «ثبت پرداخت انجام نشد.»
- **Void error (sheet stays open):** already voided: «این پرداخت قبلاً ابطال شده است.»; not voidable: «این پرداخت قابل ابطال نیست؛ تاریخچه را دوباره ببینید.»; anything else: «ابطال پرداخت انجام نشد.»
- **Fully paid:** the «ثبت پرداخت» footer is hidden. The progress bar shows «کامل پرداخت شده» (Fully paid).
- **No permission:** no «ثبت پرداخت» footer without `finance.payments.record`; no void action without `finance.payments.void`. The ledger still shows.

## Rules
- A payment is a whole «تومان» amount, above zero and at most the remaining amount. The submit button stays disabled otherwise.
- Each opening of the sheet gets one idempotency key. A retry after a failure reuses it. Reopening after success or dismissal makes a new one. A request in flight keeps its key (`apps/web/src/features/finance/transactions/PaymentSheet.tsx`).
- The payment moment is picked in `Asia/Tehran` (Jalali date and 24-hour time via `WheelDateTimePicker`) and sent as a UTC ISO-8601 instant. Reference and note are trimmed; empty values are not sent.
- The sheet cannot be closed while a request is in flight.
- The ledger is append-only. A void marks a row voided and never deletes it. Voided rows stay in the timeline and stop counting toward paid and remaining (`apps/web/src/features/finance/transactions/TransactionPaymentsTimeline.tsx`).
- The void reason is trimmed and must be at least 3 characters (`apps/web/src/features/finance/transactions/VoidPaymentSheet.tsx`).
- Each successful write refreshes the list, the transaction detail and its history.

## Acceptance
- Given an transaction with remaining 300000 at 390, when the owner taps «ثبت پرداخت», then the amount field reads 300000 and the submit button shows the amount.
- Given the amount is 400000 with remaining 300000 at 768, then «مبلغ از باقی‌مانده خرید بیشتر است.» shows and «ثبت پرداخت» is disabled.
- Given remaining 300000 at 390, when the owner taps «+۱ میلیون», then the amount caps at 300000.
- Given a valid payment is submitted at 1440, then the sheet closes, the ledger shows the new row, and the remaining amount drops.
- Given the server answers 409 on submit at 390, then the sheet stays open with «پرداخت ثبت نشد؛ مانده خرید به‌روز شد. ...».
- Given a 2-character void reason at 390, then the «برگشت پرداخت» button stays disabled. With 3 characters it enables.
- Given a voided payment at 390, then its amount is struck through, the row shows «باطل‌شده» and «دلیل ابطال: ...», and no void button shows on it.
- Given an account without `finance.payments.record` or `finance.payments.void`, when it opens an transaction with remaining above zero at 1440, then there is no «ثبت پرداخت» footer and no void button.

## Screens
- `/finance/transactions` with the detail sheet open, at 390, 768, 1440
- Record payment sheet and void payment sheet, at 390 and 1440
- Storybook: `components-transactiondetaildialog--partial-transaction`, `components-pricevalue--amounts-and-progress`

## Open questions
- Resolved in M1 (`#494`, D: 2026-12-01): every standalone payment requires an active `money_account_id` within the writer's permitted site (org-wide accounts require an org-level permission).
