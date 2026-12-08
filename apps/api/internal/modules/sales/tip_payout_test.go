package sales

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// Fixed ids so the party-id order in the tests is obvious: a < b < c.
var (
	tipPartyA = uuid.MustParse("00000000-0000-0000-0000-00000000000a")
	tipPartyB = uuid.MustParse("00000000-0000-0000-0000-00000000000b")
	tipPartyC = uuid.MustParse("00000000-0000-0000-0000-00000000000c")
)

func TestSplitSharedTipTable(t *testing.T) {
	tests := []struct {
		name       string
		total      int64
		mode       string
		recipients []TipRecipient
		want       []int64 // in party-id order a, b, c
	}{
		{
			name:       "equal split with remainder goes to the lowest party id",
			total:      100,
			mode:       TipSplitEqual,
			recipients: []TipRecipient{{PartyID: tipPartyA}, {PartyID: tipPartyB}, {PartyID: tipPartyC}},
			want:       []int64{40, 30, 30},
		},
		{
			name:       "equal split, fewer Toman units than recipients",
			total:      20,
			mode:       TipSplitEqual,
			recipients: []TipRecipient{{PartyID: tipPartyA}, {PartyID: tipPartyB}, {PartyID: tipPartyC}},
			want:       []int64{10, 10, 0},
		},
		{
			name:       "equal split, two recipients",
			total:      70,
			mode:       TipSplitEqual,
			recipients: []TipRecipient{{PartyID: tipPartyB}, {PartyID: tipPartyA}},
			want:       []int64{40, 30, 0},
		},
		{
			name:       "single recipient gets everything",
			total:      9990,
			mode:       TipSplitEqual,
			recipients: []TipRecipient{{PartyID: tipPartyC}},
			want:       []int64{0, 0, 9990},
		},
		{
			name:       "hours split exact",
			total:      1000,
			mode:       TipSplitHours,
			recipients: []TipRecipient{{PartyID: tipPartyA, Minutes: 60}, {PartyID: tipPartyB, Minutes: 30}, {PartyID: tipPartyC, Minutes: 10}},
			want:       []int64{600, 300, 100},
		},
		{
			name:  "hours split, largest remainder wins the leftover unit",
			total: 100,
			mode:  TipSplitHours,
			// weights 2,1,0 over 3: shares 6,3,0 Toman with remainders 2,1,0; one Toman left -> a.
			recipients: []TipRecipient{{PartyID: tipPartyA, Minutes: 2}, {PartyID: tipPartyB, Minutes: 1}, {PartyID: tipPartyC, Minutes: 0}},
			want:       []int64{70, 30, 0},
		},
		{
			name:       "hours split, zero-minute person gets nothing",
			total:      500,
			mode:       TipSplitHours,
			recipients: []TipRecipient{{PartyID: tipPartyA, Minutes: 0}, {PartyID: tipPartyB, Minutes: 90}},
			want:       []int64{0, 500, 0},
		},
		{
			name:  "hours split never overflows int64 in the product",
			total: 1_000_000_000_000_000, // 1e15
			mode:  TipSplitHours,
			// weight 3e9 * total would be 3e24, far above int64.
			recipients: []TipRecipient{{PartyID: tipPartyA, Minutes: 1_000_000_000}, {PartyID: tipPartyB, Minutes: 3_000_000_000}},
			want:       []int64{250_000_000_000_000, 750_000_000_000_000, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SplitSharedTip(tt.total, tt.recipients, tt.mode)
			if err != nil {
				t.Fatalf("SplitSharedTip error: %v", err)
			}
			byID := map[uuid.UUID]int64{}
			var sum int64
			for _, s := range got {
				byID[s.PartyID] = s.AmountMinor
				sum += s.AmountMinor
			}
			if sum != tt.total {
				t.Fatalf("shares sum to %d, want %d", sum, tt.total)
			}
			ids := []uuid.UUID{tipPartyA, tipPartyB, tipPartyC}
			for i, id := range ids {
				if _, listed := byID[id]; !listed {
					if tt.want[i] != 0 {
						t.Fatalf("party %s missing, want %d", id, tt.want[i])
					}
					continue
				}
				if byID[id] != tt.want[i] {
					t.Fatalf("party %s = %d, want %d", id, byID[id], tt.want[i])
				}
			}
		})
	}
}

func TestSplitSharedTipOutputIsInPartyIDOrder(t *testing.T) {
	got, err := SplitSharedTip(10, []TipRecipient{{PartyID: tipPartyC}, {PartyID: tipPartyA}, {PartyID: tipPartyB}}, TipSplitEqual)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	want := []uuid.UUID{tipPartyA, tipPartyB, tipPartyC}
	for i := range want {
		if got[i].PartyID != want[i] {
			t.Fatalf("position %d = %s, want %s", i, got[i].PartyID, want[i])
		}
	}
}

func TestSplitSharedTipSumAlwaysEqualsTotal(t *testing.T) {
	for total := int64(10); total <= 600; total += 10 {
		for n := 1; n <= 5; n++ {
			recipients := make([]TipRecipient, n)
			for i := range recipients {
				recipients[i] = TipRecipient{PartyID: uuid.New(), Minutes: int64(i*7 + 1)}
			}
			for _, mode := range []string{TipSplitEqual, TipSplitHours} {
				shares, err := SplitSharedTip(total, recipients, mode)
				if err != nil {
					t.Fatalf("total %d n %d mode %s: %v", total, n, mode, err)
				}
				var sum int64
				for _, s := range shares {
					if s.AmountMinor < 0 {
						t.Fatalf("negative share %d", s.AmountMinor)
					}
					if s.AmountMinor%minorUnitsPerToman != 0 {
						t.Fatalf("non-whole-Toman share %d", s.AmountMinor)
					}
					sum += s.AmountMinor
				}
				if sum != total {
					t.Fatalf("total %d n %d mode %s: sum %d", total, n, mode, sum)
				}
			}
		}
	}
}

func TestSplitSharedTipRefusals(t *testing.T) {
	two := []TipRecipient{{PartyID: tipPartyA, Minutes: 10}, {PartyID: tipPartyB, Minutes: 10}}
	tests := []struct {
		name       string
		total      int64
		mode       string
		recipients []TipRecipient
	}{
		{"zero total", 0, TipSplitEqual, two},
		{"negative total", -50, TipSplitEqual, two},
		{"fractional Toman total", 15, TipSplitEqual, two},
		{"no recipients", 10, TipSplitEqual, nil},
		{"duplicate recipient", 10, TipSplitEqual, []TipRecipient{{PartyID: tipPartyA}, {PartyID: tipPartyA}}},
		{"nil party", 10, TipSplitEqual, []TipRecipient{{PartyID: uuid.Nil}}},
		{"negative minutes", 10, TipSplitHours, []TipRecipient{{PartyID: tipPartyA, Minutes: -1}}},
		{"hours with no minutes at all", 10, TipSplitHours, []TipRecipient{{PartyID: tipPartyA}, {PartyID: tipPartyB}}},
		{"unknown mode", 10, "percent", two},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := SplitSharedTip(tt.total, tt.recipients, tt.mode); err == nil {
				t.Fatalf("expected refusal")
			}
		})
	}
}

func TestComputeTipBalancesTable(t *testing.T) {
	pA := tipPartyA
	pB := tipPartyB
	tests := []struct {
		name       string
		ledger     []TipLedgerRow
		paid       []TipPaidRow
		wantShared int64
		wantPerson map[uuid.UUID]int64
	}{
		{
			name:       "no tips",
			wantShared: 0,
			wantPerson: map[uuid.UUID]int64{},
		},
		{
			name:       "shared and person tips, nothing paid",
			ledger:     []TipLedgerRow{{SplitMode: TipSplitShared, AmountMinor: 300}, {SplitMode: TipSplitPerson, PersonPartyID: &pA, AmountMinor: 200}},
			wantShared: 300,
			wantPerson: map[uuid.UUID]int64{pA: 200},
		},
		{
			name:       "shared split paid to people does not touch person balances",
			ledger:     []TipLedgerRow{{SplitMode: TipSplitShared, AmountMinor: 300}, {SplitMode: TipSplitPerson, PersonPartyID: &pA, AmountMinor: 200}},
			paid:       []TipPaidRow{{Pool: TipPoolShared, RecipientPartyID: pA, AmountMinor: 150}, {Pool: TipPoolShared, RecipientPartyID: pB, AmountMinor: 150}},
			wantShared: 0,
			wantPerson: map[uuid.UUID]int64{pA: 200},
		},
		{
			name:       "person payout does not touch the shared pool",
			ledger:     []TipLedgerRow{{SplitMode: TipSplitShared, AmountMinor: 300}, {SplitMode: TipSplitPerson, PersonPartyID: &pA, AmountMinor: 200}},
			paid:       []TipPaidRow{{Pool: TipPoolPerson, RecipientPartyID: pA, AmountMinor: 200}},
			wantShared: 300,
			wantPerson: map[uuid.UUID]int64{pA: 0},
		},
		{
			name:       "food paid from a balance leaves the rest",
			ledger:     []TipLedgerRow{{SplitMode: TipSplitPerson, PersonPartyID: &pA, AmountMinor: 200}},
			paid:       []TipPaidRow{{Pool: TipPoolPerson, RecipientPartyID: pA, AmountMinor: 50}},
			wantShared: 0,
			wantPerson: map[uuid.UUID]int64{pA: 150},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeTipBalances(tt.ledger, tt.paid)
			if got.SharedMinor != tt.wantShared {
				t.Fatalf("shared = %d, want %d", got.SharedMinor, tt.wantShared)
			}
			for id, want := range tt.wantPerson {
				if got.Persons[id] != want {
					t.Fatalf("person %s = %d, want %d", id, got.Persons[id], want)
				}
			}
		})
	}
}

func TestPlanTipPayoutAndZeroAfterPayout(t *testing.T) {
	pA := tipPartyA
	ledger := []TipLedgerRow{
		{SplitMode: TipSplitShared, AmountMinor: 3010},
		{SplitMode: TipSplitPerson, PersonPartyID: &pA, AmountMinor: 200},
	}
	cases := []struct {
		name  string
		req   TipPayoutRequest
		check func(t *testing.T, plan tipPayoutPlan)
	}{
		{
			name: "person cash pays the whole balance",
			req:  TipPayoutRequest{Pool: TipPoolPerson, PersonPartyID: &pA, Kind: TipPayoutKindCash},
			check: func(t *testing.T, plan tipPayoutPlan) {
				if plan.TotalMinor != 200 || plan.Lines[0].AmountMinor != 200 {
					t.Fatalf("plan = %+v, want 200", plan)
				}
			},
		},
		{
			name: "food pays menu value from the balance",
			req:  TipPayoutRequest{Pool: TipPoolPerson, PersonPartyID: &pA, Kind: TipPayoutKindFood, MenuValueMinor: 80},
			check: func(t *testing.T, plan tipPayoutPlan) {
				if plan.MenuValueMinor != 80 || plan.TotalMinor != 80 || plan.Lines[0].AmountMinor != 80 {
					t.Fatalf("plan = %+v, want menu value 80", plan)
				}
			},
		},
		{
			name: "shared pays the whole pool, split equally",
			req: TipPayoutRequest{Pool: TipPoolShared, SplitMode: TipSplitEqual,
				Recipients: []TipRecipient{{PartyID: tipPartyB}, {PartyID: tipPartyC}}},
			check: func(t *testing.T, plan tipPayoutPlan) {
				if plan.TotalMinor != 3010 {
					t.Fatalf("total = %d, want 3010", plan.TotalMinor)
				}
				if plan.Lines[0].AmountMinor != 1510 || plan.Lines[1].AmountMinor != 1500 {
					t.Fatalf("lines = %+v, want 1510 then 1500", plan.Lines)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			balances := ComputeTipBalances(ledger, nil)
			view := TipBalancesView{SharedMinor: balances.SharedMinor, Persons: balances.Persons}
			plan, err := planTipPayout(tc.req, view)
			if err != nil {
				t.Fatalf("planTipPayout: %v", err)
			}
			tc.check(t, plan)
		})
	}

	t.Run("after paying everything both balances are zero", func(t *testing.T) {
		balances := ComputeTipBalances(ledger, nil)
		view := TipBalancesView{SharedMinor: balances.SharedMinor, Persons: balances.Persons}
		personPlan, err := planTipPayout(TipPayoutRequest{Pool: TipPoolPerson, PersonPartyID: &pA, Kind: TipPayoutKindCash}, view)
		if err != nil {
			t.Fatalf("person plan: %v", err)
		}
		sharedPlan, err := planTipPayout(TipPayoutRequest{Pool: TipPoolShared, SplitMode: TipSplitEqual,
			Recipients: []TipRecipient{{PartyID: tipPartyB}, {PartyID: tipPartyC}}}, view)
		if err != nil {
			t.Fatalf("shared plan: %v", err)
		}
		var paid []TipPaidRow
		for _, l := range personPlan.Lines {
			paid = append(paid, TipPaidRow{Pool: TipPoolPerson, RecipientPartyID: l.PartyID, AmountMinor: l.AmountMinor})
		}
		for _, l := range sharedPlan.Lines {
			paid = append(paid, TipPaidRow{Pool: TipPoolShared, RecipientPartyID: l.PartyID, AmountMinor: l.AmountMinor})
		}
		after := ComputeTipBalances(ledger, paid)
		if after.SharedMinor != 0 {
			t.Fatalf("shared after payout = %d, want 0", after.SharedMinor)
		}
		if after.Persons[pA] != 0 {
			t.Fatalf("person after payout = %d, want 0", after.Persons[pA])
		}
	})
}

func TestPlanTipPayoutRefusals(t *testing.T) {
	pA := tipPartyA
	view := TipBalancesView{SharedMinor: 0, Persons: map[uuid.UUID]int64{pA: 100}}
	tests := []struct {
		name string
		req  TipPayoutRequest
		view TipBalancesView
	}{
		{"shared pool empty", TipPayoutRequest{Pool: TipPoolShared, SplitMode: TipSplitEqual, Recipients: []TipRecipient{{PartyID: tipPartyB}}}, view},
		{"person without balance", TipPayoutRequest{Pool: TipPoolPerson, PersonPartyID: &tipPartyB, Kind: TipPayoutKindCash}, view},
		{"food above balance", TipPayoutRequest{Pool: TipPoolPerson, PersonPartyID: &pA, Kind: TipPayoutKindFood, MenuValueMinor: 110}, view},
		{"food fractional toman", TipPayoutRequest{Pool: TipPoolPerson, PersonPartyID: &pA, Kind: TipPayoutKindFood, MenuValueMinor: 15}, view},
		{"food without menu value", TipPayoutRequest{Pool: TipPoolPerson, PersonPartyID: &pA, Kind: TipPayoutKindFood}, view},
		{"person payout without person", TipPayoutRequest{Pool: TipPoolPerson, Kind: TipPayoutKindCash}, view},
		{"unknown pool", TipPayoutRequest{Pool: "bank"}, view},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := planTipPayout(tt.req, tt.view); err == nil {
				t.Fatalf("expected refusal")
			}
		})
	}
	_, err := planTipPayout(TipPayoutRequest{Pool: TipPoolPerson, PersonPartyID: &pA, Kind: TipPayoutKindFood, MenuValueMinor: 15}, view)
	var cErr *codedError
	if !errors.As(err, &cErr) || cErr.code != apierr.FractionalToman {
		t.Fatalf("fractional menu_value_minor err = %v, want fractional_toman", err)
	}
}
