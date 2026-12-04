package discrepancies

import "testing"

func TestConvertQuantityAppliesFactorBeforeTolerance(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		quantity string
		factor   string
		want     string
		wantErr  bool
	}{
		{name: "identity factor", quantity: "50", factor: "1", want: "50.000000"},
		{name: "crates to kilograms", quantity: "2", factor: "12.5", want: "25.000000"},
		{name: "decimal quantity", quantity: "0.5", factor: "1000", want: "500.000000"},
		{name: "zero factor refused", quantity: "2", factor: "0", wantErr: true},
		{name: "negative factor refused", quantity: "2", factor: "-1", wantErr: true},
		{name: "negative quantity refused", quantity: "-2", factor: "1", wantErr: true},
		{name: "non numeric factor refused", quantity: "2", factor: "crate", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ConvertQuantity(tt.quantity, tt.factor)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ConvertQuantity(%q, %q) = %s, want error", tt.quantity, tt.factor, RatText(got))
				}
				return
			}
			if err != nil {
				t.Fatalf("ConvertQuantity(%q, %q) error: %v", tt.quantity, tt.factor, err)
			}
			if RatText(got) != tt.want {
				t.Fatalf("ConvertQuantity(%q, %q) = %s, want %s", tt.quantity, tt.factor, RatText(got), tt.want)
			}
		})
	}
}

func TestCompareQuantityToleranceAndUnitConversion(t *testing.T) {
	t.Parallel()
	pct1 := "1"
	abs02 := "0.2"
	tests := []struct {
		name     string
		billed   string
		received string
		factor   string
		tol      Tolerance
		wantKind Kind
		wantDiff string
	}{
		{name: "equal quantities", billed: "50", received: "50", wantKind: "", wantDiff: "0.000000"},
		{name: "short without tolerance", billed: "50", received: "49.5", wantKind: KindQuantityShort, wantDiff: "-0.500000"},
		{name: "over without tolerance", billed: "50", received: "50.5", wantKind: KindQuantityOver, wantDiff: "0.500000"},
		{name: "percent tolerance absorbs water loss", billed: "50", received: "49.5", tol: Tolerance{Percent: &pct1}, wantKind: "", wantDiff: "-0.500000"},
		{name: "percent tolerance exceeded", billed: "50", received: "49.4", tol: Tolerance{Percent: &pct1}, wantKind: KindQuantityShort, wantDiff: "-0.600000"},
		{name: "absolute tolerance inside", billed: "50", received: "49.9", tol: Tolerance{AbsoluteAmount: &abs02}, wantKind: "", wantDiff: "-0.100000"},
		{name: "absolute tolerance exceeded", billed: "50", received: "49", tol: Tolerance{AbsoluteAmount: &abs02}, wantKind: KindQuantityShort, wantDiff: "-1.000000"},
		{name: "conversion before comparison", billed: "2", received: "24", factor: "12", wantKind: "", wantDiff: "0.000000"},
		{name: "conversion shows short", billed: "2", received: "20", factor: "12", wantKind: KindQuantityShort, wantDiff: "-4.000000"},
		{name: "raw units would look over", billed: "2", received: "20", factor: "1", wantKind: KindQuantityOver, wantDiff: "18.000000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := CompareQuantity(tt.billed, tt.received, tt.factor, tt.tol)
			if err != nil {
				t.Fatalf("CompareQuantity error: %v", err)
			}
			if got.Kind != tt.wantKind {
				t.Fatalf("kind = %q, want %q (expected %s, actual %s)", got.Kind, tt.wantKind, got.Expected, got.Actual)
			}
			if got.Difference != tt.wantDiff {
				t.Fatalf("difference = %s, want %s", got.Difference, tt.wantDiff)
			}
		})
	}
}

func TestComparePriceUsesTolerance(t *testing.T) {
	t.Parallel()
	pct5 := "5"
	tests := []struct {
		name     string
		baseline string
		price    string
		tol      Tolerance
		outside  bool
	}{
		{name: "same price", baseline: "100", price: "100", outside: false},
		{name: "no tolerance any change is outside", baseline: "100", price: "101", outside: true},
		{name: "inside percent tolerance", baseline: "100", price: "104", tol: Tolerance{Percent: &pct5}, outside: false},
		{name: "outside percent tolerance", baseline: "100", price: "110", tol: Tolerance{Percent: &pct5}, outside: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ComparePrice(tt.baseline, tt.price, tt.tol)
			if err != nil {
				t.Fatalf("ComparePrice error: %v", err)
			}
			if got.Outside != tt.outside {
				t.Fatalf("outside = %t, want %t", got.Outside, tt.outside)
			}
		})
	}
}
