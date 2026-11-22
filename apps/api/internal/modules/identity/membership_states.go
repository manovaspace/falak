package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Membership and account states mirror the Orbit Auth lifecycle. The
// provisioning consumer writes them from membership and user events; the request
// gate reads them on every authenticated request. Every write takes the event's
// occurred_at and applies only when it is strictly newer than the stored value,
// so out-of-order and repeated events leave the same state.
const (
	MembershipActive    = "active"
	MembershipSuspended = "suspended"
	MembershipRemoved   = "removed"

	AccountActive   = "active"
	AccountDisabled = "disabled"

	OrgActive    = "active"
	OrgSuspended = "suspended"
)

// MembershipState is the stored membership state of one subject. Found is false
// when no row exists, which means active with no tier.
type MembershipState struct {
	Found  bool
	Status string
	Tier   string
}

// SetMembershipStatusTx applies one membership status event inside the caller's
// transaction. It reports whether the event was newer than the stored status.
// The organization comes from orgID and must match the transaction's RLS context.
func SetMembershipStatusTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject, status string, at time.Time) (bool, error) {
	rows, err := sqlcgen.New(tx).SetMembershipStatus(ctx, sqlcgen.SetMembershipStatusParams{
		OrgID: orgID, Subject: subject, Status: status, StatusAt: at.UTC(),
	})
	if err != nil {
		return false, fmt.Errorf("write membership status: %w", err)
	}
	return rows > 0, nil
}

// SetMembershipTierTx applies one membership tier event inside the caller's
// transaction. It reports whether the event was newer than the stored tier.
func SetMembershipTierTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject, tier string, at time.Time) (bool, error) {
	rows, err := sqlcgen.New(tx).SetMembershipTier(ctx, sqlcgen.SetMembershipTierParams{
		OrgID: orgID, Subject: subject,
		Tier:   sql.NullString{String: tier, Valid: true},
		TierAt: sql.NullTime{Time: at.UTC(), Valid: true},
	})
	if err != nil {
		return false, fmt.Errorf("write membership tier: %w", err)
	}
	return rows > 0, nil
}

// MembershipStateTx reads the stored membership state inside the caller's
// transaction, so it sees the writes made earlier in that transaction.
func MembershipStateTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject string) (MembershipState, error) {
	row, err := sqlcgen.New(tx).GetMembershipState(ctx, sqlcgen.GetMembershipStateParams{OrgID: orgID, Subject: subject})
	if errors.Is(err, sql.ErrNoRows) {
		return MembershipState{}, nil
	}
	if err != nil {
		return MembershipState{}, fmt.Errorf("read membership state: %w", err)
	}
	return MembershipState{Found: true, Status: row.Status, Tier: row.Tier}, nil
}

// activateAcceptedMembershipTx lifts a stored removal when the person accepts an
// invitation through Falak, before the Orbit event arrives. It writes only when
// the stored status is removed or no row exists, and never lifts a suspension.
func activateAcceptedMembershipTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject string) error {
	if _, err := sqlcgen.New(tx).ActivateAcceptedMembership(ctx, sqlcgen.ActivateAcceptedMembershipParams{
		OrgID: orgID, Subject: subject,
	}); err != nil {
		return fmt.Errorf("activate accepted membership: %w", err)
	}
	return nil
}

// ActivateAcceptedMembership lifts a stored removal of the subject in the
// organization from ctx, for an invitation accepted without a role to grant.
func (s *PostgresAccessStore) ActivateAcceptedMembership(ctx context.Context, subject string) error {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return errors.New("subject is required")
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := activateAcceptedMembershipTx(ctx, tx, orgID(ctx), subject); err != nil {
		return err
	}
	return tx.Commit()
}

// SetAccountStatus applies one account event. Accounts span organizations, so
// the write runs without an organization context; the table has no tenant
// column. It reports whether the event was newer than the stored status.
func SetAccountStatus(ctx context.Context, db *sql.DB, subject, status string, at time.Time) (bool, error) {
	rows, err := sqlcgen.New(db).SetAccountStatus(ctx, sqlcgen.SetAccountStatusParams{
		Subject: subject, Status: status, StatusAt: at.UTC(),
	})
	if err != nil {
		return false, fmt.Errorf("write account status: %w", err)
	}
	return rows > 0, nil
}

// AccessState is the state the request gate checks for one subject in one
// organization. Each field is one of the constants above; a missing row reads
// as active.
type AccessState struct {
	Org        string
	Membership string
	Account    string
}

// AccessStates reads the lifecycle state the request gate enforces. A nil port
// on the Authenticator switches the check off, which unit tests rely on.
type AccessStates interface {
	// AccessState reads the organization, membership and account state in one
	// query for an authenticated request with an organization.
	AccessState(ctx context.Context, orgID uuid.UUID, subject string) (AccessState, error)
	// AccountState reads only the account state. It serves the routes that run
	// without an active organization.
	AccountState(ctx context.Context, subject string) (string, error)
}

// PostgresAccessStates is the AccessStates implementation over the shared
// database. It holds no cache: every request reads the current state.
type PostgresAccessStates struct {
	queries *sqlcgen.Queries
}

// NewPostgresAccessStates builds the request gate's state reader.
func NewPostgresAccessStates(db *sql.DB) *PostgresAccessStates {
	return &PostgresAccessStates{queries: sqlcgen.New(db)}
}

// AccessState runs the single gate query for the organization and subject. The
// organization is bound on ctx so the forced policy on identity.membership_states
// applies to the connection.
func (s *PostgresAccessStates) AccessState(ctx context.Context, orgID uuid.UUID, subject string) (AccessState, error) {
	if orgID == uuid.Nil {
		return AccessState{}, errors.New("organization id is required")
	}
	row, err := s.queries.GetAccessStates(tenancy.WithOrg(ctx, orgID), sqlcgen.GetAccessStatesParams{
		OrgID: orgID, Subject: subject,
	})
	if err != nil {
		return AccessState{}, fmt.Errorf("read access state: %w", err)
	}
	return AccessState{Org: row.OrgStatus, Membership: row.MembershipStatus, Account: row.AccountStatus}, nil
}

// AccountState reads the account status of one subject.
func (s *PostgresAccessStates) AccountState(ctx context.Context, subject string) (string, error) {
	status, err := s.queries.GetAccountStatus(ctx, subject)
	if err != nil {
		return "", fmt.Errorf("read account state: %w", err)
	}
	return status, nil
}
