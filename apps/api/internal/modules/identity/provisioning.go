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
// identity.fryto_user_roles table the previous binary still reads.
type AssignmentRemoval struct {
	Scoped int64
	Legacy int64
}

// RemoveSubjectAssignmentsTx deletes every role assignment for one subject in
// one organization inside the caller's transaction. An Orbit membership removal
// or suspension calls it together with the audit log. Deleting an already-empty
// set succeeds with zero counts, so replaying the same envelope is safe.
func RemoveSubjectAssignmentsTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject string) (AssignmentRemoval, error) {
	queries := sqlcgen.New(tx)
	scoped, err := queries.DeleteRoleAssignmentsForSubject(ctx, sqlcgen.DeleteRoleAssignmentsForSubjectParams{
		OrgID:   orgID,
		Subject: subject,
	})
	if err != nil {
		return AssignmentRemoval{}, fmt.Errorf("delete scoped role assignments: %w", err)
	}
	legacy, err := queries.DeleteLegacyRoleAssignmentsForSubject(ctx, sqlcgen.DeleteLegacyRoleAssignmentsForSubjectParams{
		OrgID:     uuid.NullUUID{UUID: orgID, Valid: true},
		SubjectID: subject,
	})
	if err != nil {
		return AssignmentRemoval{}, fmt.Errorf("delete legacy role assignments: %w", err)
	}
	return AssignmentRemoval{Scoped: scoped, Legacy: legacy}, nil
}
