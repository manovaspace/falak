-- name: DeleteRoleAssignmentsForSubject :execrows
DELETE FROM identity.role_assignments WHERE org_id = $1 AND subject = $2;

