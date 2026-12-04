package people

import (
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
)

// TestMergingAPartyWithPayslipsKeepsThePayslips merges an employee's staff party,
// which has a generated payslip, into another party. Merge does not delete rows:
// it deactivates the source and repoints engagements, so the payslip keeps the
// party it was generated for and no foreign key refuses the merge.
func TestMergingAPartyWithPayslipsKeepsThePayslips(t *testing.T) {
	store := openStore(t)
	org := uuid.New()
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
	ali := payslipByEmployee(t, payslips, "emp-ali")

	partyStore := parties.NewPostgresStore(store.db)
	target, err := partyStore.CreateParty(ctx, parties.CreatePartyInput{Kind: parties.KindPerson, DisplayName: "Duplicate of Ali"})
	if err != nil {
		t.Fatalf("create target party: %v", err)
	}
	if _, err := partyStore.MergeParties(ctx, target.ID, parties.MergePartyInput{SourcePartyID: ali.PartyID, ActorSubject: "manager-1"}); err != nil {
		t.Fatalf("merge a party that has a payslip: %v", err)
	}

	kept, err := store.GetPayslip(ctx, ali.ID)
	if err != nil {
		t.Fatal(err)
	}
	if kept.PartyID != ali.PartyID || kept.Status != PayslipDraft {
		t.Fatalf("payslip after merge = party %s status %s, want the original party and draft", kept.PartyID, kept.Status)
	}
	// The employee link still names the source party, so regeneration keeps the
	// payslip as it is instead of moving it.
	again, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1")
	if err != nil {
		t.Fatalf("generate after merge: %v", err)
	}
	if again.Unchanged != 3 || again.Refreshed != 0 || again.Created != 0 {
		t.Fatalf("generation after merge = %+v, want 3 unchanged", again)
	}
}
