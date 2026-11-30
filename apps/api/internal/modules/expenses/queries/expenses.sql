-- Every query is scoped by org_id. The store takes the organization from the
-- request context; handlers never pass it by hand.

-- name: ListExpenseCategories :many
SELECT id,parent_id,depth,nature,slug,name_fa,name_en,standard_category_code,field_toggles,sort_order,is_active
FROM expenses.expense_categories WHERE org_id=$1 AND is_active=true ORDER BY sort_order,slug;

-- name: ListAllExpenseCategories :many
SELECT id,parent_id,depth,nature,slug,name_fa,name_en,standard_category_code,field_toggles,sort_order,is_active
FROM expenses.expense_categories WHERE org_id=$1 ORDER BY sort_order,slug;

-- name: GetExpenseCategory :one
SELECT id,parent_id,depth,nature,slug,name_fa,name_en,standard_category_code,field_toggles,sort_order,is_active
FROM expenses.expense_categories WHERE org_id=$1 AND id=$2;

-- name: GetExpenseCategoryForUpdate :one
SELECT id,parent_id,depth,nature,slug,name_fa,name_en,standard_category_code,field_toggles,sort_order,is_active
FROM expenses.expense_categories WHERE org_id=$1 AND id=$2 FOR UPDATE;

-- name: StandardCategoryExists :one
SELECT EXISTS(SELECT 1 FROM expenses.standard_categories WHERE code=$1);

-- name: ExpenseCategoryActive :one
SELECT is_active FROM expenses.expense_categories WHERE org_id=$1 AND id=$2;

-- name: ExpenseCategoryNames :one
SELECT name_fa,name_en FROM expenses.expense_categories WHERE org_id=$1 AND id=$2;

-- name: InsertExpense :exec
INSERT INTO expenses.expenses(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,quantity,quantity_unit,notes,purchase_at,uploader_subject,original_filename,media_type,file_size,object_key,due_on,extras,account_id,provider_id,site_id,record_status,posted_at)
VALUES($1,$2,$3,$4,'IRR','toman',$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,'posted',now());

-- name: InsertInitialPayment :exec
INSERT INTO expenses.expense_payments(id,org_id,expense_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,site_id,idempotency_key)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,NULL);

-- Accounts and providers are organization reference lists. Search uses the
-- same search_norm normalisation as the expense list; the store escapes LIKE
-- metacharacters before it binds the term.

-- name: ListAccounts :many
SELECT id,holder_name,holder_subject,bank_name,account_ref,is_active,created_at,updated_at
FROM expenses.accounts
WHERE org_id=$1
  AND (sqlc.arg(include_inactive)::boolean OR is_active)
  AND (sqlc.arg(search)::text = '' OR search_norm(holder_name) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(bank_name) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(account_ref) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%')
ORDER BY holder_name,id;

-- name: GetAccount :one
SELECT id,holder_name,holder_subject,bank_name,account_ref,is_active,created_at,updated_at
FROM expenses.accounts WHERE org_id=$1 AND id=$2;

-- name: GetAccountForUpdate :one
SELECT id,holder_name,holder_subject,bank_name,account_ref,is_active,created_at,updated_at
FROM expenses.accounts WHERE org_id=$1 AND id=$2 FOR UPDATE;

-- name: InsertAccount :one
INSERT INTO expenses.accounts(id,org_id,holder_name,holder_subject,bank_name,account_ref,is_active)
VALUES($1,$2,$3,$4,$5,$6,$7)
RETURNING id,holder_name,holder_subject,bank_name,account_ref,is_active,created_at,updated_at;

-- name: UpdateAccount :one
UPDATE expenses.accounts
SET holder_name=$3,holder_subject=$4,bank_name=$5,account_ref=$6,is_active=$7,updated_at=now()
WHERE org_id=$1 AND id=$2
RETURNING id,holder_name,holder_subject,bank_name,account_ref,is_active,created_at,updated_at;

-- name: ListProviders :many
SELECT id,name,description,phone,is_active,created_at,updated_at
FROM expenses.providers
WHERE org_id=$1
  AND (sqlc.arg(include_inactive)::boolean OR is_active)
  AND (sqlc.arg(search)::text = '' OR search_norm(name) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(phone) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%')
ORDER BY name,id;

-- name: GetProvider :one
SELECT id,name,description,phone,is_active,created_at,updated_at
FROM expenses.providers WHERE org_id=$1 AND id=$2;

-- name: GetProviderForUpdate :one
SELECT id,name,description,phone,is_active,created_at,updated_at
FROM expenses.providers WHERE org_id=$1 AND id=$2 FOR UPDATE;

-- name: InsertProvider :one
INSERT INTO expenses.providers(id,org_id,name,description,phone,is_active)
VALUES($1,$2,$3,$4,$5,$6)
RETURNING id,name,description,phone,is_active,created_at,updated_at;

-- name: UpdateProvider :one
UPDATE expenses.providers
SET name=$3,description=$4,phone=$5,is_active=$6,updated_at=now()
WHERE org_id=$1 AND id=$2
RETURNING id,name,description,phone,is_active,created_at,updated_at;

-- name: InsertExpenseCategory :one
INSERT INTO expenses.expense_categories (id, org_id, parent_id, depth, nature, slug, name_fa, name_en, standard_category_code, field_toggles, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id, parent_id, depth, nature, slug, name_fa, name_en, standard_category_code, field_toggles, sort_order, is_active;

-- name: MaxExpenseCategorySortOrder :one
SELECT COALESCE(MAX(sort_order), 0)::int FROM expenses.expense_categories WHERE org_id=$1;

-- name: UpdateExpenseCategory :one
UPDATE expenses.expense_categories
SET parent_id=$3, depth=$4, nature=$5, name_fa=$6, name_en=$7, standard_category_code=$8, field_toggles=$9, sort_order=$10, is_active=$11
WHERE id=$1 AND org_id=$2
RETURNING id, parent_id, depth, nature, slug, name_fa, name_en, standard_category_code, field_toggles, sort_order, is_active;

-- name: InsertCategoryAudit :exec
INSERT INTO expenses.expense_audit (org_id, actor_subject, action, target_type, target_id, before, after)
VALUES ($1, $2, $3, 'expense_category', $4, NULLIF(sqlc.narg('before')::text, '')::jsonb, NULLIF(sqlc.narg('after')::text, '')::jsonb);


-- Summaries of one account or provider over every expense of the organization
-- that names it, in every status. paid is the sum of the non-voided payments of
-- each expense, as the expense read model derives it; remaining is the total
-- minus paid, never below zero per expense. The store formats the amounts.

-- name: AccountExpenseSummary :one
SELECT count(*)::bigint AS expense_count,
  COALESCE(SUM(r.entered_amount), 0)::text AS total_entered_amount,
  COALESCE(SUM(r.amount_minor_units), 0)::text AS total_minor_units,
  COALESCE(SUM(s.paid), 0)::text AS paid_minor_units,
  COALESCE(SUM(GREATEST(r.amount_minor_units - s.paid, 0)), 0)::text AS remaining_minor_units,
  (COUNT(*) FILTER (WHERE r.amount_minor_units - s.paid > 0))::bigint AS unpaid_count
FROM expenses.expenses r
LEFT JOIN LATERAL (SELECT COALESCE(SUM(p.amount_minor_units), 0) AS paid FROM expenses.expense_payments p WHERE p.org_id=r.org_id AND p.expense_id=r.id AND p.voided_at IS NULL) s ON TRUE
WHERE r.org_id=$1 AND r.account_id=$2 AND r.record_status='posted'
  AND (NOT sqlc.arg(restrict_sites)::boolean OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]));

-- name: ProviderExpenseSummary :one
SELECT count(*)::bigint AS expense_count,
  COALESCE(SUM(r.entered_amount), 0)::text AS total_entered_amount,
  COALESCE(SUM(r.amount_minor_units), 0)::text AS total_minor_units,
  COALESCE(SUM(s.paid), 0)::text AS paid_minor_units,
  COALESCE(SUM(GREATEST(r.amount_minor_units - s.paid, 0)), 0)::text AS remaining_minor_units,
  (COUNT(*) FILTER (WHERE r.amount_minor_units - s.paid > 0))::bigint AS unpaid_count
FROM expenses.expenses r
LEFT JOIN LATERAL (SELECT COALESCE(SUM(p.amount_minor_units), 0) AS paid FROM expenses.expense_payments p WHERE p.org_id=r.org_id AND p.expense_id=r.id AND p.voided_at IS NULL) s ON TRUE
WHERE r.org_id=$1 AND r.provider_id=$2 AND r.record_status='posted'
  AND (NOT sqlc.arg(restrict_sites)::boolean OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]));
