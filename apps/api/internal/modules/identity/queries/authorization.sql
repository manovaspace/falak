-- name: ListAuthorizationRoles :many
SELECT r.key, r.name, COALESCE(p.permission, '') AS permission, r.system
FROM identity.roles r
LEFT JOIN identity.role_permissions p ON p.org_id = r.org_id AND p.role_key = r.key
WHERE r.org_id = $1
ORDER BY r.key, p.permission;

-- name: ListAuthorizationAssignments :many
-- The scoped authorizer reads these. A suspended or removed membership, a
-- disabled account, or an expired assignment has no assignments for permission
-- checks; the rows stay in identity.role_assignments for administration reads.
SELECT ra.role_key, ra.scope_type, ra.scope_id, ra.expires_at, ra.max_amount_minor_units, ra.max_amount_source
FROM identity.role_assignments ra
WHERE ra.org_id = $1 AND ra.subject = $2
  AND (ra.expires_at IS NULL OR ra.expires_at > $3::timestamptz)
  AND NOT EXISTS (
    SELECT 1 FROM identity.membership_states ms
    WHERE ms.org_id = ra.org_id AND ms.subject = ra.subject AND ms.status <> 'active')
  AND NOT EXISTS (
    SELECT 1 FROM identity.account_states acct
    WHERE acct.subject = ra.subject AND acct.status = 'disabled')
ORDER BY ra.role_key, ra.scope_type, ra.scope_id;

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
SELECT id, subject, role_key, scope_type, scope_id, expires_at, max_amount_minor_units, max_amount_source
FROM identity.role_assignments
WHERE org_id = $1 AND subject = $2
ORDER BY role_key, scope_type, scope_id;

-- name: GetAuthorizationRoleAssignment :one
SELECT id, subject, role_key, scope_type, scope_id, expires_at, max_amount_minor_units, max_amount_source
FROM identity.role_assignments
WHERE org_id = $1 AND id = $2;

-- name: InsertAuthorizationRoleAssignment :one
INSERT INTO identity.role_assignments (org_id, subject, role_key, scope_type, scope_id, expires_at, max_amount_minor_units, max_amount_source)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (org_id, subject, role_key, scope_type, scope_id)
DO UPDATE SET
  role_key = EXCLUDED.role_key,
  expires_at = EXCLUDED.expires_at,
  max_amount_minor_units = EXCLUDED.max_amount_minor_units,
  max_amount_source = EXCLUDED.max_amount_source,
  expired_audited_at = CASE
    WHEN identity.role_assignments.expires_at IS DISTINCT FROM EXCLUDED.expires_at THEN NULL
    ELSE identity.role_assignments.expired_audited_at
  END
RETURNING id;

-- name: UpdateAuthorizationRoleAssignment :one
UPDATE identity.role_assignments
SET expires_at = $3,
    max_amount_minor_units = $4,
    max_amount_source = $5,
    expired_audited_at = CASE
      WHEN expires_at IS DISTINCT FROM $3 THEN NULL
      ELSE expired_audited_at
    END
WHERE org_id = $1 AND id = $2
RETURNING id, subject, role_key, scope_type, scope_id, expires_at, max_amount_minor_units, max_amount_source;

-- name: DeleteAuthorizationRoleAssignment :execrows
DELETE FROM identity.role_assignments
WHERE org_id = $1 AND id = $2;

-- name: CountOtherOrgWideAdmins :one
-- Counts only admins who can act: a suspended or removed membership, a
-- disabled account, or an expired assignment does not keep the organization
-- administered.
SELECT COUNT(*)
FROM identity.role_assignments ra
WHERE ra.org_id = $1
  AND ra.role_key IN ('owner', 'admin', 'developer')
  AND ra.scope_type = ''
  AND ra.scope_id = ''
  AND ra.id <> $2
  AND (ra.expires_at IS NULL OR ra.expires_at > now())
  AND NOT EXISTS (
    SELECT 1 FROM identity.membership_states ms
    WHERE ms.org_id = ra.org_id AND ms.subject = ra.subject AND ms.status <> 'active')
  AND NOT EXISTS (
    SELECT 1 FROM identity.account_states acct
    WHERE acct.subject = ra.subject AND acct.status = 'disabled');

-- name: ListActiveSubjectsByPermissionsAndScope :many
SELECT DISTINCT ra.subject
FROM identity.role_assignments ra
JOIN identity.role_permissions rp
  ON rp.org_id = ra.org_id AND rp.role_key = ra.role_key
WHERE ra.org_id = $1
  AND rp.permission = ANY(string_to_array(NULLIF(sqlc.arg(permissions_csv)::text, ''), ','))
  AND (
    (ra.scope_type = '' AND ra.scope_id = '')
    OR (sqlc.narg(site_id)::text IS NOT NULL AND ra.scope_type = 'site' AND ra.scope_id = sqlc.narg(site_id)::text)
  )
  AND (ra.expires_at IS NULL OR ra.expires_at > sqlc.arg(as_of)::timestamptz)
  AND NOT EXISTS (
    SELECT 1 FROM identity.membership_states ms
    WHERE ms.org_id = ra.org_id AND ms.subject = ra.subject AND ms.status <> 'active')
  AND NOT EXISTS (
    SELECT 1 FROM identity.account_states acct
    WHERE acct.subject = ra.subject AND acct.status = 'disabled')
ORDER BY ra.subject ASC;

-- name: ListActiveSubjectsByRoleAndScope :many
SELECT DISTINCT ra.subject
FROM identity.role_assignments ra
WHERE ra.org_id = $1
  AND ra.role_key = sqlc.arg(role_key)::text
  AND (
    (ra.scope_type = '' AND ra.scope_id = '')
    OR (sqlc.narg(site_id)::text IS NOT NULL AND ra.scope_type = 'site' AND ra.scope_id = sqlc.narg(site_id)::text)
  )
  AND (ra.expires_at IS NULL OR ra.expires_at > sqlc.arg(as_of)::timestamptz)
  AND NOT EXISTS (
    SELECT 1 FROM identity.membership_states ms
    WHERE ms.org_id = ra.org_id AND ms.subject = ra.subject AND ms.status <> 'active')
  AND NOT EXISTS (
    SELECT 1 FROM identity.account_states acct
    WHERE acct.subject = ra.subject AND acct.status = 'disabled')
ORDER BY ra.subject ASC;

-- name: IsSubjectActiveInOrg :one
SELECT (
  NOT EXISTS (
    SELECT 1 FROM identity.membership_states ms
    WHERE ms.org_id = $1 AND ms.subject = $2 AND ms.status <> 'active'
  )
  AND NOT EXISTS (
    SELECT 1 FROM identity.account_states acct
    WHERE acct.subject = $2 AND acct.status = 'disabled'
  )
)::boolean AS active;
