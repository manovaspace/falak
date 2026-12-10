package expenses

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/orbit-auth/authorization"
)

type moneyGapsFakeStore struct {
	fakeExpenseStore

	listCreditAllocsFn    func(ctx context.Context, entryID uuid.UUID) ([]CreditAllocation, error)
	createCreditAllocFn   func(ctx context.Context, creditEntryID, targetEntryID uuid.UUID, amountMinorUnits int64, actor string) (CreditAllocation, error)
	replaceInstallmentsFn func(ctx context.Context, entryID uuid.UUID, inputs []EntryInstallmentInput) ([]EntryInstallment, error)
	listPartyBalancesFn   func(ctx context.Context, filter PartyBalanceFilter) ([]PartyBalance, string, error)
	entryFn               func(ctx context.Context, id string) (Entry, error)
	insertEntryFn         func(ctx context.Context, insert EntryInsert) error
}

func (s moneyGapsFakeStore) ListEntryCreditAllocations(ctx context.Context, entryID uuid.UUID) ([]CreditAllocation, error) {
	return s.listCreditAllocsFn(ctx, entryID)
}

func (s moneyGapsFakeStore) CreateCreditAllocation(ctx context.Context, creditEntryID, targetEntryID uuid.UUID, amountMinorUnits int64, actor string) (CreditAllocation, error) {
	return s.createCreditAllocFn(ctx, creditEntryID, targetEntryID, amountMinorUnits, actor)
}

func (s moneyGapsFakeStore) ReplaceEntryInstallments(ctx context.Context, entryID uuid.UUID, inputs []EntryInstallmentInput) ([]EntryInstallment, error) {
	return s.replaceInstallmentsFn(ctx, entryID, inputs)
}

func (s moneyGapsFakeStore) ListPartyBalances(ctx context.Context, filter PartyBalanceFilter) ([]PartyBalance, string, error) {
	return s.listPartyBalancesFn(ctx, filter)
}

func (s moneyGapsFakeStore) Entry(ctx context.Context, id string) (Entry, error) {
	if s.entryFn != nil {
		return s.entryFn(ctx, id)
	}
	return Entry{}, ErrExpenseNotFound
}

func (s moneyGapsFakeStore) InsertEntry(ctx context.Context, insert EntryInsert) error {
	if s.insertEntryFn != nil {
		return s.insertEntryFn(ctx, insert)
	}
	return nil
}

func newMoneyGapsTestApp(store Store, perms ...authorization.Permission) *fiber.App {
	app := newTestApp()
	permSet := make(map[authorization.Permission]bool, len(perms))
	for _, p := range perms {
		permSet[p] = true
	}
	auth := testScopedAuthenticator(uuid.New(), fakeSiteScopeChecker{
		checkFn: func(_ context.Context, _ authorization.Principal, perm authorization.Permission, _ authorization.Resource) (authorization.Decision, error) {
			return authorization.Decision{Allowed: permSet[perm]}, nil
		},
		allowedScopesFn: func(_ context.Context, _ authorization.Principal, perm authorization.Permission, _ string) (bool, []string, error) {
			return permSet[perm], nil, nil
		},
	})
	handler := Handler{Store: store, Auth: auth}
	handler.RegisterRoutes(app.Group("/api/v1"))
	return app
}

func doMoneyGapsReq(t *testing.T, app *fiber.App, method, path, body string) *http.Response {
	t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Authorization", "Bearer test")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestNormalizeReferenceNoAndDuplicateMapping(t *testing.T) {
	// nil and whitespace-only normalize to nil.
	if got, err := normalizeReferenceNo(nil); err != nil || got != nil {
		t.Fatalf("nil input: got=(%v, %v), want=(nil, nil)", got, err)
	}
	blank := "   \t  "
	if got, err := normalizeReferenceNo(&blank); err != nil || got != nil {
		t.Fatalf("blank input: got=(%v, %v), want=(nil, nil)", got, err)
	}

	// Trims surrounding whitespace.
	padded := "  INV-1405-009  "
	got, err := normalizeReferenceNo(&padded)
	if err != nil || got == nil || *got != "INV-1405-009" {
		t.Fatalf("padded input: got=(%v, %v), want=INV-1405-009", got, err)
	}

	// Exactly 120 Persian runes is valid.
	persian120 := strings.Repeat("ش", 120)
	if got, err := normalizeReferenceNo(&persian120); err != nil || got == nil || len([]rune(*got)) != 120 {
		t.Fatalf("120 runes: got=(len=%v, err=%v), want 120", got, err)
	}

	// 121 runes is rejected with 400 expense_invalid_reference_no.
	tooLong := strings.Repeat("ش", 121)
	if _, err := normalizeReferenceNo(&tooLong); err == nil {
		t.Fatalf("expected error for 121 runes, got nil")
	} else {
		f, ok := err.(*apierr.Failure)
		if !ok || f.Status != fiber.StatusBadRequest || f.Code != apierr.ExpenseInvalidReferenceNo {
			t.Fatalf("121 runes error = %#v, want 400 %s", err, apierr.ExpenseInvalidReferenceNo)
		}
	}

	// PG 23505 on expenses_org_counterparty_reference_no_uq maps to 409 duplicate_reference_no.
	pgErr := &pgconn.PgError{Code: "23505", ConstraintName: "expenses_org_counterparty_reference_no_uq"}
	if !isDuplicateReferenceNoError(pgErr) {
		t.Fatalf("expected isDuplicateReferenceNoError to match constraint")
	}
	httpErr := paymentError(ErrDuplicateReferenceNo, "fallback")
	f, ok := httpErr.(*apierr.Failure)
	if !ok || f.Status != fiber.StatusConflict || f.Code != apierr.DuplicateReferenceNo {
		t.Fatalf("paymentError(ErrDuplicateReferenceNo) = %#v, want 409 %s", httpErr, apierr.DuplicateReferenceNo)
	}
}

func TestValidateAndDeriveInstallmentsFIFO(t *testing.T) {
	// Sum mismatch returns 400 expense_installments_invalid.
	_, err := validateInstallments([]EntryInstallmentInput{
		{InstallmentNo: 1, DueOn: "2026-05-01", AmountMinorUnits: "4000"},
		{InstallmentNo: 2, DueOn: "2026-06-01", AmountMinorUnits: "5000"},
	}, "10000")
	if err == nil {
		t.Fatalf("expected sum mismatch error")
	}
	if f, ok := err.(*apierr.Failure); !ok || f.Status != fiber.StatusBadRequest || f.Code != apierr.ExpenseInstallmentsInvalid {
		t.Fatalf("sum mismatch err = %#v, want 400 %s", err, apierr.ExpenseInstallmentsInvalid)
	}

	// Duplicate installment_no rejected.
	_, err = validateInstallments([]EntryInstallmentInput{
		{InstallmentNo: 1, DueOn: "2026-05-01", AmountMinorUnits: "5000"},
		{InstallmentNo: 1, DueOn: "2026-06-01", AmountMinorUnits: "5000"},
	}, "10000")
	if err == nil {
		t.Fatalf("expected duplicate installment_no error")
	}

	// Valid schedule out of order is sorted by installment_no.
	note := "قسط اول"
	validated, err := validateInstallments([]EntryInstallmentInput{
		{InstallmentNo: 2, DueOn: "2026-06-01", AmountMinorUnits: "6000"},
		{InstallmentNo: 1, DueOn: "2026-05-01", AmountMinorUnits: "4000", Note: &note},
	}, "10000")
	if err != nil {
		t.Fatalf("valid installments failed: %v", err)
	}
	if len(validated) != 2 || validated[0].InstallmentNo != 1 || validated[1].InstallmentNo != 2 {
		t.Fatalf("unexpected sorted installments: %+v", validated)
	}

	// FIFO derivation across 4 installments with 5500 paid on 2026-05-15:
	// #1 (4000, due 2026-05-01) -> paid (4000/0)
	// #2 (3000, due 2026-05-10) -> overdue (1500/1500, past due_on 2026-05-10 < 2026-05-15)
	// #3 (2000, due 2026-05-20) -> unpaid (0/2000, future due_on)
	// #4 (1000, due 2026-05-05) -> overdue (0/1000, past due_on)
	derived := deriveInstallments([]EntryInstallment{
		{ID: "1", InstallmentNo: 1, DueOn: "2026-05-01", AmountMinorUnits: "4000"},
		{ID: "2", InstallmentNo: 2, DueOn: "2026-05-10", AmountMinorUnits: "3000"},
		{ID: "3", InstallmentNo: 3, DueOn: "2026-05-20", AmountMinorUnits: "2000"},
		{ID: "4", InstallmentNo: 4, DueOn: "2026-05-05", AmountMinorUnits: "1000"},
	}, "5500", "2026-05-15")

	want := []struct {
		paid   string
		rem    string
		status string
	}{
		{"4000", "0", "paid"},
		{"1500", "1500", "overdue"},
		{"0", "2000", "unpaid"},
		{"0", "1000", "overdue"},
	}
	for i, w := range want {
		if derived[i].PaidMinorUnits != w.paid || derived[i].RemainingMinorUnits != w.rem || derived[i].Status != w.status {
			t.Fatalf("inst[%d] = (%s, %s, %s), want (%s, %s, %s)",
				i, derived[i].PaidMinorUnits, derived[i].RemainingMinorUnits, derived[i].Status, w.paid, w.rem, w.status)
		}
	}

	// Partial status when due_on >= todayTehran.
	partialOnly := deriveInstallments([]EntryInstallment{
		{ID: "1", InstallmentNo: 1, DueOn: "2026-05-15", AmountMinorUnits: "4000"},
	}, "1000", "2026-05-15")
	if partialOnly[0].Status != "partial" {
		t.Fatalf("due today partial status = %s, want partial", partialOnly[0].Status)
	}
}

func TestCreditAllocationsHTTPValidationAndConflicts(t *testing.T) {
	creditID := uuid.New()
	targetID := uuid.New()
	store := moneyGapsFakeStore{
		entryFn: func(_ context.Context, id string) (Entry, error) {
			return Entry{ID: id, RecordStatus: "posted", UploaderSubject: "user-1"}, nil
		},
		listCreditAllocsFn: func(_ context.Context, entryID uuid.UUID) ([]CreditAllocation, error) {
			return []CreditAllocation{{
				ID:               uuid.NewString(),
				CreditEntryID:    creditID.String(),
				TargetEntryID:    targetID.String(),
				AmountMinorUnits: "2500",
				CreatedAt:        time.Now().UTC(),
			}}, nil
		},
		createCreditAllocFn: func(_ context.Context, cID, tID uuid.UUID, amt int64, _ string) (CreditAllocation, error) {
			if amt == 9999 {
				return CreditAllocation{}, ErrCreditAllocationExceedsBalance
			}
			if amt == 8888 {
				return CreditAllocation{}, ErrCreditAllocationExists
			}
			return CreditAllocation{
				ID:               uuid.NewString(),
				CreditEntryID:    cID.String(),
				TargetEntryID:    tID.String(),
				AmountMinorUnits: "2500",
				CreatedAt:        time.Now().UTC(),
			}, nil
		},
	}
	app := newMoneyGapsTestApp(store, identity.PermFinanceEntriesRead, identity.PermFinancePaymentsRecord)

	// Invalid amount -> 400
	res := doMoneyGapsReq(t, app, http.MethodPost, "/api/v1/entries/"+creditID.String()+"/credit-allocations",
		`{"target_entry_id":"`+targetID.String()+`","amount_minor_units":"0"}`)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("zero amount status = %d, want 400", res.StatusCode)
	}

	// Exceeds remaining -> 409 credit_allocation_exceeds_remaining
	res = doMoneyGapsReq(t, app, http.MethodPost, "/api/v1/entries/"+creditID.String()+"/credit-allocations",
		`{"target_entry_id":"`+targetID.String()+`","amount_minor_units":"9999"}`)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("exceeds remaining status = %d, want 409", res.StatusCode)
	}

	// Duplicate -> 409 credit_allocation_exists
	res = doMoneyGapsReq(t, app, http.MethodPost, "/api/v1/entries/"+creditID.String()+"/credit-allocations",
		`{"target_entry_id":"`+targetID.String()+`","amount_minor_units":"8888"}`)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate status = %d, want 409", res.StatusCode)
	}

	// Happy path POST -> 201, GET -> 200
	res = doMoneyGapsReq(t, app, http.MethodPost, "/api/v1/entries/"+creditID.String()+"/credit-allocations",
		`{"target_entry_id":"`+targetID.String()+`","amount_minor_units":"2500"}`)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create credit allocation status = %d, want 201", res.StatusCode)
	}

	getRes := doMoneyGapsReq(t, app, http.MethodGet, "/api/v1/entries/"+creditID.String()+"/credit-allocations", "")
	if getRes.StatusCode != http.StatusOK {
		t.Fatalf("list credit allocations status = %d, want 200", getRes.StatusCode)
	}
}

func TestPartyBalancesPayrollScopeHTTP(t *testing.T) {
	var seenExclude bool
	store := moneyGapsFakeStore{
		listPartyBalancesFn: func(_ context.Context, filter PartyBalanceFilter) ([]PartyBalance, string, error) {
			seenExclude = filter.ExcludePayroll
			return []PartyBalance{{
				CounterpartyPartyID:  uuid.NewString(),
				PayableMinorUnits:    "100000",
				ReceivableMinorUnits: "25000",
				UnappliedCreditUnits: "25000",
				CurrentMinorUnits:    "60000",
				Days1To30MinorUnits:  "40000",
				Days31To60MinorUnits: "0",
				Days61To90MinorUnits: "0",
				Days90PlusMinorUnits: "0",
			}}, "2026-12-10", nil
		},
	}

	// Without people.payroll.read -> ExcludePayroll must be true (#642).
	appNoPayroll := newMoneyGapsTestApp(store, identity.PermFinanceEntriesRead)
	res := doMoneyGapsReq(t, appNoPayroll, http.MethodGet, "/api/v1/expenses/party-balances", "")
	if res.StatusCode != http.StatusOK || !seenExclude {
		t.Fatalf("without payroll perm: status=%d excludePayroll=%t, want 200 true", res.StatusCode, seenExclude)
	}
	var payload struct {
		AsOf  string         `json:"as_of"`
		Items []PartyBalance `json:"items"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.AsOf != "2026-12-10" || len(payload.Items) != 1 || payload.Items[0].PayableMinorUnits != "100000" || payload.Items[0].ReceivableMinorUnits != "25000" {
		t.Fatalf("unexpected payload: %+v", payload)
	}

	// With people.payroll.read -> ExcludePayroll must be false.
	appWithPayroll := newMoneyGapsTestApp(store, identity.PermFinanceEntriesRead, identity.PermPeoplePayrollRead)
	res = doMoneyGapsReq(t, appWithPayroll, http.MethodGet, "/api/v1/expenses/party-balances", "")
	if res.StatusCode != http.StatusOK || seenExclude {
		t.Fatalf("with payroll perm: status=%d excludePayroll=%t, want 200 false", res.StatusCode, seenExclude)
	}
}
