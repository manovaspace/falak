-- name: DeleteRoleAssignmentsForSubject :execrows
DELETE FROM identity.role_assignments WHERE org_id = $1 AND subject = $2;

-- name: DeleteLegacyRoleAssignmentsForSubject :execrows
DELETE FROM identity.fryto_user_roles WHERE org_id = $1 AND subject_id = $2;
