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
