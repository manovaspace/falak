-- name: ListAuthorizationRoles :many
SELECT r.key, COALESCE(p.permission, '') AS permission, r.system
FROM identity.roles r
LEFT JOIN identity.role_permissions p ON p.org_id = r.org_id AND p.role_key = r.key
WHERE r.org_id = $1
ORDER BY r.key, p.permission;

-- name: ListAuthorizationAssignments :many
SELECT role_key, scope_type, scope_id
FROM identity.role_assignments
WHERE org_id = $1 AND subject = $2
ORDER BY role_key, scope_type, scope_id;

-- name: ListAuthorizationOrgs :many
SELECT DISTINCT org_id
FROM (
  SELECT org_id FROM identity.fryto_access_subjects WHERE org_id IS NOT NULL
  UNION
  SELECT org_id FROM identity.fryto_user_roles WHERE org_id IS NOT NULL
) orgs
ORDER BY org_id;

-- name: UpsertAuthorizationRole :exec
INSERT INTO identity.roles (org_id, key, name, system)
VALUES ($1, $2, $3, $4)
ON CONFLICT (org_id, key) DO UPDATE
SET name = EXCLUDED.name, system = EXCLUDED.system, updated_at = now();

-- name: DeleteAuthorizationRolePermissions :exec
DELETE FROM identity.role_permissions WHERE org_id = $1 AND role_key = $2;

-- name: InsertAuthorizationRolePermission :exec
INSERT INTO identity.role_permissions (org_id, role_key, permission)
VALUES ($1, $2, $3)
ON CONFLICT (org_id, role_key, permission) DO NOTHING;
