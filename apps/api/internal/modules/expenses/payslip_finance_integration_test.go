package expenses

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestPayslipEntryAndPaymentKeepRialWorkPay posts the finance entry and the net pay of a
// payslip whose total is not a whole Toman (a work line of 12345 Rial). The entry must
// carry the payslip total exactly, and the payment must be accepted: the entered Toman
// text keeps its Rial digit, so the table's amount_minor_units = entered_amount * 10 check
// holds.
func TestPayslipEntryAndPaymentKeepRialWorkPay(t *testing.T) {
	h := setupReconciliationHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if _, err := h.db.Exec(`INSERT INTO expenses.expense_categories
		(id, org_id, parent_id, depth, nature, slug, name_fa, name_en, standard_category_code, field_toggles, sort_order)
		SELECT gen_random_uuid(), $1, NULL, 1, 'staff', 'salary', 'حقوق', 'Salary', 'salary', '{}'::jsonb, 30
		WHERE NOT EXISTS (SELECT 1 FROM expenses.expense_categories WHERE org_id = $1 AND slug = 'salary')`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	const payslipTotal = int64(12345)
	payslipID := uuid.New()
	ledger := NewPayslipLedger(h.store)

	tx, err := h.db.BeginTx(orgCtx, nil)
	if err != nil {
		t.Fatal(err)
	}
	entryID, err := ledger.PostEntryTx(orgCtx, tx, PayslipEntry{
		PayslipID: payslipID, PartyID: h.supplierID, Period: "2026-11",
		OccurredAt: time.Now().UTC().Add(-time.Hour), EarningsMinor: payslipTotal, Version: 1, Actor: "payroll-test",
	})
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("PostEntryTx: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	var minor int64
	var wholeEntered bool
	if err := h.db.QueryRowContext(orgCtx, `SELECT amount_minor_units::bigint, entered_amount = 1234.5
		FROM expenses.expenses WHERE org_id=$1 AND id=$2`, testutil.OrgID, entryID).Scan(&minor, &wholeEntered); err != nil {
		t.Fatal(err)
	}
	if minor != payslipTotal {
		t.Fatalf("entry amount_minor_units = %d, payslip total = %d", minor, payslipTotal)
	}
	if !wholeEntered {
		t.Fatalf("entry entered_amount is not 1234.5 Toman for %d Rial", payslipTotal)
	}

	account := h.createMoneyAccount(t, "cash_box", "صندوق حقوق", &h.siteA)
	tx, err = h.db.BeginTx(orgCtx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.PayTx(orgCtx, tx, PayslipPayment{
		PayslipID: payslipID, EntryID: entryID, PartyID: h.supplierID,
		MoneyAccountID: uuid.MustParse(account.ID), AmountMinor: payslipTotal, Method: "cash",
		PaidAt: time.Now().UTC(), Actor: "payroll-test",
	}); err != nil {
		_ = tx.Rollback()
		t.Fatalf("PayTx: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	var paidMinor int64
	if err := h.db.QueryRowContext(orgCtx, `SELECT amount_minor_units::bigint FROM expenses.payments
		WHERE org_id=$1 AND reference = $2 AND voided_at IS NULL`, testutil.OrgID, "فیش حقوقی "+payslipID.String()).Scan(&paidMinor); err != nil {
		t.Fatal(err)
	}
	if paidMinor != payslipTotal {
		t.Fatalf("payment amount_minor_units = %d, payslip net = %d", paidMinor, payslipTotal)
	}
}
