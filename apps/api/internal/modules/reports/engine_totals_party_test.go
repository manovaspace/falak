package reports

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestComputeTotalsGroupByPartyMonthPaymentStatusAndMasking(t *testing.T) {
	pegahID := uuid.New()
	artaID := uuid.New()
	novinID := uuid.New()
	landlordID := uuid.New()
	staffID := uuid.New()
	siteID := uuid.New()
	peopleSrc := "people"

	entries := []EntryRecord{
		{
			ID:                  uuid.New(),
			Type:                EntryTypeOut,
			AmountMinorUnits:    638000000, // 63,800,000 TOMAN
			OccurredAt:          time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC),
			SiteID:              &siteID,
			CounterpartyPartyID: &pegahID,
			CounterpartyName:    "پروتئین پگاه",
			PartyRoles:          []string{"supplier"},
			PaymentStatus:       "paid",
		},
		{
			ID:                  uuid.New(),
			Type:                EntryTypeOut,
			AmountMinorUnits:    385000000, // 38,500,000 TOMAN
			OccurredAt:          time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC),
			SiteID:              &siteID,
			CounterpartyPartyID: &artaID,
			CounterpartyName:    "آرتا",
			PartyRoles:          []string{"supplier"},
			PaymentStatus:       "unpaid",
		},
		{
			ID:                  uuid.New(),
			Type:                EntryTypeOut,
			AmountMinorUnits:    161500000, // 16,150,000 TOMAN
			OccurredAt:          time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC),
			SiteID:              &siteID,
			CounterpartyPartyID: &novinID,
			CounterpartyName:    "بسته‌بندی نوین",
			PartyRoles:          []string{"supplier"},
			PaymentStatus:       "partial",
		},
		{
			ID:                  uuid.New(),
			Type:                EntryTypeOut,
			AmountMinorUnits:    450000000, // 45,000,000 TOMAN landlord
			OccurredAt:          time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC),
			SiteID:              &siteID,
			CounterpartyPartyID: &landlordID,
			CounterpartyName:    "مالک ملک",
			PartyRoles:          []string{"landlord"},
			PaymentStatus:       "paid",
		},
		{
			ID:               uuid.New(),
			Type:             EntryTypeOut,
			AmountMinorUnits: 200000000, // payroll
			OccurredAt:       time.Date(2026, 12, 12, 14, 0, 0, 0, time.UTC),
			SiteID:           &siteID,
			PersonPartyID:    &staffID,
			PersonName:       "کارمند نمونه",
			PartyRoles:       []string{"staff"},
			CategorySlug:     "payroll",
			SourceModule:     &peopleSrc,
			PaymentStatus:    "paid",
		},
	}

	// 1. Top 3 suppliers ranked descending excludes landlord and payroll.
	topSuppliers, err := ComputeTotals(entries, nil, GroupByParty, ReportFilter{
		Unit:      UnitTOMAN,
		EntryType: EntryTypeOut,
		PartyRole: "supplier",
		SortBy:    "total_desc",
		Limit:     3,
	}, 0)
	if err != nil {
		t.Fatalf("ComputeTotals(party) err = %v", err)
	}
	if len(topSuppliers.Groups) != 3 {
		t.Fatalf("topSuppliers len = %d, want 3", len(topSuppliers.Groups))
	}
	if topSuppliers.Groups[0].Label != "پروتئین پگاه" || topSuppliers.Groups[0].Amount != "63800000" {
		t.Fatalf("rank 1 = %+v", topSuppliers.Groups[0])
	}
	if topSuppliers.Groups[1].Label != "آرتا" || topSuppliers.Groups[1].Amount != "38500000" {
		t.Fatalf("rank 2 = %+v", topSuppliers.Groups[1])
	}
	if topSuppliers.Groups[2].Label != "بسته‌بندی نوین" || topSuppliers.Groups[2].Amount != "16150000" {
		t.Fatalf("rank 3 = %+v", topSuppliers.Groups[2])
	}

	// 2. Payroll masking in GroupByParty when CanReadPayroll = false.
	maskedRep, err := ComputeTotals(entries, nil, GroupByParty, ReportFilter{
		Unit:           UnitTOMAN,
		CanReadPayroll: false,
	}, 0)
	if err != nil {
		t.Fatalf("ComputeTotals(masked) err = %v", err)
	}
	foundMasked := false
	for _, g := range maskedRep.Groups {
		if g.Key == "masked:payroll" && g.Masked {
			foundMasked = true
		}
		if g.Label == "کارمند نمونه" {
			t.Fatalf("payroll person leaked when CanReadPayroll=false: %+v", g)
		}
	}
	if !foundMasked {
		t.Fatalf("expected masked:payroll bucket in %+v", maskedRep.Groups)
	}

	// 3. GroupByMonth and GroupByPaymentStatus succeed.
	if _, err := ComputeTotals(entries, nil, GroupByMonth, ReportFilter{Unit: UnitTOMAN, CanReadPayroll: true}, 0); err != nil {
		t.Fatalf("ComputeTotals(month) err = %v", err)
	}
	psRep, err := ComputeTotals(entries, nil, GroupByPaymentStatus, ReportFilter{Unit: UnitTOMAN, CanReadPayroll: true}, 0)
	if err != nil {
		t.Fatalf("ComputeTotals(payment_status) err = %v", err)
	}
	if len(psRep.Groups) != 3 {
		t.Fatalf("payment_status groups = %d, want 3 (paid, unpaid, partial)", len(psRep.Groups))
	}
}
