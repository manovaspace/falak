-- name: GetOrgLimitOverrides :one
SELECT org_id, limit_seats, limit_active_items, limit_receipts_per_month, limit_storage_bytes, changed_by, reason, updated_at
FROM entitlements.org_limit_overrides
WHERE org_id = $1;

-- name: UpsertOrgLimitOverrides :one
INSERT INTO entitlements.org_limit_overrides (
  org_id, limit_seats, limit_active_items, limit_receipts_per_month, limit_storage_bytes, changed_by, reason, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, now())
ON CONFLICT (org_id) DO UPDATE
SET limit_seats = EXCLUDED.limit_seats,
    limit_active_items = EXCLUDED.limit_active_items,
    limit_receipts_per_month = EXCLUDED.limit_receipts_per_month,
    limit_storage_bytes = EXCLUDED.limit_storage_bytes,
    changed_by = EXCLUDED.changed_by,
    reason = EXCLUDED.reason,
    updated_at = now()
RETURNING org_id, limit_seats, limit_active_items, limit_receipts_per_month, limit_storage_bytes, changed_by, reason, updated_at;

-- name: DeleteOrgLimitOverrides :exec
DELETE FROM entitlements.org_limit_overrides
WHERE org_id = $1;
