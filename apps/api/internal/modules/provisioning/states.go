package provisioning

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// MembershipStateStore applies the Orbit membership lifecycle to Falak. Each
// method is one transaction and takes the event's occurred_at. A write applies
// only when that time is strictly newer than the stored one; a stale or repeated
// event answers Applied false and changes nothing.
type MembershipStateStore interface {
	SetMembershipSuspended(ctx context.Context, orgID uuid.UUID, subject string, at time.Time) (bool, error)
	SetMembershipReactivated(ctx context.Context, orgID uuid.UUID, subject string, at time.Time) (bool, error)
	RemoveMembership(ctx context.Context, orgID uuid.UUID, subject string, at time.Time) (MembershipRemoval, error)
	AddMembership(ctx context.Context, orgID uuid.UUID, subject, tier string, grantRole bool, at time.Time) (MembershipAdded, error)
	ChangeMembershipTier(ctx context.Context, orgID uuid.UUID, subject, tier, previousTier string, at time.Time) (TierChange, error)
}

// OrgStatusStore applies organization suspension and reactivation.
type OrgStatusStore interface {
	SetOrgStatus(ctx context.Context, orgID uuid.UUID, status string, at time.Time) (OrgStatusChange, error)
}

// AccountStatusStore applies account disablement and enablement.
type AccountStatusStore interface {
	SetAccountStatus(ctx context.Context, subject, status string, at time.Time) (bool, error)
}

// MembershipRemoval is the result of auth.membership.removed. Scoped counts the
// role assignments deleted, and is zero when the removal was stale. NoOwnerLeft
// is set only when the removed subject held the organization-wide owner role and
// no other owner who can act remains; the caller logs it.
type MembershipRemoval struct {
	Applied     bool
	Scoped      int64
	NoOwnerLeft bool
}

// MembershipAdded is the result of auth.membership.added. Granted reports a new
// Falak tier role.
type MembershipAdded struct {
	Applied bool
	Granted bool
}

// TierChange is the result of auth.membership.role_changed. Granted reports a new
// Falak role for the new tier and Revoked a removed role of the previous tier.
// KeptRole names a previous-tier role that the Falak guards refused to remove;
// the caller logs it, and the event is still acknowledged.
type TierChange struct {
	Applied    bool
	Granted    bool
	Revoked    bool
	KeptRole   string
	KeptReason string
}

// OrgStatusChange is the result of an organization status event. Found is false
// when the organization has no provisioning row yet.
type OrgStatusChange struct {
	Found   bool
	Applied bool
}

// systemRoleForTier is the Falak system role an Orbit tier implies. Members and
// unknown tiers imply none.
func systemRoleForTier(tier string) string {
	switch tier {
	case "owner":
		return string(identity.RoleOwner)
	case "admin":
		return string(identity.RoleAdmin)
	default:
		return ""
	}
}

// SetMembershipSuspended records a suspension. The subject keeps its Falak roles.
func (s *Store) SetMembershipSuspended(ctx context.Context, orgID uuid.UUID, subject string, at time.Time) (bool, error) {
	return s.setMembershipStatus(ctx, orgID, subject, identity.MembershipSuspended, at)
}

// SetMembershipReactivated records a reactivation. Nothing else is restored: the
// roles were never removed.
func (s *Store) SetMembershipReactivated(ctx context.Context, orgID uuid.UUID, subject string, at time.Time) (bool, error) {
	return s.setMembershipStatus(ctx, orgID, subject, identity.MembershipActive, at)
}

func (s *Store) setMembershipStatus(ctx context.Context, orgID uuid.UUID, subject, status string, at time.Time) (bool, error) {
	if err := requireOrgAndSubject(orgID, subject); err != nil {
		return false, err
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, s.db, nil)
	if err != nil {
		return false, fmt.Errorf("begin membership transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	applied, err := identity.SetMembershipStatusTx(orgCtx, tx, orgID, subject, status, at)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit membership transaction: %w", err)
	}
	return applied, nil
}

// RemoveMembership records a removal and, only when that write is newer than the
// stored status, deletes the subject's Falak role assignments in the organization
// in the same transaction and writes the assignments.removed audit row. A removal
// that is stale changes nothing, so a person re-added later keeps their roles.
// The Falak last-owner guard does not apply: Orbit Auth owns membership, so the
// removal always records the state and deletes the grants. NoOwnerLeft reports an
// organization left without an acting owner.
func (s *Store) RemoveMembership(ctx context.Context, orgID uuid.UUID, subject string, at time.Time) (MembershipRemoval, error) {
	if err := requireOrgAndSubject(orgID, subject); err != nil {
		return MembershipRemoval{}, err
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, s.db, nil)
	if err != nil {
		return MembershipRemoval{}, fmt.Errorf("begin membership removal transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	applied, err := identity.SetMembershipStatusTx(orgCtx, tx, orgID, subject, identity.MembershipRemoved, at)
	if err != nil {
		return MembershipRemoval{}, err
	}
	if !applied {
		return MembershipRemoval{}, nil
	}
	removed, err := identity.RemoveSubjectAssignmentsTx(orgCtx, tx, orgID, subject)
	if err != nil {
		return MembershipRemoval{}, err
	}
	if removed.Scoped > 0 {
		if err := identity.InsertAuditTx(orgCtx, tx, orgID, identity.AuditEntry{
			ActorSubject: identity.AuditActorSystemAuthEvent,
			Action:       identity.AuditActionAssignmentsRemoved,
			TargetType:   "subject",
			TargetID:     subject,
			Before:       map[string]any{"assignments": removed.Assignments},
		}); err != nil {
			return MembershipRemoval{}, fmt.Errorf("audit assignment removal: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return MembershipRemoval{}, fmt.Errorf("commit membership removal transaction: %w", err)
	}
	return MembershipRemoval{Applied: true, Scoped: removed.Scoped, NoOwnerLeft: removed.NoOwnerLeft}, nil
}

// AddMembership records an added membership: the status becomes active and the
// tier is written. A tier role is granted when grantRole is set (the event is
// active) and the stored state is not removed. The tier that decides the role is
// the stored one, so an older add event never grants a tier a later event already
// replaced. A stored removal newer than the event blocks the grant.
//
// The organization is provisioned before the transaction when the tier can grant
// a role, because the role rows must exist; provisioning commits on its own.
func (s *Store) AddMembership(ctx context.Context, orgID uuid.UUID, subject, tier string, grantRole bool, at time.Time) (MembershipAdded, error) {
	if err := requireOrgAndSubject(orgID, subject); err != nil {
		return MembershipAdded{}, err
	}
	if grantRole && systemRoleForTier(tier) != "" {
		if err := s.ProvisionOrg(ctx, orgID); err != nil {
			return MembershipAdded{}, err
		}
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, s.db, nil)
	if err != nil {
		return MembershipAdded{}, fmt.Errorf("begin membership transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	statusApplied, err := identity.SetMembershipStatusTx(orgCtx, tx, orgID, subject, identity.MembershipActive, at)
	if err != nil {
		return MembershipAdded{}, err
	}
	tierApplied := false
	if tier != "" {
		tierApplied, err = identity.SetMembershipTierTx(orgCtx, tx, orgID, subject, tier, at)
		if err != nil {
			return MembershipAdded{}, err
		}
	}
	result := MembershipAdded{Applied: statusApplied || tierApplied}
	if grantRole && result.Applied {
		state, err := identity.MembershipStateTx(orgCtx, tx, orgID, subject)
		if err != nil {
			return MembershipAdded{}, err
		}
		if role := systemRoleForTier(state.Tier); role != "" && state.Status != identity.MembershipRemoved {
			granted, err := identity.GrantAuthEventRoleTx(orgCtx, tx, orgID, subject, role)
			if err != nil {
				return MembershipAdded{}, err
			}
			result.Granted = granted
		}
	}
	if err := tx.Commit(); err != nil {
		return MembershipAdded{}, fmt.Errorf("commit membership transaction: %w", err)
	}
	return result, nil
}

// ChangeMembershipTier applies a tier change. A stale change changes nothing. An
// applied change grants the Falak role of the new tier (owner or admin; a member
// implies none), unless the membership is removed, and removes the Falak role of
// the previous tier when it differs and was owner or admin. A removal refused by
// the Falak guards (the last organization owner, or the last admin that can act)
// keeps the role and reports it in KeptRole; nothing else is refused. Only the
// organization-wide grant of that role is removed; the subject's other roles stay.
//
// The organization is provisioned before the transaction when the new tier can
// grant a role, because the role rows must exist.
func (s *Store) ChangeMembershipTier(ctx context.Context, orgID uuid.UUID, subject, tier, previousTier string, at time.Time) (TierChange, error) {
	if err := requireOrgAndSubject(orgID, subject); err != nil {
		return TierChange{}, err
	}
	if systemRoleForTier(tier) != "" {
		if err := s.ProvisionOrg(ctx, orgID); err != nil {
			return TierChange{}, err
		}
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, s.db, nil)
	if err != nil {
		return TierChange{}, fmt.Errorf("begin tier change transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	applied, err := identity.SetMembershipTierTx(orgCtx, tx, orgID, subject, tier, at)
	if err != nil {
		return TierChange{}, err
	}
	result := TierChange{Applied: applied}
	if !applied {
		if err := tx.Commit(); err != nil {
			return TierChange{}, fmt.Errorf("commit tier change transaction: %w", err)
		}
		return result, nil
	}

	state, err := identity.MembershipStateTx(orgCtx, tx, orgID, subject)
	if err != nil {
		return TierChange{}, err
	}
	if role := systemRoleForTier(tier); role != "" && state.Status != identity.MembershipRemoved {
		granted, err := identity.GrantAuthEventRoleTx(orgCtx, tx, orgID, subject, role)
		if err != nil {
			return TierChange{}, err
		}
		result.Granted = granted
	}
	if previous := systemRoleForTier(previousTier); previous != "" && previousTier != tier {
		revoked, err := identity.RevokeAuthEventRoleTx(orgCtx, tx, orgID, subject, previous)
		switch {
		case errors.Is(err, identity.ErrLastOwner), errors.Is(err, identity.ErrLastAdmin):
			result.KeptRole = previous
			result.KeptReason = err.Error()
		case err != nil:
			return TierChange{}, err
		default:
			result.Revoked = revoked
		}
	}
	if err := tx.Commit(); err != nil {
		return TierChange{}, fmt.Errorf("commit tier change transaction: %w", err)
	}
	return result, nil
}

// SetOrgStatus applies an organization status event to its provisioning row. An
// unknown organization answers Found false and changes nothing.
func (s *Store) SetOrgStatus(ctx context.Context, orgID uuid.UUID, status string, at time.Time) (OrgStatusChange, error) {
	if orgID == uuid.Nil {
		return OrgStatusChange{}, errors.New("organization id is required")
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	rows, err := s.queries.SetOrgStatus(orgCtx, sqlcgen.SetOrgStatusParams{
		Status: status, StatusAt: at.UTC(), OrgID: orgID,
	})
	if err != nil {
		return OrgStatusChange{}, fmt.Errorf("write organization status: %w", err)
	}
	if rows > 0 {
		return OrgStatusChange{Found: true, Applied: true}, nil
	}
	provisioned, err := s.queries.GetProvisioned(orgCtx, orgID)
	if err != nil {
		return OrgStatusChange{}, fmt.Errorf("read provisioning state: %w", err)
	}
	return OrgStatusChange{Found: provisioned}, nil
}

// SetAccountStatus applies an account event. Accounts span organizations, so the
// write carries no organization.
func (s *Store) SetAccountStatus(ctx context.Context, subject, status string, at time.Time) (bool, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return false, errors.New("subject is required")
	}
	return identity.SetAccountStatus(ctx, s.db, subject, status, at)
}

func requireOrgAndSubject(orgID uuid.UUID, subject string) error {
	if orgID == uuid.Nil {
		return errors.New("organization id is required")
	}
	if strings.TrimSpace(subject) == "" {
		return errors.New("subject is required")
	}
	return nil
}
