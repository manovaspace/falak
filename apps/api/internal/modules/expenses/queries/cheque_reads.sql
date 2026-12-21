-- Static cheque reads, FOR UPDATE locks, existence checks and lookups used by
-- store_cheques.go. Every query is scoped by org_id. The filtered list and count
-- live in cheque_lists.sql; the calendar and reminder queries and writes stay in
-- store_cheques.go.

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

-- name: LockChequeForDraftEdit :one
SELECT ch.purpose, ch.direction, ch.status, ch.sayad_id, ch.branch,
  ch.money_account_id, COALESCE(ch.site_id, ma.site_id) AS site_id,
  ch.payee_party_id, ch.amount_minor_units, ch.issue_date, ch.due_date, ch.note, ch.version
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id) AND ch.id = sqlc.arg(id)
FOR UPDATE OF ch;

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

-- name: GetChequeByID :one
SELECT
  ch.id,
  ch.direction,
  ch.purpose,
  ch.sayad_id,
  ch.serial,
  ch.bank_code,
  ch.branch,
  ch.cheque_book_id,
  ch.money_account_id,
  COALESCE(NULLIF(btrim(ma.label),''), CASE WHEN NULLIF(btrim(ma.holder_name),'') IS NOT NULL AND NULLIF(btrim(ma.bank_name),'') IS NOT NULL THEN ma.holder_name||' — '||ma.bank_name END) AS money_account_label,
  COALESCE(ch.site_id, ma.site_id) AS site_id,
  ch.drawer_party_id,
  ch.payee_party_id,
  ch.amount_minor_units,
  ch.currency,
  ch.issue_date,
  ch.due_date,
  ch.sayad_registered_at,
  ch.sayad_confirmed_at,
  ch.status,
  ch.status_at,
  ch.replaces_cheque_id,
  ch.bounce_reason,
  ch.bounced_on,
  ch.non_payment_certificate_attachment_id,
  ch.follow_up_note,
  ch.follow_up_on,
  ch.bank_fee_entry_id,
  ch.discrepancy_id,
  ch.note,
  ch.extras,
  ch.version,
  ch.created_by_subject,
  ch.created_at,
  ch.updated_at
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id) AND ch.id = sqlc.arg(id);

-- name: ListPriorDeliveredIssuedChequesForCalendar :many
-- Calendar prior exposure: issued payment cheques delivered before the range,
-- in the requested currency. Optional account and site filters are applied only
-- when their flag is true; site restriction uses the same COALESCE site rule as
-- the cheque list (cheque site, falling back to the account site).
SELECT
  ch.direction,
  ch.purpose,
  ch.status,
  ch.due_date::text AS due_date,
  ch.amount_minor_units
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id)
  AND ch.purpose = 'payment'
  AND ch.direction = 'issued'
  AND ch.status = 'delivered'
  AND ch.due_date < sqlc.arg(due_before)::text::date
  AND UPPER(ch.currency) = sqlc.arg(currency)::text
  AND (NOT sqlc.arg(filter_money_account)::boolean OR ch.money_account_id = sqlc.arg(money_account_id)::uuid)
  AND (NOT sqlc.arg(filter_site)::boolean OR COALESCE(ch.site_id, ma.site_id) = sqlc.arg(site_id)::uuid)
  AND (
    NOT sqlc.arg(restrict_sites)::boolean
    OR COALESCE(ch.site_id, ma.site_id) = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[])
  );

-- name: ListChequesForCalendarRange :many
-- Calendar range: payment cheques due inside the requested window, excluding
-- cancelled, returned and transferred cheques. Optional account and site filters
-- are applied only when their flag is true; site restriction uses the cheque list
-- rule (cheque site, falling back to the account site). The columns and order
-- match ListPaymentCheques, so rows convert with chequeFromByIDRow.
SELECT
  ch.id,
  ch.direction,
  ch.purpose,
  ch.sayad_id,
  ch.serial,
  ch.bank_code,
  ch.branch,
  ch.cheque_book_id,
  ch.money_account_id,
  COALESCE(NULLIF(btrim(ma.label),''), CASE WHEN NULLIF(btrim(ma.holder_name),'') IS NOT NULL AND NULLIF(btrim(ma.bank_name),'') IS NOT NULL THEN ma.holder_name||' — '||ma.bank_name END) AS money_account_label,
  COALESCE(ch.site_id, ma.site_id) AS site_id,
  ch.drawer_party_id,
  ch.payee_party_id,
  ch.amount_minor_units,
  ch.currency,
  ch.issue_date,
  ch.due_date,
  ch.sayad_registered_at,
  ch.sayad_confirmed_at,
  ch.status,
  ch.status_at,
  ch.replaces_cheque_id,
  ch.bounce_reason,
  ch.bounced_on,
  ch.non_payment_certificate_attachment_id,
  ch.follow_up_note,
  ch.follow_up_on,
  ch.bank_fee_entry_id,
  ch.discrepancy_id,
  ch.note,
  ch.extras,
  ch.version,
  ch.created_by_subject,
  ch.created_at,
  ch.updated_at
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id)
  AND ch.purpose = 'payment'
  AND ch.status NOT IN ('cancelled', 'returned', 'transferred')
  AND ch.due_date >= sqlc.arg(due_from)::text::date
  AND ch.due_date <= sqlc.arg(due_to)::text::date
  AND (NOT sqlc.arg(filter_money_account)::boolean OR ch.money_account_id = sqlc.arg(money_account_id)::uuid)
  AND (NOT sqlc.arg(filter_site)::boolean OR COALESCE(ch.site_id, ma.site_id) = sqlc.arg(site_id)::uuid)
  AND (
    NOT sqlc.arg(restrict_sites)::boolean
    OR COALESCE(ch.site_id, ma.site_id) = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[])
  )
ORDER BY ch.due_date ASC, ch.created_at ASC, ch.id ASC;
