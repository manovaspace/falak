package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/models"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/pagination"
)

type Store struct{ db *sql.DB }

func NewStoreFromDB(db *sql.DB) *Store { return &Store{db: db} }

// Each collection has its own supported filter fields.
type CategoryFilters struct{ IsActive *bool }
type LocationFilters struct {
	IsActive *bool
	Q        string
	// Sort is name_asc, name_desc, items_desc, or items_asc. Empty keeps the
	// tree order.
	Sort string
}
type ItemFilters struct {
	Q          string
	CategoryID *uuid.UUID
	IsActive   *bool
	// Status filters on the item-level stock classification: out is a total at
	// or below zero, low is a positive total at or below the item's own
	// minimum. Empty or "all" keeps every item.
	Status string
	// Sort is name_asc, name_desc, stock_desc, or stock_asc. Empty keeps the
	// catalog order the endpoint has always used.
	Sort string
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
}
type BalanceFilters struct {
	Q          string
	ItemID     *uuid.UUID
	LocationID *uuid.UUID
	Status     string
	// WithMovements keeps only item-location pairs that have ledger rows.
	// Other pairs have no stock, so clients can treat their absence as zero.
	WithMovements bool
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
}

// DashboardScope narrows the dashboard to what the caller may see. An empty
// OperatorID means all operators; IncludeSeverity decides whether the stock
// severity counts are read at all, because a caller without balance permission
// must not receive them.
type DashboardScope struct {
	OperatorID      string
	IncludeSeverity bool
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

// inventoryBalancesCTE and stock severity predicates are shared by paged
// balance reads and dashboard counts so alert totals match the Alerts screen.
const inventoryBalancesCTE = `WITH balances AS (
	SELECT i.id AS item_id, l.id AS location_id, i.sku, l.path,
	       i.name_fa AS item_name_fa, i.name_en AS item_name_en, i.unit,
	       COALESCE(ils.min_threshold, i.min_threshold) AS min_threshold,
	       COALESCE(ils.warn_threshold, i.warn_threshold) AS warn_threshold,
	       COALESCE(ils.target_stock, i.target_stock) AS target_stock,
	       COALESCE(SUM(sm.quantity), 0)::float8 AS current_stock,
	       CASE
	         WHEN COALESCE(SUM(sm.quantity), 0) < 0 THEN 'NEGATIVE_STOCK'
	         WHEN COALESCE(SUM(sm.quantity), 0) = 0 THEN 'OUT_OF_STOCK'
	         WHEN COALESCE(SUM(sm.quantity), 0) <= COALESCE(ils.min_threshold, i.min_threshold) THEN 'LOW_STOCK'
	         ELSE 'NORMAL'
	       END AS stock_status,
	       MAX(sm.created_at) AS last_movement_at
	FROM items i CROSS JOIN locations l
	LEFT JOIN item_location_settings ils ON ils.item_id=i.id AND ils.location_id=l.id
	LEFT JOIN stock_movements sm ON sm.item_id=i.id AND sm.location_id=l.id
	WHERE i.is_active AND l.is_active
	  AND ($1::text = '' OR i.sku ILIKE $1 OR i.name_fa ILIKE $1 OR i.name_en ILIKE $1 OR l.code ILIKE $1 OR l.name_fa ILIKE $1 OR l.name_en ILIKE $1)
	  AND ($2::uuid IS NULL OR i.id=$2) AND ($3::uuid IS NULL OR l.id=$3)
	  AND ($4::boolean = false OR EXISTS (SELECT 1 FROM stock_movements m WHERE m.item_id=i.id AND m.location_id=l.id))
	GROUP BY i.id, l.id, i.sku, l.path, i.name_fa, i.name_en, i.unit,
	         i.min_threshold, i.warn_threshold, i.target_stock,
	         ils.min_threshold, ils.warn_threshold, ils.target_stock
)`

const criticalStockPredicate = `current_stock <= min_threshold`
const approachingStockPredicate = `current_stock > min_threshold AND warn_threshold IS NOT NULL AND current_stock <= warn_threshold`

// itemSearchRank orders the item browser: a prefix hit beats a substring hit,
// which beats a fuzzy trigram hit. Non-item (category) matches fall to the last
// rank. The search predicate keeps the same term in $1.
const itemSearchRank = `CASE
  WHEN fryto_norm(i.name_fa) LIKE fryto_norm($1) || '%'
    OR fryto_norm(i.name_en) LIKE fryto_norm($1) || '%'
    OR fryto_norm(i.sku) LIKE fryto_norm($1) || '%' THEN 0
  WHEN fryto_norm(i.name_fa) LIKE '%' || fryto_norm($1) || '%'
    OR fryto_norm(i.name_en) LIKE '%' || fryto_norm($1) || '%'
    OR fryto_norm(i.sku) LIKE '%' || fryto_norm($1) || '%' THEN 1
  ELSE 2
END`

// pageRows shares the fixed FROM/WHERE clause between count and row queries.
// SQL fragments come only from module constants; request values are bound args.
func (s *Store) pageRows(ctx context.Context, page pagination.Params, selection, source, order string, args ...any) (*sql.Rows, int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+source, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := selection + source + order + fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, page.PageSize, page.Offset())
	rows, err := s.db.QueryContext(ctx, query, args...)
	return rows, total, err
}

func escapeSearch(q string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(q)
}

func searchPattern(q string) string {
	if q == "" {
		return ""
	}
	return "%" + escapeSearch(q) + "%"
}

func (s *Store) GetCategories(ctx context.Context, page pagination.Params, filter CategoryFilters) (pagination.Result[models.Category], error) {
	const source = ` FROM categories WHERE ($1::boolean IS NULL OR is_active=$1)`
	rows, total, err := s.pageRows(ctx, page, `
		SELECT id, parent_id, slug, name_fa, name_en, icon, sort_order,
		       path::text, depth, is_active, created_at`, source, ` ORDER BY path, sort_order, id`, filter.IsActive)
	if err != nil {
		return pagination.Result[models.Category]{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]models.Category, 0)
	for rows.Next() {
		var item models.Category
		if err := rows.Scan(&item.ID, &item.ParentID, &item.Slug, &item.NameFA, &item.NameEN, &item.Icon, &item.SortOrder, &item.Path, &item.Depth, &item.IsActive, &item.CreatedAt); err != nil {
			return pagination.Result[models.Category]{}, err
		}
		list = append(list, item)
	}
	return pagination.Result[models.Category]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total}, rows.Err()
}

// locationStockedItems counts the distinct items whose ledger balance in the
// location is non-zero, so an item that nets to zero no longer counts as stock.
const locationStockedItems = ` LEFT JOIN (
	SELECT location_id, COUNT(*) AS item_count
	FROM (
		SELECT sm.location_id, sm.item_id FROM stock_movements sm
		GROUP BY sm.location_id, sm.item_id HAVING SUM(sm.quantity) <> 0
	) stocked
	GROUP BY location_id
) li ON li.location_id=l.id`

const locationListSource = ` FROM locations l` + locationStockedItems + `
	WHERE ($1::boolean IS NULL OR l.is_active=$1)
	  AND ($2::text = '' OR
	    fryto_norm(l.name_fa) LIKE '%' || fryto_norm($2) || '%' OR
	    fryto_norm(l.name_en) LIKE '%' || fryto_norm($2) || '%' OR
	    fryto_norm(l.code) LIKE '%' || fryto_norm($2) || '%')`

const locationListSelection = `
	SELECT l.id, l.parent_id, l.code, l.name_fa, l.name_en, l.type, l.path::text,
	       l.is_active, l.is_facility, l.zone_slug, l.class_slug,
	       l.storage_capability, nlevel(l.path)-1, l.created_at, l.updated_at`

// locationOrder maps the accepted sort values; anything else keeps the tree
// order. Every branch ends with l.id so a page never repeats or skips a row.
func locationOrder(filter LocationFilters) string {
	switch filter.Sort {
	case "name_asc":
		return ` ORDER BY fryto_norm(l.name_fa), l.id`
	case "name_desc":
		return ` ORDER BY fryto_norm(l.name_fa) DESC, l.id DESC`
	case "items_desc":
		return ` ORDER BY COALESCE(li.item_count, 0) DESC, l.id DESC`
	case "items_asc":
		return ` ORDER BY COALESCE(li.item_count, 0) ASC, l.id ASC`
	default:
		return ` ORDER BY l.path, l.id`
	}
}

func (s *Store) GetLocations(ctx context.Context, page pagination.Params, filter LocationFilters) (pagination.Result[models.Location], error) {
	rows, total, err := s.pageRows(ctx, page, locationListSelection, locationListSource, locationOrder(filter), filter.IsActive, escapeSearch(filter.Q))
	if err != nil {
		return pagination.Result[models.Location]{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]models.Location, 0)
	for rows.Next() {
		var item models.Location
		if err := rows.Scan(&item.ID, &item.ParentID, &item.Code, &item.NameFA, &item.NameEN, &item.Type, &item.Path, &item.IsActive, &item.IsFacility, &item.ZoneSlug, &item.ClassSlug, &item.StorageCapability, &item.Depth, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return pagination.Result[models.Location]{}, err
		}
		list = append(list, item)
	}
	return pagination.Result[models.Location]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total}, rows.Err()
}

// itemStockJoin totals an item's ledger quantity across active locations, the
// same sum the balances endpoint reports for each location.
const itemStockJoin = ` LEFT JOIN (
	SELECT sm.item_id, SUM(sm.quantity)::float8 AS total_stock
	FROM stock_movements sm JOIN locations l ON l.id=sm.location_id AND l.is_active
	GROUP BY sm.item_id
) s ON s.item_id=i.id`

// Item-level status compares the catalog total with the item's own minimum,
// which is the rule the inventory screen used before lists moved to the API.
// item_location_settings overrides stay in the per-location balances endpoint
// and never inflate the item-level bar.
const itemTotalStock = `COALESCE(s.total_stock, 0)`
const itemMinThreshold = `i.min_threshold`
const itemLowPredicate = itemTotalStock + ` > 0 AND ` + itemTotalStock + ` <= ` + itemMinThreshold
const itemOutPredicate = itemTotalStock + ` <= 0`

// itemStatusPredicate binds the status filter as $4. Item-level status is
// derived from the whole catalog row, so a filtered page is not a filtered
// page-local list.
const itemStatusPredicate = ` AND ($4::text = '' OR $4 = 'all'
	OR ($4 = 'out' AND ` + itemOutPredicate + `)
	OR ($4 = 'low' AND ` + itemLowPredicate + `))`

// itemListSource is shared by the page and its status counts so the chip
// numbers count exactly the rows the list can show.
const itemListSource = ` FROM items i JOIN categories c ON c.id=i.category_id` + itemStockJoin + `
	WHERE ($1::text = '' OR
	  fryto_norm(i.sku) LIKE '%' || fryto_norm($1) || '%' OR
	  fryto_norm(i.name_fa) LIKE '%' || fryto_norm($1) || '%' OR
	  fryto_norm(i.name_en) LIKE '%' || fryto_norm($1) || '%' OR
	  fryto_norm(c.name_fa) LIKE '%' || fryto_norm($1) || '%' OR
	  fryto_norm(c.name_en) LIKE '%' || fryto_norm($1) || '%' OR
	  (fryto_norm(i.sku) % fryto_norm($1) AND similarity(fryto_norm(i.sku), fryto_norm($1)) > 0.3) OR
	  (fryto_norm(i.name_fa) % fryto_norm($1) AND similarity(fryto_norm(i.name_fa), fryto_norm($1)) > 0.3) OR
	  (fryto_norm(i.name_en) % fryto_norm($1) AND similarity(fryto_norm(i.name_en), fryto_norm($1)) > 0.3))
	AND ($2::uuid IS NULL OR i.category_id=$2) AND ($3::boolean IS NULL OR i.is_active=$3)`

const itemListSelection = `
	SELECT i.id, i.category_id, c.slug, i.sku, i.name_fa, i.name_en, i.unit,
	       i.min_threshold, i.warn_threshold, i.target_stock, i.storage_requirement,
	       i.image_slug, i.glyph, i.color, i.is_active, i.created_at, i.updated_at`

// itemOrder maps the accepted sort values. An explicit sort replaces the
// search rank the catalog uses by default, because the caller asked for that
// key. Every branch ends with i.id so a page never repeats or skips a row.
func itemOrder(filter ItemFilters) string {
	switch filter.Sort {
	case "name_asc":
		return ` ORDER BY fryto_norm(i.name_fa), i.id`
	case "name_desc":
		return ` ORDER BY fryto_norm(i.name_fa) DESC, i.id DESC`
	case "stock_desc":
		return ` ORDER BY ` + itemTotalStock + ` DESC, i.id DESC`
	case "stock_asc":
		return ` ORDER BY ` + itemTotalStock + ` ASC, i.id ASC`
	}
	if filter.Q != "" {
		return ` ORDER BY ` + itemSearchRank + `, i.sku, i.id`
	}
	return ` ORDER BY i.sku, i.id`
}

// itemStatusCounts applies the list filters except status, so the chips keep
// their totals while a status filter is selected.
func (s *Store) itemStatusCounts(ctx context.Context, filter ItemFilters) (ItemStatusCounts, error) {
	var counts ItemStatusCounts
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*),
		COUNT(*) FILTER (WHERE `+itemOutPredicate+`),
		COUNT(*) FILTER (WHERE `+itemLowPredicate+`)
		`+itemListSource, escapeSearch(filter.Q), filter.CategoryID, filter.IsActive).Scan(&counts.All, &counts.Out, &counts.Low)
	return counts, err
}

func (s *Store) GetItems(ctx context.Context, page pagination.Params, filter ItemFilters) (ItemPage, error) {
	args := []any{escapeSearch(filter.Q), filter.CategoryID, filter.IsActive, filter.Status}
	rows, total, err := s.pageRows(ctx, page, itemListSelection, itemListSource+itemStatusPredicate, itemOrder(filter), args...)
	if err != nil {
		return ItemPage{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]models.Item, 0)
	for rows.Next() {
		var item models.Item
		if err := rows.Scan(&item.ID, &item.CategoryID, &item.CategorySlug, &item.SKU, &item.NameFA, &item.NameEN, &item.Unit, &item.MinThreshold, &item.WarnThreshold, &item.TargetStock, &item.StorageRequirement, &item.ImageSlug, &item.Glyph, &item.Color, &item.IsActive, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return ItemPage{}, err
		}
		list = append(list, item)
	}
	if err := rows.Err(); err != nil {
		return ItemPage{}, err
	}
	// The status counts use the same single connection in tests and connection
	// pools that allow one open connection, so release the page before the
	// aggregate query.
	if err := rows.Close(); err != nil {
		return ItemPage{}, err
	}
	counts, err := s.itemStatusCounts(ctx, filter)
	if err != nil {
		return ItemPage{}, err
	}
	return ItemPage{
		Result:       pagination.Result[models.Item]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total},
		StatusCounts: counts,
	}, nil
}

func (s *Store) GetLocationSettings(ctx context.Context, page pagination.Params, filter LocationSettingsFilters) (pagination.Result[models.ItemLocationSettings], error) {
	const source = ` FROM item_location_settings WHERE ($1::uuid IS NULL OR item_id=$1) AND ($2::uuid IS NULL OR location_id=$2)`
	rows, total, err := s.pageRows(ctx, page, `
		SELECT id, item_id, location_id, min_threshold, warn_threshold, target_stock,
		       created_at, updated_at`, source, ` ORDER BY item_id, location_id, id`, filter.ItemID, filter.LocationID)
	if err != nil {
		return pagination.Result[models.ItemLocationSettings]{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]models.ItemLocationSettings, 0)
	for rows.Next() {
		var item models.ItemLocationSettings
		if err := rows.Scan(&item.ID, &item.ItemID, &item.LocationID, &item.MinThreshold, &item.WarnThreshold, &item.TargetStock, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return pagination.Result[models.ItemLocationSettings]{}, err
		}
		list = append(list, item)
	}
	return pagination.Result[models.ItemLocationSettings]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total}, rows.Err()
}

func (s *Store) GetInventoryBalances(ctx context.Context, page pagination.Params, filter BalanceFilters) (pagination.Result[models.InventoryBalance], error) {
	if filter.Status == "" {
		return s.getInventoryBalancesPage(ctx, page, filter)
	}
	const severity = `($5::text = '' OR
		($5 = 'critical' AND ` + criticalStockPredicate + `) OR
		($5 = 'approaching' AND ` + approachingStockPredicate + `) OR
		($5 = 'ok' AND current_stock > min_threshold AND (warn_threshold IS NULL OR current_stock > warn_threshold)) OR
		($5 = 'alert' AND (` + criticalStockPredicate + ` OR ` + approachingStockPredicate + `)))`
	args := []any{searchPattern(filter.Q), filter.ItemID, filter.LocationID, filter.WithMovements, filter.Status}
	var total int
	if err := s.db.QueryRowContext(ctx, inventoryBalancesCTE+` SELECT COUNT(*) FROM balances WHERE `+severity, args...).Scan(&total); err != nil {
		return pagination.Result[models.InventoryBalance]{}, err
	}
	query := inventoryBalancesCTE + ` SELECT item_id, location_id, item_name_fa, item_name_en, unit,
		min_threshold, warn_threshold, target_stock, current_stock, stock_status, last_movement_at
		FROM balances WHERE ` + severity + `
		ORDER BY sku, path, item_id, location_id LIMIT $6 OFFSET $7`
	args = append(args, page.PageSize, page.Offset())
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return pagination.Result[models.InventoryBalance]{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]models.InventoryBalance, 0)
	for rows.Next() {
		var item models.InventoryBalance
		var lastAt sql.NullTime
		if err := rows.Scan(&item.ItemID, &item.LocationID, &item.ItemNameFA, &item.ItemNameEN, &item.Unit, &item.MinThreshold, &item.WarnThreshold, &item.TargetStock, &item.CurrentStock, &item.StockStatus, &lastAt); err != nil {
			return pagination.Result[models.InventoryBalance]{}, err
		}
		if lastAt.Valid {
			item.LastMovementAt = &lastAt.Time
		}
		list = append(list, item)
	}
	return pagination.Result[models.InventoryBalance]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total}, rows.Err()
}

func (s *Store) GetDashboardSummary(ctx context.Context, recentLimit int, scope DashboardScope) (DashboardSummary, error) {
	var summary DashboardSummary
	if err := s.db.QueryRowContext(ctx, `
		SELECT
		  (SELECT COUNT(*) FROM items WHERE is_active),
		  (SELECT COUNT(*) FROM locations WHERE is_active),
		  (SELECT COUNT(*) FROM stock_movements WHERE movement_type <> 'TRANSFER_IN'
		     AND ($1::text = '' OR operator_id = $1))`, scope.OperatorID).Scan(
		&summary.ActiveItems, &summary.ActiveLocations, &summary.MovementTotal,
	); err != nil {
		return DashboardSummary{}, err
	}
	if scope.IncludeSeverity {
		if err := s.db.QueryRowContext(ctx, inventoryBalancesCTE+` SELECT
			COUNT(*) FILTER (WHERE `+criticalStockPredicate+`),
			COUNT(*) FILTER (WHERE `+approachingStockPredicate+`)
			FROM balances`, "", nil, nil, false).Scan(&summary.CriticalStock, &summary.ApproachingStock); err != nil {
			return DashboardSummary{}, err
		}
		summary.SeverityVisible = true
	}
	recent, err := s.GetRecentMovements(ctx, recentLimit, scope.OperatorID)
	if err != nil {
		return DashboardSummary{}, err
	}
	summary.RecentMovements = recent
	return summary, nil
}

func (s *Store) getInventoryBalancesPage(ctx context.Context, page pagination.Params, filter BalanceFilters) (pagination.Result[models.InventoryBalance], error) {
	const pairs = ` FROM items i CROSS JOIN locations l WHERE i.is_active AND l.is_active
		AND ($1::text = '' OR i.sku ILIKE $1 OR i.name_fa ILIKE $1 OR i.name_en ILIKE $1 OR l.code ILIKE $1 OR l.name_fa ILIKE $1 OR l.name_en ILIKE $1)
		AND ($2::uuid IS NULL OR i.id=$2) AND ($3::uuid IS NULL OR l.id=$3)
		AND ($4::boolean = false OR EXISTS (SELECT 1 FROM stock_movements m WHERE m.item_id=i.id AND m.location_id=l.id))`
	args := []any{searchPattern(filter.Q), filter.ItemID, filter.LocationID, filter.WithMovements}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+pairs, args...).Scan(&total); err != nil {
		return pagination.Result[models.InventoryBalance]{}, err
	}
	query := `WITH selected_pairs AS (SELECT i.id AS item_id,l.id AS location_id` + pairs + `
		ORDER BY i.sku,l.path,i.id,l.id LIMIT $5 OFFSET $6)
		SELECT i.id, l.id, i.name_fa, i.name_en, i.unit,
		       COALESCE(ils.min_threshold, i.min_threshold),
		       COALESCE(ils.warn_threshold, i.warn_threshold),
		       COALESCE(ils.target_stock, i.target_stock),
		       COALESCE(SUM(sm.quantity), 0)::float8,
		       CASE
		         WHEN COALESCE(SUM(sm.quantity), 0) < 0 THEN 'NEGATIVE_STOCK'
		         WHEN COALESCE(SUM(sm.quantity), 0) = 0 THEN 'OUT_OF_STOCK'
		         WHEN COALESCE(SUM(sm.quantity), 0) <= COALESCE(ils.min_threshold, i.min_threshold) THEN 'LOW_STOCK'
		         ELSE 'NORMAL'
		       END,
		       MAX(sm.created_at)
		FROM selected_pairs p JOIN items i ON i.id=p.item_id JOIN locations l ON l.id=p.location_id
		LEFT JOIN item_location_settings ils ON ils.item_id=i.id AND ils.location_id=l.id
		LEFT JOIN stock_movements sm ON sm.item_id=i.id AND sm.location_id=l.id
		GROUP BY i.id, l.id, i.name_fa, i.name_en, i.unit, i.min_threshold,
		         i.warn_threshold, i.target_stock, ils.min_threshold,
		         ils.warn_threshold, ils.target_stock
		ORDER BY i.sku, l.path, i.id, l.id`
	args = append(args, page.PageSize, page.Offset())
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return pagination.Result[models.InventoryBalance]{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]models.InventoryBalance, 0)
	for rows.Next() {
		var item models.InventoryBalance
		var lastAt sql.NullTime
		if err := rows.Scan(&item.ItemID, &item.LocationID, &item.ItemNameFA, &item.ItemNameEN, &item.Unit, &item.MinThreshold, &item.WarnThreshold, &item.TargetStock, &item.CurrentStock, &item.StockStatus, &lastAt); err != nil {
			return pagination.Result[models.InventoryBalance]{}, err
		}
		if lastAt.Valid {
			item.LastMovementAt = &lastAt.Time
		}
		list = append(list, item)
	}
	return pagination.Result[models.InventoryBalance]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total}, rows.Err()
}

const movementSource = ` FROM stock_movements sm JOIN items i ON i.id=sm.item_id
		LEFT JOIN fryto_access_subjects fas ON fas.subject_id=sm.operator_id
		WHERE sm.movement_type <> 'TRANSFER_IN'
		AND ($1::text = '' OR i.sku ILIKE $1 OR i.name_fa ILIKE $1 OR i.name_en ILIKE $1 OR fas.display_name ILIKE $1 OR sm.operator_name ILIKE $1 OR sm.operator_id ILIKE $1)
		AND ($2::uuid[] IS NULL OR sm.item_id = ANY($2::uuid[]))
		AND ($3::text[] IS NULL OR sm.movement_type = ANY($3::text[]))
		AND ($4::timestamptz IS NULL OR sm.created_at >= $4) AND ($5::timestamptz IS NULL OR sm.created_at < $5)
		AND ($6::text = '' OR sm.operator_id=$6)
		AND ($7::uuid IS NULL OR i.category_id IN (
		       SELECT c.id FROM categories c JOIN categories root ON root.id=$7 WHERE c.path <@ root.path))
		AND ($8::uuid IS NULL OR sm.location_id=$8 OR (sm.movement_type='TRANSFER_OUT' AND EXISTS (
		       SELECT 1 FROM stock_movements incoming
		       WHERE incoming.movement_type='TRANSFER_IN' AND incoming.location_id=$8 AND incoming.item_id=sm.item_id
		       AND ((sm.batch_id IS NOT NULL AND incoming.batch_id=sm.batch_id)
		         OR (sm.batch_id IS NULL AND sm.reference_id IS NOT NULL AND incoming.reference_id=sm.reference_id)))))
		AND ($9::text = '' OR sm.reason_code=$9)
		AND ($10::uuid IS NULL OR COALESCE(sm.batch_id, sm.id)=$10)`

// The scalar destination lookup keeps a transfer as one logical operation and
// resolves its paired incoming row independently of filters and page bounds.
const movementSelection = `
		SELECT sm.id, sm.item_id, sm.location_id, sm.movement_type, sm.quantity::float8,
		       sm.reference_id, sm.batch_id, sm.operator_id, COALESCE(fas.display_name, CASE WHEN sm.operator_name <> sm.operator_id THEN sm.operator_name END, ''), sm.notes, sm.reason_code, sm.created_at,
		       CASE WHEN sm.movement_type='TRANSFER_OUT' THEN (
		         SELECT incoming.location_id FROM stock_movements incoming
		         WHERE incoming.movement_type='TRANSFER_IN' AND incoming.item_id=sm.item_id
		         AND ((sm.batch_id IS NOT NULL AND incoming.batch_id=sm.batch_id)
		           OR (sm.batch_id IS NULL AND sm.reference_id IS NOT NULL AND incoming.reference_id=sm.reference_id))
		         ORDER BY incoming.created_at,incoming.id LIMIT 1
		       ) END AS to_location_id`

const (
	movementOrder       = ` ORDER BY sm.created_at DESC, sm.id DESC`
	movementOrderOldest = ` ORDER BY sm.created_at ASC, sm.id ASC`
)

// movementFilterArgs binds the ten positional parameters of movementSource.
// Empty lists bind as NULL so the SQL can skip the dimension.
func movementFilterArgs(filter MovementFilters) []any {
	var itemIDs []string
	seen := map[uuid.UUID]bool{}
	ids := filter.ItemIDs
	if filter.ItemID != nil {
		ids = append(append([]uuid.UUID{}, ids...), *filter.ItemID)
	}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			itemIDs = append(itemIDs, id.String())
		}
	}
	var rowTypes []string
	types := filter.MovementTypes
	if filter.MovementType != "" {
		types = append(append([]string{}, types...), filter.MovementType)
	}
	for _, name := range types {
		rowTypes = append(rowTypes, movementTypeRows[name]...)
	}
	return []any{searchPattern(filter.Q), nilIfEmpty(itemIDs, len(ids) > 0), nilIfEmpty(rowTypes, len(types) > 0), filter.From, filter.To, filter.OperatorID, filter.CategoryID, filter.LocationID, filter.ReasonCode, filter.TransactionID}
}

// nilIfEmpty binds a list filter: NULL when the dimension is unused, the list
// (possibly empty, matching nothing) when it was requested.
func nilIfEmpty(values []string, requested bool) any {
	if !requested {
		return nil
	}
	if values == nil {
		return []string{}
	}
	return values
}

func scanMovementRows(rows *sql.Rows) ([]MovementOperation, error) {
	defer func() { _ = rows.Close() }()
	list := make([]MovementOperation, 0)
	for rows.Next() {
		var item MovementOperation
		if err := rows.Scan(&item.ID, &item.ItemID, &item.LocationID, &item.MovementType, &item.Quantity, &item.ReferenceID, &item.BatchID, &item.OperatorID, &item.OperatorName, &item.Notes, &item.ReasonCode, &item.CreatedAt, &item.ToLocationID); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (s *Store) GetMovements(ctx context.Context, page pagination.Params, filter MovementFilters) (MovementPage, error) {
	order := movementOrder
	if filter.Oldest {
		order = movementOrderOldest
	}
	args := movementFilterArgs(filter)
	// One predicate feeds both counts: total keeps paging on ledger rows while
	// op_total collapses each batch (and each legacy unbatched row) into one
	// operation.
	var total, operationTotal int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(DISTINCT COALESCE(sm.batch_id, sm.id))`+movementSource, args...).Scan(&total, &operationTotal); err != nil {
		return MovementPage{}, err
	}
	query := movementSelection + movementSource + order + fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	rows, err := s.db.QueryContext(ctx, query, append(args, page.PageSize, page.Offset())...)
	if err != nil {
		return MovementPage{}, err
	}
	list, err := scanMovementRows(rows)
	if err != nil {
		return MovementPage{}, err
	}
	return MovementPage{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total, OperationTotal: operationTotal}, nil
}

func (s *Store) GetRecentMovements(ctx context.Context, limit int, operatorID string) ([]MovementOperation, error) {
	page := pagination.Params{Page: 1, PageSize: limit}
	args := movementFilterArgs(MovementFilters{OperatorID: operatorID})
	query := movementSelection + movementSource + movementOrder + fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, page.PageSize, page.Offset())
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return scanMovementRows(rows)
}

// SeedDemoData inserts the optional development catalog without resetting data.
func (s *Store) SeedDemoData(ctx context.Context) error {
	if err := seedDemoCatalog(ctx, s.db, nowUTC()); err != nil {
		return fmt.Errorf("seed demo inventory: %w", err)
	}
	return nil
}

func nowUTC() time.Time { return time.Now().UTC() }

func newID() uuid.UUID { return uuid.New() }

// recordMovementBatch owns the transaction: reserve or replay the idempotency
// key, run the application under locks, append the complete ledger, then commit.
func (s *Store) recordMovementBatch(ctx context.Context, request models.MovementBatchRequest, requestHash, subject string, prepare func(movementBatchTx) ([]movementRow, error)) (models.MovementBatch, error) {
	batchID := uuid.New()
	createdAt := nowUTC()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.MovementBatch{}, err
	}
	defer func() { _ = tx.Rollback() }()
	insertedID := uuid.Nil
	err = tx.QueryRowContext(ctx, `
		INSERT INTO inventory_movement_batches(id,request_id,request_hash,action,operator_id,created_at)
		VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(request_id) DO NOTHING RETURNING id`, batchID, request.RequestID, requestHash, request.Action, subject, createdAt).Scan(&insertedID)
	if errors.Is(err, sql.ErrNoRows) {
		_ = tx.Rollback()
		return s.existingBatch(ctx, request.RequestID, requestHash, subject)
	}
	if err != nil {
		return models.MovementBatch{}, err
	}

	rows, err := prepare(sqlMovementBatchTx{tx: tx})
	if err != nil {
		return models.MovementBatch{}, err
	}

	// operator_name keeps the name as of this write. Reads join the current
	// name from fryto_access_subjects, so later renames still apply.
	var operatorName string
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(display_name,'') FROM fryto_access_subjects WHERE subject_id=$1`, subject).Scan(&operatorName)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return models.MovementBatch{}, err
	}

	result := models.MovementBatch{ID: batchID, RequestID: request.RequestID, Action: request.Action, CreatedAt: createdAt, Movements: make([]models.StockMovement, 0, len(rows))}
	ref := batchID.String()
	for _, row := range rows {
		movement := models.StockMovement{ID: newID(), ItemID: row.itemID, LocationID: row.locationID, MovementType: row.typeName, Quantity: row.quantity, ReferenceID: &ref, BatchID: &batchID, OperatorID: subject, OperatorName: operatorName, Notes: row.notes, ReasonCode: row.reasonCode, CreatedAt: createdAt}
		_, err := tx.ExecContext(ctx, `INSERT INTO stock_movements(id,item_id,location_id,movement_type,quantity,reference_id,batch_id,operator_id,operator_name,notes,reason_code,created_at)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, movement.ID, movement.ItemID, movement.LocationID, movement.MovementType, movement.Quantity, movement.ReferenceID, movement.BatchID, movement.OperatorID, movement.OperatorName, movement.Notes, movement.ReasonCode, movement.CreatedAt)
		if err != nil {
			return models.MovementBatch{}, err
		}
		result.Movements = append(result.Movements, movement)
	}
	if err := tx.Commit(); err != nil {
		return models.MovementBatch{}, err
	}
	return result, nil
}

func (s *Store) existingBatch(ctx context.Context, requestID uuid.UUID, requestHash, subject string) (models.MovementBatch, error) {
	var result models.MovementBatch
	var oldHash, oldSubject string
	err := s.db.QueryRowContext(ctx, `SELECT id,request_id,request_hash,action,operator_id,created_at FROM inventory_movement_batches WHERE request_id=$1`, requestID).Scan(&result.ID, &result.RequestID, &oldHash, &result.Action, &oldSubject, &result.CreatedAt)
	if err != nil {
		return models.MovementBatch{}, err
	}
	if oldHash != requestHash || oldSubject != subject {
		return models.MovementBatch{}, fmt.Errorf("%w: request_id was already used for a different operation", ErrConflict)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT sm.id,sm.item_id,sm.location_id,sm.movement_type,sm.quantity::float8,sm.reference_id,sm.batch_id,sm.operator_id,COALESCE(fas.display_name, CASE WHEN sm.operator_name <> sm.operator_id THEN sm.operator_name END, ''),sm.notes,sm.reason_code,sm.created_at FROM stock_movements sm LEFT JOIN fryto_access_subjects fas ON fas.subject_id=sm.operator_id WHERE sm.batch_id=$1 ORDER BY sm.created_at,sm.id`, result.ID)
	if err != nil {
		return models.MovementBatch{}, err
	}
	defer func() { _ = rows.Close() }()
	result.Movements = make([]models.StockMovement, 0)
	for rows.Next() {
		var movement models.StockMovement
		if err := rows.Scan(&movement.ID, &movement.ItemID, &movement.LocationID, &movement.MovementType, &movement.Quantity, &movement.ReferenceID, &movement.BatchID, &movement.OperatorID, &movement.OperatorName, &movement.Notes, &movement.ReasonCode, &movement.CreatedAt); err != nil {
			return models.MovementBatch{}, err
		}
		result.Movements = append(result.Movements, movement)
	}
	return result, rows.Err()
}

type sqlMovementBatchTx struct{ tx *sql.Tx }

func (t sqlMovementBatchTx) lockItems(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	if err := lockItems(ctx, t.tx, ids); err != nil {
		return nil, err
	}
	items := make(map[uuid.UUID]string, len(ids))
	for _, id := range ids {
		var requirement string
		if err := t.tx.QueryRowContext(ctx, `SELECT storage_requirement FROM items i JOIN categories c ON c.id=i.category_id WHERE i.id=$1 AND i.is_active AND c.is_active FOR UPDATE OF i`, id).Scan(&requirement); errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		} else if err != nil {
			return nil, err
		}
		items[id] = requirement
	}
	return items, nil
}

func (t sqlMovementBatchTx) lockLocations(ctx context.Context, ids []uuid.UUID) error {
	return lockLocations(ctx, t.tx, ids)
}

func (t sqlMovementBatchTx) balance(ctx context.Context, itemID, locationID uuid.UUID) (float64, error) {
	var balance float64
	err := t.tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(quantity),0)::float8 FROM stock_movements WHERE item_id=$1 AND location_id=$2`, itemID, locationID).Scan(&balance)
	return balance, err
}

func (t sqlMovementBatchTx) location(ctx context.Context, locationID uuid.UUID) (movementLocation, error) {
	var location movementLocation
	var capability sql.NullString
	err := t.tx.QueryRowContext(ctx, `SELECT is_active,storage_capability FROM locations WHERE id=$1`, locationID).Scan(&location.active, &capability)
	if errors.Is(err, sql.ErrNoRows) {
		return movementLocation{}, ErrNotFound
	}
	if err != nil {
		return movementLocation{}, err
	}
	location.capability = capability.String
	return location, nil
}

func lockLocations(ctx context.Context, tx *sql.Tx, ids []uuid.UUID) error {
	for _, id := range ids {
		var locked uuid.UUID
		err := tx.QueryRowContext(ctx, `SELECT id FROM locations WHERE id=$1 FOR UPDATE`, id).Scan(&locked)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func lockItems(ctx context.Context, tx *sql.Tx, ids []uuid.UUID) error {
	for _, id := range ids {
		var locked uuid.UUID
		err := tx.QueryRowContext(ctx, `SELECT id FROM items WHERE id=$1 FOR UPDATE`, id).Scan(&locked)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// MovementSummaryBucket counts the operations that started in one time bucket.
// An operation is a whole workflow (a batch), so a receipt of five items counts
// once. Adjustments are included; callers decide whether to chart them.
type MovementSummaryBucket struct {
	Start    time.Time `json:"start"`
	Intake   int       `json:"intake"`
	Transfer int       `json:"transfer"`
	Usage    int       `json:"usage"`
	Waste    int       `json:"waste"`
	Adjust   int       `json:"adjust"`
}

type MovementSummary struct {
	Interval string                  `json:"interval"`
	Timezone string                  `json:"timezone"`
	Buckets  []MovementSummaryBucket `json:"buckets"`
}

type MovementSummaryFilters struct {
	From       time.Time
	To         time.Time
	Interval   string
	Timezone   string
	OperatorID string
}

const (
	summaryIntervalDay   = "day"
	summaryIntervalHours = "3h"
)

// GetMovementSummary counts operations per kind and bucket entirely in the
// database, so reports stay correct however long the ledger grows. Buckets are
// cut on the wall clock of the requested timezone; empty buckets are omitted.
// MovementOperator is a person who has recorded ledger rows, with the name the
// ledger shows for them.
type MovementOperator struct {
	OperatorID   string `json:"operator_id"`
	OperatorName string `json:"operator_name"`
}

// GetMovementOperators lists distinct operators from the ledger. A non-empty
// operatorID narrows the list to that operator and is how staff see only
// themselves.
func (s *Store) GetMovementOperators(ctx context.Context, page pagination.Params, operatorID string) (pagination.Result[MovementOperator], error) {
	const source = ` FROM (
		SELECT DISTINCT ON (sm.operator_id) sm.operator_id,
		       COALESCE(fas.display_name, CASE WHEN sm.operator_name <> sm.operator_id THEN sm.operator_name END, '') AS operator_name
		FROM stock_movements sm LEFT JOIN fryto_access_subjects fas ON fas.subject_id=sm.operator_id
		WHERE sm.movement_type <> 'TRANSFER_IN' AND ($1::text = '' OR sm.operator_id=$1)
		ORDER BY sm.operator_id, sm.created_at DESC, sm.id DESC
	) operators`
	rows, total, err := s.pageRows(ctx, page, `SELECT operator_id, operator_name`, source, ` ORDER BY operator_name, operator_id`, operatorID)
	if err != nil {
		return pagination.Result[MovementOperator]{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]MovementOperator, 0)
	for rows.Next() {
		var item MovementOperator
		if err := rows.Scan(&item.OperatorID, &item.OperatorName); err != nil {
			return pagination.Result[MovementOperator]{}, err
		}
		list = append(list, item)
	}
	return pagination.Result[MovementOperator]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total}, rows.Err()
}

func (s *Store) GetMovementSummary(ctx context.Context, filter MovementSummaryFilters) (MovementSummary, error) {
	rows, err := s.db.QueryContext(ctx, `
		WITH ops AS (
			SELECT COALESCE(sm.batch_id, sm.id) AS op_id,
			       CASE sm.movement_type
			         WHEN 'INBOUND' THEN 'intake'
			         WHEN 'TRANSFER_OUT' THEN 'transfer'
			         WHEN 'OUTBOUND' THEN 'usage'
			         WHEN 'CONSUME' THEN 'usage'
			         WHEN 'WASTE' THEN 'waste'
			         WHEN 'ADJUSTMENT' THEN 'adjust'
			       END AS kind,
			       sm.created_at AT TIME ZONE $3::text AS local_at
			FROM stock_movements sm
			WHERE sm.created_at >= $1 AND sm.created_at < $2
			  AND ($4::text = '' OR sm.operator_id = $4)
		)
		SELECT (CASE WHEN $5::text = 'day' THEN date_trunc('day', local_at)
		             ELSE date_trunc('day', local_at) + floor(extract(hour FROM local_at) / 3) * interval '3 hours'
		        END) AT TIME ZONE $3::text AS bucket_start,
		       kind, COUNT(DISTINCT op_id)
		FROM ops WHERE kind IS NOT NULL
		GROUP BY 1, 2 ORDER BY 1`,
		filter.From, filter.To, filter.Timezone, filter.OperatorID, filter.Interval)
	if err != nil {
		return MovementSummary{}, err
	}
	defer func() { _ = rows.Close() }()
	summary := MovementSummary{Interval: filter.Interval, Timezone: filter.Timezone, Buckets: []MovementSummaryBucket{}}
	for rows.Next() {
		var start time.Time
		var kind string
		var count int
		if err := rows.Scan(&start, &kind, &count); err != nil {
			return MovementSummary{}, err
		}
		last := len(summary.Buckets) - 1
		if last < 0 || !summary.Buckets[last].Start.Equal(start) {
			summary.Buckets = append(summary.Buckets, MovementSummaryBucket{Start: start})
			last++
		}
		bucket := &summary.Buckets[last]
		switch kind {
		case "intake":
			bucket.Intake = count
		case "transfer":
			bucket.Transfer = count
		case "usage":
			bucket.Usage = count
		case "waste":
			bucket.Waste = count
		case "adjust":
			bucket.Adjust = count
		}
	}
	return summary, rows.Err()
}
