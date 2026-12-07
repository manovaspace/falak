package identity

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// amountLimitRowsReader and amountLimitWriter are the optional store
// capabilities behind the organization default routes. A store without them
// (test fakes) reports the code defaults and rejects writes.
type amountLimitRowsReader interface {
	AmountLimitRows(ctx context.Context) ([]AmountLimitRow, error)
}

type amountLimitWriter interface {
	SetAmountLimitDefault(ctx context.Context, roleKey string, value *int64, actor string) error
}

// amountLimitBody is the PUT body of one organization default. The field must
// be present: a JSON null is "no limit" for the organization.
type amountLimitBody struct {
	MaxAmountMinorUnits json.RawMessage `json:"max_amount_minor_units"`
	Reason              string          `json:"reason"`
}

// effectiveLimitFor resolves the limit a grant of roleKey applies, using the
// organization defaults of the caller's organization. A database error is a 500.
func (r Repository) effectiveLimitFor(c fiber.Ctx, roleKey, source string, explicit *int64) (*int64, error) {
	defaults, err := loadAmountLimitDefaults(c.Context(), r.Store, PrincipalFromCtx(c).OrgID)
	if err != nil {
		return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "Cannot load amount limits.")
	}
	return resolveEffectiveMaxAmount(roleKey, source, explicit, defaults), nil
}

// sourceOrExplicit returns the stored source, treating an empty one as explicit.
func sourceOrExplicit(source string) string {
	if source == "" {
		return MaxAmountSourceExplicit
	}
	return source
}

// ListAmountLimits returns the organization default of each role that has an
// amount limit. Changing a default needs iam.assignments.manage org-wide.
func (r Repository) ListAmountLimits(c fiber.Ctx) error {
	if reader, ok := r.Store.(amountLimitRowsReader); ok {
		rows, err := reader.AmountLimitRows(c.Context())
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "Cannot load amount limits.")
		}
		return c.JSON(fiber.Map{"items": rows})
	}
	return c.JSON(fiber.Map{"items": amountLimitRowsFor(roleLimitDefaults{})})
}

// UpdateAmountLimit sets the organization default of one role. The body's
// max_amount_minor_units is a non-negative integer, or null for no limit. The
// caller must be able to grant the role with that limit org-wide, so a default
// cannot exceed the caller's own limit. The change is audited in the same
// transaction. Assignments that inherit the default follow it on their next check.
func (r Repository) UpdateAmountLimit(c fiber.Ctx) error {
	roleKey := strings.TrimSpace(c.Params("role"))
	if roleKey == "" || len(roleKey) > 64 {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	var body amountLimitBody
	if err := c.Bind().Body(&body); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAssignment, "The amount limit body is invalid.")
	}
	set, value, err := parseOneMaxAmount(body.MaxAmountMinorUnits)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if !set {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAssignment, "max_amount_minor_units is required")
	}
	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	if _, found := findRoleDefinition(roles, roleKey); !found {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	if !hasAmountLimitConcept(roleKey) {
		return middleware.RespondFailure(c, errMaxAmountRoleHasNoLimit)
	}
	if err := r.requireCanGrantWithLimits(c, roles, roleKey, "", "", nil, value); err != nil {
		return middleware.RespondFailure(c, err)
	}
	reason, err := normalizeAuditReason(body.Reason, roleRequiresAuditReason(roles, roleKey))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	writer, ok := r.Store.(amountLimitWriter)
	if !ok {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "Cannot update the amount limit.")
	}
	if err := writer.SetAmountLimitDefault(withAuditReason(c.Context(), reason), roleKey, value, Subject(c)); err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
		}
		if errors.Is(err, ErrAmountLimitNotSupported) {
			return middleware.RespondFailure(c, errMaxAmountRoleHasNoLimit)
		}
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "Cannot update the amount limit.")
	}
	return c.JSON(AmountLimitRow{Role: roleKey, MaxAmountMinorUnits: value, Stored: true})
}
