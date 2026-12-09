-- name: GetExpenseFieldConfig :one
SELECT org_id,expense_lines_enabled,fields,created_at,updated_at FROM expenses.org_field_configs WHERE org_id=$1;

-- name: UpsertExpenseFieldConfig :exec
INSERT INTO expenses.org_field_configs(org_id,expense_lines_enabled,fields,updated_at)
VALUES($1,$2,$3,now())
ON CONFLICT(org_id) DO UPDATE SET expense_lines_enabled=EXCLUDED.expense_lines_enabled,fields=EXCLUDED.fields,updated_at=now();

-- name: DeleteExpenseLines :exec
DELETE FROM expenses.expense_lines WHERE org_id=$1 AND expense_id=$2;

-- name: InsertExpenseLine :exec
INSERT INTO expenses.expense_lines(id,org_id,expense_id,item_id,category_id,site_id,description,quantity,supplier_unit,unit_price,total_price,extras,register_as_asset,asset_split,asset_id)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15);

-- name: ListExpenseLines :many
SELECT id,expense_id,item_id,category_id,site_id,description,quantity::text,supplier_unit,unit_price::text,total_price::text,extras,register_as_asset,asset_split,asset_id
FROM expenses.expense_lines WHERE org_id=$1 AND expense_id=$2 ORDER BY created_at,id;

-- name: DeleteEntryLevelAllocations :exec
DELETE FROM expenses.entry_allocations WHERE org_id=$1 AND entry_id=$2 AND line_id IS NULL;

-- name: InsertEntryAllocation :exec
INSERT INTO expenses.entry_allocations(id,org_id,entry_id,line_id,site_id,basis_points)
VALUES($1,$2,$3,$4,$5,$6);

-- name: ListEntryAllocations :many
SELECT id,entry_id,line_id,site_id,basis_points
FROM expenses.entry_allocations WHERE org_id=$1 AND entry_id=$2 ORDER BY line_id NULLS FIRST,site_id,id;
