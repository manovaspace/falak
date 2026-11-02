package receipts

import (
	"context"
	"database/sql"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestSeedDemoReceiptsIsIdempotent(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := tenancy.WithOrg(context.Background(), config.DefaultOrganizationID)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := SeedDemoReceipts(ctx, db, identity.NewClient(identity.NewPostgresAccessStore(db))); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	first := demoSeedSnapshot(ctx, t, db)
	wantReceiptIDs := make([]string, 0, len(demoReceipts))
	for _, item := range demoReceipts {
		wantReceiptIDs = append(wantReceiptIDs, demoSeedID("receipt", item.key).String())
	}
	sort.Strings(wantReceiptIDs)
	if !reflect.DeepEqual(first.receipts, wantReceiptIDs) {
		t.Fatalf("receipt IDs = %v, want the stable demo IDs %v", first.receipts, wantReceiptIDs)
	}
	wantPayments := 0
	for _, item := range demoReceipts {
		wantPayments += len(item.payments)
	}
	if got := len(first.payments); got != wantPayments {
		t.Fatalf("payments = %d, want %d", got, wantPayments)
	}
	if got := len(first.subjects); got != 1 {
		t.Fatalf("seed subjects = %d, want 1", got)
	}
	var subjectName string
	if err := db.QueryRowContext(ctx, `SELECT display_name FROM fryto_access_subjects WHERE subject_id=$1`, demoSeedSubject).Scan(&subjectName); err != nil {
		t.Fatalf("read seed subject: %v", err)
	}
	if subjectName != demoSeedSubjectName {
		t.Fatalf("subject display name = %q, want %q", subjectName, demoSeedSubjectName)
	}

	if err := SeedDemoReceipts(ctx, db, identity.NewClient(identity.NewPostgresAccessStore(db))); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if second := demoSeedSnapshot(ctx, t, db); !reflect.DeepEqual(second, first) {
		t.Fatalf("second seed changed rows:\nbefore %+v\nafter  %+v", first, second)
	}
}

func TestSeedDemoReceiptsCoversPaymentStates(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := tenancy.WithOrg(context.Background(), config.DefaultOrganizationID)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := SeedDemoReceipts(ctx, db, identity.NewClient(identity.NewPostgresAccessStore(db))); err != nil {
		t.Fatalf("seed: %v", err)
	}

	// The states the receipts screens render, pinned by key. Due dates are
	// expressed as offsets so the assertion does not depend on the test day.
	cases := []struct {
		key                             string
		entered, minor, paid, remaining string
		status                          string
		dueOffset                       *int
		overdue                         bool
		payments                        int
	}{
		{"paid", "4500000", "45000000", "45000000", "0", statusPaid, nil, false, 1},
		{"unpaid", "10000000", "100000000", "0", "100000000", statusUnpaid, demoDayOffset(7), false, 0},
		{"partial", "10000000", "100000000", "30000000", "70000000", statusPartial, demoDayOffset(14), false, 2},
		{"overdue", "6000000", "60000000", "24000000", "36000000", statusPartial, demoDayOffset(-5), true, 1},
	}
	for _, want := range cases {
		item, _, err := loadReceipt(ctx, db, demoSeedID("receipt", want.key).String())
		if err != nil {
			t.Fatalf("%s: load: %v", want.key, err)
		}
		if trimDecimalZeros(item.EnteredAmount) != want.entered || item.AmountMinorUnits != want.minor {
			t.Errorf("%s total = %q / %q, want %q / %q", want.key, item.EnteredAmount, item.AmountMinorUnits, want.entered, want.minor)
		}
		if item.PaidMinorUnits != want.paid || item.RemainingMinorUnits != want.remaining {
			t.Errorf("%s paid/remaining = %q / %q, want %q / %q", want.key, item.PaidMinorUnits, item.RemainingMinorUnits, want.paid, want.remaining)
		}
		if item.Status != want.status || item.IsOverdue != want.overdue {
			t.Errorf("%s status/overdue = %q / %v, want %q / %v", want.key, item.Status, item.IsOverdue, want.status, want.overdue)
		}
		if len(item.Payments) != want.payments {
			t.Errorf("%s payments = %d, want %d", want.key, len(item.Payments), want.payments)
		}
		wantDue := ""
		if want.dueOffset != nil {
			if err := db.QueryRowContext(ctx, `SELECT ((now() AT TIME ZONE 'Asia/Tehran')::date + $1::int)::text`, *want.dueOffset).Scan(&wantDue); err != nil {
				t.Fatalf("%s: expected due date: %v", want.key, err)
			}
		}
		gotDue := ""
		if item.DueOn != nil {
			gotDue = *item.DueOn
		}
		if gotDue != wantDue {
			t.Errorf("%s due_on = %q, want %q", want.key, gotDue, wantDue)
		}
	}
}

type demoSeedRows struct {
	receipts, payments, subjects []string
}

// demoSeedSnapshot records the demo rows by ID so a second seed can be compared
// with the first without depending on row order.
func demoSeedSnapshot(ctx context.Context, t *testing.T, db *sql.DB) demoSeedRows {
	t.Helper()
	return demoSeedRows{
		receipts: demoSeedColumn(ctx, t, db, `SELECT id::text FROM receipts ORDER BY id`),
		payments: demoSeedColumn(ctx, t, db, `SELECT id::text FROM receipt_payments ORDER BY id`),
		subjects: demoSeedColumn(ctx, t, db, `SELECT subject_id FROM fryto_access_subjects WHERE subject_id=$1 ORDER BY subject_id`, demoSeedSubject),
	}
}

func demoSeedColumn(ctx context.Context, t *testing.T, db *sql.DB, query string, args ...any) []string {
	t.Helper()
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	defer func() { _ = rows.Close() }()
	values := []string{}
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			t.Fatalf("scan %q: %v", query, err)
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows %q: %v", query, err)
	}
	return values
}

// trimDecimalZeros compares an entered numeric with the values the cases use;
// the column renders at its declared scale, so "4500000" reads back with
// trailing zeros.
func trimDecimalZeros(value string) string {
	value = strings.TrimRight(value, "0")
	return strings.TrimSuffix(value, ".")
}
