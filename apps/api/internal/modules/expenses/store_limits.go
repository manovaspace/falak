package expenses

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ExpensesThisMonthUsage counts the posted expenses the organization posted in the
// current calendar month, in UTC. Drafts are excluded until posted.
func ExpensesThisMonthUsage(ctx context.Context, q planlimits.Querier, org uuid.UUID) (int64, error) {
	var count int64
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM expenses.expenses WHERE org_id=$1 AND record_status='posted' AND COALESCE(posted_at, created_at) >= date_trunc('month', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'`, org).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// StorageBytesUsage sums the bytes of the organization's stored attachments
// (including soft-removed rows on posted entries whose objects are kept).
func StorageBytesUsage(ctx context.Context, q planlimits.Querier, org uuid.UUID) (int64, error) {
	var bytes int64
	if err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(size_bytes), 0)::bigint FROM expenses.attachments WHERE org_id=$1`, org).Scan(&bytes); err != nil {
		return 0, err
	}
	return bytes, nil
}

// admitExpenseTx refuses an expense the plan has no room for: one more expense
// this month and, when the expense stores a file, its bytes. It runs in the
// caller's transaction before the insert, under the subscription lock.
func (s *PostgresStore) admitExpenseTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, fileSize *int64) error {
	if s.limits == nil {
		return nil
	}
	if err := s.limits.AdmitTx(ctx, tx, org, planlimits.MeterExpensesPerMonth, 1, ExpensesThisMonthUsage); err != nil {
		return err
	}
	if fileSize == nil {
		return nil
	}
	return s.limits.AdmitTx(ctx, tx, org, planlimits.MeterStorageBytes, *fileSize, StorageBytesUsage)
}

// AdmitStorage refuses an upload of size bytes that would take the organization
// over its storage limit. It runs before the object is written, so a refused
// upload never reaches storage. It does not lock: two uploads checked together
// can both pass, and the expense insert repeats the check under the lock.
func (s *PostgresStore) AdmitStorage(ctx context.Context, size int64) error {
	if s.limits == nil {
		return nil
	}
	return s.limits.Admit(ctx, tenancy.MustOrg(ctx), planlimits.MeterStorageBytes, size, StorageBytesUsage)
}
