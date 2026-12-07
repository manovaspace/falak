package inventory

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

// Store is everything the inventory module does with the database: catalog
// reads and writes, balances, the movement ledger and its batched workflows.
// SQL, transactions and row locks live in the Postgres implementation; the
// handlers and the movement application depend only on this interface.
type Store interface {
	GetCategories(ctx context.Context, page pagination.Params, filter CategoryFilters) (pagination.Result[models.Category], error)
	GetLocations(ctx context.Context, page pagination.Params, filter LocationFilters) (pagination.Result[models.Location], error)
	GetItems(ctx context.Context, page pagination.Params, filter ItemFilters) (ItemPage, error)
	// GetItemByID is the cross-module item port the expenses module reads
	// through (ADR-052). It never exposes inventory SQL to another module.
	GetItemByID(ctx context.Context, id uuid.UUID) (*models.Item, error)
	GetCategoryByID(ctx context.Context, id uuid.UUID) (*models.Category, error)
	GetLocationSettings(ctx context.Context, page pagination.Params, filter LocationSettingsFilters) (pagination.Result[models.ItemLocationSettings], error)
	GetInventoryBalances(ctx context.Context, page pagination.Params, filter BalanceFilters) (pagination.Result[models.InventoryBalance], error)
	GetDashboardSummary(ctx context.Context, recentLimit int, scope DashboardScope) (DashboardSummary, error)
	GetMovements(ctx context.Context, page pagination.Params, filter MovementFilters) (MovementPage, error)
	GetMovementOperators(ctx context.Context, page pagination.Params, operatorID, q string, visibility MovementVisibility) (pagination.Result[MovementOperator], error)
	GetMovementSummary(ctx context.Context, filter MovementSummaryFilters) (MovementSummary, error)
	// ItemLogoOrg resolves the organization that owns an item logo slug so the
	// item-logos module can keep legacy shared objects readable per organization.
	ItemLogoOrg(ctx context.Context, slug string) (uuid.UUID, bool, error)
	// LocationExists validates a location-scoped role assignment. The identity
	// module calls it through a port instead of reading inventory tables.
	LocationExists(ctx context.Context, id uuid.UUID) (bool, error)
	// LocationSite returns the owning site id of a location for structure's
	// SiteOfLocation containment port (ADR-052 / ADR-080).
	LocationSite(ctx context.Context, id uuid.UUID) (uuid.UUID, bool, error)
	// LocationsBySite returns the location ids belonging to siteID in the
	// request's organization for scope containment (IAM §6).
	LocationsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error)
	// HasActiveLocationsForSite answers structure's deactivation guard without
	// exposing inventory SQL to structure (ADR-052).
	HasActiveLocationsForSite(ctx context.Context, siteID uuid.UUID) (bool, error)

	SaveCategory(ctx context.Context, id uuid.UUID, input models.CategoryInput) (models.Category, error)
	SetCategoryActive(ctx context.Context, id uuid.UUID, active bool) error
	SaveLocation(ctx context.Context, id uuid.UUID, input models.LocationInput) (models.Location, error)
	SetLocationActive(ctx context.Context, id uuid.UUID, active bool) error
	SaveItem(ctx context.Context, id uuid.UUID, input models.ItemInput) (models.Item, error)
	SetItemActive(ctx context.Context, id uuid.UUID, active bool) error
	SaveLocationSettings(ctx context.Context, itemID, locationID uuid.UUID, input models.ItemLocationSettingsInput) (models.ItemLocationSettings, error)

	// GetFieldConfig and SaveFieldConfig own the organization's optional item
	// field allowlist (ADR-053).
	GetFieldConfig(ctx context.Context) (OrgFieldConfig, error)
	SaveFieldConfig(ctx context.Context, fields []FieldDefinition) (OrgFieldConfig, error)

	GetReasons(ctx context.Context, page pagination.Params, filter ReasonFilters) (pagination.Result[models.Reason], error)
	SaveReason(ctx context.Context, id uuid.UUID, input models.ReasonInput) (models.Reason, error)
	SetReasonActive(ctx context.Context, id uuid.UUID, active bool) error
	ActiveReasonExists(ctx context.Context, code string, reasonType string) (bool, error)

	// SupplierOptions lists the suppliers a receive may name, by name (receive first).
	SupplierOptions(ctx context.Context, query string, limit int) ([]SupplierOption, error)
	recordMovementBatch(ctx context.Context, request models.MovementBatchRequest, requestHash, subject string, prepare func(movementBatchTx) ([]movementRow, error)) (models.MovementBatch, error)
}

// Each collection has its own supported filter fields.
type CategoryFilters struct {
	IsActive *bool
	Q        string
	// IDs keeps only the listed ids when non-nil; an empty list matches nothing.
	IDs []uuid.UUID
}

// SiteRef is the structural site summary read through the structure port.
type SiteRef struct {
	ID     uuid.UUID
	Name   string
	Active bool
}

// SiteReader resolves core organization sites through structure ports without
// touching structure tables directly (ADR-052).
type SiteReader interface {
	ListStructureSites(ctx context.Context) ([]SiteRef, error)
	StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error)
}

type LocationFilters struct {
	IsActive *bool
	Q        string
	// Sort is name_asc, name_desc, items_desc, or items_asc. Empty keeps the
	// tree order.
	Sort   string
	SiteID *uuid.UUID
	// IDs keeps only the listed ids when non-nil; an empty list matches nothing.
	IDs []uuid.UUID
	// Stock decides whether item_count is returned and which locations count.
	Stock StockScope
}
type ItemFilters struct {
	Q          string
	CategoryID *uuid.UUID
	// LocationID filters rows to items with a balance row at the location and
	// scopes the stock fields, in_stock and the stock sorts to it.
	LocationID *uuid.UUID
	// StockLocationID scopes the stock fields, in_stock and the stock sorts to
	// one location without filtering rows. It is used only when LocationID is
	// nil; the store binds LocationID first, then StockLocationID, as the stock
	// location.
	StockLocationID *uuid.UUID
	IsActive        *bool
	// IDs keeps only the listed ids when non-nil; an empty list matches nothing.
	IDs []uuid.UUID
	// Status filters on the item-level stock classification: out is a total at
	// or below zero, low is a positive total at or below the item's own
	// minimum. Empty or "all" keeps every item.
	Status string
	// Sort is name_asc, name_desc, stock_desc, or stock_asc. Empty keeps the
	// catalog order the endpoint has always used.
	Sort string
	// Stock decides whether current_stock and stock_status are returned and
	// which locations the stock covers.
	Stock StockScope
	// InStock keeps only items with a non-zero balance in Stock's scope;
	// negative balances stay so a shortfall is visible.
	InStock bool
}

// StockScope is the stock the caller may read, decided once by the handler for
// the item and location lists and for GET /balances. Visible false omits the
// stock fields; the handler refuses the stock filters and sorts. Restrict
// limits the totals to AllowedLocations, and an empty list with the flag set
// counts nothing.
type StockScope struct {
	Visible           bool
	RestrictLocations bool
	AllowedLocations  []uuid.UUID
}

// ItemStatusCounts are the chip totals for the current search and category.
// They never depend on the status filter itself, so the chips stay stable
// while one chip is selected.
type ItemStatusCounts struct {
	All int `json:"all"`
	Low int `json:"low"`
	Out int `json:"out"`
}

// ItemPage is the item list response. StatusCounts counts the whole filtered
// catalog, not just the returned page.
type ItemPage struct {
	pagination.Result[models.Item]
	StatusCounts ItemStatusCounts `json:"status_counts"`
}
type LocationSettingsFilters struct {
	ItemID     *uuid.UUID
	LocationID *uuid.UUID
	// RestrictLocations limits the list to AllowedLocations. An empty list with
	// the flag set matches no rows.
	RestrictLocations bool
	AllowedLocations  []uuid.UUID
}
type BalanceFilters struct {
	Q          string
	ItemID     *uuid.UUID
	LocationID *uuid.UUID
	Status     string
	// WithMovements keeps only item-location pairs that have ledger rows.
	// Other pairs have no stock, so clients can treat their absence as zero.
	WithMovements bool
	// RestrictLocations limits the list to AllowedLocations. An empty list with
	// the flag set matches no rows.
	RestrictLocations bool
	AllowedLocations  []uuid.UUID
}

// MovementFilters narrows the audit ledger. Every dimension is optional and
// combines with AND; list dimensions (items, types) match any listed value.
type MovementFilters struct {
	Q string
	// ItemID is kept for single-item callers; it is merged into ItemIDs.
	ItemID  *uuid.UUID
	ItemIDs []uuid.UUID
	// CategoryID matches the category and all of its descendants.
	CategoryID *uuid.UUID
	// LocationID matches movements leaving or entering the location, so a
	// transfer appears for both its source and its destination.
	LocationID *uuid.UUID
	// MovementType is kept for single-type callers; it is merged into MovementTypes.
	MovementType  string
	MovementTypes []string
	ReasonCode    string
	// TransactionID matches one transaction: its batch, or the movement itself
	// when it has no batch. This is the id clients use for a history entry.
	TransactionID *uuid.UUID
	From          *time.Time
	To            *time.Time
	OperatorID    string
	// Oldest lists the ledger oldest first; the default is newest first.
	Oldest bool
	// Visibility narrows the ledger to the caller's movements.read.all and
	// movements.read.own location scopes.
	Visibility MovementVisibility
}

// MovementVisibility encodes per-location movement read permissions for SQL
// filtering. When Restrict is false or AllLocationsAll is true, all rows in
// the organization are visible.
type MovementVisibility struct {
	Restrict        bool
	CallerSubject   string
	AllLocationsAll bool
	ReadAllLocs     []uuid.UUID
	AllLocationsOwn bool
	ReadOwnLocs     []uuid.UUID
}

// movementTypeRows maps the audit operation vocabulary to ledger row types.
// A transfer is audited by its outgoing row only.
var movementTypeRows = map[string][]string{
	"intake":   {"INBOUND"},
	"transfer": {"TRANSFER_OUT"},
	"usage":    {"OUTBOUND", "CONSUME"},
	"waste":    {"WASTE"},
	"adjust":   {"ADJUSTMENT"},
}

// MovementOperation is one displayed audit operation. Transfers retain their
// outgoing ledger row and resolve the destination from the paired incoming row.
type MovementOperation struct {
	models.StockMovement
	ToLocationID *uuid.UUID `json:"to_location_id,omitempty"`
}

// MovementPage is the ledger list response. Total counts matching ledger rows,
// which paging depends on; OperationTotal counts whole operations, so a batch
// with several item lines reports once.
type MovementPage struct {
	Items          []MovementOperation `json:"items"`
	Page           int                 `json:"page"`
	PageSize       int                 `json:"page_size"`
	Total          int                 `json:"total"`
	OperationTotal int                 `json:"op_total"`
	HasHiddenLines bool                `json:"has_hidden_lines,omitempty"`
}

// DashboardScope narrows the dashboard to what the caller may see. An empty
// OperatorID means all operators; IncludeSeverity decides whether the stock
// severity counts are read at all, because a caller without balance permission
// must not receive them.
type DashboardScope struct {
	OperatorID                string
	IncludeSeverity           bool
	RestrictSeverityLocations bool
	SeverityLocations         []uuid.UUID
	RestrictLocations         bool
	AllowedLocations          []uuid.UUID
}

type DashboardSummary struct {
	ActiveItems      int                 `json:"active_items"`
	ActiveLocations  int                 `json:"active_locations"`
	CriticalStock    int                 `json:"critical_stock"`
	ApproachingStock int                 `json:"approaching_stock"`
	MovementTotal    int                 `json:"movement_total"`
	RecentMovements  []MovementOperation `json:"recent_movements"`
	SeverityVisible  bool                `json:"severity_visible"`
}
