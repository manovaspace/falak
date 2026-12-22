package people

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// permTokenVerifier accepts any bearer token for one subject and organization.
type permTokenVerifier struct{ subject, org string }

func (v permTokenVerifier) ParseAccessToken(string) (*orbittoken.AccessClaims, error) {
	return &orbittoken.AccessClaims{Subject: v.subject, OrgID: v.org}, nil
}

type permRoles struct{}

func (permRoles) Roles(context.Context, string) ([]authorization.Role, error) {
	return []authorization.Role{identity.RoleAdmin}, nil
}

// permChecker grants exactly the permissions in granted, org-wide.
type permChecker struct {
	granted map[authorization.Permission]bool
}

func (c permChecker) Check(_ context.Context, _ authorization.Principal, perm authorization.Permission, _ authorization.Resource) (authorization.Decision, error) {
	return authorization.Decision{Allowed: c.granted[perm]}, nil
}

func (c permChecker) AllowedScopes(_ context.Context, _ authorization.Principal, perm authorization.Permission, _ string) (bool, []string, error) {
	return c.granted[perm], nil, nil
}

// fakePayslips answers every payslip call with fixed results, so the handler's
// permission and mapping behaviour is what the test sees.
type fakePayslips struct {
	generated int
	// generateErr is what GeneratePayslips returns instead of a result.
	generateErr error
	voidErr     error
	lastVoid    string
	// paid makes GetPayslip return a paid payslip; reversed is what a payment reversal returns.
	paid     bool
	reversed Payslip
	// result, when set, is what an edit or a money action returns instead of its default.
	result *Payslip
}

// answer returns result when a test set it, and fallback otherwise.
func (f *fakePayslips) answer(fallback Payslip) Payslip {
	if f.result != nil {
		return *f.result
	}
	return fallback
}

func (f *fakePayslips) GeneratePayslips(_ context.Context, period, _ string) (GenerateResult, error) {
	f.generated++
	if f.generateErr != nil {
		return GenerateResult{}, f.generateErr
	}
	return GenerateResult{Period: period, Created: 1, StaleDrafts: []string{}}, nil
}

func (f *fakePayslips) ListPayslips(context.Context, string) ([]Payslip, error) {
	return []Payslip{{ID: uuid.New(), Period: "1405-08", EmployeeID: "emp-1", Status: PayslipDraft, NetMinor: 10}}, nil
}

func (f *fakePayslips) GetPayslip(context.Context, uuid.UUID) (Payslip, error) {
	if f.paid {
		paymentID := uuid.New()
		return Payslip{ID: uuid.New(), Period: "1405-08", EmployeeID: "emp-1", Status: PayslipPaid, FinancePaymentID: &paymentID, NetMinor: 10}, nil
	}
	return Payslip{ID: uuid.New(), Period: "1405-08", EmployeeID: "emp-1", Status: PayslipDraft, NetMinor: 10, Lines: []PayslipLine{{Position: 1, Kind: LineBase, Code: "base", AmountMinor: 10}}}, nil
}

func (f *fakePayslips) UpdatePayslipNote(context.Context, uuid.UUID, int64, *string, string) (Payslip, error) {
	if f.result == nil {
		return Payslip{}, ErrPayslipNotDraft
	}
	return *f.result, nil
}

func (f *fakePayslips) ApprovePayslip(context.Context, uuid.UUID, int64, string) (Payslip, error) {
	return f.answer(Payslip{Status: PayslipApproved}), nil
}

func (f *fakePayslips) PayPayslip(context.Context, uuid.UUID, int64, uuid.UUID, string, string) (Payslip, error) {
	return f.answer(Payslip{Status: PayslipPaid}), nil
}

// allowAllGate lets every finance permission pass, so the route tests see the
// handler's own permission and mapping behaviour.
type allowAllGate struct{}

func (allowAllGate) CheckEntryPermission(context.Context, authorization.Permission) error { return nil }

func (allowAllGate) CheckPayslipPayment(context.Context, uuid.UUID, int64, string) error { return nil }

func (allowAllGate) CheckPayslipPaymentVoid(context.Context, uuid.UUID) error { return nil }

func (f *fakePayslips) VoidPayslipPayment(_ context.Context, _ uuid.UUID, _ int64, reason, _ string) (Payslip, error) {
	f.lastVoid = reason
	return f.reversed, f.voidErr
}

func (f *fakePayslips) VoidPayslip(_ context.Context, _ uuid.UUID, _ int64, reason, _ string) (Payslip, error) {
	f.lastVoid = reason
	return f.answer(Payslip{}), f.voidErr
}

func payslipApp(granted ...authorization.Permission) (*fiber.App, *fakePayslips) {
	org := uuid.New()
	perms := map[authorization.Permission]bool{}
	for _, perm := range granted {
		perms[perm] = true
	}
	auth := identity.Authenticator{
		Verifier:    permTokenVerifier{subject: "manager", org: org.String()},
		Repository:  identity.Repository{Roles: permRoles{}},
		Authorizer:  permChecker{granted: perms},
		FallbackOrg: org,
	}
	fake := &fakePayslips{}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{Store: &fakeStore{}, Payslips: fake, PaymentGate: allowAllGate{}, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
	return app, fake
}

func payslipRequest(t *testing.T, app *fiber.App, method, path, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer tok")
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(raw)
}

// A member without people.payroll.read gets no amounts: every payslip read is
// refused. The checker here does not expand implications, so manage alone is
// the same as no read permission.
func TestPayslipReadsNeedPayrollRead(t *testing.T) {
	for _, granted := range [][]authorization.Permission{nil, {identity.PermPeopleManage}} {
		app, _ := payslipApp(granted...)
		status, body := payslipRequest(t, app, http.MethodGet, "/api/v1/people/payslips?period=1405-08", "")
		if status != http.StatusForbidden || strings.Contains(body, "net_minor_units") {
			t.Fatalf("list with %v = %d %s", granted, status, body)
		}
		status, body = payslipRequest(t, app, http.MethodGet, "/api/v1/people/payslips/"+uuid.NewString(), "")
		if status != http.StatusForbidden || strings.Contains(body, "net_minor_units") {
			t.Fatalf("detail with %v = %d %s", granted, status, body)
		}
	}
}

func TestPayslipReadsWithPayrollRead(t *testing.T) {
	app, _ := payslipApp(identity.PermPeoplePayrollRead)
	status, body := payslipRequest(t, app, http.MethodGet, "/api/v1/people/payslips?period=1405-08", "")
	if status != http.StatusOK || !strings.Contains(body, `"net_minor_units":"10"`) || !strings.Contains(body, `"currency":"IRR"`) {
		t.Fatalf("list = %d %s", status, body)
	}
	status, body = payslipRequest(t, app, http.MethodGet, "/api/v1/people/payslips?period=1405-13", "")
	if status != http.StatusBadRequest {
		t.Fatalf("bad period = %d %s", status, body)
	}
}

func TestPayslipWritesNeedPeopleManage(t *testing.T) {
	app, fake := payslipApp(identity.PermPeoplePayrollRead)
	status, _ := payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/generate", `{"period":"1405-08"}`)
	if status != http.StatusForbidden || fake.generated != 0 {
		t.Fatalf("generate with payroll.read only = %d, generated %d", status, fake.generated)
	}

	app, fake = payslipApp(identity.PermPeopleManage, identity.PermPeoplePayrollRead)
	status, body := payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/generate", `{"period":"1405-08"}`)
	if status != http.StatusOK || fake.generated != 1 || !strings.Contains(body, `"created":1`) {
		t.Fatalf("generate = %d %s", status, body)
	}
	status, body = payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/generate", `{"period":"11"}`)
	if status != http.StatusBadRequest {
		t.Fatalf("generate with a bad period = %d %s", status, body)
	}
}

func TestPayslipVoidNeedsAReason(t *testing.T) {
	app, fake := payslipApp(identity.PermPeopleManage, identity.PermPeoplePayrollRead)
	id := uuid.NewString()
	status, body := payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/"+id+"/void", `{"version":1,"reason":"   "}`)
	if status != http.StatusBadRequest || !strings.Contains(body, "reason_required") {
		t.Fatalf("void without a reason = %d %s", status, body)
	}
	status, _ = payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/"+id+"/void", `{"version":1,"reason":"entered twice"}`)
	if status != http.StatusOK || fake.lastVoid != "entered twice" {
		t.Fatalf("void = %d, reason %q", status, fake.lastVoid)
	}
}

func TestPayslipStoreErrorsMapToStatuses(t *testing.T) {
	app, fake := payslipApp(identity.PermPeopleManage, identity.PermPeoplePayrollRead)
	fake.voidErr = ErrPayslipNotVoidable
	status, body := payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/"+uuid.NewString()+"/void", `{"version":1,"reason":"x"}`)
	if status != http.StatusConflict || !strings.Contains(body, "payslip_not_voidable") {
		t.Fatalf("void of a paid payslip = %d %s", status, body)
	}
	status, body = payslipRequest(t, app, http.MethodPatch, "/api/v1/people/payslips/"+uuid.NewString(), `{"version":1,"note":"hi"}`)
	if status != http.StatusConflict || !strings.Contains(body, "payslip_not_draft") {
		t.Fatalf("note on an approved payslip = %d %s", status, body)
	}
	status, body = payslipRequest(t, app, http.MethodGet, "/api/v1/people/payslips/not-a-uuid", "")
	if status != http.StatusBadRequest {
		t.Fatalf("bad id = %d %s", status, body)
	}
}

// reversedPayslip is an approved payslip with its amounts, as a reversal returns it.
func reversedPayslip() Payslip {
	return Payslip{ID: uuid.New(), Period: "1405-08", EmployeeID: "emp-1", Status: PayslipApproved, Version: 4,
		GrossMinor: 160000000, KPIBonusMinor: 12083340, NetMinor: 163083340}
}

// A reversal answers the caller's payroll read: without people.payroll.read the
// response carries the payslip's state only, with no amount and no person.
func TestPayslipPaymentVoidMasksAmountsWithoutPayrollRead(t *testing.T) {
	app, fake := payslipApp(identity.PermPeopleManage)
	fake.paid = true
	fake.reversed = reversedPayslip()
	status, body := payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/"+uuid.NewString()+"/payment/void",
		`{"version":3,"reason":"paid from the wrong account"}`)
	if status != http.StatusOK {
		t.Fatalf("reversal = %d %s", status, body)
	}
	for _, leak := range []string{"net_minor_units", "gross_minor_units", "163083340", "160000000", "emp-1", "lines"} {
		if strings.Contains(body, leak) {
			t.Fatalf("reversal for a caller without payroll read carries %q: %s", leak, body)
		}
	}
	if !strings.Contains(body, `"status":"approved"`) {
		t.Fatalf("reversal does not report the payslip status: %s", body)
	}
}

// With people.payroll.read the reversal answers the full payslip, as every other payslip action does.
func TestPayslipPaymentVoidShowsAmountsWithPayrollRead(t *testing.T) {
	app, fake := payslipApp(identity.PermPeopleManage, identity.PermPeoplePayrollRead)
	fake.paid = true
	fake.reversed = reversedPayslip()
	status, body := payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/"+uuid.NewString()+"/payment/void",
		`{"version":3,"reason":"paid from the wrong account"}`)
	if status != http.StatusOK || !strings.Contains(body, "net_minor_units") {
		t.Fatalf("reversal with payroll read = %d %s", status, body)
	}
}

// A payment reversal needs a paid payslip; anything else is refused before the money moves.
func TestPayslipPaymentVoidRefusesAPayslipThatIsNotPaid(t *testing.T) {
	app, fake := payslipApp(identity.PermPeopleManage, identity.PermPeoplePayrollRead)
	status, body := payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/"+uuid.NewString()+"/payment/void",
		`{"version":3,"reason":"not paid"}`)
	if status != http.StatusConflict || !strings.Contains(body, "payslip_not_paid") || fake.lastVoid != "" {
		t.Fatalf("reversal of a draft = %d %s", status, body)
	}
}

func (f *fakePayslips) SetAdvanceSettlement(context.Context, uuid.UUID, int64, int64, string) (Payslip, error) {
	return Payslip{}, nil
}

func (f *fakePayslips) AdvanceSettlementMinor(context.Context, uuid.UUID) (int64, error) {
	return 0, nil
}

func (f *fakePayslips) AdvanceSummary(_ context.Context, partyID uuid.UUID) (AdvanceSummary, error) {
	return AdvanceSummary{PartyID: partyID}, nil
}

func (f *fakePayslips) RecordAdvance(context.Context, NewAdvance, string) (AdvanceResult, error) {
	return AdvanceResult{}, nil
}

// Every payslip action answers a caller with people.manage alone with the payslip's
// state, and a caller who also holds people.payroll.read with the full payslip.
func TestPayslipActionsMaskAmountsWithoutPayrollRead(t *testing.T) {
	const account = "7d1b2c3e-4f5a-4b6c-8d7e-9f0a1b2c3d4e"
	routes := []struct {
		name, method, path, body string
	}{
		{"edit", http.MethodPatch, "", `{"version":4,"note":"hi"}`},
		{"approve", http.MethodPost, "/approve", `{"version":4}`},
		{"void", http.MethodPost, "/void", `{"version":4,"reason":"entered twice"}`},
		{"pay", http.MethodPost, "/pay", `{"version":4,"money_account_id":"` + account + `","method":"cash"}`},
	}
	for _, route := range routes {
		t.Run(route.name+" with payroll read", func(t *testing.T) {
			app, fake := payslipApp(identity.PermPeopleManage, identity.PermPeoplePayrollRead)
			fake.result = ptr(reversedPayslip())
			status, body := payslipRequest(t, app, route.method, "/api/v1/people/payslips/"+uuid.NewString()+route.path, route.body)
			if status != http.StatusOK || !strings.Contains(body, `"net_minor_units":"163083340"`) || !strings.Contains(body, `"lines"`) {
				t.Fatalf("%s with payroll read = %d %s", route.name, status, body)
			}
		})
		t.Run(route.name+" without payroll read", func(t *testing.T) {
			app, fake := payslipApp(identity.PermPeopleManage)
			item := reversedPayslip()
			fake.result = &item
			status, body := payslipRequest(t, app, route.method, "/api/v1/people/payslips/"+uuid.NewString()+route.path, route.body)
			if status != http.StatusOK {
				t.Fatalf("%s without payroll read = %d %s", route.name, status, body)
			}
			var got map[string]any
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatal(err)
			}
			want := map[string]any{"id": item.ID.String(), "period": item.Period, "status": item.Status, "version": float64(item.Version)}
			if len(got) != len(want) {
				t.Fatalf("%s without payroll read carries keys %v, want exactly id, period, status, version: %s", route.name, keysOf(got), body)
			}
			for key, value := range want {
				if got[key] != value {
					t.Fatalf("%s without payroll read: %s = %v, want %v", route.name, key, got[key], value)
				}
			}
		})
	}
}

// A generation refused for fractions names each amount by source, id and field;
// the stored value is shown only to a caller with people.payroll.read.
func TestGenerateFractionalItemsHideValuesWithoutPayrollRead(t *testing.T) {
	refused := &FractionalTomanError{Items: []FractionalItem{
		{Source: "people_state", ID: "emp-1", Field: "baseWageToman", Value: "1000.5"},
	}}
	app, fake := payslipApp(identity.PermPeopleManage)
	fake.generateErr = refused
	status, body := payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/generate", `{"period":"1405-08"}`)
	if status != http.StatusUnprocessableEntity || strings.Contains(body, "1000.5") || !strings.Contains(body, `"field":"baseWageToman"`) {
		t.Fatalf("generate without payroll read = %d %s", status, body)
	}

	app, fake = payslipApp(identity.PermPeopleManage, identity.PermPeoplePayrollRead)
	fake.generateErr = refused
	status, body = payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/generate", `{"period":"1405-08"}`)
	if status != http.StatusUnprocessableEntity || !strings.Contains(body, `"value":"1000.5"`) {
		t.Fatalf("generate with payroll read = %d %s", status, body)
	}
}

func keysOf(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func ptr[T any](v T) *T { return &v }

// TestGenerateAnswers422ListingEveryFraction checks that a run refused for fractions names
// each amount, so the caller can fix them all.
func TestGenerateAnswers422ListingEveryFraction(t *testing.T) {
	app, fake := payslipApp(identity.PermPeopleManage)
	fake.generateErr = &FractionalTomanError{Items: []FractionalItem{
		{Source: "people_state", ID: "emp-1", Field: "baseWageToman", Value: "1000.5"},
		{Source: "engagement_rate", ID: "eng-1 2026-03-01", Field: "rate_minor_units", Value: "1234567"},
	}}
	status, body := payslipRequest(t, app, http.MethodPost, "/api/v1/people/payslips/generate", `{"period":"1405-08"}`)
	var envelope struct {
		Error   string `json:"error"`
		Details struct {
			Items []FractionalItem `json:"items"`
		} `json:"details"`
	}
	if err := json.Unmarshal([]byte(body), &envelope); err != nil {
		t.Fatal(err)
	}
	if status != http.StatusUnprocessableEntity || envelope.Error != "fractional_toman" || len(envelope.Details.Items) != 2 {
		t.Fatalf("generate = %d %s; want 422 fractional_toman with 2 items", status, body)
	}
}
