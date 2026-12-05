package expenses

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestExpensesAreScopedToOrganization proves the store boundary, not an HTTP
// handler, is what keeps organizations apart. Two organizations own an expense,
// and every read or write made with organization A in context must ignore
// organization B's rows or report them as not found.
func TestExpensesAreScopedToOrganization(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := NewPostgresStore(db, nil)

	orgA := testutil.OrgID
	orgB := uuid.MustParse("b7d4e72c-3f9a-4a94-9c0e-5ab9f63b1d24")
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	// Migration 00003 seeds the category below for the default organization.
	categoryA := uuid.MustParse("c1111111-1111-1111-1111-111111111111")
	categoryB := uuid.New()
	if _, err := db.ExecContext(ctxB,
		`INSERT INTO expenses.expense_categories(id,org_id,slug,name_fa,name_en,sort_order) VALUES($1,$2,$3,'دسته ب','Category B',1)`,
		categoryB, orgB, "org-b-category"); err != nil {
		t.Fatalf("insert organization B category: %v", err)
	}

	expenseA := ExpenseInsert{
		ID: uuid.NewString(), Title: expenseString("organization A expense"), CategoryID: categoryA.String(),
		EnteredAmount: "100", AmountMinorUnits: "1000",
		PurchaseAt: time.Now().UTC().Add(-time.Hour), UploaderSubject: "user-a",
	}
	expenseB := ExpenseInsert{
		ID: uuid.NewString(), Title: expenseString("organization B expense"), CategoryID: categoryB.String(),
		EnteredAmount: "200", AmountMinorUnits: "2000",
		PurchaseAt: time.Now().UTC(), UploaderSubject: "user-b",
		InitialPayment: &ExpensePaymentInsert{
			EnteredAmount: "50", AmountMinorUnits: "500", Method: "cash", PaidAt: time.Now().UTC(),
		},
	}
	insertTenantExpense(t, store, ctxA, expenseA)
	insertTenantExpense(t, store, ctxB, expenseB)

	bDetail, _, err := store.Expense(ctxB, expenseB.ID)
	if err != nil {
		t.Fatalf("load organization B expense: %v", err)
	}
	if len(bDetail.Payments) != 1 {
		t.Fatalf("organization B expense has %d payments, want 1", len(bDetail.Payments))
	}
	paymentB := bDetail.Payments[0]

	if categories, err := store.Categories(ctxA, false); err != nil {
		t.Fatalf("list organization A categories: %v", err)
	} else {
		for _, category := range categories {
			if category.ID == categoryB.String() {
				t.Fatalf("organization A categories include organization B category %s", categoryB)
			}
		}
	}

	total, err := store.CountExpenses(ctxA, ExpenseListFilter{})
	if err != nil {
		t.Fatalf("count organization A expenses: %v", err)
	}
	if total != 1 {
		t.Fatalf("organization A expense total = %d, want 1", total)
	}
	items, err := store.ListExpenses(ctxA, ExpenseListPage{Sort: "newest", PageSize: 10})
	if err != nil {
		t.Fatalf("list organization A expenses: %v", err)
	}
	if len(items) != 1 || items[0].ID != expenseA.ID {
		t.Fatalf("organization A list = %+v, want only %s", items, expenseA.ID)
	}

	if _, _, err := store.Expense(ctxA, expenseB.ID); !errors.Is(err, ErrExpenseNotFound) {
		t.Fatalf("get organization B expense with organization A context error = %v, want ErrExpenseNotFound", err)
	}

	update := ExpenseUpdate{
		ID: uuid.MustParse(expenseB.ID), Title: expenseString("tampered by organization A"),
		CategoryID: categoryA.String(), EnteredAmount: "200", AmountMinorUnits: "2000",
		PurchaseAt: time.Now().UTC(),
	}
	if err := store.UpdateExpense(ctxA, update); !errors.Is(err, ErrExpenseNotFound) {
		t.Fatalf("update organization B expense with organization A context error = %v, want ErrExpenseNotFound", err)
	}
	unchanged, _, err := store.Expense(ctxB, expenseB.ID)
	if err != nil {
		t.Fatalf("reload organization B expense: %v", err)
	}
	if unchanged.Title == nil || *unchanged.Title != "organization B expense" {
		t.Fatalf("organization B expense title = %v, want it unchanged", unchanged.Title)
	}

	if _, err := store.VoidPayment(ctxA, expenseB.ID, paymentB.ID, "user-a", "cross-organization void"); !errors.Is(err, ErrPaymentNotFound) {
		t.Fatalf("void organization B payment with organization A context error = %v, want ErrPaymentNotFound", err)
	}
	afterVoid, _, err := store.Expense(ctxB, expenseB.ID)
	if err != nil {
		t.Fatalf("reload organization B expense after void attempt: %v", err)
	}
	if len(afterVoid.Payments) != 1 || afterVoid.Payments[0].VoidedAt != nil {
		t.Fatalf("organization B payment changed after organization A void attempt: %+v", afterVoid.Payments)
	}

	if _, err := store.RecordPayment(ctxA, PaymentRecord{
		ExpenseID: expenseB.ID, EnteredAmount: "1", AmountMinorUnits: "10", Method: "cash",
		PaidAt: time.Now().UTC(), ActorSubject: "user-a",
	}); !errors.Is(err, ErrExpenseNotFound) {
		t.Fatalf("record payment against organization B expense with organization A context error = %v, want ErrExpenseNotFound", err)
	}

	stream, err := store.ExportExpenses(ctxA, ExpenseExportQuery{Scope: SiteScopeFilter{}})
	if err != nil {
		t.Fatalf("export organization A expenses: %v", err)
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
		t.Fatalf("organization A export has %d rows, want header plus one expense", len(rows))
	}
	if rows[1][0] != expenseA.ID {
		t.Fatalf("organization A export returned expense %s, want %s", rows[1][0], expenseA.ID)
	}
	for _, row := range rows[1:] {
		if row[0] == expenseB.ID {
			t.Fatalf("organization A export leaked organization B expense %s", expenseB.ID)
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

	orgA := testutil.OrgID
	orgB := uuid.MustParse("b7d4e72c-3f9a-4a94-9c0e-5ab9f63b1d24")
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	categoryB := uuid.New()
	if _, err := db.ExecContext(ctxB,
		`INSERT INTO expenses.expense_categories(id,org_id,slug,name_fa,name_en,sort_order) VALUES($1,$2,$3,'دسته ب','Category B',1)`,
		categoryB, orgB, "org-b-idempotency-category"); err != nil {
		t.Fatalf("insert organization B category: %v", err)
	}

	expenseA := ExpenseInsert{
		ID: uuid.NewString(), Title: expenseString("organization A expense"), CategoryID: "c1111111-1111-1111-1111-111111111111",
		EnteredAmount: "100", AmountMinorUnits: "1000",
		PurchaseAt: time.Now().UTC().Add(-time.Hour), UploaderSubject: "user-a",
	}
	expenseB := ExpenseInsert{
		ID: uuid.NewString(), Title: expenseString("organization B expense"), CategoryID: categoryB.String(),
		EnteredAmount: "200", AmountMinorUnits: "2000",
		PurchaseAt: time.Now().UTC(), UploaderSubject: "user-b",
	}
	insertTenantExpense(t, store, ctxA, expenseA)
	insertTenantExpense(t, store, ctxB, expenseB)

	const sharedKey = "same-key-in-two-organizations"
	paymentA, err := store.RecordPayment(ctxA, PaymentRecord{
		ExpenseID: expenseA.ID, EnteredAmount: "1", AmountMinorUnits: "10", Method: "cash",
		PaidAt: time.Now().UTC(), ActorSubject: "user-a", IdempotencyKey: sharedKey,
	})
	if err != nil {
		t.Fatalf("record organization A payment: %v", err)
	}
	paymentB, err := store.RecordPayment(ctxB, PaymentRecord{
		ExpenseID: expenseB.ID, EnteredAmount: "1", AmountMinorUnits: "10", Method: "cash",
		PaidAt: time.Now().UTC(), ActorSubject: "user-b", IdempotencyKey: sharedKey,
	})
	if err != nil {
		t.Fatalf("record organization B payment: %v", err)
	}
	if paymentA.ID == paymentB.ID {
		t.Fatalf("organizations shared payment id %s", paymentA.ID)
	}
	if paymentA.ExpenseID != expenseA.ID || paymentB.ExpenseID != expenseB.ID {
		t.Fatalf("payments resolved to wrong expenses: %+v %+v", paymentA, paymentB)
	}

	var rows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM expenses.payments WHERE idempotency_key=$1`, sharedKey).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 2 {
		t.Fatalf("payments with shared key = %d, want one per organization", rows)
	}
}

func insertTenantExpense(t *testing.T, store *PostgresStore, ctx context.Context, insert ExpenseInsert) {
	t.Helper()
	if err := store.InsertExpense(ctx, insert); err != nil {
		t.Fatalf("insert expense %s: %v", insert.ID, err)
	}
}

func expenseString(value string) *string { return &value }
