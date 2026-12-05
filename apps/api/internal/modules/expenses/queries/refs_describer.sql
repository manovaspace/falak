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
