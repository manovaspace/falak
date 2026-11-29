package structure

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// Handler serves the core organization structure endpoints under /api/v1/structure.
type Handler struct {
	Store Store
	Auth  identity.Authenticator
}

// RegisterRoutes mounts /structure/sites routes on api (/api/v1).
func (h Handler) RegisterRoutes(api fiber.Router) {
	sites := api.Group("/structure/sites")
	sites.Get("", h.Auth.Middleware(identity.PermStructureSitesRead), h.list)
	sites.Get("/:id", h.Auth.Middleware(identity.PermStructureSitesRead), h.get)
	sites.Post("", h.Auth.Middleware(identity.PermStructureSitesManage), h.create)
	sites.Patch("/:id", h.Auth.Middleware(identity.PermStructureSitesManage), h.rename)
	sites.Patch("/:id/active", h.Auth.Middleware(identity.PermStructureSitesManage), h.setActive)
}

func (h Handler) list(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "structure service unavailable")
	}
	includeInactive := false
	if raw := strings.TrimSpace(c.Query("include_inactive")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "include_inactive must be true or false")
		}
		includeInactive = parsed
	}
	sites, err := h.Store.ListSites(c.Context(), includeInactive)
	if err != nil {
		return structureError(err)
	}
	return c.JSON(sites)
}

func (h Handler) get(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "structure service unavailable")
	}
	id, err := pathSiteID(c)
	if err != nil {
		return err
	}
	site, err := h.Store.GetSite(c.Context(), id)
	if err != nil {
		return structureError(err)
	}
	return c.JSON(site)
}

func (h Handler) create(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "structure service unavailable")
	}
	var input CreateSiteInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid site body")
	}
	site, err := h.Store.CreateSite(c.Context(), input)
	if err != nil {
		return structureError(err)
	}
	return c.Status(fiber.StatusCreated).JSON(site)
}

func (h Handler) rename(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "structure service unavailable")
	}
	id, err := pathSiteID(c)
	if err != nil {
		return err
	}
	var input RenameSiteInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid site body")
	}
	site, err := h.Store.RenameSite(c.Context(), id, input)
	if err != nil {
		return structureError(err)
	}
	return c.JSON(site)
}

type activeInput struct {
	Active bool `json:"active"`
}

func (h Handler) setActive(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "structure service unavailable")
	}
	id, err := pathSiteID(c)
	if err != nil {
		return err
	}
	var input activeInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid active state")
	}
	if err := h.Store.SetSiteActive(c.Context(), id, input.Active); err != nil {
		return structureError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func pathSiteID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid site id")
	}
	return id, nil
}

func structureError(err error) error {
	var coded *codedError
	switch {
	case errors.As(err, &coded):
		return apierr.New(coded.status, coded.code, coded.message)
	case errors.Is(err, ErrInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, strings.TrimSpace(strings.TrimPrefix(err.Error(), ErrInvalid.Error()+": ")))
	case errors.Is(err, ErrNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.SiteNotFound, "site not found")
	case errors.Is(err, ErrConflict):
		return apierr.New(fiber.StatusConflict, apierr.Conflict, strings.TrimSpace(strings.TrimPrefix(err.Error(), ErrConflict.Error()+": ")))
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "structure operation failed")
	}
}
