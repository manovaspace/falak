package launcher

import (
	"context"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ModuleStore is the storage the module launcher routes use. The entitlements
// PostgresStore implements it.
type ModuleStore interface {
	ModuleStatuses(ctx context.Context, orgID uuid.UUID) ([]entitlements.ModuleStatus, error)
	Enable(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor string) error
	Disable(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor string) error
	CreateModuleRequest(ctx context.Context, orgID uuid.UUID, module entitlements.Module, requestedBy, note string) (entitlements.ModuleRequest, error)
	CancelModuleRequest(ctx context.Context, orgID uuid.UUID, module entitlements.Module, requestID uuid.UUID, actor string) (entitlements.ModuleRequest, error)
}

var _ ModuleStore = (*entitlements.PostgresStore)(nil)

// PlanStore reads the organization's plan and its meters for the plan route.
// The entitlements PostgresStore implements it.
type PlanStore interface {
	PlanStatus(ctx context.Context, orgID uuid.UUID, usages planlimits.Usages) (entitlements.PlanStatus, error)
}

var _ PlanStore = (*entitlements.PostgresStore)(nil)

// Handler serves the tenant module launcher and the plan route. Every route
// requires a signed-in member of the active organization; the switch and
// request routes also require settings.modules.manage.
type Handler struct {
	Store ModuleStore
	// Plans reads the plan. Usages holds the counter of each meter the plan
	// route reports.
	Plans  PlanStore
	Usages planlimits.Usages
	Auth   identity.Authenticator
}

// RegisterRoutes mounts the module routes on the versioned API group. The
// module guard is not applied here: the launcher must answer even when every
// module is off.
func (h Handler) RegisterRoutes(api fiber.Router) {
	api.Get("/plan", h.Auth.Middleware(""), h.plan)
	api.Get("/modules", h.Auth.Middleware(""), h.list)
	api.Post("/modules/:key/enable", h.Auth.Middleware(identity.PermSettingsModulesManage), h.setEnabled(true))
	api.Post("/modules/:key/disable", h.Auth.Middleware(identity.PermSettingsModulesManage), h.setEnabled(false))
	api.Post("/modules/:key/requests", h.Auth.Middleware(identity.PermSettingsModulesManage), h.requestModule)
	api.Delete("/modules/:key/requests/:id", h.Auth.Middleware(identity.PermSettingsModulesManage), h.cancelRequest)
}

// moduleItem is one launcher entry. request is the open request, or null.
type moduleItem struct {
	Key           string          `json:"key"`
	NameFA        string          `json:"name_fa"`
	NameEN        string          `json:"name_en"`
	DescriptionFA string          `json:"description_fa"`
	DescriptionEN string          `json:"description_en"`
	Icon          string          `json:"icon"`
	State         string          `json:"state"`
	Request       *openRequestDTO `json:"request"`
}

type openRequestDTO struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

// planDTO is the plan the organization is subscribed to.
type planDTO struct {
	Key    string `json:"key"`
	NameFA string `json:"name_fa"`
	NameEN string `json:"name_en"`
	State  string `json:"state"`
}

// meterDTO is one meter. limit is null when the plan leaves the meter unlimited.
type meterDTO struct {
	Meter string `json:"meter"`
	Limit *int64 `json:"limit"`
	Used  int64  `json:"used"`
}

// planResponse is the plan route body. plan is null when the organization has
// no subscription.
type planResponse struct {
	Plan   *planDTO   `json:"plan"`
	Meters []meterDTO `json:"meters"`
}

// moduleRequestDTO is the request the POST route returns.
type moduleRequestDTO struct {
	ID        string    `json:"id"`
	Module    string    `json:"module"`
	Status    string    `json:"status"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

func itemFor(status entitlements.ModuleStatus) moduleItem {
	item := moduleItem{
		Key:           string(status.Key),
		NameFA:        status.NameFA,
		NameEN:        status.NameEN,
		DescriptionFA: status.DescriptionFA,
		DescriptionEN: status.DescriptionEN,
		Icon:          status.Icon,
		State:         status.State,
	}
	if status.Request != nil {
		item.Request = &openRequestDTO{ID: status.Request.ID.String(), CreatedAt: status.Request.CreatedAt}
	}
	return item
}

// plan reports the organization's plan and the usage of every meter. It never
// refuses anything: a limit lowered below the current usage still reports it.
func (h Handler) plan(c fiber.Ctx) error {
	if h.Plans == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "plan is unavailable")
	}
	orgID := tenancy.MustOrg(c.Context())
	status, err := h.Plans.PlanStatus(c.Context(), orgID, h.Usages)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load plan")
	}
	body := planResponse{Meters: make([]meterDTO, 0, len(status.Meters))}
	if status.Plan != nil {
		body.Plan = &planDTO{Key: status.Plan.Key, NameFA: status.Plan.NameFa, NameEN: status.Plan.NameEn, State: string(status.Plan.State)}
	}
	for _, meter := range status.Meters {
		body.Meters = append(body.Meters, meterDTO{Meter: string(meter.Meter), Limit: meter.Limit, Used: meter.Used})
	}
	return c.JSON(body)
}

func (h Handler) list(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "modules are unavailable")
	}
	orgID := tenancy.MustOrg(c.Context())
	statuses, err := h.Store.ModuleStatuses(c.Context(), orgID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load modules")
	}
	items := make([]moduleItem, 0, len(statuses))
	for _, status := range statuses {
		items = append(items, itemFor(status))
	}
	canManage, err := identity.ContextHasPermission(c.Context(), identity.PermSettingsModulesManage)
	return c.JSON(fiber.Map{
		"modules":    items,
		"can_manage": err == nil && canManage,
	})
}

// setEnabled turns one module on or off for the caller's organization and
// answers with that module's launcher entry.
func (h Handler) setEnabled(enable bool) fiber.Handler {
	return func(c fiber.Ctx) error {
		if h.Store == nil {
			return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "modules are unavailable")
		}
		module, err := entitlements.ParseModule(c.Params("key"))
		if err != nil {
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.ModuleNotFound, "module does not exist")
		}
		orgID := tenancy.MustOrg(c.Context())
		actor := identity.Subject(c)
		if enable {
			err = h.Store.Enable(c.Context(), orgID, module, actor)
		} else {
			err = h.Store.Disable(c.Context(), orgID, module, actor)
		}
		if err != nil {
			if code, message := moduleConflict(err); code != "" {
				return middleware.RespondError(c, fiber.StatusConflict, code, message)
			}
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to change module")
		}
		item, err := h.entryFor(c.Context(), orgID, module)
		if err != nil {
			return err
		}
		return c.JSON(item)
	}
}

// requestModule records an upgrade request for a module the plan does not allow.
func (h Handler) requestModule(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "modules are unavailable")
	}
	module, err := entitlements.ParseModule(c.Params("key"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.ModuleNotFound, "module does not exist")
	}
	var body struct {
		Note string `json:"note"`
	}
	if len(c.Body()) > 0 {
		if err := c.Bind().Body(&body); err != nil {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidModuleRequest, "module request is invalid")
		}
	}
	orgID := tenancy.MustOrg(c.Context())
	request, err := h.Store.CreateModuleRequest(c.Context(), orgID, module, identity.Subject(c), body.Note)
	if err != nil {
		if errors.Is(err, entitlements.ErrRequestNoteTooLong) {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.NoteTooLong, "note is too long")
		}
		if errors.Is(err, entitlements.ErrInvalidRequest) {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidModuleRequest, "module request is invalid")
		}
		if code, message := moduleConflict(err); code != "" {
			return middleware.RespondError(c, fiber.StatusConflict, code, message)
		}
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to record module request")
	}
	return c.Status(fiber.StatusCreated).JSON(moduleRequestDTO{
		ID:        request.ID.String(),
		Module:    string(request.Module),
		Status:    request.Status,
		Note:      request.Note,
		CreatedAt: request.CreatedAt,
	})
}

// cancelRequest cancels the caller organization's open request for a module.
func (h Handler) cancelRequest(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "modules are unavailable")
	}
	module, err := entitlements.ParseModule(c.Params("key"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.ModuleNotFound, "module does not exist")
	}
	requestID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RequestNotFound, "module request not found")
	}
	orgID := tenancy.MustOrg(c.Context())
	if _, err := h.Store.CancelModuleRequest(c.Context(), orgID, module, requestID, identity.Subject(c)); err != nil {
		if errors.Is(err, entitlements.ErrRequestNotFound) {
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.RequestNotFound, "module request not found")
		}
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to cancel module request")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// entryFor reads the launcher entry of one module after a change.
func (h Handler) entryFor(ctx context.Context, orgID uuid.UUID, module entitlements.Module) (moduleItem, error) {
	statuses, err := h.Store.ModuleStatuses(ctx, orgID)
	if err != nil {
		return moduleItem{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load modules")
	}
	for _, status := range statuses {
		if status.Key == module {
			return itemFor(status), nil
		}
	}
	return moduleItem{}, apierr.New(fiber.StatusNotFound, apierr.ModuleNotFound, "module_not_found")
}

// moduleConflict maps a domain refusal to its 409 code and message, or an empty
// code when the error is not a conflict.
func moduleConflict(err error) (apierr.Code, string) {
	switch {
	case errors.Is(err, entitlements.ErrModuleNotInPlan):
		return apierr.ModuleNotInPlan, "module is not included in the current plan"
	case errors.Is(err, entitlements.ErrNoSubscription):
		return apierr.NoSubscription, "organization has no subscription"
	case errors.Is(err, entitlements.ErrModuleInPlan):
		return apierr.ModuleInPlan, "module is already included in the current plan"
	case errors.Is(err, entitlements.ErrRequestExists):
		return apierr.RequestExists, "an open request for this module already exists"
	default:
		return "", ""
	}
}
