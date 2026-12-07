package parties

import (
	"strings"

	"github.com/gofiber/fiber/v3"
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

func resolvePartyActionPermissions(c fiber.Ctx) partyActionPermissions {
	return partyActionPermissions{
		canWrite:                hasPartiesAnyScopePermission(c, identity.PermPartiesWrite),
		canMerge:                hasPartiesOrgPermission(c, identity.PermPartiesMerge),
		canManagePaymentDetails: hasPartiesOrgPermission(c, identity.PermPartiesPaymentDetailsManage),
	}
}

// hasPartiesAnyScopePermission mirrors MiddlewareAnyScopedAcrossSites(nil, perm).
// It fails closed: without a permission checker no action is advertised.
func hasPartiesAnyScopePermission(c fiber.Ctx, perm authorization.Permission) bool {
	if identity.CheckerFromCtx(c) == nil {
		return false
	}
	if identity.HasPermission(c, perm) {
		return true
	}
	all, values, err := identity.AllowedSites(c.Context(), perm)
	if err != nil {
		return false
	}
	return all || len(values) > 0
}

// hasPartiesOrgPermission fails closed: without a permission checker no action
// is advertised.
func hasPartiesOrgPermission(c fiber.Ctx, perm authorization.Permission) bool {
	if identity.CheckerFromCtx(c) == nil {
		return false
	}
	return identity.HasPermission(c, perm)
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
func (h Handler) ComputePartyAllowedActions(c fiber.Ctx, party Party) []string {
	return computePartyAllowedActionsWithPerms(resolvePartyActionPermissions(c), party)
}

func (h Handler) populatePartyAllowedActions(c fiber.Ctx, party Party) Party {
	party.AllowedActions = computePartyAllowedActionsWithPerms(resolvePartyActionPermissions(c), party)
	return party
}

func (h Handler) populatePartiesAllowedActions(c fiber.Ctx, items []Party) []Party {
	if len(items) == 0 {
		return items
	}
	perms := resolvePartyActionPermissions(c)
	for i := range items {
		items[i].AllowedActions = computePartyAllowedActionsWithPerms(perms, items[i])
	}
	return items
}
