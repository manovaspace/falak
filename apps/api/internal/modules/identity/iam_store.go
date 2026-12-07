package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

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
	if err := insertRoleDefinitionTx(ctx, tx, org, role, actor, role); err != nil {
		return err
	}
	return tx.Commit()
}

// CloneRoleDefinition creates a custom role from an existing role's permissions
// and records cloned_from in the role.created audit snapshot.
func (s *PostgresAccessStore) CloneRoleDefinition(ctx context.Context, sourceKey string, role RoleDefinition, actor string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockIAMTx(ctx, tx, org); err != nil {
		return err
	}
	if _, err := sqlcgen.New(tx).GetAuthorizationRole(ctx, sqlcgen.GetAuthorizationRoleParams{OrgID: org, Key: sourceKey}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRoleNotFound
		}
		return err
	}
	after := map[string]any{
		"key":         role.Key,
		"name":        role.Name,
		"system":      false,
		"permissions": role.Permissions,
		"cloned_from": sourceKey,
	}
	if err := insertRoleDefinitionTx(ctx, tx, org, role, actor, after); err != nil {
		return err
	}
	return tx.Commit()
}

func insertRoleDefinitionTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, role RoleDefinition, actor string, after any) error {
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
	return InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: actor,
		Action:       AuditActionRoleCreated,
		TargetType:   "role",
		TargetID:     role.Key,
		After:        after,
	})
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
	if err := deleteCustomRoleTx(ctx, tx, queries, org, key, actor, nil, ""); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteRoleDefinitionWithMove atomically moves every assignment on key to
// moveTo (deduplicating conflicts), deletes the custom role, and writes audit
// rows for every moved assignment and the deleted role.
func (s *PostgresAccessStore) DeleteRoleDefinitionWithMove(ctx context.Context, key, moveTo, actor string) error {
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
	targetRole, err := roleDefinitionTx(ctx, tx, org, moveTo)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrRoleNotFound
	case err != nil:
		return err
	}

	existing, err := assignmentsForRoleTx(ctx, tx, org, key)
	if err != nil {
		return err
	}
	for _, entry := range existing {
		if err := validateRoleScopeSupport([]RoleDefinition{targetRole}, moveTo, entry.ScopeType); err != nil {
			return err
		}
	}
	if len(existing) > 0 {
		if err := moveRoleAssignmentsTx(ctx, tx, org, key, moveTo, actor, existing); err != nil {
			return err
		}
	}
	after := map[string]any{"moved_to": moveTo, "moved_count": len(existing)}
	if err := deleteCustomRoleTx(ctx, tx, queries, org, key, actor, after, "moved to "+moveTo); err != nil {
		return err
	}
	return tx.Commit()
}

func deleteCustomRoleTx(ctx context.Context, tx *sql.Tx, queries *sqlcgen.Queries, org uuid.UUID, key, actor string, after any, reason string) error {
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
	return InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: actor,
		Action:       AuditActionRoleDeleted,
		TargetType:   "role",
		TargetID:     key,
		Before:       before,
		After:        after,
		Reason:       reason,
	})
}

func moveRoleAssignmentsTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, fromRole, toRole, actor string, existing []AssignmentEntry) error {
	rows, err := tx.QueryContext(ctx, `
		INSERT INTO identity.role_assignments (org_id, subject, role_key, scope_type, scope_id, expires_at, max_amount_minor_units, max_amount_source)
		SELECT org_id, subject, $3, scope_type, scope_id, expires_at, max_amount_minor_units, max_amount_source
		FROM identity.role_assignments
		WHERE org_id = $1 AND role_key = $2
		ON CONFLICT (org_id, subject, role_key, scope_type, scope_id) DO NOTHING
		RETURNING id, subject, role_key, scope_type, scope_id, expires_at, max_amount_minor_units, max_amount_source`, org, fromRole, toRole)
	if err != nil {
		return err
	}
	var granted []AssignmentEntry
	for rows.Next() {
		var entry AssignmentEntry
		var exp sql.NullTime
		var maxAmt sql.NullString
		if err := rows.Scan(&entry.ID, &entry.Subject, &entry.Role, &entry.ScopeType, &entry.ScopeID, &exp, &maxAmt, &entry.MaxAmountSource); err != nil {
			_ = rows.Close()
			return err
		}
		entry.ExpiresAt = ptrFromNullTime(exp)
		entry.MaxAmountMinorUnits = ptrFromNullInt64String(maxAmt)
		granted = append(granted, entry)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()

	if _, err := tx.ExecContext(ctx, `DELETE FROM identity.role_assignments WHERE org_id = $1 AND role_key = $2`, org, fromRole); err != nil {
		return err
	}
	for _, entry := range existing {
		if err := InsertAuditTx(ctx, tx, org, AuditEntry{
			ActorSubject: actor,
			Action:       AuditActionAssignmentRevoked,
			TargetType:   "assignment",
			TargetID:     entry.ID.String(),
			Before:       entry,
			Reason:       "moved to " + toRole,
		}); err != nil {
			return err
		}
	}
	for _, entry := range granted {
		if err := InsertAuditTx(ctx, tx, org, AuditEntry{
			ActorSubject: actor,
			Action:       AuditActionAssignmentGranted,
			TargetType:   "assignment",
			TargetID:     entry.ID.String(),
			After:        entry,
			Reason:       "moved from " + fromRole,
		}); err != nil {
			return err
		}
	}
	return nil
}

func assignmentsForRoleTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, roleKey string) ([]AssignmentEntry, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, subject, role_key, scope_type, scope_id, expires_at, max_amount_minor_units, max_amount_source
		FROM identity.role_assignments
		WHERE org_id = $1 AND role_key = $2
		ORDER BY subject, scope_type, scope_id`, org, roleKey)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var entries []AssignmentEntry
	for rows.Next() {
		var entry AssignmentEntry
		var exp sql.NullTime
		var maxAmt sql.NullString
		if err := rows.Scan(&entry.ID, &entry.Subject, &entry.Role, &entry.ScopeType, &entry.ScopeID, &exp, &maxAmt, &entry.MaxAmountSource); err != nil {
			return nil, err
		}
		entry.ExpiresAt = ptrFromNullTime(exp)
		entry.MaxAmountMinorUnits = ptrFromNullInt64String(maxAmt)
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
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
			ExpiresAt:           ptrFromNullTime(row.ExpiresAt),
			MaxAmountMinorUnits: ptrFromNullInt64String(row.MaxAmountMinorUnits),
			MaxAmountSource:     row.MaxAmountSource,
		})
	}
	defaults, err := s.AmountLimitDefaults(ctx, orgID(ctx))
	if err != nil {
		return nil, err
	}
	for i := range entries {
		entries[i].MaxAmountMinorUnits = entries[i].effectiveMaxAmount(defaults)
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
	defaults, err := s.AmountLimitDefaults(ctx, orgID(ctx))
	if err != nil {
		return AssignmentEntry{}, err
	}
	entry := AssignmentEntry{
		ID: row.ID, Subject: row.Subject, Role: row.RoleKey,
		ScopeType: row.ScopeType, ScopeID: row.ScopeID,
		ExpiresAt:           ptrFromNullTime(row.ExpiresAt),
		MaxAmountMinorUnits: ptrFromNullInt64String(row.MaxAmountMinorUnits),
		MaxAmountSource:     row.MaxAmountSource,
	}
	entry.MaxAmountMinorUnits = entry.effectiveMaxAmount(defaults)
	return entry, nil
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

	source, maxAmount, err := insertLimitTx(ctx, tx, org, input.Role, input.MaxAmountSource, input.MaxAmountSet, input.MaxAmountMinorUnits)
	if err != nil {
		return AssignmentEntry{}, err
	}
	var expiresAt *time.Time
	if input.ExpiresAt != nil {
		t := input.ExpiresAt.UTC()
		expiresAt = &t
	}

	id, err := queries.InsertAuthorizationRoleAssignment(ctx, sqlcgen.InsertAuthorizationRoleAssignmentParams{
		OrgID: org, Subject: input.Subject, RoleKey: input.Role,
		ScopeType: input.ScopeType, ScopeID: input.ScopeID,
		ExpiresAt:           nullTimeFromPtr(expiresAt),
		MaxAmountMinorUnits: nullStringFromInt64Ptr(maxAmount),
		MaxAmountSource:     source,
	})
	if err != nil {
		return AssignmentEntry{}, err
	}
	entry := AssignmentEntry{
		ID: id, Subject: input.Subject, Role: input.Role,
		ScopeType: input.ScopeType, ScopeID: input.ScopeID,
		ExpiresAt: expiresAt, MaxAmountMinorUnits: maxAmount, MaxAmountSource: source,
	}
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: input.ActorSubject,
		Action:       AuditActionAssignmentGranted,
		TargetType:   "assignment",
		TargetID:     id.String(),
		After:        entry,
		Reason:       input.Reason,
	}); err != nil {
		return AssignmentEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return AssignmentEntry{}, err
	}
	return entry, nil
}

// UpdateRoleAssignmentEntry updates expiry and/or amount limit on one existing
// assignment and writes an assignment.updated audit row in the same transaction.
func (s *PostgresAccessStore) UpdateRoleAssignmentEntry(ctx context.Context, input UpdateRoleAssignmentInput) (AssignmentEntry, error) {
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

	existing, err := queries.GetAuthorizationRoleAssignment(ctx, sqlcgen.GetAuthorizationRoleAssignmentParams{OrgID: org, ID: input.ID})
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return AssignmentEntry{}, ErrAssignmentNotFound
	case err != nil:
		return AssignmentEntry{}, err
	}
	defaults, err := defaultsTx(ctx, tx, org)
	if err != nil {
		return AssignmentEntry{}, err
	}
	before := AssignmentEntry{
		ID: existing.ID, Subject: existing.Subject, Role: existing.RoleKey,
		ScopeType: existing.ScopeType, ScopeID: existing.ScopeID,
		ExpiresAt:           ptrFromNullTime(existing.ExpiresAt),
		MaxAmountMinorUnits: ptrFromNullInt64String(existing.MaxAmountMinorUnits),
		MaxAmountSource:     existing.MaxAmountSource,
	}
	before.MaxAmountMinorUnits = before.effectiveMaxAmount(defaults)

	nextExpires := existing.ExpiresAt
	if input.SetExpiresAt {
		if input.ExpiresAt != nil {
			t := input.ExpiresAt.UTC()
			nextExpires = sql.NullTime{Time: t, Valid: true}
		} else {
			nextExpires = sql.NullTime{}
		}
	}
	nextSource := existing.MaxAmountSource
	if input.MaxAmountSource != "" {
		nextSource = input.MaxAmountSource
	}
	nextMax := existing.MaxAmountMinorUnits
	if nextSource == MaxAmountSourceOrgDefault {
		snapshot, err := snapshotInheritedLimitTx(ctx, tx, org, existing.RoleKey)
		if err != nil {
			return AssignmentEntry{}, err
		}
		nextMax = nullStringFromInt64Ptr(snapshot)
	} else if input.SetMaxAmount {
		nextMax = nullStringFromInt64Ptr(input.MaxAmountMinorUnits)
	}

	updated, err := queries.UpdateAuthorizationRoleAssignment(ctx, sqlcgen.UpdateAuthorizationRoleAssignmentParams{
		OrgID:               org,
		ID:                  input.ID,
		ExpiresAt:           nextExpires,
		MaxAmountMinorUnits: nextMax,
		MaxAmountSource:     nextSource,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AssignmentEntry{}, ErrAssignmentNotFound
		}
		return AssignmentEntry{}, err
	}
	after := AssignmentEntry{
		ID: updated.ID, Subject: updated.Subject, Role: updated.RoleKey,
		ScopeType: updated.ScopeType, ScopeID: updated.ScopeID,
		ExpiresAt:           ptrFromNullTime(updated.ExpiresAt),
		MaxAmountMinorUnits: ptrFromNullInt64String(updated.MaxAmountMinorUnits),
		MaxAmountSource:     updated.MaxAmountSource,
	}
	after.MaxAmountMinorUnits = after.effectiveMaxAmount(defaults)
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: input.ActorSubject,
		Action:       AuditActionAssignmentUpdated,
		TargetType:   "assignment",
		TargetID:     input.ID.String(),
		Before:       before,
		After:        after,
		Reason:       input.Reason,
	}); err != nil {
		return AssignmentEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return AssignmentEntry{}, err
	}
	return after, nil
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
			ExpiresAt:           ptrFromNullTime(assignment.ExpiresAt),
			MaxAmountMinorUnits: ptrFromNullInt64String(assignment.MaxAmountMinorUnits),
			MaxAmountSource:     assignment.MaxAmountSource,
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
	listQuery := `SELECT id, actor_subject, action, target_type, target_id, before, after, reason, created_at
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
		if err := rows.Scan(&entry.ID, &entry.ActorSubject, &entry.Action, &entry.TargetType, &entry.TargetID, &before, &after, &entry.Reason, &entry.CreatedAt); err != nil {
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
		SELECT id, subject, role_key, scope_type, scope_id, expires_at, max_amount_minor_units, max_amount_source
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
		var exp sql.NullTime
		var maxAmt sql.NullString
		if err := rows.Scan(&entry.ID, &entry.Subject, &entry.Role, &entry.ScopeType, &entry.ScopeID, &exp, &maxAmt, &entry.MaxAmountSource); err != nil {
			return nil, err
		}
		entry.ExpiresAt = ptrFromNullTime(exp)
		entry.MaxAmountMinorUnits = ptrFromNullInt64String(maxAmt)
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func defaultMaxAmountForRole(roleKey string) *int64 {
	if roleKey == string(RoleCashier) {
		v := DefaultCashierMaxAmountMinorUnits
		return &v
	}
	return nil
}

func nullTimeFromPtr(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t.UTC(), Valid: true}
}

func ptrFromNullTime(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time.UTC()
	return &t
}

func nullStringFromInt64Ptr(v *int64) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: strconv.FormatInt(*v, 10), Valid: true}
}

func ptrFromNullInt64String(ns sql.NullString) *int64 {
	if !ns.Valid {
		return nil
	}
	parsed, err := strconv.ParseInt(strings.TrimSpace(ns.String), 10, 64)
	if err != nil {
		return nil
	}
	return &parsed
}
