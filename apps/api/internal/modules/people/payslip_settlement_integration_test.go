package people

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

// settlementLedger is the finance side of a test store with the advance calls a
// settlement needs. Every party owes far more than any test settles.
type settlementLedger struct {
	fakeFinanceLedger
}

func (f *settlementLedger) PostAdvance(context.Context, *sql.Tx, AdvancePost) (AdvanceRecord, error) {
	return AdvanceRecord{EntryID: uuid.New(), PaymentID: uuid.New()}, nil
}

func (f *settlementLedger) OpenAdvance(context.Context, *sql.Tx, uuid.UUID) (int64, error) {
	return 1_000_000_000_000, nil
}

func (f *settlementLedger) SettleAdvance(context.Context, *sql.Tx, AdvanceSettlementPost) (AdvanceSettlementRecord, error) {
	return AdvanceSettlementRecord{RepaymentEntryID: uuid.New(), RepaymentPaymentID: uuid.New(), OffsetPaymentID: uuid.New()}, nil
}

func (f *settlementLedger) VoidAdvanceSettlement(context.Context, *sql.Tx, AdvanceSettlementRecord, string, string) error {
	return nil
}

// openSettlementStore returns a store whose finance port can settle advances.
func openSettlementStore(t *testing.T) *Store {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	return NewStore(db).WithParties(testPartyPort{store: parties.NewPostgresStore(db)}).WithFinance(&settlementLedger{})
}

// draftForAli saves the demo document, generates its payslips and returns Ali's draft.
func draftForAli(t *testing.T, store *Store, org uuid.UUID) Payslip {
	t.Helper()
	ctx := orgCtx(org)
	vectors := loadPayrollVectors(t)
	if _, err := store.Put(ctx, 0, demoRawDocument(t), "manager-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1"); err != nil {
		t.Fatal(err)
	}
	payslips, err := store.ListPayslips(ctx, vectors.Demo.Period)
	if err != nil {
		t.Fatal(err)
	}
	return payslipByEmployee(t, payslips, "emp-ali")
}

// decodeBody reads one top-level field of a JSON response body.
func decodeBody(t *testing.T, body string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return out
}

func TestPayslipDetailCarriesTheAdvanceSettlementAfterAReload(t *testing.T) {
	store := openSettlementStore(t)
	org := uuid.New()
	ali := draftForAli(t, store, org)
	app := partyLinkApp(t, store, org, identity.PermPeopleManage, identity.PermPeoplePayrollRead)
	path := "/api/v1/people/payslips/" + ali.ID.String()

	version := ali.Version
	for _, step := range []struct{ name, amount string }{
		{"set", "10000000"},
		{"change", "20000000"},
		{"zero", "0"},
	} {
		status, body := payslipRequest(t, app, http.MethodPut, path+"/advance-settlement", fmt.Sprintf(`{"version":%d,"amount_minor_units":%q}`, version, step.amount))
		if status != http.StatusOK {
			t.Fatalf("%s: PUT advance-settlement = %d %s", step.name, status, body)
		}
		answer := decodeBody(t, body)
		version = int64(answer["version"].(float64))
		if answer["advance_settlement_minor_units"] != step.amount {
			t.Fatalf("%s: settlement route answered %v, want %s", step.name, answer["advance_settlement_minor_units"], step.amount)
		}
		status, body = payslipRequest(t, app, http.MethodGet, path, "")
		if status != http.StatusOK {
			t.Fatalf("%s: GET payslip = %d %s", step.name, status, body)
		}
		reloaded := decodeBody(t, body)
		if reloaded["advance_settlement_minor_units"] != step.amount {
			t.Fatalf("%s: payslip after reload has %v, want %s", step.name, reloaded["advance_settlement_minor_units"], step.amount)
		}
	}
}

// maskedAnswer checks a payslip answer given to a caller without people.payroll.read:
// exactly the state keys, and no advance settlement. It returns the version.
func maskedAnswer(t *testing.T, name string, status int, body string) int64 {
	t.Helper()
	if status != http.StatusOK {
		t.Fatalf("%s without payroll read = %d %s", name, status, body)
	}
	answer := decodeBody(t, body)
	if len(answer) != 4 {
		t.Fatalf("%s without payroll read carries keys %v: %s", name, keysOf(answer), body)
	}
	if _, present := answer["advance_settlement_minor_units"]; present {
		t.Fatalf("%s without payroll read carries the advance settlement: %s", name, body)
	}
	return int64(answer["version"].(float64))
}

func TestMaskedPayslipActionsNeverCarryTheAdvanceSettlement(t *testing.T) {
	const account = "7d1b2c3e-4f5a-4b6c-8d7e-9f0a1b2c3d4e"
	store := openSettlementStore(t)
	org := uuid.New()
	ali := draftForAli(t, store, org)
	ctx := orgCtx(org)
	if _, err := store.SetAdvanceSettlement(ctx, ali.ID, ali.Version, 10000000, "manager-1"); err != nil {
		t.Fatal(err)
	}
	draft, err := store.GetPayslip(ctx, ali.ID)
	if err != nil {
		t.Fatal(err)
	}

	manage := partyLinkApp(t, store, org, identity.PermPeopleManage)
	both := partyLinkApp(t, store, org, identity.PermPeopleManage, identity.PermPeoplePayrollRead)
	path := "/api/v1/people/payslips/" + ali.ID.String()

	// A positive control: a caller with payroll read sees the settlement on the same payslip.
	status, body := payslipRequest(t, both, http.MethodGet, path, "")
	if status != http.StatusOK || decodeBody(t, body)["advance_settlement_minor_units"] != "10000000" {
		t.Fatalf("control: payroll read GET = %d %s", status, body)
	}

	version := draft.Version
	status, body = payslipRequest(t, manage, http.MethodPatch, path, fmt.Sprintf(`{"version":%d,"note":"checked"}`, version))
	version = maskedAnswer(t, "edit", status, body)

	status, body = payslipRequest(t, manage, http.MethodPost, path+"/approve", fmt.Sprintf(`{"version":%d}`, version))
	version = maskedAnswer(t, "approve", status, body)

	status, body = payslipRequest(t, manage, http.MethodPost, path+"/pay", fmt.Sprintf(`{"version":%d,"money_account_id":%q,"method":"cash"}`, version, account))
	maskedAnswer(t, "pay", status, body)

	// The read itself stays refused without payroll read.
	if status, body := payslipRequest(t, manage, http.MethodGet, path, ""); status != http.StatusForbidden {
		t.Fatalf("GET payslip without payroll read = %d %s, want 403", status, body)
	}
}

func TestMaskedVoidNeverCarriesTheAdvanceSettlement(t *testing.T) {
	store := openSettlementStore(t)
	org := uuid.New()
	ali := draftForAli(t, store, org)
	ctx := orgCtx(org)
	if _, err := store.SetAdvanceSettlement(ctx, ali.ID, ali.Version, 10000000, "manager-1"); err != nil {
		t.Fatal(err)
	}
	draft, err := store.GetPayslip(ctx, ali.ID)
	if err != nil {
		t.Fatal(err)
	}
	manage := partyLinkApp(t, store, org, identity.PermPeopleManage)
	path := "/api/v1/people/payslips/" + ali.ID.String()
	status, body := payslipRequest(t, manage, http.MethodPost, path+"/void", fmt.Sprintf(`{"version":%d,"reason":"entered twice"}`, draft.Version))
	maskedAnswer(t, "void", status, body)
}
