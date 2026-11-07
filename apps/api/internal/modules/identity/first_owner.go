package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// GrantFirstOwner gives subject the owner system role organization-wide when
// the organization has no organization-wide owner yet, and reports whether it
// did. It exists so a new organization reaches a working administrator without
// database access: Orbit Auth makes the creator the first owner of the
// organization, and the creator becomes the first owner here. The audit row
// is an ordinary assignment grant whose actor is the system auth-event actor.
//
// It never replaces or adds to an existing owner, so redelivery and a second
// membership event are no-ops. The organization roles must already be
// provisioned; a missing owner role returns ErrRoleNotFound. The organization
// comes from the context.
func (s *PostgresAccessStore) GrantFirstOwner(ctx context.Context, subject string) (bool, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return false, errors.New("subject is required")
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockIAMTx(ctx, tx, org); err != nil {
		return false, err
	}

	var hasOwner bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM identity.role_assignments
			WHERE org_id = $1 AND role_key = $2 AND scope_type = '' AND scope_id = '')`,
		org, string(RoleOwner)).Scan(&hasOwner); err != nil {
		return false, fmt.Errorf("check for an existing owner: %w", err)
	}
	if hasOwner {
		return false, nil
	}

	queries := sqlcgen.New(tx)
	if _, err := queries.GetAuthorizationRole(ctx, sqlcgen.GetAuthorizationRoleParams{OrgID: org, Key: string(RoleOwner)}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, ErrRoleNotFound
		}
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO identity.fryto_access_subjects (subject_id, org_id)
		VALUES ($1, $2)
		ON CONFLICT (org_id, subject_id) DO NOTHING`, subject, org); err != nil {
		return false, fmt.Errorf("record the subject: %w", err)
	}
	id, err := queries.InsertAuthorizationRoleAssignment(ctx, sqlcgen.InsertAuthorizationRoleAssignmentParams{
		OrgID: org, Subject: subject, RoleKey: string(RoleOwner), ScopeType: "", ScopeID: "",
	})
	if err != nil {
		return false, err
	}
	if err := queries.InsertLegacyUserRole(ctx, sqlcgen.InsertLegacyUserRoleParams{
		SubjectID: subject, Role: string(RoleOwner), AssignedBy: AuditActorSystemAuthEvent, OrgID: org,
	}); err != nil {
		return false, err
	}
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: AuditActorSystemAuthEvent,
		Action:       AuditActionAssignmentGranted,
		TargetType:   "assignment",
		TargetID:     id.String(),
		After:        AssignmentEntry{ID: id, Subject: subject, Role: string(RoleOwner)},
	}); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}
