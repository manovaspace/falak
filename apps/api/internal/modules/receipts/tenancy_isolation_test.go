package receipts

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestReceiptsAreScopedToOrganization proves the store boundary, not an HTTP
// handler, is what keeps organizations apart. Two organizations own a receipt,
// and every read or write made with organization A in context must ignore
// organization B's rows or report them as not found.
func TestReceiptsAreScopedToOrganization(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := NewPostgresStore(db, nil)

	orgA := config.DefaultOrganizationID
	orgB := uuid.MustParse("b7d4e72c-3f9a-4a94-9c0e-5ab9f63b1d24")
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	// Migration 00003 seeds the category below for the default organization.
	categoryA := uuid.MustParse("c1111111-1111-1111-1111-111111111111")
	categoryB := uuid.New()
	if _, err := db.ExecContext(ctxB,
		`INSERT INTO receipts.receipt_categories(id,org_id,slug,name_fa,name_en,sort_order) VALUES($1,$2,$3,'دسته ب','Category B',1)`,
		categoryB, orgB, "org-b-category"); err != nil {
		t.Fatalf("insert organization B category: %v", err)
	}

	receiptA := ReceiptInsert{
		ID: uuid.NewString(), Title: receiptString("organization A receipt"), CategoryID: categoryA.String(),
		EnteredAmount: "100", AmountMinorUnits: "1000",
		PurchaseAt: time.Now().UTC().Add(-time.Hour), UploaderSubject: "user-a",
	}
	receiptB := ReceiptInsert{
		ID: uuid.NewString(), Title: receiptString("organization B receipt"), CategoryID: categoryB.String(),
		EnteredAmount: "200", AmountMinorUnits: "2000",
		PurchaseAt: time.Now().UTC(), UploaderSubject: "user-b",
		InitialPayment: &ReceiptPaymentInsert{
			EnteredAmount: "50", AmountMinorUnits: "500", Method: "cash", PaidAt: time.Now().UTC(),
		},
	}
	insertTenantReceipt(t, store, ctxA, receiptA)
	insertTenantReceipt(t, store, ctxB, receiptB)

	bDetail, _, err := store.Receipt(ctxB, receiptB.ID)
	if err != nil {
		t.Fatalf("load organization B receipt: %v", err)
	}
	if len(bDetail.Payments) != 1 {
		t.Fatalf("organization B receipt has %d payments, want 1", len(bDetail.Payments))
	}
	paymentB := bDetail.Payments[0]

	if categories, err := store.Categories(ctxA); err != nil {
		t.Fatalf("list organization A categories: %v", err)
	} else {
		for _, category := range categories {
			if category.ID == categoryB.String() {
				t.Fatalf("organization A categories include organization B category %s", categoryB)
			}
		}
	}

	total, err := store.CountReceipts(ctxA, "", nil)
	if err != nil {
		t.Fatalf("count organization A receipts: %v", err)
	}
	if total != 1 {
		t.Fatalf("organization A receipt total = %d, want 1", total)
	}
	items, err := store.ListReceipts(ctxA, ReceiptListQuery{Order: " ORDER BY r.id", PageSize: 10})
	if err != nil {
		t.Fatalf("list organization A receipts: %v", err)
	}
	if len(items) != 1 || items[0].ID != receiptA.ID {
		t.Fatalf("organization A list = %+v, want only %s", items, receiptA.ID)
	}

	if _, _, err := store.Receipt(ctxA, receiptB.ID); !errors.Is(err, ErrReceiptNotFound) {
		t.Fatalf("get organization B receipt with organization A context error = %v, want ErrReceiptNotFound", err)
	}

	update := ReceiptUpdate{
		ID: uuid.MustParse(receiptB.ID), Title: receiptString("tampered by organization A"),
		CategoryID: categoryA.String(), EnteredAmount: "200", AmountMinorUnits: "2000",
		PurchaseAt: time.Now().UTC(),
	}
	if err := store.UpdateReceipt(ctxA, update); !errors.Is(err, ErrReceiptNotFound) {
		t.Fatalf("update organization B receipt with organization A context error = %v, want ErrReceiptNotFound", err)
	}
	unchanged, _, err := store.Receipt(ctxB, receiptB.ID)
	if err != nil {
		t.Fatalf("reload organization B receipt: %v", err)
	}
	if unchanged.Title == nil || *unchanged.Title != "organization B receipt" {
		t.Fatalf("organization B receipt title = %v, want it unchanged", unchanged.Title)
	}

	if _, err := store.VoidPayment(ctxA, receiptB.ID, paymentB.ID, "user-a", "cross-organization void"); !errors.Is(err, ErrPaymentNotFound) {
		t.Fatalf("void organization B payment with organization A context error = %v, want ErrPaymentNotFound", err)
	}
	afterVoid, _, err := store.Receipt(ctxB, receiptB.ID)
	if err != nil {
		t.Fatalf("reload organization B receipt after void attempt: %v", err)
	}
	if len(afterVoid.Payments) != 1 || afterVoid.Payments[0].VoidedAt != nil {
		t.Fatalf("organization B payment changed after organization A void attempt: %+v", afterVoid.Payments)
	}

	if _, err := store.RecordPayment(ctxA, PaymentRecord{
		ReceiptID: receiptB.ID, EnteredAmount: "1", AmountMinorUnits: "10", Method: "cash",
		PaidAt: time.Now().UTC(), ActorSubject: "user-a",
	}); !errors.Is(err, ErrReceiptNotFound) {
		t.Fatalf("record payment against organization B receipt with organization A context error = %v, want ErrReceiptNotFound", err)
	}

	stream, err := store.ExportReceipts(ctxA, "", nil)
	if err != nil {
		t.Fatalf("export organization A receipts: %v", err)
	}
	contents, readErr := io.ReadAll(stream)
	closeErr := stream.Close()
	if readErr != nil {
		t.Fatalf("read organization A export: %v", readErr)
	}
	if closeErr != nil {
		t.Fatalf("close organization A export: %v", closeErr)
	}
	rows, err := csv.NewReader(strings.NewReader(string(contents))).ReadAll()
	if err != nil {
		t.Fatalf("parse organization A export: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("organization A export has %d rows, want header plus one receipt", len(rows))
	}
	if rows[1][0] != receiptA.ID {
		t.Fatalf("organization A export returned receipt %s, want %s", rows[1][0], receiptA.ID)
	}
	for _, row := range rows[1:] {
		if row[0] == receiptB.ID {
			t.Fatalf("organization A export leaked organization B receipt %s", receiptB.ID)
		}
	}
}

// TestIdempotencyKeysAreScopedToOrganization proves the payment key is unique
// inside an organization, not across the whole database. Two organizations can
// use the same caller key without one replaying the other's payment.
func TestIdempotencyKeysAreScopedToOrganization(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := NewPostgresStore(db, nil)

	orgA := config.DefaultOrganizationID
	orgB := uuid.MustParse("b7d4e72c-3f9a-4a94-9c0e-5ab9f63b1d24")
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	categoryB := uuid.New()
	if _, err := db.ExecContext(ctxB,
		`INSERT INTO receipts.receipt_categories(id,org_id,slug,name_fa,name_en,sort_order) VALUES($1,$2,$3,'دسته ب','Category B',1)`,
		categoryB, orgB, "org-b-idempotency-category"); err != nil {
		t.Fatalf("insert organization B category: %v", err)
	}

	receiptA := ReceiptInsert{
		ID: uuid.NewString(), Title: receiptString("organization A receipt"), CategoryID: "c1111111-1111-1111-1111-111111111111",
		EnteredAmount: "100", AmountMinorUnits: "1000",
		PurchaseAt: time.Now().UTC().Add(-time.Hour), UploaderSubject: "user-a",
	}
	receiptB := ReceiptInsert{
		ID: uuid.NewString(), Title: receiptString("organization B receipt"), CategoryID: categoryB.String(),
		EnteredAmount: "200", AmountMinorUnits: "2000",
		PurchaseAt: time.Now().UTC(), UploaderSubject: "user-b",
	}
	insertTenantReceipt(t, store, ctxA, receiptA)
	insertTenantReceipt(t, store, ctxB, receiptB)

	const sharedKey = "same-key-in-two-organizations"
	paymentA, err := store.RecordPayment(ctxA, PaymentRecord{
		ReceiptID: receiptA.ID, EnteredAmount: "1", AmountMinorUnits: "10", Method: "cash",
		PaidAt: time.Now().UTC(), ActorSubject: "user-a", IdempotencyKey: sharedKey,
	})
	if err != nil {
		t.Fatalf("record organization A payment: %v", err)
	}
	paymentB, err := store.RecordPayment(ctxB, PaymentRecord{
		ReceiptID: receiptB.ID, EnteredAmount: "1", AmountMinorUnits: "10", Method: "cash",
		PaidAt: time.Now().UTC(), ActorSubject: "user-b", IdempotencyKey: sharedKey,
	})
	if err != nil {
		t.Fatalf("record organization B payment: %v", err)
	}
	if paymentA.ID == paymentB.ID {
		t.Fatalf("organizations shared payment id %s", paymentA.ID)
	}
	if paymentA.ReceiptID != receiptA.ID || paymentB.ReceiptID != receiptB.ID {
		t.Fatalf("payments resolved to wrong receipts: %+v %+v", paymentA, paymentB)
	}

	var rows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM receipts.receipt_payments WHERE idempotency_key=$1`, sharedKey).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 2 {
		t.Fatalf("payments with shared key = %d, want one per organization", rows)
	}
}

func insertTenantReceipt(t *testing.T, store *PostgresStore, ctx context.Context, insert ReceiptInsert) {
	t.Helper()
	if err := store.InsertReceipt(ctx, insert); err != nil {
		t.Fatalf("insert receipt %s: %v", insert.ID, err)
	}
}

func receiptString(value string) *string { return &value }
