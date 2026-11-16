package inventory

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/fieldconfig"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

type Handler struct {
	store   Store
	batches *MovementBatchApplication
}

func NewHandler(store Store) *Handler {
	return &Handler{store: store, batches: NewMovementBatchApplication(store)}
}

func (h *Handler) RegisterRoutes(app *fiber.App, auth identity.Authenticator) {
	api := app.Group("/api/v1")
	read := auth.Middleware(identity.PermInventoryCatalogRead)
	catalog := auth.Middleware(identity.PermInventoryCatalogManage)
	// A role that records movements may read the balance of the single location
	// it moves stock from; GetBalances rejects reads across locations without
	// the full inventory.balance.read.
	balanceRead := auth.MiddlewareAnyScopedAcrossLocations(identity.LocationScopes, identity.PermInventoryBalanceRead, identity.PermInventoryWrite)
	movementsRead := auth.MiddlewareAnyScopedAcrossLocations(identity.LocationScopes, identity.PermMovementsReadOwn, identity.PermMovementsReadAll)
	locationRead := auth.MiddlewareAnyScopedAcrossLocations(identity.LocationScopes, identity.PermInventoryCatalogRead)
	locationCatalog := auth.MiddlewareScoped(identity.LocationScopes, identity.PermInventoryCatalogManage)
	// A transfer names a source and a destination; the permission is required
	// on both, not merely on one matching scope.
	writeBatch := auth.MiddlewareAllScoped(movementBatchScopes, identity.PermInventoryWrite)

	api.Get("/categories", read, h.GetCategories)
	api.Get("/categories/:id", read, h.GetCategory)
	api.Post("/categories", catalog, h.SaveCategory)
	api.Put("/categories/:id", catalog, h.SaveCategory)
	api.Patch("/categories/:id/active", catalog, h.SetCategoryActive)

	api.Get("/locations", read, h.GetLocations)
	api.Get("/locations/:id", read, h.GetLocation)
	api.Post("/locations", catalog, h.SaveLocation)
	api.Put("/locations/:id", catalog, h.SaveLocation)
	api.Patch("/locations/:id/active", catalog, h.SetLocationActive)

	api.Get("/items", read, h.GetItems)
	api.Get("/items/:id", read, h.GetItem)
	api.Post("/items", catalog, h.SaveItem)
	api.Put("/items/:id", catalog, h.SaveItem)
	api.Patch("/items/:id/active", catalog, h.SetItemActive)
	api.Get("/inventory/field-config", read, h.GetFieldConfig)
	api.Put("/inventory/field-config", catalog, h.SaveFieldConfig)
	api.Get("/item-location-settings", locationRead, h.GetLocationSettings)
	api.Put("/items/:itemID/locations/:locationID/thresholds", locationCatalog, h.SaveLocationSettings)

	api.Get("/balances", balanceRead, h.GetBalances)
	api.Get("/movements", movementsRead, h.GetMovements)
	api.Get("/movements/operators", movementsRead, h.GetMovementOperators)
	api.Get("/movements/summary", movementsRead, h.GetMovementSummary)
	api.Get("/dashboard-summary", read, h.GetDashboardSummary)
	api.Post("/movements/batches", writeBatch, h.CreateMovementBatch)

	api.Get("/reasons", read, h.GetReasons)
	api.Post("/reasons", catalog, h.SaveReason)
	api.Put("/reasons/:id", catalog, h.SaveReason)
	api.Patch("/reasons/:id/active", catalog, h.SetReasonActive)
}

func (h *Handler) GetCategories(c fiber.Ctx) error {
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
	ids, err := queryIDsFilter(c)
	if err != nil {
		return err
	}
	items, err := h.store.GetCategories(c.Context(), page, CategoryFilters{IsActive: active, Q: q, IDs: ids})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}

// GetCategory returns one category in the row shape of the list.
func (h *Handler) GetCategory(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	category, err := h.store.GetCategoryByID(c.Context(), id)
	if errors.Is(err, ErrNotFound) {
		return apierr.New(fiber.StatusNotFound, apierr.CategoryNotFound, "category not found")
	}
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(category)
}

func (h *Handler) GetLocations(c fiber.Ctx) error {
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
	sort, err := queryLocationSort(c)
	if err != nil {
		return err
	}
	ids, err := queryIDsFilter(c)
	if err != nil {
		return err
	}
	items, err := h.store.GetLocations(c.Context(), page, LocationFilters{IsActive: active, Q: q, Sort: sort, IDs: ids})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}

// GetLocation returns one location in the row shape of the list.
func (h *Handler) GetLocation(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	location, err := h.store.GetLocationByID(c.Context(), id)
	if errors.Is(err, ErrNotFound) {
		return apierr.New(fiber.StatusNotFound, apierr.LocationNotFound, "location not found")
	}
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(location)
}
func (h *Handler) GetItems(c fiber.Ctx) error {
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
	locationID, err := queryID(c, "location_id")
	if err != nil {
		return err
	}
	active, err := queryActive(c)
	if err != nil {
		return err
	}
	status, err := queryItemStatus(c)
	if err != nil {
		return err
	}
	sort, err := queryItemSort(c)
	if err != nil {
		return err
	}
	ids, err := queryIDsFilter(c)
	if err != nil {
		return err
	}
	items, err := h.store.GetItems(c.Context(), page, ItemFilters{Q: q, CategoryID: categoryID, LocationID: locationID, IsActive: active, Status: status, Sort: sort, IDs: ids})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}

// GetItem returns one item in the row shape of the list.
func (h *Handler) GetItem(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	item, err := h.store.GetItemByID(c.Context(), id)
	if errors.Is(err, ErrNotFound) {
		return apierr.New(fiber.StatusNotFound, apierr.ItemNotFound, "item not found")
	}
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(item)
}
func (h *Handler) GetLocationSettings(c fiber.Ctx) error {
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
	all, allowed, err := allowedLocations(c, identity.PermInventoryCatalogRead)
	if err != nil {
		return errorFromLocationScope(err)
	}
	filter := LocationSettingsFilters{ItemID: itemID, LocationID: locationID}
	if !all {
		filter.RestrictLocations = true
		filter.AllowedLocations = allowed
	}
	items, err := h.store.GetLocationSettings(c.Context(), page, filter)
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}
func (h *Handler) GetBalances(c fiber.Ctx) error {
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
	// Recording a movement needs the balance at its source location, so a role
	// with inventory.write may read one location at a time. Everything else,
	// including the alert counts, needs the whole table. A scoped assignment
	// that holds the permission at some locations lists only those.
	filter := BalanceFilters{Q: q, ItemID: itemID, LocationID: locationID}
	switch {
	case locationID != nil:
		if !balancesReadAllowed(c, locationID) {
			return apierr.New(fiber.StatusForbidden, apierr.PermissionRequired, "inventory.balance.read is required to read balances at this location")
		}
	case identity.CheckerFromCtx(c) == nil:
		// The legacy evaluator has no scopes; keep its organization-wide rule.
		if !balancesReadAllowed(c, nil) {
			return apierr.New(fiber.StatusForbidden, apierr.PermissionRequired, "inventory.balance.read is required to read balances across locations")
		}
	default:
		all, allowed, err := allowedLocations(c, identity.PermInventoryBalanceRead, identity.PermInventoryWrite)
		if err != nil {
			return errorFromLocationScope(err)
		}
		if !all {
			if len(allowed) == 0 {
				return apierr.New(fiber.StatusForbidden, apierr.PermissionRequired, "inventory.balance.read is required to read balances across locations")
			}
			filter.RestrictLocations = true
			filter.AllowedLocations = allowed
		}
	}
	status := strings.TrimSpace(c.Query("status"))
	switch status {
	case "", "critical", "approaching", "ok", "alert":
	default:
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidStatus, "status must be critical, approaching, ok, or alert")
	}
	withMovements, err := queryWithMovements(c)
	if err != nil {
		return err
	}
	filter.Status = status
	filter.WithMovements = withMovements
	items, err := h.store.GetInventoryBalances(c.Context(), page, filter)
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}
func (h *Handler) GetMovements(c fiber.Ctx) error {
	page, err := collectionPage(c)
	if err != nil {
		return err
	}
	q, err := querySearch(c)
	if err != nil {
		return err
	}
	itemIDs, err := queryIDList(c, "item_id")
	if err != nil {
		return err
	}
	moreItemIDs, err := queryIDList(c, "item_ids")
	if err != nil {
		return err
	}
	itemIDs = append(itemIDs, moreItemIDs...)
	categoryID, err := queryID(c, "category_id")
	if err != nil {
		return err
	}
	locationID, err := queryID(c, "location_id")
	if err != nil {
		return err
	}
	movementTypes, err := queryMovementTypes(c)
	if err != nil {
		return err
	}
	var oldest bool
	switch strings.TrimSpace(c.Query("sort")) {
	case "", "newest":
	case "oldest":
		oldest = true
	default:
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidSort, "sort must be newest or oldest")
	}
	reasonCode := strings.TrimSpace(c.Query("reason_code"))
	if len(reasonCode) > 100 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidReason, "reason_code must be at most 100 characters")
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
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidDateRange, "from must be before to")
	}

	transactionID, err := queryID(c, "transaction_id")
	if err != nil {
		return err
	}
	operatorID := movementOperatorScope(c)

	filter := MovementFilters{Q: q, ItemIDs: itemIDs, CategoryID: categoryID, LocationID: locationID, MovementTypes: movementTypes, ReasonCode: reasonCode, TransactionID: transactionID, Oldest: oldest, From: from, To: to, OperatorID: operatorID}
	all, allowed, err := allowedLocations(c, identity.PermMovementsReadOwn, identity.PermMovementsReadAll)
	if err != nil {
		return errorFromLocationScope(err)
	}
	if !all {
		filter.RestrictLocations = true
		filter.AllowedLocations = allowed
	}
	items, err := h.store.GetMovements(c.Context(), page, filter)
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}

// movementBatchScopes reads the locations a movement batch acts on from the
// request body. The middleware uses it so a scoped assignment can be checked
// before the handler runs; an unreadable body falls back to an organization-wide
// check and the handler still returns the validation error.
func movementBatchScopes(c fiber.Ctx) []authorization.Scope {
	var request models.MovementBatchRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return nil
	}
	return movementBatchScopesForRequest(request)
}

func movementBatchScopesForRequest(request models.MovementBatchRequest) []authorization.Scope {
	seen := make(map[string]struct{})
	scopes := make([]authorization.Scope, 0, len(request.Entries)*2)
	add := func(id *uuid.UUID) {
		if id == nil || *id == uuid.Nil {
			return
		}
		value := id.String()
		if _, ok := seen[value]; ok {
			return
		}
		seen[value] = struct{}{}
		scopes = append(scopes, identity.LocationScope(value))
	}
	for _, entry := range request.Entries {
		add(entry.LocationID)
		add(entry.FromLocationID)
		add(entry.ToLocationID)
	}
	return scopes
}

// movementOperatorScope applies the ledger visibility rules: admins and
// developers may filter by any operator, supervisors default to themselves,
// and everyone else only ever sees their own movements.
func movementOperatorScope(c fiber.Ctx) string {
	subject := identity.Subject(c)
	operatorID := strings.TrimSpace(c.Query("operator_id"))

	principal := identity.PrincipalFromCtx(c)
	isAdminOrDeveloper := false
	isSupervisor := false
	for _, r := range principal.Roles {
		switch r {
		case identity.RoleDeveloper, identity.RoleAdmin:
			isAdminOrDeveloper = true
		case identity.RoleSupervisor:
			isSupervisor = true
		}
	}

	switch {
	case isAdminOrDeveloper:
		return operatorID
	case isSupervisor && operatorID == "":
		return subject
	case isSupervisor:
		return operatorID
	default:
		return subject
	}
}

// Report ranges stay bounded so one request cannot scan the whole ledger.
const (
	maxSummaryDays      = 366
	maxSummaryHourlyDay = 31
)

func (h *Handler) GetMovementOperators(c fiber.Ctx) error {
	page, err := collectionPage(c)
	if err != nil {
		return err
	}
	q, err := querySearch(c)
	if err != nil {
		return err
	}
	items, err := h.store.GetMovementOperators(c.Context(), page, movementOperatorScope(c), q)
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}

func (h *Handler) GetMovementSummary(c fiber.Ctx) error {
	from, err := queryTime(c, "from", false)
	if err != nil {
		return err
	}
	to, err := queryTime(c, "to", true)
	if err != nil {
		return err
	}
	if from == nil || to == nil {
		return apierr.New(fiber.StatusBadRequest, apierr.DateRangeRequired, "from and to are required")
	}
	if !from.Before(*to) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidDateRange, "from must be before to")
	}
	interval := strings.TrimSpace(c.Query("interval"))
	maxDays := maxSummaryDays
	switch interval {
	case "", summaryIntervalDay:
		interval = summaryIntervalDay
	case summaryIntervalHours:
		maxDays = maxSummaryHourlyDay
	default:
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidSummaryInterval, "interval must be day or 3h")
	}
	if to.Sub(*from) > time.Duration(maxDays)*24*time.Hour {
		return apierr.New(fiber.StatusBadRequest, apierr.SummaryRangeTooLarge, fmt.Sprintf("range for interval %s is at most %d days", interval, maxDays))
	}
	timezone := strings.TrimSpace(c.Query("timezone"))
	if timezone == "" {
		timezone = "Asia/Tehran"
	}
	if len(timezone) > 64 || timezone == "Local" {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidTimezone, "timezone must be an IANA timezone name")
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidTimezone, "timezone must be an IANA timezone name")
	}
	summary, err := h.store.GetMovementSummary(c.Context(), MovementSummaryFilters{
		From: *from, To: *to, Interval: interval, Timezone: timezone, OperatorID: movementOperatorScope(c),
	})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(summary)
}

const (
	defaultDashboardRecentLimit = 5
	maxDashboardRecentLimit     = 10
)

func (h *Handler) GetDashboardSummary(c fiber.Ctx) error {
	limit := defaultDashboardRecentLimit
	if raw := strings.TrimSpace(c.Query("recent_limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRecentLimit, "recent_limit must be an integer from 1 to 10")
		}
		if parsed > maxDashboardRecentLimit {
			parsed = maxDashboardRecentLimit
		}
		limit = parsed
	}
	scope, err := dashboardScope(c)
	if err != nil {
		return err
	}
	summary, err := h.store.GetDashboardSummary(c.Context(), limit, scope)
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(summary)
}

func collectionPage(c fiber.Ctx) (pagination.Params, error) {
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	return page, nil
}

// queryWithMovements reads has_movements; absent means false.
func queryWithMovements(c fiber.Ctx) (bool, error) {
	switch strings.TrimSpace(c.Query("has_movements")) {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, apierr.New(fiber.StatusBadRequest, apierr.InvalidHasMovements, "has_movements must be true or false")
	}
}

func queryActive(c fiber.Ctx) (*bool, error) {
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
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidIsActive, "is_active must be true or false")
	}
}

// dashboardScope applies the dashboard visibility rules from permissions:
// movements are global only with movements.read.all, and stock severity counts
// only with inventory.balance.read. A caller without movements.read.all sees
// only their own movements, so an empty subject fails closed instead of falling
// through to every operator.
func dashboardScope(c fiber.Ctx) (DashboardScope, error) {
	scope := DashboardScope{IncludeSeverity: identity.HasPermission(c, identity.PermInventoryBalanceRead)}
	if identity.HasPermission(c, identity.PermMovementsReadAll) {
		return scope, nil
	}
	subject := strings.TrimSpace(identity.Subject(c))
	if subject == "" {
		return DashboardScope{}, apierr.New(fiber.StatusForbidden, apierr.PermissionRequired, "movements.read.all or an identified subject is required to read the dashboard")
	}
	scope.OperatorID = subject
	return scope, nil
}

// allowedLocations unions the locations where any of the permissions is held.
// It asks the identity port once per permission, never once per row. A legacy
// organization-wide decision returns all=true.
func allowedLocations(c fiber.Ctx, permissions ...authorization.Permission) (bool, []uuid.UUID, error) {
	seen := make(map[uuid.UUID]struct{})
	ids := make([]uuid.UUID, 0)
	for _, permission := range permissions {
		all, values, err := identity.AllowedLocations(c.Context(), permission)
		if err != nil {
			return false, nil, err
		}
		if all {
			return true, nil, nil
		}
		for _, value := range values {
			id, err := uuid.Parse(value)
			if err != nil {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	return false, ids, nil
}

func errorFromLocationScope(err error) error {
	return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve location access")
}

// balancesReadAllowed reports whether the caller may read the requested slice
// of the balance table: the whole table with inventory.balance.read, or the
// balances of one location with inventory.write.
func balancesReadAllowed(c fiber.Ctx, locationID *uuid.UUID) bool {
	if locationID != nil {
		scope := identity.LocationScope(locationID.String())
		return identity.HasPermissionOn(c, identity.PermInventoryBalanceRead, scope) ||
			identity.HasPermissionOn(c, identity.PermInventoryWrite, scope)
	}
	return identity.HasPermission(c, identity.PermInventoryBalanceRead)
}

func queryID(c fiber.Ctx, name string) (*uuid.UUID, error) {
	value := strings.TrimSpace(c.Query(name))
	if value == "" {
		return nil, nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, name+" must be a UUID")
	}
	return &id, nil
}

// maxFilterListLen bounds list filters so a request cannot build an unbounded
// ANY(...) predicate.
const maxFilterListLen = 50

// queryIDList reads a comma-separated list of UUIDs; absent or blank is empty.
func queryIDList(c fiber.Ctx, name string) ([]uuid.UUID, error) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	if len(parts) > maxFilterListLen {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, fmt.Sprintf("%s accepts at most %d values", name, maxFilterListLen))
	}
	ids := make([]uuid.UUID, 0, len(parts))
	for _, part := range parts {
		id, err := uuid.Parse(strings.TrimSpace(part))
		if err != nil {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, name+" must be a comma-separated list of UUIDs")
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// maxIDsFilterLen bounds the ids lookup filter. It counts distinct ids.
const maxIDsFilterLen = 100

// queryIDsFilter reads the ids filter: comma-separated UUIDs, each trimmed and
// de-duplicated. Absent or blank is nil, which means no restriction.
func queryIDsFilter(c fiber.Ctx) ([]uuid.UUID, error) {
	raw := strings.TrimSpace(c.Query("ids"))
	if raw == "" {
		return nil, nil
	}
	seen := make(map[uuid.UUID]struct{})
	ids := make([]uuid.UUID, 0)
	for _, part := range strings.Split(raw, ",") {
		id, err := uuid.Parse(strings.TrimSpace(part))
		if err != nil {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "ids must be a comma-separated list of UUIDs")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) > maxIDsFilterLen {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, fmt.Sprintf("ids accepts at most %d distinct values", maxIDsFilterLen))
	}
	return ids, nil
}

// queryMovementTypes reads the comma-separated movement_type filter.
func queryMovementTypes(c fiber.Ctx) ([]string, error) {
	raw := strings.TrimSpace(c.Query("movement_type"))
	if raw == "" {
		return nil, nil
	}
	var types []string
	for _, part := range strings.Split(raw, ",") {
		name := strings.TrimSpace(part)
		if _, ok := movementTypeRows[name]; !ok {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "movement_type must be a comma-separated list of intake, transfer, usage, waste, or adjust")
		}
		types = append(types, name)
	}
	return types, nil
}

func querySearch(c fiber.Ctx) (string, error) {
	value := strings.TrimSpace(c.Query("q"))
	if len(value) > 200 {
		return "", apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "q must be at most 200 characters")
	}
	return value, nil
}

// queryItemSort reads the catalog order. Unknown values are rejected rather
// than silently falling back, so a client typo never shows a different order
// than it asked for.
func queryItemSort(c fiber.Ctx) (string, error) {
	switch value := strings.TrimSpace(c.Query("sort")); value {
	case "", "name_asc", "name_desc", "stock_desc", "stock_asc":
		return value, nil
	default:
		return "", apierr.New(fiber.StatusBadRequest, apierr.InvalidSort, "sort must be name_asc, name_desc, stock_desc, or stock_asc")
	}
}

// queryItemStatus reads the item-level stock filter. "all" and an absent value
// both keep every item.
func queryItemStatus(c fiber.Ctx) (string, error) {
	switch value := strings.TrimSpace(c.Query("status")); value {
	case "", "all", "low", "out":
		return value, nil
	default:
		return "", apierr.New(fiber.StatusBadRequest, apierr.InvalidStatus, "status must be all, low, or out")
	}
}

func queryLocationSort(c fiber.Ctx) (string, error) {
	switch value := strings.TrimSpace(c.Query("sort")); value {
	case "", "name_asc", "name_desc", "items_desc", "items_asc":
		return value, nil
	default:
		return "", apierr.New(fiber.StatusBadRequest, apierr.InvalidSort, "sort must be name_asc, name_desc, items_desc, or items_asc")
	}
}

func queryTime(c fiber.Ctx, name string, endOfDay bool) (*time.Time, error) {
	value := strings.TrimSpace(c.Query(name))
	if value == "" {
		return nil, nil
	}
	// Calendar date bounds follow the restaurant's Tehran business timezone.
	location, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "business timezone is unavailable")
	}
	if date, err := time.ParseInLocation("2006-01-02", value, location); err == nil {
		if endOfDay {
			date = date.AddDate(0, 0, 1)
		}
		return &date, nil
	}
	instant, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, name+" must be YYYY-MM-DD or an ISO-8601 instant")
	}
	return &instant, nil
}

func (h *Handler) SaveCategory(c fiber.Ctx) error {
	var input models.CategoryInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid category body")
	}
	id, err := optionalID(c)
	if err != nil {
		return err
	}
	item, err := h.store.SaveCategory(c.Context(), id, input)
	if err != nil {
		return inventoryError(err)
	}
	status := fiber.StatusOK
	if id == uuid.Nil {
		status = fiber.StatusCreated
	}
	return c.Status(status).JSON(item)
}
func (h *Handler) SetCategoryActive(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var input activeInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid active state")
	}
	if err := h.store.SetCategoryActive(c.Context(), id, input.Active); err != nil {
		return inventoryError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
func (h *Handler) SaveLocation(c fiber.Ctx) error {
	var input models.LocationInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid location body")
	}
	id, err := optionalID(c)
	if err != nil {
		return err
	}
	item, err := h.store.SaveLocation(c.Context(), id, input)
	if err != nil {
		return inventoryError(err)
	}
	status := fiber.StatusOK
	if id == uuid.Nil {
		status = fiber.StatusCreated
	}
	return c.Status(status).JSON(item)
}
func (h *Handler) SetLocationActive(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var input activeInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid active state")
	}
	if err := h.store.SetLocationActive(c.Context(), id, input.Active); err != nil {
		return inventoryError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
func (h *Handler) SaveItem(c fiber.Ctx) error {
	var input models.ItemInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid item body")
	}
	id, err := optionalID(c)
	if err != nil {
		return err
	}
	if err := h.validateItemExtras(c, input.Extras); err != nil {
		return err
	}
	item, err := h.store.SaveItem(c.Context(), id, input)
	if err != nil {
		var limit *planlimits.LimitError
		if errors.As(err, &limit) {
			return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
		}
		return inventoryError(err)
	}
	status := fiber.StatusOK
	if id == uuid.Nil {
		status = fiber.StatusCreated
	}
	return c.Status(status).JSON(item)
}

// validateItemExtras checks the optional fields against the organization's
// allowlist before the item write (ADR-053). Unknown keys are a caller error,
// never a silent drop.
func (h *Handler) validateItemExtras(c fiber.Ctx, extras map[string]any) error {
	config, err := h.store.GetFieldConfig(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load item field configuration")
	}
	if err := ValidateExtras(extras, config.Fields); err != nil {
		return extrasError(err)
	}
	return nil
}

// extrasError maps a field-configuration refusal to its code. Each refusal
// names one key, so the code tells the client which kind of mismatch it is.
func extrasError(err error) error {
	var unknown *fieldconfig.UnknownFieldError
	var missing *fieldconfig.MissingFieldError
	var invalid *fieldconfig.InvalidFieldTypeError
	code := apierr.InvalidRequest
	switch {
	case errors.As(err, &unknown):
		code = apierr.UnknownOptionalField
	case errors.As(err, &missing):
		code = apierr.OptionalFieldRequired
	case errors.As(err, &invalid):
		code = apierr.InvalidOptionalField
	}
	return apierr.New(fiber.StatusBadRequest, code, err.Error())
}

func (h *Handler) GetFieldConfig(c fiber.Ctx) error {
	config, err := h.store.GetFieldConfig(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load item field configuration")
	}
	return c.JSON(config)
}

func (h *Handler) SaveFieldConfig(c fiber.Ctx) error {
	var input struct {
		Fields []FieldDefinition `json:"fields"`
	}
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid field configuration body")
	}
	config, err := h.store.SaveFieldConfig(c.Context(), input.Fields)
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(config)
}
func (h *Handler) SetItemActive(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var input activeInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid active state")
	}
	if err := h.store.SetItemActive(c.Context(), id, input.Active); err != nil {
		var limit *planlimits.LimitError
		if errors.As(err, &limit) {
			return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
		}
		return inventoryError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
func (h *Handler) SaveLocationSettings(c fiber.Ctx) error {
	itemID, err := uuid.Parse(c.Params("itemID"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid item id")
	}
	locationID, err := uuid.Parse(c.Params("locationID"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid location id")
	}
	var input models.ItemLocationSettingsInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid threshold body")
	}
	item, err := h.store.SaveLocationSettings(c.Context(), itemID, locationID, input)
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(item)
}
func (h *Handler) CreateMovementBatch(c fiber.Ctx) error {
	var request models.MovementBatchRequest
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid movement batch body")
	}
	canAdjust := identity.HasPermissionOnEvery(c, identity.PermInventoryAdjust, movementBatchScopesForRequest(request)...)
	result, err := h.batches.Create(c.Context(), request, identity.Subject(c), canAdjust)
	if err != nil {
		return inventoryError(err)
	}
	if len(result.Movements) == 0 {
		return c.JSON(result)
	}
	return c.Status(fiber.StatusCreated).JSON(result)
}

func (h *Handler) GetReasons(c fiber.Ctx) error {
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
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidReasonType, "type must be waste or consume")
	}
	items, err := h.store.GetReasons(c.Context(), page, ReasonFilters{Q: q, Type: reasonType, IsActive: active})
	if err != nil {
		return inventoryError(err)
	}
	return c.JSON(items)
}

func (h *Handler) SaveReason(c fiber.Ctx) error {
	var input models.ReasonInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid reason body")
	}
	id, err := optionalID(c)
	if err != nil {
		return err
	}
	reason, err := h.store.SaveReason(c.Context(), id, input)
	if err != nil {
		return inventoryError(err)
	}
	status := fiber.StatusOK
	if id == uuid.Nil {
		status = fiber.StatusCreated
	}
	return c.Status(status).JSON(reason)
}

func (h *Handler) SetReasonActive(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var input activeInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid active state")
	}
	if err := h.store.SetReasonActive(c.Context(), id, input.Active); err != nil {
		return inventoryError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

type activeInput struct {
	Active bool `json:"active"`
}

func optionalID(c fiber.Ctx) (uuid.UUID, error) {
	if c.Method() == fiber.MethodPost {
		return uuid.Nil, nil
	}
	return pathID(c)
}
func pathID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid entity id")
	}
	return id, nil
}
func inventoryError(err error) error {
	var coded *codedError
	switch {
	case errors.As(err, &coded):
		return apierr.New(coded.status, coded.code, coded.message)
	case errors.Is(err, ErrInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, strings.TrimSpace(strings.TrimPrefix(err.Error(), ErrInvalid.Error()+": ")))
	case errors.Is(err, ErrNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.NotFound, "inventory entity not found")
	case errors.Is(err, ErrConflict):
		return apierr.New(fiber.StatusConflict, apierr.Conflict, strings.TrimSpace(strings.TrimPrefix(err.Error(), ErrConflict.Error()+": ")))
	case errors.Is(err, ErrForbidden):
		return apierr.New(fiber.StatusForbidden, apierr.Forbidden, strings.TrimSpace(strings.TrimPrefix(err.Error(), ErrForbidden.Error()+": ")))
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "inventory operation failed")
	}
}
