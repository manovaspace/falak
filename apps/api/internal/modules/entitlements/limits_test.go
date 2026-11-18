package entitlements_test

import (
	"errors"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
)

func TestValidateLimitsAcceptsNonNegativeAndNil(t *testing.T) {
	val0 := int64(0)
	val10 := int64(10)
	limits := entitlements.Limits{
		Seats:            &val0,
		ActiveItems:      &val10,
		ExpensesPerMonth: nil,
		StorageBytes:     nil,
	}
	if err := entitlements.ValidateLimits(limits); err != nil {
		t.Fatalf("ValidateLimits valid error = %v", err)
	}
}

func TestValidateLimitsRejectsNegativeValues(t *testing.T) {
	neg := int64(-1)
	for _, l := range []entitlements.Limits{
		{Seats: &neg},
		{ActiveItems: &neg},
		{ExpensesPerMonth: &neg},
		{StorageBytes: &neg},
	} {
		if err := entitlements.ValidateLimits(l); !errors.Is(err, entitlements.ErrInvalidLimits) {
			t.Fatalf("ValidateLimits(%+v) error = %v, want ErrInvalidLimits", l, err)
		}
	}
}

func TestValidateReasonRejectsShortOrEmpty(t *testing.T) {
	for _, r := range []string{"", "  ", "a", "ab", "  x "} {
		if _, err := entitlements.ValidateReason(r); !errors.Is(err, entitlements.ErrReasonRequired) {
			t.Fatalf("ValidateReason(%q) error = %v, want ErrReasonRequired", r, err)
		}
	}
	trimmed, err := entitlements.ValidateReason("  valid reason  ")
	if err != nil {
		t.Fatalf("valid reason error = %v", err)
	}
	if trimmed != "valid reason" {
		t.Fatalf("trimmed = %q, want 'valid reason'", trimmed)
	}
}
