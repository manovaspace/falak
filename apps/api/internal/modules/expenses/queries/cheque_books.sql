-- Cheque-book create, list, detail and status-transition queries used by
-- store_cheque_books.go. Every query is scoped by org_id. List and count take
-- optional filters as nullable parameters; a NULL filter matches every row.

-- name: GetChequeBookMoneyAccountForCreate :one
SELECT is_active, currency, bank_code
FROM expenses.accounts
WHERE org_id = $1 AND id = $2;

-- name: LockChequeBookSerialScope :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(lock_key)::text, 0));

-- name: ChequeBookSerialOverlaps :one
SELECT EXISTS(
  SELECT 1 FROM expenses.cheque_books
  WHERE org_id = $1
    AND lower(btrim(bank_code)) = lower(btrim(sqlc.arg(bank_code)::text))
    AND lower(btrim(series)) = lower(btrim(sqlc.arg(series)::text))
    AND first_serial <= sqlc.arg(last_serial)::bigint
    AND (first_serial + leaf_count - 1) >= sqlc.arg(first_serial)::bigint
);

-- name: InsertChequeBook :exec
INSERT INTO expenses.cheque_books (
  id, org_id, money_account_id, bank_code, series, first_serial, leaf_count,
  received_on, status, status_at, note, created_by_subject
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(money_account_id), sqlc.arg(bank_code), sqlc.arg(series),
  sqlc.arg(first_serial), sqlc.arg(leaf_count),
  sqlc.arg(received_on)::date, sqlc.arg(status), sqlc.arg(status_at), sqlc.arg(note), sqlc.arg(created_by_subject)
);

-- name: InsertChequeBookLeaf :exec
INSERT INTO expenses.cheques (
  id, org_id, direction, purpose, sayad_id, serial, bank_code, branch,
  cheque_book_id, money_account_id, drawer_party_id, payee_party_id,
  amount_minor_units, currency, issue_date, due_date,
  status, status_at, replaces_cheque_id, note, extras, created_by_subject
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), 'issued', 'payment', NULL, sqlc.arg(serial), sqlc.arg(bank_code), sqlc.arg(branch),
  sqlc.arg(cheque_book_id), sqlc.arg(money_account_id), NULL, NULL,
  0, sqlc.arg(currency), sqlc.arg(issue_date)::date, sqlc.arg(issue_date)::date,
  'drafted', sqlc.arg(status_at), NULL, NULL, '{}'::jsonb, sqlc.arg(created_by_subject)
);

-- name: InsertChequeBookLeafCreatedEvent :exec
INSERT INTO expenses.cheque_events (
  org_id, cheque_id, kind, occurred_at, actor_subject, from_status, to_status,
  party_id, money_account_id, amount_minor_units, note
) VALUES ($1, $2, 'created', $3, $4, NULL, 'drafted', NULL, $5, NULL, NULL);

-- name: GetChequeBookDetail :one
SELECT
  cb.id::text AS id,
  cb.money_account_id::text AS money_account_id,
  CASE
    WHEN NULLIF(btrim(ma.label), '') IS NOT NULL THEN btrim(ma.label)
    WHEN NULLIF(btrim(ma.holder_name), '') IS NOT NULL AND NULLIF(btrim(ma.bank_name), '') IS NOT NULL THEN concat(ma.holder_name, ' — ', ma.bank_name)
  END AS money_account_label,
  ma.site_id,
  cb.bank_code,
  cb.series,
  cb.first_serial,
  (cb.first_serial + cb.leaf_count - 1)::bigint AS last_serial,
  cb.leaf_count,
  cb.received_on::text AS received_on,
  cb.status,
  cb.status_at,
  cb.note,
  cb.version,
  cb.created_by_subject,
  cb.created_at,
  cb.updated_at
FROM expenses.cheque_books cb
JOIN expenses.accounts ma ON ma.org_id = cb.org_id AND ma.id = cb.money_account_id
WHERE cb.org_id = $1 AND cb.id = $2;

-- name: LockChequeBookForTransition :one
SELECT status, version, note
FROM expenses.cheque_books
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: UpdateChequeBookStatus :exec
UPDATE expenses.cheque_books
SET status = $3,
    status_at = now(),
    note = $4,
    version = version + 1,
    updated_at = now()
WHERE org_id = $1 AND id = $2;

-- name: ListChequeBookLeaves :many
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
  CASE
    WHEN NULLIF(btrim(ma.label), '') IS NOT NULL THEN btrim(ma.label)
    WHEN NULLIF(btrim(ma.holder_name), '') IS NOT NULL AND NULLIF(btrim(ma.bank_name), '') IS NOT NULL THEN concat(ma.holder_name, ' — ', ma.bank_name)
  END AS money_account_label,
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
WHERE ch.org_id = sqlc.arg(org_id)::uuid AND ch.cheque_book_id = sqlc.arg(cheque_book_id)::uuid
ORDER BY length(ch.serial) ASC, ch.serial ASC, ch.created_at ASC, ch.id ASC;

-- name: CountChequeBooks :one
SELECT count(*)
FROM expenses.cheque_books cb
JOIN expenses.accounts ma ON ma.org_id = cb.org_id AND ma.id = cb.money_account_id
WHERE cb.org_id = sqlc.arg(org_id)::uuid
  AND (sqlc.narg(money_account_id)::uuid IS NULL OR cb.money_account_id = sqlc.narg(money_account_id)::uuid)
  AND (sqlc.narg(status)::text IS NULL OR cb.status = sqlc.narg(status)::text)
  AND (NOT sqlc.arg(restrict_sites)::boolean
       OR ma.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]));

-- name: ListChequeBooks :many
SELECT
  cb.id::text AS id,
  cb.money_account_id::text AS money_account_id,
  CASE
    WHEN NULLIF(btrim(ma.label), '') IS NOT NULL THEN btrim(ma.label)
    WHEN NULLIF(btrim(ma.holder_name), '') IS NOT NULL AND NULLIF(btrim(ma.bank_name), '') IS NOT NULL THEN concat(ma.holder_name, ' — ', ma.bank_name)
  END AS money_account_label,
  ma.site_id,
  cb.bank_code,
  cb.series,
  cb.first_serial,
  (cb.first_serial + cb.leaf_count - 1)::bigint AS last_serial,
  cb.leaf_count,
  cb.received_on::text AS received_on,
  cb.status,
  cb.status_at,
  cb.note,
  cb.version,
  cb.created_by_subject,
  cb.created_at,
  cb.updated_at
FROM expenses.cheque_books cb
JOIN expenses.accounts ma ON ma.org_id = cb.org_id AND ma.id = cb.money_account_id
WHERE cb.org_id = sqlc.arg(org_id)::uuid
  AND (sqlc.narg(money_account_id)::uuid IS NULL OR cb.money_account_id = sqlc.narg(money_account_id)::uuid)
  AND (sqlc.narg(status)::text IS NULL OR cb.status = sqlc.narg(status)::text)
  AND (NOT sqlc.arg(restrict_sites)::boolean
       OR ma.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]))
ORDER BY cb.received_on DESC, cb.created_at DESC, cb.id DESC
LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_offset)::int;
