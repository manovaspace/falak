package identity

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// AssignmentRemoval counts the identity.role_assignments rows deleted for one
// subject in one organization. Assignments is the grant set read before
// deletion so the caller can audit the before value.
type AssignmentRemoval struct {
	Scoped      int64
	Assignments []AssignmentEntry
	// NoOwnerLeft is set only when the subject held the organization-wide owner
	// role and no other owner who can act remains after the deletion.
	NoOwnerLeft bool
}

// RemoveSubjectAssignmentsTx deletes every role assignment for one subject in
// one organization inside the caller's transaction. An Orbit membership removal
// calls it together with the audit log; a suspension never does, because a
// suspended member keeps its roles.
//
// It does not apply the Falak last-owner guard. Orbit Auth decides who is a
// member and protects its own last owner, so an event-driven removal always
// deletes the grants. NoOwnerLeft reports the case where the removed subject held
// the organization-wide owner role and no other owner who can act remains; the
// caller logs it. Falak's own HTTP paths keep their guards. Deleting an
// already-empty set succeeds with zero counts, so replaying the same envelope is
// safe.
func RemoveSubjectAssignmentsTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject string) (AssignmentRemoval, error) {
	if err := lockIAMTx(ctx, tx, orgID); err != nil {
		return AssignmentRemoval{}, fmt.Errorf("lock role assignments: %w", err)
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
	result := AssignmentRemoval{Scoped: scoped, Assignments: assignments}
	if hasOrgWideOwnerEntry(assignments) {
		others, err := countOtherActingOwnersTx(ctx, tx, orgID, subject)
		if err != nil {
			return AssignmentRemoval{}, err
		}
		result.NoOwnerLeft = others == 0
	}
	return result, nil
}
