package identity

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// ListRoleDefinitions returns every role visible in the caller's organization,
// including system roles and their permission sets.
func (s *PostgresAccessStore) ListRoleDefinitions(ctx context.Context) ([]RoleDefinition, error) {
	rows, err := s.queries.ListAuthorizationRoles(ctx, orgID(ctx))
	if err != nil {
		return nil, err
	}
	roles := make([]RoleDefinition, 0, len(rows))
	byKey := make(map[string]int, len(rows))
	for _, row := range rows {
		index, exists := byKey[row.Key]
		if !exists {
			index = len(roles)
			byKey[row.Key] = index
			roles = append(roles, RoleDefinition{Key: row.Key, Name: row.Name, System: row.System})
		}
		if row.Permission != "" {
			roles[index].Permissions = append(roles[index].Permissions, authorization.Permission(row.Permission))
		}
	}
	return roles, nil
}

// CreateRoleDefinition inserts one custom role and its permissions in one
// transaction. A duplicate key in the organization returns ErrRoleExists.
func (s *PostgresAccessStore) CreateRoleDefinition(ctx context.Context, role RoleDefinition) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(812441)`); err != nil {
		return err
	}
	queries := sqlcgen.New(tx)

	rows, err := queries.CreateAuthorizationRole(ctx, sqlcgen.CreateAuthorizationRoleParams{
		OrgID: org, Key: role.Key, Name: role.Name,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrRoleExists
	}
	for _, permission := range role.Permissions {
		if err := queries.InsertAuthorizationRolePermission(ctx, sqlcgen.InsertAuthorizationRolePermissionParams{
			OrgID: org, RoleKey: role.Key, Permission: string(permission),
		}); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// UpdateRoleDefinition replaces the name and permission set of a custom role.
// System roles and roles from another organization are not visible here.
func (s *PostgresAccessStore) UpdateRoleDefinition(ctx context.Context, key, name string, permissions []authorization.Permission) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(812441)`); err != nil {
		return err
	}
	queries := sqlcgen.New(tx)

	role, err := queries.GetAuthorizationRole(ctx, sqlcgen.GetAuthorizationRoleParams{OrgID: org, Key: key})
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrRoleNotFound
	case err != nil:
		return err
	case role.System:
		return ErrRoleSystem
	}
	rows, err := queries.UpdateAuthorizationRole(ctx, sqlcgen.UpdateAuthorizationRoleParams{OrgID: org, Key: key, Name: name})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrRoleNotFound
	}
	if err := queries.DeleteAuthorizationRolePermissions(ctx, sqlcgen.DeleteAuthorizationRolePermissionsParams{OrgID: org, RoleKey: key}); err != nil {
		return err
	}
	for _, permission := range permissions {
		if err := queries.InsertAuthorizationRolePermission(ctx, sqlcgen.InsertAuthorizationRolePermissionParams{
			OrgID: org, RoleKey: key, Permission: string(permission),
		}); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteRoleDefinition removes an unassigned custom role. A system role or a
// role still held by an assignment is refused.
func (s *PostgresAccessStore) DeleteRoleDefinition(ctx context.Context, key string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(812441)`); err != nil {
		return err
	}
	queries := sqlcgen.New(tx)

	role, err := queries.GetAuthorizationRole(ctx, sqlcgen.GetAuthorizationRoleParams{OrgID: org, Key: key})
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrRoleNotFound
	case err != nil:
		return err
	case role.System:
		return ErrRoleSystem
	}
	assignments, err := queries.CountAuthorizationRoleAssignments(ctx, sqlcgen.CountAuthorizationRoleAssignmentsParams{OrgID: org, RoleKey: key})
	if err != nil {
		return err
	}
	if assignments > 0 {
		return ErrRoleInUse
	}
	if err := queries.DeleteAuthorizationRolePermissions(ctx, sqlcgen.DeleteAuthorizationRolePermissionsParams{OrgID: org, RoleKey: key}); err != nil {
		return err
	}
	rows, err := queries.DeleteAuthorizationRole(ctx, sqlcgen.DeleteAuthorizationRoleParams{OrgID: org, Key: key})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrRoleNotFound
	}
	return tx.Commit()
}

// ListRoleAssignmentEntries returns every grant for one subject.
func (s *PostgresAccessStore) ListRoleAssignmentEntries(ctx context.Context, subject string) ([]AssignmentEntry, error) {
	rows, err := s.queries.ListAuthorizationRoleAssignmentsBySubject(ctx, sqlcgen.ListAuthorizationRoleAssignmentsBySubjectParams{
		OrgID: orgID(ctx), Subject: subject,
	})
	if err != nil {
		return nil, err
	}
	entries := make([]AssignmentEntry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, AssignmentEntry{
			ID: row.ID, Subject: row.Subject, Role: row.RoleKey,
			ScopeType: row.ScopeType, ScopeID: row.ScopeID,
		})
	}
	return entries, nil
}

// CreateRoleAssignmentEntry adds one scoped grant. An existing identical grant
// keeps its id, so the endpoint is idempotent. Legacy keeps the previous
// binary's table in sync for a system role.
func (s *PostgresAccessStore) CreateRoleAssignmentEntry(ctx context.Context, input CreateRoleAssignmentInput) (AssignmentEntry, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return AssignmentEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(812441)`); err != nil {
		return AssignmentEntry{}, err
	}
	queries := sqlcgen.New(tx)
	if _, err := queries.GetAuthorizationRole(ctx, sqlcgen.GetAuthorizationRoleParams{OrgID: org, Key: input.Role}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AssignmentEntry{}, ErrRoleNotFound
		}
		return AssignmentEntry{}, err
	}

	id, err := queries.InsertAuthorizationRoleAssignment(ctx, sqlcgen.InsertAuthorizationRoleAssignmentParams{
		OrgID: org, Subject: input.Subject, RoleKey: input.Role,
		ScopeType: input.ScopeType, ScopeID: input.ScopeID,
	})
	if err != nil {
		return AssignmentEntry{}, err
	}
	if input.Legacy {
		if err := queries.InsertLegacyUserRole(ctx, sqlcgen.InsertLegacyUserRoleParams{
			SubjectID: input.Subject, Role: input.Role, AssignedBy: input.ActorSubject, OrgID: orgArg(ctx),
		}); err != nil {
			return AssignmentEntry{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return AssignmentEntry{}, err
	}
	return AssignmentEntry{
		ID: id, Subject: input.Subject, Role: input.Role,
		ScopeType: input.ScopeType, ScopeID: input.ScopeID,
	}, nil
}

// DeleteRoleAssignmentEntry revokes one grant. Removing the last org-wide
// admin or developer grant returns ErrLastAdmin inside the same transaction.
func (s *PostgresAccessStore) DeleteRoleAssignmentEntry(ctx context.Context, id uuid.UUID) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(812441)`); err != nil {
		return err
	}
	queries := sqlcgen.New(tx)

	assignment, err := queries.GetAuthorizationRoleAssignment(ctx, sqlcgen.GetAuthorizationRoleAssignmentParams{OrgID: org, ID: id})
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrAssignmentNotFound
	case err != nil:
		return err
	}
	if isOrgWideAdminGrant(assignment.RoleKey, assignment.ScopeType, assignment.ScopeID) {
		others, err := queries.CountOtherOrgWideAdmins(ctx, sqlcgen.CountOtherOrgWideAdminsParams{OrgID: org, ID: id})
		if err != nil {
			return err
		}
		if others == 0 {
			return ErrLastAdmin
		}
	}
	rows, err := queries.DeleteAuthorizationRoleAssignment(ctx, sqlcgen.DeleteAuthorizationRoleAssignmentParams{OrgID: org, ID: id})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrAssignmentNotFound
	}
	remaining, err := queries.CountAuthorizationSubjectRoleAssignments(ctx, sqlcgen.CountAuthorizationSubjectRoleAssignmentsParams{
		OrgID: org, Subject: assignment.Subject, RoleKey: assignment.RoleKey,
	})
	if err != nil {
		return err
	}
	if remaining == 0 {
		if err := queries.DeleteLegacyUserRole(ctx, sqlcgen.DeleteLegacyUserRoleParams{
			OrgID: orgArg(ctx), SubjectID: assignment.Subject, Role: assignment.RoleKey,
		}); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func isOrgWideAdminGrant(role, scopeType, scopeID string) bool {
	return (role == string(RoleAdmin) || role == string(RoleDeveloper)) && scopeType == "" && scopeID == ""
}
