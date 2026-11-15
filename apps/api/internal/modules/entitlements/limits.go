package entitlements

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var (
	// ErrInvalidLimits is returned when any limit value is negative.
	ErrInvalidLimits = errors.New("invalid limits: limit cannot be negative")
	// ErrReasonRequired is returned when a change reason is less than 3 characters.
	ErrReasonRequired = errors.New("reason required: must be at least 3 characters")
)

// LimitOverrides represents the custom per-tenant limit overrides.
type LimitOverrides struct {
	OrgID     uuid.UUID `json:"org_id"`
	Limits    Limits    `json:"limits"`
	ChangedBy string    `json:"changed_by"`
	Reason    string    `json:"reason"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Usage reflects the billable resource counts read from metering.
type Usage struct {
	Seats            int64     `json:"seats"`
	ActiveItems      int64     `json:"active_items"`
	ReceiptsPerMonth int64     `json:"receipts_per_month"`
	StorageBytes     int64     `json:"storage_bytes"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ValidateLimits verifies that any specified limit is non-negative.
func ValidateLimits(l Limits) error {
	if l.Seats != nil && *l.Seats < 0 {
		return fmt.Errorf("%w: seats", ErrInvalidLimits)
	}
	if l.ActiveItems != nil && *l.ActiveItems < 0 {
		return fmt.Errorf("%w: active_items", ErrInvalidLimits)
	}
	if l.ReceiptsPerMonth != nil && *l.ReceiptsPerMonth < 0 {
		return fmt.Errorf("%w: receipts_per_month", ErrInvalidLimits)
	}
	if l.StorageBytes != nil && *l.StorageBytes < 0 {
		return fmt.Errorf("%w: storage_bytes", ErrInvalidLimits)
	}
	return nil
}

// ValidateReason trims and ensures reason meets the 3-character floor.
func ValidateReason(reason string) (string, error) {
	trimmed := strings.TrimSpace(reason)
	if len([]rune(trimmed)) < 3 {
		return "", ErrReasonRequired
	}
	return trimmed, nil
}

// PostgresStore implements the planlimits port. It reads the plan limits; the
// usage counts come from the calling module, so this file never reads a
// product module's table.
var _ planlimits.Limits = (*PostgresStore)(nil)

// MeterStatus is one meter of the plan response: the plan's cap, nil when the
// meter is unlimited, and the organization's usage now.
type MeterStatus struct {
	Meter planlimits.Meter
	Limit *int64
	Used  int64
}

// PlanStatus is the plan an organization is subscribed to and every meter.
// Plan is nil when the organization has no subscription; every meter is then
// unlimited.
type PlanStatus struct {
	Plan   *PlanSummary
	Meters []MeterStatus
}

// AdmitTx refuses a write that would take the organization over its plan
// limit. It runs in the caller's transaction and locks the subscription row
// FOR UPDATE before it counts, so the checked writes of one organization are
// serialized and each one counts the rows the earlier ones committed. An
// organization without a subscription, or a plan that leaves the meter
// unlimited, admits the write without counting. The limit is the plan limit, or
// the staff override when one is set.
func (s *PostgresStore) AdmitTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, meter planlimits.Meter, delta int64, used planlimits.Usage) error {
	if used == nil {
		return fmt.Errorf("%w: %s", planlimits.ErrNoUsage, meter)
	}
	queries := sqlcgen.New(tx)
	subscription, err := queries.GetOrgSubscriptionForUpdate(ctx, orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	planLimits, err := planLimitsTx(ctx, queries, subscription.PlanKey)
	if err != nil {
		return err
	}
	override, err := overrideLimitsTx(ctx, queries, orgID)
	if err != nil {
		return err
	}
	limits := mergeLimits(planLimits, override)
	limit, err := limitFor(limits, meter)
	if err != nil {
		return err
	}
	if limit == nil {
		return nil
	}
	current, err := used(ctx, tx, orgID)
	if err != nil {
		return err
	}
	return planlimits.Decide(meter, limit, current, delta)
}

// Admit checks the same limit for a write that has no transaction of its own,
// such as a file upload. It does not lock the subscription, so two concurrent
// writes can both pass the limit. The usage is counted on the pool. The limit is
// the plan limit, or the staff override when one is set.
func (s *PostgresStore) Admit(ctx context.Context, orgID uuid.UUID, meter planlimits.Meter, delta int64, used planlimits.Usage) error {
	if used == nil {
		return fmt.Errorf("%w: %s", planlimits.ErrNoUsage, meter)
	}
	ctx = tenancy.WithOrg(ctx, orgID)
	limits, err := s.planLimits(ctx, orgID)
	if err != nil {
		return err
	}
	limit, err := limitFor(limits, meter)
	if err != nil {
		return err
	}
	if limit == nil {
		return nil
	}
	current, err := used(ctx, s.db, orgID)
	if err != nil {
		return err
	}
	return planlimits.Decide(meter, limit, current, delta)
}

// PlanStatus reads the plan an organization is subscribed to and the usage of
// every meter. It never refuses a write and never reads limits as a constraint:
// a plan limit lowered below the current usage still reports that usage. The
// usages come from the caller, one counter per meter. Each limit is the plan
// limit, or the staff override when one is set.
func (s *PostgresStore) PlanStatus(ctx context.Context, orgID uuid.UUID, usages planlimits.Usages) (PlanStatus, error) {
	ctx = tenancy.WithOrg(ctx, orgID)
	var status PlanStatus
	var limits Limits
	subscription, err := s.GetSubscription(ctx, orgID)
	if err != nil {
		return PlanStatus{}, err
	}
	if subscription != nil {
		plan, err := s.GetPlan(ctx, subscription.PlanKey)
		if err != nil {
			return PlanStatus{}, err
		}
		status.Plan = &PlanSummary{Key: plan.Key, NameFa: plan.NameFa, NameEn: plan.NameEn, State: EffectiveState(subscription.Status, subscription.EndsAt, time.Now())}
		overrides, found, err := s.GetLimitOverrides(ctx, orgID)
		if err != nil {
			return PlanStatus{}, err
		}
		limits = plan.Limits
		if found {
			limits = mergeLimits(plan.Limits, overrides.Limits)
		}
	}
	for _, meter := range planlimits.Meters() {
		used := usages[meter]
		if used == nil {
			return PlanStatus{}, fmt.Errorf("%w: %s", planlimits.ErrNoUsage, meter)
		}
		current, err := used(ctx, s.db, orgID)
		if err != nil {
			return PlanStatus{}, err
		}
		limit, err := limitFor(limits, meter)
		if err != nil {
			return PlanStatus{}, err
		}
		status.Meters = append(status.Meters, MeterStatus{Meter: meter, Limit: limit, Used: current})
	}
	return status, nil
}

// planLimits returns the limits of the organization's plan without a lock, or
// the staff override when one is set. An organization without a subscription has
// no plan, so every meter is unlimited.
func (s *PostgresStore) planLimits(ctx context.Context, orgID uuid.UUID) (Limits, error) {
	subscription, err := s.GetSubscription(ctx, orgID)
	if err != nil || subscription == nil {
		return Limits{}, err
	}
	plan, err := s.GetPlan(ctx, subscription.PlanKey)
	if err != nil {
		return Limits{}, err
	}
	overrides, found, err := s.GetLimitOverrides(ctx, orgID)
	if err != nil {
		return Limits{}, err
	}
	if !found {
		return plan.Limits, nil
	}
	return mergeLimits(plan.Limits, overrides.Limits), nil
}

// overrideLimitsTx reads the staff override of one organization inside the
// caller's transaction. An organization without an override has no override
// fields, so the result is empty and mergeLimits keeps every plan limit.
func overrideLimitsTx(ctx context.Context, queries *sqlcgen.Queries, orgID uuid.UUID) (Limits, error) {
	row, err := queries.GetOrgLimitOverrides(ctx, orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return Limits{}, nil
	}
	if err != nil {
		return Limits{}, fmt.Errorf("read limit overrides: %w", err)
	}
	return Limits{
		Seats:            fromNullInt64(row.LimitSeats),
		ActiveItems:      fromNullInt64(row.LimitActiveItems),
		ReceiptsPerMonth: fromNullInt64(row.LimitReceiptsPerMonth),
		StorageBytes:     fromNullInt64(row.LimitStorageBytes),
	}, nil
}

// planLimitsTx returns the limits of one plan inside the caller's transaction.
func planLimitsTx(ctx context.Context, queries *sqlcgen.Queries, planKey string) (Limits, error) {
	row, err := queries.GetPlan(ctx, planKey)
	if errors.Is(err, sql.ErrNoRows) {
		return Limits{}, fmt.Errorf("%w: %s", ErrPlanNotFound, planKey)
	}
	if err != nil {
		return Limits{}, err
	}
	return planFromRow(row.Key, row.NameFa, row.NameEn, row.ModulesCsv,
		row.LimitSeats, row.LimitActiveItems, row.LimitReceiptsPerMonth, row.LimitStorageBytes, row.Active).Limits, nil
}

// limitFor returns the cap of one meter. A nil result is unlimited. An unknown
// meter is an error, so a new meter cannot pass unchecked.
func limitFor(limits Limits, meter planlimits.Meter) (*int64, error) {
	switch meter {
	case planlimits.MeterSeats:
		return limits.Seats, nil
	case planlimits.MeterActiveItems:
		return limits.ActiveItems, nil
	case planlimits.MeterReceiptsPerMonth:
		return limits.ReceiptsPerMonth, nil
	case planlimits.MeterStorageBytes:
		return limits.StorageBytes, nil
	default:
		return nil, fmt.Errorf("entitlements: unknown plan meter %q", meter)
	}
}
