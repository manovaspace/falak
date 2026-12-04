package discrepancies

import (
	"fmt"
	"math/big"
)

// DefaultConversionFactor is used when no supplier unit conversion applies: the
// billed quantity is already in the item's stock unit.
const DefaultConversionFactor = "1"

// ConvertQuantity converts a billed quantity into the item's stock unit by
// multiplying it by factor (stock units per supplier unit). It runs before any
// tolerance is applied, so a bill in crates is never compared raw with a receive
// in kilograms (Money doc §15, ADR-084).
func ConvertQuantity(quantity, factor string) (*big.Rat, error) {
	qty, err := parseNonNegativeRat("quantity", quantity)
	if err != nil {
		return nil, err
	}
	f, err := parseDecimalRat("factor", factor)
	if err != nil {
		return nil, err
	}
	if f.Sign() <= 0 {
		return nil, fmt.Errorf("%w: factor must be positive", ErrInvalid)
	}
	return new(big.Rat).Mul(qty, f), nil
}

// QuantityComparison is the outcome of comparing billed and received quantity.
// Kind is empty when the variance is inside tolerance (the variance is still
// reported through Difference).
type QuantityComparison struct {
	Kind       Kind
	Expected   string
	Actual     string
	Difference string
}

// CompareQuantity converts the billed quantity to stock units, then decides
// whether the received quantity is short, over or within tolerance. An empty
// factor means DefaultConversionFactor. The received quantity is the trusted side.
func CompareQuantity(billed, received, factor string, tol Tolerance) (QuantityComparison, error) {
	if factor == "" {
		factor = DefaultConversionFactor
	}
	expected, err := ConvertQuantity(billed, factor)
	if err != nil {
		return QuantityComparison{}, err
	}
	actual, err := parseNonNegativeRat("received", received)
	if err != nil {
		return QuantityComparison{}, err
	}
	expText := formatRatDecimal(expected, 6)
	actText := formatRatDecimal(actual, 6)
	diff, err := computeDifference(expText, actText)
	if err != nil {
		return QuantityComparison{}, err
	}
	out := QuantityComparison{Expected: expText, Actual: actText, Difference: diff}
	within, err := WithinTolerance(expText, actText, tol)
	if err != nil {
		return QuantityComparison{}, err
	}
	if within {
		return out, nil
	}
	if actual.Cmp(expected) < 0 {
		out.Kind = KindQuantityShort
	} else {
		out.Kind = KindQuantityOver
	}
	return out, nil
}

// PriceComparison is the outcome of comparing a bill unit price with a baseline
// price (the last posted price for the item). Outside is true when the difference
// exceeds the tolerance.
type PriceComparison struct {
	Expected   string
	Actual     string
	Difference string
	Outside    bool
}

// ComparePrice reports whether the bill unit price differs from the baseline
// beyond tol. A price variance is informational; it never changes the bill.
func ComparePrice(baseline, price string, tol Tolerance) (PriceComparison, error) {
	diff, err := computeDifference(baseline, price)
	if err != nil {
		return PriceComparison{}, err
	}
	within, err := WithinTolerance(baseline, price, tol)
	if err != nil {
		return PriceComparison{}, err
	}
	return PriceComparison{Expected: baseline, Actual: price, Difference: diff, Outside: !within}, nil
}

// RatText formats a non-negative or signed rational with six decimals, the same
// precision discrepancy rows store.
func RatText(r *big.Rat) string {
	return formatRatDecimal(r, 6)
}
