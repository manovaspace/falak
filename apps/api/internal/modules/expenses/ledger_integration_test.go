package expenses

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
	ledgerstore "github.com/manovaspace/falak/apps/api/internal/modules/ledger/store"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestLedgerPostTxReplayRollbackAndReversal covers the journal store on a real
// database: a rolled-back post leaves no rows, a replay writes nothing, and a
// reversal is balanced and leaves the original's lines as they were. It skips
// unless FALAK_TEST_DATABASE_URL is set, like the other integration tests.
func TestLedgerPostTxReplayRollbackAndReversal(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	orgID := testutil.OrgID
	ctx := tenancy.WithOrg(context.Background(), orgID)
	accountID := uuid.New()
	if _, err := db.ExecContext(ctx,
		`INSERT INTO expenses.accounts(id,org_id,holder_name,bank_name) VALUES($1,$2,'Ledger Test','Mellat')`,
		accountID, orgID); err != nil {
		t.Fatalf("money account: %v", err)
	}
	sourceID := uuid.New()
	postedAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	opening := ledger.Record{
		EntryType:      ledger.EntryOpening,
		Direction:      ledger.DirectionIn,
		MoneyKind:      ledger.MoneyBankAccount,
		MoneyAccountID: &accountID,
		AmountMinor:    1000,
		SourceType:     "ledger_test_opening",
		SourceID:       sourceID,
		SourceVersion:  1,
	}

	// A rolled-back post leaves nothing behind.
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledgerstore.PostTx(ctx, tx, opening, postedAt); err != nil {
		_ = tx.Rollback()
		t.Fatalf("post inside rollback case: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if n := countJournalEntries(ctx, t, db, "ledger_test_opening", sourceID); n != 0 {
		t.Fatalf("rolled-back post left %d journal entries, want 0", n)
	}

	// The post commits; a replay under the same key writes nothing.
	first := postInTx(ctx, t, db, opening, postedAt)
	if !first.Inserted {
		t.Fatal("first post reported no insert")
	}
	second := postInTx(ctx, t, db, opening, postedAt)
	if second.Inserted || second.EntryID != first.EntryID {
		t.Fatalf("replay = %+v, want the existing entry %s and no insert", second, first.EntryID)
	}
	if n := countJournalEntries(ctx, t, db, "ledger_test_opening", sourceID); n != 1 {
		t.Fatalf("replay left %d journal entries, want 1", n)
	}
	if n := countJournalLines(ctx, t, db, first.EntryID); n != 2 {
		t.Fatalf("opening has %d lines, want 2", n)
	}

	// A reversal is a new balanced entry that points at the original.
	original := opening
	reversal := ledger.Record{
		EntryType:     ledger.EntryReversal,
		Reverses:      &original,
		SourceType:    "ledger_test_opening_void",
		SourceID:      sourceID,
		SourceVersion: 1,
	}
	rev := postInTx(ctx, t, db, reversal, postedAt.Add(24*time.Hour))
	if !rev.Inserted || rev.EntryID == first.EntryID {
		t.Fatalf("reversal = %+v, want a new entry", rev)
	}
	var reverses uuid.UUID
	if err := db.QueryRowContext(ctx,
		`SELECT reverses_entry_id FROM ledger.journal_entries WHERE org_id=$1 AND id=$2`,
		orgID, rev.EntryID).Scan(&reverses); err != nil {
		t.Fatal(err)
	}
	if reverses != first.EntryID {
		t.Fatalf("reverses_entry_id = %s, want %s", reverses, first.EntryID)
	}
	if n := countJournalLines(ctx, t, db, first.EntryID); n != 2 {
		t.Fatalf("original has %d lines after the reversal, want 2", n)
	}
	if n := countJournalLines(ctx, t, db, rev.EntryID); n != 2 {
		t.Fatalf("reversal has %d lines, want 2", n)
	}
	var debit, credit int64
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount_minor) FILTER (WHERE side='debit'),0), COALESCE(SUM(amount_minor) FILTER (WHERE side='credit'),0)
		 FROM ledger.journal_lines WHERE org_id=$1 AND entry_id=$2`, orgID, rev.EntryID).Scan(&debit, &credit); err != nil {
		t.Fatal(err)
	}
	if debit != credit || debit != 1000 {
		t.Fatalf("reversal debit %d credit %d, want both 1000", debit, credit)
	}

	// A reversal of a record that is not posted is refused.
	missing := opening
	missing.SourceID = uuid.New()
	orphan := ledger.Record{
		EntryType:     ledger.EntryReversal,
		Reverses:      &missing,
		SourceType:    "ledger_test_orphan_void",
		SourceID:      missing.SourceID,
		SourceVersion: 1,
	}
	tx, err = database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ledgerstore.PostTx(ctx, tx, orphan, postedAt)
	_ = tx.Rollback()
	if !errors.Is(err, ledgerstore.ErrOriginalNotPosted) {
		t.Fatalf("orphan reversal error = %v, want ErrOriginalNotPosted", err)
	}
}

// TestLedgerBackfillRerunWritesNothing runs the backfill twice over the test
// organization. Whatever the first run journals, the second run must write no new
// journal entry and leave the journal size unchanged.
func TestLedgerBackfillRerunWritesNothing(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	orgID := testutil.OrgID
	ctx := tenancy.WithOrg(context.Background(), orgID)

	if _, err := BackfillLedger(ctx, db, orgID, 2); err != nil {
		t.Fatalf("first backfill: %v", err)
	}
	before := countAllJournalEntries(ctx, t, db)
	second, err := BackfillLedger(ctx, db, orgID, 2)
	if err != nil {
		t.Fatalf("second backfill: %v", err)
	}
	if second.Written != 0 {
		t.Fatalf("second backfill wrote %d journal entries, want 0", second.Written)
	}
	if after := countAllJournalEntries(ctx, t, db); after != before {
		t.Fatalf("journal entries %d after the rerun, want %d", after, before)
	}
}

// postInTx posts one record in its own committed transaction.
func postInTx(ctx context.Context, t *testing.T, db *sql.DB, r ledger.Record, at time.Time) ledgerstore.Posted {
	t.Helper()
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	posted, err := ledgerstore.PostTx(ctx, tx, r, at)
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("post %s: %v", r.SourceType, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return posted
}

func countJournalEntries(ctx context.Context, t *testing.T, db *sql.DB, sourceType string, sourceID uuid.UUID) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM ledger.journal_entries WHERE org_id=$1 AND source_type=$2 AND source_id=$3`,
		tenancy.MustOrg(ctx), sourceType, sourceID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func countAllJournalEntries(ctx context.Context, t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM ledger.journal_entries WHERE org_id=$1`, tenancy.MustOrg(ctx)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func countJournalLines(ctx context.Context, t *testing.T, db *sql.DB, entryID uuid.UUID) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM ledger.journal_lines WHERE org_id=$1 AND entry_id=$2`,
		tenancy.MustOrg(ctx), entryID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
