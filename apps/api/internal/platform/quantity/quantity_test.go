package quantity

import (
	"errors"
	"math"
	"testing"
)

func TestParse(t *testing.T) {
	cases := map[string]Milli{
		"12":                   12000,
		"-0.5":                 -500,
		"+3":                   3000,
		"12.340":               12340,
		"0.000":                0,
		"-0.000":               0,
		"1.2500":               1250,
		"0.001":                1,
		"999999999.999":        999_999_999_999,
		"-0.001":               -1,
		"9223372036854774.999": 9223372036854774999,
	}
	for input, want := range cases {
		got, err := Parse(input)
		if err != nil {
			t.Fatalf("Parse(%q) error = %v", input, err)
		}
		if got != want {
			t.Fatalf("Parse(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestParseRejects(t *testing.T) {
	for _, input := range []string{
		"", "-", "+", ".5", "12.", "1e-4", "1E3", " 1", "1 ", "1.0005", "0.0001",
		"1,5", "abc", "--1", "1.2.3", "9223372036854775808", "99999999999999999999",
		"9223372036854775.000",
	} {
		if _, err := Parse(input); !errors.Is(err, ErrInvalid) {
			t.Fatalf("Parse(%q) error = %v, want ErrInvalid", input, err)
		}
	}
}

func TestFromFloat(t *testing.T) {
	cases := map[float64]Milli{
		0:              0,
		0.1:            100,
		0.056:          56,
		-0.5:           -500,
		999999999.999:  999_999_999_999,
		-999999999.999: -999_999_999_999,
		0.001:          1,
	}
	for input, want := range cases {
		got, err := FromFloat(input)
		if err != nil {
			t.Fatalf("FromFloat(%v) error = %v", input, err)
		}
		if got != want {
			t.Fatalf("FromFloat(%v) = %d, want %d", input, got, want)
		}
	}
}

func TestFromFloatRejects(t *testing.T) {
	tenth, fifth := 0.1, 0.2 // variables: constant 0.1+0.2 is exact and would pass
	for name, input := range map[string]float64{
		"nan":              math.NaN(),
		"inf":              math.Inf(1),
		"neg inf":          math.Inf(-1),
		"four decimals":    0.0001,
		"sum of decimals":  tenth + fifth,
		"exponent small":   1e-4,
		"five decimals":    1.0005,
		"one billion":      1000000000,
		"negative billion": -1000000000,
		"huge":             1e300,
	} {
		if _, err := FromFloat(input); !errors.Is(err, ErrInvalid) {
			t.Fatalf("FromFloat(%s = %v) error = %v, want ErrInvalid", name, input, err)
		}
	}
}

func TestString(t *testing.T) {
	cases := map[Milli]string{
		0:               "0.000",
		12340:           "12.340",
		-500:            "-0.500",
		1:               "0.001",
		-1:              "-0.001",
		999_999_999_999: "999999999.999",
		math.MinInt64:   "-9223372036854775.808",
	}
	for input, want := range cases {
		if got := input.String(); got != want {
			t.Fatalf("Milli(%d).String() = %q, want %q", int64(input), got, want)
		}
	}
}

func TestFloat64AndRange(t *testing.T) {
	if got := Milli(56).Float64(); got != 0.056 {
		t.Fatalf("Float64() = %v, want 0.056", got)
	}
	if !Max.InRange() || !(-Max).InRange() {
		t.Fatal("Max and -Max must be in range")
	}
	if (Max + 1).InRange() || (-Max - 1).InRange() {
		t.Fatal("Max+1 and -Max-1 must be out of range")
	}
}

func TestValueScanRoundTrip(t *testing.T) {
	for _, original := range []Milli{0, 56, -500, 999_999_999_999} {
		value, err := original.Value()
		if err != nil {
			t.Fatalf("Value() error = %v", err)
		}
		text, ok := value.(string)
		if !ok {
			t.Fatalf("Value() = %T, want string", value)
		}
		var fromString Milli
		if err := fromString.Scan(text); err != nil || fromString != original {
			t.Fatalf("Scan(string %q) = %d, %v; want %d", text, fromString, err, original)
		}
		var fromBytes Milli
		if err := fromBytes.Scan([]byte(text)); err != nil || fromBytes != original {
			t.Fatalf("Scan([]byte %q) = %d, %v; want %d", text, fromBytes, err, original)
		}
	}
}

func TestScanRejects(t *testing.T) {
	var m Milli
	if err := m.Scan(0.056); err == nil {
		t.Fatal("Scan(float64) must fail")
	}
	if err := m.Scan(nil); err == nil {
		t.Fatal("Scan(nil) must fail")
	}
	if err := m.Scan("0.0001"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Scan(\"0.0001\") = %v, want ErrInvalid", err)
	}
}

func TestScanInt64IsWholeUnits(t *testing.T) {
	var m Milli
	if err := m.Scan(int64(3)); err != nil || m != 3000 {
		t.Fatalf("Scan(int64 3) = %d, %v; want 3000", m, err)
	}
	if err := m.Scan(int64(math.MaxInt64)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Scan(huge int64) = %v, want ErrInvalid", err)
	}
}
