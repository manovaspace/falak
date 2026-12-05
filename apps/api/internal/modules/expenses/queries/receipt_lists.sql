-- Static list queries used by store_receipts.go. Every query is scoped by org_id.
-- The "uncovered line" predicate mirrors the receipt state rules: a receipt is
-- unbilled while one of its stock lines has no active link from a bill line with
-- the same item, and a voided receipt is never listed as unbilled.

-- name: ListUnbilledReceipts :many
SELECT r.batch_id, r.site_id, r.supplier_party_id, r.received_at
FROM expenses.unbilled_receipts r
WHERE r.org_id = sqlc.arg(org_id)
  AND (sqlc.narg(site_id)::uuid IS NULL OR r.site_id = sqlc.narg(site_id)::uuid)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[]))
  AND NOT EXISTS (SELECT 1 FROM expenses.voided_receipts v WHERE v.org_id = r.org_id AND v.batch_id = r.batch_id)
  AND EXISTS (SELECT 1 FROM expenses.unbilled_receipt_lines rl
    WHERE rl.org_id = r.org_id AND rl.batch_id = r.batch_id
      AND NOT EXISTS (SELECT 1 FROM expenses.receipt_links l
        JOIN expenses.expense_lines el ON el.org_id = l.org_id AND el.id = l.line_id
        WHERE l.org_id = r.org_id AND l.batch_id = r.batch_id AND l.unlinked_at IS NULL
          AND el.item_id = rl.item_id))
ORDER BY r.received_at DESC, r.batch_id DESC
LIMIT sqlc.arg(row_limit);

-- name: ListReceiptBatchStates :many
SELECT r.batch_id, r.site_id, r.received_at,
  EXISTS (SELECT 1 FROM expenses.voided_receipts v WHERE v.org_id = r.org_id AND v.batch_id = r.batch_id) AS voided,
  NOT EXISTS (SELECT 1 FROM expenses.unbilled_receipt_lines rl
    WHERE rl.org_id = r.org_id AND rl.batch_id = r.batch_id
      AND NOT EXISTS (SELECT 1 FROM expenses.receipt_links l
        JOIN expenses.expense_lines el ON el.org_id = l.org_id AND el.id = l.line_id
        WHERE l.org_id = r.org_id AND l.batch_id = r.batch_id AND l.unlinked_at IS NULL
          AND el.item_id = rl.item_id)) AS linked
FROM expenses.unbilled_receipts r
WHERE r.org_id = sqlc.arg(org_id)
  AND r.batch_id = ANY(string_to_array(NULLIF(sqlc.arg(batch_ids_csv)::text, ''), ',')::uuid[]);

-- name: ListReceiptLinesByBatches :many
SELECT batch_id, item_id, location_id, quantity::text AS quantity
FROM expenses.unbilled_receipt_lines
WHERE org_id = sqlc.arg(org_id)
  AND batch_id = ANY(string_to_array(NULLIF(sqlc.arg(batch_ids_csv)::text, ''), ',')::uuid[])
ORDER BY batch_id, line_index;

-- name: ListActiveReceiptLinks :many
SELECT id, batch_id, created_by, created_at
FROM expenses.receipt_links
WHERE org_id = sqlc.arg(org_id)
  AND expense_id = sqlc.arg(expense_id)
  AND line_id = sqlc.arg(line_id)
  AND unlinked_at IS NULL
ORDER BY created_at, id;
