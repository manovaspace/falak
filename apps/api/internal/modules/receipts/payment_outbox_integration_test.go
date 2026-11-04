package receipts

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestPaymentsWriteOutboxInTheSameTransaction proves the producer contract:
// recording a payment writes exactly one `receipts.payment.recorded` event in
// the same transaction, and voiding it writes one `voided` event. The rollback
// case lives in the outbox package, where a rolled-back insert leaves no row.
func TestPaymentsWriteOutboxInTheSameTransaction(t *testing.T) {
	db := testutil.OpenPostgres(t)
	// testutil pins the pool to one connection for migration isolation; the
	// store and the assertions share it, so allow the concurrent reads the
	// payment path performs.
	db.SetMaxOpenConns(4)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	orgID := config.DefaultOrganizationID
	ctx := tenancy.WithOrg(context.Background(), orgID)
	subject := "outbox-test-subject"
	categoryID, receiptID := uuid.New(), uuid.New()

	if _, err := db.ExecContext(ctx,
		`INSERT INTO identity.fryto_access_subjects(subject_id,org_id) VALUES($1,$2)`, subject, orgID); err != nil {
		t.Fatalf("subject: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO receipts.receipt_categories(id,org_id,slug,name_fa,name_en,sort_order)
		 VALUES($1,$2,'outbox-test','دسته','Outbox',1)`, categoryID, orgID); err != nil {
		t.Fatalf("category: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO receipts.receipts(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,purchase_at,uploader_subject)
		 VALUES($1,$2,'outbox','`+categoryID.String()+`','IRR','toman','100','1000',now(),$3)`, receiptID, orgID, subject); err != nil {
		t.Fatalf("receipt: %v", err)
	}

	store := NewPostgresStore(db, &fakeIdentity{})
	payment, err := store.RecordPayment(ctx, PaymentRecord{
		ReceiptID:        receiptID.String(),
		EnteredAmount:    "10",
		AmountMinorUnits: "100",
		Method:           "cash",
		PaidAt:           time.Now().UTC(),
		ActorSubject:     subject,
		IdempotencyKey:   "outbox-key-1",
	})
	if err != nil {
		t.Fatalf("record payment: %v", err)
	}
	assertEvents(t, ctx, db, "receipts.payment.recorded", 1, payment.ID)

	if _, err := store.VoidPayment(ctx, receiptID.String(), payment.ID, subject, "test void"); err != nil {
		t.Fatalf("void payment: %v", err)
	}
	assertEvents(t, ctx, db, "receipts.payment.voided", 1, payment.ID)
}

func assertEvents(t *testing.T, ctx context.Context, db *sql.DB, subject string, want int, paymentID string) {
	t.Helper()
	var count int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM outbox_events WHERE subject=$1`, subject).Scan(&count); err != nil {
		t.Fatalf("count %s: %v", subject, err)
	}
	if count != want {
		t.Fatalf("%s rows = %d, want %d", subject, count, want)
	}
	var id string
	if err := db.QueryRowContext(ctx,
		`SELECT envelope->>'id' FROM outbox_events WHERE subject=$1 ORDER BY id DESC LIMIT 1`, subject).Scan(&id); err != nil {
		t.Fatalf("envelope id: %v", err)
	}
	if id == "" || id == paymentID {
		t.Fatalf("envelope id = %q, want a generated uuid distinct from the payment id", id)
	}
}
