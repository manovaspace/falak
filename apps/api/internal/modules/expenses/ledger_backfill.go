package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	ledgerstore "github.com/manovaspace/falak/apps/api/internal/modules/ledger/store"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// LedgerBackfillStats reports what a backfill run did for one organization.
type LedgerBackfillStats struct {
	// Entries and Payments count the rows visited. The backfill visits posted
	// entries (transfers included) and every payment.
	Entries  int
	Payments int
	// Written counts the journal entries inserted by this run. A rerun over an
	// already backfilled organization writes zero.
	Written int
	// Skipped counts the rows with no journal entry by design, by reason.
	Skipped map[string]int
	// Refusals are the records the ledger refused. They are gaps: no journal entry
	// exists for them. A run with refusals is not clean.
	Refusals []LedgerBackfillRefusal
}

// LedgerBackfillRefusal is one record the ledger refused during the backfill.
type LedgerBackfillRefusal struct {
	RecordType string
	RecordID   uuid.UUID
	Reason     string
}

// BackfillLedger journals the existing money records of one organization: every
// posted entry (transfers included, at its current version) and every payment, in
// id order. Each record is written in its own transaction with the same loader the
// write paths use, so the backfill and the write paths produce the same lines. The
// journal keys make the run idempotent: running it again writes nothing new.
//
// A record the ledger refuses is collected in Refusals and the run goes on. A
// database failure stops the run and is returned; the records before it stay
// journaled, and a rerun continues from the start.
//
// Voided entries are not visited: a write path journals a voided entry as its
// original and its reversal, and the backfill cannot know the version that was
// voided. A voided payment is visited, because its keys do not depend on a version.
func BackfillLedger(ctx context.Context, db *sql.DB, orgID uuid.UUID, pageSize int) (LedgerBackfillStats, error) {
	if pageSize < 1 {
		return LedgerBackfillStats{}, fmt.Errorf("ledger backfill: page size must be at least 1")
	}
	ctx = tenancy.WithOrg(ctx, orgID)
	stats := LedgerBackfillStats{Skipped: map[string]int{}}

	if err := backfillPages(ctx, db, &stats, pageSize, ledgerRecordEntry,
		func(ctx context.Context, q *sqlcgen.Queries, cursor uuid.UUID) ([]uuid.UUID, error) {
			return q.ListLedgerEntryIDs(ctx, sqlcgen.ListLedgerEntryIDsParams{OrgID: orgID, ID: cursor, Limit: int32(pageSize)})
		},
		func(ctx context.Context, tx *sql.Tx, id uuid.UUID) (bool, string, error) {
			return ledgerBackfillEntry(ctx, tx, orgID, id)
		}); err != nil {
		return stats, err
	}
	if err := backfillPages(ctx, db, &stats, pageSize, ledgerRecordPayment,
		func(ctx context.Context, q *sqlcgen.Queries, cursor uuid.UUID) ([]uuid.UUID, error) {
			return q.ListLedgerPaymentIDs(ctx, sqlcgen.ListLedgerPaymentIDsParams{OrgID: orgID, ID: cursor, Limit: int32(pageSize)})
		},
		func(ctx context.Context, tx *sql.Tx, id uuid.UUID) (bool, string, error) {
			return ledgerBackfillPayment(ctx, tx, orgID, id)
		}); err != nil {
		return stats, err
	}
	return stats, nil
}

// backfillPages walks the ids of one table in keyset pages. Each id is handled in
// its own transaction, so a failure rolls back only that record. A refusal is
// recorded and the walk goes on; any other error stops it.
func backfillPages(
	ctx context.Context,
	db *sql.DB,
	stats *LedgerBackfillStats,
	pageSize int,
	recordType string,
	listPage func(context.Context, *sqlcgen.Queries, uuid.UUID) ([]uuid.UUID, error),
	handle func(context.Context, *sql.Tx, uuid.UUID) (bool, string, error),
) error {
	cursor := uuid.Nil
	for {
		ids, err := pageIDs(ctx, db, func(q *sqlcgen.Queries) ([]uuid.UUID, error) {
			return listPage(ctx, q, cursor)
		})
		if err != nil {
			return fmt.Errorf("ledger backfill: list %s ids: %w", recordType, err)
		}
		for _, id := range ids {
			cursor = id
			switch recordType {
			case ledgerRecordEntry:
				stats.Entries++
			case ledgerRecordPayment:
				stats.Payments++
			}
			var wrote bool
			var skip string
			err := runBackfillRecord(ctx, db, func(tx *sql.Tx) error {
				var herr error
				wrote, skip, herr = handle(ctx, tx, id)
				return herr
			})
			var refusal *ledgerstore.RefusedError
			switch {
			case errors.As(err, &refusal):
				stats.Refusals = append(stats.Refusals, LedgerBackfillRefusal{RecordType: recordType, RecordID: id, Reason: err.Error()})
				continue
			case err != nil:
				return fmt.Errorf("ledger backfill: %s %s: %w", recordType, id, err)
			}
			if wrote {
				stats.Written++
			}
			if skip != "" {
				stats.Skipped[skip]++
			}
		}
		if len(ids) < pageSize {
			return nil
		}
	}
}

func pageIDs(ctx context.Context, db *sql.DB, list func(*sqlcgen.Queries) ([]uuid.UUID, error)) ([]uuid.UUID, error) {
	tx, err := database.BeginTx(ctx, db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	ids, err := list(sqlcgen.New(tx))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return ids, nil
}

// runBackfillRecord runs one record's write in its own transaction. A failed write
// is rolled back, so a refused record leaves nothing behind.
func runBackfillRecord(ctx context.Context, db *sql.DB, write func(*sql.Tx) error) error {
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := write(tx); err != nil {
		return err
	}
	return tx.Commit()
}
