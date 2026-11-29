package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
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
			roles[index].Permissions = append(roles[index].Permissions, CanonicalPermission(authorization.Permission(row.Permission)))
		}
	}
	for i := range roles {
		roles[i].Permissions = CanonicalPermissions(roles[i].Permissions)
	}
	return roles, nil
}

// CreateRoleDefinition inserts one custom role and its permissions in one
// transaction. A duplicate key in the organization returns ErrRoleExists. The
// role and its audit row commit together.
func (s *PostgresAccessStore) CreateRoleDefinition(ctx context.Context, role RoleDefinition, actor string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockIAMTx(ctx, tx, org); err != nil {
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
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: actor,
		Action:       AuditActionRoleCreated,
		TargetType:   "role",
		TargetID:     role.Key,
		After:        role,
	}); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateRoleDefinition replaces the name and permission set of a custom role.
// System roles and roles from another organization are not visible here. The
// before snapshot is read inside the transaction so the audit pair is exact.
func (s *PostgresAccessStore) UpdateRoleDefinition(ctx context.Context, key, name string, permissions []authorization.Permission, actor string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockIAMTx(ctx, tx, org); err != nil {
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
	before, err := roleDefinitionTx(ctx, tx, org, key)
	if err != nil {
		return err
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
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: actor,
		Action:       AuditActionRoleUpdated,
		TargetType:   "role",
		TargetID:     key,
		Before:       before,
		After:        RoleDefinition{Key: key, Name: name, Permissions: permissions},
	}); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteRoleDefinition removes an unassigned custom role. A system role or a
// role still held by an assignment is refused, and neither case writes an
// audit row.
func (s *PostgresAccessStore) DeleteRoleDefinition(ctx context.Context, key, actor string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockIAMTx(ctx, tx, org); err != nil {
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
	before, err := roleDefinitionTx(ctx, tx, org, key)
	if err != nil {
		return err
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
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: actor,
		Action:       AuditActionRoleDeleted,
		TargetType:   "role",
		TargetID:     key,
		Before:       before,
	}); err != nil {
		return err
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

// GetRoleAssignmentEntry reads one grant of the caller's organization. The
// query filters by the organization in ctx, so another organization's id is
// reported as not found.
func (s *PostgresAccessStore) GetRoleAssignmentEntry(ctx context.Context, id uuid.UUID) (AssignmentEntry, error) {
	row, err := s.queries.GetAuthorizationRoleAssignment(ctx, sqlcgen.GetAuthorizationRoleAssignmentParams{OrgID: orgID(ctx), ID: id})
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return AssignmentEntry{}, ErrAssignmentNotFound
	case err != nil:
		return AssignmentEntry{}, err
	}
	return AssignmentEntry{
		ID: row.ID, Subject: row.Subject, Role: row.RoleKey,
		ScopeType: row.ScopeType, ScopeID: row.ScopeID,
	}, nil
}

// CreateRoleAssignmentEntry adds one scoped grant. An existing identical grant
// keeps its id, so the endpoint is idempotent.
func (s *PostgresAccessStore) CreateRoleAssignmentEntry(ctx context.Context, input CreateRoleAssignmentInput) (AssignmentEntry, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return AssignmentEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockIAMTx(ctx, tx, org); err != nil {
		return AssignmentEntry{}, err
	}
	queries := sqlcgen.New(tx)
	if _, err := queries.GetAuthorizationRole(ctx, sqlcgen.GetAuthorizationRoleParams{OrgID: org, Key: input.Role}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AssignmentEntry{}, ErrRoleNotFound
		}
		return AssignmentEntry{}, err
	}
	if err := s.admitNewSeatTx(ctx, tx, org, input.Subject); err != nil {
		return AssignmentEntry{}, err
	}

	id, err := queries.InsertAuthorizationRoleAssignment(ctx, sqlcgen.InsertAuthorizationRoleAssignmentParams{
		OrgID: org, Subject: input.Subject, RoleKey: input.Role,
		ScopeType: input.ScopeType, ScopeID: input.ScopeID,
	})
	if err != nil {
		return AssignmentEntry{}, err
	}
	entry := AssignmentEntry{
		ID: id, Subject: input.Subject, Role: input.Role,
		ScopeType: input.ScopeType, ScopeID: input.ScopeID,
	}
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: input.ActorSubject,
		Action:       AuditActionAssignmentGranted,
		TargetType:   "assignment",
		TargetID:     id.String(),
		After:        entry,
	}); err != nil {
		return AssignmentEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return AssignmentEntry{}, err
	}
	return entry, nil
}

// DeleteRoleAssignmentEntry revokes one grant. Removing the last org-wide owner
// grant returns ErrLastOwner and removing the last org-wide admin or developer
// grant returns ErrLastAdmin, both inside the same transaction, so a refused
// revoke writes no audit row.
func (s *PostgresAccessStore) DeleteRoleAssignmentEntry(ctx context.Context, id uuid.UUID, actor string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockIAMTx(ctx, tx, org); err != nil {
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
	if isOrgWideOwnerGrant(assignment.RoleKey, assignment.ScopeType, assignment.ScopeID) {
		if err := ensureLastOwnerRemainsTx(ctx, tx, org, assignment.Subject); err != nil {
			return err
		}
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
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: actor,
		Action:       AuditActionAssignmentRevoked,
		TargetType:   "assignment",
		TargetID:     id.String(),
		Before: AssignmentEntry{
			ID: assignment.ID, Subject: assignment.Subject, Role: assignment.RoleKey,
			ScopeType: assignment.ScopeType, ScopeID: assignment.ScopeID,
		},
	}); err != nil {
		return err
	}
	return tx.Commit()
}

// ListAuditEntries returns one page of the organization's audit log, newest
// first, with the total matching the action and subject filters.
func (s *PostgresAccessStore) ListAuditEntries(ctx context.Context, query AuditQuery) ([]IAMAuditEntry, int, error) {
	if query.PageSize <= 0 {
		query.PageSize = 50
	}
	org := orgID(ctx)
	filters := []string{"org_id = $1"}
	args := []any{org}
	if query.Action != "" {
		args = append(args, query.Action)
		filters = append(filters, fmt.Sprintf("action = $%d", len(args)))
	}
	if query.Subject != "" {
		args = append(args, query.Subject)
		index := len(args)
		filters = append(filters, fmt.Sprintf("(actor_subject = $%d OR target_id = $%d OR before->>'subject' = $%d OR after->>'subject' = $%d)", index, index, index, index))
	}
	where := strings.Join(filters, " AND ")

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity.iam_audit WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if query.Cursor != nil {
		args = append(args, query.Cursor.CreatedAt, query.Cursor.ID)
		filters = append(filters, fmt.Sprintf("(created_at, id) < ($%d, $%d)", len(args)-1, len(args)))
		where = strings.Join(filters, " AND ")
	}
	// Fetch one extra row to know whether another page exists.
	args = append(args, query.PageSize+1)
	limitParam := len(args)
	listQuery := `SELECT id, actor_subject, action, target_type, target_id, before, after, created_at
		FROM identity.iam_audit WHERE ` + where + `
		ORDER BY created_at DESC, id DESC LIMIT $` + fmt.Sprint(limitParam)
	if query.Cursor == nil && query.Offset > 0 {
		args = append(args, query.Offset)
		listQuery += ` OFFSET $` + fmt.Sprint(len(args))
	}

	rows, err := s.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	entries := make([]IAMAuditEntry, 0, query.PageSize)
	for rows.Next() {
		var entry IAMAuditEntry
		var before, after []byte
		if err := rows.Scan(&entry.ID, &entry.ActorSubject, &entry.Action, &entry.TargetType, &entry.TargetID, &before, &after, &entry.CreatedAt); err != nil {
			return nil, 0, err
		}
		if before != nil {
			entry.Before = json.RawMessage(before)
		}
		if after != nil {
			entry.After = json.RawMessage(after)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return entries, total, nil
}

func isOrgWideAdminGrant(role, scopeType, scopeID string) bool {
	return (role == string(RoleAdmin) || role == string(RoleDeveloper)) && scopeType == "" && scopeID == ""
}

// roleDefinitionTx reads a role and its permission set inside the caller's
// transaction so an update or delete records the exact before state.
func roleDefinitionTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, key string) (RoleDefinition, error) {
	var role RoleDefinition
	if err := tx.QueryRowContext(ctx, `SELECT key, name, system FROM identity.roles WHERE org_id=$1 AND key=$2`, org, key).
		Scan(&role.Key, &role.Name, &role.System); err != nil {
		return RoleDefinition{}, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT permission FROM identity.role_permissions WHERE org_id=$1 AND role_key=$2 ORDER BY permission`, org, key)
	if err != nil {
		return RoleDefinition{}, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var permission string
		if err := rows.Scan(&permission); err != nil {
			return RoleDefinition{}, err
		}
		role.Permissions = append(role.Permissions, CanonicalPermission(authorization.Permission(permission)))
	}
	if err := rows.Err(); err != nil {
		return RoleDefinition{}, err
	}
	role.Permissions = CanonicalPermissions(role.Permissions)
	return role, nil
}

// assignmentsForSubjectTx reads one subject's scoped grants inside the
// caller's transaction for a before/after audit snapshot.
func assignmentsForSubjectTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, subject string) ([]AssignmentEntry, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, subject, role_key, scope_type, scope_id
		FROM identity.role_assignments
		WHERE org_id=$1 AND subject=$2
		ORDER BY role_key, scope_type, scope_id`, org, subject)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	entries := make([]AssignmentEntry, 0)
	for rows.Next() {
		var entry AssignmentEntry
		if err := rows.Scan(&entry.ID, &entry.Subject, &entry.Role, &entry.ScopeType, &entry.ScopeID); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}
