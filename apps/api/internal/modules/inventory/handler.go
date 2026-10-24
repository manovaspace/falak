package inventory

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/models"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/pagination"
)

type Handler struct {
	store   *Store
	batches *MovementBatchApplication
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store, batches: NewMovementBatchApplication(store)}
}

func (h *Handler) RegisterRoutes(app *fiber.App, auth identity.Authenticator) {
	api := app.Group("/api/v1")
	read := auth.Middleware(identity.PermInventoryCatalogRead)
	catalog := auth.Middleware(identity.PermInventoryCatalogManage)
	write := auth.Middleware(identity.PermInventoryWrite)
	balanceRead := auth.Middleware(identity.PermInventoryBalanceRead)
	movementsRead := auth.MiddlewareAny(identity.PermMovementsReadOwn, identity.PermMovementsReadAll)

	api.Get("/categories", read, h.GetCategories)
	api.Post("/categories", catalog, h.SaveCategory)
	api.Put("/categories/:id", catalog, h.SaveCategory)
	api.Patch("/categories/:id/active", catalog, h.SetCategoryActive)

	api.Get("/locations", read, h.GetLocations)
	api.Post("/locations", catalog, h.SaveLocation)
	api.Put("/locations/:id", catalog, h.SaveLocation)
	api.Patch("/locations/:id/active", catalog, h.SetLocationActive)

	api.Get("/items", read, h.GetItems)
	api.Post("/items", catalog, h.SaveItem)
	api.Put("/items/:id", catalog, h.SaveItem)
	api.Patch("/items/:id/active", catalog, h.SetItemActive)
	api.Get("/item-location-settings", read, h.GetLocationSettings)
	api.Put("/items/:itemID/locations/:locationID/thresholds", catalog, h.SaveLocationSettings)

	api.Get("/balances", balanceRead, h.GetBalances)
	api.Get("/movements", movementsRead, h.GetMovements)
	api.Get("/dashboard-summary", read, h.GetDashboardSummary)
	api.Post("/movements/batches", write, h.CreateMovementBatch)

	api.Get("/reasons", read, h.GetReasons)
	api.Post("/reasons", catalog, h.SaveReason)
	api.Put("/reasons/:id", catalog, h.SaveReason)
	api.Patch("/reasons/:id/active", catalog, h.SetReasonActive)
}

func (h *Handler) GetCategories(c *fiber.Ctx) error {
	page, err := collectionPage(c)
	if err != nil {
		return err
	}
	active, err := queryActive(c)
	if err != nil {
		return err
	}
	items, err := h.store.GetCategories(c.UserContext(), page, CategoryFilters{IsActive: active})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}
func (h *Handler) GetLocations(c *fiber.Ctx) error {
	page, err := collectionPage(c)
	if err != nil {
		return err
	}
	active, err := queryActive(c)
	if err != nil {
		return err
	}
	items, err := h.store.GetLocations(c.UserContext(), page, LocationFilters{IsActive: active})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}
func (h *Handler) GetItems(c *fiber.Ctx) error {
	page, err := collectionPage(c)
	if err != nil {
		return err
	}
	q, err := querySearch(c)
	if err != nil {
		return err
	}
	categoryID, err := queryID(c, "category_id")
	if err != nil {
		return err
	}
	active, err := queryActive(c)
	if err != nil {
		return err
	}
	items, err := h.store.GetItems(c.UserContext(), page, ItemFilters{Q: q, CategoryID: categoryID, IsActive: active})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}
func (h *Handler) GetLocationSettings(c *fiber.Ctx) error {
	page, err := collectionPage(c)
	if err != nil {
		return err
	}
	itemID, err := queryID(c, "item_id")
	if err != nil {
		return err
	}
	locationID, err := queryID(c, "location_id")
	if err != nil {
		return err
	}
	items, err := h.store.GetLocationSettings(c.UserContext(), page, LocationSettingsFilters{ItemID: itemID, LocationID: locationID})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}
func (h *Handler) GetBalances(c *fiber.Ctx) error {
	page, err := collectionPage(c)
	if err != nil {
		return err
	}
	q, err := querySearch(c)
	if err != nil {
		return err
	}
	itemID, err := queryID(c, "item_id")
	if err != nil {
		return err
	}
	locationID, err := queryID(c, "location_id")
	if err != nil {
		return err
	}
	status := strings.TrimSpace(c.Query("status"))
	switch status {
	case "", "critical", "approaching", "ok", "alert":
	default:
		return fiber.NewError(400, "status must be critical, approaching, ok, or alert")
	}
	items, err := h.store.GetInventoryBalances(c.UserContext(), page, BalanceFilters{Q: q, ItemID: itemID, LocationID: locationID, Status: status})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}
func (h *Handler) GetMovements(c *fiber.Ctx) error {
	page, err := collectionPage(c)
	if err != nil {
		return err
	}
	q, err := querySearch(c)
	if err != nil {
		return err
	}
	itemID, err := queryID(c, "item_id")
	if err != nil {
		return err
	}
	movementType := strings.TrimSpace(c.Query("movement_type"))
	switch movementType {
	case "", "intake", "transfer", "usage", "waste", "adjust":
	default:
		return fiber.NewError(400, "movement_type must be intake, transfer, usage, waste, or adjust")
	}
	from, err := queryTime(c, "from", false)
	if err != nil {
		return err
	}
	to, err := queryTime(c, "to", true)
	if err != nil {
		return err
	}
	if from != nil && to != nil && !from.Before(*to) {
		return fiber.NewError(400, "from must be before to")
	}

	subject := identity.Subject(c)
	operatorID := strings.TrimSpace(c.Query("operator_id"))

	principal := identity.PrincipalFromCtx(c)
	isAdminOrSystemAdmin := false
	isSupervisor := false
	for _, r := range principal.Roles {
		switch r {
		case identity.RoleSystemAdmin, identity.RoleAdmin:
			isAdminOrSystemAdmin = true
		case identity.RoleSupervisor:
			isSupervisor = true
		}
	}

	if isAdminOrSystemAdmin {
		// Admin/SystemAdmin: default to all (allow query param filter)
	} else if isSupervisor {
		// Supervisor: if filter.OperatorID is empty, default to claims.Subject, but allow query param filter
		if operatorID == "" {
			operatorID = subject
		}
	} else {
		// Caller has only PermMovementsReadOwn (Staff): force filter.OperatorID = claims.Subject
		operatorID = subject
	}

	items, err := h.store.GetMovements(c.UserContext(), page, MovementFilters{Q: q, ItemID: itemID, MovementType: movementType, From: from, To: to, OperatorID: operatorID})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}

const (
	defaultDashboardRecentLimit = 5
	maxDashboardRecentLimit     = 10
)

func (h *Handler) GetDashboardSummary(c *fiber.Ctx) error {
	limit := defaultDashboardRecentLimit
	if raw := strings.TrimSpace(c.Query("recent_limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			return fiber.NewError(400, "recent_limit must be an integer from 1 to 10")
		}
		if parsed > maxDashboardRecentLimit {
			parsed = maxDashboardRecentLimit
		}
		limit = parsed
	}
	summary, err := h.store.GetDashboardSummary(c.UserContext(), limit)
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(summary)
}

func collectionPage(c *fiber.Ctx) (pagination.Params, error) {
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return pagination.Params{}, fiber.NewError(400, err.Error())
	}
	return page, nil
}

func queryActive(c *fiber.Ctx) (*bool, error) {
	switch strings.TrimSpace(c.Query("is_active")) {
	case "":
		return nil, nil
	case "true":
		value := true
		return &value, nil
	case "false":
		value := false
		return &value, nil
	default:
		return nil, fiber.NewError(400, "is_active must be true or false")
	}
}

func queryID(c *fiber.Ctx, name string) (*uuid.UUID, error) {
	value := strings.TrimSpace(c.Query(name))
	if value == "" {
		return nil, nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return nil, fiber.NewError(400, name+" must be a UUID")
	}
	return &id, nil
}

func querySearch(c *fiber.Ctx) (string, error) {
	value := strings.TrimSpace(c.Query("q"))
	if len(value) > 200 {
		return "", fiber.NewError(400, "q must be at most 200 characters")
	}
	return value, nil
}

func queryTime(c *fiber.Ctx, name string, endOfDay bool) (*time.Time, error) {
	value := strings.TrimSpace(c.Query(name))
	if value == "" {
		return nil, nil
	}
	// Calendar date bounds follow the restaurant's Tehran business timezone.
	location, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return nil, fiber.NewError(500, "business timezone is unavailable")
	}
	if date, err := time.ParseInLocation("2006-01-02", value, location); err == nil {
		if endOfDay {
			date = date.AddDate(0, 0, 1)
		}
		return &date, nil
	}
	instant, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, fiber.NewError(400, name+" must be YYYY-MM-DD or an ISO-8601 instant")
	}
	return &instant, nil
}

func (h *Handler) SaveCategory(c *fiber.Ctx) error {
	var input models.CategoryInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(400, "invalid category body")
	}
	id, err := optionalID(c)
	if err != nil {
		return err
	}
	item, err := h.store.SaveCategory(c.UserContext(), id, input)
	if err != nil {
		return inventoryError(err)
	}
	status := fiber.StatusOK
	if id == uuid.Nil {
		status = fiber.StatusCreated
	}
	return c.Status(status).JSON(item)
}
func (h *Handler) SetCategoryActive(c *fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var input activeInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(400, "invalid active state")
	}
	if err := h.store.SetCategoryActive(c.UserContext(), id, input.Active); err != nil {
		return inventoryError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
func (h *Handler) SaveLocation(c *fiber.Ctx) error {
	var input models.LocationInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(400, "invalid location body")
	}
	id, err := optionalID(c)
	if err != nil {
		return err
	}
	item, err := h.store.SaveLocation(c.UserContext(), id, input)
	if err != nil {
		return inventoryError(err)
	}
	status := fiber.StatusOK
	if id == uuid.Nil {
		status = fiber.StatusCreated
	}
	return c.Status(status).JSON(item)
}
func (h *Handler) SetLocationActive(c *fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var input activeInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(400, "invalid active state")
	}
	if err := h.store.SetLocationActive(c.UserContext(), id, input.Active); err != nil {
		return inventoryError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
func (h *Handler) SaveItem(c *fiber.Ctx) error {
	var input models.ItemInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(400, "invalid item body")
	}
	id, err := optionalID(c)
	if err != nil {
		return err
	}
	item, err := h.store.SaveItem(c.UserContext(), id, input)
	if err != nil {
		return inventoryError(err)
	}
	status := fiber.StatusOK
	if id == uuid.Nil {
		status = fiber.StatusCreated
	}
	return c.Status(status).JSON(item)
}
func (h *Handler) SetItemActive(c *fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var input activeInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(400, "invalid active state")
	}
	if err := h.store.SetItemActive(c.UserContext(), id, input.Active); err != nil {
		return inventoryError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
func (h *Handler) SaveLocationSettings(c *fiber.Ctx) error {
	itemID, err := uuid.Parse(c.Params("itemID"))
	if err != nil {
		return fiber.NewError(400, "invalid item id")
	}
	locationID, err := uuid.Parse(c.Params("locationID"))
	if err != nil {
		return fiber.NewError(400, "invalid location id")
	}
	var input models.ItemLocationSettingsInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(400, "invalid threshold body")
	}
	item, err := h.store.SaveLocationSettings(c.UserContext(), itemID, locationID, input)
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(item)
}
func (h *Handler) CreateMovementBatch(c *fiber.Ctx) error {
	var request models.MovementBatchRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(400, "invalid movement batch body")
	}
	canAdjust := identity.HasPermission(c, identity.PermInventoryAdjust)
	result, err := h.batches.Create(c.UserContext(), request, identity.Subject(c), canAdjust)
	if err != nil {
		return inventoryError(err)
	}
	if len(result.Movements) == 0 {
		return c.JSON(result)
	}
	return c.Status(fiber.StatusCreated).JSON(result)
}

func (h *Handler) GetReasons(c *fiber.Ctx) error {
	page, err := collectionPage(c)
	if err != nil {
		return err
	}
	active, err := queryActive(c)
	if err != nil {
		return err
	}
	q, err := querySearch(c)
	if err != nil {
		return err
	}
	reasonType := strings.TrimSpace(c.Query("type"))
	if reasonType != "" && reasonType != "waste" && reasonType != "consume" {
		return fiber.NewError(400, "type must be waste or consume")
	}
	items, err := h.store.GetReasons(c.UserContext(), page, ReasonFilters{Q: q, Type: reasonType, IsActive: active})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}

func (h *Handler) SaveReason(c *fiber.Ctx) error {
	var input models.ReasonInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(400, "invalid reason body")
	}
	id, err := optionalID(c)
	if err != nil {
		return err
	}
	reason, err := h.store.SaveReason(c.UserContext(), id, input)
	if err != nil {
		return inventoryError(err)
	}
	status := fiber.StatusOK
	if id == uuid.Nil {
		status = fiber.StatusCreated
	}
	return c.Status(status).JSON(reason)
}

func (h *Handler) SetReasonActive(c *fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var input activeInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(400, "invalid active state")
	}
	if err := h.store.SetReasonActive(c.UserContext(), id, input.Active); err != nil {
		return inventoryError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

type activeInput struct {
	Active bool `json:"active"`
}

func optionalID(c *fiber.Ctx) (uuid.UUID, error) {
	if c.Method() == fiber.MethodPost {
		return uuid.Nil, nil
	}
	return pathID(c)
}
func pathID(c *fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, fiber.NewError(400, "invalid entity id")
	}
	return id, nil
}
func inventoryError(err error) error {
	switch {
	case errors.Is(err, ErrInvalid):
		return fiber.NewError(400, strings.TrimSpace(strings.TrimPrefix(err.Error(), ErrInvalid.Error()+": ")))
	case errors.Is(err, ErrNotFound):
		return fiber.NewError(404, "inventory entity not found")
	case errors.Is(err, ErrConflict):
		return fiber.NewError(409, strings.TrimSpace(strings.TrimPrefix(err.Error(), ErrConflict.Error()+": ")))
	case errors.Is(err, ErrForbidden):
		return fiber.NewError(fiber.StatusForbidden, strings.TrimSpace(strings.TrimPrefix(err.Error(), ErrForbidden.Error()+": ")))
	default:
		return fiber.NewError(500, "inventory operation failed")
	}
}
