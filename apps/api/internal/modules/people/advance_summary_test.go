package people

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

type fakeSummaryPayslips struct {
	fakePayslips
	summary AdvanceSummary
	err     error
	called  bool
}

func (f *fakeSummaryPayslips) AdvanceSummary(_ context.Context, partyID uuid.UUID) (AdvanceSummary, error) {
	f.called = true
	if f.err != nil {
		return AdvanceSummary{}, f.err
	}
	res := f.summary
	if res.PartyID == uuid.Nil {
		res.PartyID = partyID
	}
	return res, nil
}

func advanceSummaryApp(t *testing.T, payslips PayslipPersister, held ...authorization.Permission) *fiber.App {
	t.Helper()
	granted := make(map[authorization.Permission]bool, len(held))
	for _, permission := range held {
		granted[permission] = true
	}
	org := uuid.NewString()
	auth := identity.Authenticator{
		Verifier:    gateVerifier{subject: "caller", org: org},
		Repository:  identity.Repository{Roles: gateRoles{}},
		Authorizer:  gateChecker{held: granted},
		FallbackOrg: uuid.MustParse(org),
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{Payslips: payslips, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
	return app
}

func TestNormalizeUnsettledAdvanceMinor(t *testing.T) {
	cases := []struct {
		name string
		in   int64
		want int64
	}{
		{"positive balance", 15_000_000, 15_000_000},
		{"zero balance", 0, 0},
		{"negative balance clamped to zero", -5_000_000, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeUnsettledAdvanceMinor(tc.in); got != tc.want {
				t.Fatalf("normalizeUnsettledAdvanceMinor(%d) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestAdvanceSummaryPermissionGate(t *testing.T) {
	partyID := uuid.New()
	cases := []struct {
		name string
		held []authorization.Permission
		want int
	}{
		{"no permission", nil, http.StatusForbidden},
		{"people.manage alone", []authorization.Permission{identity.PermPeopleManage}, http.StatusForbidden},
		{"people.payroll.read alone", []authorization.Permission{identity.PermPeoplePayrollRead}, http.StatusOK},
		{"both permissions", []authorization.Permission{identity.PermPeopleManage, identity.PermPeoplePayrollRead}, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeSummaryPayslips{
				summary: AdvanceSummary{PartyID: partyID, Linked: true, UnsettledMinor: 20_000_000},
			}
			app := advanceSummaryApp(t, fake, tc.held...)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/people/advances/summary?party_id="+partyID.String(), nil)
			req.Header.Set("Authorization", "Bearer test-token")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != tc.want {
				t.Fatalf("status = %d %s, want %d", resp.StatusCode, string(body), tc.want)
			}
			if tc.want != http.StatusOK && fake.called {
				t.Fatal("denied request reached store")
			}
			if tc.want != http.StatusOK && strings.Contains(string(body), "20000000") {
				t.Fatalf("denied response leaked amount: %s", string(body))
			}
		})
	}
}

func TestAdvanceSummaryResponses(t *testing.T) {
	partyID := uuid.New()
	empID := "emp-42"

	t.Run("linked employee with unsettled advance", func(t *testing.T) {
		fake := &fakeSummaryPayslips{
			summary: AdvanceSummary{
				PartyID:        partyID,
				EmployeeID:     &empID,
				Linked:         true,
				UnsettledMinor: 12_500_000,
			},
		}
		app := advanceSummaryApp(t, fake, identity.PermPeoplePayrollRead)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/people/advances/summary?party_id="+partyID.String(), nil)
		req.Header.Set("Authorization", "Bearer test-token")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if cc := resp.Header.Get(fiber.HeaderCacheControl); cc != "no-store" {
			t.Fatalf("Cache-Control = %q, want no-store", cc)
		}
		var out advanceSummaryJSON
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		if out.PartyID != partyID.String() || !out.Linked || out.EmployeeID == nil || *out.EmployeeID != empID || out.UnsettledMinorUnits != "12500000" {
			t.Fatalf("unexpected body: %+v", out)
		}
	})

	t.Run("unlinked party returns zero", func(t *testing.T) {
		fake := &fakeSummaryPayslips{
			summary: AdvanceSummary{PartyID: partyID, Linked: false, UnsettledMinor: 0},
		}
		app := advanceSummaryApp(t, fake, identity.PermPeoplePayrollRead)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/people/advances/summary?party_id="+partyID.String(), nil)
		req.Header.Set("Authorization", "Bearer test-token")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		var out advanceSummaryJSON
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		if out.Linked || out.EmployeeID != nil || out.UnsettledMinorUnits != "0" {
			t.Fatalf("unexpected body: %+v", out)
		}
	})

	t.Run("invalid party_id returns 400", func(t *testing.T) {
		fake := &fakeSummaryPayslips{}
		app := advanceSummaryApp(t, fake, identity.PermPeoplePayrollRead)
		for _, q := range []string{"", "?party_id=not-a-uuid", "?party_id=" + uuid.Nil.String()} {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/people/advances/summary"+q, nil)
			req.Header.Set("Authorization", "Bearer test-token")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("query %q status = %d, want 400", q, resp.StatusCode)
			}
		}
	})

	t.Run("nil payslips returns 503", func(t *testing.T) {
		app := advanceSummaryApp(t, nil, identity.PermPeoplePayrollRead)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/people/advances/summary?party_id="+partyID.String(), nil)
		req.Header.Set("Authorization", "Bearer test-token")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", resp.StatusCode)
		}
	})
}
