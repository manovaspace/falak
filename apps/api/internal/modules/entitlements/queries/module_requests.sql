-- name: ListOpenModuleRequests :many
SELECT id, module, created_at
FROM entitlements.module_requests
WHERE org_id = $1 AND status = 'open'
ORDER BY module;

-- name: InsertModuleRequest :one
-- A second open request for the same module inserts nothing and returns no row;
-- the store maps that to ErrRequestExists. The partial unique index from
-- migration 00040 is the arbiter.
INSERT INTO entitlements.module_requests (org_id, module, requested_by, note)
VALUES ($1, $2, $3, $4)
ON CONFLICT (org_id, module) WHERE status = 'open' DO NOTHING
RETURNING id, org_id, module, requested_by, note, status, resolved_by, resolution_note, created_at, resolved_at;

-- name: CancelModuleRequest :one
UPDATE entitlements.module_requests
SET status = 'cancelled', resolved_by = $4, resolved_at = now()
WHERE id = $1 AND org_id = $2 AND module = $3 AND status = 'open'
RETURNING id, org_id, module, requested_by, note, status, resolved_by, resolution_note, created_at, resolved_at;

-- name: ResolveModuleRequest :one
UPDATE entitlements.module_requests
SET status = $3, resolved_by = $4, resolution_note = $5, resolved_at = now()
WHERE id = $1 AND org_id = $2 AND status = 'open'
RETURNING id, org_id, module, requested_by, note, status, resolved_by, resolution_note, created_at, resolved_at;
