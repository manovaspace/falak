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
INSERT INTO expenses.expenses(id,org_id,type,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,quantity,quantity_unit,notes,purchase_at,uploader_subject,due_on,extras,account_id,provider_id,counterparty_party_id,site_id,record_status,posted_at)
VALUES($1,$2,'out',$3,$4,'IRR','toman',$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,'posted',now());

-- name: SetExpenseCreationKey :exec
UPDATE expenses.expenses SET creation_key=$3, creation_hash=$4 WHERE org_id=$1 AND id=$2;

-- name: UpdateExpenseFields :exec
-- The always-written edit columns, then the optional ones. Each set_* flag says
-- whether the caller sent the field: a false flag keeps the stored value, a true
-- flag with a NULL narg clears it. COALESCE cannot express that, so every
-- optional column uses CASE.
UPDATE expenses.expenses
SET title = sqlc.narg(title)::text,
  entered_amount = sqlc.arg(entered_amount)::numeric,
  amount_minor_units = sqlc.arg(amount_minor_units)::numeric,
  quantity = sqlc.narg(quantity)::numeric,
  quantity_unit = sqlc.narg(quantity_unit)::text,
  notes = sqlc.narg(notes)::text,
  reference_no = CASE WHEN sqlc.arg(set_reference_no)::boolean THEN sqlc.narg(reference_no)::varchar(120) ELSE reference_no END,
  purchase_at = sqlc.arg(purchase_at)::timestamptz,
  category_id = CASE WHEN sqlc.arg(set_category)::boolean THEN sqlc.narg(category_id)::uuid ELSE category_id END,
  due_on = CASE WHEN sqlc.arg(set_due_on)::boolean THEN sqlc.narg(due_on)::date ELSE due_on END,
  account_id = CASE WHEN sqlc.arg(set_account)::boolean THEN sqlc.narg(account_id)::uuid ELSE account_id END,
  to_money_account_id = CASE WHEN sqlc.arg(set_to_account)::boolean THEN sqlc.narg(to_money_account_id)::uuid ELSE to_money_account_id END,
  provider_id = CASE WHEN sqlc.arg(set_provider_id)::boolean THEN sqlc.narg(provider_id)::uuid ELSE provider_id END,
  counterparty_party_id = CASE WHEN sqlc.arg(set_counterparty)::boolean THEN sqlc.narg(counterparty_party_id)::uuid ELSE counterparty_party_id END,
  person_party_id = CASE WHEN sqlc.arg(set_person_party_id)::boolean THEN sqlc.narg(person_party_id)::uuid ELSE person_party_id END,
  period_from = CASE WHEN sqlc.arg(set_period_from)::boolean THEN sqlc.narg(period_from)::date ELSE period_from END,
  period_to = CASE WHEN sqlc.arg(set_period_to)::boolean THEN sqlc.narg(period_to)::date ELSE period_to END,
  site_id = CASE WHEN sqlc.arg(set_site_id)::boolean THEN sqlc.narg(site_id)::uuid ELSE site_id END,
  updated_at = now()
WHERE org_id = sqlc.arg(org_id)::uuid AND id = sqlc.arg(id)::uuid;

-- name: UpdateEntryFields :exec
-- The entry edit columns. Each set_* flag says whether the caller sent the field:
-- a false flag keeps the stored value, a true flag with a NULL narg clears it.
UPDATE expenses.expenses
SET title = sqlc.narg(title)::text,
  entered_amount = sqlc.arg(entered_amount)::numeric,
  amount_minor_units = sqlc.arg(amount_minor_units)::numeric,
  quantity = sqlc.narg(quantity)::numeric,
  quantity_unit = sqlc.narg(quantity_unit)::text,
  notes = sqlc.narg(notes)::text,
  reference_no = CASE WHEN sqlc.arg(set_reference_no)::boolean THEN sqlc.narg(reference_no)::varchar(120) ELSE reference_no END,
  purchase_at = sqlc.arg(purchase_at)::timestamptz,
  category_id = CASE WHEN sqlc.arg(set_category)::boolean THEN sqlc.narg(category_id)::uuid ELSE category_id END,
  period_from = CASE WHEN sqlc.arg(set_period_from)::boolean THEN sqlc.narg(period_from)::date ELSE period_from END,
  period_to = CASE WHEN sqlc.arg(set_period_to)::boolean THEN sqlc.narg(period_to)::date ELSE period_to END,
  due_on = CASE WHEN sqlc.arg(set_due_on)::boolean THEN sqlc.narg(due_on)::date ELSE due_on END,
  account_id = CASE WHEN sqlc.arg(set_account)::boolean THEN sqlc.narg(account_id)::uuid ELSE account_id END,
  to_money_account_id = CASE WHEN sqlc.arg(set_to_account)::boolean THEN sqlc.narg(to_money_account_id)::uuid ELSE to_money_account_id END,
  provider_id = CASE WHEN sqlc.arg(set_provider_id)::boolean THEN sqlc.narg(provider_id)::uuid ELSE provider_id END,
  counterparty_party_id = CASE WHEN sqlc.arg(set_counterparty)::boolean THEN sqlc.narg(counterparty_party_id)::uuid ELSE counterparty_party_id END,
  person_party_id = CASE WHEN sqlc.arg(set_person)::boolean THEN sqlc.narg(person_party_id)::uuid ELSE person_party_id END,
  site_id = CASE WHEN sqlc.arg(set_site_id)::boolean THEN sqlc.narg(site_id)::uuid ELSE site_id END,
  extras = CASE WHEN sqlc.arg(set_extras)::boolean THEN sqlc.arg(extras)::jsonb ELSE extras END,
  updated_at = now()
WHERE org_id = sqlc.arg(org_id)::uuid AND id = sqlc.arg(id)::uuid;

-- name: ListAttachmentsByOwner :many
SELECT id,owner_type,owner_id,kind,caption,object_key,original_filename,media_type,size_bytes,sha256,position,created_at,created_by_subject
FROM expenses.attachments
WHERE org_id=$1 AND owner_type=$2 AND owner_id=$3 AND removed_at IS NULL
ORDER BY position ASC, created_at ASC, id ASC;

-- name: ListAttachmentsByOwners :many
SELECT id,owner_type,owner_id,kind,caption,object_key,original_filename,media_type,size_bytes,sha256,position,created_at,created_by_subject
FROM expenses.attachments
WHERE org_id=$1 AND owner_type=$2 AND owner_id = ANY(string_to_array(NULLIF(sqlc.arg(owner_ids_csv)::text, ''), ',')::uuid[]) AND removed_at IS NULL
ORDER BY position ASC, created_at ASC, id ASC;

-- name: GetAttachment :one
SELECT id,owner_type,owner_id,kind,caption,object_key,original_filename,media_type,size_bytes,sha256,position,created_at,created_by_subject
FROM expenses.attachments
WHERE org_id=$1 AND owner_type=$2 AND owner_id=$3 AND id=$4 AND removed_at IS NULL;

-- name: CountActiveAttachmentsByOwner :one
SELECT COUNT(*)::int
FROM expenses.attachments
WHERE org_id=$1 AND owner_type=$2 AND owner_id=$3 AND removed_at IS NULL;

-- name: InsertAttachment :one
INSERT INTO expenses.attachments(id,org_id,owner_type,owner_id,kind,caption,object_key,original_filename,media_type,size_bytes,sha256,position,created_by_subject)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
RETURNING id,owner_type,owner_id,kind,caption,object_key,original_filename,media_type,size_bytes,sha256,position,created_at,created_by_subject;

-- name: UpdateAttachmentFields :one
-- Only the fields the caller sets change. set_caption distinguishes "leave the
-- caption" from "clear the caption" (caption NULL); kind and position keep their
-- value when the narg is NULL. The store reads the row instead when nothing is set.
UPDATE expenses.attachments
SET caption = CASE WHEN sqlc.arg(set_caption)::boolean THEN sqlc.narg(caption)::text ELSE caption END,
  kind = COALESCE(sqlc.narg(kind)::text, kind),
  position = COALESCE(sqlc.narg(position)::integer, position)
WHERE org_id = sqlc.arg(org_id)
  AND owner_type = sqlc.arg(owner_type)
  AND owner_id = sqlc.arg(owner_id)
  AND id = sqlc.arg(id)
  AND removed_at IS NULL
RETURNING id,owner_type,owner_id,kind,caption,object_key,original_filename,media_type,size_bytes,sha256,position,created_at,created_by_subject;

-- name: SoftRemoveAttachment :execrows
UPDATE expenses.attachments
SET removed_at=now(), removed_by_subject=$5
WHERE org_id=$1 AND owner_type=$2 AND owner_id=$3 AND id=$4 AND removed_at IS NULL;

-- name: HardDeleteAttachment :one
DELETE FROM expenses.attachments
WHERE org_id=$1 AND owner_type=$2 AND owner_id=$3 AND id=$4 AND removed_at IS NULL
RETURNING object_key;

-- name: ListAttachmentObjectKeysByOwner :many
SELECT object_key
FROM expenses.attachments
WHERE org_id=$1 AND owner_type=$2 AND owner_id=$3;

-- Accounts and providers are organization reference lists. Search uses the
-- same search_norm normalisation as the expense list; the store escapes LIKE
-- metacharacters before it binds the term.

-- name: ListAccounts :many
SELECT id,
  COALESCE(holder_name, label, '')::text AS holder_name,
  holder_subject,
  COALESCE(bank_name, '')::text AS bank_name,
  account_ref,
  is_active,created_at,updated_at
FROM expenses.accounts
WHERE org_id=$1
  AND kind IN ('bank_card', 'bank_account')
  AND site_id IS NULL
  AND (sqlc.arg(include_inactive)::boolean OR is_active)
  AND (sqlc.arg(search)::text = '' OR search_norm(COALESCE(holder_name, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(bank_name, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(label, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(account_ref, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%')
ORDER BY COALESCE(holder_name, label, ''),id;

-- name: GetAccount :one
SELECT id,
  COALESCE(holder_name, label, '')::text AS holder_name,
  holder_subject,
  COALESCE(bank_name, '')::text AS bank_name,
  account_ref,
  is_active,created_at,updated_at
FROM expenses.accounts
WHERE org_id=$1 AND id=$2
  AND kind IN ('bank_card', 'bank_account')
  AND site_id IS NULL;

-- name: GetAccountForUpdate :one
SELECT id,
  holder_name,
  holder_subject,
  bank_name,
  account_ref,
  kind,label,notes,site_id,holder_party_id,currency,bank_code,account_number,iban,card_number,is_tip_box,last_reconciled_at,last_reconciled_diff_minor,
  is_active,created_at,updated_at
FROM expenses.accounts
WHERE org_id=$1 AND id=$2
  AND kind IN ('bank_card', 'bank_account')
  AND site_id IS NULL
FOR UPDATE;

-- name: InsertAccount :one
INSERT INTO expenses.accounts(id,org_id,kind,label,holder_name,holder_subject,holder_party_id,bank_name,account_ref,card_number,currency,is_tip_box,is_active)
VALUES($1,$2,'bank_card',$3,$4,$5,$6,$7,$8,$9,'IRR',false,$10)
RETURNING id,
  COALESCE(holder_name, label, '')::text AS holder_name,
  holder_subject,
  COALESCE(bank_name, '')::text AS bank_name,
  account_ref,
  is_active,created_at,updated_at;

-- name: UpdateAccount :one
UPDATE expenses.accounts
SET holder_name=$3,holder_subject=$4,holder_party_id=$5,bank_name=$6,account_ref=$7,label=$8,card_number=$9,is_active=$10,updated_at=now()
WHERE org_id=$1 AND id=$2
  AND kind IN ('bank_card', 'bank_account')
  AND site_id IS NULL
RETURNING id,
  COALESCE(holder_name, label, '')::text AS holder_name,
  holder_subject,
  COALESCE(bank_name, '')::text AS bank_name,
  account_ref,
  is_active,created_at,updated_at;

-- name: ListMoneyAccounts :many
SELECT id,kind,label,notes,site_id,holder_party_id,currency,bank_code,bank_name,account_number,iban,card_number,is_tip_box,is_petty_cash,last_reconciled_at,last_reconciled_diff_minor,is_active,created_at,updated_at
FROM expenses.accounts
WHERE org_id=$1
  AND (sqlc.arg(include_inactive)::boolean OR is_active)
  AND (sqlc.narg(kind)::text IS NULL OR kind = sqlc.narg(kind)::text)
  AND (sqlc.narg(site_id)::uuid IS NULL OR site_id = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(is_tip_box)::boolean IS NULL OR is_tip_box = sqlc.narg(is_tip_box)::boolean)
  AND (sqlc.narg(is_petty_cash)::boolean IS NULL OR is_petty_cash = sqlc.narg(is_petty_cash)::boolean)
  AND (sqlc.narg(not_reconciled_days)::int IS NULL
       OR last_reconciled_at IS NULL
       OR ((COALESCE(sqlc.narg(as_of)::timestamptz, now()) AT TIME ZONE 'Asia/Tehran')::date
           - (last_reconciled_at AT TIME ZONE 'Asia/Tehran')::date) >= sqlc.narg(not_reconciled_days)::int)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]))
  AND (sqlc.arg(search)::text = ''
       OR search_norm(label) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(notes, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(holder_name, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(bank_name, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(bank_code, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(account_number, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(iban, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(card_number, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%')
ORDER BY CASE WHEN sqlc.arg(sort_oldest_reconciled)::boolean THEN last_reconciled_at END ASC NULLS FIRST, label ASC, id ASC;

-- name: CountMoneyAccounts :one
SELECT count(*)::int
FROM expenses.accounts
WHERE org_id=$1
  AND (sqlc.arg(include_inactive)::boolean OR is_active)
  AND (sqlc.narg(kind)::text IS NULL OR kind = sqlc.narg(kind)::text)
  AND (sqlc.narg(site_id)::uuid IS NULL OR site_id = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(is_tip_box)::boolean IS NULL OR is_tip_box = sqlc.narg(is_tip_box)::boolean)
  AND (sqlc.narg(is_petty_cash)::boolean IS NULL OR is_petty_cash = sqlc.narg(is_petty_cash)::boolean)
  AND (sqlc.narg(not_reconciled_days)::int IS NULL
       OR last_reconciled_at IS NULL
       OR ((COALESCE(sqlc.narg(as_of)::timestamptz, now()) AT TIME ZONE 'Asia/Tehran')::date
           - (last_reconciled_at AT TIME ZONE 'Asia/Tehran')::date) >= sqlc.narg(not_reconciled_days)::int)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]))
  AND (sqlc.arg(search)::text = ''
       OR search_norm(label) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(notes, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(holder_name, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(bank_name, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(bank_code, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(account_number, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(iban, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
       OR search_norm(COALESCE(card_number, '')) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%');

-- name: GetMoneyAccount :one
SELECT id,kind,label,notes,site_id,holder_party_id,currency,bank_code,bank_name,account_number,iban,card_number,is_tip_box,is_petty_cash,last_reconciled_at,last_reconciled_diff_minor,is_active,created_at,updated_at
FROM expenses.accounts WHERE org_id=$1 AND id=$2;

-- name: GetMoneyAccountForUpdate :one
SELECT id,kind,label,notes,site_id,holder_party_id,currency,bank_code,bank_name,holder_name,holder_subject,account_ref,account_number,iban,card_number,is_tip_box,is_petty_cash,last_reconciled_at,last_reconciled_diff_minor,is_active,created_at,updated_at
FROM expenses.accounts WHERE org_id=$1 AND id=$2 FOR UPDATE;

-- name: InsertMoneyAccount :one
INSERT INTO expenses.accounts(id,org_id,kind,label,notes,site_id,holder_party_id,currency,bank_code,bank_name,account_number,iban,card_number,is_tip_box,is_petty_cash,is_active)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
RETURNING id,kind,label,notes,site_id,holder_party_id,currency,bank_code,bank_name,account_number,iban,card_number,is_tip_box,is_petty_cash,last_reconciled_at,last_reconciled_diff_minor,is_active,created_at,updated_at;

-- name: UpdateMoneyAccount :one
UPDATE expenses.accounts
SET kind=$3,label=$4,notes=$5,site_id=$6,holder_party_id=$7,currency=$8,bank_code=$9,bank_name=$10,account_number=$11,iban=$12,card_number=$13,is_tip_box=$14,is_petty_cash=$15,is_active=$16,updated_at=now()
WHERE org_id=$1 AND id=$2
RETURNING id,kind,label,notes,site_id,holder_party_id,currency,bank_code,bank_name,account_number,iban,card_number,is_tip_box,is_petty_cash,last_reconciled_at,last_reconciled_diff_minor,is_active,created_at,updated_at;

-- name: InsertMoneyAccountAudit :exec
INSERT INTO expenses.expense_audit (org_id, actor_subject, action, target_type, target_id, before, after)
VALUES ($1, $2, $3, 'money_account', $4, NULLIF(sqlc.narg('before')::text, '')::jsonb, NULLIF(sqlc.narg('after')::text, '')::jsonb);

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

-- name: LockProviderName :exec
-- Serialises writes that name the same active provider in one organization,
-- so two concurrent creates cannot both pass ActiveProviderNameTaken.
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(org_id)::uuid::text || ':provider-name:' || search_norm(sqlc.arg(name)::text), 0));

-- name: ActiveProviderNameTaken :one
SELECT EXISTS (
  SELECT 1 FROM expenses.providers
  WHERE org_id=sqlc.arg(org_id)::uuid AND is_active AND id<>sqlc.arg(exclude_id)::uuid
    AND search_norm(name)=search_norm(sqlc.arg(name)::text)
);

-- name: InsertProvider :one
INSERT INTO expenses.providers(id,org_id,name,description,phone,is_active)
VALUES($1,$2,$3,$4,$5,$6)
RETURNING id,name,description,phone,is_active,created_at,updated_at;

-- name: UpdateProvider :one
UPDATE expenses.providers
SET name=$3,description=$4,phone=$5,is_active=$6,updated_at=now()
WHERE org_id=$1 AND id=$2
RETURNING id,name,description,phone,is_active,created_at,updated_at;

-- name: OrgHasExpenseCategories :one
SELECT EXISTS(SELECT 1 FROM expenses.expense_categories WHERE org_id = $1);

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


-- Stores the received shortfall of one expense (#674). Written by the purchase
-- discrepancy reconcile after each receive, link or bill change, and only when the value moves.

-- name: SetPayableReduction :execrows
-- Returns the rows changed. A change moves the bill's ledger generation by
-- generation_step (#693: 1 when a journal reposter re-posts the bill, else 0), so the
-- journal key follows the posting that is live.
UPDATE expenses.expenses
SET payable_reduction_minor_units = LEAST(sqlc.arg(payable_reduction_minor_units)::bigint, amount_minor_units),
    payable_ledger_generation = payable_ledger_generation + sqlc.arg(generation_step)::integer
WHERE org_id = sqlc.arg(org_id)::uuid AND id = sqlc.arg(id)::uuid
  AND payable_reduction_minor_units <> LEAST(sqlc.arg(payable_reduction_minor_units)::bigint, amount_minor_units);

-- name: LockExpenseForPayable :one
-- Locks the bill row for the rest of the transaction, so a reduction change and its
-- journal re-post see the state before and after one change, never a concurrent one.
SELECT id FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id)::uuid AND id = sqlc.arg(id)::uuid
FOR UPDATE;

-- Summaries of one account or provider over every expense of the organization
-- that names it, in every status. paid is the sum of the non-voided payments of
-- each expense, as the expense read model derives it; remaining is the payable
-- (the total minus the received shortfall, #674) minus paid, never below zero per
-- expense. The store formats the amounts.

-- name: AccountExpenseSummary :one
SELECT count(*)::bigint AS expense_count,
  COALESCE(SUM(r.entered_amount), 0)::text AS total_entered_amount,
  COALESCE(SUM(r.amount_minor_units), 0)::text AS total_minor_units,
  COALESCE(SUM(s.paid), 0)::text AS paid_minor_units,
  COALESCE(SUM(GREATEST(r.amount_minor_units - r.payable_reduction_minor_units - s.paid, 0)), 0)::text AS remaining_minor_units,
  (COUNT(*) FILTER (WHERE r.amount_minor_units - r.payable_reduction_minor_units - s.paid > 0))::bigint AS unpaid_count
FROM expenses.expenses r
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(pa.amount_minor_units), 0) AS paid
  FROM expenses.payment_allocations pa
  JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
  LEFT JOIN expenses.cheques ch ON ch.org_id=p.org_id AND ch.id=p.cheque_id
  WHERE pa.org_id=r.org_id AND pa.entry_id=r.id AND p.voided_at IS NULL
    AND (
      p.cheque_id IS NULL
      OR (p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
      OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
    )
) s_raw ON TRUE
CROSS JOIN LATERAL (
  SELECT (COALESCE(s_raw.paid, 0) + COALESCE((
    SELECT SUM(ca.amount_minor_units)
    FROM expenses.credit_allocations ca
    WHERE ca.org_id = r.org_id AND (ca.target_entry_id = r.id OR ca.credit_entry_id = r.id)
  ), 0)) AS paid
) s
WHERE r.org_id=$1 AND r.account_id=$2 AND r.type='out' AND r.record_status='posted'
  AND (NOT sqlc.arg(restrict_sites)::boolean OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]))
  AND (NOT sqlc.arg(owner_only)::boolean OR r.uploader_subject = sqlc.arg(owner_subject)::text);

-- name: ProviderExpenseSummary :one
SELECT count(*)::bigint AS expense_count,
  COALESCE(SUM(r.entered_amount), 0)::text AS total_entered_amount,
  COALESCE(SUM(r.amount_minor_units), 0)::text AS total_minor_units,
  COALESCE(SUM(s.paid), 0)::text AS paid_minor_units,
  COALESCE(SUM(GREATEST(r.amount_minor_units - r.payable_reduction_minor_units - s.paid, 0)), 0)::text AS remaining_minor_units,
  (COUNT(*) FILTER (WHERE r.amount_minor_units - r.payable_reduction_minor_units - s.paid > 0))::bigint AS unpaid_count
FROM expenses.expenses r
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(pa.amount_minor_units), 0) AS paid
  FROM expenses.payment_allocations pa
  JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
  LEFT JOIN expenses.cheques ch ON ch.org_id=p.org_id AND ch.id=p.cheque_id
  WHERE pa.org_id=r.org_id AND pa.entry_id=r.id AND p.voided_at IS NULL
    AND (
      p.cheque_id IS NULL
      OR (p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
      OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
    )
) s_raw ON TRUE
CROSS JOIN LATERAL (
  SELECT (COALESCE(s_raw.paid, 0) + COALESCE((
    SELECT SUM(ca.amount_minor_units)
    FROM expenses.credit_allocations ca
    WHERE ca.org_id = r.org_id AND (ca.target_entry_id = r.id OR ca.credit_entry_id = r.id)
  ), 0)) AS paid
) s
WHERE r.org_id=$1 AND COALESCE(r.counterparty_party_id, r.provider_id)=sqlc.narg(provider_id)::uuid AND r.type='out' AND r.record_status='posted'
  AND (NOT sqlc.arg(restrict_sites)::boolean OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]))
  AND (NOT sqlc.arg(owner_only)::boolean OR r.uploader_subject = sqlc.arg(owner_subject)::text);

-- name: MoneyAccountExpenseSummary :one
SELECT COALESCE(SUM(r.amount_minor_units), 0)::bigint AS total_minor_units,
  COALESCE(SUM(GREATEST(r.amount_minor_units - r.payable_reduction_minor_units - pay.paid, 0)), 0)::bigint AS unpaid_minor_units,
  (COUNT(*) FILTER (WHERE r.amount_minor_units - r.payable_reduction_minor_units - pay.paid > 0))::int AS open_count
FROM expenses.expenses r
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(pa.amount_minor_units), 0) AS paid
  FROM expenses.payment_allocations pa
  JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
  WHERE pa.org_id=r.org_id AND pa.entry_id=r.id AND p.voided_at IS NULL
    AND (
      p.cheque_id IS NULL
      OR EXISTS (
        SELECT 1 FROM expenses.cheques ch
        WHERE ch.org_id = p.org_id AND ch.id = p.cheque_id
          AND (
            (p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
            OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
          )
      )
    )
) pay_raw ON TRUE
CROSS JOIN LATERAL (
  SELECT (COALESCE(pay_raw.paid, 0) + COALESCE((
    SELECT SUM(ca.amount_minor_units)
    FROM expenses.credit_allocations ca
    WHERE ca.org_id = r.org_id AND (ca.target_entry_id = r.id OR ca.credit_entry_id = r.id)
  ), 0)) AS paid
) pay
WHERE r.org_id=$1 AND r.type='out' AND r.record_status='posted'
  AND (
    r.account_id = sqlc.arg(account_id)::uuid
    OR EXISTS (
      SELECT 1 FROM expenses.payment_allocations pa
      JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
      WHERE pa.org_id=r.org_id AND pa.entry_id=r.id AND p.voided_at IS NULL AND p.money_account_id=sqlc.arg(account_id)::uuid
    )
  )
  AND (
    NOT sqlc.arg(restrict_sites)::boolean
    OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[])
    OR (
      sqlc.arg(owner_scope)::boolean
      AND r.uploader_subject = sqlc.arg(owner_subject)::text
      AND (
        sqlc.arg(own_all_sites)::boolean
        OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(own_sites_csv)::text, ''), ',')::uuid[])
      )
    )
  );

-- name: ListAccountsMovements :many
SELECT 'entry'::text AS source,
       e.id,
       e.type,
       e.account_id,
       e.to_money_account_id,
       CASE
         WHEN e.type = 'adjustment' AND e.adjustment_direction = 'out'
           THEN -(e.amount_minor_units::bigint)
         ELSE e.amount_minor_units::bigint
       END AS amount_minor,
       e.purchase_at AS occurred_at,
       e.site_id,
       fa.site_id AS from_account_site_id,
       ta.site_id AS to_account_site_id,
       e.id AS ref_entry_id,
       COALESCE(e.title, '')::text AS title,
       false AS uncleared_cheque
FROM expenses.expenses e
LEFT JOIN expenses.accounts fa ON fa.org_id=e.org_id AND fa.id=e.account_id
LEFT JOIN expenses.accounts ta ON ta.org_id=e.org_id AND ta.id=e.to_money_account_id
WHERE e.org_id=$1
  AND e.record_status='posted'
  AND e.type IN ('transfer', 'opening', 'adjustment')
  AND (e.account_id = ANY(string_to_array(NULLIF(sqlc.arg(account_ids_csv)::text, ''), ',')::uuid[])
    OR e.to_money_account_id = ANY(string_to_array(NULLIF(sqlc.arg(account_ids_csv)::text, ''), ',')::uuid[]))
UNION ALL
SELECT 'payment'::text AS source,
       p.id,
       p.direction AS type,
       COALESCE(ch.money_account_id, p.money_account_id)::uuid AS account_id,
       NULL::uuid AS to_money_account_id,
       p.amount_minor_units::bigint AS amount_minor,
       CASE
         WHEN ch.id IS NOT NULL AND ch.status = 'cleared' THEN ch.status_at
         ELSE p.paid_at
       END AS occurred_at,
       p.site_id,
       NULL::uuid AS from_account_site_id,
       NULL::uuid AS to_account_site_id,
       COALESCE(alloc.single_entry_id, '00000000-0000-0000-0000-000000000000'::uuid) AS ref_entry_id,
       COALESCE(NULLIF(alloc.single_entry_title, ''), NULLIF(p.note, ''), NULLIF(p.reference, ''), '')::text AS title,
       (ch.id IS NOT NULL AND ch.status <> 'cleared')::boolean AS uncleared_cheque
FROM expenses.payments p
LEFT JOIN expenses.cheques ch ON ch.org_id = p.org_id AND ch.id = p.cheque_id
LEFT JOIN LATERAL (
  SELECT
    CASE WHEN COUNT(*) = 1 THEN MAX(pa.entry_id::text)::uuid ELSE NULL::uuid END AS single_entry_id,
    CASE WHEN COUNT(*) = 1 THEN MAX(ae.title)::text ELSE NULL::text END AS single_entry_title
  FROM expenses.payment_allocations pa
  JOIN expenses.expenses ae ON ae.org_id=pa.org_id AND ae.id=pa.entry_id
  WHERE pa.org_id=p.org_id AND pa.payment_id=p.id
) alloc ON TRUE
WHERE p.org_id=$1
  AND p.voided_at IS NULL
  AND COALESCE(ch.money_account_id, p.money_account_id) = ANY(string_to_array(NULLIF(sqlc.arg(account_ids_csv)::text, ''), ',')::uuid[]);

-- name: ListIssuedDeliveredChequesForAccounts :many
SELECT
  ch.money_account_id,
  ch.direction,
  ch.purpose,
  ch.status,
  ch.due_date::text AS due_date,
  ch.amount_minor_units
FROM expenses.cheques ch
WHERE ch.org_id = $1
  AND ch.direction = 'issued'
  AND ch.purpose = 'payment'
  AND ch.status = 'delivered'
  AND ch.money_account_id IS NOT NULL
  AND ch.money_account_id = ANY(string_to_array(NULLIF(sqlc.arg(account_ids_csv)::text, ''), ',')::uuid[]);

-- name: ListPersonalMoneyAccounts :many
SELECT id, holder_party_id
FROM expenses.accounts
WHERE org_id = $1
  AND kind = 'personal'
  AND holder_party_id IS NOT NULL
  AND (sqlc.narg(party_id)::uuid IS NULL OR holder_party_id = sqlc.narg(party_id)::uuid);

-- name: ListCurrentAccountEntryMovements :many
SELECT
  pa.id AS allocation_id,
  e.id AS entry_id,
  p.id AS payment_id,
  p.money_account_id,
  p.site_id,
  p.paid_at AS occurred_at,
  e.type AS entry_type,
  pa.amount_minor_units::bigint AS amount_minor,
  COALESCE(e.person_party_id, e.counterparty_party_id)::uuid AS party_id,
  COALESCE(NULLIF(e.title, ''), NULLIF(p.note, ''), NULLIF(p.reference, ''), '')::text AS title
FROM expenses.expenses e
JOIN expenses.expense_categories c ON c.org_id = e.org_id AND c.id = e.category_id
JOIN expenses.payment_allocations pa ON pa.org_id = e.org_id AND pa.entry_id = e.id
JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
LEFT JOIN expenses.accounts pma ON pma.org_id = p.org_id AND pma.id = p.money_account_id
WHERE e.org_id = $1
  AND e.record_status = 'posted'
  AND e.type IN ('in', 'out')
  AND c.nature IN ('owner', 'financing')
  AND COALESCE(e.person_party_id, e.counterparty_party_id) IS NOT NULL
  AND (sqlc.narg(party_id)::uuid IS NULL OR COALESCE(e.person_party_id, e.counterparty_party_id) = sqlc.narg(party_id)::uuid)
  AND p.voided_at IS NULL
  AND NOT (
    pma.id IS NOT NULL
    AND pma.kind = 'personal'
    AND pma.holder_party_id = COALESCE(e.person_party_id, e.counterparty_party_id)
  );

-- name: InsertReconciliation :one
INSERT INTO expenses.reconciliations (
  id, org_id, money_account_id, counted_balance_minor, system_balance_minor,
  difference_minor, reason, reconciled_at, reconciled_by_subject,
  resulting_entry_id, discrepancy_id
) VALUES (
  $1, $2, $3, $4, $5,
  $6, $7, $8, $9,
  $10, $11
)
RETURNING id, org_id, money_account_id, counted_balance_minor, system_balance_minor,
          difference_minor, reason, reconciled_at, reconciled_by_subject,
          resulting_entry_id, discrepancy_id, created_at;

-- name: UpdateMoneyAccountReconciled :exec
UPDATE expenses.accounts
SET last_reconciled_at = $3,
    last_reconciled_diff_minor = $4,
    updated_at = now()
WHERE org_id = $1 AND id = $2
  AND (last_reconciled_at IS NULL OR last_reconciled_at <= $3);

-- name: CountReconciliationsByAccount :one
SELECT count(*)::int
FROM expenses.reconciliations
WHERE org_id = $1 AND money_account_id = $2;

-- name: ListReconciliationsByAccount :many
SELECT id, org_id, money_account_id, counted_balance_minor, system_balance_minor,
       difference_minor, reason, reconciled_at, reconciled_by_subject,
       resulting_entry_id, discrepancy_id, created_at
FROM expenses.reconciliations
WHERE org_id = $1 AND money_account_id = $2
ORDER BY reconciled_at DESC, created_at DESC, id DESC
LIMIT $3 OFFSET $4;

-- name: ListCandidateReconciliationsForSelfClose :many
SELECT id, money_account_id, counted_balance_minor, system_balance_minor,
       difference_minor, reconciled_at, resulting_entry_id, discrepancy_id
FROM expenses.reconciliations
WHERE org_id = $1
  AND money_account_id = $2
  AND difference_minor <> 0
  AND discrepancy_id IS NOT NULL
  AND reconciled_at >= $3
ORDER BY reconciled_at ASC, id ASC;
