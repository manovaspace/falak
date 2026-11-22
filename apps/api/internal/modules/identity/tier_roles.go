package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// GrantAuthEventRoleTx gives subject one organization-wide system role inside the
// caller's transaction, with the system auth-event actor. It takes the
// organization's IAM advisory lock and reports whether the grant was new. The
// roles must already exist for the organization.
func GrantAuthEventRoleTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject, roleKey string) (bool, error) {
	if err := lockIAMTx(ctx, tx, orgID); err != nil {
		return false, err
	}
	granted, err := grantOrgRolesTx(ctx, tx, orgID, subject, "", AuditActorSystemAuthEvent, roleKey)
	if err != nil {
		return false, err
	}
	return granted > 0, nil
}

// RevokeAuthEventRoleTx removes one subject's organization-wide grant of a system
// role inside the caller's transaction, with the system auth-event actor and one
// assignment.revoked audit row. It reports whether a grant was removed; no grant
// answers false without writing.
//
// The Falak guards apply, so a demotion cannot leave the organization without an
// owner or an admin: removing the last organization-wide owner returns
// ErrLastOwner, and removing the last organization-wide admin or developer that
// can act returns ErrLastAdmin. Both are checked before any write, so the caller
// may keep its transaction and report the grant as kept. Only the named role is
// removed; the subject's other grants are untouched.
func RevokeAuthEventRoleTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject, roleKey string) (bool, error) {
	if err := lockIAMTx(ctx, tx, orgID); err != nil {
		return false, err
	}
	var id uuid.UUID
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM identity.role_assignments
		WHERE org_id = $1 AND subject = $2 AND role_key = $3 AND scope_type = '' AND scope_id = ''`,
		orgID, subject, roleKey).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find the organization-wide grant: %w", err)
	}

	switch roleKey {
	case string(RoleOwner):
		if err := ensureLastOwnerRemainsTx(ctx, tx, orgID, subject); err != nil {
			return false, err
		}
	case string(RoleAdmin):
		queries := sqlcgen.New(tx)
		others, err := queries.CountOtherOrgWideAdmins(ctx, sqlcgen.CountOtherOrgWideAdminsParams{OrgID: orgID, ID: id})
		if err != nil {
			return false, fmt.Errorf("count other organization admins: %w", err)
		}
		if others == 0 {
			return false, ErrLastAdmin
		}
	}

	rows, err := sqlcgen.New(tx).DeleteAuthorizationRoleAssignment(ctx, sqlcgen.DeleteAuthorizationRoleAssignmentParams{OrgID: orgID, ID: id})
	if err != nil {
		return false, fmt.Errorf("delete the organization-wide grant: %w", err)
	}
	if rows == 0 {
		return false, nil
	}
	if err := InsertAuditTx(ctx, tx, orgID, AuditEntry{
		ActorSubject: AuditActorSystemAuthEvent,
		Action:       AuditActionAssignmentRevoked,
		TargetType:   "assignment",
		TargetID:     id.String(),
		Before: AssignmentEntry{
			ID: id, Subject: subject, Role: roleKey,
		},
	}); err != nil {
		return false, err
	}
	return true, nil
}
