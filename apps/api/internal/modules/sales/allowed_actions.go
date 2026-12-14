package sales

import (
	"context"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

const (
	ActionEdit     = "edit"
	ActionFinalize = "finalize"
	ActionReopen   = "reopen"
)

// hasDayCloseSitePermission fails closed: without an authorization context no
// action is advertised.
func hasDayCloseSitePermission(ctx context.Context, siteID uuid.UUID, perm authorization.Permission) bool {
	if !identity.HasAuthorization(ctx) {
		return false
	}
	allowed, err := identity.ContextHasPermission(ctx, perm, identity.SiteScope(siteID.String()))
	return err == nil && allowed
}

func computeDayCloseAllowedActions(ctx context.Context, dc DayClose) []string {
	actions := []string{}
	switch dc.Status {
	case DayCloseStatusOpen:
		if hasDayCloseSitePermission(ctx, dc.SiteID, identity.PermSalesDayCloseWrite) {
			actions = append(actions, ActionEdit)
		}
		if hasDayCloseSitePermission(ctx, dc.SiteID, identity.PermSalesDayCloseFinalize) {
			actions = append(actions, ActionFinalize)
		}
	case DayCloseStatusClosed:
		if hasDayCloseSitePermission(ctx, dc.SiteID, identity.PermSalesDayCloseReopen) {
			actions = append(actions, ActionReopen)
		}
	}
	return actions
}

func populateDayCloseAllowedActions(ctx context.Context, dc *DayClose) {
	if dc == nil {
		return
	}
	dc.AllowedActions = computeDayCloseAllowedActions(ctx, *dc)
}

func populateDayClosesAllowedActions(ctx context.Context, items []DayClose) {
	for i := range items {
		items[i].AllowedActions = computeDayCloseAllowedActions(ctx, items[i])
	}
}
