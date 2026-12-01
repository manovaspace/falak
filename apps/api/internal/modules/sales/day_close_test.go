package sales_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
)

func TestAggregateDayCloseByAccount(t *testing.T) {
	accCash := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	accPOS := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	accSnapp := uuid.MustParse("00000000-0000-0000-0000-000000000003")
	accGenericMkt := uuid.MustParse("00000000-0000-0000-0000-000000000004")

	chDineIn := uuid.MustParse("10000000-0000-0000-0000-000000000001")
	chTakeaway := uuid.MustParse("10000000-0000-0000-0000-000000000002")
	chSnapp := uuid.MustParse("10000000-0000-0000-0000-000000000003")
	chTapsi := uuid.MustParse("10000000-0000-0000-0000-000000000004")

	channelNames := map[uuid.UUID]string{
		chDineIn:   "سالن",
		chTakeaway: "بیرون‌بر",
		chSnapp:    "اسنپ‌فود",
		chTapsi:    "تپسی‌فود",
	}

	tests := []struct {
		name        string
		lines       []sales.DayCloseLine
		mappings    []sales.PaymentMethodAccount
		want        []sales.AccountSaleTotal
		wantErrText []string
	}{
		{
			name:     "empty lines produces empty totals",
			lines:    nil,
			mappings: nil,
			want:     []sales.AccountSaleTotal{},
		},
		{
			name: "cash and card_on_pos across channels roll up per account",
			lines: []sales.DayCloseLine{
				{ChannelID: &chDineIn, PaymentMethod: "cash", AmountMinor: 300000},
				{ChannelID: &chTakeaway, PaymentMethod: "cash", AmountMinor: 200000},
				{ChannelID: &chDineIn, PaymentMethod: "card_on_pos", AmountMinor: 1200000},
			},
			mappings: []sales.PaymentMethodAccount{
				{PaymentMethod: "cash", MoneyAccountID: accCash},
				{PaymentMethod: "card_on_pos", MoneyAccountID: accPOS},
			},
			want: []sales.AccountSaleTotal{
				{MoneyAccountID: accCash, AmountMinor: 500000, PaymentMethod: "cash"},
				{MoneyAccountID: accPOS, AmountMinor: 1200000, PaymentMethod: "card_on_pos"},
			},
		},
		{
			name: "multiple distinct methods mapped to same account use other",
			lines: []sales.DayCloseLine{
				{PaymentMethod: "card_on_pos", AmountMinor: 700000},
				{PaymentMethod: "card_to_card", AmountMinor: 300000},
			},
			mappings: []sales.PaymentMethodAccount{
				{PaymentMethod: "card_on_pos", MoneyAccountID: accPOS},
				{PaymentMethod: "card_to_card", MoneyAccountID: accPOS},
			},
			want: []sales.AccountSaleTotal{
				{MoneyAccountID: accPOS, AmountMinor: 1000000, PaymentMethod: "other"},
			},
		},
		{
			name: "channel-specific mapping overrides default method mapping",
			lines: []sales.DayCloseLine{
				{ChannelID: &chSnapp, PaymentMethod: "marketplace", AmountMinor: 450000},
				{ChannelID: &chTapsi, PaymentMethod: "marketplace", AmountMinor: 150000},
			},
			mappings: []sales.PaymentMethodAccount{
				{PaymentMethod: "marketplace", MoneyAccountID: accGenericMkt},
				{PaymentMethod: "marketplace", ChannelID: &chSnapp, MoneyAccountID: accSnapp},
			},
			want: []sales.AccountSaleTotal{
				{MoneyAccountID: accSnapp, AmountMinor: 450000, PaymentMethod: "marketplace"},
				{MoneyAccountID: accGenericMkt, AmountMinor: 150000, PaymentMethod: "marketplace"},
			},
		},
		{
			name: "zero amount line is skipped from totals when mapped",
			lines: []sales.DayCloseLine{
				{PaymentMethod: "cash", AmountMinor: 0},
				{PaymentMethod: "card_on_pos", AmountMinor: 250000},
			},
			mappings: []sales.PaymentMethodAccount{
				{PaymentMethod: "cash", MoneyAccountID: accCash},
				{PaymentMethod: "card_on_pos", MoneyAccountID: accPOS},
			},
			want: []sales.AccountSaleTotal{
				{MoneyAccountID: accPOS, AmountMinor: 250000, PaymentMethod: "card_on_pos"},
			},
		},
		{
			name: "missing method mapping returns error naming payment method",
			lines: []sales.DayCloseLine{
				{PaymentMethod: "cash", AmountMinor: 100000},
				{PaymentMethod: "card_on_pos", AmountMinor: 200000},
			},
			mappings: []sales.PaymentMethodAccount{
				{PaymentMethod: "cash", MoneyAccountID: accCash},
			},
			wantErrText: []string{"card_on_pos"},
		},
		{
			name: "missing marketplace channel mapping without fallback names channel and method",
			lines: []sales.DayCloseLine{
				{ChannelID: &chSnapp, PaymentMethod: "marketplace", AmountMinor: 300000},
			},
			mappings: []sales.PaymentMethodAccount{
				{PaymentMethod: "cash", MoneyAccountID: accCash},
			},
			wantErrText: []string{"اسنپ‌فود", "marketplace"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := sales.AggregateDayCloseByAccount(tc.lines, tc.mappings, channelNames)
			if len(tc.wantErrText) > 0 {
				if err == nil {
					t.Fatalf("expected error containing %v, got nil", tc.wantErrText)
				}
				var unmapped *sales.UnmappedPaymentMethodError
				if !errors.As(err, &unmapped) {
					t.Fatalf("expected *UnmappedPaymentMethodError, got %T: %v", err, err)
				}
				for _, sub := range tc.wantErrText {
					if !strings.Contains(err.Error(), sub) {
						t.Fatalf("error %q does not contain %q", err.Error(), sub)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("got[%d] = %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestExpectedCash(t *testing.T) {
	tests := []struct {
		name      string
		opening   int64
		cashSales int64
		cashIn    int64
		cashOut   int64
		want      int64
	}{
		{name: "all zeros", want: 0},
		{name: "typical restaurant day", opening: 1000000, cashSales: 500000, cashIn: 200000, cashOut: 50000, want: 1650000},
		{name: "cash out exceeds inflows", opening: 100000, cashSales: 50000, cashIn: 0, cashOut: 200000, want: -50000},
		{name: "negative opening carried forward", opening: -25000, cashSales: 125000, cashIn: 10000, cashOut: 0, want: 110000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := sales.ExpectedCash(tc.opening, tc.cashSales, tc.cashIn, tc.cashOut); got != tc.want {
				t.Fatalf("ExpectedCash(%d, %d, %d, %d) = %d, want %d",
					tc.opening, tc.cashSales, tc.cashIn, tc.cashOut, got, tc.want)
			}
		})
	}
}

func TestOverOrShort(t *testing.T) {
	tests := []struct {
		name     string
		counted  int64
		expected int64
		want     int64
	}{
		{name: "exact match", counted: 1650000, expected: 1650000, want: 0},
		{name: "short by 120000", counted: 1530000, expected: 1650000, want: -120000},
		{name: "over by 5000", counted: 185000, expected: 180000, want: 5000},
		{name: "negative expected", counted: 0, expected: -10000, want: 10000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := sales.OverOrShort(tc.counted, tc.expected); got != tc.want {
				t.Fatalf("OverOrShort(%d, %d) = %d, want %d", tc.counted, tc.expected, got, tc.want)
			}
		})
	}
}

func TestNormalizeAndValidateDayCloseTips(t *testing.T) {
	pAli := uuid.MustParse("20000000-0000-0000-0000-000000000001")
	pSara := uuid.MustParse("20000000-0000-0000-0000-000000000002")
	allowed := map[string]struct{}{
		"cash":        {},
		"card_on_pos": {},
	}

	tests := []struct {
		name    string
		tips    []sales.DayCloseTipInput
		want    []sales.DayCloseTipInput
		wantErr bool
	}{
		{
			name: "shared and person splits normalize split_mode",
			tips: []sales.DayCloseTipInput{
				{PaymentMethod: " cash ", AmountMinor: 50000},
				{PaymentMethod: "cash", PersonPartyID: &pAli, AmountMinor: 30000},
				{PaymentMethod: "card_on_pos", PersonPartyID: &pSara, SplitMode: "person", AmountMinor: 40000},
			},
			want: []sales.DayCloseTipInput{
				{PaymentMethod: "cash", SplitMode: "shared", AmountMinor: 50000},
				{PaymentMethod: "cash", PersonPartyID: &pAli, SplitMode: "person", AmountMinor: 30000},
				{PaymentMethod: "card_on_pos", PersonPartyID: &pSara, SplitMode: "person", AmountMinor: 40000},
			},
		},
		{
			name: "negative amount rejected",
			tips: []sales.DayCloseTipInput{
				{PaymentMethod: "cash", AmountMinor: -1},
			},
			wantErr: true,
		},
		{
			name: "invalid payment method rejected",
			tips: []sales.DayCloseTipInput{
				{PaymentMethod: "bitcoin", AmountMinor: 1000},
			},
			wantErr: true,
		},
		{
			name: "shared mode with person_party_id rejected",
			tips: []sales.DayCloseTipInput{
				{PaymentMethod: "cash", PersonPartyID: &pAli, SplitMode: "shared", AmountMinor: 1000},
			},
			wantErr: true,
		},
		{
			name: "person mode without person_party_id rejected",
			tips: []sales.DayCloseTipInput{
				{PaymentMethod: "cash", SplitMode: "person", AmountMinor: 1000},
			},
			wantErr: true,
		},
		{
			name: "duplicate shared tip for same method rejected",
			tips: []sales.DayCloseTipInput{
				{PaymentMethod: "cash", AmountMinor: 1000},
				{PaymentMethod: "cash", SplitMode: "shared", AmountMinor: 2000},
			},
			wantErr: true,
		},
		{
			name: "duplicate person tip for same method and person rejected",
			tips: []sales.DayCloseTipInput{
				{PaymentMethod: "cash", PersonPartyID: &pAli, AmountMinor: 1000},
				{PaymentMethod: "cash", PersonPartyID: &pAli, AmountMinor: 2000},
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := sales.NormalizeAndValidateDayCloseTips(tc.tips, allowed)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (%+v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("len = %d, want %d (%+v)", len(got), len(tc.want), got)
			}
			for i := range tc.want {
				if got[i].PaymentMethod != tc.want[i].PaymentMethod ||
					got[i].SplitMode != tc.want[i].SplitMode ||
					got[i].AmountMinor != tc.want[i].AmountMinor {
					t.Fatalf("got[%d] = %+v, want %+v", i, got[i], tc.want[i])
				}
				if (got[i].PersonPartyID == nil) != (tc.want[i].PersonPartyID == nil) {
					t.Fatalf("got[%d].PersonPartyID = %v, want %v", i, got[i].PersonPartyID, tc.want[i].PersonPartyID)
				}
				if got[i].PersonPartyID != nil && *got[i].PersonPartyID != *tc.want[i].PersonPartyID {
					t.Fatalf("got[%d].PersonPartyID = %s, want %s", i, *got[i].PersonPartyID, *tc.want[i].PersonPartyID)
				}
			}
		})
	}
}

func TestAggregateDayCloseTips(t *testing.T) {
	tipBox := uuid.MustParse("00000000-0000-0000-0000-000000000010")
	accPOS := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	pAli := uuid.MustParse("20000000-0000-0000-0000-000000000001")
	pSara := uuid.MustParse("20000000-0000-0000-0000-000000000002")

	tests := []struct {
		name     string
		tips     []sales.DayCloseTip
		mappings []sales.PaymentMethodAccount
		tipBoxID *uuid.UUID
		want     []sales.DayCloseTipPosting
		wantErr  bool
	}{
		{
			name:     "cash tips go to tip box and card tips go to mapped POS account preserving splits",
			tipBoxID: &tipBox,
			tips: []sales.DayCloseTip{
				{PaymentMethod: "cash", SplitMode: "shared", AmountMinor: 50000},
				{PaymentMethod: "cash", PersonPartyID: &pAli, SplitMode: "person", AmountMinor: 30000},
				{PaymentMethod: "card_on_pos", PersonPartyID: &pSara, SplitMode: "person", AmountMinor: 40000},
				{PaymentMethod: "cash", PersonPartyID: &pSara, SplitMode: "person", AmountMinor: 0},
			},
			mappings: []sales.PaymentMethodAccount{
				{PaymentMethod: "card_on_pos", MoneyAccountID: accPOS},
			},
			want: []sales.DayCloseTipPosting{
				{MoneyAccountID: accPOS, PaymentMethod: "card_on_pos", PersonPartyID: &pSara, AmountMinor: 40000},
				{MoneyAccountID: tipBox, PaymentMethod: "cash", PersonPartyID: nil, AmountMinor: 50000},
				{MoneyAccountID: tipBox, PaymentMethod: "cash", PersonPartyID: &pAli, AmountMinor: 30000},
			},
		},
		{
			name:     "cash tips without tip box returns error",
			tipBoxID: nil,
			tips: []sales.DayCloseTip{
				{PaymentMethod: "cash", SplitMode: "shared", AmountMinor: 50000},
			},
			wantErr: true,
		},
		{
			name:     "zero cash tip without tip box succeeds with empty postings",
			tipBoxID: nil,
			tips: []sales.DayCloseTip{
				{PaymentMethod: "cash", SplitMode: "shared", AmountMinor: 0},
			},
			want: []sales.DayCloseTipPosting{},
		},
		{
			name:     "unmapped non-cash tip returns error",
			tipBoxID: &tipBox,
			tips: []sales.DayCloseTip{
				{PaymentMethod: "card_on_pos", SplitMode: "shared", AmountMinor: 25000},
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := sales.AggregateDayCloseTips(tc.tips, tc.mappings, tc.tipBoxID)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (%+v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
			for i := range tc.want {
				if got[i].MoneyAccountID != tc.want[i].MoneyAccountID ||
					got[i].PaymentMethod != tc.want[i].PaymentMethod ||
					got[i].AmountMinor != tc.want[i].AmountMinor {
					t.Fatalf("got[%d] = %+v, want %+v", i, got[i], tc.want[i])
				}
				if (got[i].PersonPartyID == nil) != (tc.want[i].PersonPartyID == nil) {
					t.Fatalf("got[%d].PersonPartyID = %v, want %v", i, got[i].PersonPartyID, tc.want[i].PersonPartyID)
				}
				if got[i].PersonPartyID != nil && *got[i].PersonPartyID != *tc.want[i].PersonPartyID {
					t.Fatalf("got[%d].PersonPartyID = %s, want %s", i, *got[i].PersonPartyID, *tc.want[i].PersonPartyID)
				}
			}
		})
	}
}
