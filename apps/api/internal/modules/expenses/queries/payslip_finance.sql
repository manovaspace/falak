-- Payslip ledger lookups (People → finance boundary).

-- name: GetPostedPayslipEntryID :one
SELECT id
FROM expenses.expenses
WHERE org_id = $1
  AND source_module = 'people'
  AND source_type = 'payslip'
  AND source_id = $2
  AND record_status = 'posted';

-- name: GetActiveSalaryCategoryID :one
SELECT id
FROM expenses.expense_categories
WHERE org_id = $1
  AND slug = $2
  AND nature = 'staff'
  AND is_active = true;

-- name: CountPayslipPaymentAttempts :one
SELECT count(*)
FROM expenses.payments
WHERE org_id = $1
  AND idempotency_key LIKE $2;

-- name: CountPeopleSourceEntries :one
SELECT count(*)
FROM expenses.expenses
WHERE org_id = $1
  AND id = ANY(string_to_array(NULLIF(sqlc.arg(entry_ids_csv)::text, ''), ',')::uuid[])
  AND source_module = 'people';
