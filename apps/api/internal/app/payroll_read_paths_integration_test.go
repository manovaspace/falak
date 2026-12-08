package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// payrollReadFixture is one approved and paid payslip for an employee, the
// staff entry and payment it posted, and a plain expense that finance readers
// must keep seeing unchanged. The accountant caller holds every finance permission
// and no people permission, so it is the finance reader without payroll read.
type payrollReadFixture struct {
	s          *modeServer
	entryID    string
	paymentID  string
	partyID    string
	siteID     string
	categoryID string
	account    string
	plainID    string
	revision   string
	// secrets are values of one employee's pay that a reader without payroll read
	// must not see anywhere in a response: amounts, the title, and the name.
	secrets []string
}

func setupPayrollReadFixture(t *testing.T, s *modeServer) payrollReadFixture {
	t.Helper()
	rows, account, _ := seedPayslips(t, s)
	ali := payslipByEmployeeRow(t, rows, "emp-ali")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/approve", fmt.Sprintf(`{"version":%d}`, ali.Version), http.StatusOK)
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/pay",
		fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, ali.Version+1, account), http.StatusOK)

	f := payrollReadFixture{s: s, account: account, entryID: payslipEntryID(t, s, ali.ID), paymentID: payslipPaymentID(t, s, ali.ID)}

	var entry struct {
		Title            *string `json:"title"`
		Notes            *string `json:"notes"`
		SiteID           *string `json:"site_id"`
		CategoryID       *string `json:"category_id"`
		CounterpartyID   *string `json:"counterparty_party_id"`
		CounterpartyName *string `json:"counterparty_name"`
		PersonName       *string `json:"person_name"`
		EnteredAmount    string  `json:"entered_amount"`
		AmountMinor      string  `json:"amount_minor_units"`
	}
	decodeCall(t, s, s.token, http.MethodGet, "/api/v1/entries/"+f.entryID, "", &entry)
	if entry.CounterpartyID == nil || entry.Title == nil || entry.EnteredAmount == "" || entry.AmountMinor == "" {
		t.Fatalf("admin reads an incomplete payroll entry: %+v", entry)
	}
	f.partyID = *entry.CounterpartyID
	if entry.SiteID != nil {
		f.siteID = *entry.SiteID
	}
	if entry.CategoryID != nil {
		f.categoryID = *entry.CategoryID
	}
	if f.partyID == "" {
		t.Fatalf("admin reads a payroll entry without a counterparty: %+v", entry)
	}
	var payment struct {
		EnteredAmount string `json:"entered_amount"`
		AmountMinor   string `json:"amount_minor_units"`
	}
	decodeCall(t, s, s.token, http.MethodGet, "/api/v1/payments/"+f.paymentID, "", &payment)
	if payment.AmountMinor == "" {
		t.Fatalf("admin reads an incomplete payroll payment: %+v", payment)
	}

	f.secrets = []string{
		entry.EnteredAmount, entry.AmountMinor, *entry.Title,
		payment.EnteredAmount, payment.AmountMinor,
		ali.Gross, ali.KPI, ali.Net,
	}
	if entry.Notes != nil && *entry.Notes != "" {
		f.secrets = append(f.secrets, *entry.Notes)
	}
	for _, secret := range f.secrets {
		if len(secret) < 4 {
			t.Fatalf("fixture secret %q is too short to test a leak", secret)
		}
	}
	// The names are short, so they are checked only as the demo document spells them.
	f.secrets = append(f.secrets, payrollDemoNames(t, "emp-ali")...)

	// A plain expense in a non-staff category, which finance readers must see as is.
	var categoryID string
	if err := s.db.QueryRow(`SELECT id::text FROM expenses.expense_categories
		WHERE org_id=$1 AND nature <> 'staff' ORDER BY sort_order, id LIMIT 1`, testutil.OrgID).Scan(&categoryID); err != nil {
		t.Fatal(err)
	}
	site, err := structure.NewPostgresStore(s.db).DefaultSite(tenancy.WithOrg(context.Background(), testutil.OrgID))
	if err != nil {
		t.Fatal(err)
	}
	var plain struct {
		ID string `json:"id"`
	}
	decodeCall(t, s, s.token, http.MethodPost, "/api/v1/entries",
		fmt.Sprintf(`{"type":"out","category_id":%q,"amount":"500","site_id":%q}`, categoryID, site.ID.String()), &plain)
	if plain.ID == "" {
		t.Fatal("plain expense has no id")
	}
	f.plainID = plain.ID

	f.revision = firstRevisionNumber(t, mustCall(t, s, s.token, http.MethodGet, "/api/v1/entries/"+f.entryID+"/revisions", "", http.StatusOK))
	return f
}

func decodeCall(t *testing.T, s *modeServer, token, method, path, body string, into any) {
	t.Helper()
	status, raw := call(t, s, token, method, path, body)
	if status < 200 || status >= 300 {
		t.Fatalf("%s %s = %d: %s", method, path, status, raw)
	}
	if err := json.Unmarshal([]byte(raw), into); err != nil {
		t.Fatalf("%s %s: %v: %s", method, path, err, raw)
	}
}

// firstRevisionNumber returns the revision number of the first item in a revisions list.
func firstRevisionNumber(t *testing.T, raw string) string {
	t.Helper()
	var body struct {
		Items []struct {
			Revision int64 `json:"revision"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(raw), &body); err != nil || len(body.Items) == 0 {
		t.Fatalf("no revision in %s (%v)", raw, err)
	}
	return fmt.Sprint(body.Items[0].Revision)
}

// assertHidden fails when any value of the employee's pay appears in raw.
func (f payrollReadFixture) assertHidden(t *testing.T, label, raw string) {
	t.Helper()
	for _, secret := range f.secrets {
		if strings.Contains(raw, secret) {
			t.Errorf("%s leaks %q to a reader without payroll read: %s", label, secret, raw)
		}
	}
}

func TestFinanceReadersCannotReadOnePayThroughRowReads(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	f := setupPayrollReadFixture(t, s)

	// The positive control: a reader with payroll read sees the employee's pay.
	admin := mustCall(t, s, s.token, http.MethodGet, "/api/v1/entries/"+f.entryID, "", http.StatusOK)
	if !strings.Contains(admin, f.secrets[0]) {
		t.Fatalf("admin does not see the pay amount %s: %s", f.secrets[0], admin)
	}

	// Row reads: the payroll row stays, masked, and no value of the pay comes back.
	reads := []struct{ name, path string }{
		{"entries list", "/api/v1/entries"},
		{"entry", "/api/v1/entries/" + f.entryID},
		{"entry valuations", "/api/v1/entries/" + f.entryID + "/valuations"},
		{"entry revisions", "/api/v1/entries/" + f.entryID + "/revisions"},
		{"entry revision", "/api/v1/entries/" + f.entryID + "/revisions/" + f.revision},
		{"expenses list", "/api/v1/expenses"},
		{"expense", "/api/v1/expenses/" + f.entryID},
		{"expense revisions", "/api/v1/expenses/" + f.entryID + "/revisions"},
		{"expense revision", "/api/v1/expenses/" + f.entryID + "/revisions/" + f.revision},
		{"expenses csv", "/api/v1/expenses/export.csv"},
		{"payments list", "/api/v1/payments"},
		{"payment", "/api/v1/payments/" + f.paymentID},
	}
	for _, read := range reads {
		status, raw := call(t, s, s.accountantToken, http.MethodGet, read.path, "")
		if status != http.StatusOK {
			t.Errorf("%s: GET %s as accountant = %d: %s", read.name, read.path, status, raw)
			continue
		}
		f.assertHidden(t, read.name, raw)
		if strings.Contains(raw, f.partyID) {
			t.Errorf("%s leaks the payroll party %s to a reader without payroll read", read.name, f.partyID)
		}
	}
	// Finance lists leave out payroll rows for a reader without people.payroll.read.
	for _, path := range []string{"/api/v1/entries", "/api/v1/expenses", "/api/v1/expenses/export.csv"} {
		list := mustCall(t, s, s.accountantToken, http.MethodGet, path, "", http.StatusOK)
		if strings.Contains(list, f.entryID) {
			t.Errorf("%s leaked payroll entry %s to a finance reader without payroll read", path, f.entryID)
		}
	}
	paymentsList := mustCall(t, s, s.accountantToken, http.MethodGet, "/api/v1/payments", "", http.StatusOK)
	if strings.Contains(paymentsList, f.paymentID) {
		t.Errorf("/api/v1/payments leaked payroll payment %s to a finance reader without payroll read", f.paymentID)
	}
}

func TestFinanceReadersKeepPlainExpensesUnchanged(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	f := setupPayrollReadFixture(t, s)
	for _, path := range []string{"/api/v1/entries/" + f.plainID, "/api/v1/expenses/" + f.plainID} {
		admin := mustCall(t, s, s.token, http.MethodGet, path, "", http.StatusOK)
		accountant := mustCall(t, s, s.accountantToken, http.MethodGet, path, "", http.StatusOK)
		if admin != accountant {
			t.Errorf("GET %s differs for a finance reader without payroll read:\nadmin:      %s\naccountant: %s", path, admin, accountant)
		}
	}
	list := mustCall(t, s, s.accountantToken, http.MethodGet, "/api/v1/entries", "", http.StatusOK)
	if !strings.Contains(list, f.plainID) {
		t.Errorf("the plain expense is missing from the finance reader's list: %s", list)
	}
}

func TestFinanceWritersCannotChangeOnePayThroughAnyWritePath(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	f := setupPayrollReadFixture(t, s)
	writes := []struct{ name, method, path, body string }{
		{"update entry", http.MethodPut, "/api/v1/entries/" + f.entryID, `{"expected_version":1,"amount":"1"}`},
		{"patch entry", http.MethodPatch, "/api/v1/entries/" + f.entryID, `{"expected_version":1,"amount":"1"}`},
		{"void entry", http.MethodPost, "/api/v1/entries/" + f.entryID + "/void", `{"expected_version":1,"reason":"x"}`},
		{"restore entry revision", http.MethodPost, "/api/v1/entries/" + f.entryID + "/revisions/" + f.revision + "/restore", `{"expected_version":1}`},
		{"override valuation", http.MethodPut, "/api/v1/entries/" + f.entryID + "/valuations/USD", `{"rate_in_irr":"1"}`},
		{"add entry attachment", http.MethodPost, "/api/v1/entries/" + f.entryID + "/attachments", `{}`},
		{"update expense", http.MethodPut, "/api/v1/expenses/" + f.entryID, `{"expected_version":1,"amount":"1"}`},
		{"void expense", http.MethodPost, "/api/v1/expenses/" + f.entryID + "/void", `{"expected_version":1,"reason":"x"}`},
		{"restore expense revision", http.MethodPost, "/api/v1/expenses/" + f.entryID + "/revisions/" + f.revision + "/restore", `{"expected_version":1}`},
		{"pay expense", http.MethodPost, "/api/v1/expenses/" + f.entryID + "/payments", `{"amount":"1","method":"cash"}`},
		{"void payment", http.MethodPost, "/api/v1/payments/" + f.paymentID + "/void", `{"reason":"duplicate payment"}`},
		{"allocate payment to payroll", http.MethodPost, "/api/v1/payments/" + f.paymentID + "/allocations",
			fmt.Sprintf(`{"allocations":[{"entry_id":%q,"amount":"1"}]}`, f.entryID)},
	}
	for _, write := range writes {
		status, raw := call(t, s, s.accountantToken, write.method, write.path, write.body)
		if status != http.StatusConflict || !strings.Contains(raw, "payroll_entry_managed") {
			t.Errorf("%s: %s %s as accountant = %d, want 409 payroll_entry_managed: %s", write.name, write.method, write.path, status, raw)
		}
	}
}

func TestSpreadDoesNotSettleOnePayThroughAnotherEntry(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	f := setupPayrollReadFixture(t, s)
	var remaining struct {
		RemainingMinor string `json:"amount_remaining_units"`
	}
	decodeCall(t, s, s.token, http.MethodGet, "/api/v1/entries/"+f.entryID, "", &remaining)
	if remaining.RemainingMinor == "" || remaining.RemainingMinor == "0" {
		t.Fatalf("the payroll entry has no open amount to spread onto: %q", remaining.RemainingMinor)
	}
	body := fmt.Sprintf(`{"direction":"out","counterparty_party_id":%q,"amount":"100"}`, f.partyID)
	for _, token := range []string{s.token, s.accountantToken} {
		status, raw := call(t, s, token, http.MethodPost, "/api/v1/payments/spread", body)
		if status != http.StatusOK {
			t.Fatalf("spread = %d: %s", status, raw)
		}
		if strings.Contains(raw, f.entryID) {
			t.Errorf("spread proposes the payroll entry: %s", raw)
		}
	}
	admin := mustCall(t, s, s.token, http.MethodPost, "/api/v1/payments/spread", body, http.StatusOK)
	f.assertHidden(t, "spread for a reader with payroll read", admin)
}

func TestPayrollPaymentsPublishTheirBusEvents(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	f := setupPayrollReadFixture(t, s)
	// Day close and discrepancies rely on the payment facts, so the payroll payment
	// publishes the same created and succeeded events as any other payment.
	for _, subject := range []string{expenses.PaymentCreatedSubject, expenses.PaymentSucceededSubject} {
		count := countQuery(t, s, `SELECT count(*) FROM outbox_events
			WHERE subject = $1 AND envelope::text LIKE '%' || $2 || '%'`, subject, f.paymentID)
		if count != 1 {
			t.Errorf("%d %s events for the payroll payment %s, want 1", count, subject, f.paymentID)
		}
	}
	// The payloads carry the payment, not the person.
	count := countQuery(t, s, `SELECT count(*) FROM outbox_events
		WHERE envelope::text LIKE '%' || $1 || '%'`, f.partyID)
	if count != 0 {
		t.Errorf("%d bus events carry the payroll party %s", count, f.partyID)
	}
}

// financeRoutePrefixes are the route families that read or change entries,
// payments, allocations, money movements or money balances.
var financeRoutePrefixes = []string{
	"/api/v1/entries", "/api/v1/expenses", "/api/v1/payments", "/api/v1/transfers",
	"/api/v1/money-accounts", "/api/v1/current-accounts", "/api/v1/accounts",
	"/api/v1/bank-accounts", "/api/v1/cheques", "/api/v1/cheque-books",
	"/api/v1/guarantees", "/api/v1/finance", "/api/v1/reports", "/api/v1/receivers",
	"/api/v1/providers", "/api/v1/expense-categories",
}

func TestFinanceRoutesAreClassifiedForPayrollReads(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	var unclassified []string
	for _, route := range s.app.GetRoutes(true) {
		if route.Method == fiber.MethodHead || !isFinanceRoute(route.Path) {
			continue
		}
		key := route.Method + " " + route.Path
		if _, ok := payrollRouteClassification[key]; !ok {
			unclassified = append(unclassified, key)
		}
	}
	if len(unclassified) > 0 {
		sort.Strings(unclassified)
		t.Errorf("%d finance routes are not classified for payroll reads:\n%s", len(unclassified), strings.Join(unclassified, "\n"))
	}
}

func isFinanceRoute(path string) bool {
	for _, prefix := range financeRoutePrefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

// payrollDemoNames returns an employee's name and Persian name from the demo document.
func payrollDemoNames(t *testing.T, employeeID string) []string {
	t.Helper()
	doc, _ := payrollDemo(t)
	var body struct {
		Employees []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			NameFa string `json:"nameFa"`
		} `json:"employees"`
	}
	if err := json.Unmarshal(doc, &body); err != nil {
		t.Fatal(err)
	}
	for _, e := range body.Employees {
		if e.ID == employeeID {
			return []string{e.Name, e.NameFa}
		}
	}
	t.Fatalf("demo document has no employee %s", employeeID)
	return nil
}
