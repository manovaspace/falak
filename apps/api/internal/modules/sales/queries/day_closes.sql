-- name: ListPaymentMethodAccounts :many
SELECT id, org_id, site_id, payment_method, channel_id, money_account_id, created_at, updated_at
FROM sales.payment_method_accounts
WHERE org_id = $1 AND site_id = $2
ORDER BY payment_method ASC, channel_id ASC NULLS FIRST, id ASC;

-- name: DeleteSitePaymentMethodAccounts :exec
DELETE FROM sales.payment_method_accounts
WHERE org_id = $1 AND site_id = $2;

-- name: InsertPaymentMethodAccount :one
INSERT INTO sales.payment_method_accounts (id, org_id, site_id, payment_method, channel_id, money_account_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, org_id, site_id, payment_method, channel_id, money_account_id, created_at, updated_at;

-- name: ChannelNamesByIDs :many
SELECT id, name
FROM sales.channels
WHERE org_id = $1
  AND id = ANY(string_to_array(NULLIF(sqlc.arg(ids_csv)::text, ''), ',')::uuid[]);

-- name: CountDayCloses :one
SELECT COUNT(*)::bigint
FROM sales.day_closes
WHERE org_id = $1
  AND (sqlc.narg(site_id)::uuid IS NULL OR site_id = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(from_date)::date IS NULL OR business_date >= sqlc.narg(from_date)::date)
  AND (sqlc.narg(to_date)::date IS NULL OR business_date <= sqlc.narg(to_date)::date)
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]));

-- name: ListDayCloses :many
SELECT id, org_id, site_id, business_date, status, version, notes, closed_at, closed_by_subject, reopened_at, reopened_by_subject, reopen_reason, created_by_subject, created_at, updated_at
FROM sales.day_closes
WHERE org_id = $1
  AND (sqlc.narg(site_id)::uuid IS NULL OR site_id = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(from_date)::date IS NULL OR business_date >= sqlc.narg(from_date)::date)
  AND (sqlc.narg(to_date)::date IS NULL OR business_date <= sqlc.narg(to_date)::date)
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]))
ORDER BY business_date DESC, created_at DESC, id DESC
LIMIT $2 OFFSET $3;

-- name: GetDayClose :one
SELECT id, org_id, site_id, business_date, status, version, notes, closed_at, closed_by_subject, reopened_at, reopened_by_subject, reopen_reason, created_by_subject, created_at, updated_at
FROM sales.day_closes
WHERE org_id = $1 AND id = $2;

-- name: InsertDayClose :one
INSERT INTO sales.day_closes (id, org_id, site_id, business_date, status, version, notes, created_by_subject)
VALUES ($1, $2, $3, $4, 'open', 1, $5, $6)
RETURNING id, org_id, site_id, business_date, status, version, notes, closed_at, closed_by_subject, reopened_at, reopened_by_subject, reopen_reason, created_by_subject, created_at, updated_at;

-- name: ListDayCloseLines :many
SELECT id, org_id, day_close_id, channel_id, payment_method, amount_minor, order_count, position, created_at
FROM sales.day_close_lines
WHERE org_id = $1 AND day_close_id = $2
ORDER BY position ASC, id ASC;

-- name: ListDayCloseLinesByIDs :many
SELECT id, org_id, day_close_id, channel_id, payment_method, amount_minor, order_count, position, created_at
FROM sales.day_close_lines
WHERE org_id = $1
  AND day_close_id = ANY(string_to_array(NULLIF(sqlc.arg(day_close_ids_csv)::text, ''), ',')::uuid[])
ORDER BY day_close_id ASC, position ASC, id ASC;

-- name: DeleteDayCloseLines :exec
DELETE FROM sales.day_close_lines
WHERE org_id = $1 AND day_close_id = $2;

-- name: InsertDayCloseLine :one
INSERT INTO sales.day_close_lines (id, org_id, day_close_id, channel_id, payment_method, amount_minor, order_count, position)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, org_id, day_close_id, channel_id, payment_method, amount_minor, order_count, position, created_at;

-- name: ListDayCloseRevisions :many
SELECT id, org_id, day_close_id, revision, parent_revision, restored_from, action, actor_subject, created_at, snapshot, changes, COALESCE(details::text, '')::text AS details
FROM sales.day_close_revisions
WHERE org_id = $1 AND day_close_id = $2
ORDER BY revision ASC;
