package discrepancies

import (
	"fmt"
	"math/big"
	"strings"
)

// WithinTolerance evaluates whether actual is within tol of expected using
// exact rational arithmetic.
//
// Rules:
//   - If expected == actual, returns true regardless of tolerance config.
//   - If neither Percent nor AbsoluteAmount is set, any non-zero difference returns false.
//   - Percent compares |actual - expected| <= |expected| * (Percent / 100).
//   - AbsoluteAmount compares |actual - expected| <= AbsoluteAmount.
//   - When both Percent and AbsoluteAmount are set, returns true if within either allowance.
func WithinTolerance(expected, actual string, tol Tolerance) (bool, error) {
	expRat, err := parseDecimalRat("expected", expected)
	if err != nil {
		return false, err
	}
	actRat, err := parseDecimalRat("actual", actual)
	if err != nil {
		return false, err
	}

	var pctRat *big.Rat
	if tol.Percent != nil {
		r, err := parseNonNegativeRat("percent", *tol.Percent)
		if err != nil {
			return false, err
		}
		pctRat = r
	}

	var absRat *big.Rat
	if tol.AbsoluteAmount != nil {
		r, err := parseNonNegativeRat("absolute_amount", *tol.AbsoluteAmount)
		if err != nil {
			return false, err
		}
		absRat = r
	}

	diff := new(big.Rat).Sub(actRat, expRat)
	diff.Abs(diff)
	if diff.Sign() == 0 {
		return true, nil
	}

	if pctRat != nil {
		absExp := new(big.Rat).Abs(expRat)
		hundred := big.NewRat(100, 1)
		pctFraction := new(big.Rat).Quo(pctRat, hundred)
		pctLimit := new(big.Rat).Mul(absExp, pctFraction)
		if diff.Cmp(pctLimit) <= 0 {
			return true, nil
		}
	}

	if absRat != nil {
		if diff.Cmp(absRat) <= 0 {
			return true, nil
		}
	}

	return false, nil
}

func computeDifference(expected, actual string) (string, error) {
	expRat, err := parseDecimalRat("expected", expected)
	if err != nil {
		return "", err
	}
	actRat, err := parseDecimalRat("actual", actual)
	if err != nil {
		return "", err
	}
	diff := new(big.Rat).Sub(actRat, expRat)
	return formatRatDecimal(diff, 6), nil
}

func parseDecimalRat(field, raw string) (*big.Rat, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("%w: %s is required", ErrInvalid, field)
	}
	r, ok := new(big.Rat).SetString(trimmed)
	if !ok {
		return nil, fmt.Errorf("%w: %s must be a valid decimal", ErrInvalid, field)
	}
	return r, nil
}

func parseNonNegativeRat(field, raw string) (*big.Rat, error) {
	r, err := parseDecimalRat(field, raw)
	if err != nil {
		return nil, err
	}
	if r.Sign() < 0 {
		return nil, fmt.Errorf("%w: %s must be non-negative", ErrInvalid, field)
	}
	return r, nil
}

func formatRatDecimal(val *big.Rat, decimals int) string {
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
