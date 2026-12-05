package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ErrPeriodNotClosed is returned when a reopen names a Jalali month that is not
// closed (open, or never closed).
var ErrPeriodNotClosed = errors.New("ledger store: fiscal period is not closed")

// Period is one fiscal period: a Jalali month of the organization.
type Period struct {
	Month      ledger.JalaliMonth
	Closed     bool
	ClosedAt   *time.Time
	ClosedBy   string
	ReopenedAt *time.Time
	ReopenedBy string
}

// PeriodStore closes and reopens fiscal periods. A closed month refuses postings
// (PostTx). The rows are created on demand by the first close of a month.
type PeriodStore struct {
	db *sql.DB
}

// NewPeriodStore returns the fiscal period store on db.
func NewPeriodStore(db *sql.DB) *PeriodStore {
	return &PeriodStore{db: db}
}

// Close closes the Jalali month for the context organization. The bool reports
// whether this call changed the status; closing a closed month returns the stored
// period unchanged.
func (s *PeriodStore) Close(ctx context.Context, month ledger.JalaliMonth, actor string, now time.Time) (Period, bool, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Period{}, false, ErrNoOrganization
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Period{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)
	key := periodKey(orgID, month)
	row, err := q.CloseFiscalPeriod(ctx, sqlcgen.CloseFiscalPeriodParams{
		ID:          uuid.New(),
		OrgID:       key.OrgID,
		JalaliYear:  key.JalaliYear,
		JalaliMonth: key.JalaliMonth,
		ClosedAt:    sql.NullTime{Time: now.UTC(), Valid: true},
		ClosedBy:    sql.NullString{String: actor, Valid: actor != ""},
	})
	changed := true
	if errors.Is(err, sql.ErrNoRows) {
		// Already closed: the update's guard matched nothing, so read the stored row.
		row, err = q.GetFiscalPeriod(ctx, sqlcgen.GetFiscalPeriodParams{OrgID: key.OrgID, JalaliYear: key.JalaliYear, JalaliMonth: key.JalaliMonth})
		changed = false
	}
	if err != nil {
		return Period{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Period{}, false, err
	}
	return periodOf(row), changed, nil
}

// Reopen reopens a closed Jalali month for the context organization. A month that
// is not closed returns ErrPeriodNotClosed.
func (s *PeriodStore) Reopen(ctx context.Context, month ledger.JalaliMonth, actor string, now time.Time) (Period, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Period{}, ErrNoOrganization
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Period{}, err
	}
	defer func() { _ = tx.Rollback() }()
	key := periodKey(orgID, month)
	row, err := sqlcgen.New(tx).ReopenFiscalPeriod(ctx, sqlcgen.ReopenFiscalPeriodParams{
		OrgID:       key.OrgID,
		JalaliYear:  key.JalaliYear,
		JalaliMonth: key.JalaliMonth,
		ReopenedAt:  sql.NullTime{Time: now.UTC(), Valid: true},
		ReopenedBy:  sql.NullString{String: actor, Valid: actor != ""},
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Period{}, ErrPeriodNotClosed
	}
	if err != nil {
		return Period{}, err
	}
	if err := tx.Commit(); err != nil {
		return Period{}, err
	}
	return periodOf(row), nil
}

// IsPeriodClosedTx reports whether at falls in a closed fiscal period of the
// context organization, read in the caller's transaction. A month with no row is
// open.
func IsPeriodClosedTx(ctx context.Context, tx *sql.Tx, at time.Time) (bool, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return false, ErrNoOrganization
	}
	return periodClosed(ctx, sqlcgen.New(tx), orgID, at)
}

// periodClosed locks the period row of at (shared) so a close cannot commit
// between this check and the caller's insert.
func periodClosed(ctx context.Context, q *sqlcgen.Queries, orgID uuid.UUID, at time.Time) (bool, error) {
	key := periodKey(orgID, ledger.JalaliMonthOf(at))
	status, err := q.LockFiscalPeriodStatus(ctx, sqlcgen.LockFiscalPeriodStatusParams{
		OrgID:       key.OrgID,
		JalaliYear:  key.JalaliYear,
		JalaliMonth: key.JalaliMonth,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return status == "closed", nil
}

type periodRowKey struct {
	OrgID       uuid.UUID
	JalaliYear  int32
	JalaliMonth int32
}

func periodKey(orgID uuid.UUID, month ledger.JalaliMonth) periodRowKey {
	return periodRowKey{OrgID: orgID, JalaliYear: int32(month.Year), JalaliMonth: int32(month.Month)}
}

func periodOf(row sqlcgen.LedgerFiscalPeriod) Period {
	p := Period{
		Month:  ledger.JalaliMonth{Year: int(row.JalaliYear), Month: int(row.JalaliMonth)},
		Closed: row.Status == "closed",
	}
	if row.ClosedAt.Valid {
		t := row.ClosedAt.Time
		p.ClosedAt = &t
	}
	p.ClosedBy = row.ClosedBy.String
	if row.ReopenedAt.Valid {
		t := row.ReopenedAt.Time
		p.ReopenedAt = &t
	}
	p.ReopenedBy = row.ReopenedBy.String
	return p
}
