package expenses

import (
	"testing"
	"time"
)

func TestValuationRateSelectionAndStaleness(t *testing.T) {
	baseTime := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	usdUnit := ValuationUnit{Code: "USD", Name: "دلار آمریکا", Kind: "currency", Decimals: 2}
	goldUnit := ValuationUnit{Code: "GOLD_18K_GRAM", Name: "طلای ۱۸ عیار (گرم)", Kind: "metal", Decimals: 3}

	tests := []struct {
		name           string
		unit           ValuationUnit
		amountMinor    string
		occurredAt     time.Time
		quotes         []RateQuote
		wantMissing    bool
		wantStale      bool
		wantQuoteID    string
		wantRateInIRR  string
		wantEquivalent string
	}{
		{
			name:        "selects latest quote at or before occurred_at and ignores future quotes",
			unit:        usdUnit,
			amountMinor: "29502100",
			occurredAt:  baseTime,
			quotes: []RateQuote{
				{ID: "q-old", UnitCode: "USD", RateInIRR: "2800000", QuotedAt: baseTime.Add(-26 * time.Hour), Source: "tgju"},
				{ID: "q-2h", UnitCode: "USD", RateInIRR: "2950210", QuotedAt: baseTime.Add(-2 * time.Hour), Source: "tgju"},
				{ID: "q-future", UnitCode: "USD", RateInIRR: "3100000", QuotedAt: baseTime.Add(1 * time.Hour), Source: "tgju"},
			},
			wantMissing:    false,
			wantStale:      false,
			wantQuoteID:    "q-2h",
			wantRateInIRR:  "2950210",
			wantEquivalent: "10.00",
		},
		{
			name:        "gold 18k exact conversion",
			unit:        goldUnit,
			amountMinor: "258779000",
			occurredAt:  baseTime,
			quotes: []RateQuote{
				{ID: "q-gold", UnitCode: "GOLD_18K_GRAM", RateInIRR: "258779000", QuotedAt: baseTime.Add(-30 * time.Minute), Source: "tgju"},
			},
			wantMissing:    false,
			wantStale:      false,
			wantQuoteID:    "q-gold",
			wantRateInIRR:  "258779000",
			wantEquivalent: "1.000",
		},
		{
			name:        "manual quote wins tie on quoted_at",
			unit:        usdUnit,
			amountMinor: "30000000",
			occurredAt:  baseTime,
			quotes: []RateQuote{
				{ID: "q-tgju", UnitCode: "USD", RateInIRR: "2000000", QuotedAt: baseTime, Source: "tgju", IsManual: false},
				{ID: "q-manual", UnitCode: "USD", RateInIRR: "3000000", QuotedAt: baseTime, Source: "manual", IsManual: true},
			},
			wantMissing:    false,
			wantStale:      false,
			wantQuoteID:    "q-manual",
			wantRateInIRR:  "3000000",
			wantEquivalent: "10.00",
		},
		{
			name:        "exactly 24 hours old is not stale",
			unit:        usdUnit,
			amountMinor: "29502100",
			occurredAt:  baseTime,
			quotes: []RateQuote{
				{ID: "q-24h", UnitCode: "USD", RateInIRR: "2950210", QuotedAt: baseTime.Add(-24 * time.Hour), Source: "tgju"},
			},
			wantMissing:    false,
			wantStale:      false,
			wantQuoteID:    "q-24h",
			wantRateInIRR:  "2950210",
			wantEquivalent: "10.00",
		},
		{
			name:        "older than 24 hours is stale",
			unit:        usdUnit,
			amountMinor: "29502100",
			occurredAt:  baseTime,
			quotes: []RateQuote{
				{ID: "q-stale", UnitCode: "USD", RateInIRR: "2950210", QuotedAt: baseTime.Add(-24*time.Hour - time.Second), Source: "tgju"},
			},
			wantMissing:    false,
			wantStale:      true,
			wantQuoteID:    "q-stale",
			wantRateInIRR:  "2950210",
			wantEquivalent: "10.00",
		},
		{
			name:        "no quote at or before occurred_at produces missing valuation",
			unit:        usdUnit,
			amountMinor: "29502100",
			occurredAt:  baseTime,
			quotes: []RateQuote{
				{ID: "q-after", UnitCode: "USD", RateInIRR: "2950210", QuotedAt: baseTime.Add(time.Minute), Source: "tgju"},
			},
			wantMissing: true,
			wantStale:   false,
		},
		{
			name:        "rounding half away from zero up on .005",
			unit:        usdUnit,
			amountMinor: "1005",
			occurredAt:  baseTime,
			quotes: []RateQuote{
				{ID: "q-r1", UnitCode: "USD", RateInIRR: "1000", QuotedAt: baseTime, Source: "tgju"},
			},
			wantMissing:    false,
			wantStale:      false,
			wantQuoteID:    "q-r1",
			wantRateInIRR:  "1000",
			wantEquivalent: "1.01",
		},
		{
			name:        "rounding half away from zero down below .005",
			unit:        usdUnit,
			amountMinor: "10049",
			occurredAt:  baseTime,
			quotes: []RateQuote{
				{ID: "q-r2", UnitCode: "USD", RateInIRR: "10000", QuotedAt: baseTime, Source: "tgju"},
			},
			wantMissing:    false,
			wantStale:      false,
			wantQuoteID:    "q-r2",
			wantRateInIRR:  "10000",
			wantEquivalent: "1.00",
		},
		{
			name:        "gold rounding half away from zero on .0005",
			unit:        goldUnit,
			amountMinor: "20005",
			occurredAt:  baseTime,
			quotes: []RateQuote{
				{ID: "q-g1", UnitCode: "GOLD_18K_GRAM", RateInIRR: "10000", QuotedAt: baseTime, Source: "tgju"},
			},
			wantMissing:    false,
			wantStale:      false,
			wantQuoteID:    "q-g1",
			wantRateInIRR:  "10000",
			wantEquivalent: "2.001",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ComputeValuation(tc.unit, tc.amountMinor, tc.occurredAt, tc.quotes)
			if err != nil {
				t.Fatalf("ComputeValuation() error = %v", err)
			}
			if got.Missing != tc.wantMissing {
				t.Fatalf("Missing = %t, want %t", got.Missing, tc.wantMissing)
			}
			if got.IsStale != tc.wantStale {
				t.Fatalf("IsStale = %t, want %t", got.IsStale, tc.wantStale)
			}
			if tc.wantMissing {
				if got.RateQuoteID != nil || got.RateInIRR != nil || got.QuotedAt != nil || got.EquivalentAmount != nil {
					t.Fatalf("missing valuation should have nil rate/quote/equivalent, got %+v", got)
				}
				return
			}
			if got.RateQuoteID == nil || *got.RateQuoteID != tc.wantQuoteID {
				t.Fatalf("RateQuoteID = %v, want %q", got.RateQuoteID, tc.wantQuoteID)
			}
			if got.RateInIRR == nil || *got.RateInIRR != tc.wantRateInIRR {
				t.Fatalf("RateInIRR = %v, want %q", got.RateInIRR, tc.wantRateInIRR)
			}
			if got.EquivalentAmount == nil || *got.EquivalentAmount != tc.wantEquivalent {
				t.Fatalf("EquivalentAmount = %v, want %q", got.EquivalentAmount, tc.wantEquivalent)
			}
		})
	}
}
