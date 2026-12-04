package app_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/app"
)

// TestPayrollEntryOffersNoActions checks that a payroll entry and its payment offer
// no action the API would refuse, to anyone.
func TestPayrollEntryOffersNoActions(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	f := setupPayrollReadFixture(t, s)
	for _, token := range []string{s.token, s.accountantToken} {
		var entry struct {
			AllowedActions []string `json:"allowed_actions"`
			Payments       []struct {
				AllowedActions []string `json:"allowed_actions"`
			} `json:"payments"`
		}
		decodeCall(t, s, token, http.MethodGet, "/api/v1/entries/"+f.entryID, "", &entry)
		if len(entry.AllowedActions) != 0 {
			t.Errorf("payroll entry offers %v, want none", entry.AllowedActions)
		}
		for _, p := range entry.Payments {
			if len(p.AllowedActions) != 0 {
				t.Errorf("payroll entry payment offers %v, want none", p.AllowedActions)
			}
		}
		var payment struct {
			AllowedActions []string `json:"allowed_actions"`
		}
		decodeCall(t, s, token, http.MethodGet, "/api/v1/payments/"+f.paymentID, "", &payment)
		if len(payment.AllowedActions) != 0 {
			t.Errorf("payroll payment offers %v, want none", payment.AllowedActions)
		}
	}
}

// TestPayrollRowsCannotBeIsolatedByFilters checks that a filter or order which can
// pick out one person or one amount drops payroll rows for a reader without payroll
// read, so no such filter can isolate an employee's pay.
func TestPayrollRowsCannotBeIsolatedByFilters(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	f := setupPayrollReadFixture(t, s)
	narrowed := []string{
		"/api/v1/entries?q=Payslip",
		"/api/v1/entries?counterparty_party_id=" + f.partyID,
		"/api/v1/entries?person_party_id=" + f.partyID,
		"/api/v1/entries?provider_id=" + f.partyID,
		"/api/v1/entries?sort=amount_desc",
		"/api/v1/entries?sort=amount_asc",
		"/api/v1/expenses?q=Payslip",
		"/api/v1/expenses?counterparty_party_id=" + f.partyID,
		"/api/v1/expenses/export.csv?counterparty_party_id=" + f.partyID,
		"/api/v1/payments?counterparty_party_id=" + f.partyID,
	}
	for _, path := range narrowed {
		status, raw := call(t, s, s.accountantToken, http.MethodGet, path, "")
		if status != http.StatusOK {
			t.Errorf("GET %s as accountant = %d: %s", path, status, raw)
			continue
		}
		if strings.Contains(raw, f.entryID) || strings.Contains(raw, f.paymentID) {
			t.Errorf("GET %s returns a payroll row to a reader without payroll read: %s", path, raw)
		}
		f.assertHidden(t, "GET "+path, raw)
	}
}

// TestPayrollRowsStayMaskedUnderPlainFilters checks that dates, sites, categories,
// sources and types keep the payroll row in the listing, masked, for a reader without
// payroll read. Only the narrowing filters above drop it.
func TestPayrollRowsStayMaskedUnderPlainFilters(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	f := setupPayrollReadFixture(t, s)
	f.siteID = attachPayrollEntryToPlainSite(t, s, f)
	plain := []struct{ path, id string }{
		{"/api/v1/entries?from=2000-01-01&to=2100-01-01", f.entryID},
		{"/api/v1/entries?site_id=" + f.siteID, f.entryID},
		{"/api/v1/entries?category_id=" + f.categoryID, f.entryID},
		{"/api/v1/entries?source_module=people", f.entryID},
		{"/api/v1/entries?type=out", f.entryID},
		{"/api/v1/expenses?from=2000-01-01&to=2100-01-01", f.entryID},
		{"/api/v1/expenses?site_id=" + f.siteID, f.entryID},
		{"/api/v1/payments?direction=out", f.paymentID},
		{"/api/v1/payments?from=2000-01-01&to=2100-01-01", f.paymentID},
	}
	for _, read := range plain {
		status, raw := call(t, s, s.accountantToken, http.MethodGet, read.path, "")
		if status != http.StatusOK {
			t.Errorf("GET %s as accountant = %d: %s", read.path, status, raw)
			continue
		}
		if !strings.Contains(raw, read.id) {
			t.Errorf("GET %s drops the masked payroll row %s: %s", read.path, read.id, raw)
		}
		f.assertHidden(t, "GET "+read.path, raw)
	}
}

// TestPayrollEntryAttachmentsAreRefusedWithoutPayrollRead checks the attachment
// download path: the entry decides before the attachment is looked up.
func TestPayrollEntryAttachmentsAreRefusedWithoutPayrollRead(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	f := setupPayrollReadFixture(t, s)
	path := "/api/v1/entries/" + f.entryID + "/attachments/00000000-0000-4000-8000-000000000001/file"
	status, raw := call(t, s, s.accountantToken, http.MethodGet, path, "")
	if status != http.StatusForbidden {
		t.Errorf("attachment of a payroll entry as accountant = %d, want 403: %s", status, raw)
	}
}

// attachPayrollEntryToPlainSite gives the payroll entry the site of the plain expense
// in the fixture, so a site filter can select it. The payslip itself carries no site.
func attachPayrollEntryToPlainSite(t *testing.T, s *modeServer, f payrollReadFixture) string {
	t.Helper()
	var plain struct {
		SiteID *string `json:"site_id"`
	}
	decodeCall(t, s, s.token, http.MethodGet, "/api/v1/expenses/"+f.plainID, "", &plain)
	if plain.SiteID == nil || *plain.SiteID == "" {
		t.Fatal("fixture plain expense has no site")
	}
	if _, err := s.db.Exec(`UPDATE expenses.expenses SET site_id = $1 WHERE id = $2`, *plain.SiteID, f.entryID); err != nil {
		t.Fatal(err)
	}
	return *plain.SiteID
}
