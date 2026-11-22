package identity

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// SeatsUsage counts the seats of an organization: the distinct subjects that
// hold at least one Falak role in it. A suspended member keeps the seat: the
// suspension keeps their role assignments, and the request gate only refuses
// them while suspended, so they are counted. A removed membership deletes the
// subject's role assignments (RemoveSubjectAssignmentsTx), so a removed member
// stops holding a seat. Orbit memberships without a Falak role are not counted:
// the membership list belongs to Orbit Auth and is not stored here.
func SeatsUsage(ctx context.Context, q planlimits.Querier, org uuid.UUID) (int64, error) {
	var seats int64
	if err := q.QueryRowContext(ctx, `SELECT COUNT(DISTINCT subject) FROM identity.role_assignments WHERE org_id=$1`, org).Scan(&seats); err != nil {
		return 0, err
	}
	return seats, nil
}

// admitNewSeatTx refuses a grant that would give a subject its first Falak role
// when the plan has no seat left. A subject who already holds a role keeps the
// same seat, so the grant is admitted without a count. The caller holds the
// organization's role-assignment advisory lock, which serializes every grant
// and removal, and the plan check then locks the subscription before it counts.
func (s *PostgresAccessStore) admitNewSeatTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, subject string) error {
	if s.limits == nil {
		return nil
	}
	var holds bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM identity.role_assignments WHERE org_id=$1 AND subject=$2)`, org, subject).Scan(&holds); err != nil {
		return err
	}
	if holds {
		return nil
	}
	return s.limits.AdmitTx(ctx, tx, org, planlimits.MeterSeats, 1, SeatsUsage)
}

// AdmitSeat checks that one more seat fits the plan when the organization's
// open invitations also take seats. pending is the number of open invitations
// the caller counted; an accept passes zero, because the invitation it accepts
// is not an open seat and the subject's own seat is the one being checked. The
// check runs outside a transaction (planlimits.Limits.Admit), so the caller holds
// WithSeatLock for the organization. The role grant that follows an accept
// checks again under the role-assignment lock (GrantInviteRoles). It returns a
// *planlimits.LimitError when the seats are full, and nil when the organization
// has no subscription, the plan has no seat limit, or the store has no limits.
func (s *PostgresAccessStore) AdmitSeat(ctx context.Context, org uuid.UUID, pending int64) error {
	if s.limits == nil {
		return nil
	}
	return s.limits.Admit(ctx, org, planlimits.MeterSeats, 1,
		func(ctx context.Context, q planlimits.Querier, org uuid.UUID) (int64, error) {
			seats, err := SeatsUsage(ctx, q, org)
			if err != nil {
				return 0, err
			}
			return seats + pending, nil
		})
}

// SubjectHoldsSeat reports whether the subject holds any role assignment in the
// organization, which is the seat the plan counts (SeatsUsage). An accept by such
// a subject adds no seat.
func (s *PostgresAccessStore) SubjectHoldsSeat(ctx context.Context, org uuid.UUID, subject string) (bool, error) {
	var holds bool
	ctx = tenancy.WithOrg(ctx, org)
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM identity.role_assignments WHERE org_id=$1 AND subject=$2)`, org, subject).Scan(&holds)
	})
	return holds, err
}
