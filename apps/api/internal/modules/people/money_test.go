package people

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

func TestWholeTomanPredicates(t *testing.T) {
	for _, ok := range []float64{0, 1, -500, 12345678} {
		if !isWholeToman(ok) {
			t.Fatalf("isWholeToman(%v) = false, want true", ok)
		}
	}
	for _, bad := range []float64{0.5, 1000.5, -0.25} {
		if isWholeToman(bad) {
			t.Fatalf("isWholeToman(%v) = true, want false", bad)
		}
	}
	for minor, ok := range map[int64]bool{0: true, 10: true, 1230: true, 1: false, 15: false, 1234567: false} {
		if isWholeTomanMinor(minor) != ok {
			t.Fatalf("isWholeTomanMinor(%d) = %v, want %v", minor, !ok, ok)
		}
	}
}

// wholeTomanDoc has one fraction in each pay field: base wage, allowance, deduction and the
// category cap. The other values are whole, zero or negative, which the rule accepts.
const wholeTomanDoc = `{
	"schemaVersion": 1,
	"employees": [
		{"id": "a", "name": "A", "baseWageToman": 1000.5, "allowances": {"food": 2, "housing": 3.25}, "deductions": {"tax": 0}, "active": true},
		{"id": "b", "name": "B", "baseWageToman": 0, "allowances": {"food": -4}, "deductions": {"other": 7.5}, "active": false}
	],
	"categories": [{"id": "q", "maxBonusToman": 9.5, "metrics": []}],
	"evaluations": []
}`

func TestWholeTomanItemsListsEveryFraction(t *testing.T) {
	items, err := wholeTomanItems([]byte(wholeTomanDoc))
	if err != nil {
		t.Fatal(err)
	}
	want := []FractionalItem{
		{Source: "people_state", ID: "a", Field: "baseWageToman", Value: "1000.5"},
		{Source: "people_state", ID: "a", Field: "allowances.housing", Value: "3.25"},
		{Source: "people_state", ID: "b", Field: "deductions.other", Value: "7.5"},
		{Source: "people_state", ID: "q", Field: "maxBonusToman", Value: "9.5"},
	}
	if !slices.Equal(items, want) {
		t.Fatalf("items = %+v\nwant   %+v", items, want)
	}
}

func TestWholeTomanItemsAcceptsWholeZeroAndNegativeAmounts(t *testing.T) {
	doc := `{"schemaVersion": 1, "employees": [
		{"id": "a", "name": "A", "baseWageToman": 0, "allowances": {"food": -4}, "deductions": {"tax": 300}, "active": true}
	], "categories": [{"id": "q", "maxBonusToman": 2000000, "metrics": []}], "evaluations": []}`
	items, err := wholeTomanItems([]byte(doc))
	if err != nil || len(items) != 0 {
		t.Fatalf("items = %+v, err = %v; want none", items, err)
	}
}

func TestWholeTomanItemsSkipsValuesThatAreNotNumbers(t *testing.T) {
	// A string or a missing amount is not a fraction. Its shape was never checked here, and
	// it still is not.
	doc := `{"schemaVersion": 1, "employees": [
		{"id": "a", "name": "A", "baseWageToman": "1000.5", "allowances": {"food": null}, "deductions": "x", "active": true}
	], "categories": [], "evaluations": []}`
	items, err := wholeTomanItems([]byte(doc))
	if err != nil || len(items) != 0 {
		t.Fatalf("items = %+v, err = %v; want none", items, err)
	}
}

func TestValidateRefusesFractionalTomanWithItems(t *testing.T) {
	err := Validate([]byte(wholeTomanDoc))
	var fractional *FractionalTomanError
	if !errors.As(err, &fractional) || !errors.Is(err, ErrFractionalToman) {
		t.Fatalf("Validate() = %v, want a *FractionalTomanError", err)
	}
	if len(fractional.Items) != 4 {
		t.Fatalf("items = %d, want 4", len(fractional.Items))
	}
	if errors.Is(err, ErrInvalidDocument) {
		t.Fatalf("a fraction must not read as an invalid document: %v", err)
	}
}

func TestBuildPayslipPlanRefusesFractionsAndDraftsNothing(t *testing.T) {
	links := map[string]EmployeeLink{"a": {EmployeeID: "a", PartyID: uuid.New(), EngagementID: uuid.New()}}
	plan, err := BuildPayslipPlan([]byte(wholeTomanDoc), "1405-08", links)
	var fractional *FractionalTomanError
	if !errors.As(err, &fractional) || len(fractional.Items) != 4 {
		t.Fatalf("BuildPayslipPlan() = %v, want a *FractionalTomanError with 4 items", err)
	}
	if len(plan.Drafts) != 0 {
		t.Fatalf("drafts = %d, want none when an amount is a fraction", len(plan.Drafts))
	}
}

func TestFractionalRatesListsTheRateByEngagementAndDate(t *testing.T) {
	engagement := uuid.New()
	list := []WorkLogEngagement{{ID: engagement, Rates: []WorkRate{
		{EffectiveFrom: mustDay(t, "2026-03-01"), RateMinor: 1234567},
		{EffectiveFrom: mustDay(t, "2026-04-01"), RateMinor: 1230},
	}}}
	items := fractionalRates(list)
	want := []FractionalItem{{Source: "engagement_rate", ID: engagement.String() + " 2026-03-01", Field: "rate_minor_units", Value: "1234567"}}
	if !slices.Equal(items, want) {
		t.Fatalf("items = %+v, want %+v", items, want)
	}
}

func TestEngagementRateRefusesFractionalToman(t *testing.T) {
	engagement := uuid.New().String()
	cases := []struct {
		rate string
		code apierr.Code // empty when the rate is accepted
	}{
		{"0", ""},
		{"10", ""},
		{"1230", ""},
		{"15", apierr.FractionalToman},
		{"1234567", apierr.FractionalToman},
		{"-10", apierr.InvalidBody},
	}
	for _, tc := range cases {
		_, err := recordEngagementRateRequest{EngagementID: engagement, EffectiveFrom: "2026-03-01", RateMinor: tc.rate}.toNewRate()
		if tc.code == "" {
			if err != nil {
				t.Fatalf("rate %s refused: %v", tc.rate, err)
			}
			continue
		}
		var failure *apierr.Failure
		if !errors.As(err, &failure) || failure.Code != tc.code || failure.Status != 400 {
			t.Fatalf("rate %s: err = %v, want 400 %s", tc.rate, err, tc.code)
		}
	}
}

func mustDay(t *testing.T, day string) time.Time {
	t.Helper()
	parsed, err := time.Parse("2006-01-02", day)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

// TestCalculatePayOfWholeInputsIsWholeToman checks the computed totals. A KPI ratio is a
// fraction, but the bonus it gives is rounded to whole Toman, so with whole inputs no total is a
// fraction and generation never finds one among the computed amounts.
func TestCalculatePayOfWholeInputsIsWholeToman(t *testing.T) {
	categories := []KpiCategory{
		{ID: "a", MaxBonusToman: 1000001, Metrics: []KpiMetric{{ID: "m1"}, {ID: "m2"}, {ID: "m3"}}},
		{ID: "b", MaxBonusToman: 7, Metrics: []KpiMetric{{ID: "m4"}, {ID: "m5"}, {ID: "m6"}, {ID: "m7"}, {ID: "m8"}, {ID: "m9"}, {ID: "m10"}}},
	}
	employee := Employee{
		ID: "e", BaseWageToman: 12345677,
		Allowances: map[string]float64{"food": 3, "housing": 999999},
		Deductions: map[string]float64{"tax": 17},
		Active:     true,
	}
	period := "1405-08"
	for _, scores := range []map[string]float64{
		{"m1": 1, "m2": 0.5, "m3": 0, "m4": 0.5, "m5": 1, "m6": 0, "m7": 0.5, "m8": 0, "m9": 1, "m10": 0.5},
		{"m1": 1, "m2": 0, "m3": 0},
		{"m1": 0.5, "m2": 0.5, "m3": 0.5},
	} {
		evaluation := Evaluation{EmployeeID: "e", Period: period, Scores: scores}
		calc, err := CalculatePay(employee, categories, &evaluation, &period)
		if err != nil {
			t.Fatal(err)
		}
		totals := map[string]float64{
			"allowanceTotal": calc.AllowanceTotal, "grossTotal": calc.GrossTotal,
			"kpiBonusTotal": calc.KpiBonusTotal, "deductionTotal": calc.DeductionTotal, "netPay": calc.NetPay,
		}
		for _, category := range calc.Categories {
			totals["bonus "+category.CategoryID] = category.BonusToman
		}
		for field, value := range totals {
			if !isWholeToman(value) {
				t.Fatalf("scores %v: %s = %v, a fraction from whole inputs", scores, field, value)
			}
		}
	}
}
