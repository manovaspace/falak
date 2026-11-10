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

-- name: SearchOrgs :many
SELECT org_id, provisioned_at, source, name, slug
FROM provisioning.orgs
WHERE ($1::text = '' OR name ILIKE '%' || $1 || '%' OR slug ILIKE '%' || $1 || '%')
ORDER BY provisioned_at DESC, org_id
LIMIT $2 OFFSET $3;

-- name: CountOrgs :one
SELECT count(*)
FROM provisioning.orgs
WHERE ($1::text = '' OR name ILIKE '%' || $1 || '%' OR slug ILIKE '%' || $1 || '%');
