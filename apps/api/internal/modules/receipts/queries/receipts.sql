-- name: ListReceiptCategories :many
SELECT id,slug,name_fa,name_en,sort_order FROM receipts.receipt_categories WHERE is_active=true ORDER BY sort_order,slug;

-- name: ReceiptCategoryActive :one
SELECT is_active FROM receipts.receipt_categories WHERE id=$1;

-- name: ReceiptCategoryNames :one
SELECT name_fa,name_en FROM receipts.receipt_categories WHERE id=$1;

-- name: InsertReceipt :exec
INSERT INTO receipts.receipts(id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,quantity,quantity_unit,notes,purchase_at,uploader_subject,original_filename,media_type,file_size,object_key,due_on)
VALUES($1,$2,$3,'IRR','toman',$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15);

-- name: InsertInitialPayment :exec
INSERT INTO receipts.receipt_payments(id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key)
VALUES($1,$2,$3,$4,$5,$6,$7,NULL);
