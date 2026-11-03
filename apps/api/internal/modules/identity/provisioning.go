package identity

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
)

// AssignmentRemoval counts the role rows deleted for one subject in one
// organization. Scoped is identity.role_assignments; Legacy is the expand-only
// identity.fryto_user_roles table the previous binary still reads. Assignments
// is the scoped grant set read before deletion so the caller can audit the
// before value.
type AssignmentRemoval struct {
	Scoped      int64
	Legacy      int64
	Assignments []AssignmentEntry
}

// RemoveSubjectAssignmentsTx deletes every role assignment for one subject in
// one organization inside the caller's transaction. An Orbit membership removal
// or suspension calls it together with the audit log. The last organization
// owner cannot be removed or suspended: the guard runs under the same advisory
// lock as every other assignment write. Deleting an already-empty set succeeds
// with zero counts, so replaying the same envelope is safe.
func RemoveSubjectAssignmentsTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject string) (AssignmentRemoval, error) {
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(812441)`); err != nil {
		return AssignmentRemoval{}, fmt.Errorf("lock role assignments: %w", err)
	}
	if err := ensureLastOwnerRemainsTx(ctx, tx, orgID, subject); err != nil {
		return AssignmentRemoval{}, err
	}
	queries := sqlcgen.New(tx)
	before, err := queries.ListAuthorizationRoleAssignmentsBySubject(ctx, sqlcgen.ListAuthorizationRoleAssignmentsBySubjectParams{
		OrgID:   orgID,
		Subject: subject,
	})
	if err != nil {
		return AssignmentRemoval{}, fmt.Errorf("read scoped role assignments: %w", err)
	}
	assignments := make([]AssignmentEntry, 0, len(before))
	for _, row := range before {
		assignments = append(assignments, AssignmentEntry{
			ID: row.ID, Subject: row.Subject, Role: row.RoleKey,
			ScopeType: row.ScopeType, ScopeID: row.ScopeID,
		})
	}
	scoped, err := queries.DeleteRoleAssignmentsForSubject(ctx, sqlcgen.DeleteRoleAssignmentsForSubjectParams{
		OrgID:   orgID,
		Subject: subject,
	})
	if err != nil {
		return AssignmentRemoval{}, fmt.Errorf("delete scoped role assignments: %w", err)
	}
	legacy, err := queries.DeleteLegacyRoleAssignmentsForSubject(ctx, sqlcgen.DeleteLegacyRoleAssignmentsForSubjectParams{
		OrgID:     orgID,
		SubjectID: subject,
	})
	if err != nil {
		return AssignmentRemoval{}, fmt.Errorf("delete legacy role assignments: %w", err)
	}
	return AssignmentRemoval{Scoped: scoped, Legacy: legacy, Assignments: assignments}, nil
}
