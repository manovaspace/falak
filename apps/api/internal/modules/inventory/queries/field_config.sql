-- name: GetOrgFieldConfig :one
SELECT org_id,fields,created_at,updated_at FROM inventory.org_field_configs WHERE org_id=$1;

-- name: UpsertOrgFieldConfig :exec
INSERT INTO inventory.org_field_configs(org_id,fields,updated_at)
VALUES($1,$2,now())
ON CONFLICT(org_id) DO UPDATE SET fields=EXCLUDED.fields,updated_at=now();
