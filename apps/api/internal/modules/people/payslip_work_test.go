package people

import (
	"testing"

	"github.com/google/uuid"
)

// TestPayslipPlanAddsWorkPay pins that work-log pay adds one work line per engagement and
// raises gross and net by the work total, in Rial minor units, without any Toman conversion.
func TestPayslipPlanAddsWorkPay(t *testing.T) {
	doc := []byte(`{"employees":[{"id":"e1","baseWageToman":100,"allowances":{},"deductions":{},"active":true}],"categories":[],"evaluations":[]}`)
	party := uuid.New()
	engagement := uuid.New()
	links := map[string]EmployeeLink{"e1": {EmployeeID: "e1", PartyID: party, EngagementID: uuid.New()}}
	work := WorkPayByParty{party: {{
		EngagementID: engagement, PartyID: party, Type: WorkEngagementHourly, AmountMinor: 5000,
	}}}

	plan, err := BuildPayslipPlanWithWork(doc, "2026-06", links, work)
	if err != nil {
		t.Fatalf("BuildPayslipPlanWithWork() error = %v", err)
	}
	if len(plan.Drafts) != 1 {
		t.Fatalf("drafts = %d, want 1", len(plan.Drafts))
	}
	draft := plan.Drafts[0]
	if draft.GrossMinor != 1000+5000 || draft.NetMinor != 1000+5000 {
		t.Fatalf("gross %d net %d, want 6000 and 6000 (base 1000 Rial plus work 5000)", draft.GrossMinor, draft.NetMinor)
	}
	var found bool
	for _, line := range draft.Lines {
		if line.Kind == LineWork {
			found = true
			if line.Code != "hourly:"+engagement.String() || line.AmountMinor != 5000 {
				t.Fatalf("work line = %+v, want code hourly:<engagement> amount 5000", line)
			}
		}
	}
	if !found {
		t.Fatalf("no work line in %+v", draft.Lines)
	}

	none, err := BuildPayslipPlanWithWork(doc, "2026-06", links, nil)
	if err != nil {
		t.Fatalf("BuildPayslipPlanWithWork(nil) error = %v", err)
	}
	if none.Drafts[0].NetMinor != 1000 || len(none.Drafts[0].Lines) != 1 {
		t.Fatalf("without work pay draft = %+v, want net 1000 and only the base line", none.Drafts[0])
	}
}
