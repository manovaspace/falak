package tenantdata

import (
	"context"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Operations defines the backend operations required by the HTTP handlers.
type Operations interface {
	IsProduction() bool
	Reset(ctx context.Context, orgID uuid.UUID, actor, reason string) (Result, error)
	Seed(ctx context.Context, orgID uuid.UUID, opts SeedOptions, actor, reason string) (Result, error)
	ResetAndSeed(ctx context.Context, orgID uuid.UUID, opts SeedOptions, actor, reason string) (Result, error)
}

// StepUpVerifier validates an optional Orbit Auth step-up token (X-Step-Up-Token).
type StepUpVerifier interface {
	VerifyStepUp(token string, expectedSubject string) error
}

// Handler exposes tenant-data reset/seed endpoints for non-prod tenant owners
// (/api/v1/tenant-data) and staff console operators (/api/v1/staff/tenants/:orgID/data).
type Handler struct {
	Ops    Operations
	Auth   identity.Authenticator
	StepUp StepUpVerifier
	Env    func() string
}

type resetRequest struct {
	Confirm string `json:"confirm"`
	Reason  string `json:"reason"`
}

type seedRequest struct {
	SeedOptions
	Confirm string `json:"confirm"`
	Reason  string `json:"reason"`
}

func (h Handler) envName() string {
	if h.Env != nil {
		return strings.ToLower(strings.TrimSpace(h.Env()))
	}
	if svc, ok := h.Ops.(*Service); ok {
		return svc.environment()
	}
	return ""
}

// RegisterTenantRoutes mounts /tenant-data routes on api (/api/v1).
// All mutating routes are blocked in production.
func (h Handler) RegisterTenantRoutes(api fiber.Router) {
	group := api.Group("/tenant-data")
	group.Get("/status", h.Auth.Middleware(identity.PermTenantDataManage), h.tenantStatus)
	group.Post("/reset", h.Auth.Middleware(identity.PermTenantDataManage), h.tenantReset)
	group.Post("/seed", h.Auth.Middleware(identity.PermTenantDataManage), h.tenantSeed)
	group.Post("/reset-and-seed", h.Auth.Middleware(identity.PermTenantDataManage), h.tenantResetAndSeed)
}

// RegisterStaffRoutes mounts /tenants/:orgID/data routes on the staff router.
func (h Handler) RegisterStaffRoutes(staffRouter fiber.Router) {
	group := staffRouter.Group("/tenants/:orgID/data")
	group.Get("/status", h.staffStatus)
	group.Post("/reset", h.staffReset)
	group.Post("/seed", h.staffSeed)
	group.Post("/reset-and-seed", h.staffResetAndSeed)
}

func (h Handler) tenantStatus(c fiber.Ctx) error {
	isProd := h.Ops != nil && h.Ops.IsProduction()
	return c.JSON(fiber.Map{
		"environment":    h.envName(),
		"allowed_in_env": !isProd,
		"profiles":       []string{"restaurant", "generic"},
	})
}

func (h Handler) guardNonProdTenant(c fiber.Ctx) (uuid.UUID, string, error) {
	if h.Ops == nil {
		return uuid.Nil, "", middleware.RespondError(c, http.StatusServiceUnavailable, apierr.ServiceUnavailable, "tenant data service unavailable")
	}
	if h.Ops.IsProduction() {
		return uuid.Nil, "", middleware.RespondError(c, http.StatusForbidden, apierr.Forbidden, "tenant data reset and seeding are disabled in production")
	}
	orgID, ok := tenancy.OrgFrom(c.Context())
	if !ok {
		return uuid.Nil, "", middleware.RespondError(c, http.StatusForbidden, apierr.Forbidden, "organization context required")
	}
	actor := identity.Subject(c)
	return orgID, actor, nil
}

func (h Handler) tenantReset(c fiber.Ctx) error {
	orgID, actor, err := h.guardNonProdTenant(c)
	if err != nil {
		return err
	}
	var req resetRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidBody, "invalid request body")
	}
	if strings.TrimSpace(req.Confirm) != "RESET" {
		return middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidRequest, "confirm must equal RESET")
	}
	res, err := h.Ops.Reset(c.Context(), orgID, actor, strings.TrimSpace(req.Reason))
	if err != nil {
		return middleware.RespondError(c, http.StatusInternalServerError, apierr.InternalError, err.Error())
	}
	return c.JSON(res)
}

func (h Handler) tenantSeed(c fiber.Ctx) error {
	orgID, actor, err := h.guardNonProdTenant(c)
	if err != nil {
		return err
	}
	var req seedRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidBody, "invalid request body")
	}
	res, err := h.Ops.Seed(c.Context(), orgID, req.SeedOptions, actor, strings.TrimSpace(req.Reason))
	if err != nil {
		return middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidRequest, err.Error())
	}
	return c.JSON(res)
}

func (h Handler) tenantResetAndSeed(c fiber.Ctx) error {
	orgID, actor, err := h.guardNonProdTenant(c)
	if err != nil {
		return err
	}
	var req seedRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidBody, "invalid request body")
	}
	if strings.TrimSpace(req.Confirm) != "RESET" {
		return middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidRequest, "confirm must equal RESET")
	}
	res, err := h.Ops.ResetAndSeed(c.Context(), orgID, req.SeedOptions, actor, strings.TrimSpace(req.Reason))
	if err != nil {
		return middleware.RespondError(c, http.StatusInternalServerError, apierr.InternalError, err.Error())
	}
	return c.JSON(res)
}

func (h Handler) staffStatus(c fiber.Ctx) error {
	isProd := h.Ops != nil && h.Ops.IsProduction()
	return c.JSON(fiber.Map{
		"environment":      h.envName(),
		"requires_step_up": isProd,
		"has_mfa":          staff.StaffMFAFrom(c.Context()),
		"profiles":         []string{"restaurant", "generic"},
	})
}

func (h Handler) guardStaffAction(c fiber.Ctx, confirm, reason string, requireConfirm bool) (uuid.UUID, string, error) {
	if h.Ops == nil {
		return uuid.Nil, "", middleware.RespondError(c, http.StatusServiceUnavailable, apierr.ServiceUnavailable, "tenant data service unavailable")
	}
	orgID, err := uuid.Parse(c.Params("orgID"))
	if err != nil {
		return uuid.Nil, "", middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidID, "invalid organization id")
	}
	actor, _ := staff.StaffSubjectFrom(c.Context())
	if requireConfirm && strings.TrimSpace(confirm) != "RESET" {
		return uuid.Nil, "", middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidRequest, "confirm must equal RESET")
	}
	if h.Ops.IsProduction() {
		if strings.TrimSpace(reason) == "" {
			return uuid.Nil, "", middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidRequest, "reason is required in production")
		}
		if !staff.StaffMFAFrom(c.Context()) {
			stepUpTok := strings.TrimSpace(c.Get("X-Step-Up-Token"))
			if stepUpTok == "" || h.StepUp == nil || h.StepUp.VerifyStepUp(stepUpTok, actor) != nil {
				return uuid.Nil, "", middleware.RespondError(c, http.StatusForbidden, apierr.Forbidden, "MFA or step-up verification is required in production")
			}
		}
	}
	return orgID, actor, nil
}

func (h Handler) staffReset(c fiber.Ctx) error {
	var req resetRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidBody, "invalid request body")
	}
	orgID, actor, err := h.guardStaffAction(c, req.Confirm, req.Reason, true)
	if err != nil {
		return err
	}
	res, err := h.Ops.Reset(c.Context(), orgID, actor, strings.TrimSpace(req.Reason))
	if err != nil {
		return middleware.RespondError(c, http.StatusInternalServerError, apierr.InternalError, err.Error())
	}
	return c.JSON(res)
}

func (h Handler) staffSeed(c fiber.Ctx) error {
	var req seedRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidBody, "invalid request body")
	}
	orgID, actor, err := h.guardStaffAction(c, req.Confirm, req.Reason, false)
	if err != nil {
		return err
	}
	res, err := h.Ops.Seed(c.Context(), orgID, req.SeedOptions, actor, strings.TrimSpace(req.Reason))
	if err != nil {
		return middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidRequest, err.Error())
	}
	return c.JSON(res)
}

func (h Handler) staffResetAndSeed(c fiber.Ctx) error {
	var req seedRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, http.StatusBadRequest, apierr.InvalidBody, "invalid request body")
	}
	orgID, actor, err := h.guardStaffAction(c, req.Confirm, req.Reason, true)
	if err != nil {
		return err
	}
	res, err := h.Ops.ResetAndSeed(c.Context(), orgID, req.SeedOptions, actor, strings.TrimSpace(req.Reason))
	if err != nil {
		return middleware.RespondError(c, http.StatusInternalServerError, apierr.InternalError, err.Error())
	}
	return c.JSON(res)
}
