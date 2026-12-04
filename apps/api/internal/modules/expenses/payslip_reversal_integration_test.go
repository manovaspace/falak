package expenses

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// seedVoidClosesDiscrepancy builds the scenario where voiding a payment closes a
// reconciliation discrepancy: an opening balance of 500,000, a payment of 40,000 paid
// before the reconciliation, then a count of 500,000 (the balance without the payment).
// The reconciliation records a discrepancy of +40,000 that voiding the payment explains.
func seedVoidClosesDiscrepancy(t *testing.T, h *reconciliationHarness, label string) (uuid.UUID, uuid.UUID) {
	t.Helper()
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	t0 := time.Now().UTC().Add(-72 * time.Hour).Truncate(time.Second)
	box := h.createMoneyAccount(t, "cash_box", label, &h.siteA)
	h.seedOpening(t, box.ID, 500_000, t0)
	payment := decodeJSONBody[FinancePayment](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/payments", map[string]any{
		"direction": "out", "money_account_id": box.ID, "amount": "40000", "method": "cash",
		"paid_at": time.Now().UTC().Add(-2 * time.Hour).Format(time.RFC3339), "counterparty_party_id": h.supplierID.String(),
	}), http.StatusCreated)
	rec := decodeJSONBody[Reconciliation](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/money-accounts/"+box.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 500_000,
		"reason":                "پرداخت ثبت‌نشده",
	}), http.StatusCreated)
	discID := uuid.MustParse(*rec.DiscrepancyID)
	disc, err := h.discrepancyStore.Get(orgCtx, discID)
	if err != nil {
		t.Fatal(err)
	}
	if disc.Status != discrepancies.StatusOpen {
		t.Fatalf("setup: discrepancy %s = %s, want open before the void", label, disc.Status)
	}
	return discID, uuid.MustParse(payment.ID)
}

// TestPayslipPaymentReversalRunsTheFinanceVoidSteps checks that a payslip reversal runs
// the same steps as a normal finance void of a payment: the refund event and the
// reconciliation self-close. Both paths start from the same scenario and must leave
// the discrepancy in the same state.
func TestPayslipPaymentReversalRunsTheFinanceVoidSteps(t *testing.T) {
	h := setupReconciliationHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	normalDisc, normalPayment := seedVoidClosesDiscrepancy(t, h, "صندوق عادی")
	res := h.req(t, "rec-admin", http.MethodPost, "/api/v1/payments/"+normalPayment.String()+"/void", map[string]any{
		"reason": "reversal parity check",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("normal finance void = %d", res.StatusCode)
	}
	normalAfter, err := h.discrepancyStore.Get(orgCtx, normalDisc)
	if err != nil {
		t.Fatal(err)
	}
	if normalAfter.Status != discrepancies.StatusResolved {
		t.Fatalf("a normal void left the explained discrepancy %s", normalAfter.Status)
	}

	ledgerDisc, ledgerPayment := seedVoidClosesDiscrepancy(t, h, "صندوق قسطی")
	tx, err := h.db.BeginTx(orgCtx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := NewPayslipLedger(h.store).VoidPaymentTx(orgCtx, tx, ledgerPayment, "rec-admin", "reversal parity check"); err != nil {
		_ = tx.Rollback()
		t.Fatalf("payslip reversal: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	ledgerAfter, err := h.discrepancyStore.Get(orgCtx, ledgerDisc)
	if err != nil {
		t.Fatal(err)
	}

	if ledgerAfter.Status != normalAfter.Status || ledgerAfter.Status != discrepancies.StatusResolved {
		t.Fatalf("discrepancy after the payslip reversal = %s, after a normal void = %s", ledgerAfter.Status, normalAfter.Status)
	}
	for name, id := range map[string]uuid.UUID{"normal": normalPayment, "payslip": ledgerPayment} {
		var voided int
		if err := h.db.QueryRowContext(orgCtx, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND id=$2 AND voided_at IS NOT NULL`, testutil.OrgID, id).Scan(&voided); err != nil {
			t.Fatal(err)
		}
		if voided != 1 {
			t.Fatalf("%s void did not void the payment", name)
		}
		var refunds int
		if err := h.db.QueryRowContext(orgCtx, `SELECT count(*) FROM outbox_events WHERE subject=$1 AND envelope::text LIKE '%' || $2 || '%'`, PaymentRefundedSubject, id.String()).Scan(&refunds); err != nil {
			t.Fatal(err)
		}
		if refunds != 1 {
			t.Fatalf("%s void published %d refund events, want 1", name, refunds)
		}
	}
}

// TestPayslipPaymentReversalRefusesAClosedPeriod checks that a reversal of a payment in
// a closed fiscal period is refused, the payment stays live, and the normal void gives
// the same refusal.
func TestPayslipPaymentReversalRefusesAClosedPeriod(t *testing.T) {
	h := setupReconciliationHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	_, payment := seedVoidClosesDiscrepancy(t, h, "صندوق بسته")

	h.store.WithPeriodChecker(&stubClosedPeriodChecker{closedBefore: time.Now().Add(time.Hour)})

	tx, err := h.db.BeginTx(orgCtx, nil)
	if err != nil {
		t.Fatal(err)
	}
	err = NewPayslipLedger(h.store).VoidPaymentTx(orgCtx, tx, payment, "rec-admin", "closed period check")
	_ = tx.Rollback()
	if !errors.Is(err, ErrPeriodClosed) {
		t.Fatalf("reversal in a closed period = %v, want ErrPeriodClosed", err)
	}
	if res := h.req(t, "rec-admin", http.MethodPost, "/api/v1/payments/"+payment.String()+"/void", map[string]any{
		"reason": "closed period check",
	}); res.StatusCode != http.StatusForbidden {
		t.Fatalf("normal void in a closed period = %d, want 403", res.StatusCode)
	}
	var live int
	if err := h.db.QueryRowContext(orgCtx, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND id=$2 AND voided_at IS NULL`, testutil.OrgID, payment).Scan(&live); err != nil {
		t.Fatal(err)
	}
	if live != 1 {
		t.Fatalf("a refused reversal voided the payment")
	}
}
