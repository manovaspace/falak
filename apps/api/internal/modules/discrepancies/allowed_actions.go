package discrepancies

import (
	"context"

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

// canResolveDiscrepancy fails closed: without an authorization context no
// action is advertised.
func canResolveDiscrepancy(ctx context.Context, siteID *uuid.UUID) bool {
	if !identity.HasAuthorization(ctx) {
		return false
	}
	if siteID != nil && *siteID != uuid.Nil {
		allowed, err := identity.ContextHasPermission(ctx, identity.PermDiscrepanciesResolve, identity.SiteScope(siteID.String()))
		return err == nil && allowed
	}
	allowed, err := identity.ContextHasPermission(ctx, identity.PermDiscrepanciesResolve)
	return err == nil && allowed
}

func computeAllowedActions(ctx context.Context, d Discrepancy) []string {
	actions := []string{}
	if d.Status != StatusOpen {
		return actions
	}
	if canResolveDiscrepancy(ctx, d.SiteID) {
		actions = append(actions, ActionResolve, ActionDismiss, ActionReassign, ActionReschedule)
	}
	return actions
}

func populateAllowedActions(ctx context.Context, d *Discrepancy) {
	if d == nil {
		return
	}
	d.AllowedActions = computeAllowedActions(ctx, *d)
}

func populateManyAllowedActions(ctx context.Context, items []Discrepancy) {
	for i := range items {
		items[i].AllowedActions = computeAllowedActions(ctx, items[i])
	}
}
