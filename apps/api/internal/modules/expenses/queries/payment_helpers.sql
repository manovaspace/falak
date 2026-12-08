-- Static payment insert, allocation and void helpers used by store_postgres.go.
-- Every query is scoped by org_id. The allocation insert reuses
-- InsertEntryPaymentAllocation from entries_helpers.sql.

-- name: InsertOutgoingPaymentIfNew :one
INSERT INTO expenses.payments(id,org_id,direction,money_account_id,counterparty_party_id,entered_amount,amount_minor_units,paid_at,method,reference,note,recorded_by_subject,idempotency_key,request_hash,site_id,cheque_id)
VALUES($1,$2,'out',$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
ON CONFLICT (org_id, idempotency_key) DO NOTHING
RETURNING id;

-- name: InsertInitialExpensePayment :exec
INSERT INTO expenses.payments(
  id, org_id, direction, money_account_id, counterparty_party_id,
  entered_amount, amount_minor_units, paid_at, method,
  recorded_by_subject, site_id
) VALUES (
  $1, $2, $3, $4, $5,
  $6, $7, $8, $9,
  $10, $11
);

-- name: PaymentHasOtherAllocations :one
SELECT EXISTS(
  SELECT 1
  FROM expenses.payment_allocations
  WHERE org_id = $1 AND payment_id = $2 AND entry_id <> $3
);

-- name: LoadPaymentAllocationForVoid :one
SELECT p.paid_at, p.voided_at, p.money_account_id
FROM expenses.payment_allocations pa
JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
WHERE p.org_id = $1 AND p.id = $2 AND pa.entry_id = $3;

-- name: VoidExpensePayment :one
UPDATE expenses.payments
SET voided_at = now(), voided_by_subject = $3, void_reason = $4
WHERE org_id = $1 AND id = $2 AND voided_at IS NULL
RETURNING id, amount_minor_units::text;
