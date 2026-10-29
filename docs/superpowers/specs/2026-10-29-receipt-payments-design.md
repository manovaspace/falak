# Receipt Payments Design

**Status:** Approved for planning
**Date:** 2026-10-29
**Product:** Fryto Ops — Receipts
**Plan:** `docs/superpowers/plans/2026-10-29-receipt-payments.md`

## Purpose

A receipt currently records one amount that is assumed to be paid in full. In
practice a supplier is often paid in several steps: a 10,000,000 Toman purchase
with nothing paid at first, then 2,000,000 two days later. The product must keep
the obligation fixed, record each payment, and show how much remains — without
slowing the common case where the receipt is settled at purchase.

## Decisions

| Decision | Choice | Consequence |
| --- | --- | --- |
| Payee / supplier | Not included | Remaining balances are not attributed to a supplier. `title` carries a supplier name informally. Adding a payee later is one nullable column. |
| Payment timing | Ledger + optional due date | Records facts only. No installment schedule, no reminders. |
| Existing data | Dev reset, no backfill | The migration stays additive; the wipe is an operational step. Seed gains receipt examples. |
| Permissions | `receipts.payments.record` granted to Developer and Admin | Route-level permission separate from `receipts.write`, so a cashier role can be added later without schema change. |

## Domain model

A receipt is an obligation. A payment is an append-only fact. Remaining is
derived, never stored.

```sql
ALTER TABLE receipts ADD COLUMN due_on DATE;

CREATE TABLE receipt_payments (
  id UUID PRIMARY KEY,
  receipt_id UUID NOT NULL REFERENCES receipts(id) ON DELETE RESTRICT,
  entered_amount NUMERIC(24,8) NOT NULL CHECK (entered_amount > 0),
  amount_minor_units NUMERIC(30,0) NOT NULL CHECK (amount_minor_units > 0),
  paid_at TIMESTAMPTZ NOT NULL,
  recorded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  method VARCHAR(20) NOT NULL CHECK (method IN ('cash','card','transfer','cheque','other')),
  reference VARCHAR(120),
  note TEXT,
  recorded_by_subject VARCHAR(128) NOT NULL,
  idempotency_key VARCHAR(64) UNIQUE,
  voided_at TIMESTAMPTZ,
  voided_by_subject VARCHAR(128),
  void_reason VARCHAR(200),
  CHECK (voided_at IS NULL OR (voided_by_subject IS NOT NULL AND void_reason IS NOT NULL))
);

CREATE INDEX receipt_payments_active_idx
  ON receipt_payments(receipt_id, paid_at)
  WHERE voided_at IS NULL;
```

### Invariants

1. `0 <= paid <= total` for every non-voided payment set.
2. Payments are append-only. Correction is a void with actor, timestamp, and
   reason. No edit, no delete.
3. `status` is derived on read. No status column exists.
4. `overdue` is a flag, not a status; a receipt can be partial and overdue.
5. Voided payments are excluded from paid and remaining, but remain in the
   receipt's payment history.

### Money

- Currency is `IRR`; the user enters Toman. One Toman is ten Rial.
- Both representations are stored and returned: `entered_amount` and
  `amount_minor_units`, matching the existing receipt columns.
- No floats. Toman values with at most one decimal are accepted because they
  represent whole Rial values.
- A payment may never exceed the remaining amount. The check runs inside a
  transaction holding `SELECT ... FOR UPDATE` on the receipt row.

### Derived values

```
paid      = sum(amount_minor_units) where voided_at is null
remaining = total - paid
status    = unpaid  when paid = 0
            paid    when paid >= total
            partial otherwise
overdue   = due_on < today(Asia/Tehran) and remaining > 0
```

`due_on` is a calendar date (`DATE`), not an instant. `paid_at` is the business
date of the payment; `recorded_at` is the audit timestamp.

## API

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/api/v1/receipts` | Existing create, plus `due_on`, `paid_amount`, `payment_method`, `paid_at` |
| POST | `/api/v1/receipts/:id/payments` | Record a payment |
| POST | `/api/v1/receipts/:id/payments/:paymentId/void` | Void a payment with a reason |
| GET | `/api/v1/receipts/:id` | Receipt with `payments[]` |
| GET | `/api/v1/receipts` | Receipts with derived paid/remaining/status/overdue |
| GET | `/api/v1/receipts/export.csv` | Existing columns plus `due_on`, `paid`, `remaining`, `status` |

Receipt response additions:

```
due_on                  "YYYY-MM-DD" | null
paid_entered_amount     Toman decimal string
paid_minor_units        Rial integer string
remaining_entered_amount
remaining_minor_units
status                  unpaid | partial | paid
is_overdue              boolean
payments                Payment[] (omitted from list responses)
```

Payment response:

```
id, receipt_id, entered_amount, amount_minor_units, paid_at, recorded_at,
method, reference, note, recorded_by_subject, recorded_by_name,
voided_at, voided_by_subject, void_reason
```

Rules:

- Recording a payment over the remaining amount returns `409` with a message
  naming the remaining amount. The error envelope has no extra fields.
- `idempotency_key` is optional; the web client always sends one. A replay with
  the same key returns the original payment and creates no second row.
- Voids require a reason of at least 3 characters.
- `PUT /receipts/:id` rejects a total below the paid amount with `409`.
- CSV keeps existing column order and appends the new columns, so existing
  spreadsheets and the current column-index test do not break.

## UX

### Create

The wizard stays at two steps. At the amount step:

- `پرداخت شد` (default, preselected): sends `paid_amount` equal to the total.
- `بعداً پرداخت میکنم`: sends no `paid_amount`, reveals an optional `تاریخ سررسید`.

No new step, no extra modal. The existing quick amount chips and date control
stay unchanged.

### Receipt detail

- Header: total, status badge, due date when set.
- Balance block: paid / remaining, a progress bar, `۲۰٪ پرداخت شده`.
- Payment timeline: date, method, amount, recorder, reference, note; voided
  entries stay visible, muted, with the reason.
- Primary action `ثبت پرداخت`, hidden when settled.
- Void action is available only with `receipts.payments.record`.

### Record payment

Bottom sheet with the remaining amount prefilled, chips `مانده کامل` / `نصف` /
`+۱ میلیون`, date defaulting to today, method segmented control, optional
reference and note. The submit label states the outcome:
`ثبت ۲٬۰۰۰٬۰۰۰ تومان`.

The sheet generates one idempotency key per opening and reuses it across retries.

### List

- Amount cell: value plus a 2px progress bar and `۸٬۰۰۰٬۰۰۰ مانده`.
- Status badge beside the category. An overdue partial receipt shows one badge
  (`سررسید گذشته`); the bar communicates partial.
- Filters: `همه / پرداختنشده / جزئی / تسویهشده / سررسید گذشته`.
- Sorts: existing four plus `بیشترین مانده` and `نزدیکترین سررسید`.

### Copy (Persian)

| Key | Value |
| --- | --- |
| `receiptStatusUnpaid` | پرداختنشده |
| `receiptStatusPartial` | پرداخت جزئی |
| `receiptStatusPaid` | تسویه‌شده |
| `receiptStatusOverdue` | سررسید گذشته |
| `receiptPaid` | پرداخت‌شده |
| `receiptRemaining` | مانده |
| `receiptDueDate` | تاریخ سررسید |
| `receiptPaidNow` | پرداخت شد |
| `receiptPayLater` | بعداً پرداخت می‌کنم |
| `recordPayment` | ثبت پرداخت |
| `paymentAmount` | مبلغ پرداخت |
| `paymentMethod` | روش پرداخت |
| `paymentDate` | تاریخ پرداخت |
| `paymentReference` | شماره پیگیری |
| `voidPayment` | برگشت پرداخت |
| `voidReason` | دلیل برگشت |
| `paidProgress` | ٪ پرداخت شده |

## Permissions

`receipts.payments.record` is added to the Go policy for Developer and Admin
only. Both payment routes use it. Supervisor and Staff remain without receipt
access. The database role check constraint does not change.

## Dev data

- Drop and recreate the dev database, run `cmd/migrate`, then `cmd/seed`.
- `cmd/seed` gains four file-less receipts (allowed since migration 00012):
  fully paid, unpaid with future due date, partial 2m/10m, overdue 40%.
- Seeds use stable UUIDs and `ON CONFLICT DO NOTHING` so re-running is a no-op.
- No production backfill. The migration is additive, so a future production
  service can backfill deliberately.

## Out of scope

- Installment schedules, reminders, rescheduling.
- Supplier/payee directory and per-supplier statements.
- Cheque clearing state; a cheque counts as paid when recorded.
- Payment attachments (transfer screenshots).
- Server-side status filtering and the payables dashboard. The list currently
  loads at most 500 receipts client-side; revisit when volume grows.

## Risks

- Without a payee, "how much do I owe" has no counterparty. Accepted for v1.
- Cheque payments clear days later. Accepted as a v1 simplification.
- Client-side filtering caps correctness at 500 receipts (`MAX_PAGES = 5`).
- Voiding is Admin-only because Supervisor has no receipt permission at all.
