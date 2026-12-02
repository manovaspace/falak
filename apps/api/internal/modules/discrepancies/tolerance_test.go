package discrepancies

import "testing"

func strPtr(s string) *string { return &s }

func TestWithinTolerance(t *testing.T) {
	tests := []struct {
		name     string
		expected string
		actual   string
		tol      Tolerance
		want     bool
		wantErr  bool
	}{
		// ±1% cases
		{
			name:     "percent 1% exact match",
			expected: "100",
			actual:   "100",
			tol:      Tolerance{Percent: strPtr("1")},
			want:     true,
		},
		{
			name:     "percent 1% at upper boundary",
			expected: "100",
			actual:   "101",
			tol:      Tolerance{Percent: strPtr("1")},
			want:     true,
		},
		{
			name:     "percent 1% at lower boundary (negative difference)",
			expected: "100",
			actual:   "99",
			tol:      Tolerance{Percent: strPtr("1")},
			want:     true,
		},
		{
			name:     "percent 1% just over upper boundary",
			expected: "100",
			actual:   "101.01",
			tol:      Tolerance{Percent: strPtr("1")},
			want:     false,
		},
		{
			name:     "percent 1% just below lower boundary (negative difference)",
			expected: "100",
			actual:   "98.99",
			tol:      Tolerance{Percent: strPtr("1")},
			want:     false,
		},

		// ±0.2 kg cases
		{
			name:     "absolute 0.2 kg within positive diff",
			expected: "10",
			actual:   "10.2",
			tol:      Tolerance{AbsoluteAmount: strPtr("0.2"), Unit: strPtr("kg")},
			want:     true,
		},
		{
			name:     "absolute 0.2 kg within negative diff",
			expected: "10",
			actual:   "9.8",
			tol:      Tolerance{AbsoluteAmount: strPtr("0.2"), Unit: strPtr("kg")},
			want:     true,
		},
		{
			name:     "absolute 0.2 kg outside positive diff",
			expected: "10",
			actual:   "10.201",
			tol:      Tolerance{AbsoluteAmount: strPtr("0.2"), Unit: strPtr("kg")},
			want:     false,
		},
		{
			name:     "absolute 0.2 kg outside negative diff",
			expected: "10",
			actual:   "9.799",
			tol:      Tolerance{AbsoluteAmount: strPtr("0.2"), Unit: strPtr("kg")},
			want:     false,
		},

		// Both set: ±1% and ±0.2 kg (within either allowance passes)
		{
			name:     "both set small expected passes via absolute 0.2 kg even though >1%",
			expected: "5",
			actual:   "4.85", // diff=0.15 (3%), 1% is 0.05, abs is 0.2
			tol:      Tolerance{Percent: strPtr("1"), AbsoluteAmount: strPtr("0.2"), Unit: strPtr("kg")},
			want:     true,
		},
		{
			name:     "both set large expected passes via 1% even though >0.2 kg",
			expected: "100",
			actual:   "99.2", // diff=0.8 (0.8%), 1% is 1.0, abs is 0.2
			tol:      Tolerance{Percent: strPtr("1"), AbsoluteAmount: strPtr("0.2"), Unit: strPtr("kg")},
			want:     true,
		},
		{
			name:     "both set fails when exceeding both percent and absolute",
			expected: "100",
			actual:   "98.5", // diff=1.5 > max(1.0, 0.2)
			tol:      Tolerance{Percent: strPtr("1"), AbsoluteAmount: strPtr("0.2"), Unit: strPtr("kg")},
			want:     false,
		},

		// None set
		{
			name:     "none set exact match passes",
			expected: "50",
			actual:   "50",
			tol:      Tolerance{},
			want:     true,
		},
		{
			name:     "none set small positive diff fails",
			expected: "50",
			actual:   "50.001",
			tol:      Tolerance{},
			want:     false,
		},
		{
			name:     "none set small negative diff fails",
			expected: "50",
			actual:   "49.999",
			tol:      Tolerance{},
			want:     false,
		},

		// Zero expected
		{
			name:     "zero expected zero actual with percent passes",
			expected: "0",
			actual:   "0",
			tol:      Tolerance{Percent: strPtr("1")},
			want:     true,
		},
		{
			name:     "zero expected non-zero actual with percent only fails",
			expected: "0",
			actual:   "0.1",
			tol:      Tolerance{Percent: strPtr("1")},
			want:     false,
		},
		{
			name:     "zero expected within absolute passes",
			expected: "0",
			actual:   "0.15",
			tol:      Tolerance{AbsoluteAmount: strPtr("0.2"), Unit: strPtr("kg")},
			want:     true,
		},
		{
			name:     "zero expected negative actual within absolute passes",
			expected: "0",
			actual:   "-0.2",
			tol:      Tolerance{AbsoluteAmount: strPtr("0.2"), Unit: strPtr("kg")},
			want:     true,
		},

		// Negative expected / negative difference
		{
			name:     "negative expected negative diff within 1%",
			expected: "-100",
			actual:   "-101",
			tol:      Tolerance{Percent: strPtr("1")},
			want:     true,
		},
		{
			name:     "negative expected outside 1%",
			expected: "-100",
			actual:   "-102",
			tol:      Tolerance{Percent: strPtr("1")},
			want:     false,
		},

		// Invalid inputs
		{
			name:     "invalid expected returns error",
			expected: "abc",
			actual:   "10",
			tol:      Tolerance{},
			wantErr:  true,
		},
		{
			name:     "negative percent returns error",
			expected: "10",
			actual:   "10",
			tol:      Tolerance{Percent: strPtr("-1")},
			wantErr:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := WithinTolerance(tc.expected, tc.actual, tc.tol)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("WithinTolerance(%q, %q, %+v) error = nil, want error", tc.expected, tc.actual, tc.tol)
				}
				return
			}
			if err != nil {
				t.Fatalf("WithinTolerance(%q, %q, %+v) unexpected error = %v", tc.expected, tc.actual, tc.tol, err)
			}
			if got != tc.want {
				t.Fatalf("WithinTolerance(%q, %q, %+v) = %t, want %t", tc.expected, tc.actual, tc.tol, got, tc.want)
			}
		})
	}
}

func TestDefaultOwnerRole(t *testing.T) {
	tests := []struct {
		kind Kind
		want string
	}{
		{KindQuantityShort, "supervisor"},
		{KindQuantityOver, "supervisor"},
		{KindUnbilledReceive, "supervisor"},
		{KindPriceVariance, "accountant"},
		{KindSettlementMismatch, "accountant"},
		{KindReconciliationDifference, "accountant"},
		{KindChequeBounced, "accountant"},
		{KindCashOverShort, "site_manager"},
		{KindAssetCountDifference, "site_manager"},
	}

	for _, tc := range tests {
		if got := DefaultOwnerRole(tc.kind); got != tc.want {
			t.Errorf("DefaultOwnerRole(%q) = %q, want %q", tc.kind, got, tc.want)
		}
	}
}
