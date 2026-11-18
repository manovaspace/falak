package entitlements_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
)

func int64Ptr(value int64) *int64 {
	return &value
}

func validPlan() entitlements.Plan {
	return entitlements.Plan{
		Key:     "starter",
		NameFa:  "پایه",
		NameEn:  "Starter",
		Modules: []entitlements.Module{entitlements.ModuleInventory},
		Active:  true,
	}
}

func TestValidatePlanAcceptsAWellFormedPlan(t *testing.T) {
	plan := validPlan()
	plan.Limits = entitlements.Limits{
		Seats:            int64Ptr(5),
		ActiveItems:      int64Ptr(0),
		ExpensesPerMonth: int64Ptr(100),
		StorageBytes:     int64Ptr(1 << 40),
	}
	if err := entitlements.ValidatePlan(plan); err != nil {
		t.Fatalf("ValidatePlan(valid) error = %v", err)
	}
}

func TestValidatePlanRejectsBadKeys(t *testing.T) {
	for _, key := range []string{"", "a", "Pilot", "1plan", "has space", "x_" + strings.Repeat("a", 40)} {
		plan := validPlan()
		plan.Key = key
		if err := entitlements.ValidatePlan(plan); !errors.Is(err, entitlements.ErrInvalidPlan) {
			t.Fatalf("key %q error = %v, want ErrInvalidPlan", key, err)
		}
	}
}

func TestValidatePlanRequiresBothNames(t *testing.T) {
	plan := validPlan()
	plan.NameFa = "   "
	if err := entitlements.ValidatePlan(plan); !errors.Is(err, entitlements.ErrInvalidPlan) {
		t.Fatalf("blank name_fa error = %v, want ErrInvalidPlan", err)
	}
	plan = validPlan()
	plan.NameEn = ""
	if err := entitlements.ValidatePlan(plan); !errors.Is(err, entitlements.ErrInvalidPlan) {
		t.Fatalf("blank name_en error = %v, want ErrInvalidPlan", err)
	}
}

func TestValidatePlanRejectsUnknownAndDuplicateModules(t *testing.T) {
	plan := validPlan()
	plan.Modules = []entitlements.Module{"reports"}
	err := entitlements.ValidatePlan(plan)
	if !errors.Is(err, entitlements.ErrInvalidPlan) || !errors.Is(err, entitlements.ErrUnknownModule) {
		t.Fatalf("unknown module error = %v, want ErrInvalidPlan and ErrUnknownModule", err)
	}

	plan.Modules = []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleInventory}
	if err := entitlements.ValidatePlan(plan); !errors.Is(err, entitlements.ErrInvalidPlan) {
		t.Fatalf("duplicate module error = %v, want ErrInvalidPlan", err)
	}
}

func TestValidatePlanRejectsNegativeLimits(t *testing.T) {
	cases := map[string]entitlements.Limits{
		"seats":    {Seats: int64Ptr(-1)},
		"items":    {ActiveItems: int64Ptr(-1)},
		"expenses": {ExpensesPerMonth: int64Ptr(-1)},
		"storage":  {StorageBytes: int64Ptr(-1)},
	}
	for name, limits := range cases {
		plan := validPlan()
		plan.Limits = limits
		if err := entitlements.ValidatePlan(plan); !errors.Is(err, entitlements.ErrInvalidPlan) {
			t.Fatalf("negative %s error = %v, want ErrInvalidPlan", name, err)
		}
	}
}

func TestValidSubscriptionStatus(t *testing.T) {
	for _, status := range []string{"active", "trial", "suspended"} {
		if !entitlements.ValidSubscriptionStatus(status) {
			t.Fatalf("%q is not a valid status", status)
		}
	}
	for _, status := range []string{"", "cancelled", "Active"} {
		if entitlements.ValidSubscriptionStatus(status) {
			t.Fatalf("%q is a valid status", status)
		}
	}
}

func TestParsePlanKeyTrimsAndRejectsMalformedKeys(t *testing.T) {
	key, err := entitlements.ParsePlanKey("  pilot ")
	if err != nil || key != "pilot" {
		t.Fatalf("ParsePlanKey(\"  pilot \") = %q, %v; want pilot", key, err)
	}
	for _, raw := range []string{"", "Pilot", "1plan", "has space"} {
		if _, err := entitlements.ParsePlanKey(raw); !errors.Is(err, entitlements.ErrInvalidPlan) {
			t.Fatalf("ParsePlanKey(%q) error = %v, want ErrInvalidPlan", raw, err)
		}
	}
}
