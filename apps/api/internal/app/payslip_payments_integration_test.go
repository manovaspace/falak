package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// payrollDemo returns the demo People document and its period from the shared
// test vectors, the same data the People package tests use.
func payrollDemo(t *testing.T) (json.RawMessage, string) {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(here), "../../../../packages/people/test-vectors/payroll.json"))
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Demo struct {
			Period   string          `json:"period"`
			Document json.RawMessage `json:"document"`
		} `json:"demo"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	return file.Demo.Document, file.Demo.Period
}

// call sends one JSON request and returns the status and the raw body.
func call(t *testing.T, s *modeServer, token, method, path, body string) (int, string) {
	t.Helper()
	resp := s.requestAs(t, token, method, path, body, "application/json")
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(raw)
}

// mustCall fails the test unless the request returns want.
func mustCall(t *testing.T, s *modeServer, token, method, path, body string, want int) string {
	t.Helper()
	status, raw := call(t, s, token, method, path, body)
	if status != want {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, status, want, raw)
	}
	return raw
}

type payslipRow struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	Status     string `json:"status"`
	Version    int64  `json:"version"`
	Gross      string `json:"gross_minor_units"`
	KPI        string `json:"kpi_bonus_minor_units"`
	Net        string `json:"net_minor_units"`
}

// seedPayslips saves the demo document, generates the period and creates a cash
// box. It returns the payslips in employee order and the money account id.
func seedPayslips(t *testing.T, s *modeServer) ([]payslipRow, string, string) {
	t.Helper()
	doc, period := payrollDemo(t)
	mustCall(t, s, s.token, http.MethodPut, "/api/v1/people/state", fmt.Sprintf(`{"version":0,"state":%s}`, doc), http.StatusOK)
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/generate", fmt.Sprintf(`{"period":%q}`, period), http.StatusOK)
	// The test organization already holds categories from the migrations, so the
	// restaurant template (which runs only for an empty organization) is not applied.
	// The salary category is added the way the template adds it.
	if _, err := s.db.Exec(`INSERT INTO expenses.expense_categories
		(id, org_id, parent_id, depth, nature, slug, name_fa, name_en, standard_category_code, field_toggles, sort_order)
		SELECT gen_random_uuid(), $1, NULL, 1, 'staff', 'salary', 'حقوق', 'Salary', 'salary', '{}'::jsonb, 30
		WHERE NOT EXISTS (SELECT 1 FROM expenses.expense_categories WHERE org_id = $1 AND slug = 'salary')`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	site, err := structure.NewPostgresStore(s.db).DefaultSite(tenancy.WithOrg(context.Background(), testutil.OrgID))
	if err != nil {
		t.Fatal(err)
	}
	account := mustCall(t, s, s.token, http.MethodPost, "/api/v1/money-accounts",
		fmt.Sprintf(`{"kind":"cash_box","label":"Cash box","site_id":%q}`, site.ID.String()), http.StatusCreated)
	var accountBody struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(account), &accountBody); err != nil || accountBody.ID == "" {
		t.Fatalf("money account: %v %s", err, account)
	}
	return listPayslips(t, s, s.token, period), accountBody.ID, period
}

func listPayslips(t *testing.T, s *modeServer, token, period string) []payslipRow {
	t.Helper()
	raw := mustCall(t, s, token, http.MethodGet, "/api/v1/people/payslips?period="+period, "", http.StatusOK)
	var body struct {
		Payslips []payslipRow `json:"payslips"`
	}
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		t.Fatal(err)
	}
	return body.Payslips
}

func payslipByEmployeeRow(t *testing.T, rows []payslipRow, employee string) payslipRow {
	t.Helper()
	for _, row := range rows {
		if row.EmployeeID == employee {
			return row
		}
	}
	t.Fatalf("no payslip for %s", employee)
	return payslipRow{}
}

func payslipPaymentID(t *testing.T, s *modeServer, id string) string {
	t.Helper()
	var paymentID *string
	if err := s.db.QueryRow(`SELECT finance_payment_id::text FROM people.payslips WHERE org_id=$1 AND id=$2`, testutil.OrgID, id).Scan(&paymentID); err != nil {
		t.Fatal(err)
	}
	if paymentID == nil {
		t.Fatalf("payslip %s has no payment", id)
	}
	return *paymentID
}

func payslipEntryID(t *testing.T, s *modeServer, id string) string {
	t.Helper()
	var entryID *string
	if err := s.db.QueryRow(`SELECT finance_entry_id::text FROM people.payslips WHERE org_id=$1 AND id=$2`, testutil.OrgID, id).Scan(&entryID); err != nil {
		t.Fatal(err)
	}
	if entryID == nil {
		t.Fatalf("payslip %s has no entry", id)
	}
	return *entryID
}

func countQuery(t *testing.T, s *modeServer, query string, args ...any) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPayslipsPostStaffEntriesAndPayTheMonth(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	rows, account, period := seedPayslips(t, s)
	if len(rows) != 3 {
		t.Fatalf("payslips = %d, want 3", len(rows))
	}
	var earningsTotal int64
	for _, row := range rows {
		mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+row.ID+"/approve", fmt.Sprintf(`{"version":%d}`, row.Version), http.StatusOK)
		earningsTotal += parseMinor(t, row.Gross) + parseMinor(t, row.KPI)
	}
	approved := listPayslips(t, s, s.token, period)
	ali := payslipByEmployeeRow(t, approved, "emp-ali")
	sara := payslipByEmployeeRow(t, approved, "emp-sara")
	reza := payslipByEmployeeRow(t, approved, "emp-reza")
	for _, row := range []payslipRow{ali, sara} {
		mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+row.ID+"/pay",
			fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, row.Version, account), http.StatusOK)
	}
	// Reza's deductions exceed his earnings: the net pay is negative and cannot be paid.
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+reza.ID+"/pay",
		fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, reza.Version, account), http.StatusConflict)

	// The staff total of the people-sourced entries equals the payslip earnings total.
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND source_module='people' AND record_status='posted'`, testutil.OrgID); got != 3 {
		t.Fatalf("posted payroll entries = %d, want 3", got)
	}
	var staffMinor int64
	if err := s.db.QueryRow(`SELECT COALESCE(SUM(e.amount_minor_units),0)::bigint FROM expenses.expenses e
		JOIN expenses.expense_categories c ON c.org_id=e.org_id AND c.id=e.category_id
		WHERE e.org_id=$1 AND e.source_module='people' AND e.record_status='posted' AND c.nature='staff'`, testutil.OrgID).Scan(&staffMinor); err != nil {
		t.Fatal(err)
	}
	if staffMinor != earningsTotal {
		t.Fatalf("staff total = %d, payslip earnings total = %d", staffMinor, earningsTotal)
	}
	// Paid: the net of the two payable payslips. Reza's entry still owes its full earnings.
	var paidMinor int64
	if err := s.db.QueryRow(`SELECT COALESCE(SUM(p.amount_minor_units),0)::bigint FROM expenses.payments p
		WHERE p.org_id=$1 AND p.voided_at IS NULL AND p.idempotency_key LIKE 'people:payslip:%'`, testutil.OrgID).Scan(&paidMinor); err != nil {
		t.Fatal(err)
	}
	wantPaid := parseMinor(t, ali.Net)
	saraNet := parseMinor(t, sara.Net)
	wantPaid += saraNet
	if paidMinor != wantPaid {
		t.Fatalf("paid total = %d, want the net of the paid payslips %d", paidMinor, wantPaid)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM people.payslips WHERE org_id=$1 AND status='paid'`, testutil.OrgID); got != 2 {
		t.Fatalf("paid payslips = %d, want 2", got)
	}
	// Ali's entry owes exactly his withheld deductions after the payment.
	var owed int64
	if err := s.db.QueryRow(`SELECT (e.amount_minor_units - COALESCE(SUM(pa.amount_minor_units),0))::bigint
		FROM expenses.expenses e
		LEFT JOIN expenses.payment_allocations pa ON pa.org_id=e.org_id AND pa.entry_id=e.id
		WHERE e.org_id=$1 AND e.id=$2 GROUP BY e.amount_minor_units`, testutil.OrgID, payslipEntryID(t, s, ali.ID)).Scan(&owed); err != nil {
		t.Fatal(err)
	}
	var aliDeductions int64
	if err := s.db.QueryRow(`SELECT deduction_minor_units::bigint FROM people.payslips WHERE org_id=$1 AND id=$2`, testutil.OrgID, ali.ID).Scan(&aliDeductions); err != nil {
		t.Fatal(err)
	}
	if owed != aliDeductions {
		t.Fatalf("Ali's entry owes %d after pay, want his deductions %d", owed, aliDeductions)
	}
}

func TestPayslipApproveAndPayAreIdempotentUnderConcurrency(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	rows, account, period := seedPayslips(t, s)
	target := rows[0]

	// Two approvals of the same draft at the same version: one wins, the other is refused.
	statuses := concurrentCalls(t, s, 2, http.MethodPost, "/api/v1/people/payslips/"+target.ID+"/approve", fmt.Sprintf(`{"version":%d}`, target.Version))
	if statuses[0]+statuses[1] != http.StatusOK+http.StatusConflict || (statuses[0] == statuses[1]) {
		t.Fatalf("concurrent approve statuses = %v, want one 200 and one 409", statuses)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND source_module='people' AND source_id=$2 AND record_status='posted'`, testutil.OrgID, target.ID); got != 1 {
		t.Fatalf("entries for one payslip = %d, want 1", got)
	}
	approved := listPayslips(t, s, s.token, period)
	current := payslipByEmployeeRow(t, approved, target.EmployeeID)
	if current.Status != "approved" {
		t.Fatalf("status = %s, want approved", current.Status)
	}

	// Two payments of the same approved payslip: one wins, one payment exists.
	statuses = concurrentCalls(t, s, 2, http.MethodPost, "/api/v1/people/payslips/"+target.ID+"/pay",
		fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, current.Version, account))
	if statuses[0]+statuses[1] != http.StatusOK+http.StatusConflict || (statuses[0] == statuses[1]) {
		t.Fatalf("concurrent pay statuses = %v, want one 200 and one 409", statuses)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND idempotency_key LIKE $2`, testutil.OrgID, "people:payslip:"+target.ID+":pay%"); got != 1 {
		t.Fatalf("payments for one payslip = %d, want 1", got)
	}
	// A third, sequential payment is refused and adds nothing.
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+target.ID+"/pay",
		fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, current.Version+1, account), http.StatusConflict)
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND idempotency_key LIKE $2`, testutil.OrgID, "people:payslip:"+target.ID+":pay%"); got != 1 {
		t.Fatalf("payments after a refused repeat = %d, want 1", got)
	}
}

// concurrentCalls sends the same request n times at once and returns the statuses.
func concurrentCalls(t *testing.T, s *modeServer, n int, method, path, body string) []int {
	t.Helper()
	statuses := make([]int, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			status, _ := call(t, s, s.token, method, path, body)
			statuses[i] = status
		}(i)
	}
	wg.Wait()
	return statuses
}

func TestPayrollEntriesAndPaymentsAreManagedByThePayslip(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	rows, account, period := seedPayslips(t, s)
	target := payslipByEmployeeRow(t, rows, "emp-ali")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+target.ID+"/approve", fmt.Sprintf(`{"version":%d}`, target.Version), http.StatusOK)
	approved := payslipByEmployeeRow(t, listPayslips(t, s, s.token, period), "emp-ali")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+target.ID+"/pay",
		fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, approved.Version, account), http.StatusOK)
	entryID := payslipEntryID(t, s, target.ID)
	paymentID := payslipPaymentID(t, s, target.ID)

	// Finance routes cannot change, void or reverse the payroll entry or its payment.
	mustCall(t, s, s.token, http.MethodPut, "/api/v1/entries/"+entryID, `{}`, http.StatusConflict)
	mustCall(t, s, s.token, http.MethodPatch, "/api/v1/entries/"+entryID, `{}`, http.StatusConflict)
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/entries/"+entryID+"/void", `{"reason":"manual"}`, http.StatusConflict)
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/expenses/"+entryID+"/void", `{"reason":"manual"}`, http.StatusConflict)
	raw := mustCall(t, s, s.token, http.MethodPost, "/api/v1/payments/"+paymentID+"/void", `{"reason":"manual"}`, http.StatusConflict)
	if !strings.Contains(raw, "payroll_entry_managed") {
		t.Fatalf("payment void refusal = %s, want payroll_entry_managed", raw)
	}
	// Nothing changed.
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND id=$2 AND record_status='posted'`, testutil.OrgID, entryID); got != 1 {
		t.Fatal("payroll entry was changed by a finance route")
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND id=$2 AND voided_at IS NULL`, testutil.OrgID, paymentID); got != 1 {
		t.Fatal("payroll payment was voided by a finance route")
	}
	if got := countQuery(t, s, `SELECT count(*) FROM people.payslips WHERE org_id=$1 AND id=$2 AND status='paid'`, testutil.OrgID, target.ID); got != 1 {
		t.Fatal("payslip left paid after refused finance routes")
	}
}

func TestPaidPayslipCannotBeVoidedAndApprovedVoidReversesItsEntry(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	rows, account, period := seedPayslips(t, s)
	ali := payslipByEmployeeRow(t, rows, "emp-ali")
	sara := payslipByEmployeeRow(t, rows, "emp-sara")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/approve", fmt.Sprintf(`{"version":%d}`, ali.Version), http.StatusOK)
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+sara.ID+"/approve", fmt.Sprintf(`{"version":%d}`, sara.Version), http.StatusOK)
	aliApproved := payslipByEmployeeRow(t, listPayslips(t, s, s.token, period), "emp-ali")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/pay",
		fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, aliApproved.Version, account), http.StatusOK)

	// A paid payslip refuses the void, and nothing changes.
	raw := mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/void", `{"version":3,"reason":"late"}`, http.StatusConflict)
	if !strings.Contains(raw, "payslip_not_voidable") {
		t.Fatalf("void of paid = %s", raw)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND id=$2 AND record_status='posted'`, testutil.OrgID, payslipEntryID(t, s, ali.ID)); got != 1 {
		t.Fatal("paid payslip's entry changed")
	}

	// An approved payslip voids, and its entry is voided in the same transaction.
	saraApproved := payslipByEmployeeRow(t, listPayslips(t, s, s.token, period), "emp-sara")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+sara.ID+"/void",
		fmt.Sprintf(`{"version":%d,"reason":"entered twice"}`, saraApproved.Version), http.StatusOK)
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND id=$2 AND record_status='void'`, testutil.OrgID, payslipEntryID(t, s, sara.ID)); got != 1 {
		t.Fatal("voided payslip's entry is not void")
	}
	if got := countQuery(t, s, `SELECT count(*) FROM people.payslips WHERE org_id=$1 AND id=$2 AND status='void'`, testutil.OrgID, sara.ID); got != 1 {
		t.Fatal("payslip is not void")
	}
}

func TestApprovalRollsBackWhenTheSalaryCategoryIsMissing(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	rows, _, _ := seedPayslips(t, s)
	target := rows[0]
	if _, err := s.db.Exec(`UPDATE expenses.expense_categories SET is_active=false WHERE org_id=$1 AND slug='salary'`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	raw := mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+target.ID+"/approve", fmt.Sprintf(`{"version":%d}`, target.Version), http.StatusConflict)
	if !strings.Contains(raw, "payroll_category_missing") {
		t.Fatalf("approve without category = %s", raw)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM people.payslips WHERE org_id=$1 AND id=$2 AND status='draft'`, testutil.OrgID, target.ID); got != 1 {
		t.Fatal("payslip changed although its entry could not post")
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND source_module='people'`, testutil.OrgID); got != 0 {
		t.Fatalf("entries posted without a category: %d", got)
	}
	if _, err := s.db.Exec(`UPDATE expenses.expense_categories SET is_active=true WHERE org_id=$1 AND slug='salary'`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+target.ID+"/approve", fmt.Sprintf(`{"version":%d}`, target.Version), http.StatusOK)
}

func TestChangedDocumentLeavesApprovedPayslipBehind(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	rows, _, period := seedPayslips(t, s)
	ali := payslipByEmployeeRow(t, rows, "emp-ali")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/approve", fmt.Sprintf(`{"version":%d}`, ali.Version), http.StatusOK)

	// The People document changes after the approval.
	doc, _ := payrollDemo(t)
	var state map[string]any
	if err := json.Unmarshal(doc, &state); err != nil {
		t.Fatal(err)
	}
	for _, item := range state["employees"].([]any) {
		employee := item.(map[string]any)
		if employee["id"] == "emp-ali" {
			employee["baseWageToman"] = 13000000
		}
	}
	edited, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	mustCall(t, s, s.token, http.MethodPut, "/api/v1/people/state", fmt.Sprintf(`{"version":1,"state":%s}`, edited), http.StatusOK)
	raw := mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/generate", fmt.Sprintf(`{"period":%q}`, period), http.StatusOK)
	if !strings.Contains(raw, `"revised":1`) {
		t.Fatalf("generate after the change = %s, want revised 1", raw)
	}
	raw = mustCall(t, s, s.token, http.MethodGet, "/api/v1/people/payslips/"+ali.ID, "", http.StatusOK)
	var detail struct {
		Version int64 `json:"version"`
		Finance struct {
			SourceVersion *int64 `json:"source_version"`
			Behind        bool   `json:"behind"`
		} `json:"finance"`
	}
	if err := json.Unmarshal([]byte(raw), &detail); err != nil {
		t.Fatal(err)
	}
	if !detail.Finance.Behind || detail.Finance.SourceVersion == nil || *detail.Finance.SourceVersion >= detail.Version {
		t.Fatalf("payslip after the change = %s, want behind with the entry's source version older", raw)
	}
	// The same document again records nothing new.
	raw = mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/generate", fmt.Sprintf(`{"period":%q}`, period), http.StatusOK)
	if !strings.Contains(raw, `"revised":0`) {
		t.Fatalf("second generate = %s, want revised 0", raw)
	}
}

func TestPayrollEntriesAreMaskedForReadersWithoutPayrollRead(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	rows, account, period := seedPayslips(t, s)
	ali := payslipByEmployeeRow(t, rows, "emp-ali")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/approve", fmt.Sprintf(`{"version":%d}`, ali.Version), http.StatusOK)
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/pay",
		fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, ali.Version+1, account), http.StatusOK)
	entryID := payslipEntryID(t, s, ali.ID)
	var partyID string
	if err := s.db.QueryRow(`SELECT counterparty_party_id::text FROM expenses.expenses WHERE org_id=$1 AND id=$2`, testutil.OrgID, entryID).Scan(&partyID); err != nil {
		t.Fatal(err)
	}
	// The entry carries the earnings (gross plus KPI bonus), in Rial minor units.
	earnings := fmt.Sprint(parseMinor(t, ali.Gross) + parseMinor(t, ali.KPI))

	// The positive control: a reader with payroll read sees the amount.
	admin := mustCall(t, s, s.token, http.MethodGet, "/api/v1/entries/"+entryID, "", http.StatusOK)
	if !strings.Contains(admin, earnings) {
		t.Fatalf("admin does not see the earnings amount %s in %s", earnings, admin)
	}

	// The accountant has finance reads and no payroll read.
	paths := []string{
		"/api/v1/entries",
		"/api/v1/entries/" + entryID,
		"/api/v1/payments",
		"/api/v1/entries/" + entryID + "/revisions",
	}
	for _, path := range paths {
		status, raw := call(t, s, s.accountantToken, http.MethodGet, path, "")
		if status != http.StatusOK {
			t.Fatalf("GET %s as accountant = %d: %s", path, status, raw)
		}
		if strings.Contains(raw, earnings) {
			t.Fatalf("GET %s leaks the earnings amount %s to a reader without payroll read: %s", path, earnings, raw)
		}
		if strings.Contains(raw, partyID) {
			t.Fatalf("GET %s leaks the payroll party to a reader without payroll read: %s", path, raw)
		}
		if strings.Contains(raw, "فیش حقوقی "+period) {
			t.Fatalf("GET %s leaks the payroll title to a reader without payroll read: %s", path, raw)
		}
	}
	mustCall(t, s, s.accountantToken, http.MethodGet, "/api/v1/people/payslips?period="+period, "", http.StatusForbidden)
}

// parseMinor reads a whole-number amount the API returned as text.
func parseMinor(t testing.TB, text string) int64 {
	t.Helper()
	var value int64
	if _, err := fmt.Sscan(text, &value); err != nil {
		t.Fatalf("parse amount %q: %v", text, err)
	}
	return value
}
