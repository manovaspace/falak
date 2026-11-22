package entitlements

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// Provisioning values written to a new subscription.
const (
	provisioningActor  = "provisioning"
	provisioningReason = "auth.org.created"
)

// InsertDefaultsTx enables the given modules for one organization inside the
// caller's transaction. An existing row is never overwritten, so an operator's
// choice and any expiry survive an event replay.
func InsertDefaultsTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, modules []Module) error {
	queries := sqlcgen.New(tx)
	for _, module := range modules {
		if err := queries.InsertModuleIfAbsent(ctx, sqlcgen.InsertModuleIfAbsentParams{
			OrgID:  orgID,
			Module: string(module),
		}); err != nil {
			return err
		}
	}
	return nil
}

// InsertDefaultSubscriptionTx gives one organization the default plan and
// enables the default modules that the organization's plan allows, inside the
// caller's transaction. The default plan must exist and be active, otherwise
// the call fails and the caller rolls back. The subscription is inserted only
// when absent. The modules are then intersected with the plan the organization
// is actually subscribed to, which on a replay can be a plan an operator chose.
// It returns the modules it enabled.
func InsertDefaultSubscriptionTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, defaultPlanKey string, defaults []Module) ([]Module, error) {
	queries := sqlcgen.New(tx)
	defaultPlan, err := queries.GetPlan(ctx, defaultPlanKey)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: default plan %s", ErrPlanNotFound, defaultPlanKey)
	}
	if err != nil {
		return nil, err
	}
	if !defaultPlan.Active {
		return nil, fmt.Errorf("%w: default plan %s is inactive", ErrInvalidPlan, defaultPlanKey)
	}
	if err := queries.InsertOrgSubscriptionIfAbsent(ctx, sqlcgen.InsertOrgSubscriptionIfAbsentParams{
		OrgID:     orgID,
		PlanKey:   defaultPlanKey,
		Status:    SubscriptionActive,
		ChangedBy: provisioningActor,
		Reason:    provisioningReason,
	}); err != nil {
		return nil, err
	}
	subscription, err := queries.GetOrgSubscription(ctx, orgID)
	if err != nil {
		return nil, err
	}
	subscribed, err := queries.GetPlan(ctx, subscription.PlanKey)
	if err != nil {
		return nil, err
	}
	allowed := parseModulesCSV(subscribed.ModulesCsv)
	enable := make([]Module, 0, len(defaults))
	for _, module := range defaults {
		if planAllows(allowed, module) {
			enable = append(enable, module)
		}
	}
	if err := InsertDefaultsTx(ctx, tx, orgID, enable); err != nil {
		return nil, err
	}
	return enable, nil
}

// IsDefaultSubscription reports whether a subscription is still the row that
// provisioning wrote for a new organization. A later change, by an operator or
// by a staff tenant creation, replaces the actor and reason, so this turns false.
func IsDefaultSubscription(sub Subscription) bool {
	return sub.ChangedBy == provisioningActor && sub.Reason == provisioningReason
}
