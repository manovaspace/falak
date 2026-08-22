package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"git.dev.manova.space/manova/fryto-ops-api/internal/models"
	"git.dev.manova.space/manova/fryto-ops-api/internal/store"
)

type InventoryHandler struct {
	store *store.Store
}

func NewInventoryHandler(s *store.Store) *InventoryHandler {
	return &InventoryHandler{store: s}
}

func (h *InventoryHandler) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api/v1")
	api.Get("/health", h.HealthCheck)
	api.Get("/categories", h.GetCategories)
	api.Get("/locations", h.GetLocations)
	api.Get("/items", h.GetItems)
	api.Post("/movements", h.CreateMovement)
	api.Get("/movements", h.GetMovements)
}

func (h *InventoryHandler) HealthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":    "ok",
		"service":   "fryto-ops-api",
		"inMemory":  h.store.IsInMemory(),
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func (h *InventoryHandler) GetCategories(c *fiber.Ctx) error {
	categories, err := h.store.GetCategories(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to fetch categories: "+err.Error())
	}
	if categories == nil {
		categories = []models.Category{}
	}
	return c.JSON(categories)
}

func (h *InventoryHandler) GetLocations(c *fiber.Ctx) error {
	locations, err := h.store.GetLocations(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to fetch locations: "+err.Error())
	}
	if locations == nil {
		locations = []models.Location{}
	}
	return c.JSON(locations)
}

func (h *InventoryHandler) GetItems(c *fiber.Ctx) error {
	balances, err := h.store.GetInventoryBalances(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to fetch item balances: "+err.Error())
	}
	if balances == nil {
		balances = []models.InventoryBalance{}
	}
	return c.JSON(balances)
}

func (h *InventoryHandler) CreateMovement(c *fiber.Ctx) error {
	var req models.CreateMovementRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body: "+err.Error())
	}

	if req.ItemID.String() == "00000000-0000-0000-0000-000000000000" {
		return fiber.NewError(fiber.StatusBadRequest, "item_id is required")
	}
	if req.LocationID.String() == "00000000-0000-0000-0000-000000000000" {
		return fiber.NewError(fiber.StatusBadRequest, "location_id is required")
	}
	if req.MovementType == "" {
		return fiber.NewError(fiber.StatusBadRequest, "movement_type is required")
	}
	if req.Quantity == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "quantity must be non-zero")
	}

	// Read operator headers if present
	if req.OperatorID == "" {
		if opID := c.Get("X-Operator-Id"); opID != "" {
			req.OperatorID = opID
		} else {
			req.OperatorID = "op-staff"
		}
	}
	if req.OperatorName == "" {
		if opName := c.Get("X-Operator-Name"); opName != "" {
			req.OperatorName = opName
		} else {
			req.OperatorName = "Staff Operator"
		}
	}

	movement, err := h.store.CreateMovement(c.Context(), req)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to record stock movement: "+err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(movement)
}

func (h *InventoryHandler) GetMovements(c *fiber.Ctx) error {
	movements, err := h.store.GetMovements(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to fetch stock movements: "+err.Error())
	}
	if movements == nil {
		movements = []models.StockMovement{}
	}
	return c.JSON(movements)
}
