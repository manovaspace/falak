-- name: LedgerEntrySource :one
-- The source type and money account of an entry. A cheque bank-fee entry is paid on
-- the entry itself and has no payment row, so its account is its money side. The
-- source type tells it apart from an unpaid entry that carries an account.
SELECT e.source_type, e.account_id
FROM expenses.expenses e
WHERE e.org_id = $1 AND e.id = $2;
