package discrepancies

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

func (h Handler) getTolerance(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	targetType := strings.TrimSpace(c.Query("target_type"))
	if targetType != ItemTargetType && targetType != CategoryTargetType {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "target_type must be item or category")
	}
	targetID, err := uuid.Parse(strings.TrimSpace(c.Query("target_id")))
	if err != nil || targetID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "target_id must be a valid UUID")
	}
	tol, err := h.Store.GetTolerance(c.Context(), targetType, targetID)
	if errors.Is(err, ErrNotFound) {
		return c.JSON(fiber.Map{"tolerance": nil})
	}
	if err != nil {
		return discrepancyError(err)
	}
	return c.JSON(fiber.Map{"tolerance": tol})
}

func (h Handler) upsertTolerance(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	var body Tolerance
	if err := c.Bind().Body(&body); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid request body")
	}
	tol, err := h.Store.UpsertTolerance(c.Context(), body)
	if err != nil {
		return discrepancyError(err)
	}
	return c.Status(http.StatusOK).JSON(tol)
}
