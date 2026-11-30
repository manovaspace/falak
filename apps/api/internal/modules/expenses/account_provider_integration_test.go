package expenses

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestExpenseAccountAndProviderAreOrganizationScoped proves the expense-side
// references at the store boundary: names come back with the row, a expense
// cannot name another organization's account, a cleared reference reads back as
// null without touching the other one, and a referenced account cannot be
// deleted out from under a expense.
func TestExpenseAccountAndProviderAreOrganizationScoped(t *testing.T) {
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
		`INSERT INTO expenses.expense_categories(id,org_id,slug,name_fa,name_en,sort_order) VALUES($1,$2,'account-org-b-category','دسته ب','Category B',1)`,
		categoryB, orgB); err != nil {
		t.Fatalf("insert organization B category: %v", err)
	}

	accountA, err := store.InsertAccount(ctxA, AccountInput{HolderName: "Ali Rezaei", BankName: "Mellat"})
	if err != nil {
		t.Fatalf("insert organization A account: %v", err)
	}
	providerA, err := store.InsertProvider(ctxA, ProviderInput{Name: "Warehouse A"})
	if err != nil {
		t.Fatalf("insert organization A provider: %v", err)
	}

	expenseID := uuid.NewString()
	paidAt := time.Now().UTC()
	if err := store.InsertExpense(ctxA, ExpenseInsert{
		ID: expenseID, CategoryID: categoryA.String(),
		EnteredAmount: "100", AmountMinorUnits: "1000",
		PurchaseAt: paidAt.Add(-time.Hour), UploaderSubject: "account-actor",
		InitialPayment: &ExpensePaymentInsert{EnteredAmount: "50", AmountMinorUnits: "500", Method: "cash", PaidAt: paidAt},
		AccountID:      stringPointerOrNil(accountA.ID),
		ProviderID:     stringPointerOrNil(providerA.ID),
	}); err != nil {
		t.Fatalf("insert expense with account and provider: %v", err)
	}

	got, _, err := store.Expense(ctxA, expenseID)
	if err != nil {
		t.Fatal(err)
	}
	if got.AccountID == nil || *got.AccountID != accountA.ID {
		t.Fatalf("account id = %v, want %s", got.AccountID, accountA.ID)
	}
	if got.AccountName == nil || *got.AccountName != "Ali Rezaei — Mellat" {
		t.Fatalf("account name = %v, want holder and bank joined by an em dash", got.AccountName)
	}
	if got.ProviderID == nil || *got.ProviderID != providerA.ID || got.ProviderName == nil || *got.ProviderName != "Warehouse A" {
		t.Fatalf("provider = %v / %v, want %s / Warehouse A", got.ProviderID, got.ProviderName, providerA.ID)
	}

	list, err := store.ListExpenses(ctxA, ExpenseListQuery{Order: ` ORDER BY r.purchase_at DESC, r.id DESC`, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].AccountName == nil || *list[0].AccountName != "Ali Rezaei — Mellat" || list[0].ProviderName == nil {
		t.Fatalf("list row = %+v, want the account and provider names", list)
	}

	// A expense with neither reference reads back with null names.
	plainID := uuid.NewString()
	if err := store.InsertExpense(ctxA, ExpenseInsert{
		ID: plainID, CategoryID: categoryA.String(), EnteredAmount: "10", AmountMinorUnits: "100",
		PurchaseAt: paidAt, UploaderSubject: "account-actor",
	}); err != nil {
		t.Fatalf("insert expense without references: %v", err)
	}
	plain, _, err := store.Expense(ctxA, plainID)
	if err != nil {
		t.Fatal(err)
	}
	if plain.AccountID != nil || plain.AccountName != nil || plain.ProviderID != nil || plain.ProviderName != nil {
		t.Fatalf("plain expense references = %+v, want all null", plain)
	}

	// Organization B cannot name organization A's account: the composite key
	// has no matching row in its own organization.
	if err := store.InsertExpense(ctxB, ExpenseInsert{
		ID: uuid.NewString(), CategoryID: categoryB.String(), EnteredAmount: "10", AmountMinorUnits: "100",
		PurchaseAt: paidAt, UploaderSubject: "account-actor-b", AccountID: stringPointerOrNil(accountA.ID),
	}); err == nil {
		t.Fatal("organization B expense naming organization A's account was accepted")
	}

	// Clearing the provider keeps the account; a field not named in the update is untouched.
	if err := store.UpdateExpense(ctxA, ExpenseUpdate{
		ID: uuid.MustParse(expenseID), CategoryID: categoryA.String(),
		EnteredAmount: "100", AmountMinorUnits: "1000", PurchaseAt: paidAt,
		SetProviderID: true, ProviderID: nil, Actor: "account-actor-a",
	}); err != nil {
		t.Fatalf("clear provider: %v", err)
	}
	cleared, _, err := store.Expense(ctxA, expenseID)
	if err != nil {
		t.Fatal(err)
	}
	if cleared.ProviderID != nil || cleared.ProviderName != nil {
		t.Fatalf("provider after clear = %v / %v, want null", cleared.ProviderID, cleared.ProviderName)
	}
	if cleared.AccountID == nil || *cleared.AccountID != accountA.ID {
		t.Fatalf("account after provider-only update = %v, want %s", cleared.AccountID, accountA.ID)
	}

	// A referenced account cannot be deleted while a expense points at it.
	tx, err := database.BeginTx(ctxA, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctxA, `DELETE FROM expenses.accounts WHERE org_id=$1 AND id=$2`, orgA, uuid.MustParse(accountA.ID)); err == nil {
		t.Fatal("deleting a referenced account succeeded, want the RESTRICT foreign key to refuse it")
	}
}

func stringPointerOrNil(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// insertAccount creates an active account in the test server's
// organization for create requests that record a payment.
func insertAccount(t *testing.T, server expenseTestServer) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := server.db.Exec(`INSERT INTO expenses.accounts(id,org_id,holder_name,bank_name) VALUES($1,$2,'Ali Rezaei','Mellat')`, id, testutil.OrgID); err != nil {
		t.Fatalf("insert account account: %v", err)
	}
	return id
}

type failingPartySync struct{}

func (failingPartySync) SyncProviderPartyTx(context.Context, *sql.Tx, uuid.UUID, string, *string, *string, bool, string) error {
	return errors.New("injected party sync failure")
}

func (failingPartySync) EnsureAccountHolderPartyTx(context.Context, *sql.Tx, string, string) (uuid.UUID, error) {
	return uuid.Nil, errors.New("injected account holder sync failure")
}

// TestProviderAndAccountWritesRollBackWhenPartySyncFails proves provider and
// account mutations execute party sync inside the same SQL transaction so a
// failing party sync rolls back the expense provider/account write.
func TestProviderAndAccountWritesRollBackWhenPartySyncFails(t *testing.T) {
	base := newExpenseTestServer(t)
	if err := identity.SyncSystemRoles(context.Background(), base.db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	store := newTestExpenseStore(base.db).WithPartySync(failingPartySync{})
	app := newTestApp()
	api := app.Group("/api/v1")
	Handler{
		Store:   store,
		Storage: base.objects,
		Auth:    base.auth,
	}.RegisterRoutes(api)
	s := expenseTestServer{app: app, db: base.db, objects: base.objects, token: base.token, auth: base.auth}

	// Failing provider create returns 500 and must leave 0 provider rows.
	res := s.request(t, http.MethodPost, "/api/v1/providers", `{"name":"Should Roll Back Supplier"}`, fiber.MIMEApplicationJSON)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("POST /api/v1/providers with failing sync = %d, want 500", res.StatusCode)
	}
	var providerCount int
	if err := base.db.QueryRow(`SELECT COUNT(*) FROM expenses.providers WHERE org_id = $1 AND name = $2`,
		testutil.OrgID, "Should Roll Back Supplier").Scan(&providerCount); err != nil {
		t.Fatal(err)
	}
	if providerCount != 0 {
		t.Fatalf("expenses.providers count = %d after failed party sync, want 0 (rollback)", providerCount)
	}

	// Failing provider update also rolls back changes on an existing provider.
	existingProv, err := newTestExpenseStore(base.db).InsertProvider(tenancy.WithOrg(context.Background(), testutil.OrgID), ProviderInput{Name: "Original Synced Name"})
	if err != nil {
		t.Fatal(err)
	}
	patchRes := s.request(t, http.MethodPatch, "/api/v1/providers/"+existingProv.ID, `{"name":"Should Roll Back Rename"}`, fiber.MIMEApplicationJSON)
	_ = patchRes.Body.Close()
	if patchRes.StatusCode != http.StatusInternalServerError {
		t.Fatalf("PATCH /api/v1/providers with failing sync = %d, want 500", patchRes.StatusCode)
	}
	reloadedProv, err := newTestExpenseStore(base.db).Provider(tenancy.WithOrg(context.Background(), testutil.OrgID), uuid.MustParse(existingProv.ID))
	if err != nil {
		t.Fatal(err)
	}
	if reloadedProv.Name != "Original Synced Name" {
		t.Fatalf("provider name after failed sync = %q, want Original Synced Name", reloadedProv.Name)
	}

	// Failing account create returns 500 and must leave 0 account rows.
	accReq := httptest.NewRequest(http.MethodPost, "/api/v1/accounts", strings.NewReader(`{"holder_name":"Rollback Holder","bank_name":"Saman"}`))
	accReq.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	accReq.Header.Set(fiber.HeaderAuthorization, "Bearer "+base.token)
	accRes, err := app.Test(accReq, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = accRes.Body.Close()
	if accRes.StatusCode != http.StatusInternalServerError {
		t.Fatalf("POST /api/v1/accounts with failing sync = %d, want 500", accRes.StatusCode)
	}
	var accountCount int
	if err := base.db.QueryRow(`SELECT COUNT(*) FROM expenses.accounts WHERE org_id = $1 AND holder_name = $2`,
		testutil.OrgID, "Rollback Holder").Scan(&accountCount); err != nil {
		t.Fatal(err)
	}
	if accountCount != 0 {
		t.Fatalf("expenses.accounts count = %d after failed party sync, want 0 (rollback)", accountCount)
	}
}
