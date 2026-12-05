-- name: SumActiveAllocationsForEntry :one
SELECT COALESCE(SUM(pa.amount_minor_units), 0)::text AS paid_minor_units
FROM expenses.payment_allocations pa
JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
WHERE pa.org_id = $1 AND pa.entry_id = $2 AND p.voided_at IS NULL;

-- name: CountActiveAllocationsForEntry :one
SELECT count(*)
FROM expenses.payment_allocations pa
JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
WHERE pa.org_id = $1 AND pa.entry_id = $2 AND p.voided_at IS NULL;

-- name: LoadExpenseTypeAndSource :one
SELECT type, COALESCE(source_module, '')
FROM expenses.expenses
WHERE org_id = $1 AND id = $2;

-- name: VoidPostedExpense :exec
UPDATE expenses.expenses
SET record_status = 'void', voided_at = now(), voided_by_subject = $3, void_reason = $4, updated_at = now()
WHERE org_id = $1 AND id = $2 AND record_status = 'posted';

-- name: LockOutExpenseForPayment :one
SELECT amount_minor_units::text, site_id, account_id, counterparty_party_id, record_status
FROM expenses.expenses
WHERE org_id = $1 AND id = $2 AND type = 'out'
FOR UPDATE;

-- name: LockOutExpenseRecordStatusForUpdate :one
SELECT record_status
FROM expenses.expenses
WHERE org_id = $1 AND id = $2 AND type = 'out'
FOR UPDATE;
