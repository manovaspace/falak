-- Every query is scoped by org_id. The store takes the organization from the
-- request context; handlers never pass it by hand.

-- name: ListExpenseCategories :many
SELECT id,slug,name_fa,name_en,sort_order FROM expenses.expense_categories WHERE org_id=$1 AND is_active=true ORDER BY sort_order,slug;

-- name: ListAllExpenseCategories :many
SELECT id, slug, name_fa, name_en, sort_order, is_active FROM expenses.expense_categories
WHERE org_id=$1 ORDER BY sort_order, slug;

-- name: ExpenseCategoryActive :one
SELECT is_active FROM expenses.expense_categories WHERE org_id=$1 AND id=$2;

-- name: ExpenseCategoryNames :one
SELECT name_fa,name_en FROM expenses.expense_categories WHERE org_id=$1 AND id=$2;

-- name: InsertExpense :exec
INSERT INTO expenses.expenses(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,quantity,quantity_unit,notes,purchase_at,uploader_subject,original_filename,media_type,file_size,object_key,due_on,extras,payer_account_id,receiver_id)
VALUES($1,$2,$3,$4,'IRR','toman',$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19);

-- name: InsertInitialPayment :exec
INSERT INTO expenses.expense_payments(id,org_id,expense_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,NULL);

-- Bank accounts and receivers are organization reference lists. Search uses the
-- same search_norm normalisation as the expense list; the store escapes LIKE
-- metacharacters before it binds the term.

-- name: ListBankAccounts :many
SELECT id,holder_name,holder_subject,bank_name,account_ref,is_active,created_at,updated_at
FROM expenses.bank_accounts
WHERE org_id=$1
  AND (sqlc.arg(include_inactive)::boolean OR is_active)
  AND (sqlc.arg(search)::text = '' OR search_norm(holder_name) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(bank_name) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(account_ref) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%')
ORDER BY holder_name,id;

-- name: GetBankAccount :one
SELECT id,holder_name,holder_subject,bank_name,account_ref,is_active,created_at,updated_at
FROM expenses.bank_accounts WHERE org_id=$1 AND id=$2;

-- name: GetBankAccountForUpdate :one
SELECT id,holder_name,holder_subject,bank_name,account_ref,is_active,created_at,updated_at
FROM expenses.bank_accounts WHERE org_id=$1 AND id=$2 FOR UPDATE;

-- name: InsertBankAccount :one
INSERT INTO expenses.bank_accounts(id,org_id,holder_name,holder_subject,bank_name,account_ref,is_active)
VALUES($1,$2,$3,$4,$5,$6,$7)
RETURNING id,holder_name,holder_subject,bank_name,account_ref,is_active,created_at,updated_at;

-- name: UpdateBankAccount :one
UPDATE expenses.bank_accounts
SET holder_name=$3,holder_subject=$4,bank_name=$5,account_ref=$6,is_active=$7,updated_at=now()
WHERE org_id=$1 AND id=$2
RETURNING id,holder_name,holder_subject,bank_name,account_ref,is_active,created_at,updated_at;

-- name: ListReceivers :many
SELECT id,name,description,phone,is_active,created_at,updated_at
FROM expenses.receivers
WHERE org_id=$1
  AND (sqlc.arg(include_inactive)::boolean OR is_active)
  AND (sqlc.arg(search)::text = '' OR search_norm(name) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(phone) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%')
ORDER BY name,id;

-- name: GetReceiver :one
SELECT id,name,description,phone,is_active,created_at,updated_at
FROM expenses.receivers WHERE org_id=$1 AND id=$2;

-- name: GetReceiverForUpdate :one
SELECT id,name,description,phone,is_active,created_at,updated_at
FROM expenses.receivers WHERE org_id=$1 AND id=$2 FOR UPDATE;

-- name: InsertReceiver :one
INSERT INTO expenses.receivers(id,org_id,name,description,phone,is_active)
VALUES($1,$2,$3,$4,$5,$6)
RETURNING id,name,description,phone,is_active,created_at,updated_at;

-- name: UpdateReceiver :one
UPDATE expenses.receivers
SET name=$3,description=$4,phone=$5,is_active=$6,updated_at=now()
WHERE org_id=$1 AND id=$2
RETURNING id,name,description,phone,is_active,created_at,updated_at;

-- name: InsertExpenseCategory :one
INSERT INTO expenses.expense_categories (id, org_id, slug, name_fa, name_en, sort_order)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, slug, name_fa, name_en, sort_order, is_active;

-- name: MaxExpenseCategorySortOrder :one
SELECT COALESCE(MAX(sort_order), 0)::int FROM expenses.expense_categories WHERE org_id=$1;

-- name: UpdateExpenseCategoryNames :one
UPDATE expenses.expense_categories
SET name_fa=COALESCE(sqlc.narg('name_fa'), name_fa), name_en=COALESCE(sqlc.narg('name_en'), name_en)
WHERE id=$1 AND org_id=$2
RETURNING id, slug, name_fa, name_en, sort_order, is_active;

-- name: SetExpenseCategoryActive :exec
UPDATE expenses.expense_categories SET is_active=$2 WHERE id=$1 AND org_id=$3;

