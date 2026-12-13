package expenses

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBuildFrytoFixtureWithOptions_ShiftAndOrgScope(t *testing.T) {
	sites1 := DemoSites{QarenID: uuid.New(), SalmanID: uuid.New()}
	sites2 := DemoSites{QarenID: uuid.New(), SalmanID: uuid.New()}
	org1 := uuid.New()
	org2 := uuid.New()

	anchor := time.Date(2026, 12, 13, 15, 0, 0, 0, demoTehranLocation)
	f1 := BuildFrytoFixtureWithOptions(org1, sites1, anchor)
	f2 := BuildFrytoFixtureWithOptions(org2, sites2, anchor)

	if f1.ReferenceDate.Year() != 2026 || f1.ReferenceDate.Month() != 12 || f1.ReferenceDate.Day() != 13 {
		t.Fatalf("ReferenceDate = %v, want 2026-12-13", f1.ReferenceDate)
	}
	base := BuildFrytoFixture(sites1)
	if len(f1.Entries) == 0 || len(base.Entries) == 0 {
		t.Fatal("expected seeded entries")
	}
	wantDelta := 42 * 24 * time.Hour // 2026-11-01 -> 2026-12-13 = 42 days
	if gotDelta := f1.Entries[0].OccurredAt.Sub(base.Entries[0].OccurredAt); gotDelta != wantDelta {
		t.Fatalf("entry OccurredAt delta = %v, want %v", gotDelta, wantDelta)
	}
	if f1.Entries[0].ID == base.Entries[0].ID {
		t.Fatal("expected org1 entry ID to differ from unscoped base ID")
	}
	if f1.Entries[0].ID == f2.Entries[0].ID {
		t.Fatal("expected org1 and org2 entry IDs to differ")
	}
	if f1.Payments[0].ID == f2.Payments[0].ID {
		t.Fatal("expected org1 and org2 payment IDs to differ")
	}
}
