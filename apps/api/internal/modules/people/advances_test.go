package people

import (
	"errors"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

func TestValidateAdvanceMinorAcceptsWholeTomanOnly(t *testing.T) {
	cases := []struct {
		minor int64
		want  bool
	}{
		{0, false},
		{-10, false},
		{5, false},
		{10, true},
		{2_000_000 * 10, true},
		{20_000_001, false},
	}
	for _, c := range cases {
		if got := validateAdvanceMinor(c.minor); got != c.want {
			t.Fatalf("validateAdvanceMinor(%d) = %v, want %v", c.minor, got, c.want)
		}
	}
}

func TestParseAdvanceMinorRefusesZeroAndFractions(t *testing.T) {
	if got, err := parseAdvanceMinor("20000000"); err != nil || got != 20000000 {
		t.Fatalf("parseAdvanceMinor(20000000) = %d, %v", got, err)
	}
	for _, raw := range []string{"", "0", "-10", "abc"} {
		if _, err := parseAdvanceMinor(raw); !errors.Is(err, ErrAdvanceAmountInvalid) {
			t.Fatalf("parseAdvanceMinor(%q) error = %v, want ErrAdvanceAmountInvalid", raw, err)
		}
	}
	if _, err := parseAdvanceMinor("15"); !errors.Is(err, ErrAdvanceFractionalToman) {
		t.Fatalf("parseAdvanceMinor(15) error = %v, want ErrAdvanceFractionalToman", err)
	}
}

func TestParseSettlementMinorAllowsZeroToRemove(t *testing.T) {
	if got, err := parseSettlementMinor("0"); err != nil || got != 0 {
		t.Fatalf("parseSettlementMinor(0) = %d, %v", got, err)
	}
	if got, err := parseSettlementMinor("1000"); err != nil || got != 1000 {
		t.Fatalf("parseSettlementMinor(1000) = %d, %v", got, err)
	}
	for _, raw := range []string{"-10", "x"} {
		if _, err := parseSettlementMinor(raw); !errors.Is(err, ErrAdvanceSettlementInvalid) {
			t.Fatalf("parseSettlementMinor(%q) error = %v, want ErrAdvanceSettlementInvalid", raw, err)
		}
	}
	if _, err := parseSettlementMinor("15"); !errors.Is(err, ErrAdvanceFractionalToman) {
		t.Fatalf("parseSettlementMinor(15) error = %v, want ErrAdvanceFractionalToman", err)
	}
}

func TestAdvanceErrorsMapToTheirStatuses(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   apierr.Code
	}{
		{ErrAdvanceAmountInvalid, 400, apierr.InvalidAmount},
		{ErrAdvanceSettlementInvalid, 400, apierr.InvalidAmount},
		{ErrAdvanceFractionalToman, 400, apierr.FractionalToman},
		{ErrAdvanceNotStaff, 400, apierr.InvalidPeopleRecord},
		{ErrAdvanceCategoryMissing, 409, apierr.AdvanceCategoryMissing},
		{ErrAdvanceSettlementExceedsOpen, 409, apierr.AdvanceSettlementExceedsOpen},
	}
	for _, c := range cases {
		failure, ok := payslipError(nil, c.err).(*apierr.Failure)
		if !ok {
			t.Fatalf("payslipError(%v) is not a *apierr.Failure", c.err)
		}
		if failure.Status != c.status || failure.Code != c.code {
			t.Fatalf("payslipError(%v) = %d %s, want %d %s", c.err, failure.Status, failure.Code, c.status, c.code)
		}
	}
}
