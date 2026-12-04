package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/app"
)

// staffReport is the part of the profit-and-loss report that holds staff costs.
type staffReport struct {
	Staff struct {
		Total         string `json:"total"`
		PayrollMasked bool   `json:"payroll_masked"`
		ByPerson      []struct {
			PersonID string `json:"person_id"`
		} `json:"by_person"`
	} `json:"staff"`
}

// TestPayrollStaffTotalIsTheSameForAFinanceReader checks that the staff total in the
// profit-and-loss report is the same for a reader without payroll read as for admin:
// the payroll rows are masked, not removed. It also checks that a reader without payroll
// read gets no per-person row for payroll.
func TestPayrollStaffTotalIsTheSameForAFinanceReader(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	f := setupPayrollReadFixture(t, s)
	var entry struct {
		AmountMinor string `json:"amount_minor_units"`
	}
	decodeCall(t, s, s.token, http.MethodGet, "/api/v1/entries/"+f.entryID, "", &entry)
	payslipAmount := parseMinor(t, entry.AmountMinor)

	const path = "/api/v1/reports/profit-and-loss?from=2000-01-01&to=2100-01-01&unit=IRR"
	var admin, accountant staffReport
	decodeCall(t, s, s.token, http.MethodGet, path, "", &admin)
	decodeCall(t, s, s.accountantToken, http.MethodGet, path, "", &accountant)

	if admin.Staff.Total != accountant.Staff.Total {
		t.Fatalf("staff total differs: admin %s, finance reader %s", admin.Staff.Total, accountant.Staff.Total)
	}
	if total := parseMinor(t, admin.Staff.Total); total < payslipAmount {
		t.Fatalf("staff total %d does not include the payslip amount %d", total, payslipAmount)
	}
	if accountant.Staff.PayrollMasked != true {
		t.Errorf("finance reader's staff section is not marked payroll_masked")
	}
	if len(accountant.Staff.ByPerson) != 0 {
		t.Errorf("finance reader gets %d per-person staff rows, want none", len(accountant.Staff.ByPerson))
	}
	// The report is an aggregate, so the masked total stays. It must not name the person
	// or carry the party.
	raw := mustCall(t, s, s.accountantToken, http.MethodGet, path, "", http.StatusOK)
	if strings.Contains(raw, f.partyID) {
		t.Errorf("profit-and-loss leaks the payroll party %s to a reader without payroll read", f.partyID)
	}
	for _, name := range payrollDemoNames(t, "emp-ali") {
		if strings.Contains(raw, name) {
			t.Errorf("profit-and-loss names the employee %q to a reader without payroll read", name)
		}
	}
}

// TestPayrollMoneyAccountBalancesAreTheSameForAFinanceReader checks that the money
// account detail, the account list and the reconciliation system balance are the same
// for a reader without payroll read as for admin.
func TestPayrollMoneyAccountBalancesAreTheSameForAFinanceReader(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	f := setupPayrollReadFixture(t, s)

	detail := "/api/v1/money-accounts/" + f.account
	adminDetail := accountJSON(t, s, s.token, detail)
	accountantDetail := accountJSON(t, s, s.accountantToken, detail)
	if !reflect.DeepEqual(adminDetail, accountantDetail) {
		t.Errorf("money account detail differs for the finance reader:\nadmin:      %v\naccountant: %v", adminDetail, accountantDetail)
	}

	adminList := mustCall(t, s, s.token, http.MethodGet, "/api/v1/money-accounts", "", http.StatusOK)
	accountantList := mustCall(t, s, s.accountantToken, http.MethodGet, "/api/v1/money-accounts", "", http.StatusOK)
	if balancesOf(t, adminList) != balancesOf(t, accountantList) {
		t.Errorf("money account list balances differ:\nadmin:      %s\naccountant: %s", balancesOf(t, adminList), balancesOf(t, accountantList))
	}

	// A reconciliation with a counted balance equal to the balance admin sees reports
	// that balance as the system balance. Admin's own reconcile is not run here: it would
	// post a balancing adjustment and change the balance for the next reader.
	var balance struct {
		Balance int64 `json:"balance_minor_units"`
	}
	decodeCall(t, s, s.token, http.MethodGet, detail, "", &balance)
	accountantSystem := reconcileSystemBalance(t, s, s.accountantToken, f.account, balance.Balance)
	if accountantSystem != balance.Balance {
		t.Errorf("reconciliation system balance for the finance reader = %d, want admin's balance %d", accountantSystem, balance.Balance)
	}
}

// accountJSON returns a money account without its per-caller allowed actions.
func accountJSON(t *testing.T, s *modeServer, token, path string) map[string]any {
	t.Helper()
	var out map[string]any
	decodeCall(t, s, token, http.MethodGet, path, "", &out)
	delete(out, "allowed_actions")
	return out
}

// balancesOf returns the id and balance of every money account in a list, for comparison.
func balancesOf(t *testing.T, raw string) string {
	t.Helper()
	var list []struct {
		ID      string `json:"id"`
		Balance int64  `json:"balance_minor_units"`
	}
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		t.Fatalf("decode money account list: %v: %s", err, raw)
	}
	out := ""
	for _, item := range list {
		out += fmt.Sprintf("%s=%d;", item.ID, item.Balance)
	}
	return out
}

// reconcileSystemBalance records a reconciliation and returns the system balance it reports.
func reconcileSystemBalance(t *testing.T, s *modeServer, token, account string, counted int64) int64 {
	t.Helper()
	var out struct {
		SystemBalanceMinor int64 `json:"system_balance_minor"`
	}
	body := fmt.Sprintf(`{"counted_balance_minor":%d,"reason":"aggregate check"}`, counted)
	decodeCall(t, s, token, http.MethodPost, "/api/v1/money-accounts/"+account+"/reconciliations", body, &out)
	return out.SystemBalanceMinor
}
