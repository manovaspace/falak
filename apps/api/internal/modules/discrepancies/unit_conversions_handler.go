package discrepancies

import (
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

func (h Handler) listUnitConversions(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	var filter UnitConversionFilter
	if raw := strings.TrimSpace(c.Query("supplier_party_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "supplier_party_id must be a valid UUID")
		}
		filter.SupplierPartyID = &id
	}
	if raw := strings.TrimSpace(c.Query("item_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "item_id must be a valid UUID")
		}
		filter.ItemID = &id
	}
	items, err := h.Store.ListUnitConversions(c.Context(), filter)
	if err != nil {
		return discrepancyError(err)
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h Handler) upsertUnitConversion(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	var body UpsertUnitConversionInput
	if err := c.Bind().Body(&body); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid request body")
	}
	conv, err := h.Store.UpsertUnitConversion(c.Context(), body)
	if err != nil {
		return discrepancyError(err)
	}
	if h.OnUnitConversionChanged != nil {
		h.OnUnitConversionChanged(c.Context(), conv.SupplierPartyID, conv.ItemID, conv.SupplierUnit)
	}
	return c.Status(http.StatusOK).JSON(conv)
}

func (h Handler) deleteUnitConversion(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "id must be a valid UUID")
	}
	if err := h.Store.DeleteUnitConversion(c.Context(), id); err != nil {
		return discrepancyError(err)
	}
	return c.SendStatus(http.StatusNoContent)
}
