-- Static cheque reads, FOR UPDATE locks, existence checks and lookups used by
-- store_cheques.go. Every query is scoped by org_id. Dynamic list queries and
-- writes stay in store_cheques.go.

-- name: LockChequeBookForUpdate :one
SELECT status, money_account_id
FROM expenses.cheque_books
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: MoneyAccountIsActive :one
SELECT is_active
FROM expenses.accounts
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: MoneyAccountActiveSite :one
SELECT is_active, site_id
FROM expenses.accounts
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: MoneyAccountCurrencies :many
SELECT id, currency
FROM expenses.accounts
WHERE org_id = sqlc.arg(org_id)
  AND id = ANY(string_to_array(NULLIF(sqlc.arg(account_ids_csv)::text, ''), ',')::uuid[]);

-- name: LockReplacedChequeForUpdate :one
SELECT purpose, direction, status, money_account_id, amount_minor_units, version
FROM expenses.cheques
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: LockChequeForTransition :one
SELECT ch.purpose, ch.direction, ch.serial, ch.currency, ch.sayad_id, ch.money_account_id,
  COALESCE(ch.site_id, ma.site_id) AS site_id,
  ch.amount_minor_units, ch.status, ch.sayad_registered_at, ch.sayad_confirmed_at, ch.version
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id) AND ch.id = sqlc.arg(id)
FOR UPDATE OF ch;

-- name: LockChequeForReverseBounce :one
SELECT ch.purpose, ch.direction, ch.serial, ch.currency, ch.money_account_id,
  COALESCE(ch.site_id, ma.site_id) AS site_id,
  ch.amount_minor_units, ch.status, ch.version
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id) AND ch.id = sqlc.arg(id)
FOR UPDATE OF ch;

-- name: LockChequeForFollowUp :one
SELECT purpose, status, bounced_on, money_account_id, amount_minor_units,
  follow_up_note, follow_up_on, non_payment_certificate_attachment_id, version
FROM expenses.cheques
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: LockActivePaymentsForCheque :many
SELECT id, amount_minor_units::text AS amount_minor_units, money_account_id, paid_at
FROM expenses.payments
WHERE org_id = sqlc.arg(org_id) AND cheque_id = sqlc.arg(cheque_id) AND voided_at IS NULL
FOR UPDATE;

-- name: ChequeExists :one
SELECT EXISTS(SELECT 1 FROM expenses.cheques WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id));

-- name: ChequeHasActiveReplacement :one
SELECT EXISTS(
  SELECT 1 FROM expenses.cheques
  WHERE org_id = sqlc.arg(org_id) AND replaces_cheque_id = sqlc.arg(replaces_cheque_id)
    AND status NOT IN ('cancelled', 'returned', 'bounced')
);

-- name: ChequeAttachmentExists :one
SELECT EXISTS(
  SELECT 1 FROM expenses.attachments
  WHERE org_id = sqlc.arg(org_id) AND owner_type = sqlc.arg(owner_type)
    AND owner_id = sqlc.arg(owner_id) AND id = sqlc.arg(id) AND removed_at IS NULL
);

-- name: ChequeFeeCategoryByID :one
SELECT id, nature, is_active
FROM expenses.expense_categories
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: DefaultChequeFeeCategoryID :one
SELECT id
FROM expenses.expense_categories
WHERE org_id = sqlc.arg(org_id)
  AND nature = 'operating'
  AND is_active = true
  AND (btrim(name_fa) = 'کارمزد بانک' OR standard_category_code = 'bank_platform_fees')
ORDER BY CASE WHEN btrim(name_fa) = 'کارمزد بانک' THEN 0 ELSE 1 END,
         sort_order ASC,
         id ASC
LIMIT 1;

-- name: ListChequeEventRows :many
SELECT id, cheque_id, kind, occurred_at, actor_subject,
       from_status, to_status, party_id, money_account_id,
       amount_minor_units, note, created_at
FROM expenses.cheque_events
WHERE org_id = sqlc.arg(org_id) AND cheque_id = sqlc.arg(cheque_id)
ORDER BY occurred_at ASC, seq ASC;
