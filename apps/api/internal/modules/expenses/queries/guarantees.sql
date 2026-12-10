-- Guarantee create, read, list, count and transition queries used by
-- store_guarantees.go. Every query is scoped by org_id. List and count take
-- optional filters as nullable parameters; a NULL filter matches every row.

-- name: GetGuarantee :one
SELECT
  ch.id::text AS id,
  ch.direction,
  ch.purpose,
  ch.guarantee_reason,
  COALESCE(ch.expected_return_on::text, '')::text AS expected_return_on,
  ch.sayad_id,
  ch.serial,
  ch.bank_code,
  ch.branch,
  ch.cheque_book_id,
  ch.money_account_id,
  COALESCE(COALESCE(NULLIF(btrim(ma.label), ''), CASE WHEN NULLIF(btrim(ma.holder_name), '') IS NOT NULL AND NULLIF(btrim(ma.bank_name), '') IS NOT NULL THEN ma.holder_name || ' — ' || ma.bank_name END), '')::text AS money_account_label,
  COALESCE(ch.site_id, ma.site_id) AS site_id,
  ch.drawer_party_id,
  ch.payee_party_id,
  ch.amount_minor_units,
  ch.currency,
  ch.issue_date::text AS issue_date,
  ch.due_date::text AS due_date,
  ch.status,
  ch.status_at,
  COALESCE((
    SELECT e.id::text
    FROM expenses.expenses e
    WHERE e.org_id = ch.org_id
      AND e.source_module = 'finance'
      AND e.source_type = 'guarantee'
      AND e.source_id = ch.id
      AND e.record_status = 'posted'
    ORDER BY e.created_at DESC, e.id DESC
    LIMIT 1
  ), '')::text AS enforced_entry_id,
  ch.note,
  ch.extras,
  ch.version,
  ch.created_by_subject,
  ch.created_at,
  ch.updated_at
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = $1 AND ch.id = $2 AND ch.purpose = 'guarantee';

-- name: GetGuaranteeBookForIssue :one
SELECT status, money_account_id
FROM expenses.cheque_books
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: GetGuaranteeMoneyAccount :one
SELECT is_active, site_id
FROM expenses.accounts
WHERE org_id = $1 AND id = $2;

-- name: InsertGuaranteeCheque :exec
INSERT INTO expenses.cheques (
  id, org_id, direction, purpose, guarantee_reason, expected_return_on, site_id,
  sayad_id, serial, bank_code, branch,
  cheque_book_id, money_account_id, drawer_party_id, payee_party_id,
  amount_minor_units, currency, issue_date, due_date,
  status, status_at, note, extras, created_by_subject
) VALUES (
  $1, $2, $3, 'guarantee', $4, sqlc.arg(expected_return_on)::text::date, $5,
  $6, $7, $8, $9,
  $10, $11, $12, $13,
  $14, $15, sqlc.arg(issue_date)::text::date, sqlc.arg(due_date)::text::date,
  'held', sqlc.arg(status_at), $16, sqlc.arg(extras)::jsonb, $17
);

-- name: InsertGuaranteeCreatedEvent :exec
INSERT INTO expenses.cheque_events (
  org_id, cheque_id, kind, occurred_at, actor_subject, from_status, to_status,
  party_id, money_account_id, amount_minor_units, note
) VALUES ($1, $2, $3, $4, $5, NULL, $6, $7, $8, $9, $10);

-- name: GetGuaranteeForTransition :one
SELECT direction, status, serial, currency, cheque_book_id, money_account_id, site_id, drawer_party_id, payee_party_id, amount_minor_units, version
FROM expenses.cheques
WHERE org_id = $1 AND id = $2 AND purpose = 'guarantee'
FOR UPDATE;

-- name: UpdateGuaranteeStatus :exec
UPDATE expenses.cheques
SET status = $3,
    status_at = $4,
    version = version + 1,
    updated_at = now()
WHERE org_id = $1 AND id = $2 AND purpose = 'guarantee';

-- name: UpdateGuaranteeEnforced :exec
UPDATE expenses.cheques
SET status = $3,
    status_at = $4,
    money_account_id = $5,
    site_id = $6,
    version = version + 1,
    updated_at = now()
WHERE org_id = $1 AND id = $2 AND purpose = 'guarantee';

-- name: GuaranteeDefaultFinancingCategoryID :one
SELECT id
FROM expenses.expense_categories
WHERE org_id = sqlc.arg(org_id)
  AND nature = 'financing'
  AND is_active = true
  AND (slug = 'deposit-lease' OR standard_category_code = 'deposit_lease' OR slug <> 'staff-advance')
ORDER BY CASE WHEN slug = 'deposit-lease' THEN 0 WHEN standard_category_code = 'deposit_lease' THEN 1 ELSE 2 END,
         sort_order ASC,
         id ASC
LIMIT 1;

-- name: InsertGuaranteeDefaultFinancingCategory :one
INSERT INTO expenses.expense_categories (
  id, org_id, depth, nature, slug, name_fa, name_en, standard_category_code, sort_order
) VALUES (
  $1, $2, 1, 'financing', 'deposit-lease', 'رهن و ودیعه', 'Security Deposit', 'deposit_lease', 100
)
ON CONFLICT (org_id, slug) DO UPDATE
SET nature = expenses.expense_categories.nature
RETURNING id;

-- name: InsertGuaranteeTransitionEvent :exec
INSERT INTO expenses.cheque_events (
  org_id, cheque_id, kind, occurred_at, actor_subject, from_status, to_status,
  party_id, money_account_id, amount_minor_units, note
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: CountGuarantees :one
SELECT count(*)
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id)::uuid
  AND ch.purpose = 'guarantee'
  AND (sqlc.narg(party_id)::uuid IS NULL
       OR (ch.direction = 'issued' AND ch.payee_party_id = sqlc.narg(party_id)::uuid)
       OR (ch.direction = 'received' AND ch.drawer_party_id = sqlc.narg(party_id)::uuid))
  AND (sqlc.narg(reason)::text IS NULL OR ch.guarantee_reason = sqlc.narg(reason)::text)
  AND (sqlc.narg(status)::text IS NULL OR ch.status = sqlc.narg(status)::text)
  AND (sqlc.narg(direction)::text IS NULL OR ch.direction = sqlc.narg(direction)::text)
  AND (sqlc.narg(overdue)::boolean IS NULL
       OR sqlc.narg(overdue)::boolean = (ch.status = 'held' AND ch.expected_return_on < (now() AT TIME ZONE 'Asia/Tehran')::date))
  AND (sqlc.narg(site_id)::uuid IS NULL OR COALESCE(ch.site_id, ma.site_id) = sqlc.narg(site_id)::uuid)
  AND (NOT sqlc.arg(restrict_sites)::boolean
       OR COALESCE(ch.site_id, ma.site_id) = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]));

-- name: ListGuarantees :many
SELECT
  ch.id::text AS id,
  ch.direction,
  ch.purpose,
  ch.guarantee_reason,
  COALESCE(ch.expected_return_on::text, '')::text AS expected_return_on,
  ch.sayad_id,
  ch.serial,
  ch.bank_code,
  ch.branch,
  ch.cheque_book_id,
  ch.money_account_id,
  COALESCE(COALESCE(NULLIF(btrim(ma.label), ''), CASE WHEN NULLIF(btrim(ma.holder_name), '') IS NOT NULL AND NULLIF(btrim(ma.bank_name), '') IS NOT NULL THEN ma.holder_name || ' — ' || ma.bank_name END), '')::text AS money_account_label,
  COALESCE(ch.site_id, ma.site_id) AS site_id,
  ch.drawer_party_id,
  ch.payee_party_id,
  ch.amount_minor_units,
  ch.currency,
  ch.issue_date::text AS issue_date,
  ch.due_date::text AS due_date,
  ch.status,
  ch.status_at,
  COALESCE((
    SELECT e.id::text
    FROM expenses.expenses e
    WHERE e.org_id = ch.org_id
      AND e.source_module = 'finance'
      AND e.source_type = 'guarantee'
      AND e.source_id = ch.id
      AND e.record_status = 'posted'
    ORDER BY e.created_at DESC, e.id DESC
    LIMIT 1
  ), '')::text AS enforced_entry_id,
  ch.note,
  ch.extras,
  ch.version,
  ch.created_by_subject,
  ch.created_at,
  ch.updated_at
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id)::uuid
  AND ch.purpose = 'guarantee'
  AND (sqlc.narg(party_id)::uuid IS NULL
       OR (ch.direction = 'issued' AND ch.payee_party_id = sqlc.narg(party_id)::uuid)
       OR (ch.direction = 'received' AND ch.drawer_party_id = sqlc.narg(party_id)::uuid))
  AND (sqlc.narg(reason)::text IS NULL OR ch.guarantee_reason = sqlc.narg(reason)::text)
  AND (sqlc.narg(status)::text IS NULL OR ch.status = sqlc.narg(status)::text)
  AND (sqlc.narg(direction)::text IS NULL OR ch.direction = sqlc.narg(direction)::text)
  AND (sqlc.narg(overdue)::boolean IS NULL
       OR sqlc.narg(overdue)::boolean = (ch.status = 'held' AND ch.expected_return_on < (now() AT TIME ZONE 'Asia/Tehran')::date))
  AND (sqlc.narg(site_id)::uuid IS NULL OR COALESCE(ch.site_id, ma.site_id) = sqlc.narg(site_id)::uuid)
  AND (NOT sqlc.arg(restrict_sites)::boolean
       OR COALESCE(ch.site_id, ma.site_id) = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]))
ORDER BY ch.expected_return_on ASC, ch.created_at ASC, ch.id ASC
-- A NULL page_size (no pagination) makes LIMIT return every row.
LIMIT sqlc.narg(page_size)::int OFFSET sqlc.arg(page_offset)::int;
