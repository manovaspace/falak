package notifications

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

// Handler serves the authenticated member's in-app notification endpoints
// under /api/v1/me/notifications.
type Handler struct {
	Store Store
	Auth  identity.Authenticator
}

// RegisterRoutes mounts /me/notifications routes on api (/api/v1).
// Static paths (/unread-count, /read-all) are registered before /:id/read.
func (h Handler) RegisterRoutes(api fiber.Router) {
	auth := h.Auth.Middleware("")

	g := api.Group("/me/notifications", auth)
	g.Get("", h.list)
	g.Get("/unread-count", h.unreadCount)
	g.Post("/read-all", h.readAll)
	g.Post("/:id/read", h.markRead)
}

func (h Handler) list(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "notifications service unavailable")
	}
	pg, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	filter := ListFilter{
		Page:     pg.Page,
		PageSize: pg.PageSize,
	}
	if raw := strings.TrimSpace(c.Query("unread")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "unread must be true or false")
		}
		filter.UnreadOnly = v
	}

	res, err := h.Store.List(c.Context(), identity.Subject(c), filter)
	if err != nil {
		return notificationError(err)
	}
	return c.JSON(res)
}

func (h Handler) unreadCount(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "notifications service unavailable")
	}
	count, err := h.Store.UnreadCount(c.Context(), identity.Subject(c))
	if err != nil {
		return notificationError(err)
	}
	return c.JSON(fiber.Map{"unread_count": count})
}

func (h Handler) markRead(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "notifications service unavailable")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid notification ID")
	}
	updated, err := h.Store.MarkRead(c.Context(), identity.Subject(c), id)
	if err != nil {
		return notificationError(err)
	}
	return c.JSON(updated)
}

func (h Handler) readAll(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "notifications service unavailable")
	}
	updated, err := h.Store.MarkAllRead(c.Context(), identity.Subject(c))
	if err != nil {
		return notificationError(err)
	}
	return c.JSON(fiber.Map{"updated": updated})
}

func notificationError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.NotFound, "notification not found")
	case errors.Is(err, ErrInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "notification operation failed")
	}
}
