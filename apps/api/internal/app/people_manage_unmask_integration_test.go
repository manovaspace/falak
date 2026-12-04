package app_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

// seedPayrollExpenseForUnmask posts one payroll-sourced expense and returns its id.
func seedPayrollExpenseForUnmask(t *testing.T, s *modeServer) string {
	t.Helper()
	var catID uuid.UUID
	if err := s.db.QueryRow(`SELECT id FROM expenses.expense_categories WHERE org_id=$1 LIMIT 1`, testutil.OrgID).Scan(&catID); err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	if _, err := s.db.Exec(`
		INSERT INTO expenses.expenses (
			id, org_id, type, title, category_id, currency_code, denomination_code, entered_amount, amount_minor_units,
			notes, purchase_at, extras, source_module, source_type, source_id, source_version,
			uploader_subject, version, record_status, posted_at
		) VALUES (
			$1, $2, 'out', 'July Payroll - Ali Rezaei', $3, 'IRR', 'toman', 35000000, 35000000,
			'Base salary note', NOW(), $4::jsonb, 'people', 'payroll_run', $5, '1',
			'payroll-bot', 1, 'posted', NOW()
		)`, id, testutil.OrgID, catID,
		`{"source_module":"people","salary":"35000000","person_name":"Ali Rezaei","national_code":"0012345678"}`,
		uuid.NewString(),
	); err != nil {
		t.Fatal(err)
	}
	return id.String()
}

// TestPeopleManageAloneMasksPayrollExpense runs a custom role that holds people.manage
// and finance.entries.read, but not people.payroll.read, through the real authorizer
// with every module's catalog registered. The payroll amounts, title, person and
// extras must come back masked. The same row read by a caller with people.payroll.read
// shows the amounts, so the fixture really carries them.
func TestPeopleManageAloneMasksPayrollExpense(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	path := "/api/v1/expenses/" + seedPayrollExpenseForUnmask(t, s)

	manager := tokenWithPermissions(t, s, "unmask-manager", "people.manage", "finance.entries.read")
	masked := mustCall(t, s, manager, http.MethodGet, path, "", http.StatusOK)
	for _, leaked := range []string{"35000000", "Ali Rezaei", "0012345678"} {
		if strings.Contains(masked, leaked) {
			t.Fatalf("people.manage without people.payroll.read saw unmasked payroll value %q: %s", leaked, masked)
		}
	}

	reader := tokenWithPermissions(t, s, "unmask-payroll-reader", "people.payroll.read", "finance.entries.read")
	full := mustCall(t, s, reader, http.MethodGet, path, "", http.StatusOK)
	if !strings.Contains(full, "35000000") {
		t.Fatalf("people.payroll.read caller does not see the payroll amount (fixture check): %s", full)
	}
}
