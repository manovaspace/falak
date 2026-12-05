-- Static SQL used by day_close.go. Every query is scoped by org_id. Sales day
-- closes (modules/sales) own their own queries; these rows are the expenses
-- Finance entries, payments and categories that a day close posts and reverses.

-- name: ExpenseDayCloseCashBoxByID :one
SELECT id, currency
FROM expenses.accounts
WHERE org_id = sqlc.arg(org_id)
  AND id = sqlc.arg(account_id)
  AND is_active = TRUE
  AND kind = 'cash_box'
  AND is_tip_box = FALSE
  AND (site_id IS NULL OR site_id = sqlc.arg(site_id)::uuid);

-- name: ExpenseDayCloseFirstCashBox :one
SELECT id, currency
FROM expenses.accounts
WHERE org_id = sqlc.arg(org_id)
  AND site_id = sqlc.arg(site_id)::uuid
  AND kind = 'cash_box'
  AND is_tip_box = FALSE
  AND is_active = TRUE
ORDER BY created_at ASC, id ASC
LIMIT 1;

-- name: ExpenseDayCloseTipBox :one
SELECT id, currency
FROM expenses.accounts
WHERE org_id = sqlc.arg(org_id)
  AND site_id = sqlc.arg(site_id)::uuid
  AND kind = 'cash_box'
  AND is_tip_box = TRUE
  AND is_active = TRUE
LIMIT 1;

-- name: ExpenseDayCloseExcludedEntries :many
SELECT e.id, pa.payment_id
FROM expenses.expenses e
LEFT JOIN expenses.payment_allocations pa
  ON pa.org_id = e.org_id AND pa.entry_id = e.id
WHERE e.org_id = sqlc.arg(org_id)
  AND e.source_module = 'sales'
  AND e.source_type = 'day_close'
  AND e.source_id = sqlc.arg(day_close_id)::uuid;

-- name: ExpenseDayCloseActiveAccount :one
SELECT is_active
FROM expenses.accounts
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(account_id);

-- name: InsertExpenseDayCloseAdjustment :exec
INSERT INTO expenses.expenses (
  id, org_id, type, adjustment_direction, record_status, posted_at, title,
  currency_code, denomination_code, entered_amount, amount_minor_units,
  purchase_at, account_id, site_id,
  source_module, source_type, source_id, source_version,
  uploader_subject
) VALUES (
  $1, $2, 'adjustment', $3, 'posted', now(), $4,
  'IRR', 'toman', $5, $6,
  $7, $8, $9,
  'sales', 'day_close', $10, $11,
  $12
);

-- name: InsertExpenseDayCloseEntry :exec
INSERT INTO expenses.expenses (
  id, org_id, type, record_status, posted_at, title, category_id,
  currency_code, denomination_code, entered_amount, amount_minor_units,
  purchase_at, account_id, person_party_id, site_id,
  source_module, source_type, source_id, source_version,
  uploader_subject
) VALUES (
  $1, $2, 'in', 'posted', now(), $3, $4,
  'IRR', 'toman', $5, $6,
  $7, $8, $9, $10,
  'sales', 'day_close', $11, $12,
  $13
);

-- name: InsertExpenseDayClosePayment :exec
INSERT INTO expenses.payments (
  id, org_id, direction, money_account_id, site_id,
  entered_amount, amount_minor_units, paid_at, method,
  reference, note, recorded_by_subject, idempotency_key, request_hash
) VALUES (
  $1, $2, 'in', $3, $4,
  $5, $6, $7, $8,
  $9, $10, $11, $12, $13
);

-- name: InsertExpenseDayClosePaymentAllocation :exec
INSERT INTO expenses.payment_allocations (
  id, org_id, payment_id, entry_id, amount_minor_units, recorded_by_subject
) VALUES (
  $1, $2, $3, $4, $5, $6
);

-- name: ExpenseDaySalesCategoryID :one
SELECT id
FROM expenses.expense_categories
WHERE org_id = sqlc.arg(org_id) AND nature = 'sales'
ORDER BY is_active DESC,
         CASE WHEN slug = 'sales' THEN 0 WHEN standard_category_code = 'sales_correction' THEN 1 ELSE 2 END,
         sort_order ASC,
         id ASC
LIMIT 1;

-- name: InsertExpenseDaySalesCategory :one
INSERT INTO expenses.expense_categories (
  id, org_id, depth, nature, slug, name_fa, name_en, sort_order
) VALUES (
  $1, $2, 1, 'sales', 'sales', 'فروش', 'Sales', 1
)
ON CONFLICT (org_id, slug) DO UPDATE
SET nature = expenses.expense_categories.nature
RETURNING id;

-- name: ExpenseDayTipsCategoryID :one
SELECT id
FROM expenses.expense_categories
WHERE org_id = sqlc.arg(org_id) AND nature = 'held_for_others'
ORDER BY is_active DESC,
         CASE WHEN slug = 'tips' THEN 0 WHEN standard_category_code = 'tips' THEN 1 ELSE 2 END,
         sort_order ASC,
         id ASC
LIMIT 1;

-- name: InsertExpenseDayTipsCategory :one
INSERT INTO expenses.expense_categories (
  id, org_id, depth, nature, slug, name_fa, name_en, standard_category_code, sort_order
) VALUES (
  $1, $2, 1, 'held_for_others', 'tips', 'انعام', 'Tips', 'tips', 110
)
ON CONFLICT (org_id, slug) DO UPDATE
SET nature = expenses.expense_categories.nature
RETURNING id;

-- name: ListExpenseDayCloseOriginals :many
SELECT id, type, COALESCE(title, '') AS title, category_id,
       entered_amount::text AS entered_amount, amount_minor_units::text AS amount_minor_units,
       purchase_at, account_id, site_id
FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id)
  AND source_module = 'sales'
  AND source_type = 'day_close'
  AND source_id = sqlc.arg(day_close_id)::uuid
  AND source_version = sqlc.arg(source_version)
  AND type IN ('in', 'adjustment')
  AND record_status = 'posted'
ORDER BY account_id ASC, id ASC
FOR UPDATE;

-- name: VoidExpenseDayCloseAdjustment :exec
UPDATE expenses.expenses
SET record_status = 'void',
    voided_at = now(),
    voided_by_subject = sqlc.arg(voided_by_subject),
    void_reason = sqlc.arg(void_reason),
    updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id) AND record_status = 'posted';

-- name: ListActivePaymentsForExpenseDayClose :many
SELECT p.id, p.amount_minor_units::text AS amount_minor_units
FROM expenses.payment_allocations pa
JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
WHERE pa.org_id = sqlc.arg(org_id)
  AND pa.entry_id = sqlc.arg(entry_id)
  AND p.voided_at IS NULL
ORDER BY p.id ASC;

-- name: VoidExpenseDayClosePayment :one
UPDATE expenses.payments
SET voided_at = now(), voided_by_subject = sqlc.arg(voided_by_subject), void_reason = sqlc.arg(void_reason)
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id) AND voided_at IS NULL
RETURNING id::text AS voided_id;

-- name: InsertExpenseDayCloseReversal :exec
INSERT INTO expenses.expenses (
  id, org_id, type, record_status, posted_at, title, category_id,
  currency_code, denomination_code, entered_amount, amount_minor_units,
  purchase_at, extras, account_id, site_id,
  source_module, source_type, source_id, source_version,
  uploader_subject
) VALUES (
  $1, $2, 'reversal', 'posted', now(), $3, $4,
  'IRR', 'toman', $5, $6,
  $7, $8, $9, $10,
  'sales', 'day_close', $11, $12,
  $13
);

-- name: ListExpenseDayCloseArtifactEntries :many
SELECT e.id, e.source_id, e.source_version, e.type, COALESCE(c.nature, '') AS nature,
       e.amount_minor_units::text AS amount_minor_units
FROM expenses.expenses e
LEFT JOIN expenses.expense_categories c
  ON c.org_id = e.org_id AND c.id = e.category_id
WHERE e.org_id = sqlc.arg(org_id)
  AND e.source_module = 'sales'
  AND e.source_type = 'day_close'
  AND e.source_id = ANY(string_to_array(NULLIF(sqlc.arg(source_ids_csv)::text, ''), ',')::uuid[])
  AND e.record_status = 'posted'
  AND e.type IN ('in', 'adjustment')
ORDER BY e.created_at ASC, e.id ASC;
