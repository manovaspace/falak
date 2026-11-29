-- name: ListSites :many
SELECT id, org_id, name, type, active, created_at, updated_at
FROM structure.sites
WHERE org_id = $1
  AND ($2::boolean OR active)
ORDER BY created_at ASC, id ASC;

-- name: GetSite :one
SELECT id, org_id, name, type, active, created_at, updated_at
FROM structure.sites
WHERE id = $1 AND org_id = $2;

-- name: InsertSite :one
INSERT INTO structure.sites (id, org_id, name, type, active)
VALUES ($1, $2, $3, $4, TRUE)
RETURNING id, org_id, name, type, active, created_at, updated_at;

-- name: RenameSite :one
UPDATE structure.sites
SET name = $3, updated_at = now()
WHERE id = $1 AND org_id = $2
RETURNING id, org_id, name, type, active, created_at, updated_at;

-- name: SiteExists :one
SELECT EXISTS(
    SELECT 1 FROM structure.sites WHERE id = $1 AND org_id = $2
);
