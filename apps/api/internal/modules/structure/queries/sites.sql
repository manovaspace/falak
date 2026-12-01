-- name: ListSites :many
SELECT id, org_id, name, type, active,
       COALESCE(to_char(business_day_cutoff, 'HH24:MI'), '')::text AS business_day_cutoff,
       created_at, updated_at
FROM structure.sites
WHERE org_id = $1
  AND ($2::boolean OR active)
ORDER BY created_at ASC, id ASC;

-- name: GetSite :one
SELECT id, org_id, name, type, active,
       COALESCE(to_char(business_day_cutoff, 'HH24:MI'), '')::text AS business_day_cutoff,
       created_at, updated_at
FROM structure.sites
WHERE id = $1 AND org_id = $2;

-- name: InsertSite :one
INSERT INTO structure.sites (id, org_id, name, type, active, business_day_cutoff)
VALUES ($1, $2, $3, $4, TRUE, sqlc.narg(business_day_cutoff)::text::time)
RETURNING id, org_id, name, type, active,
          COALESCE(to_char(business_day_cutoff, 'HH24:MI'), '')::text AS business_day_cutoff,
          created_at, updated_at;

-- name: RenameSite :one
UPDATE structure.sites
SET name = $3, updated_at = now()
WHERE id = $1 AND org_id = $2
RETURNING id, org_id, name, type, active,
          COALESCE(to_char(business_day_cutoff, 'HH24:MI'), '')::text AS business_day_cutoff,
          created_at, updated_at;

-- name: UpdateSite :one
UPDATE structure.sites
SET name = $3,
    business_day_cutoff = sqlc.narg(business_day_cutoff)::text::time,
    updated_at = now()
WHERE id = $1 AND org_id = $2
RETURNING id, org_id, name, type, active,
          COALESCE(to_char(business_day_cutoff, 'HH24:MI'), '')::text AS business_day_cutoff,
          created_at, updated_at;

-- name: SiteExists :one
SELECT EXISTS(
    SELECT 1 FROM structure.sites WHERE id = $1 AND org_id = $2
);

-- name: GetOrgSettings :one
SELECT org_id, to_char(business_day_cutoff, 'HH24:MI')::text AS business_day_cutoff, created_at, updated_at
FROM structure.org_settings
WHERE org_id = $1;

-- name: UpsertOrgSettings :one
INSERT INTO structure.org_settings (org_id, business_day_cutoff)
VALUES ($1, sqlc.arg(business_day_cutoff)::text::time)
ON CONFLICT (org_id) DO UPDATE
SET business_day_cutoff = EXCLUDED.business_day_cutoff,
    updated_at = now()
RETURNING org_id, to_char(business_day_cutoff, 'HH24:MI')::text AS business_day_cutoff, created_at, updated_at;
