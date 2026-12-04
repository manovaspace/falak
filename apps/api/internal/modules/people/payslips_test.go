package people

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/google/uuid"
)

func TestTomanToRialMinorUnits(t *testing.T) {
	got, ok := tomanToMinor(12345678)
	if !ok || got != 123456780 || formatMinor(got) != "123456780" {
		t.Fatalf("12,345,678 Toman = %d, %v; want 123456780 Rial minor units", got, ok)
	}
	if got, ok := tomanToMinor(-500); !ok || got != -5000 {
		t.Fatalf("-500 Toman = %d, %v; want -5000 (a negative net pay keeps its sign)", got, ok)
	}
	for _, bad := range []float64{1.5, math.NaN(), math.Inf(1), 1e16} {
		if _, ok := tomanToMinor(bad); ok {
			t.Fatalf("tomanToMinor(%v) accepted a value that is not a whole, bounded Toman amount", bad)
		}
	}
}

func TestValidPeriodIsGregorianYearMonth(t *testing.T) {
	for _, ok := range []string{"2026-11", "2026-01", "2027-12"} {
		if !ValidPeriod(ok) {
			t.Fatalf("%q refused", ok)
		}
	}
	for _, bad := range []string{"2026-13", "2026-00", "202611", "2026-1", "2026-11-01", " 2026-11", ""} {
		if ValidPeriod(bad) {
			t.Fatalf("%q accepted", bad)
		}
	}
}

// TestBuildPayslipPlanCountsWhatIsNotDrafted covers the employees generation
// skips: inactive, unlinked and not whole Toman. Only the paid one is drafted.
func TestBuildPayslipPlanCountsWhatIsNotDrafted(t *testing.T) {
	doc := []byte(`{
		"schemaVersion": 1,
		"employees": [
			{"id": "linked", "name": "A", "baseWageToman": 1000, "allowances": {}, "deductions": {}, "active": true},
			{"id": "unlinked", "name": "B", "baseWageToman": 1000, "allowances": {}, "deductions": {}, "active": true},
			{"id": "inactive", "name": "C", "baseWageToman": 1000, "allowances": {}, "deductions": {}, "active": false},
			{"id": "fraction", "name": "D", "baseWageToman": 1000.5, "allowances": {}, "deductions": {}, "active": true}
		],
		"categories": [],
		"evaluations": []
	}`)
	links := map[string]EmployeeLink{
		"linked":   {EmployeeID: "linked", PartyID: uuid.New(), EngagementID: uuid.New()},
		"inactive": {EmployeeID: "inactive", PartyID: uuid.New(), EngagementID: uuid.New()},
		"fraction": {EmployeeID: "fraction", PartyID: uuid.New(), EngagementID: uuid.New()},
	}
	plan, err := BuildPayslipPlan(doc, "2026-11", links)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Drafts) != 1 || plan.Drafts[0].EmployeeID != "linked" {
		t.Fatalf("drafts = %+v, want only the linked active employee", plan.Drafts)
	}
	if plan.Inactive != 1 || plan.Unlinked != 1 || plan.Invalid != 1 {
		t.Fatalf("counts inactive %d unlinked %d invalid %d, want 1 1 1", plan.Inactive, plan.Unlinked, plan.Invalid)
	}
	if plan.Drafts[0].NetMinor != 10000 || plan.Drafts[0].Lines[0].AmountMinor != 10000 {
		t.Fatalf("draft amounts = %+v", plan.Drafts[0])
	}
}

func TestPayslipLinesTrackEveryAllowanceAndDeduction(t *testing.T) {
	doc := []byte(`{
		"schemaVersion": 1,
		"employees": [
			{"id": "e", "name": "E", "baseWageToman": 100, "allowances": {"food": 5, "housing": 7}, "deductions": {"tax": 3}, "active": true}
		],
		"categories": [{"id": "q", "maxBonusToman": 10, "metrics": [{"id": "m"}]}],
		"evaluations": [{"employeeId": "e", "period": "2026-11", "scores": {"m": 1}}]
	}`)
	links := map[string]EmployeeLink{"e": {EmployeeID: "e", PartyID: uuid.New(), EngagementID: uuid.New()}}
	plan, err := BuildPayslipPlan(doc, "2026-11", links)
	if err != nil || len(plan.Drafts) != 1 {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
	draft := plan.Drafts[0]
	// base, food, housing, the q bonus, tax: five lines, in that order.
	wantKinds := []string{LineBase, LineAllowance, LineAllowance, LineKPIBonus, LineDeduction}
	if len(draft.Lines) != len(wantKinds) {
		t.Fatalf("lines = %+v", draft.Lines)
	}
	for i, kind := range wantKinds {
		if draft.Lines[i].Kind != kind || draft.Lines[i].Position != i+1 {
			t.Fatalf("line %d = %+v, want kind %s", i, draft.Lines[i], kind)
		}
	}
	if draft.NetMinor != (100+5+7+10-3)*10 || draft.GrossMinor != (100+5+7)*10 {
		t.Fatalf("gross %d net %d", draft.GrossMinor, draft.NetMinor)
	}
	// The snapshot must serialize: revisions store it as JSON.
	if _, err := json.Marshal(snapshot(draft.payslip(nil))); err != nil {
		t.Fatal(err)
	}
}
