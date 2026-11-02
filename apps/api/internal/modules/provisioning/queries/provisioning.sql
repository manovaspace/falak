-- name: GetProvisioned :one
SELECT EXISTS(
  SELECT 1 FROM provisioning.orgs WHERE org_id = $1
);

-- name: InsertProvisionedOrg :exec
INSERT INTO provisioning.orgs (org_id, source)
VALUES ($1, $2)
ON CONFLICT (org_id) DO NOTHING;

-- name: ListProvisionedOrgs :many
SELECT org_id, provisioned_at, source
FROM provisioning.orgs
ORDER BY org_id;
