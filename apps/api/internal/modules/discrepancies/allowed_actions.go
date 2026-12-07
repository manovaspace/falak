package discrepancies

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
)

// Discrepancy action names returned in allowed_actions.
const (
	ActionResolve    = "resolve"
	ActionDismiss    = "dismiss"
	ActionReassign   = "reassign"
	ActionReschedule = "reschedule"
)

// canResolveDiscrepancy fails closed: without a permission checker on the
// request no action is advertised.
func canResolveDiscrepancy(c fiber.Ctx, siteID *uuid.UUID) bool {
	if identity.CheckerFromCtx(c) == nil {
		return false
	}
	if siteID != nil && *siteID != uuid.Nil {
		return identity.HasPermissionOn(c, identity.PermDiscrepanciesResolve, identity.SiteScope(siteID.String()))
	}
	return identity.HasPermission(c, identity.PermDiscrepanciesResolve)
}

func computeAllowedActions(c fiber.Ctx, d Discrepancy) []string {
	actions := []string{}
	if d.Status != StatusOpen {
		return actions
	}
	if canResolveDiscrepancy(c, d.SiteID) {
		actions = append(actions, ActionResolve, ActionDismiss, ActionReassign, ActionReschedule)
	}
	return actions
}

func populateAllowedActions(c fiber.Ctx, d *Discrepancy) {
	if d == nil {
		return
	}
	d.AllowedActions = computeAllowedActions(c, *d)
}

func populateManyAllowedActions(c fiber.Ctx, items []Discrepancy) {
	for i := range items {
		items[i].AllowedActions = computeAllowedActions(c, items[i])
	}
}
