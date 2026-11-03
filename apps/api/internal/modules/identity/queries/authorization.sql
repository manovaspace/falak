-- name: ListAuthorizationRoles :many
SELECT r.key, r.name, COALESCE(p.permission, '') AS permission, r.system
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

-- name: GetAuthorizationRole :one
SELECT key, name, system
FROM identity.roles
WHERE org_id = $1 AND key = $2;

-- name: CreateAuthorizationRole :execrows
INSERT INTO identity.roles (org_id, key, name, system)
VALUES ($1, $2, $3, false)
ON CONFLICT (org_id, key) DO NOTHING;

-- name: UpdateAuthorizationRole :execrows
UPDATE identity.roles
SET name = $3, updated_at = now()
WHERE org_id = $1 AND key = $2 AND system = false;

-- name: DeleteAuthorizationRole :execrows
DELETE FROM identity.roles
WHERE org_id = $1 AND key = $2 AND system = false;

-- name: CountAuthorizationRoleAssignments :one
SELECT COUNT(*)
FROM identity.role_assignments
WHERE org_id = $1 AND role_key = $2;

-- name: ListAuthorizationRoleAssignmentsBySubject :many
SELECT id, subject, role_key, scope_type, scope_id
FROM identity.role_assignments
WHERE org_id = $1 AND subject = $2
ORDER BY role_key, scope_type, scope_id;

-- name: GetAuthorizationRoleAssignment :one
SELECT id, subject, role_key, scope_type, scope_id
FROM identity.role_assignments
WHERE org_id = $1 AND id = $2;

-- name: InsertAuthorizationRoleAssignment :one
INSERT INTO identity.role_assignments (org_id, subject, role_key, scope_type, scope_id)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (org_id, subject, role_key, scope_type, scope_id)
DO UPDATE SET role_key = EXCLUDED.role_key
RETURNING id;

-- name: DeleteAuthorizationRoleAssignment :execrows
DELETE FROM identity.role_assignments
WHERE org_id = $1 AND id = $2;

-- name: CountOtherOrgWideAdmins :one
SELECT COUNT(*)
FROM identity.role_assignments
WHERE org_id = $1
  AND role_key IN ('admin', 'developer')
  AND scope_type = ''
  AND scope_id = ''
  AND id <> $2;

-- name: CountAuthorizationSubjectRoleAssignments :one
SELECT COUNT(*)
FROM identity.role_assignments
WHERE org_id = $1 AND subject = $2 AND role_key = $3;

-- name: InsertLegacyUserRole :exec
INSERT INTO identity.fryto_user_roles (subject_id, role, assigned_by, org_id)
VALUES ($1, $2, $3, $4)
ON CONFLICT (subject_id, role) DO NOTHING;

-- name: DeleteLegacyUserRole :exec
DELETE FROM identity.fryto_user_roles
WHERE org_id = $1 AND subject_id = $2 AND role = $3;
