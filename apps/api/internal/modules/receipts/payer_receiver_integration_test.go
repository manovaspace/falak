package receipts

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestReceiptPayerAndReceiverAreOrganizationScoped proves the receipt-side
// references at the store boundary: names come back with the row, a receipt
// cannot name another organization's account, a cleared reference reads back as
// null without touching the other one, and a referenced account cannot be
// deleted out from under a receipt.
func TestReceiptPayerAndReceiverAreOrganizationScoped(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := NewPostgresStore(db, nil)

	orgA := testutil.OrgID
	orgB := uuid.New()
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	// Migration 00003 seeds this category for the default organization.
	categoryA := uuid.MustParse("c1111111-1111-1111-1111-111111111111")
	categoryB := uuid.New()
	if _, err := db.ExecContext(ctxB,
		`INSERT INTO receipts.receipt_categories(id,org_id,slug,name_fa,name_en,sort_order) VALUES($1,$2,'payer-org-b-category','دسته ب','Category B',1)`,
		categoryB, orgB); err != nil {
		t.Fatalf("insert organization B category: %v", err)
	}

	accountA, err := store.InsertBankAccount(ctxA, BankAccountInput{HolderName: "Ali Rezaei", BankName: "Mellat"})
	if err != nil {
		t.Fatalf("insert organization A bank account: %v", err)
	}
	receiverA, err := store.InsertReceiver(ctxA, ReceiverInput{Name: "Warehouse A"})
	if err != nil {
		t.Fatalf("insert organization A receiver: %v", err)
	}

	receiptID := uuid.NewString()
	paidAt := time.Now().UTC()
	if err := store.InsertReceipt(ctxA, ReceiptInsert{
		ID: receiptID, CategoryID: categoryA.String(),
		EnteredAmount: "100", AmountMinorUnits: "1000",
		PurchaseAt: paidAt.Add(-time.Hour), UploaderSubject: "payer-actor",
		InitialPayment: &ReceiptPaymentInsert{EnteredAmount: "50", AmountMinorUnits: "500", Method: "cash", PaidAt: paidAt},
		PayerAccountID: stringPointerOrNil(accountA.ID),
		ReceiverID:     stringPointerOrNil(receiverA.ID),
	}); err != nil {
		t.Fatalf("insert receipt with payer and receiver: %v", err)
	}

	got, _, err := store.Receipt(ctxA, receiptID)
	if err != nil {
		t.Fatal(err)
	}
	if got.PayerAccountID == nil || *got.PayerAccountID != accountA.ID {
		t.Fatalf("payer id = %v, want %s", got.PayerAccountID, accountA.ID)
	}
	if got.PayerAccountName == nil || *got.PayerAccountName != "Ali Rezaei — Mellat" {
		t.Fatalf("payer name = %v, want holder and bank joined by an em dash", got.PayerAccountName)
	}
	if got.ReceiverID == nil || *got.ReceiverID != receiverA.ID || got.ReceiverName == nil || *got.ReceiverName != "Warehouse A" {
		t.Fatalf("receiver = %v / %v, want %s / Warehouse A", got.ReceiverID, got.ReceiverName, receiverA.ID)
	}

	list, err := store.ListReceipts(ctxA, ReceiptListQuery{Order: ` ORDER BY r.purchase_at DESC, r.id DESC`, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].PayerAccountName == nil || *list[0].PayerAccountName != "Ali Rezaei — Mellat" || list[0].ReceiverName == nil {
		t.Fatalf("list row = %+v, want the payer and receiver names", list)
	}

	// A receipt with neither reference reads back with null names.
	plainID := uuid.NewString()
	if err := store.InsertReceipt(ctxA, ReceiptInsert{
		ID: plainID, CategoryID: categoryA.String(), EnteredAmount: "10", AmountMinorUnits: "100",
		PurchaseAt: paidAt, UploaderSubject: "payer-actor",
	}); err != nil {
		t.Fatalf("insert receipt without references: %v", err)
	}
	plain, _, err := store.Receipt(ctxA, plainID)
	if err != nil {
		t.Fatal(err)
	}
	if plain.PayerAccountID != nil || plain.PayerAccountName != nil || plain.ReceiverID != nil || plain.ReceiverName != nil {
		t.Fatalf("plain receipt references = %+v, want all null", plain)
	}

	// Organization B cannot name organization A's account: the composite key
	// has no matching row in its own organization.
	if err := store.InsertReceipt(ctxB, ReceiptInsert{
		ID: uuid.NewString(), CategoryID: categoryB.String(), EnteredAmount: "10", AmountMinorUnits: "100",
		PurchaseAt: paidAt, UploaderSubject: "payer-actor-b", PayerAccountID: stringPointerOrNil(accountA.ID),
	}); err == nil {
		t.Fatal("organization B receipt naming organization A's payer was accepted")
	}

	// Clearing the receiver keeps the payer; a field not named in the update is untouched.
	if err := store.UpdateReceipt(ctxA, ReceiptUpdate{
		ID: uuid.MustParse(receiptID), CategoryID: categoryA.String(),
		EnteredAmount: "100", AmountMinorUnits: "1000", PurchaseAt: paidAt,
		SetReceiverID: true, ReceiverID: nil, Actor: "payer-actor-a",
	}); err != nil {
		t.Fatalf("clear receiver: %v", err)
	}
	cleared, _, err := store.Receipt(ctxA, receiptID)
	if err != nil {
		t.Fatal(err)
	}
	if cleared.ReceiverID != nil || cleared.ReceiverName != nil {
		t.Fatalf("receiver after clear = %v / %v, want null", cleared.ReceiverID, cleared.ReceiverName)
	}
	if cleared.PayerAccountID == nil || *cleared.PayerAccountID != accountA.ID {
		t.Fatalf("payer after receiver-only update = %v, want %s", cleared.PayerAccountID, accountA.ID)
	}

	// A referenced bank account cannot be deleted while a receipt points at it.
	tx, err := database.BeginTx(ctxA, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctxA, `DELETE FROM receipts.bank_accounts WHERE org_id=$1 AND id=$2`, orgA, uuid.MustParse(accountA.ID)); err == nil {
		t.Fatal("deleting a referenced bank account succeeded, want the RESTRICT foreign key to refuse it")
	}
}

func stringPointerOrNil(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// insertPayerAccount creates an active bank account in the test server's
// organization for create requests that record a payment.
func insertPayerAccount(t *testing.T, server receiptTestServer) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := server.db.Exec(`INSERT INTO receipts.bank_accounts(id,org_id,holder_name,bank_name) VALUES($1,$2,'Ali Rezaei','Mellat')`, id, testutil.OrgID); err != nil {
		t.Fatalf("insert payer bank account: %v", err)
	}
	return id
}
