package quantity

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Scale is the number of Milli units in one unit of stock.
const Scale = 1000

// Max is the largest absolute quantity NUMERIC(12,3) stores: 999,999,999.999.
const Max Milli = 999_999_999_999

// maxWhole is the largest whole-unit part Parse accepts without overflowing
// int64 once the three fractional digits are added.
const maxWhole = (math.MaxInt64 - (Scale - 1)) / Scale

// ErrInvalid is wrapped by every error this package returns for input text or
// float values that cannot be represented exactly.
var ErrInvalid = errors.New("invalid quantity")

// Milli is a quantity in thousandths of a unit.
type Milli int64

// FromFloat converts a float64 request value to Milli. It uses the shortest
// decimal text that round-trips to v, which recovers the decimal the client
// sent, then parses that text exactly. It never multiplies floats. It rejects
// NaN, infinities, more than three non-zero decimals and values outside Max.
func FromFloat(v float64) (Milli, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%w: %v is not finite", ErrInvalid, v)
	}
	m, err := Parse(strconv.FormatFloat(v, 'f', -1, 64))
	if err != nil {
		return 0, err
	}
	if !m.InRange() {
		return 0, fmt.Errorf("%w: %s is outside NUMERIC(12,3)", ErrInvalid, m)
	}
	return m, nil
}

// Parse reads exact decimal text as PostgreSQL returns NUMERIC, such as "12",
// "-0.5", "12.340" or "1.2500". Trailing zeros beyond three decimals are
// accepted; any other digit beyond three decimals is an error. Parse does not
// check Max, so sums may use it; callers that store a value check InRange.
func Parse(s string) (Milli, error) {
	text := s
	negative := false
	switch {
	case strings.HasPrefix(text, "-"):
		negative = true
		text = text[1:]
	case strings.HasPrefix(text, "+"):
		text = text[1:]
	}
	whole, fraction, hasPoint := strings.Cut(text, ".")
	if !isDigits(whole) || (hasPoint && !isDigits(fraction)) {
		return 0, fmt.Errorf("%w: %q is not a decimal number", ErrInvalid, s)
	}
	if len(fraction) > 3 {
		if strings.Trim(fraction[3:], "0") != "" {
			return 0, fmt.Errorf("%w: %q has more than three decimals", ErrInvalid, s)
		}
		fraction = fraction[:3]
	}
	fraction += strings.Repeat("0", 3-len(fraction))
	wholeValue, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || wholeValue > maxWhole {
		return 0, fmt.Errorf("%w: %q overflows", ErrInvalid, s)
	}
	fractionValue, err := strconv.ParseInt(fraction, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q is not a decimal number", ErrInvalid, s)
	}
	m := Milli(wholeValue*Scale + fractionValue)
	if negative {
		m = -m
	}
	return m, nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// String returns the canonical form with exactly three decimals, such as
// "12.340", "0.000" or "-0.500".
func (m Milli) String() string {
	magnitude := uint64(m)
	sign := ""
	if m < 0 {
		magnitude = uint64(-(m + 1)) + 1
		sign = "-"
	}
	return fmt.Sprintf("%s%d.%03d", sign, magnitude/Scale, magnitude%Scale)
}

// Float64 returns the nearest float64 to the quantity. It is for JSON output
// only; never use it for arithmetic.
func (m Milli) Float64() float64 {
	return float64(m) / Scale
}

// InRange reports whether the absolute value fits NUMERIC(12,3).
func (m Milli) InRange() bool {
	return m >= -Max && m <= Max
}

// Value implements driver.Valuer. It sends the exact decimal text so the
// database stores precisely this quantity.
func (m Milli) Value() (driver.Value, error) {
	return m.String(), nil
}

// Scan implements sql.Scanner for exact text (string or []byte) and for whole
// units (int64). A float64 is rejected so callers cannot round through float8,
// and NULL is rejected so callers use COALESCE.
func (m *Milli) Scan(src any) error {
	switch v := src.(type) {
	case string:
		parsed, err := Parse(v)
		if err != nil {
			return err
		}
		*m = parsed
	case []byte:
		parsed, err := Parse(string(v))
		if err != nil {
			return err
		}
		*m = parsed
	case int64:
		if v > int64(maxWhole) || v < -int64(maxWhole) {
			return fmt.Errorf("%w: %d whole units overflow", ErrInvalid, v)
		}
		*m = Milli(v * Scale)
	case nil:
		return fmt.Errorf("%w: NULL quantity, use COALESCE", ErrInvalid)
	default:
		return fmt.Errorf("%w: cannot scan %T exactly, select NUMERIC text", ErrInvalid, src)
	}
	return nil
}
