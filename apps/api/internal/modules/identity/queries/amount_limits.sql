-- name: ListRoleAmountLimits :many
SELECT role_key, max_amount_minor_units
FROM identity.role_amount_limits
WHERE org_id = $1
ORDER BY role_key;

-- name: UpsertRoleAmountLimit :exec
INSERT INTO identity.role_amount_limits (org_id, role_key, max_amount_minor_units, updated_by)
VALUES ($1, $2, $3, $4)
ON CONFLICT (org_id, role_key) DO UPDATE
SET max_amount_minor_units = EXCLUDED.max_amount_minor_units,
    updated_at = now(),
    updated_by = EXCLUDED.updated_by;

-- name: SeedRoleAmountLimit :exec
-- Provisioning seed: an existing organization default is never overwritten.
INSERT INTO identity.role_amount_limits (org_id, role_key, max_amount_minor_units, updated_by)
VALUES ($1, $2, $3, $4)
ON CONFLICT (org_id, role_key) DO NOTHING;
