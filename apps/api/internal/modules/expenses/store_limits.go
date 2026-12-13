package expenses

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ExpensesThisMonthUsage counts the posted expenses the organization posted in the
// current calendar month, in UTC. Drafts are excluded until posted.
func ExpensesThisMonthUsage(ctx context.Context, q planlimits.Querier, org uuid.UUID) (int64, error) {
	dbtx, ok := q.(sqlcgen.DBTX)
	if !ok {
		return 0, fmt.Errorf("planlimits querier does not support sqlc")
	}
	return sqlcgen.New(dbtx).CountPostedExpensesThisMonthUTC(ctx, org)
}

// StorageBytesUsage sums the bytes of the organization's stored attachments
// (including soft-removed rows on posted entries whose objects are kept).
func StorageBytesUsage(ctx context.Context, q planlimits.Querier, org uuid.UUID) (int64, error) {
	dbtx, ok := q.(sqlcgen.DBTX)
	if !ok {
		return 0, fmt.Errorf("planlimits querier does not support sqlc")
	}
	return sqlcgen.New(dbtx).SumAttachmentBytes(ctx, org)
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
	if fileSize == nil || s.lifecycle != nil {
		return nil
	}
	return s.limits.AdmitTx(ctx, tx, org, planlimits.MeterStorageBytes, *fileSize, StorageBytesUsage)
}

// AdmitStorage refuses an upload of size bytes that would take the organization
// over its storage limit. It runs before the object is written, so a refused
// upload never reaches storage. It does not lock: two uploads checked together
// can both pass, and the expense insert repeats the check under the lock.
func (s *PostgresStore) AdmitStorage(ctx context.Context, size int64) error {
	if s.limits == nil || s.lifecycle != nil {
		return nil
	}
	return s.limits.Admit(ctx, tenancy.MustOrg(ctx), planlimits.MeterStorageBytes, size, StorageBytesUsage)
}
