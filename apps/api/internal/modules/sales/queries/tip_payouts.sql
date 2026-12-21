-- name: LockTipPool :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(lock_key)::text, 0));

-- name: TipLedgerTotalsBySite :many
SELECT dct.split_mode, dct.person_party_id, SUM(dct.amount_minor)::bigint AS amount_minor
FROM sales.day_close_tips dct
JOIN sales.day_closes dc ON dc.org_id = dct.org_id AND dc.id = dct.day_close_id
WHERE dct.org_id = $1
  AND dc.site_id = $2
  AND dc.status = 'closed'
GROUP BY dct.split_mode, dct.person_party_id;

-- name: TipPayoutTotalsBySite :many
SELECT p.pool, l.recipient_party_id, SUM(l.amount_minor)::bigint AS amount_minor
FROM sales.tip_payout_lines l
JOIN sales.tip_payouts p ON p.org_id = l.org_id AND p.id = l.payout_id
WHERE l.org_id = $1
  AND p.site_id = $2
GROUP BY p.pool, l.recipient_party_id;

-- name: GetTipPayoutByIdempotencyKey :one
SELECT id, org_id, site_id, pool, person_party_id, kind, split_mode, period, total_minor, idempotency_key, actor_subject, created_at
FROM sales.tip_payouts
WHERE org_id = $1 AND idempotency_key = $2;

-- name: InsertTipPayout :one
INSERT INTO sales.tip_payouts (id, org_id, site_id, pool, person_party_id, kind, split_mode, period, total_minor, idempotency_key, actor_subject)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id, org_id, site_id, pool, person_party_id, kind, split_mode, period, total_minor, idempotency_key, actor_subject, created_at;

-- name: InsertTipPayoutLine :exec
INSERT INTO sales.tip_payout_lines (id, org_id, payout_id, recipient_party_id, minutes, amount_minor, position)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListTipPayouts :many
SELECT id, org_id, site_id, pool, person_party_id, kind, split_mode, period, total_minor, idempotency_key, actor_subject, created_at
FROM sales.tip_payouts
WHERE org_id = sqlc.arg(org_id)
  AND (sqlc.narg(site_id)::uuid IS NULL OR site_id = sqlc.narg(site_id)::uuid)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit)::int;

-- name: ListTipPayoutLines :many
SELECT id, org_id, payout_id, recipient_party_id, minutes, amount_minor, position, created_at
FROM sales.tip_payout_lines
WHERE org_id = $1 AND payout_id = $2
ORDER BY position ASC, id ASC;
