package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// paidForVoid is an approved and paid payslip: the state a payment reversal starts from.
type paidForVoid struct {
	id, account, payment, entry string
	version                     int64
	gross, kpi, net             string
}

// payAliForVoid approves and pays Ali's payslip as admin.
func payAliForVoid(t *testing.T, s *modeServer) paidForVoid {
	t.Helper()
	rows, account, period := seedPayslips(t, s)
	ali := payslipByEmployeeRow(t, rows, "emp-ali")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/approve", fmt.Sprintf(`{"version":%d}`, ali.Version), http.StatusOK)
	approved := payslipByEmployeeRow(t, listPayslips(t, s, s.token, period), "emp-ali")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/pay",
		fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, approved.Version, account), http.StatusOK)
	paid := payslipByEmployeeRow(t, listPayslips(t, s, s.token, period), "emp-ali")
	return paidForVoid{
		id: ali.ID, account: account, payment: payslipPaymentID(t, s, ali.ID), entry: payslipEntryID(t, s, ali.ID),
		version: paid.Version, gross: ali.Gross, kpi: ali.KPI, net: ali.Net,
	}
}

// voidPaymentBody is the request body of the payment reversal.
func voidPaymentBody(version int64, reason string) string {
	return fmt.Sprintf(`{"version":%d,"reason":%q}`, version, reason)
}

// tokenWithPermissions signs an access token for a subject whose only role grants
// exactly the given permissions, organization-wide.
func tokenWithPermissions(t *testing.T, s *modeServer, subject string, perms ...string) string {
	t.Helper()
	role := "test-" + subject
	statements := []struct {
		query string
		args  []any
	}{
		{`INSERT INTO identity.access_subjects(subject_id,org_id,display_name) VALUES($1,$2,$1) ON CONFLICT(org_id,subject_id) DO NOTHING`, []any{subject, testutil.OrgID}},
		{`INSERT INTO identity.roles(org_id,key,name,system) VALUES($1,$2,$2,false) ON CONFLICT DO NOTHING`, []any{testutil.OrgID, role}},
		{`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, []any{testutil.OrgID, subject, role}},
	}
	for _, perm := range perms {
		statements = append(statements, struct {
			query string
			args  []any
		}{`INSERT INTO identity.role_permissions(org_id,role_key,permission) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, []any{testutil.OrgID, role, perm}})
	}
	for _, st := range statements {
		if _, err := s.db.Exec(st.query, st.args...); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := orbittoken.SignAccessToken(s.key, "test-key", subject, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestPayslipPaymentVoidReturnsThePayslipToApproved checks the reversal: the payment
// is voided, the payslip is approved again with its pay fields cleared, the revision
// is recorded, and the refund event is published as a normal payment void publishes it.
func TestPayslipPaymentVoidReturnsThePayslipToApproved(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	p := payAliForVoid(t, s)
	raw := mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+p.id+"/payment/void",
		voidPaymentBody(p.version, "paid from the wrong account"), http.StatusOK)
	var body struct {
		Status  string `json:"status"`
		Version int64  `json:"version"`
		Finance struct {
			PaymentID      *string `json:"payment_id"`
			MoneyAccountID *string `json:"money_account_id"`
			PaidAt         *string `json:"paid_at"`
		} `json:"finance"`
	}
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "approved" || body.Version <= p.version {
		t.Fatalf("payslip after the reversal = status %q version %d, want approved above %d", body.Status, body.Version, p.version)
	}
	if body.Finance.PaymentID != nil || body.Finance.MoneyAccountID != nil || body.Finance.PaidAt != nil {
		t.Fatalf("pay fields not cleared: %+v", body.Finance)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND id=$2 AND voided_at IS NOT NULL`, testutil.OrgID, p.payment); got != 1 {
		t.Fatalf("payment voided = %d, want 1", got)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM people.payslips WHERE org_id=$1 AND id=$2 AND status='approved'
		AND finance_payment_id IS NULL AND money_account_id IS NULL AND paid_at IS NULL AND finance_entry_id=$3`, testutil.OrgID, p.id, p.entry); got != 1 {
		t.Fatalf("payslip row after the reversal is not approved with cleared pay fields and its entry kept")
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND id=$2 AND record_status='posted'`, testutil.OrgID, p.entry); got != 1 {
		t.Fatalf("the salary entry is not posted after the reversal")
	}
	if got := countQuery(t, s, `SELECT count(*) FROM people.payslip_revisions WHERE org_id=$1 AND payslip_id=$2 AND action='payment_voided'`, testutil.OrgID, p.id); got != 1 {
		t.Fatalf("payment_voided revisions = %d, want 1", got)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM outbox_events WHERE subject=$1 AND envelope::text LIKE '%' || $2 || '%'`, expenses.PaymentRefundedSubject, p.payment); got != 1 {
		t.Fatalf("payment refunded events for the reversed payment = %d, want 1", got)
	}
}

// TestPayslipPaymentVoidNeedsPeopleManageAndFinanceVoid checks the permissions: the
// route needs people.manage, and the void needs finance.payments.void on the account's site.
func TestPayslipPaymentVoidNeedsPeopleManageAndFinanceVoid(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	p := payAliForVoid(t, s)
	path := "/api/v1/people/payslips/" + p.id + "/payment/void"
	body := voidPaymentBody(p.version, "reversal check")

	// An accountant holds the finance void but not people.manage.
	mustCall(t, s, s.accountantToken, http.MethodPost, path, body, http.StatusForbidden)
	// people.manage alone is not enough: the void needs finance.payments.void.
	noVoid := tokenWithPermissions(t, s, "mode-people-only", "people.manage")
	mustCall(t, s, noVoid, http.MethodPost, path, body, http.StatusForbidden)
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND id=$2 AND voided_at IS NULL`, testutil.OrgID, p.payment); got != 1 {
		t.Fatalf("a refused reversal voided the payment")
	}
	if got := countQuery(t, s, `SELECT count(*) FROM people.payslips WHERE org_id=$1 AND id=$2 AND status='paid'`, testutil.OrgID, p.id); got != 1 {
		t.Fatalf("a refused reversal changed the payslip")
	}
}

// TestPayslipPaymentVoidRefusesCleanly checks the refusals: a payslip that is not
// paid, a stale version and a payment already voided each answer a clear conflict and
// change nothing.
func TestPayslipPaymentVoidRefusesCleanly(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	rows, account, period := seedPayslips(t, s)
	ali := payslipByEmployeeRow(t, rows, "emp-ali")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/approve", fmt.Sprintf(`{"version":%d}`, ali.Version), http.StatusOK)
	approved := payslipByEmployeeRow(t, listPayslips(t, s, s.token, period), "emp-ali")
	raw := mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+ali.ID+"/payment/void",
		voidPaymentBody(approved.Version, "not paid yet"), http.StatusConflict)
	if !strings.Contains(raw, "payslip_not_paid") {
		t.Fatalf("approved payslip refusal = %s, want payslip_not_paid", raw)
	}

	// Sara's payslip is paid for the two refusals that need a paid payslip.
	sara := payslipByEmployeeRow(t, rows, "emp-sara")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+sara.ID+"/approve", fmt.Sprintf(`{"version":%d}`, sara.Version), http.StatusOK)
	saraApproved := payslipByEmployeeRow(t, listPayslips(t, s, s.token, period), "emp-sara")
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+sara.ID+"/pay",
		fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, saraApproved.Version, account), http.StatusOK)
	saraPaid := payslipByEmployeeRow(t, listPayslips(t, s, s.token, period), "emp-sara")
	saraPayment := payslipPaymentID(t, s, sara.ID)

	raw = mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+sara.ID+"/payment/void",
		voidPaymentBody(saraPaid.Version-1, "stale version"), http.StatusConflict)
	if !strings.Contains(raw, "version_conflict") {
		t.Fatalf("stale version refusal = %s, want version_conflict", raw)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND id=$2 AND voided_at IS NULL`, testutil.OrgID, saraPayment); got != 1 {
		t.Fatalf("a refused reversal voided the payment")
	}

	// A payment voided outside the payslip path is refused, not voided twice.
	if _, err := s.db.Exec(`UPDATE expenses.payments SET voided_at=now(), voided_by_subject='test', void_reason='test' WHERE org_id=$1 AND id=$2`,
		testutil.OrgID, saraPayment); err != nil {
		t.Fatal(err)
	}
	raw = mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+sara.ID+"/payment/void",
		voidPaymentBody(saraPaid.Version, "already voided"), http.StatusConflict)
	if !strings.Contains(raw, "payment_already_voided") {
		t.Fatalf("already voided refusal = %s, want payment_already_voided", raw)
	}
}

// TestPayslipRePayAfterReversalCreatesANewPayment checks the second pay: it creates a
// new payment with its own idempotency key, the entry owes its withheld deductions
// again, and the voided payment stays voided.
func TestPayslipRePayAfterReversalCreatesANewPayment(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	p := payAliForVoid(t, s)
	reversed := mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+p.id+"/payment/void",
		voidPaymentBody(p.version, "paid from the wrong account"), http.StatusOK)
	var after struct {
		Version int64 `json:"version"`
	}
	if err := json.Unmarshal([]byte(reversed), &after); err != nil {
		t.Fatal(err)
	}
	mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+p.id+"/pay",
		fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, after.Version, p.account), http.StatusOK)

	second := payslipPaymentID(t, s, p.id)
	if second == p.payment {
		t.Fatalf("the second pay returned the voided payment %s", p.payment)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND id=$2 AND voided_at IS NULL`, testutil.OrgID, second); got != 1 {
		t.Fatalf("the second payment is not live")
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND idempotency_key LIKE $2`, testutil.OrgID, "people:payslip:"+p.id+":pay%"); got != 2 {
		t.Fatalf("payments for the payslip = %d, want 2 (the voided one and the new one)", got)
	}
	// The entry owes exactly the withheld deductions: the voided payment no longer counts.
	var owed int64
	if err := s.db.QueryRow(`SELECT (e.amount_minor_units - COALESCE(SUM(pa.amount_minor_units),0))::bigint
		FROM expenses.expenses e
		LEFT JOIN expenses.payment_allocations pa ON pa.org_id=e.org_id AND pa.entry_id=e.id
		LEFT JOIN expenses.payments pay ON pay.org_id=pa.org_id AND pay.id=pa.payment_id AND pay.voided_at IS NULL
		WHERE e.org_id=$1 AND e.id=$2 AND (pa.id IS NULL OR pay.id IS NOT NULL)
		GROUP BY e.amount_minor_units`, testutil.OrgID, p.entry).Scan(&owed); err != nil {
		t.Fatal(err)
	}
	var deductions int64
	if err := s.db.QueryRow(`SELECT deduction_minor_units::bigint FROM people.payslips WHERE org_id=$1 AND id=$2`, testutil.OrgID, p.id).Scan(&deductions); err != nil {
		t.Fatal(err)
	}
	if owed != deductions {
		t.Fatalf("entry owes %d after the second pay, want its deductions %d", owed, deductions)
	}
}

// TestPayslipVoidWorksAfterPaymentReversal checks that a payslip voided after its
// payment was reversed voids its entry, which has no live payment left.
func TestPayslipVoidWorksAfterPaymentReversal(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	p := payAliForVoid(t, s)
	reversed := mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+p.id+"/payment/void",
		voidPaymentBody(p.version, "paid from the wrong account"), http.StatusOK)
	var after struct {
		Version int64 `json:"version"`
	}
	if err := json.Unmarshal([]byte(reversed), &after); err != nil {
		t.Fatal(err)
	}
	raw := mustCall(t, s, s.token, http.MethodPost, "/api/v1/people/payslips/"+p.id+"/void",
		fmt.Sprintf(`{"version":%d,"reason":"payslip posted in error"}`, after.Version), http.StatusOK)
	if !strings.Contains(raw, `"status":"void"`) {
		t.Fatalf("void response = %s, want status void", raw)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND id=$2 AND record_status <> 'posted'`, testutil.OrgID, p.entry); got != 1 {
		t.Fatalf("the salary entry was not voided with its payslip")
	}
}

// TestPayslipPaymentVoidReachesAmountsThroughPeopleManage checks the authorizer
// rule the route depends on: people.manage implies people.payroll.read, so a caller
// who can reverse a payment can also read the payslip it belongs to. The response
// carries the amounts for that caller. The masked shape for a caller without payroll
// read is covered by the handler tests in modules/people.
func TestPayslipPaymentVoidReachesAmountsThroughPeopleManage(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	p := payAliForVoid(t, s)
	token := tokenWithPermissions(t, s, "mode-payslip-desk", "people.manage", "finance.payments.void")
	mustCall(t, s, token, http.MethodGet, "/api/v1/people/payslips/"+p.id, "", http.StatusOK)
	raw := mustCall(t, s, token, http.MethodPost, "/api/v1/people/payslips/"+p.id+"/payment/void",
		voidPaymentBody(p.version, "paid from the wrong account"), http.StatusOK)
	if !strings.Contains(raw, "net_minor_units") {
		t.Fatalf("reversal for a payroll reader carries no amounts: %s", raw)
	}
	if got := countQuery(t, s, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND id=$2 AND voided_at IS NOT NULL`, testutil.OrgID, p.payment); got != 1 {
		t.Fatalf("the reversal did not void the payment")
	}
}
