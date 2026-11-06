-- Every query is scoped by org_id. The store takes the organization from the
-- request context; handlers never pass it by hand.

-- name: ListReceiptCategories :many
SELECT id,slug,name_fa,name_en,sort_order FROM receipts.receipt_categories WHERE org_id=$1 AND is_active=true ORDER BY sort_order,slug;

-- name: ReceiptCategoryActive :one
SELECT is_active FROM receipts.receipt_categories WHERE org_id=$1 AND id=$2;

-- name: ReceiptCategoryNames :one
SELECT name_fa,name_en FROM receipts.receipt_categories WHERE org_id=$1 AND id=$2;

-- name: InsertReceipt :exec
INSERT INTO receipts.receipts(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,quantity,quantity_unit,notes,purchase_at,uploader_subject,original_filename,media_type,file_size,object_key,due_on,extras)
VALUES($1,$2,$3,$4,'IRR','toman',$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17);

-- name: InsertInitialPayment :exec
INSERT INTO receipts.receipt_payments(id,org_id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,NULL);
