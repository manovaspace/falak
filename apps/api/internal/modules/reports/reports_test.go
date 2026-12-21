package reports

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func strPtr(s string) *string { return &s }

func TestMapNatureToSectionTable(t *testing.T) {
	tests := []struct {
		name          string
		entryType     string
		nature        *string
		wantOK        bool
		wantSection   ProfitAndLossSection
		wantInProfit  bool
		wantSign      int
		wantProfitSgn int
	}{
		{
			name:          "sales normal in increases profit",
			entryType:     EntryTypeIn,
			nature:        strPtr(NatureSales),
			wantOK:        true,
			wantSection:   SectionSales,
			wantInProfit:  true,
			wantSign:      1,
			wantProfitSgn: 1,
		},
		{
			name:          "sales refund out reduces net sales and profit",
			entryType:     EntryTypeOut,
			nature:        strPtr(NatureSales),
			wantOK:        true,
			wantSection:   SectionSalesRefunds,
			wantInProfit:  true,
			wantSign:      1,
			wantProfitSgn: -1,
		},
		{
			name:          "cost_of_sales normal out decreases profit",
			entryType:     EntryTypeOut,
			nature:        strPtr(NatureCostOfSales),
			wantOK:        true,
			wantSection:   SectionCostOfSales,
			wantInProfit:  true,
			wantSign:      1,
			wantProfitSgn: -1,
		},
		{
			name:          "cost_of_sales supplier refund in offsets cost and increases profit",
			entryType:     EntryTypeIn,
			nature:        strPtr(NatureCostOfSales),
			wantOK:        true,
			wantSection:   SectionCostOfSales,
			wantInProfit:  true,
			wantSign:      -1,
			wantProfitSgn: 1,
		},
		{
			name:          "staff normal out decreases profit",
			entryType:     EntryTypeOut,
			nature:        strPtr(NatureStaff),
			wantOK:        true,
			wantSection:   SectionStaff,
			wantInProfit:  true,
			wantSign:      1,
			wantProfitSgn: -1,
		},
		{
			name:          "staff repayment in offsets staff cost",
			entryType:     EntryTypeIn,
			nature:        strPtr(NatureStaff),
			wantOK:        true,
			wantSection:   SectionStaff,
			wantInProfit:  true,
			wantSign:      -1,
			wantProfitSgn: 1,
		},
		{
			name:          "operating normal out decreases profit",
			entryType:     EntryTypeOut,
			nature:        strPtr(NatureOperating),
			wantOK:        true,
			wantSection:   SectionOperating,
			wantInProfit:  true,
			wantSign:      1,
			wantProfitSgn: -1,
		},
		{
			name:          "operating refund in offsets operating cost",
			entryType:     EntryTypeIn,
			nature:        strPtr(NatureOperating),
			wantOK:        true,
			wantSection:   SectionOperating,
			wantInProfit:  true,
			wantSign:      -1,
			wantProfitSgn: 1,
		},
		{
			name:          "other_income normal in increases profit",
			entryType:     EntryTypeIn,
			nature:        strPtr(NatureOtherIncome),
			wantOK:        true,
			wantSection:   SectionOtherIncome,
			wantInProfit:  true,
			wantSign:      1,
			wantProfitSgn: 1,
		},
		{
			name:          "other_income out correction decreases profit",
			entryType:     EntryTypeOut,
			nature:        strPtr(NatureOtherIncome),
			wantOK:        true,
			wantSection:   SectionOtherIncome,
			wantInProfit:  true,
			wantSign:      -1,
			wantProfitSgn: -1,
		},
		{
			name:          "tax normal out decreases profit",
			entryType:     EntryTypeOut,
			nature:        strPtr(NatureTax),
			wantOK:        true,
			wantSection:   SectionTax,
			wantInProfit:  true,
			wantSign:      1,
			wantProfitSgn: -1,
		},
		{
			name:          "tax refund in offsets tax",
			entryType:     EntryTypeIn,
			nature:        strPtr(NatureTax),
			wantOK:        true,
			wantSection:   SectionTax,
			wantInProfit:  true,
			wantSign:      -1,
			wantProfitSgn: 1,
		},
		// Outside profit: assets, owner, financing, held_for_others, transfers NEVER change profit.
		{
			name:          "assets out purchase never changes profit",
			entryType:     EntryTypeOut,
			nature:        strPtr(NatureAssets),
			wantOK:        true,
			wantSection:   SectionOutsideProfit,
			wantInProfit:  false,
			wantSign:      -1,
			wantProfitSgn: 0,
		},
		{
			name:          "assets in disposal never changes profit",
			entryType:     EntryTypeIn,
			nature:        strPtr(NatureAssets),
			wantOK:        true,
			wantSection:   SectionOutsideProfit,
			wantInProfit:  false,
			wantSign:      1,
			wantProfitSgn: 0,
		},
		{
			name:          "owner withdrawal out never changes profit",
			entryType:     EntryTypeOut,
			nature:        strPtr(NatureOwner),
			wantOK:        true,
			wantSection:   SectionOutsideProfit,
			wantInProfit:  false,
			wantSign:      -1,
			wantProfitSgn: 0,
		},
		{
			name:          "owner contribution in never changes profit",
			entryType:     EntryTypeIn,
			nature:        strPtr(NatureOwner),
			wantOK:        true,
			wantSection:   SectionOutsideProfit,
			wantInProfit:  false,
			wantSign:      1,
			wantProfitSgn: 0,
		},
		{
			name:          "financing out lend/advance/repay never changes profit",
			entryType:     EntryTypeOut,
			nature:        strPtr(NatureFinancing),
			wantOK:        true,
			wantSection:   SectionOutsideProfit,
			wantInProfit:  false,
			wantSign:      -1,
			wantProfitSgn: 0,
		},
		{
			name:          "financing in borrow/repaid never changes profit",
			entryType:     EntryTypeIn,
			nature:        strPtr(NatureFinancing),
			wantOK:        true,
			wantSection:   SectionOutsideProfit,
			wantInProfit:  false,
			wantSign:      1,
			wantProfitSgn: 0,
		},
		{
			name:          "held_for_others (tips) in never changes profit",
			entryType:     EntryTypeIn,
			nature:        strPtr(NatureHeldForOthers),
			wantOK:        true,
			wantSection:   SectionOutsideProfit,
			wantInProfit:  false,
			wantSign:      1,
			wantProfitSgn: 0,
		},
		{
			name:          "held_for_others (tips) out payout never changes profit",
			entryType:     EntryTypeOut,
			nature:        strPtr(NatureHeldForOthers),
			wantOK:        true,
			wantSection:   SectionOutsideProfit,
			wantInProfit:  false,
			wantSign:      -1,
			wantProfitSgn: 0,
		},
		{
			name:          "transfer never changes profit",
			entryType:     EntryTypeTransfer,
			nature:        nil,
			wantOK:        true,
			wantSection:   SectionOutsideProfit,
			wantInProfit:  false,
			wantSign:      0,
			wantProfitSgn: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := MapNatureToSection(tc.entryType, tc.nature)
			if ok != tc.wantOK {
				t.Fatalf("MapNatureToSection(%q, %v) ok = %v, want %v", tc.entryType, tc.nature, ok, tc.wantOK)
			}
			if !ok {
				return
			}
			if got.Section != tc.wantSection || got.AffectsProfit != tc.wantInProfit || got.SignInSection != tc.wantSign || got.ProfitSign != tc.wantProfitSgn {
				t.Fatalf("MapNatureToSection(%q, %v) = %+v, want section=%q affects=%v sign=%d profitSign=%d",
					tc.entryType, tc.nature, got, tc.wantSection, tc.wantInProfit, got.SignInSection, got.ProfitSign)
			}
		})
	}
}

func TestOutsideProfitNaturesAndTransfersNeverChangeProfit(t *testing.T) {
	siteID := uuid.New()
	catSales := uuid.New()
	catCOGS := uuid.New()
	catStaff := uuid.New()
	catOp := uuid.New()
	catOther := uuid.New()
	catTax := uuid.New()
	catAsset := uuid.New()
	catOwner := uuid.New()
	catFin := uuid.New()
	catTips := uuid.New()

	baseEntries := []EntryRecord{
		{ID: uuid.New(), Type: EntryTypeIn, CategoryID: &catSales, CategorySlug: "sales", CategoryNameEN: "Sales", Nature: strPtr(NatureSales), AmountMinorUnits: 1000_000, SiteID: &siteID},
		{ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catSales, CategorySlug: "sales-correction", CategoryNameEN: "Sales Refund", Nature: strPtr(NatureSales), AmountMinorUnits: 100_000, SiteID: &siteID},
		{ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catCOGS, CategorySlug: "meat", CategoryNameEN: "Meat", Nature: strPtr(NatureCostOfSales), AmountMinorUnits: 270_000, SiteID: &siteID},
		{ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catStaff, CategorySlug: "salary", CategoryNameEN: "Salary", Nature: strPtr(NatureStaff), AmountMinorUnits: 180_000, SiteID: &siteID},
		{ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catOp, CategorySlug: "rent", CategoryNameEN: "Rent", Nature: strPtr(NatureOperating), AmountMinorUnits: 150_000, SiteID: &siteID},
		{ID: uuid.New(), Type: EntryTypeIn, CategoryID: &catOther, CategorySlug: "other-income", CategoryNameEN: "Other Income", Nature: strPtr(NatureOtherIncome), AmountMinorUnits: 50_000, SiteID: &siteID},
		{ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catTax, CategorySlug: "tax", CategoryNameEN: "Tax", Nature: strPtr(NatureTax), AmountMinorUnits: 30_000, SiteID: &siteID},
	}

	withOutside := append([]EntryRecord(nil), baseEntries...)
	withOutside = append(withOutside,
		EntryRecord{ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catAsset, CategorySlug: "equipment", CategoryNameEN: "Equipment", Nature: strPtr(NatureAssets), AmountMinorUnits: 500_000, SiteID: &siteID},
		EntryRecord{ID: uuid.New(), Type: EntryTypeIn, CategoryID: &catAsset, CategorySlug: "equipment", CategoryNameEN: "Equipment", Nature: strPtr(NatureAssets), AmountMinorUnits: 120_000, SiteID: &siteID},
		EntryRecord{ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catOwner, CategorySlug: "owner-withdrawal", CategoryNameEN: "Owner Draw", Nature: strPtr(NatureOwner), AmountMinorUnits: 400_000, SiteID: &siteID},
		EntryRecord{ID: uuid.New(), Type: EntryTypeIn, CategoryID: &catOwner, CategorySlug: "owner-contribution", CategoryNameEN: "Owner Contribution", Nature: strPtr(NatureOwner), AmountMinorUnits: 900_000, SiteID: &siteID},
		EntryRecord{ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catFin, CategorySlug: "loan", CategoryNameEN: "Loan", Nature: strPtr(NatureFinancing), AmountMinorUnits: 250_000, SiteID: &siteID},
		EntryRecord{ID: uuid.New(), Type: EntryTypeIn, CategoryID: &catFin, CategorySlug: "loan", CategoryNameEN: "Loan", Nature: strPtr(NatureFinancing), AmountMinorUnits: 600_000, SiteID: &siteID},
		EntryRecord{ID: uuid.New(), Type: EntryTypeIn, CategoryID: &catTips, CategorySlug: "tips", CategoryNameEN: "Tips", Nature: strPtr(NatureHeldForOthers), AmountMinorUnits: 85_000, SiteID: &siteID},
		EntryRecord{ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catTips, CategorySlug: "tips", CategoryNameEN: "Tips", Nature: strPtr(NatureHeldForOthers), AmountMinorUnits: 45_000, SiteID: &siteID},
		EntryRecord{ID: uuid.New(), Type: EntryTypeTransfer, AmountMinorUnits: 750_000},
	)

	filter := ReportFilter{Unit: UnitIRR, CanReadPayroll: true}
	basePL, err := ComputeProfitAndLoss(baseEntries, filter, 0)
	if err != nil {
		t.Fatalf("ComputeProfitAndLoss(base) error = %v", err)
	}
	fullPL, err := ComputeProfitAndLoss(withOutside, filter, 0)
	if err != nil {
		t.Fatalf("ComputeProfitAndLoss(withOutside) error = %v", err)
	}

	// Net sales = 1,000,000 - 100,000 = 900,000
	// Gross profit = 900,000 - 270,000 = 630,000; food cost % = 270,000 / 900,000 = 30.00%
	// Operating profit = 630,000 - 180,000 - 150,000 = 300,000; labor cost % = 180,000 / 900,000 = 20.00%
	// Net profit = 300,000 + 50,000 - 30,000 = 320,000
	if basePL.Sales.Net != "900000" || basePL.GrossProfit != "630000" || basePL.OperatingProfit != "300000" || basePL.NetProfit != "320000" {
		t.Fatalf("unexpected base P&L: %+v", basePL)
	}
	if basePL.FoodCostPercent == nil || *basePL.FoodCostPercent != "30.00" {
		t.Fatalf("food cost %% = %v, want 30.00", basePL.FoodCostPercent)
	}
	if basePL.LaborCostPercent == nil || *basePL.LaborCostPercent != "20.00" {
		t.Fatalf("labor cost %% = %v, want 20.00", basePL.LaborCostPercent)
	}

	if fullPL.Sales.Net != basePL.Sales.Net ||
		fullPL.GrossProfit != basePL.GrossProfit ||
		fullPL.OperatingProfit != basePL.OperatingProfit ||
		fullPL.NetProfit != basePL.NetProfit ||
		*fullPL.FoodCostPercent != *basePL.FoodCostPercent ||
		*fullPL.LaborCostPercent != *basePL.LaborCostPercent {
		t.Fatalf("outside-profit entries changed profit:\nbase=%+v\nfull=%+v", basePL, fullPL)
	}
	if fullPL.OutsideProfit.Assets.Out != "500000" || fullPL.OutsideProfit.Assets.In != "120000" {
		t.Fatalf("assets outside profit mismatch: %+v", fullPL.OutsideProfit.Assets)
	}
	if fullPL.OutsideProfit.HeldForOthers.In != "85000" || fullPL.OutsideProfit.HeldForOthers.Out != "45000" {
		t.Fatalf("tips outside profit mismatch: %+v", fullPL.OutsideProfit.HeldForOthers)
	}
	if fullPL.OutsideProfit.Transfers.Out != "750000" {
		t.Fatalf("transfers outside profit mismatch: %+v", fullPL.OutsideProfit.Transfers)
	}
}

func TestReferenceUnitSumsStoredEquivalentsAndReportsStaleAndMissing(t *testing.T) {
	catSales := uuid.New()
	catCOGS := uuid.New()
	siteID := uuid.New()
	now := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

	entries := []EntryRecord{
		{
			ID: uuid.New(), Type: EntryTypeIn, CategoryID: &catSales, CategorySlug: "sales", CategoryNameEN: "Sales",
			Nature: strPtr(NatureSales), AmountMinorUnits: 70_000_000, OccurredAt: now, SiteID: &siteID,
			Valuations: []EntryValuation{{UnitCode: "USD", EquivalentAmount: strPtr("100.00"), IsStale: false}},
		},
		{
			ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catCOGS, CategorySlug: "meat", CategoryNameEN: "Meat",
			Nature: strPtr(NatureCostOfSales), AmountMinorUnits: 35_000_000, OccurredAt: now, SiteID: &siteID,
			// Stored USD equivalent was 50.00 at historical rate (even if today's rate would differ!).
			Valuations: []EntryValuation{{UnitCode: "USD", EquivalentAmount: strPtr("50.00"), IsStale: false}},
		},
		{
			ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catCOGS, CategorySlug: "produce", CategoryNameEN: "Produce",
			Nature: strPtr(NatureCostOfSales), AmountMinorUnits: 14_000_000, OccurredAt: now, SiteID: &siteID,
			// Stale rate snapshot (20.25 USD, is_stale=true).
			Valuations: []EntryValuation{{UnitCode: "USD", EquivalentAmount: strPtr("20.25"), IsStale: true}},
		},
		{
			ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catCOGS, CategorySlug: "bread", CategoryNameEN: "Bread",
			Nature: strPtr(NatureCostOfSales), AmountMinorUnits: 7_000_000, OccurredAt: now, SiteID: &siteID,
			// Missing valuation snapshot.
			Valuations: []EntryValuation{{UnitCode: "USD", EquivalentAmount: nil, IsStale: false, Missing: true}},
		},
	}

	pl, err := ComputeProfitAndLoss(entries, ReportFilter{Unit: "USD", CanReadPayroll: true}, 2)
	if err != nil {
		t.Fatalf("ComputeProfitAndLoss(USD) error = %v", err)
	}
	if pl.Sales.Net != "100.00" {
		t.Fatalf("USD net sales = %q, want 100.00", pl.Sales.Net)
	}
	if pl.CostOfSales.Total != "70.25" {
		t.Fatalf("USD cost of sales = %q, want 70.25 (50.00 + 20.25 + 0)", pl.CostOfSales.Total)
	}
	if pl.NetProfit != "29.75" {
		t.Fatalf("USD net profit = %q, want 29.75", pl.NetProfit)
	}
	if pl.ValuationWarnings.StaleCount != 1 || pl.ValuationWarnings.MissingCount != 1 || pl.ValuationWarnings.MissingIRRMinor != "7000000" {
		t.Fatalf("valuation warnings = %+v, want stale=1 missing=1 missing_irr=7000000", pl.ValuationWarnings)
	}
}

func TestPayrollMaskingAggregatesWithoutPerPersonRows(t *testing.T) {
	siteID := uuid.New()
	catSalary := uuid.New()
	catMeals := uuid.New()
	catOp := uuid.New()
	p1 := uuid.New()
	p2 := uuid.New()

	entries := []EntryRecord{
		{
			ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catSalary, CategorySlug: "salary", CategoryNameEN: "Salary",
			StandardCode: "salary", Nature: strPtr(NatureStaff), AmountMinorUnits: 200_000_000, SiteID: &siteID,
			PersonPartyID: &p1, PersonName: "Mehdi", SourceModule: strPtr("people"),
			RecordedBySubject: "hr-1", RecordedByName: "HR One",
		},
		{
			ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catSalary, CategorySlug: "salary", CategoryNameEN: "Salary",
			StandardCode: "salary", Nature: strPtr(NatureStaff), AmountMinorUnits: 150_000_000, SiteID: &siteID,
			PersonPartyID: &p2, PersonName: "Neda", SourceModule: strPtr("people"),
			RecordedBySubject: "hr-2", RecordedByName: "HR Two",
		},
		{
			ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catMeals, CategorySlug: "staff-meals", CategoryNameEN: "Staff Meals",
			StandardCode: "staff_meals", Nature: strPtr(NatureStaff), AmountMinorUnits: 10_000_000, SiteID: &siteID,
			PersonPartyID: &p1, PersonName: "Mehdi",
			RecordedBySubject: "cashier-1", RecordedByName: "Cashier",
		},
		{
			ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catOp, CategorySlug: "rent", CategoryNameEN: "Rent",
			StandardCode: "rent", Nature: strPtr(NatureOperating), AmountMinorUnits: 50_000_000, SiteID: &siteID,
			RecordedBySubject: "admin-1", RecordedByName: "Admin",
		},
	}

	maskedPL, err := ComputeProfitAndLoss(entries, ReportFilter{Unit: UnitIRR, CanReadPayroll: false}, 0)
	if err != nil {
		t.Fatalf("ComputeProfitAndLoss masked error = %v", err)
	}
	if maskedPL.Staff.Total != "360000000" {
		t.Fatalf("masked staff total = %q, want 360000000", maskedPL.Staff.Total)
	}
	if !maskedPL.Staff.PayrollMasked || maskedPL.Staff.MaskedCount != 2 {
		t.Fatalf("expected PayrollMasked=true, MaskedCount=2, got %+v", maskedPL.Staff)
	}
	if len(maskedPL.Staff.ByPerson) != 0 {
		t.Fatalf("masked report must omit per-person rows, got %+v", maskedPL.Staff.ByPerson)
	}

	unmaskedPL, err := ComputeProfitAndLoss(entries, ReportFilter{Unit: UnitIRR, CanReadPayroll: true}, 0)
	if err != nil {
		t.Fatalf("ComputeProfitAndLoss unmasked error = %v", err)
	}
	if unmaskedPL.Staff.PayrollMasked || len(unmaskedPL.Staff.ByPerson) != 2 {
		t.Fatalf("unmasked report should expose 2 per-person rows, got %+v", unmaskedPL.Staff)
	}

	maskedTotals, err := ComputeTotals(entries, nil, GroupByRecorder, ReportFilter{Unit: UnitIRR, CanReadPayroll: false}, 0)
	if err != nil {
		t.Fatalf("ComputeTotals masked recorder error = %v", err)
	}
	for _, g := range maskedTotals.Groups {
		if g.Key == "hr-1" || g.Key == "hr-2" {
			t.Fatalf("masked totals by recorder leaked individual payroll recorder %q", g.Key)
		}
	}
}

func TestComputeCashSiteScopeAndAt(t *testing.T) {
	siteA := uuid.New()
	siteB := uuid.New()
	at := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

	accounts := []MoneyAccountBalance{
		{AccountID: uuid.New(), Kind: "cash_box", Label: "Cash A", SiteID: &siteA, Currency: "IRR", IsActive: true, BalanceMinorUnits: 15_000_000},
		{AccountID: uuid.New(), Kind: "cash_box", Label: "Tip A", SiteID: &siteA, Currency: "IRR", IsTipBox: true, IsActive: true, BalanceMinorUnits: 2_500_000},
		{AccountID: uuid.New(), Kind: "cash_box", Label: "Cash B", SiteID: &siteB, Currency: "IRR", IsActive: true, BalanceMinorUnits: 9_000_000},
		{AccountID: uuid.New(), Kind: "bank_account", Label: "Central Bank", SiteID: nil, Currency: "IRR", IsActive: true, BalanceMinorUnits: 100_000_000},
		{AccountID: uuid.New(), Kind: "personal", Label: "Owner Personal Card", SiteID: nil, Currency: "IRR", IsActive: true, BalanceMinorUnits: -17_000_000},
		{AccountID: uuid.New(), Kind: "cash_box", Label: "Closed Empty", SiteID: &siteA, Currency: "IRR", IsActive: false, BalanceMinorUnits: 0},
	}
	sites := []SiteInfo{
		{ID: siteA, Name: "قارن", Active: true},
		{ID: siteB, Name: "سلمان", Active: true},
	}

	orgCash := ComputeCash(accounts, sites, ReportFilter{At: &at})
	if orgCash.TotalBalanceMinor != "126500000" || len(orgCash.Accounts) != 5 {
		t.Fatalf("org cash = %+v, want total=126500000 (excluding personal) and 5 active accounts", orgCash)
	}

	scopedCash := ComputeCash(accounts, sites, ReportFilter{
		At:        &at,
		SiteScope: SiteScopeFilter{Restrict: true, SiteIDs: []uuid.UUID{siteA}},
	})
	if scopedCash.TotalBalanceMinor != "17500000" || len(scopedCash.Accounts) != 2 {
		t.Fatalf("siteA scoped cash = %+v, want total=17500000 and 2 accounts", scopedCash)
	}
	for _, row := range scopedCash.Accounts {
		if row.SiteName == nil || *row.SiteName != "قارن" {
			t.Fatalf("expected site_name قارن, got %v", row.SiteName)
		}
	}
}

func TestComputeTotalsGroupingsTomanAllocationsAndReversals(t *testing.T) {
	siteA := uuid.New()
	siteB := uuid.New()
	catSales := uuid.New()
	catOp := uuid.New()
	sites := []SiteInfo{
		{ID: siteA, Name: "Qaren", Active: true},
		{ID: siteB, Name: "Salman", Active: true},
	}

	entries := []EntryRecord{
		{
			ID: uuid.New(), Type: EntryTypeIn, CategoryID: &catSales, CategorySlug: "sales", CategoryNameEN: "Sales",
			Nature: strPtr(NatureSales), AmountMinorUnits: 100_000_000, SiteID: &siteA,
			RecordedBySubject: "u1", RecordedByName: "User 1",
		},
		// Reversal cancels 20,000,000 IRR (2,000,000 Toman) of sales.
		{
			ID: uuid.New(), Type: EntryTypeReversal, ReversesEntryType: strPtr(EntryTypeIn),
			CategoryID: &catSales, CategorySlug: "sales", CategoryNameEN: "Sales",
			Nature: strPtr(NatureSales), AmountMinorUnits: 20_000_000, SiteID: &siteA,
			RecordedBySubject: "u1", RecordedByName: "User 1",
		},
		// Split 60/40 across siteA and siteB: 5,000,000 Toman -> 3,000,000 Qaren, 2,000,000 Salman.
		{
			ID: uuid.New(), Type: EntryTypeOut, CategoryID: &catOp, CategorySlug: "utilities", CategoryNameEN: "Utilities",
			Nature: strPtr(NatureOperating), AmountMinorUnits: 50_000_000,
			Allocations: []EntryAllocation{
				{SiteID: siteA, BasisPoints: 6000},
				{SiteID: siteB, BasisPoints: 4000},
			},
			RecordedBySubject: "u2", RecordedByName: "User 2",
		},
		// Transfer from siteA to siteB: 1,000,000 Toman.
		{
			ID: uuid.New(), Type: EntryTypeTransfer, AmountMinorUnits: 10_000_000,
			FromAccountSiteID: &siteA, ToAccountSiteID: &siteB,
			RecordedBySubject: "u2", RecordedByName: "User 2",
		},
	}

	// P&L in Toman with site split & reversal.
	pl, err := ComputeProfitAndLoss(entries, ReportFilter{Unit: UnitTOMAN, CanReadPayroll: true}, 0)
	if err != nil {
		t.Fatalf("ComputeProfitAndLoss(TOMAN) error = %v", err)
	}
	if pl.Sales.Net != "8000000" || pl.Operating.Total != "5000000" || pl.NetProfit != "3000000" {
		t.Fatalf("P&L TOMAN mismatch: sales.net=%s op=%s net=%s", pl.Sales.Net, pl.Operating.Total, pl.NetProfit)
	}

	// Totals by site in Toman.
	bySite, err := ComputeTotals(entries, sites, GroupBySite, ReportFilter{Unit: UnitTOMAN, CanReadPayroll: true}, 0)
	if err != nil {
		t.Fatalf("ComputeTotals(site) error = %v", err)
	}
	byKey := make(map[string]TotalsGroupRow, len(bySite.Groups))
	for _, g := range bySite.Groups {
		byKey[g.Key] = g
	}
	if byKey[siteA.String()].InAmount != "8000000" || byKey[siteA.String()].OutAmount != "4000000" || byKey[siteA.String()].NetAmount != "4000000" {
		t.Fatalf("siteA totals mismatch: %+v", byKey[siteA.String()])
	}
	if byKey[siteB.String()].InAmount != "1000000" || byKey[siteB.String()].OutAmount != "2000000" || byKey[siteB.String()].NetAmount != "-1000000" {
		t.Fatalf("siteB totals mismatch: %+v", byKey[siteB.String()])
	}
	if bySite.TotalNet != "3000000" {
		t.Fatalf("TotalNet = %s, want 3000000", bySite.TotalNet)
	}

	// Totals by nature & category in Toman.
	byNature, err := ComputeTotals(entries, sites, GroupByNature, ReportFilter{Unit: UnitTOMAN, CanReadPayroll: true}, 0)
	if err != nil {
		t.Fatalf("ComputeTotals(nature) error = %v", err)
	}
	if len(byNature.Groups) != 3 {
		t.Fatalf("byNature groups = %d, want 3 (sales, operating, transfer)", len(byNature.Groups))
	}
	byCat, err := ComputeTotals(entries, sites, GroupByCategory, ReportFilter{Unit: UnitTOMAN, CanReadPayroll: true}, 0)
	if err != nil {
		t.Fatalf("ComputeTotals(category) error = %v", err)
	}
	if len(byCat.Groups) != 3 {
		t.Fatalf("byCat groups = %d, want 3", len(byCat.Groups))
	}

	// CSV encoding omits masked per-person rows and protects against formula injection.
	plCSV, err := ProfitAndLossCSV(pl)
	if err != nil {
		t.Fatalf("ProfitAndLossCSV error = %v", err)
	}
	records, err := csv.NewReader(strings.NewReader(string(plCSV))).ReadAll()
	if err != nil || len(records) < 5 {
		t.Fatalf("parse ProfitAndLossCSV: err=%v len=%d", err, len(records))
	}
	if got := csvCellSafe("=SUM(A1:A2)"); got != "'=SUM(A1:A2)" {
		t.Fatalf("csvCellSafe formula = %q", got)
	}
	if got := csvCellSafe("-15000.50"); got != "-15000.50" {
		t.Fatalf("csvCellSafe negative number = %q", got)
	}
}
