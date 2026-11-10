package receipts

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ReceiptsThisMonthUsage counts the receipts the organization created in the
// current calendar month, in UTC. A receipt is never deleted, so the count only
// grows within the month.
func ReceiptsThisMonthUsage(ctx context.Context, q planlimits.Querier, org uuid.UUID) (int64, error) {
	var count int64
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM receipts.receipts WHERE org_id=$1 AND created_at >= date_trunc('month', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'`, org).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// StorageBytesUsage sums the bytes of the organization's stored receipt files.
// Receipts recorded without a file have a NULL file_size and add nothing.
func StorageBytesUsage(ctx context.Context, q planlimits.Querier, org uuid.UUID) (int64, error) {
	var bytes int64
	if err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(file_size), 0)::bigint FROM receipts.receipts WHERE org_id=$1`, org).Scan(&bytes); err != nil {
		return 0, err
	}
	return bytes, nil
}

// admitReceiptTx refuses a receipt the plan has no room for: one more receipt
// this month and, when the receipt stores a file, its bytes. It runs in the
// caller's transaction before the insert, under the subscription lock.
func (s *PostgresStore) admitReceiptTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, fileSize *int64) error {
	if s.limits == nil {
		return nil
	}
	if err := s.limits.AdmitTx(ctx, tx, org, planlimits.MeterReceiptsPerMonth, 1, ReceiptsThisMonthUsage); err != nil {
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
// can both pass, and the receipt insert repeats the check under the lock.
func (s *PostgresStore) AdmitStorage(ctx context.Context, size int64) error {
	if s.limits == nil {
		return nil
	}
	return s.limits.Admit(ctx, tenancy.MustOrg(ctx), planlimits.MeterStorageBytes, size, StorageBytesUsage)
}
