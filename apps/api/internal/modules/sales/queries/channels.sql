-- name: ListChannels :many
SELECT id, org_id, kind, name, party_id, commission_basis_points, settlement_delay_days, is_active, created_at, updated_at
FROM sales.channels
WHERE org_id = $1
  AND ($2::boolean OR is_active)
ORDER BY created_at ASC, id ASC;

-- name: GetChannel :one
SELECT id, org_id, kind, name, party_id, commission_basis_points, settlement_delay_days, is_active, created_at, updated_at
FROM sales.channels
WHERE id = $1 AND org_id = $2;

-- name: InsertChannel :one
INSERT INTO sales.channels (id, org_id, kind, name, party_id, commission_basis_points, settlement_delay_days, is_active)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, org_id, kind, name, party_id, commission_basis_points, settlement_delay_days, is_active, created_at, updated_at;

-- name: UpdateChannel :one
UPDATE sales.channels
SET kind = $3,
    name = $4,
    party_id = $5,
    commission_basis_points = $6,
    settlement_delay_days = $7,
    is_active = $8,
    updated_at = now()
WHERE id = $1 AND org_id = $2
RETURNING id, org_id, kind, name, party_id, commission_basis_points, settlement_delay_days, is_active, created_at, updated_at;
