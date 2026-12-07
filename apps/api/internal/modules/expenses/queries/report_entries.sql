-- Report reads for the reports port: posted entries with their categories and
-- allocations, allocation rows per entry, reconciliation snapshots at a cutoff.

-- name: ListReportEntries :many
SELECT
  r.id,
  r.type,
  orig.type AS reverses_entry_type,
  r.category_id,
  COALESCE(c.slug, '') AS slug,
  COALESCE(c.name_fa, '') AS name_fa,
  COALESCE(c.name_en, '') AS name_en,
  COALESCE(c.standard_category_code, '') AS standard_category_code,
  c.nature,
  r.amount_minor_units::bigint AS amount_minor_units,
  r.purchase_at,
  r.site_id,
  pa.site_id AS from_account_site_id,
  pta.site_id AS to_account_site_id,
  r.person_party_id,
  r.source_module,
  r.extras,
  r.uploader_subject
FROM expenses.expenses r
LEFT JOIN expenses.expense_categories c ON c.org_id = r.org_id AND c.id = r.category_id
LEFT JOIN expenses.accounts pa ON pa.org_id = r.org_id AND pa.id = r.account_id
LEFT JOIN expenses.accounts pta ON pta.org_id = r.org_id AND pta.id = r.to_money_account_id
LEFT JOIN expenses.expenses orig ON orig.org_id = r.org_id
  AND r.type = 'reversal'
  AND (r.extras->>'reversed_entry_id') ~ '^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$'
  AND orig.id = (r.extras->>'reversed_entry_id')::uuid
WHERE r.org_id = sqlc.arg(org_id)
  AND r.record_status = 'posted'
  AND r.type IN ('in', 'out', 'transfer', 'reversal')
  AND (sqlc.narg(from_at)::timestamptz IS NULL OR r.purchase_at >= sqlc.narg(from_at)::timestamptz)
  AND (sqlc.narg(to_at)::timestamptz IS NULL OR r.purchase_at < sqlc.narg(to_at)::timestamptz)
ORDER BY r.purchase_at ASC, r.id ASC;

-- name: ListReportEntryAllocations :many
SELECT entry_id, site_id, basis_points
FROM expenses.entry_allocations
WHERE org_id = sqlc.arg(org_id) AND line_id IS NULL AND entry_id = ANY(string_to_array(NULLIF(sqlc.arg(entry_ids_csv)::text, ''), ',')::uuid[])
ORDER BY entry_id ASC, site_id ASC;

-- name: ListReconciliationSnapshotsAtCutoff :many
SELECT DISTINCT ON (money_account_id) money_account_id, reconciled_at, difference_minor
FROM expenses.reconciliations
WHERE org_id = sqlc.arg(org_id) AND money_account_id = ANY(string_to_array(NULLIF(sqlc.arg(account_ids_csv)::text, ''), ',')::uuid[]) AND reconciled_at <= sqlc.arg(cutoff)
ORDER BY money_account_id, reconciled_at DESC, created_at DESC, id DESC;
