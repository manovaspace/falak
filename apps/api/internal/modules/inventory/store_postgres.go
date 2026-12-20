package inventory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PostgresStore is the Store implementation. Every SQL statement, transaction,
// and row lock the inventory module uses lives in the store_*.go files.
type PostgresStore struct {
	db       *sql.DB
	queries  *sqlcgen.Queries
	identity Identity
	// sites reads and validates organization sites through the structure port
	// without querying structure tables directly (ADR-052).
	sites SiteReader
	// suppliers reads the parties directory for a receive's supplier (ADR-052).
	suppliers SupplierDirectory
	// limits refuses a write the organization's plan has no room for. nil
	// admits every write; the production wiring always sets it (WithLimits).
	limits planlimits.Limits
}

func NewPostgresStore(db *sql.DB, identityClient Identity) *PostgresStore {
	return &PostgresStore{db: db, queries: sqlcgen.New(db), identity: identityClient}
}

// WithLimits sets the plan limit port the item writes check. It returns the
// store so the wiring reads in one expression.
func (s *PostgresStore) WithLimits(limits planlimits.Limits) *PostgresStore {
	s.limits = limits
	return s
}

// WithSites wires the structure site port for location validation and demo seeding.
func (s *PostgresStore) WithSites(sites SiteReader) *PostgresStore {
	s.sites = sites
	return s
}

// orgID is the request's organization. Every inventory read and write is
// scoped to it; callers reach the store through an authenticated request or a
// seed command that put the organization in context.
func orgID(ctx context.Context) uuid.UUID { return tenancy.MustOrg(ctx) }

func orgArg(ctx context.Context) uuid.UUID {
	return tenancy.MustOrg(ctx)
}

// inventoryBalancesCTE and stock severity predicates are shared by paged
// balance reads and dashboard counts so alert totals match the Alerts screen.
const inventoryBalancesCTE = `WITH balances AS (
	SELECT i.id AS item_id, l.id AS location_id, i.sku, l.path,
	       i.name_fa AS item_name_fa, i.name_en AS item_name_en, i.unit,
	       COALESCE(ils.min_threshold, i.min_threshold) AS min_threshold,
	       COALESCE(ils.warn_threshold, i.warn_threshold) AS warn_threshold,
	       COALESCE(ils.target_stock, i.target_stock) AS target_stock,
	       COALESCE(sb.quantity, 0)::float8 AS current_stock,
	       CASE
	         WHEN COALESCE(sb.quantity, 0) < 0 THEN 'NEGATIVE_STOCK'
	         WHEN COALESCE(sb.quantity, 0) = 0 THEN 'OUT_OF_STOCK'
	         WHEN COALESCE(sb.quantity, 0) <= COALESCE(ils.min_threshold, i.min_threshold) THEN 'LOW_STOCK'
	         ELSE 'NORMAL'
	       END AS stock_status,
	       sb.last_movement_at AS last_movement_at
	FROM inventory.items i CROSS JOIN inventory.locations l
	LEFT JOIN inventory.item_location_settings ils ON ils.item_id=i.id AND ils.location_id=l.id AND ils.org_id=$1
	LEFT JOIN inventory.stock_balances sb ON sb.org_id=$1 AND sb.item_id=i.id AND sb.location_id=l.id
	WHERE i.org_id=$1 AND l.org_id=$1 AND i.is_active AND l.is_active
	  AND ($2::text = '' OR i.sku ILIKE $2 OR i.name_fa ILIKE $2 OR i.name_en ILIKE $2 OR l.code ILIKE $2 OR l.name_fa ILIKE $2 OR l.name_en ILIKE $2)
	  AND ($3::uuid IS NULL OR i.id=$3) AND ($4::uuid IS NULL OR l.id=$4)
	  AND ($5::boolean = false OR sb.item_id IS NOT NULL)
	  AND ($6::uuid[] IS NULL OR l.id = ANY($6::uuid[]))
)`

const criticalStockPredicate = `current_stock <= min_threshold`
const approachingStockPredicate = `current_stock > min_threshold AND warn_threshold IS NOT NULL AND current_stock <= warn_threshold`

// itemSearchRank orders the item browser: a prefix hit beats a substring hit,
// which beats a fuzzy trigram hit. Non-item (category) matches fall to the last
// rank. The search predicate keeps the same term in $2.
const itemSearchRank = `CASE
  WHEN search_norm(i.name_fa) LIKE search_norm($2) || '%'
    OR search_norm(i.name_en) LIKE search_norm($2) || '%'
    OR search_norm(i.sku) LIKE search_norm($2) || '%' THEN 0
  WHEN search_norm(i.name_fa) LIKE '%' || search_norm($2) || '%'
    OR search_norm(i.name_en) LIKE '%' || search_norm($2) || '%'
    OR search_norm(i.sku) LIKE '%' || search_norm($2) || '%' THEN 1
  ELSE 2
END`

// pageRows shares the fixed FROM/WHERE clause between count and row queries.
// SQL fragments come only from module constants; request values are bound args.
// The organization is always the first bound argument ($1) so each source can
// filter on it without duplicating the positional numbering.
func (s *PostgresStore) pageRows(ctx context.Context, page pagination.Params, orgID uuid.UUID, selection, source, order string, args ...any) (*sql.Rows, int, error) {
	args = append([]any{orgID}, args...)
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+source, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := selection + source + order + fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, page.PageSize, page.Offset())
	rows, err := s.db.QueryContext(ctx, query, args...)
	return rows, total, err
}

// stockLocationArg binds the stock location ($10) of the item list: LocationID
// when set, else StockLocationID, else NULL for no stock location.
func stockLocationArg(filter ItemFilters) any {
	if filter.LocationID != nil {
		return *filter.LocationID
	}
	if filter.StockLocationID != nil {
		return *filter.StockLocationID
	}
	return nil
}

// locationFilterArg binds the allowed-location list. NULL means no
// restriction; an empty list with the flag set matches no rows.
func locationFilterArg(restrict bool, ids []uuid.UUID) any {
	if !restrict {
		return nil
	}
	if ids == nil {
		return []uuid.UUID{}
	}
	return ids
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

// idListArg binds an id filter. NULL means no restriction; a nil list is the
// absent filter.
func idListArg(ids []uuid.UUID) any {
	if ids == nil {
		return nil
	}
	return ids
}

func (s *PostgresStore) GetCategories(ctx context.Context, page pagination.Params, filter CategoryFilters) (pagination.Result[models.Category], error) {
	const source = ` FROM inventory.categories WHERE org_id=$1 AND ($2::boolean IS NULL OR is_active=$2)
	  AND ($3::text = '' OR
	    search_norm(name_fa) LIKE '%' || search_norm($3) || '%' OR
	    search_norm(name_en) LIKE '%' || search_norm($3) || '%' OR
	    search_norm(slug) LIKE '%' || search_norm($3) || '%')
	  AND ($4::uuid[] IS NULL OR id = ANY($4::uuid[]))`
	rows, total, err := s.pageRows(ctx, page, orgID(ctx), `
		SELECT id, parent_id, slug, name_fa, name_en, icon, sort_order,
		       path::text, depth, is_active, created_at`, source, ` ORDER BY path, sort_order, id`, filter.IsActive, escapeSearch(filter.Q), idListArg(filter.IDs))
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

// locationStockedItems counts the distinct items whose balance in the location
// is non-zero, read from the balance table, so an item that nets to zero no
// longer counts as stock.
// $5 limits the counts to the caller's allowed locations; NULL counts every
// location.
const locationStockedItems = ` LEFT JOIN (
	SELECT sb.location_id, COUNT(*) AS item_count
	FROM inventory.stock_balances sb
	WHERE sb.org_id=$1 AND sb.quantity <> 0 AND ($5::uuid[] IS NULL OR sb.location_id = ANY($5::uuid[]))
	GROUP BY sb.location_id
) li ON li.location_id=l.id`

const locationListSource = ` FROM inventory.locations l` + locationStockedItems + `
	WHERE l.org_id=$1 AND ($2::boolean IS NULL OR l.is_active=$2)
	  AND ($3::text = '' OR
	    search_norm(l.name_fa) LIKE '%' || search_norm($3) || '%' OR
	    search_norm(l.name_en) LIKE '%' || search_norm($3) || '%' OR
	    search_norm(l.code) LIKE '%' || search_norm($3) || '%')
	  AND ($4::uuid[] IS NULL OR l.id = ANY($4::uuid[]))
	  AND ($6::uuid IS NULL OR l.site_id=$6)`

const locationListSelection = `
	SELECT l.id, l.site_id, l.parent_id, l.code, l.name_fa, l.name_en, l.type, l.path::text,
	       l.is_active, l.is_facility, l.zone_slug, l.class_slug,
	       l.storage_capability, nlevel(l.path)-1, l.created_at, l.updated_at,
	       COALESCE(li.item_count, 0)`

// locationOrder maps the accepted sort values; anything else keeps the tree
// order. Every branch ends with l.id so a page never repeats or skips a row.
func locationOrder(filter LocationFilters) string {
	switch filter.Sort {
	case "name_asc":
		return ` ORDER BY search_norm(l.name_fa), l.id`
	case "name_desc":
		return ` ORDER BY search_norm(l.name_fa) DESC, l.id DESC`
	case "items_desc":
		return ` ORDER BY COALESCE(li.item_count, 0) DESC, l.id DESC`
	case "items_asc":
		return ` ORDER BY COALESCE(li.item_count, 0) ASC, l.id ASC`
	default:
		return ` ORDER BY l.path, l.id`
	}
}

// stockVisibleAt reports whether the caller's stock scope covers a location.
func stockVisibleAt(scope StockScope, locationID uuid.UUID) bool {
	if !scope.Visible {
		return false
	}
	if !scope.RestrictLocations {
		return true
	}
	for _, allowed := range scope.AllowedLocations {
		if allowed == locationID {
			return true
		}
	}
	return false
}

func (s *PostgresStore) GetLocations(ctx context.Context, page pagination.Params, filter LocationFilters) (pagination.Result[models.Location], error) {
	rows, total, err := s.pageRows(ctx, page, orgID(ctx), locationListSelection, locationListSource, locationOrder(filter),
		filter.IsActive, escapeSearch(filter.Q), idListArg(filter.IDs), locationFilterArg(filter.Stock.RestrictLocations, filter.Stock.AllowedLocations), nullableUUIDArg(filter.SiteID))
	if err != nil {
		return pagination.Result[models.Location]{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]models.Location, 0)
	for rows.Next() {
		var item models.Location
		var itemCount int
		if err := rows.Scan(&item.ID, &item.SiteID, &item.ParentID, &item.Code, &item.NameFA, &item.NameEN, &item.Type, &item.Path, &item.IsActive, &item.IsFacility, &item.ZoneSlug, &item.ClassSlug, &item.StorageCapability, &item.Depth, &item.CreatedAt, &item.UpdatedAt, &itemCount); err != nil {
			return pagination.Result[models.Location]{}, err
		}
		if stockVisibleAt(filter.Stock, item.ID) {
			item.ItemCount = &itemCount
		}
		list = append(list, item)
	}
	return pagination.Result[models.Location]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total}, rows.Err()
}

// itemStockJoin totals an item's balance quantity across active locations, the
// same sum the balances endpoint reports for each location.
const itemStockJoin = ` LEFT JOIN (
	SELECT sb.item_id, SUM(sb.quantity)::float8 AS total_stock
	FROM inventory.stock_balances sb JOIN inventory.locations l ON l.id=sb.location_id AND l.is_active AND l.org_id=$1
	WHERE sb.org_id=$1
	GROUP BY sb.item_id
) s ON s.item_id=i.id`

// Item-level status compares the catalog total with the item's own minimum,
// which is the rule the inventory screen used before lists moved to the API.
// item_location_settings overrides stay in the per-location balances endpoint
// and never inflate the item-level bar.
const itemTotalStock = `COALESCE(s.total_stock, 0)`
const itemMinThreshold = `i.min_threshold`
const itemLowPredicate = itemTotalStock + ` > 0 AND ` + itemTotalStock + ` <= ` + itemMinThreshold
const itemOutPredicate = itemTotalStock + ` <= 0`

// itemStatusPredicate binds the status filter as $7. Item-level status is
// derived from the whole catalog row, so a filtered page is not a filtered
// page-local list.
const itemStatusPredicate = ` AND ($7::text = '' OR $7 = 'all'
	OR ($7 = 'out' AND ` + itemOutPredicate + `)
	OR ($7 = 'low' AND ` + itemLowPredicate + `))`

// itemListSource is shared by the page and its status counts so the chip
// numbers count exactly the rows the list can show.
const itemListFrom = ` FROM inventory.items i JOIN inventory.categories c ON c.id=i.category_id` + itemStockJoin

const itemListWhere = `
	WHERE i.org_id=$1 AND c.org_id=$1 AND ($2::text = '' OR
	  search_norm(i.sku) LIKE '%' || search_norm($2) || '%' OR
	  search_norm(i.name_fa) LIKE '%' || search_norm($2) || '%' OR
	  search_norm(i.name_en) LIKE '%' || search_norm($2) || '%' OR
	  search_norm(c.name_fa) LIKE '%' || search_norm($2) || '%' OR
	  search_norm(c.name_en) LIKE '%' || search_norm($2) || '%' OR
	  (search_norm(i.sku) % search_norm($2) AND similarity(search_norm(i.sku), search_norm($2)) > 0.3) OR
	  (search_norm(i.name_fa) % search_norm($2) AND similarity(search_norm(i.name_fa), search_norm($2)) > 0.3) OR
	  (search_norm(i.name_en) % search_norm($2) AND similarity(search_norm(i.name_en), search_norm($2)) > 0.3))
	AND ($3::uuid IS NULL OR i.category_id IN (
	       SELECT sc.id FROM inventory.categories sc JOIN inventory.categories root ON root.id=$3
	       WHERE sc.org_id=$1 AND root.org_id=$1 AND sc.path <@ root.path)) AND ($4::boolean IS NULL OR i.is_active=$4)
	AND ($5::uuid IS NULL OR EXISTS (SELECT 1 FROM inventory.stock_balances sb WHERE sb.org_id=$1 AND sb.item_id=i.id AND sb.location_id=$5))
	AND ($6::uuid[] IS NULL OR i.id = ANY($6::uuid[]))`

// itemListSource is shared by the status counts, which stay on the unscoped
// total so the chips do not move with the caller's stock scope.
const itemListSource = itemListFrom + itemListWhere

// itemScopedStockJoin totals an item over the stock the caller may read: active
// locations only, as itemStockJoin does, narrowed to the effective stock location
// ($10: location_id when set, else stock_location_id) and to the allowed locations
// ($8, NULL when unrestricted). The item_location_settings row at the stock
// location supplies that location's minimum; it is absent without a stock location.
// $5 is the row filter only and is not used here.
const itemScopedStockJoin = ` LEFT JOIN LATERAL (
	SELECT SUM(sb.quantity)::float8 AS total_stock
	FROM inventory.stock_balances sb JOIN inventory.locations sl ON sl.id=sb.location_id AND sl.is_active AND sl.org_id=$1
	WHERE sb.org_id=$1 AND sb.item_id=i.id
	  AND ($10::uuid IS NULL OR sb.location_id=$10)
	  AND ($8::uuid[] IS NULL OR sb.location_id = ANY($8::uuid[]))
) st ON TRUE
LEFT JOIN inventory.item_location_settings ils ON ils.org_id=$1 AND ils.item_id=i.id AND ils.location_id=$10`

// itemScopedStockSelection adds current_stock and stock_status. The status uses
// the same rule as the balances endpoint: NEGATIVE_STOCK below zero, OUT_OF_STOCK
// at zero, LOW_STOCK at or below the minimum, NORMAL otherwise.
const itemScopedStockSelection = `,
	COALESCE(st.total_stock, 0),
	CASE
	  WHEN COALESCE(st.total_stock, 0) < 0 THEN 'NEGATIVE_STOCK'
	  WHEN COALESCE(st.total_stock, 0) = 0 THEN 'OUT_OF_STOCK'
	  WHEN COALESCE(st.total_stock, 0) <= COALESCE(ils.min_threshold, i.min_threshold) THEN 'LOW_STOCK'
	  ELSE 'NORMAL'
	END`

// itemInStockPredicate binds the in_stock flag as $9. A negative balance counts,
// so a shortfall stays on the location page.
const itemInStockPredicate = ` AND ($9::boolean = false OR COALESCE(st.total_stock, 0) <> 0)`

const itemListSelection = `
	SELECT i.id, i.category_id, c.slug, i.sku, i.name_fa, i.name_en, i.unit,
	       i.min_threshold, i.warn_threshold, i.target_stock, i.storage_requirement,
	       i.image_slug, i.glyph, i.color, i.is_active, i.created_at, i.updated_at, i.extras`

// itemOrder maps the accepted sort values. An explicit sort replaces the
// search rank the catalog uses by default, because the caller asked for that
// key. Every branch ends with i.id so a page never repeats or skips a row.
func itemOrder(filter ItemFilters) string {
	switch filter.Sort {
	case "name_asc":
		return ` ORDER BY search_norm(i.name_fa), i.id`
	case "name_desc":
		return ` ORDER BY search_norm(i.name_fa) DESC, i.id DESC`
	case "stock_desc":
		return ` ORDER BY COALESCE(st.total_stock, 0) DESC, search_norm(i.name_fa), i.id`
	case "stock_asc":
		return ` ORDER BY COALESCE(st.total_stock, 0) ASC, search_norm(i.name_fa), i.id`
	}
	if filter.Q != "" {
		return ` ORDER BY ` + itemSearchRank + `, i.sku, i.id`
	}
	return ` ORDER BY i.sku, i.id`
}

// itemStatusCounts applies the list filters except status, so the chips keep
// their totals while a status filter is selected.
func (s *PostgresStore) itemStatusCounts(ctx context.Context, filter ItemFilters) (ItemStatusCounts, error) {
	var counts ItemStatusCounts
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*),
		COUNT(*) FILTER (WHERE `+itemOutPredicate+`),
		COUNT(*) FILTER (WHERE `+itemLowPredicate+`)
		`+itemListSource, orgID(ctx), escapeSearch(filter.Q), filter.CategoryID, filter.IsActive, filter.LocationID, idListArg(filter.IDs)).Scan(&counts.All, &counts.Out, &counts.Low)
	return counts, err
}

func (s *PostgresStore) GetItems(ctx context.Context, page pagination.Params, filter ItemFilters) (ItemPage, error) {
	source := itemListFrom + itemScopedStockJoin + itemListWhere + itemStatusPredicate + itemInStockPredicate
	rows, total, err := s.pageRows(ctx, page, orgID(ctx), itemListSelection+itemScopedStockSelection, source, itemOrder(filter),
		escapeSearch(filter.Q), filter.CategoryID, filter.IsActive, filter.LocationID, idListArg(filter.IDs), filter.Status,
		locationFilterArg(filter.Stock.RestrictLocations, filter.Stock.AllowedLocations), filter.InStock, stockLocationArg(filter))
	if err != nil {
		return ItemPage{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]models.Item, 0)
	for rows.Next() {
		var item models.Item
		var extras json.RawMessage
		var currentStock float64
		var stockStatus string
		if err := rows.Scan(&item.ID, &item.CategoryID, &item.CategorySlug, &item.SKU, &item.NameFA, &item.NameEN, &item.Unit, &item.MinThreshold, &item.WarnThreshold, &item.TargetStock, &item.StorageRequirement, &item.ImageSlug, &item.Glyph, &item.Color, &item.IsActive, &item.CreatedAt, &item.UpdatedAt, &extras, &currentStock, &stockStatus); err != nil {
			return ItemPage{}, err
		}
		if item.Extras, err = decodeExtras(extras); err != nil {
			return ItemPage{}, err
		}
		if filter.Stock.Visible {
			item.CurrentStock = &currentStock
			item.StockStatus = &stockStatus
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

func (s *PostgresStore) GetLocationSettings(ctx context.Context, page pagination.Params, filter LocationSettingsFilters) (pagination.Result[models.ItemLocationSettings], error) {
	const source = ` FROM inventory.item_location_settings WHERE org_id=$1 AND ($2::uuid IS NULL OR item_id=$2) AND ($3::uuid IS NULL OR location_id=$3)
		AND ($4::uuid[] IS NULL OR location_id = ANY($4::uuid[]))`
	rows, total, err := s.pageRows(ctx, page, orgID(ctx), `
		SELECT id, item_id, location_id, min_threshold, warn_threshold, target_stock,
		       created_at, updated_at`, source, ` ORDER BY item_id, location_id, id`, filter.ItemID, filter.LocationID, locationFilterArg(filter.RestrictLocations, filter.AllowedLocations))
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

// ItemLogoOrg returns the organization that owns the item using slug as its
// logo. It lets item logos keep serving legacy shared keys while the new key
// is scoped by organization. The row lookup is the authorization check: a
// request's organization only sees a legacy logo when that organization owns
// an item with this slug.
func (s *PostgresStore) ItemLogoOrg(ctx context.Context, slug string) (uuid.UUID, bool, error) {
	if requested, ok := tenancy.OrgFrom(ctx); ok {
		var found bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.items WHERE org_id=$1 AND image_slug=$2)`, requested, slug).Scan(&found); err != nil {
			return uuid.Nil, false, err
		}
		if found {
			return requested, true, nil
		}
		return uuid.Nil, false, nil
	}
	var owner uuid.NullUUID
	err := s.db.QueryRowContext(ctx, `SELECT inventory.item_logo_org($1)`, slug).Scan(&owner)
	if err != nil {
		return uuid.Nil, false, err
	}
	if !owner.Valid {
		return uuid.Nil, false, nil
	}
	return owner.UUID, true, nil
}

// LocationExists reports whether a location belongs to the request's
// organization. The identity module uses it to validate a scoped role
// assignment without reading inventory tables.
func nullableUUIDArg(id *uuid.UUID) any {
	if id == nil {
		return nil
	}
	return *id
}

func (s *PostgresStore) LocationExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.locations WHERE id=$1 AND org_id=$2)`, id, orgID(ctx)).Scan(&exists)
	return exists, err
}

// LocationSite resolves the owning site id of one location for structure's
// SiteOfLocation containment port (ADR-052 / ADR-080).
func (s *PostgresStore) LocationSite(ctx context.Context, id uuid.UUID) (uuid.UUID, bool, error) {
	var siteID uuid.UUID
	err := s.db.QueryRowContext(ctx, `SELECT site_id FROM inventory.locations WHERE id=$1 AND org_id=$2`, id, orgID(ctx)).Scan(&siteID)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	return siteID, true, nil
}

// LocationsBySite returns all location ids belonging to siteID in the request's
// organization for scope containment (IAM §6).
func (s *PostgresStore) LocationsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM inventory.locations WHERE org_id=$1 AND site_id=$2 ORDER BY id`, orgID(ctx), siteID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// HasActiveLocationsForSite answers structure's deactivation guard without
// exposing inventory SQL to structure (ADR-052).
func (s *PostgresStore) HasActiveLocationsForSite(ctx context.Context, siteID uuid.UUID) (bool, error) {
	var exists bool
	err := database.Conn(ctx, s.db).QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.locations WHERE org_id=$1 AND site_id=$2 AND is_active)`, orgID(ctx), siteID).Scan(&exists)
	return exists, err
}

// SeedDemoData inserts the optional development catalog without resetting data.
func (s *PostgresStore) SeedDemoData(ctx context.Context) error {
	return s.SeedDemoDataAt(ctx, nowUTC())
}

// SeedDemoDataAt inserts the optional development catalog anchored at anchor.
func (s *PostgresStore) SeedDemoDataAt(ctx context.Context, anchor time.Time) error {
	if anchor.IsZero() {
		anchor = nowUTC()
	}
	if err := seedDemoCatalogWithSites(ctx, s.db, s.sites, anchor.UTC()); err != nil {
		return fmt.Errorf("seed demo inventory: %w", err)
	}
	return nil
}

func nowUTC() time.Time { return time.Now().UTC() }

func newID() uuid.UUID { return uuid.New() }

func parseNumeric(value string) (float64, error) {
	number, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("parse numeric %q: %w", value, err)
	}
	return number, nil
}

func parseNullableNumeric(value sql.NullString) (*float64, error) {
	if !value.Valid {
		return nil, nil
	}
	number, err := parseNumeric(value.String)
	if err != nil {
		return nil, err
	}
	return &number, nil
}

func pointerString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func pointerUUID(value uuid.NullUUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	return &value.UUID
}
