-- name: GetProvisioned :one
SELECT EXISTS(
  SELECT 1 FROM provisioning.orgs WHERE org_id = $1
);

-- name: InsertProvisionedOrg :exec
INSERT INTO provisioning.orgs (org_id, source, name, slug)
VALUES ($1, $2, $3, $4)
ON CONFLICT (org_id) DO UPDATE
SET name = CASE WHEN EXCLUDED.name <> '' THEN EXCLUDED.name ELSE provisioning.orgs.name END,
    slug = CASE WHEN EXCLUDED.slug <> '' THEN EXCLUDED.slug ELSE provisioning.orgs.slug END;

-- name: UpdateOrgMetadata :exec
UPDATE provisioning.orgs
SET name = $2, slug = $3
WHERE org_id = $1;

-- name: GetProvisionedOrg :one
SELECT org_id, provisioned_at, source, name, slug
FROM provisioning.orgs
WHERE org_id = $1;

-- name: ListProvisionedOrgs :many
SELECT org_id, provisioned_at, source, name, slug
FROM provisioning.orgs
ORDER BY org_id;

-- name: SearchOrgsFiltered :many
-- only_ids and except_ids are comma-separated organization ids, the same
-- convention plans.sql uses for module lists, so sqlc emits no array parameter
-- (an array needs github.com/lib/pq, which this module does not depend on).
-- NULL means no restriction. An empty string in only_ids matches no
-- organization; an empty string in except_ids removes none.
SELECT org_id, provisioned_at, source, name, slug
FROM provisioning.orgs
WHERE (sqlc.arg(search)::text = '' OR name ILIKE '%' || sqlc.arg(search)::text || '%' OR slug ILIKE '%' || sqlc.arg(search)::text || '%')
  AND (sqlc.narg(only_ids)::text IS NULL OR org_id = ANY(string_to_array(sqlc.narg(only_ids)::text, ',')::uuid[]))
  AND (sqlc.narg(except_ids)::text IS NULL OR NOT (org_id = ANY(string_to_array(sqlc.narg(except_ids)::text, ',')::uuid[])))
ORDER BY provisioned_at DESC, org_id
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountOrgsFiltered :one
SELECT count(*)
FROM provisioning.orgs
WHERE (sqlc.arg(search)::text = '' OR name ILIKE '%' || sqlc.arg(search)::text || '%' OR slug ILIKE '%' || sqlc.arg(search)::text || '%')
  AND (sqlc.narg(only_ids)::text IS NULL OR org_id = ANY(string_to_array(sqlc.narg(only_ids)::text, ',')::uuid[]))
  AND (sqlc.narg(except_ids)::text IS NULL OR NOT (org_id = ANY(string_to_array(sqlc.narg(except_ids)::text, ',')::uuid[])));

-- name: SetOrgStatus :execrows
-- Applies one organization status event. The row changes only when the event
-- is strictly newer than the stored status_at (NULL means never set).
UPDATE provisioning.orgs
SET status = sqlc.arg(status)::text, status_at = sqlc.arg(status_at)::timestamptz
WHERE org_id = sqlc.arg(org_id)::uuid
  AND (status_at IS NULL OR status_at < sqlc.arg(status_at)::timestamptz);
