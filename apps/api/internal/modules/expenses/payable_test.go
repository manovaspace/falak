package expenses

import (
	"math/big"
	"testing"
)

func ratOf(num, den int64) *big.Rat { return big.NewRat(num, den) }

// TestPayableReductionCountsOnlyKnownShortLines checks the rule of #674 without a database:
// only a posted bill line with known receives and a received quantity below the billed one
// reduces the payable, by the shortfall times the bill unit price.
func TestPayableReductionCountsOnlyKnownShortLines(t *testing.T) {
	cases := []struct {
		name  string
		lines []billLineSnapshot
		want  int64
	}{
		{
			name:  "short line reduces by shortfall times unit price",
			lines: []billLineSnapshot{{recordStatus: "posted", billed: "50", received: "30", billPrice: "240", allocCount: 1}},
			want:  4800,
		},
		{
			name:  "pending receive contributes nothing",
			lines: []billLineSnapshot{{recordStatus: "posted", billed: "50", received: "30", billPrice: "240", allocCount: 1, allocOpen: 1}},
			want:  0,
		},
		{
			name:  "no receive contributes nothing",
			lines: []billLineSnapshot{{recordStatus: "posted", billed: "50", received: "0", billPrice: "240"}},
			want:  0,
		},
		{
			name:  "linked receive counts as a receive",
			lines: []billLineSnapshot{{recordStatus: "posted", billed: "10", received: "7", billPrice: "100", linkCount: 1}},
			want:  300,
		},
		{
			name:  "over-received line keeps the billed quantity",
			lines: []billLineSnapshot{{recordStatus: "posted", billed: "10", received: "12", billPrice: "100", allocCount: 1}},
			want:  0,
		},
		{
			name:  "unposted bill contributes nothing",
			lines: []billLineSnapshot{{recordStatus: "void", billed: "10", received: "1", billPrice: "100", allocCount: 1}},
			want:  0,
		},
		{
			name: "lines add up",
			lines: []billLineSnapshot{
				{recordStatus: "posted", billed: "50", received: "30", billPrice: "240", allocCount: 1},
				{recordStatus: "posted", billed: "4", received: "1", billPrice: "1000", allocCount: 1},
				{recordStatus: "posted", billed: "4", received: "4", billPrice: "1000", allocCount: 1},
			},
			want: 4800 + 3000,
		},
		{
			name:  "fractional quantities and prices are exact before rounding",
			lines: []billLineSnapshot{{recordStatus: "posted", billed: "2.5", received: "1.25", billPrice: "100.5", allocCount: 1}},
			want:  126,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := payableReduction(tc.lines)
			if err != nil {
				t.Fatalf("payableReduction: %v", err)
			}
			if got != tc.want {
				t.Fatalf("payableReduction = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestPayableReductionRejectsMalformedQuantity(t *testing.T) {
	_, err := payableReduction([]billLineSnapshot{{recordStatus: "posted", billed: "ten", received: "1", billPrice: "100", allocCount: 1}})
	if err == nil {
		t.Fatal("payableReduction accepted a quantity that is not a decimal")
	}
}

func TestRoundHalfUpRial(t *testing.T) {
	cases := []struct {
		num, den int64
		want     int64
	}{
		{0, 1, 0},
		{149, 100, 1},
		{5, 2, 3},
		{252, 2, 126},
		{251, 2, 126},
	}
	for _, tc := range cases {
		got := roundHalfUpRial(ratOf(tc.num, tc.den))
		if got != tc.want {
			t.Fatalf("roundHalfUpRial(%d/%d) = %d, want %d", tc.num, tc.den, got, tc.want)
		}
	}
}

// TestDeriveExpenseAppliesPayableReduction checks that the payable, not the billed total,
// is what the remaining amount and the status follow (#674). The total itself is unchanged.
func TestDeriveExpenseAppliesPayableReduction(t *testing.T) {
	const today = "2026-12-05"
	cases := []struct {
		name          string
		paid          string
		wantRemaining string
		wantStatus    string
	}{
		{name: "unpaid against the payable", paid: "0", wantRemaining: "7200", wantStatus: statusUnpaid},
		{name: "partly paid", paid: "5000", wantRemaining: "2200", wantStatus: statusPartial},
		{name: "paid up to the payable", paid: "7200", wantRemaining: "0", wantStatus: statusPaid},
		{name: "paid above the payable keeps remaining at zero", paid: "9000", wantRemaining: "0", wantStatus: statusPaid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			item := Expense{AmountMinorUnits: "12000", PaidMinorUnits: tc.paid, PayableReductionMinorUnits: "4800"}
			deriveExpenseForDay(&item, today)
			if item.AmountMinorUnits != "12000" {
				t.Fatalf("total changed to %s, want 12000", item.AmountMinorUnits)
			}
			if item.RemainingMinorUnits != tc.wantRemaining {
				t.Fatalf("remaining = %s, want %s", item.RemainingMinorUnits, tc.wantRemaining)
			}
			if item.Status != tc.wantStatus {
				t.Fatalf("status = %s, want %s", item.Status, tc.wantStatus)
			}
		})
	}
}

// TestDeriveExpenseWithNothingOwedIsPaid: a bill whose whole total is received short
// and not paid owes nothing, so it is not unpaid.
func TestDeriveExpenseWithNothingOwedIsPaid(t *testing.T) {
	item := Expense{AmountMinorUnits: "1000", PaidMinorUnits: "0", PayableReductionMinorUnits: "1000"}
	deriveExpenseForDay(&item, "2026-12-05")
	if item.RemainingMinorUnits != "0" || item.Status != statusPaid {
		t.Fatalf("remaining = %s status = %s, want 0 and paid", item.RemainingMinorUnits, item.Status)
	}
}
