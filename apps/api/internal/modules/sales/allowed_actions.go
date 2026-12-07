package sales

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

const (
	ActionEdit     = "edit"
	ActionFinalize = "finalize"
	ActionReopen   = "reopen"
)

// hasDayCloseSitePermission fails closed: without a permission checker on the
// request no action is advertised.
func hasDayCloseSitePermission(c fiber.Ctx, siteID uuid.UUID, perm authorization.Permission) bool {
	if identity.CheckerFromCtx(c) == nil {
		return false
	}
	return identity.HasPermissionOn(c, perm, identity.SiteScope(siteID.String()))
}

func computeDayCloseAllowedActions(c fiber.Ctx, dc DayClose) []string {
	actions := []string{}
	switch dc.Status {
	case DayCloseStatusOpen:
		if hasDayCloseSitePermission(c, dc.SiteID, identity.PermSalesDayCloseWrite) {
			actions = append(actions, ActionEdit)
		}
		if hasDayCloseSitePermission(c, dc.SiteID, identity.PermSalesDayCloseFinalize) {
			actions = append(actions, ActionFinalize)
		}
	case DayCloseStatusClosed:
		if hasDayCloseSitePermission(c, dc.SiteID, identity.PermSalesDayCloseReopen) {
			actions = append(actions, ActionReopen)
		}
	}
	return actions
}

func populateDayCloseAllowedActions(c fiber.Ctx, dc *DayClose) {
	if dc == nil {
		return
	}
	dc.AllowedActions = computeDayCloseAllowedActions(c, *dc)
}

func populateDayClosesAllowedActions(c fiber.Ctx, items []DayClose) {
	for i := range items {
		items[i].AllowedActions = computeDayCloseAllowedActions(c, items[i])
	}
}
