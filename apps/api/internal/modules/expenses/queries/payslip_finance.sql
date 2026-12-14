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

-- name: GetActiveAdvanceCategoryID :one
SELECT id
FROM expenses.expense_categories
WHERE org_id = $1
  AND (slug = $2 OR standard_category_code = $2)
  AND nature = 'financing'
  AND is_active = true;

-- name: LockPartyAdvanceBalance :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(lock_key)::text, 0));

-- name: SumPartyFinancingOwedMinor :one
-- What the party owes the business on its current account through financing entries:
-- payments out allocated to financing out entries, less payments in allocated to financing in
-- entries. Mirrors the financing rows of ListCurrentAccountEntryMovements.
SELECT COALESCE(SUM(CASE WHEN e.type = 'out' THEN pa.amount_minor_units ELSE -pa.amount_minor_units END), 0)::bigint AS owed_minor
FROM expenses.payment_allocations pa
JOIN expenses.expenses e ON e.org_id = pa.org_id AND e.id = pa.entry_id
JOIN expenses.expense_categories c ON c.org_id = e.org_id AND c.id = e.category_id
JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
LEFT JOIN expenses.accounts pma ON pma.org_id = p.org_id AND pma.id = p.money_account_id
WHERE e.org_id = $1
  AND e.record_status = 'posted'
  AND e.type IN ('in', 'out')
  AND c.nature = 'financing'
  AND COALESCE(e.person_party_id, e.counterparty_party_id) = $2
  AND p.voided_at IS NULL
  AND NOT (
    pma.id IS NOT NULL
    AND pma.kind = 'personal'
    AND pma.holder_party_id = COALESCE(e.person_party_id, e.counterparty_party_id)
  );
