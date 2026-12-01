package expenses

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// StaleQuoteAge is the maximum age of a quote before a valuation is marked stale.
const StaleQuoteAge = 24 * time.Hour

var (
	ErrValuationUnitNotFound = errors.New("reference unit not found for organization")
	ErrValuationRateInvalid  = errors.New("rate_in_irr must be a positive decimal with at most 4 fractional digits")
	ErrValuationReason       = errors.New("reason must be between 1 and 500 characters")
)

// Valuation is the current reference-unit valuation attached to an entry,
// expense, or payment response.
type Valuation struct {
	Unit             string     `json:"unit"`
	RateQuoteID      *string    `json:"rate_quote_id,omitempty"`
	RateInIRR        *string    `json:"rate_in_irr"`
	QuotedAt         *time.Time `json:"quoted_at"`
	Source           *string    `json:"source"`
	EquivalentAmount *string    `json:"equivalent_amount"`
	IsStale          bool       `json:"is_stale"`
	Missing          bool       `json:"missing"`
	IsManualOverride bool       `json:"is_manual_override"`
}

// ValuationHistoryItem is one current or superseded valuation row returned by
// GET /api/v1/entries/:id/valuations.
type ValuationHistoryItem struct {
	ID               string     `json:"id"`
	Unit             string     `json:"unit"`
	RateQuoteID      *string    `json:"rate_quote_id"`
	RateInIRR        *string    `json:"rate_in_irr"`
	QuotedAt         *time.Time `json:"quoted_at"`
	Source           *string    `json:"source"`
	EquivalentAmount *string    `json:"equivalent_amount"`
	IsStale          bool       `json:"is_stale"`
	Missing          bool       `json:"missing"`
	IsManualOverride bool       `json:"is_manual_override"`
	OverrideActor    *string    `json:"override_actor,omitempty"`
	OverrideReason   *string    `json:"override_reason"`
	ComputedAt       time.Time  `json:"computed_at"`
	RecordVersion    int        `json:"record_version"`
	SupersededAt     *time.Time `json:"superseded_at"`
	SupersededReason *string    `json:"superseded_reason"`
}

// ValuationRevisionDetail summarizes one valuation snapshot inside revision Details.
type ValuationRevisionDetail struct {
	Unit             string  `json:"unit"`
	RateInIRR        *string `json:"rate_in_irr"`
	EquivalentAmount *string `json:"equivalent_amount"`
	IsStale          bool    `json:"is_stale"`
	Missing          bool    `json:"missing"`
}

var defaultValuationUnitList = []ValuationUnit{
	{Code: "USD", Name: "دلار آمریکا", Kind: "currency", Decimals: 2},
	{Code: "GOLD_18K_GRAM", Name: "طلای ۱۸ عیار (گرم)", Kind: "metal", Decimals: 3},
}

var defaultValuationDecimals = map[string]int{
	"USD":           2,
	"GOLD_18K_GRAM": 3,
}

// SelectQuote chooses the latest quote for unitCode with quoted_at <= occurredAt.
// When two quotes share quoted_at, a manual quote wins; remaining ties break by
// later fetched_at then ID.
func SelectQuote(unitCode string, occurredAt time.Time, quotes []RateQuote) (RateQuote, bool) {
	var (
		best  RateQuote
		found bool
	)
	target := occurredAt.UTC()
	for _, q := range quotes {
		if q.UnitCode != unitCode {
			continue
		}
		qt := q.QuotedAt.UTC()
		if qt.After(target) {
			continue
		}
		if !found || quoteBetter(q, best) {
			best = q
			found = true
		}
	}
	return best, found
}

func quoteBetter(candidate, current RateQuote) bool {
	ct := candidate.QuotedAt.UTC()
	bt := current.QuotedAt.UTC()
	if !ct.Equal(bt) {
		return ct.After(bt)
	}
	if candidate.IsManual != current.IsManual {
		return candidate.IsManual
	}
	cf := candidate.FetchedAt.UTC()
	bf := current.FetchedAt.UTC()
	if !cf.Equal(bf) {
		return cf.After(bf)
	}
	return candidate.ID > current.ID
}

// ComputeEquivalent divides amountMinorUnits by rateInIRR using exact rational
// arithmetic and rounds half away from zero to decimals places.
func ComputeEquivalent(amountMinorUnits, rateInIRR string, decimals int) (string, error) {
	if decimals < 0 || decimals > 6 {
		return "", fmt.Errorf("decimals %d out of range", decimals)
	}
	amtRat, ok := new(big.Rat).SetString(strings.TrimSpace(amountMinorUnits))
	if !ok || amtRat.Sign() <= 0 {
		return "", fmt.Errorf("invalid amount_minor_units")
	}
	rateRat, ok := new(big.Rat).SetString(strings.TrimSpace(rateInIRR))
	if !ok || rateRat.Sign() <= 0 {
		return "", ErrValuationRateInvalid
	}
	quot := new(big.Rat).Quo(amtRat, rateRat)
	return FormatDecimalHalfAwayFromZero(quot, decimals), nil
}

// FormatDecimalHalfAwayFromZero formats a non-negative rational value to
// exactly decimals fractional digits, rounding half away from zero.
func FormatDecimalHalfAwayFromZero(val *big.Rat, decimals int) string {
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	scaled := new(big.Rat).Mul(val, new(big.Rat).SetInt(scale))
	num := new(big.Int).Set(scaled.Num())
	den := new(big.Int).Set(scaled.Denom())

	sign := ""
	if num.Sign() < 0 {
		sign = "-"
		num.Abs(num)
	}
	q, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	twiceRem := new(big.Int).Mul(rem, big.NewInt(2))
	if twiceRem.Cmp(den) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if decimals == 0 {
		return sign + q.String()
	}
	digits := q.String()
	if len(digits) <= decimals {
		digits = strings.Repeat("0", decimals+1-len(digits)) + digits
	}
	split := len(digits) - decimals
	return sign + digits[:split] + "." + digits[split:]
}

// ComputeValuation selects the quote at occurredAt for unit and computes the
// valuation snapshot. If no quote exists at or before occurredAt, it returns a
// missing valuation (nil rate/equivalent, is_stale=false, missing=true).
func ComputeValuation(unit ValuationUnit, amountMinorUnits string, occurredAt time.Time, quotes []RateQuote) (Valuation, error) {
	quote, ok := SelectQuote(unit.Code, occurredAt, quotes)
	if !ok {
		return Valuation{
			Unit:    unit.Code,
			IsStale: false,
			Missing: true,
		}, nil
	}
	equiv, err := ComputeEquivalent(amountMinorUnits, quote.RateInIRR, unit.Decimals)
	if err != nil {
		return Valuation{}, err
	}
	quotedAt := quote.QuotedAt.UTC()
	rateStr := TrimRateDecimal(quote.RateInIRR)
	qid := quote.ID
	src := quote.Source
	isStale := occurredAt.UTC().Sub(quotedAt) > StaleQuoteAge

	return Valuation{
		Unit:             unit.Code,
		RateQuoteID:      &qid,
		RateInIRR:        &rateStr,
		QuotedAt:         &quotedAt,
		Source:           &src,
		EquivalentAmount: &equiv,
		IsStale:          isStale,
		Missing:          false,
		IsManualOverride: false,
	}, nil
}

// ParsePositiveRate validates a rate_in_irr input (positive decimal, max 20
// integer digits and 4 fractional digits) and returns its canonical string.
func ParsePositiveRate(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if !validDecimal(cleaned, 20, 4) {
		return "", ErrValuationRateInvalid
	}
	rat, ok := new(big.Rat).SetString(cleaned)
	if !ok || rat.Sign() <= 0 {
		return "", ErrValuationRateInvalid
	}
	return TrimRateDecimal(cleaned), nil
}

// TrimRateDecimal strips leading zeros and trailing fractional zeros from an
// unsigned decimal string.
func TrimRateDecimal(value string) string {
	parts := strings.SplitN(strings.TrimSpace(value), ".", 2)
	intPart := strings.TrimLeft(parts[0], "0")
	if intPart == "" {
		intPart = "0"
	}
	if len(parts) == 1 {
		return intPart
	}
	frac := strings.TrimRight(parts[1], "0")
	if frac == "" {
		return intPart
	}
	return intPart + "." + frac
}

// FormatEquivalentFromDB formats a numeric(30,6) value read from PostgreSQL to
// the unit's configured decimal places.
func FormatEquivalentFromDB(raw string, decimals int) string {
	rat, ok := new(big.Rat).SetString(strings.TrimSpace(raw))
	if !ok {
		return strings.TrimSpace(raw)
	}
	return FormatDecimalHalfAwayFromZero(rat, decimals)
}

func valuationRevisionDetails(vals []Valuation) []ValuationRevisionDetail {
	out := make([]ValuationRevisionDetail, 0, len(vals))
	for _, v := range vals {
		out = append(out, ValuationRevisionDetail{
			Unit:             v.Unit,
			RateInIRR:        v.RateInIRR,
			EquivalentAmount: v.EquivalentAmount,
			IsStale:          v.IsStale,
			Missing:          v.Missing,
		})
	}
	return out
}
