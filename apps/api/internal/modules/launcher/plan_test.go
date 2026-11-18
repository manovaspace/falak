package launcher_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/launcher"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
)

// fakePlans answers the plan read with the status and error the test sets, and
// remembers the usage counters the handler passed to it.
type fakePlans struct {
	status entitlements.PlanStatus
	err    error
	usages planlimits.Usages
}

func (f *fakePlans) PlanStatus(_ context.Context, _ uuid.UUID, usages planlimits.Usages) (entitlements.PlanStatus, error) {
	f.usages = usages
	return f.status, f.err
}

func int64Pointer(value int64) *int64 { return &value }

func countingUsage(value int64) planlimits.Usage {
	return func(context.Context, planlimits.Querier, uuid.UUID) (int64, error) {
		return value, nil
	}
}

func TestPlanReportsThePlanAndEveryMeter(t *testing.T) {
	plans := &fakePlans{status: entitlements.PlanStatus{
		Plan: &entitlements.PlanSummary{Key: "lite", NameFa: "سبک", NameEn: "Lite"},
		Meters: []entitlements.MeterStatus{
			{Meter: planlimits.MeterSeats, Limit: int64Pointer(5), Used: 2},
			{Meter: planlimits.MeterActiveItems, Limit: nil, Used: 40},
			{Meter: planlimits.MeterExpensesPerMonth, Limit: int64Pointer(100), Used: 0},
			{Meter: planlimits.MeterStorageBytes, Limit: nil, Used: 1024},
		},
	}}
	usages := planlimits.Usages{planlimits.MeterSeats: countingUsage(2)}
	h := newHandlerHarness(t, launcher.Handler{Plans: plans, Usages: usages})

	status, body := h.do(t, http.MethodGet, "/api/v1/plan", ownerSubject, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %v", status, body)
	}
	plan, _ := body["plan"].(map[string]any)
	if plan["key"] != "lite" || plan["name_en"] != "Lite" || plan["name_fa"] != "سبک" {
		t.Fatalf("plan = %v, want lite with its names", body["plan"])
	}
	meters, _ := body["meters"].([]any)
	if len(meters) != 4 {
		t.Fatalf("meters = %v, want four", meters)
	}
	first := meters[0].(map[string]any)
	if first["meter"] != "seats" || first["limit"] != float64(5) || first["used"] != float64(2) {
		t.Fatalf("seats meter = %v, want seats limit 5 used 2", first)
	}
	unlimited := meters[1].(map[string]any)
	if unlimited["meter"] != "active_items" || unlimited["limit"] != nil || unlimited["used"] != float64(40) {
		t.Fatalf("active_items meter = %v, want an unlimited meter (limit null) used 40", unlimited)
	}
	if len(plans.usages) != 1 {
		t.Fatalf("usages passed to the plan store = %d, want the handler's counters", len(plans.usages))
	}
}

func TestPlanIsNullWithoutASubscription(t *testing.T) {
	plans := &fakePlans{status: entitlements.PlanStatus{Meters: []entitlements.MeterStatus{
		{Meter: planlimits.MeterSeats, Limit: nil, Used: 0},
	}}}
	h := newHandlerHarness(t, launcher.Handler{Plans: plans})

	status, body := h.do(t, http.MethodGet, "/api/v1/plan", staffSubject, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if plan, present := body["plan"]; !present || plan != nil {
		t.Fatalf("plan = %v (present %t), want null", plan, present)
	}
}

// A limit lowered below the usage is still reported as the usage: the read
// never refuses, so the settings page can show the overage.
func TestPlanReadsAboveALoweredLimit(t *testing.T) {
	plans := &fakePlans{status: entitlements.PlanStatus{
		Plan:   &entitlements.PlanSummary{Key: "capped", NameFa: "محدود", NameEn: "Capped"},
		Meters: []entitlements.MeterStatus{{Meter: planlimits.MeterActiveItems, Limit: int64Pointer(3), Used: 9}},
	}}
	h := newHandlerHarness(t, launcher.Handler{Plans: plans})

	status, body := h.do(t, http.MethodGet, "/api/v1/plan", staffSubject, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200 above a lowered limit", status)
	}
	meter := body["meters"].([]any)[0].(map[string]any)
	if meter["limit"] != float64(3) || meter["used"] != float64(9) {
		t.Fatalf("meter = %v, want limit 3 used 9", meter)
	}
}

func TestPlanStoreFailureAnswers500(t *testing.T) {
	h := newHandlerHarness(t, launcher.Handler{Plans: &fakePlans{err: context.DeadlineExceeded}})
	if status, _ := h.do(t, http.MethodGet, "/api/v1/plan", staffSubject, nil); status != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", status)
	}
}

func TestPlanWithoutStoreAnswers503(t *testing.T) {
	h := newHandlerHarness(t, launcher.Handler{})
	if status, _ := h.do(t, http.MethodGet, "/api/v1/plan", staffSubject, nil); status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", status)
	}
}

func TestPlanNeedsASignedInMember(t *testing.T) {
	h := newHandlerHarness(t, launcher.Handler{Plans: &fakePlans{}})
	if status, _ := h.do(t, http.MethodGet, "/api/v1/plan", "", nil); status != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d, want 401", status)
	}
}
