package store

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/reports"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestValidateReportSource(t *testing.T) {
	cases := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{raw: "entries", want: reports.ReportSourceEntries},
		{raw: "ledger", want: reports.ReportSourceLedger},
		{raw: " ledger ", want: reports.ReportSourceLedger},
		{raw: "", wantErr: true},
		{raw: "   ", wantErr: true},
		{raw: "LEDGER", wantErr: true},
		{raw: "entries_v2", wantErr: true},
		{raw: "other", wantErr: true},
	}
	for _, tc := range cases {
		got, err := ValidateReportSource(tc.raw)
		if tc.wantErr {
			if !errors.Is(err, ErrInvalidReportSource) {
				t.Errorf("ValidateReportSource(%q) err = %v, want ErrInvalidReportSource", tc.raw, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("ValidateReportSource(%q) unexpected err = %v", tc.raw, err)
		}
		if got != tc.want {
			t.Errorf("ValidateReportSource(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestSetReportSourceValidation(t *testing.T) {
	reader := NewReportReader(nil)
	if _, err := reader.SetReportSource(context.Background(), uuid.Nil, reports.ReportSourceLedger); !errors.Is(err, ErrNoOrganization) {
		t.Fatalf("nil org err = %v, want ErrNoOrganization", err)
	}
	if _, err := reader.SetReportSource(context.Background(), uuid.New(), "invalid"); !errors.Is(err, ErrInvalidReportSource) {
		t.Fatalf("invalid source err = %v, want ErrInvalidReportSource", err)
	}
}

func TestSetReportSourcePersistence(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	reader := NewReportReader(db)
	orgA := uuid.New()
	orgB := uuid.New()
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	got, err := reader.ReportSource(ctxA)
	if err != nil {
		t.Fatalf("initial ReportSource(orgA): %v", err)
	}
	if got != reports.ReportSourceEntries {
		t.Fatalf("initial ReportSource(orgA) = %q, want %q", got, reports.ReportSourceEntries)
	}

	stored, err := reader.SetReportSource(context.Background(), orgA, reports.ReportSourceLedger)
	if err != nil {
		t.Fatalf("SetReportSource(orgA, ledger): %v", err)
	}
	if stored != reports.ReportSourceLedger {
		t.Fatalf("stored = %q, want %q", stored, reports.ReportSourceLedger)
	}

	got, err = reader.ReportSource(ctxA)
	if err != nil {
		t.Fatalf("ReportSource(orgA) after set: %v", err)
	}
	if got != reports.ReportSourceLedger {
		t.Fatalf("ReportSource(orgA) = %q, want %q", got, reports.ReportSourceLedger)
	}

	gotB, err := reader.ReportSource(ctxB)
	if err != nil {
		t.Fatalf("ReportSource(orgB): %v", err)
	}
	if gotB != reports.ReportSourceEntries {
		t.Fatalf("ReportSource(orgB) = %q, want %q (RLS isolation)", gotB, reports.ReportSourceEntries)
	}

	stored, err = reader.SetReportSource(context.Background(), orgA, reports.ReportSourceEntries)
	if err != nil {
		t.Fatalf("SetReportSource(orgA, entries): %v", err)
	}
	if stored != reports.ReportSourceEntries {
		t.Fatalf("stored = %q, want %q", stored, reports.ReportSourceEntries)
	}
}
