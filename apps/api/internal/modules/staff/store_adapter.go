package staff

import (
	"context"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
)

// StoreAdapter adapts provisioning.Store and entitlements.PostgresStore into staff.Store.
type StoreAdapter struct {
	Provisioning *provisioning.Store
	Entitlements *entitlements.PostgresStore
}

var _ Store = (*StoreAdapter)(nil)

func (a *StoreAdapter) GetOrg(ctx context.Context, orgID uuid.UUID) (provisioning.OrgRecord, error) {
	return a.Provisioning.GetOrg(ctx, orgID)
}

func (a *StoreAdapter) ListOrgs(ctx context.Context, search string, limit, offset int) ([]provisioning.OrgRecord, int64, error) {
	return a.Provisioning.ListOrgs(ctx, search, limit, offset)
}

func (a *StoreAdapter) GetSubscription(ctx context.Context, orgID uuid.UUID) (*entitlements.Subscription, error) {
	return a.Entitlements.GetSubscription(ctx, orgID)
}

func (a *StoreAdapter) SetSubscription(ctx context.Context, orgID uuid.UUID, planKey, status, actor, reason string) (entitlements.Subscription, error) {
	return a.Entitlements.SetSubscription(ctx, orgID, planKey, status, actor, reason)
}

func (a *StoreAdapter) ListPlans(ctx context.Context) ([]entitlements.Plan, error) {
	return a.Entitlements.ListPlans(ctx)
}

func (a *StoreAdapter) GetPlan(ctx context.Context, key string) (entitlements.Plan, error) {
	return a.Entitlements.GetPlan(ctx, key)
}

func (a *StoreAdapter) EffectiveLimits(ctx context.Context, orgID uuid.UUID) (entitlements.Limits, error) {
	return a.Entitlements.EffectiveLimits(ctx, orgID)
}

func (a *StoreAdapter) GetLimitOverrides(ctx context.Context, orgID uuid.UUID) (entitlements.LimitOverrides, bool, error) {
	return a.Entitlements.GetLimitOverrides(ctx, orgID)
}

func (a *StoreAdapter) SetLimitOverrides(ctx context.Context, orgID uuid.UUID, limits entitlements.Limits, actor, reason string) (entitlements.LimitOverrides, error) {
	return a.Entitlements.SetLimitOverrides(ctx, orgID, limits, actor, reason)
}

func (a *StoreAdapter) Usage(ctx context.Context, orgID uuid.UUID) (entitlements.Usage, error) {
	return a.Entitlements.Usage(ctx, orgID)
}

func (a *StoreAdapter) ModuleStatuses(ctx context.Context, orgID uuid.UUID) ([]entitlements.ModuleStatus, error) {
	return a.Entitlements.ModuleStatuses(ctx, orgID)
}

func (a *StoreAdapter) Enable(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor string) error {
	return a.Entitlements.Enable(ctx, orgID, module, actor)
}

func (a *StoreAdapter) Disable(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor string) error {
	return a.Entitlements.Disable(ctx, orgID, module, actor)
}

func (a *StoreAdapter) ListModuleRequests(ctx context.Context) ([]entitlements.ModuleRequest, error) {
	return a.Entitlements.ListModuleRequests(ctx)
}

func (a *StoreAdapter) ResolveModuleRequest(ctx context.Context, orgID uuid.UUID, requestID uuid.UUID, approved bool, actor, note string) (entitlements.ModuleRequest, error) {
	return a.Entitlements.ResolveModuleRequest(ctx, orgID, requestID, approved, actor, note)
}
