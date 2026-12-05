-- Payroll masking: which of the given entries/payments People owns.
-- Predicate matches sqlPayrollRowPredicate("e") in payroll_scope.go.

-- name: ListPayrollEntryIDs :many
SELECT e.id
FROM expenses.expenses e
WHERE e.org_id = sqlc.arg(org_id)
  AND (
    lower(btrim(COALESCE(e.source_module, ''))) = 'people'
    OR (COALESCE(jsonb_typeof(COALESCE(e.extras, '{}'::jsonb)->'source_module'), '') = 'string'
        AND lower(btrim(COALESCE(e.extras->>'source_module', ''))) = 'people')
    OR COALESCE(COALESCE(e.extras, '{}'::jsonb)->'is_payroll' = 'true'::jsonb, false)
    OR (COALESCE(e.extras, '{}'::jsonb) ? 'payroll_run_id'
        AND e.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
  )
  AND e.id = ANY(string_to_array(NULLIF(sqlc.arg(entry_ids_csv)::text, ''), ',')::uuid[]);

-- name: ListPayrollPaymentIDs :many
SELECT DISTINCT pa.payment_id
FROM expenses.payment_allocations pa
JOIN expenses.expenses e ON e.org_id = pa.org_id AND e.id = pa.entry_id
WHERE pa.org_id = sqlc.arg(org_id)
  AND (
    lower(btrim(COALESCE(e.source_module, ''))) = 'people'
    OR (COALESCE(jsonb_typeof(COALESCE(e.extras, '{}'::jsonb)->'source_module'), '') = 'string'
        AND lower(btrim(COALESCE(e.extras->>'source_module', ''))) = 'people')
    OR COALESCE(COALESCE(e.extras, '{}'::jsonb)->'is_payroll' = 'true'::jsonb, false)
    OR (COALESCE(e.extras, '{}'::jsonb) ? 'payroll_run_id'
        AND e.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
  )
  AND pa.payment_id = ANY(string_to_array(NULLIF(sqlc.arg(payment_ids_csv)::text, ''), ',')::uuid[]);
