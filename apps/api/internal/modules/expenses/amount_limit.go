package expenses

import (
	"errors"
	"math/big"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

type amountLimitExceededError struct {
	Limit      *big.Int
	Permission authorization.Permission
}

func (e *amountLimitExceededError) Error() string {
	return "amount exceeds role assignment limit"
}

func respondAmountLimit(c fiber.Ctx, err error) error {
	var exceeded *amountLimitExceededError
	if errors.As(err, &exceeded) {
		var limitOut any = exceeded.Limit.String()
		if exceeded.Limit.IsInt64() {
			limitOut = exceeded.Limit.Int64()
		}
		extra := fiber.Map{
			"reason":            "amount_limit_exceeded",
			"limit_minor_units": limitOut,
		}
		if fixableBy := identity.FixableByRoles(c, exceeded.Permission); len(fixableBy) > 0 {
			extra["fixable_by"] = fixableBy
		}
		return middleware.RespondError(c, fiber.StatusForbidden, apierr.AmountLimitExceeded, exceeded.Error(), extra)
	}
	return err
}

func siteScopesForID(siteID *string) []authorization.Scope {
	if siteID == nil || strings.TrimSpace(*siteID) == "" {
		return nil
	}
	return []authorization.Scope{identity.SiteScope(strings.TrimSpace(*siteID))}
}

func collectSiteScopes(siteID *uuid.UUID, allocs []EntryAllocation, lines []ExpenseLine) []authorization.Scope {
	seen := make(map[string]struct{})
	var scopes []authorization.Scope
	add := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		scopes = append(scopes, identity.SiteScope(id))
	}
	if siteID != nil {
		add(siteID.String())
	}
	for _, alloc := range allocs {
		add(alloc.SiteID)
	}
	for _, line := range lines {
		if line.SiteID != nil {
			add(*line.SiteID)
		}
		for _, alloc := range line.Allocations {
			add(alloc.SiteID)
		}
	}
	return scopes
}

func requireAmountLimit(c fiber.Ctx, siteID *string, perm authorization.Permission, minorUnits string) error {
	return requireAmountLimitScopes(c, siteScopesForID(siteID), perm, minorUnits)
}

func requireAmountLimitScopes(c fiber.Ctx, scopes []authorization.Scope, perm authorization.Permission, minorUnits string) error {
	if identity.CheckerFromCtx(c) == nil {
		return nil
	}
	amountBig, ok := new(big.Int).SetString(strings.TrimSpace(minorUnits), 10)
	if !ok {
		return nil
	}
	allowed, unlimited, limit, err := identity.MaxAmountLimitOn(c, perm, scopes...)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify amount limit")
	}
	if !allowed {
		return identity.ForbiddenError(c, perm, scopes...)
	}
	if unlimited || limit == nil {
		return nil
	}
	if amountBig.Cmp(limit) > 0 {
		return &amountLimitExceededError{Limit: limit, Permission: perm}
	}
	return nil
}

func requireEntryWriteAmountLimit(c fiber.Ctx, siteID *string, ownerSubject string, isCreate bool, minorUnits string) error {
	return requireEntryWriteAmountLimitScopes(c, siteScopesForID(siteID), ownerSubject, isCreate, minorUnits)
}

func requireEntryWriteAmountLimitScopes(c fiber.Ctx, scopes []authorization.Scope, ownerSubject string, isCreate bool, minorUnits string) error {
	perm := identity.PermFinanceEntriesWrite
	if isCreate || (ownerSubject != "" && ownerSubject == identity.Subject(c)) {
		// PermFinanceEntriesWrite implies PermFinanceEntriesWriteOwn, so checking
		// WriteOwn resolves the maximum limit across both Write and WriteOwn grants.
		perm = identity.PermFinanceEntriesWriteOwn
	}
	return requireAmountLimitScopes(c, scopes, perm, minorUnits)
}

func requireImmediatePaymentAmountLimit(c fiber.Ctx, siteID *string, minorUnits string) error {
	if identity.CheckerFromCtx(c) == nil {
		return nil
	}
	amountBig, ok := new(big.Int).SetString(strings.TrimSpace(minorUnits), 10)
	if !ok {
		return nil
	}
	allowed, unlimited, limit, err := identity.ContextMaxAmountLimit(c.Context(), identity.PermFinancePaymentsRecord, siteScopesForID(siteID)...)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify amount limit")
	}
	if !allowed {
		// Caller authorized immediate payment via finance.entries.write(.own),
		// which already enforced its limit on the full entry amount.
		return nil
	}
	if unlimited || limit == nil {
		return nil
	}
	if amountBig.Cmp(limit) > 0 {
		return &amountLimitExceededError{Limit: limit, Permission: identity.PermFinancePaymentsRecord}
	}
	return nil
}
