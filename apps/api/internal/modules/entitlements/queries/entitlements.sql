-- name: GetModuleEntitlement :one
SELECT enabled, valid_until
FROM entitlements.org_modules
WHERE org_id = $1 AND module = $2;

-- name: ListModuleEntitlements :many
SELECT org_id, module, enabled, valid_until, updated_at
FROM entitlements.org_modules
ORDER BY org_id, module;

-- name: EnableModule :exec
INSERT INTO entitlements.org_modules (org_id, module, enabled, valid_until, updated_at)
VALUES ($1, $2, TRUE, NULL, now())
ON CONFLICT (org_id, module) DO UPDATE
SET enabled = TRUE, valid_until = NULL, updated_at = now();

-- name: DisableModule :exec
INSERT INTO entitlements.org_modules (org_id, module, enabled, updated_at)
VALUES ($1, $2, FALSE, now())
ON CONFLICT (org_id, module) DO UPDATE
SET enabled = FALSE, updated_at = now();

-- name: InsertModuleIfAbsent :exec
INSERT INTO entitlements.org_modules (org_id, module, enabled)
VALUES ($1, $2, TRUE)
ON CONFLICT (org_id, module) DO NOTHING;
