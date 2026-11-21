package expenses

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestAccountAndProviderSummaryAndExpenseFilters checks the one-row reads with
// their expense summary and the account_id and provider_id list filters on a
// fixture with a partial payment, a voided payment, a fully paid expense and an
// unpaid expense.
func TestAccountAndProviderSummaryAndExpenseFilters(t *testing.T) {
	server := newExpenseTestServer(t)
	store := newTestExpenseStore(server.db)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	categoryID := "c1111111-1111-1111-1111-111111111111"
	paidAt := time.Now().UTC().Truncate(time.Second)

	accountA, err := store.InsertAccount(ctx, AccountInput{HolderName: "Ali Rezaei", BankName: "Mellat"})
	if err != nil {
		t.Fatal(err)
	}
	accountB, err := store.InsertAccount(ctx, AccountInput{HolderName: "Sara Karimi", BankName: "Saman"})
	if err != nil {
		t.Fatal(err)
	}
	accountEmpty, err := store.InsertAccount(ctx, AccountInput{HolderName: "Unused", BankName: "Melli"})
	if err != nil {
		t.Fatal(err)
	}
	providerP, err := store.InsertProvider(ctx, ProviderInput{Name: "Warehouse"})
	if err != nil {
		t.Fatal(err)
	}
	providerQ, err := store.InsertProvider(ctx, ProviderInput{Name: "Courier"})
	if err != nil {
		t.Fatal(err)
	}

	insert := func(entered, minor string, paid *ExpensePaymentInsert, account, provider string) string {
		t.Helper()
		id := uuid.NewString()
		if err := store.InsertExpense(ctx, ExpenseInsert{
			ID: id, CategoryID: categoryID, EnteredAmount: entered, AmountMinorUnits: minor,
			PurchaseAt: paidAt.Add(-time.Hour), UploaderSubject: "summary-actor",
			InitialPayment: paid, AccountID: stringPointerOrNil(account), ProviderID: stringPointerOrNil(provider),
		}); err != nil {
			t.Fatalf("insert expense: %v", err)
		}
		return id
	}

	// E1: 100 entered, 50 paid: remaining 500 minor units.
	insert("100", "1000", &ExpensePaymentInsert{EnteredAmount: "50", AmountMinorUnits: "500", Method: "cash", PaidAt: paidAt}, accountA.ID, providerP.ID)
	// E2: 200 entered, 50 paid, then 30 paid and voided: paid 500, remaining 1500.
	e2 := insert("200", "2000", &ExpensePaymentInsert{EnteredAmount: "50", AmountMinorUnits: "500", Method: "cash", PaidAt: paidAt}, accountA.ID, providerP.ID)
	voided, err := store.RecordPayment(ctx, PaymentRecord{
		ExpenseID: e2, EnteredAmount: "30", AmountMinorUnits: "300", Method: "cash", PaidAt: paidAt,
		ActorSubject: "summary-actor", IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("record payment: %v", err)
	}
	if _, err := store.VoidPayment(ctx, e2, voided.ID, "summary-actor", "entered twice"); err != nil {
		t.Fatalf("void payment: %v", err)
	}
	// E3: 10 entered, fully paid: remaining 0, not unpaid.
	insert("10", "100", &ExpensePaymentInsert{EnteredAmount: "10", AmountMinorUnits: "100", Method: "cash", PaidAt: paidAt}, accountA.ID, providerQ.ID)
	// E4: 40 entered, no payment, account B and provider P.
	insert("40", "400", nil, accountB.ID, providerP.ID)

	type summaryWant struct {
		count, unpaid                         float64
		totalMinor, paidMinor, remainingMinor string
		paidEntered, remainingEntered         string
	}
	check := func(name string, summary map[string]any, want summaryWant) {
		t.Helper()
		if got := summary["expense_count"]; got != want.count {
			t.Fatalf("%s expense_count = %v, want %v", name, got, want.count)
		}
		if got := summary["unpaid_count"]; got != want.unpaid {
			t.Fatalf("%s unpaid_count = %v, want %v", name, got, want.unpaid)
		}
		for key, value := range map[string]string{
			"total_minor_units":        want.totalMinor,
			"paid_minor_units":         want.paidMinor,
			"remaining_minor_units":    want.remainingMinor,
			"paid_entered_amount":      want.paidEntered,
			"remaining_entered_amount": want.remainingEntered,
		} {
			if got := summary[key]; got != value {
				t.Fatalf("%s %s = %v, want %s", name, key, got, value)
			}
		}
		if got, _ := summary["total_entered_amount"].(string); got == "" {
			t.Fatalf("%s total_entered_amount is empty", name)
		}
	}

	// Account A: E1, E2 and E3.
	accountBody := getJSONObject(t, server, "/api/v1/accounts/"+accountA.ID, http.StatusOK)
	if accountBody["id"] != accountA.ID || accountBody["holder_name"] != "Ali Rezaei" || accountBody["bank_name"] != "Mellat" {
		t.Fatalf("account read = %v, want the account fields", accountBody)
	}
	check("account A", accountBody["summary"].(map[string]any), summaryWant{
		count: 3, unpaid: 2, totalMinor: "3100", paidMinor: "1100", remainingMinor: "2000",
		paidEntered: "110", remainingEntered: "200",
	})

	// Provider P: E1, E2 and E4.
	providerBody := getJSONObject(t, server, "/api/v1/providers/"+providerP.ID, http.StatusOK)
	if providerBody["id"] != providerP.ID || providerBody["name"] != "Warehouse" {
		t.Fatalf("provider read = %v, want the provider fields", providerBody)
	}
	check("provider P", providerBody["summary"].(map[string]any), summaryWant{
		count: 3, unpaid: 3, totalMinor: "3400", paidMinor: "1000", remainingMinor: "2400",
		paidEntered: "100", remainingEntered: "240",
	})

	// Provider Q: E3 only, fully paid.
	check("provider Q", getJSONObject(t, server, "/api/v1/providers/"+providerQ.ID, http.StatusOK)["summary"].(map[string]any), summaryWant{
		count: 1, unpaid: 0, totalMinor: "100", paidMinor: "100", remainingMinor: "0",
		paidEntered: "10", remainingEntered: "0",
	})

	// An account with no expenses reads as zeros, not as an error.
	check("empty account", getJSONObject(t, server, "/api/v1/accounts/"+accountEmpty.ID, http.StatusOK)["summary"].(map[string]any), summaryWant{
		count: 0, unpaid: 0, totalMinor: "0", paidMinor: "0", remainingMinor: "0",
		paidEntered: "0", remainingEntered: "0",
	})

	// Errors: a non-UUID is invalid_id, a missing row is the not-found code.
	assertErrorCode(t, server, "/api/v1/accounts/not-a-uuid", http.StatusBadRequest, "invalid_id")
	assertErrorCode(t, server, "/api/v1/providers/not-a-uuid", http.StatusBadRequest, "invalid_id")
	assertErrorCode(t, server, "/api/v1/accounts/"+uuid.NewString(), http.StatusNotFound, "account_not_found")
	assertErrorCode(t, server, "/api/v1/providers/"+uuid.NewString(), http.StatusNotFound, "provider_not_found")

	// List filters: account A has E1, E2, E3; provider P has E1, E2, E4; both: E1, E2.
	assertExpenseTotal(t, server, "/api/v1/expenses?account_id="+accountA.ID, 3)
	assertExpenseTotal(t, server, "/api/v1/expenses?provider_id="+providerP.ID, 3)
	assertExpenseTotal(t, server, "/api/v1/expenses?account_id="+accountA.ID+"&provider_id="+providerP.ID, 2)
	assertExpenseTotal(t, server, "/api/v1/expenses?account_id="+accountEmpty.ID, 0)
	assertErrorCode(t, server, "/api/v1/expenses?account_id=not-a-uuid", http.StatusBadRequest, "invalid_filter")
	assertErrorCode(t, server, "/api/v1/expenses?provider_id=not-a-uuid", http.StatusBadRequest, "invalid_filter")
}

func getJSONObject(t *testing.T, server expenseTestServer, path string, wantStatus int) map[string]any {
	t.Helper()
	response := server.request(t, http.MethodGet, path, "", "")
	body, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != wantStatus {
		t.Fatalf("GET %s = %d %s, want %d", path, response.StatusCode, body, wantStatus)
	}
	var value map[string]any
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatalf("GET %s body %s: %v", path, body, err)
	}
	return value
}

func assertErrorCode(t *testing.T, server expenseTestServer, path string, wantStatus int, wantCode string) {
	t.Helper()
	response := server.request(t, http.MethodGet, path, "", "")
	body, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != wantStatus {
		t.Fatalf("GET %s = %d %s, want %d", path, response.StatusCode, body, wantStatus)
	}
	var envelope struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("GET %s body %s: %v", path, body, err)
	}
	if envelope.Error != wantCode {
		t.Fatalf("GET %s error = %q, want %q", path, envelope.Error, wantCode)
	}
}

func assertExpenseTotal(t *testing.T, server expenseTestServer, path string, want float64) {
	t.Helper()
	body := getJSONObject(t, server, path, http.StatusOK)
	if got := body["total"]; got != want {
		t.Fatalf("GET %s total = %v, want %v", path, got, want)
	}
}
