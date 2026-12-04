package inventory

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

const (
	supplierPickerDefaultLimit = 20
	supplierPickerMaxLimit     = 50
)

// GetSupplierOptions is GET /api/v1/inventory/suppliers?q=&limit=. It is the
// supplier picker of a receive: names and ids of active suppliers only. A caller
// who can receive gets no identifier, payment detail or contact field.
func (h *Handler) GetSupplierOptions(c fiber.Ctx) error {
	limit := supplierPickerDefaultLimit
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "limit must be a positive number")
		}
		limit = min(parsed, supplierPickerMaxLimit)
	}
	options, err := h.store.SupplierOptions(c.Context(), strings.TrimSpace(c.Query("q")), limit)
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(options)
}
