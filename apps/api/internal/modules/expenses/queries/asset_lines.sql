-- Helpers for asset bill lines and disposal drafts.

-- name: GetExpenseCategoryNature :one
SELECT nature
FROM expenses.expense_categories
WHERE org_id = $1 AND id = $2;

-- name: ListAssetLinkedExpenseLineIDs :many
SELECT id
FROM expenses.expense_lines
WHERE org_id = $1
  AND expense_id = $2
  AND (register_as_asset OR asset_id IS NOT NULL)
ORDER BY created_at, id;

-- name: AssetDisposalTombstoneExists :one
SELECT EXISTS(
  SELECT 1 FROM expenses.asset_disposal_tombstones
  WHERE org_id = $1 AND source_id = $2
);

-- name: FirstActiveAssetCategoryID :one
SELECT id
FROM expenses.expense_categories
WHERE org_id = $1 AND nature = $2 AND is_active
ORDER BY sort_order, name_fa, id
LIMIT 1;
