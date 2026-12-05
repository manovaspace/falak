-- Static helpers used by store_entries.go. Every query is scoped by org_id.

-- name: MoneyAccountExists :one
SELECT EXISTS(SELECT 1 FROM expenses.accounts WHERE org_id=$1 AND id=$2);

-- name: SumEntryAllocatedMinor :one
SELECT COALESCE(SUM(pa.amount_minor_units),0)::text AS allocated_minor_units
FROM expenses.payment_allocations pa
JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
WHERE pa.org_id=$1 AND pa.entry_id=$2 AND p.voided_at IS NULL;

-- name: ListEntryAccessByIDs :many
SELECT id, site_id, uploader_subject
FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id)
  AND id = ANY(string_to_array(NULLIF(sqlc.arg(entry_ids_csv)::text, ''), ',')::uuid[]);

-- name: InsertEntryPayment :exec
INSERT INTO expenses.payments(
  id, org_id, direction, money_account_id, cheque_id, counterparty_party_id, site_id,
  entered_amount, amount_minor_units, paid_at, method, reference, note,
  recorded_by_subject, idempotency_key, request_hash
) VALUES (
  $1, $2, $3, $4, $5, $6, $7,
  $8, $9, $10, $11, $12, $13,
  $14, $15, $16
);

-- name: InsertEntryPaymentAllocation :exec
INSERT INTO expenses.payment_allocations(
  id, org_id, payment_id, entry_id, amount_minor_units, recorded_by_subject
) VALUES ($1, $2, $3, $4, $5, $6);
