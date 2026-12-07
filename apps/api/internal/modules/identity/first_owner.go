package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// GrantAuthEventRole gives subject one organization-wide system role for an
// Orbit membership event, with the system auth-event actor, and reports whether
// the grant was new. A repeated event is a no-op. The organization roles must
// already be provisioned; a missing role returns ErrRoleNotFound. The
// organization comes from the context.
func (s *PostgresAccessStore) GrantAuthEventRole(ctx context.Context, subject, roleKey string) (bool, error) {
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
	granted, err := GrantAuthEventRoleTx(ctx, tx, org, subject, roleKey)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return granted, nil
}

// GrantInviteRoles gives subject each named system role organization-wide when
// an invitation is accepted through Falak. It also lifts a stored removal of the
// membership (see ActivateAcceptedMembership). displayName fills the subject's
// Falak name only when none is stored yet; a name that is empty or longer than
// the display-name rule allows is not stored. Every grant that is new writes one
// audit row whose actor is the system invite actor. A repeated acceptance is a
// no-op. A missing role returns ErrRoleNotFound. A subject without a role who
// would take a seat the plan has no room for is refused with a
// *planlimits.LimitError, and nothing is written. The organization comes from
// the context.
func (s *PostgresAccessStore) GrantInviteRoles(ctx context.Context, subject, displayName string, roleKeys ...string) error {
	specs := make([]InviteRoleSpec, 0, len(roleKeys))
	for _, key := range roleKeys {
		specs = append(specs, InviteRoleSpec{
			RoleKey:         key,
			MaxAmountSource: inheritedLimitSource(key),
		})
	}
	return s.GrantInviteRoleSpecs(ctx, subject, displayName, specs...)
}

// GrantInviteRoleSpecs gives subject each InviteRoleSpec organization-wide when
// an invitation is accepted through Falak, preserving any preset expiry and
// amount limit.
func (s *PostgresAccessStore) GrantInviteRoleSpecs(ctx context.Context, subject, displayName string, specs ...InviteRoleSpec) error {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return errors.New("subject is required")
	}
	if len(specs) == 0 {
		return nil
	}
	name := ""
	if normalized, err := normalizeDisplayName(displayName); err == nil {
		name = normalized
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockIAMTx(ctx, tx, org); err != nil {
		return err
	}
	// A subject without a role takes a seat. The plan check runs under the IAM
	// lock, so a refused seat leaves the grant undone; the invitation's seat check
	// (WithSeatLock) ran before the accept, and this one closes the race with a
	// concurrent role assignment. A refusal is a *planlimits.LimitError.
	if err := s.admitNewSeatTx(ctx, tx, org, subject); err != nil {
		return err
	}
	// The acceptance is proof the person may act now; a stored removal is lifted
	// before the Orbit event that will confirm it arrives.
	if err := activateAcceptedMembershipTx(ctx, tx, org, subject); err != nil {
		return err
	}
	if _, err := grantOrgRoleSpecsTx(ctx, tx, org, subject, name, AuditActorSystemInvite, specs...); err != nil {
		return err
	}
	return tx.Commit()
}

// grantOrgRolesTx is the shared body of the organization-wide grants. The caller
// holds the organization's IAM advisory lock inside tx. It checks that every
// role exists, records the subject, fills its display name only when none is
// stored, and inserts each missing organization-wide assignment with one audit
// row. It returns how many assignments it created. An empty displayName stores
// no name.
func grantOrgRolesTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, subject, displayName, actor string, roleKeys ...string) (int, error) {
	specs := make([]InviteRoleSpec, 0, len(roleKeys))
	for _, key := range roleKeys {
		specs = append(specs, InviteRoleSpec{
			RoleKey:         key,
			MaxAmountSource: inheritedLimitSource(key),
		})
	}
	return grantOrgRoleSpecsTx(ctx, tx, org, subject, displayName, actor, specs...)
}

func grantOrgRoleSpecsTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, subject, displayName, actor string, specs ...InviteRoleSpec) (int, error) {
	queries := sqlcgen.New(tx)
	for _, spec := range specs {
		if _, err := queries.GetAuthorizationRole(ctx, sqlcgen.GetAuthorizationRoleParams{OrgID: org, Key: spec.RoleKey}); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return 0, ErrRoleNotFound
			}
			return 0, err
		}
	}

	var name sql.NullString
	if displayName != "" {
		name = sql.NullString{String: displayName, Valid: true}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO identity.access_subjects (subject_id, org_id, display_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (org_id, subject_id) DO UPDATE
		SET display_name = EXCLUDED.display_name
		WHERE (identity.access_subjects.display_name IS NULL OR identity.access_subjects.display_name = '')
		  AND EXCLUDED.display_name IS NOT NULL`, subject, org, name); err != nil {
		return 0, fmt.Errorf("record the subject: %w", err)
	}

	granted := 0
	for _, spec := range specs {
		var exists bool
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM identity.role_assignments
				WHERE org_id = $1 AND subject = $2 AND role_key = $3 AND scope_type = $4 AND scope_id = $5)`,
			org, subject, spec.RoleKey, spec.ScopeType, spec.ScopeID).Scan(&exists); err != nil {
			return granted, fmt.Errorf("check for an existing grant: %w", err)
		}
		if exists {
			continue
		}
		source, value, err := insertLimitTx(ctx, tx, org, spec.RoleKey, spec.MaxAmountSource, true, spec.MaxAmountMinorUnits)
		if err != nil {
			return granted, err
		}
		id, err := queries.InsertAuthorizationRoleAssignment(ctx, sqlcgen.InsertAuthorizationRoleAssignmentParams{
			OrgID: org, Subject: subject, RoleKey: spec.RoleKey, ScopeType: spec.ScopeType, ScopeID: spec.ScopeID,
			ExpiresAt:           nullTimeFromPtr(spec.ExpiresAt),
			MaxAmountMinorUnits: nullStringFromInt64Ptr(value),
			MaxAmountSource:     source,
		})
		if err != nil {
			return granted, err
		}
		if err := InsertAuditTx(ctx, tx, org, AuditEntry{
			ActorSubject: actor,
			Action:       AuditActionAssignmentGranted,
			TargetType:   "assignment",
			TargetID:     id.String(),
			After: AssignmentEntry{
				ID: id, Subject: subject, Role: spec.RoleKey,
				ScopeType: spec.ScopeType, ScopeID: spec.ScopeID,
				ExpiresAt: spec.ExpiresAt, MaxAmountMinorUnits: value, MaxAmountSource: source,
			},
			Reason: spec.Reason,
		}); err != nil {
			return granted, err
		}
		granted++
	}
	return granted, nil
}
