package entitlements

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Subscription statuses. A subscription is active, on trial or suspended; only
// the plan decides which modules an organization may enable.
const (
	SubscriptionActive    = "active"
	SubscriptionTrial     = "trial"
	SubscriptionSuspended = "suspended"
)

// SubjectSubscriptionChanged is the outbox subject for a subscription change.
// Consumers (billing later) read the org id, plan key, status and actor.
const SubjectSubscriptionChanged = "falak.subscription.changed"

var (
	// ErrPlanNotFound is returned when no plan has the requested key.
	ErrPlanNotFound = errors.New("plan not found")
	// ErrModuleNotInPlan is returned when an organization's plan does not allow
	// the module being enabled.
	ErrModuleNotInPlan = errors.New("module not in plan")
	// ErrNoSubscription is returned when an organization has no subscription, so
	// no plan allows a module for it. Provisioning assigns one.
	ErrNoSubscription = errors.New("no subscription")
	// ErrInvalidPlan is returned when a plan fails validation or is inactive.
	ErrInvalidPlan = errors.New("invalid plan")
	// ErrInvalidSubscription is returned when a subscription's status or actor
	// is not acceptable.
	ErrInvalidSubscription = errors.New("invalid subscription")
)

// planKeyPattern matches the plan key contract in migration 00039.
var planKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,39}$`)

// Limits are the per-organization caps on the billable meters. A nil field is
// unlimited. ReceiptsPerMonth applies per calendar month.
type Limits struct {
	Seats            *int64
	ActiveItems      *int64
	ReceiptsPerMonth *int64
	StorageBytes     *int64
}

// Plan is one catalog entry: the modules it allows and its meter limits.
type Plan struct {
	Key     string
	NameFa  string
	NameEn  string
	Modules []Module
	Limits  Limits
	Active  bool
}

// PlanSummary is the plan an organization is subscribed to, as the session
// response shows it.
type PlanSummary struct {
	Key    string
	NameFa string
	NameEn string
	// State is the effective subscription state at the time the summary was built.
	State SubscriptionState
}

// Subscription ties one organization to one plan.
type Subscription struct {
	OrgID     uuid.UUID
	PlanKey   string
	Status    string
	StartedAt time.Time
	EndsAt    *time.Time
	ChangedBy string
	Reason    string
	UpdatedAt time.Time
}

// ParsePlanKey trims a plan key and checks it against the catalog contract.
// Every failure wraps ErrInvalidPlan.
func ParsePlanKey(raw string) (string, error) {
	key := strings.TrimSpace(raw)
	if !planKeyPattern.MatchString(key) {
		return "", fmt.Errorf("%w: key %q must match %s", ErrInvalidPlan, key, planKeyPattern.String())
	}
	return key, nil
}

// ValidatePlan checks a plan before it is stored: the key format, both names,
// known and unique modules, and non-negative limits that fit the column type.
// Every failure wraps ErrInvalidPlan; an unknown module also wraps
// ErrUnknownModule.
func ValidatePlan(plan Plan) error {
	if !planKeyPattern.MatchString(plan.Key) {
		return fmt.Errorf("%w: key %q must match %s", ErrInvalidPlan, plan.Key, planKeyPattern.String())
	}
	if strings.TrimSpace(plan.NameFa) == "" || strings.TrimSpace(plan.NameEn) == "" {
		return fmt.Errorf("%w: name_fa and name_en are required", ErrInvalidPlan)
	}
	seen := make(map[Module]bool, len(plan.Modules))
	for _, raw := range plan.Modules {
		module, err := ParseModule(string(raw))
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidPlan, err)
		}
		if seen[module] {
			return fmt.Errorf("%w: module %q listed twice", ErrInvalidPlan, module)
		}
		seen[module] = true
	}
	limits := []struct {
		name  string
		value *int64
		max   int64
	}{
		{"limit_seats", plan.Limits.Seats, math.MaxInt64},
		{"limit_active_items", plan.Limits.ActiveItems, math.MaxInt64},
		{"limit_receipts_per_month", plan.Limits.ReceiptsPerMonth, math.MaxInt64},
		{"limit_storage_bytes", plan.Limits.StorageBytes, math.MaxInt64},
	}
	for _, limit := range limits {
		if limit.value == nil {
			continue
		}
		if *limit.value < 0 {
			return fmt.Errorf("%w: %s must not be negative", ErrInvalidPlan, limit.name)
		}
		if *limit.value > limit.max {
			return fmt.Errorf("%w: %s is larger than %d", ErrInvalidPlan, limit.name, limit.max)
		}
	}
	return nil
}

// ValidSubscriptionStatus reports whether status is one the database accepts.
func ValidSubscriptionStatus(status string) bool {
	switch status {
	case SubscriptionActive, SubscriptionTrial, SubscriptionSuspended:
		return true
	default:
		return false
	}
}

// planAllows reports whether modules contains module.
func planAllows(modules []Module, module Module) bool {
	for _, allowed := range modules {
		if allowed == module {
			return true
		}
	}
	return false
}
