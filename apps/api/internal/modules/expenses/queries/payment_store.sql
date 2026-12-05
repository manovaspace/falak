-- Static SQL used by store_payments.go. Every query is scoped by org_id.
-- Array predicates take the CSV form used by the other expenses queries; the
-- committed-cheque rule mirrors committedPaymentChequeCondition for the
-- payment that settles an entry.

-- name: FindPaymentByIdempotencyKey :one
SELECT id, request_hash
FROM expenses.payments
WHERE org_id = $1 AND idempotency_key = $2;

-- name: LockChequeForPayment :one
SELECT ch.direction, ch.purpose, ch.money_account_id, ma.site_id, ch.amount_minor_units, ch.status
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = $1 AND ch.id = $2
FOR UPDATE OF ch;

-- name: ChequePaymentExistsForDirection :one
SELECT EXISTS(
  SELECT 1 FROM expenses.payments
  WHERE org_id = $1 AND cheque_id = $2 AND direction = $3 AND voided_at IS NULL
);

-- name: GetMoneyAccountIsActive :one
SELECT is_active FROM expenses.accounts WHERE org_id = $1 AND id = $2;

-- name: LockAllocationEntries :many
SELECT id, type, record_status, counterparty_party_id, (amount_minor_units - payable_reduction_minor_units)::bigint AS payable_minor
FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id)
  AND id = ANY(string_to_array(NULLIF(sqlc.arg(entry_ids_csv)::text, ''), ',')::uuid[])
ORDER BY id ASC
FOR UPDATE;

-- name: CommittedPaidMinorForEntries :many
SELECT pa.entry_id, COALESCE(SUM(pa.amount_minor_units), 0)::bigint AS paid_minor
FROM expenses.payment_allocations pa
JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
WHERE pa.org_id = sqlc.arg(org_id)
  AND pa.entry_id = ANY(string_to_array(NULLIF(sqlc.arg(entry_ids_csv)::text, ''), ',')::uuid[])
  AND p.voided_at IS NULL
  AND (
    p.cheque_id IS NULL
    OR EXISTS (
      SELECT 1 FROM expenses.cheques ch
      WHERE ch.org_id = p.org_id AND ch.id = p.cheque_id
        AND (
          (p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('drafted', 'registered', 'delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
          OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
        )
    )
  )
GROUP BY pa.entry_id;

-- name: InsertFinancePaymentIfNew :one
INSERT INTO expenses.payments(
  id, org_id, direction, money_account_id, cheque_id, entered_amount, amount_minor_units,
  paid_at, method, counterparty_party_id, payment_detail_id, site_id,
  reference, note, recorded_by_subject, idempotency_key, request_hash
) VALUES (
  $1, $2, $3, $4, $5, $6, $7,
  $8, $9, $10, $11, $12,
  $13, $14, $15, $16, $17
) ON CONFLICT (org_id, idempotency_key) DO NOTHING
RETURNING id;

-- name: GetChequeStatus :one
SELECT status FROM expenses.cheques WHERE org_id = $1 AND id = $2;

-- name: LockPaymentForAllocation :one
SELECT direction, counterparty_party_id, cheque_id, amount_minor_units::bigint AS amount_minor_units, voided_at
FROM expenses.payments
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: ListPaymentAllocationAmounts :many
SELECT entry_id, amount_minor_units::bigint AS amount_minor_units
FROM expenses.payment_allocations
WHERE org_id = $1 AND payment_id = $2;

-- name: LockPaymentForVoid :one
SELECT paid_at, amount_minor_units::text AS amount_minor_units, voided_at, money_account_id
FROM expenses.payments
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: CountPayrollAllocationsForPayment :one
SELECT count(*)
FROM expenses.payment_allocations pa
JOIN expenses.expenses e ON e.org_id = pa.org_id AND e.id = pa.entry_id
WHERE pa.org_id = $1 AND pa.payment_id = $2 AND e.source_module = 'people';

-- name: SetFinancePaymentVoided :exec
UPDATE expenses.payments
SET voided_at = now(), voided_by_subject = $3, void_reason = $4
WHERE org_id = $1 AND id = $2 AND voided_at IS NULL;

-- name: ListPaymentAllocationDetails :many
SELECT pa.payment_id::text AS payment_id, pa.id::text AS id, pa.entry_id::text AS entry_id,
  e.type AS entry_type, e.title AS entry_title, e.site_id AS entry_site_id,
  COALESCE(e.category_id::text, '')::text AS category_id,
  COALESCE(c.name_fa, '') AS category_name_fa,
  COALESCE(c.name_en, '') AS category_name_en,
  e.amount_minor_units::text AS entry_total_minor_units,
  pa.amount_minor_units::text AS amount_minor_units,
  pa.created_at,
  e.uploader_subject
FROM expenses.payment_allocations pa
JOIN expenses.expenses e ON e.org_id = pa.org_id AND e.id = pa.entry_id
LEFT JOIN expenses.expense_categories c ON c.org_id = e.org_id AND c.id = e.category_id
WHERE pa.org_id = sqlc.arg(org_id)
  AND pa.payment_id = ANY(string_to_array(NULLIF(sqlc.arg(payment_ids_csv)::text, ''), ',')::uuid[])
ORDER BY pa.created_at ASC, pa.id ASC;

-- name: GetFinancePaymentByID :one
SELECT
  p.id::text AS id, p.direction, p.money_account_id,
  ma.label AS money_account_label, ma.holder_name AS money_account_holder_name, ma.bank_name AS money_account_bank_name,
  p.cheque_id, p.site_id, p.counterparty_party_id, p.payment_detail_id,
  p.entered_amount::text AS entered_amount, p.amount_minor_units::text AS amount_minor_units,
  p.paid_at, p.recorded_at, p.method, p.reference, p.note,
  p.recorded_by_subject, p.voided_at, p.voided_by_subject, p.void_reason,
  COALESCE(p.request_hash,'')::text AS request_hash
FROM expenses.payments p
LEFT JOIN expenses.accounts ma ON ma.org_id = p.org_id AND ma.id = p.money_account_id
WHERE p.org_id = $1 AND p.id = $2;
