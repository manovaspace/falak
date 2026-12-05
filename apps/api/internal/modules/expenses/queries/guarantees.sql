-- Static guarantee create, read and transition helpers used by store_guarantees.go.
-- Every query is scoped by org_id. The list and count queries stay dynamic in Go.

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
SELECT direction, status, money_account_id, drawer_party_id, payee_party_id, amount_minor_units, version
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

-- name: InsertGuaranteeTransitionEvent :exec
INSERT INTO expenses.cheque_events (
  org_id, cheque_id, kind, occurred_at, actor_subject, from_status, to_status,
  party_id, money_account_id, amount_minor_units, note
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);
