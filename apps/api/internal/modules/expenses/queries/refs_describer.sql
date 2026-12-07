-- Bill-line summaries for the cross-module describer (ADR-082 drill-down). A purchase
-- discrepancy names a bill line as its source, so the inbox reads the line and its bill.

-- name: ListBillLinesForDescriber :many
SELECT el.id AS line_id,
  el.expense_id,
  el.description,
  e.title,
  e.type AS entry_type,
  e.record_status,
  e.site_id,
  e.uploader_subject,
  e.source_module,
  e.extras
FROM expenses.expense_lines el
JOIN expenses.expenses e ON e.org_id = el.org_id AND e.id = el.expense_id
WHERE el.org_id = sqlc.arg(org_id)
  AND el.id = ANY(string_to_array(NULLIF(sqlc.arg(line_ids_csv)::text, ''), ',')::uuid[])
  AND e.record_status IN ('posted', 'void');

-- name: ListExpensesForDescriber :many
SELECT r.id, r.type, r.title, r.amount_minor_units::text AS amount_minor_units, r.currency_code, r.record_status,
  r.site_id, pa.site_id AS from_account_site_id, pta.site_id AS to_account_site_id, r.uploader_subject, r.source_module, r.extras,
  c.name_fa, c.name_en
FROM expenses.expenses r
LEFT JOIN expenses.expense_categories c ON c.org_id = r.org_id AND c.id = r.category_id
LEFT JOIN expenses.accounts pa ON pa.org_id = r.org_id AND pa.id = r.account_id
LEFT JOIN expenses.accounts pta ON pta.org_id = r.org_id AND pta.id = r.to_money_account_id
WHERE r.org_id = sqlc.arg(org_id) AND r.id = ANY(string_to_array(NULLIF(sqlc.arg(ids_csv)::text, ''), ',')::uuid[]) AND r.record_status IN ('posted', 'void');

-- name: ListPaymentsForDescriber :many
SELECT id, direction, amount_minor_units::text AS amount_minor_units, site_id, (voided_at IS NOT NULL)::boolean AS voided, reference, note
FROM expenses.payments
WHERE org_id = sqlc.arg(org_id) AND id = ANY(string_to_array(NULLIF(sqlc.arg(ids_csv)::text, ''), ',')::uuid[]);

-- name: ListReconciliationsForDescriber :many
SELECT r.id, r.money_account_id, ma.label, ma.currency, ma.site_id, r.difference_minor
FROM expenses.reconciliations r
JOIN expenses.accounts ma ON ma.org_id = r.org_id AND ma.id = r.money_account_id
WHERE r.org_id = sqlc.arg(org_id) AND r.id = ANY(string_to_array(NULLIF(sqlc.arg(ids_csv)::text, ''), ',')::uuid[]);

-- name: ListChequesForDescriber :many
SELECT ch.id, ch.serial, ch.status, ch.currency, ch.amount_minor_units, ma.site_id
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id) AND ch.id = ANY(string_to_array(NULLIF(sqlc.arg(ids_csv)::text, ''), ',')::uuid[]);
