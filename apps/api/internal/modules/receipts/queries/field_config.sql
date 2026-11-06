-- name: GetReceiptFieldConfig :one
SELECT org_id,receipt_lines_enabled,fields,created_at,updated_at FROM receipts.org_field_configs WHERE org_id=$1;

-- name: UpsertReceiptFieldConfig :exec
INSERT INTO receipts.org_field_configs(org_id,receipt_lines_enabled,fields,updated_at)
VALUES($1,$2,$3,now())
ON CONFLICT(org_id) DO UPDATE SET receipt_lines_enabled=EXCLUDED.receipt_lines_enabled,fields=EXCLUDED.fields,updated_at=now();

-- name: DeleteReceiptLines :exec
DELETE FROM receipts.receipt_lines WHERE org_id=$1 AND receipt_id=$2;

-- name: InsertReceiptLine :exec
INSERT INTO receipts.receipt_lines(id,org_id,receipt_id,item_id,description,quantity,unit_price,total_price,extras)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9);

-- name: ListReceiptLines :many
SELECT id,receipt_id,item_id,description,quantity::text,unit_price::text,total_price::text,extras
FROM receipts.receipt_lines WHERE org_id=$1 AND receipt_id=$2 ORDER BY created_at,id;
