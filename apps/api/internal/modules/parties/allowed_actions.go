package parties

import (
	"context"
	"strings"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

const (
	ActionEdit                 = "edit"
	ActionLink                 = "link"
	ActionMerge                = "merge"
	ActionManagePaymentDetails = "manage_payment_details"
)

type partyActionPermissions struct {
	canWrite                bool
	canMerge                bool
	canManagePaymentDetails bool
}

func resolvePartyActionPermissions(ctx context.Context) partyActionPermissions {
	return partyActionPermissions{
		canWrite:                hasPartiesAnyScopePermission(ctx, identity.PermPartiesWrite),
		canMerge:                hasPartiesOrgPermission(ctx, identity.PermPartiesMerge),
		canManagePaymentDetails: hasPartiesOrgPermission(ctx, identity.PermPartiesPaymentDetailsManage),
	}
}

// hasPartiesAnyScopePermission mirrors MiddlewareAnyScopedAcrossSites(nil, perm).
// It fails closed: without an attached authorization context no action is advertised.
func hasPartiesAnyScopePermission(ctx context.Context, perm authorization.Permission) bool {
	if !identity.HasAuthorization(ctx) {
		return false
	}
	if allowed, err := identity.ContextHasPermission(ctx, perm); err == nil && allowed {
		return true
	}
	all, values, err := identity.AllowedSites(ctx, perm)
	if err != nil {
		return false
	}
	return all || len(values) > 0
}

// hasPartiesOrgPermission fails closed: without an attached authorization
// context no action is advertised.
func hasPartiesOrgPermission(ctx context.Context, perm authorization.Permission) bool {
	allowed, err := identity.ContextHasPermission(ctx, perm)
	return err == nil && allowed
}

func computePartyAllowedActionsWithPerms(perms partyActionPermissions, party Party) []string {
	actions := []string{}
	if perms.canWrite {
		actions = append(actions, ActionEdit)
		if party.UserSubject == nil || strings.TrimSpace(*party.UserSubject) == "" {
			actions = append(actions, ActionLink)
		}
	}
	if perms.canMerge {
		actions = append(actions, ActionMerge)
	}
	if perms.canManagePaymentDetails {
		actions = append(actions, ActionManagePaymentDetails)
	}
	return actions
}

// ComputePartyAllowedActions returns the server-computed permitted actions for one party.
func (h Handler) ComputePartyAllowedActions(ctx context.Context, party Party) []string {
	return computePartyAllowedActionsWithPerms(resolvePartyActionPermissions(ctx), party)
}

func (h Handler) populatePartyAllowedActions(ctx context.Context, party Party) Party {
	party.AllowedActions = computePartyAllowedActionsWithPerms(resolvePartyActionPermissions(ctx), party)
	return party
}

func (h Handler) populatePartiesAllowedActions(ctx context.Context, items []Party) []Party {
	if len(items) == 0 {
		return items
	}
	perms := resolvePartyActionPermissions(ctx)
	for i := range items {
		items[i].AllowedActions = computePartyAllowedActionsWithPerms(perms, items[i])
	}
	return items
}
