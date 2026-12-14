package inventory

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// stockFixture is one category with four items and three active locations.
// Totals: X 5 (low against its minimum of 6), Y 4 (normal), Z 0 (out, no
// balance rows), N -2 (negative). X has a location override at A (minimum 2),
// so it is normal at A while low overall and at B.
type stockFixture struct {
	category                   uuid.UUID
	itemX, itemY, itemZ, itemN uuid.UUID
	locA, locB, locC           uuid.UUID
}

func insertStockFixture(t *testing.T, ctx context.Context, db *sql.DB) stockFixture {
	t.Helper()
	fx := stockFixture{
		category: uuid.New(), itemX: uuid.New(), itemY: uuid.New(), itemZ: uuid.New(), itemN: uuid.New(),
		locA: uuid.New(), locB: uuid.New(), locC: uuid.New(),
	}
	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("fixture: %v", err)
		}
	}
	mustExec(`INSERT INTO categories (id,slug,name_fa,name_en,icon,sort_order,path,depth,is_active,org_id)
		VALUES ($1,'stock_fields','دسته موجودی','Stock fields','package',0,text2ltree('stock_fields'),0,TRUE,$2)`, fx.category, testOrg)
	siteID := ensureDefaultSite(t, ctx, db)
	mustExec(`INSERT INTO locations (id,site_id,code,name_fa,name_en,type,path,is_active,is_facility,zone_slug,class_slug,org_id)
		VALUES ($1,$5,'STK-A','مکان الف','Stock A','STORE',text2ltree('stk_a'),TRUE,FALSE,'inventory_storage','perishable',$4),
		       ($2,$5,'STK-B','مکان ب','Stock B','STORE',text2ltree('stk_b'),TRUE,FALSE,'inventory_storage','perishable',$4),
		       ($3,$5,'STK-C','مکان ج','Stock C','STORE',text2ltree('stk_c'),TRUE,FALSE,'inventory_storage','perishable',$4)`,
		fx.locA, fx.locB, fx.locC, testOrg, siteID)
	mustExec(`INSERT INTO items (id,category_id,sku,name_fa,name_en,unit,min_threshold,warn_threshold,target_stock,storage_requirement,is_active,org_id)
		VALUES ($1,$5,'STK-X','کالای ایکس','Stock X','kg',6,6,10,'ambient',TRUE,$6),
		       ($2,$5,'STK-Y','کالای وای','Stock Y','kg',1,2,4,'ambient',TRUE,$6),
		       ($3,$5,'STK-Z','کالای زد','Stock Z','kg',1,2,4,'ambient',TRUE,$6),
		       ($4,$5,'STK-N','کالای ان','Stock N','kg',1,2,4,'ambient',TRUE,$6)`,
		fx.itemX, fx.itemY, fx.itemZ, fx.itemN, fx.category, testOrg)
	mustExec(`INSERT INTO item_location_settings (id,item_id,location_id,min_threshold,warn_threshold,target_stock,org_id)
		VALUES ($1,$2,$3,2,3,10,$4)`, uuid.New(), fx.itemX, fx.locA, testOrg)
	insert := func(item, location uuid.UUID, quantity float64) {
		t.Helper()
		mustExec(`INSERT INTO stock_movements (id,item_id,location_id,movement_type,quantity,operator_id,operator_name,org_id)
			VALUES ($1,$2,$3,'INBOUND',$4,'fixture','Fixture Operator',$5)`, uuid.New(), item, location, quantity, testOrg)
	}
	insert(fx.itemX, fx.locA, 3)
	insert(fx.itemX, fx.locB, 2)
	insert(fx.itemY, fx.locA, 4)
	insert(fx.itemN, fx.locB, -2)
	return fx
}

// stockRows indexes an item page by item id.
func stockRows(t *testing.T, page ItemPage) map[uuid.UUID]models.Item {
	t.Helper()
	rows := make(map[uuid.UUID]models.Item, len(page.Items))
	for _, item := range page.Items {
		rows[item.ID] = item
	}
	return rows
}

func describeStock(value *float64) string {
	if value == nil {
		return "absent"
	}
	return strconv.FormatFloat(*value, 'f', -1, 64)
}

func idsOf(page ItemPage) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(page.Items))
	for _, item := range page.Items {
		ids = append(ids, item.ID)
	}
	return ids
}

func equalIDs(got []uuid.UUID, want ...uuid.UUID) bool {
	if len(got) != len(want) {
		return false
	}
	for index := range want {
		if got[index] != want[index] {
			return false
		}
	}
	return true
}

func TestItemStockFieldsTotalsLocationsAndFilters(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := testContext()
	store := newTestStore(db)
	fx := insertStockFixture(t, ctx, db)
	page := pagination.Params{Page: 1, PageSize: 20}
	active := boolPointer(true)
	visible := StockScope{Visible: true}
	base := ItemFilters{CategoryID: &fx.category, IsActive: active, Stock: visible}

	t.Run("totals across locations with statuses", func(t *testing.T) {
		result, err := store.GetItems(ctx, page, base)
		if err != nil {
			t.Fatalf("get items: %v", err)
		}
		rows := stockRows(t, result)
		want := map[uuid.UUID]struct {
			stock  float64
			status string
		}{
			fx.itemX: {5, "LOW_STOCK"},
			fx.itemY: {4, "NORMAL"},
			fx.itemZ: {0, "OUT_OF_STOCK"},
			fx.itemN: {-2, "NEGATIVE_STOCK"},
		}
		for id, expected := range want {
			row := rows[id]
			if row.CurrentStock == nil || row.StockStatus == nil {
				t.Fatalf("item %s: stock fields absent with visible scope", id)
			}
			if *row.CurrentStock != expected.stock || *row.StockStatus != expected.status {
				t.Fatalf("item %s = %v %s, want %v %s", id, *row.CurrentStock, *row.StockStatus, expected.stock, expected.status)
			}
		}
	})

	t.Run("location_id gives that location's stock and override minimum", func(t *testing.T) {
		filter := base
		filter.LocationID = &fx.locA
		result, err := store.GetItems(ctx, page, filter)
		if err != nil {
			t.Fatalf("get items at A: %v", err)
		}
		if !equalIDs(idsOf(result), fx.itemX, fx.itemY) {
			t.Fatalf("items at A = %v, want X and Y", idsOf(result))
		}
		rows := stockRows(t, result)
		if *rows[fx.itemX].CurrentStock != 3 || *rows[fx.itemX].StockStatus != "NORMAL" {
			t.Fatalf("X at A = %v %s, want 3 NORMAL against the override minimum 2", *rows[fx.itemX].CurrentStock, *rows[fx.itemX].StockStatus)
		}
		if *rows[fx.itemY].CurrentStock != 4 {
			t.Fatalf("Y at A = %v, want 4", *rows[fx.itemY].CurrentStock)
		}

		filter.LocationID = &fx.locB
		atB, err := store.GetItems(ctx, page, filter)
		if err != nil {
			t.Fatalf("get items at B: %v", err)
		}
		// The default order is by SKU: STK-N before STK-X.
		if !equalIDs(idsOf(atB), fx.itemN, fx.itemX) {
			t.Fatalf("items at B = %v, want N and X", idsOf(atB))
		}
		if rowsB := stockRows(t, atB); *rowsB[fx.itemX].CurrentStock != 2 || *rowsB[fx.itemX].StockStatus != "LOW_STOCK" {
			t.Fatalf("X at B = %v %s, want 2 LOW_STOCK", *rowsB[fx.itemX].CurrentStock, *rowsB[fx.itemX].StockStatus)
		}
	})

	t.Run("in_stock keeps non-zero totals, negative included", func(t *testing.T) {
		filter := base
		filter.InStock = true
		result, err := store.GetItems(ctx, page, filter)
		if err != nil {
			t.Fatalf("in_stock: %v", err)
		}
		if !equalIDs(idsOf(result), fx.itemN, fx.itemX, fx.itemY) {
			t.Fatalf("in_stock = %v, want N, X and Y", idsOf(result))
		}

		filter.LocationID = &fx.locB
		atB, err := store.GetItems(ctx, page, filter)
		if err != nil {
			t.Fatalf("in_stock at B: %v", err)
		}
		if !equalIDs(idsOf(atB), fx.itemN, fx.itemX) {
			t.Fatalf("in_stock at B = %v, want N and X", idsOf(atB))
		}
	})

	t.Run("stock sorts order by the scoped total", func(t *testing.T) {
		filter := base
		filter.Sort = "stock_desc"
		desc, err := store.GetItems(ctx, page, filter)
		if err != nil {
			t.Fatalf("stock_desc: %v", err)
		}
		if !equalIDs(idsOf(desc), fx.itemX, fx.itemY, fx.itemZ, fx.itemN) {
			t.Fatalf("stock_desc = %v", idsOf(desc))
		}
		filter.Sort = "stock_asc"
		asc, err := store.GetItems(ctx, page, filter)
		if err != nil {
			t.Fatalf("stock_asc: %v", err)
		}
		if !equalIDs(idsOf(asc), fx.itemN, fx.itemZ, fx.itemY, fx.itemX) {
			t.Fatalf("stock_asc = %v", idsOf(asc))
		}
	})

	t.Run("status filter and chip counts keep the unscoped rule", func(t *testing.T) {
		scoped := ItemFilters{CategoryID: &fx.category, IsActive: active, Stock: StockScope{Visible: true, RestrictLocations: true, AllowedLocations: []uuid.UUID{fx.locB}}}
		scoped.Status = "out"
		out, err := store.GetItems(ctx, page, scoped)
		if err != nil {
			t.Fatalf("status out: %v", err)
		}
		// Item-level status reads the unscoped total: Z is 0 and N is -2, so
		// both are out, while the scoped view of N would be the same.
		if !equalIDs(idsOf(out), fx.itemN, fx.itemZ) {
			t.Fatalf("status=out = %v, want N and Z in SKU order (unscoped total)", idsOf(out))
		}
		if out.StatusCounts != (ItemStatusCounts{All: 4, Low: 1, Out: 2}) {
			t.Fatalf("status counts = %+v, want the unscoped {4 1 2}", out.StatusCounts)
		}
	})

	t.Run("scoped principal sees totals over its locations only", func(t *testing.T) {
		scoped := ItemFilters{CategoryID: &fx.category, IsActive: active, Stock: StockScope{Visible: true, RestrictLocations: true, AllowedLocations: []uuid.UUID{fx.locB}}}
		result, err := store.GetItems(ctx, page, scoped)
		if err != nil {
			t.Fatalf("scoped items: %v", err)
		}
		rows := stockRows(t, result)
		if *rows[fx.itemX].CurrentStock != 2 || *rows[fx.itemX].StockStatus != "LOW_STOCK" {
			t.Fatalf("scoped X = %v %s, want 2 LOW_STOCK (B only)", *rows[fx.itemX].CurrentStock, *rows[fx.itemX].StockStatus)
		}
		if *rows[fx.itemY].CurrentStock != 0 || *rows[fx.itemY].StockStatus != "OUT_OF_STOCK" {
			t.Fatalf("scoped Y = %v %s, want 0 OUT_OF_STOCK (its stock is at A)", *rows[fx.itemY].CurrentStock, *rows[fx.itemY].StockStatus)
		}
		scoped.InStock = true
		inStock, err := store.GetItems(ctx, page, scoped)
		if err != nil {
			t.Fatalf("scoped in_stock: %v", err)
		}
		if !equalIDs(idsOf(inStock), fx.itemN, fx.itemX) {
			t.Fatalf("scoped in_stock = %v, want N and X", idsOf(inStock))
		}
	})

	t.Run("no stock visibility omits the fields", func(t *testing.T) {
		result, err := store.GetItems(ctx, page, ItemFilters{CategoryID: &fx.category, IsActive: active})
		if err != nil {
			t.Fatalf("hidden items: %v", err)
		}
		if len(result.Items) != 4 {
			t.Fatalf("hidden items = %d rows, want 4", len(result.Items))
		}
		for _, item := range result.Items {
			if item.CurrentStock != nil || item.StockStatus != nil {
				t.Fatalf("item %s carries stock fields without visibility", item.ID)
			}
		}
	})
}

func TestLocationItemCount(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := testContext()
	store := newTestStore(db)
	fx := insertStockFixture(t, ctx, db)
	page := pagination.Params{Page: 1, PageSize: 200}
	active := boolPointer(true)

	countsByLocation := func(stock StockScope) map[uuid.UUID]*int {
		t.Helper()
		result, err := store.GetLocations(ctx, page, LocationFilters{IsActive: active, Stock: stock})
		if err != nil {
			t.Fatalf("get locations: %v", err)
		}
		counts := make(map[uuid.UUID]*int, len(result.Items))
		for _, location := range result.Items {
			counts[location.ID] = location.ItemCount
		}
		return counts
	}

	t.Run("totals count items with non-zero stock", func(t *testing.T) {
		counts := countsByLocation(StockScope{Visible: true})
		if counts[fx.locA] == nil || *counts[fx.locA] != 2 {
			t.Fatalf("item_count at A = %v, want 2 (X, Y)", counts[fx.locA])
		}
		if counts[fx.locB] == nil || *counts[fx.locB] != 2 {
			t.Fatalf("item_count at B = %v, want 2 (X, N)", counts[fx.locB])
		}
		if counts[fx.locC] == nil || *counts[fx.locC] != 0 {
			t.Fatalf("item_count at C = %v, want 0", counts[fx.locC])
		}
	})

	t.Run("scoped principal counts its allowed locations only", func(t *testing.T) {
		counts := countsByLocation(StockScope{Visible: true, RestrictLocations: true, AllowedLocations: []uuid.UUID{fx.locB}})
		if counts[fx.locA] != nil || counts[fx.locC] != nil {
			t.Fatalf("item_count outside the grant = %v and %v, want omitted", counts[fx.locA], counts[fx.locC])
		}
		if counts[fx.locB] == nil || *counts[fx.locB] != 2 {
			t.Fatalf("item_count at B = %v, want 2", counts[fx.locB])
		}
	})

	t.Run("no stock visibility omits every count", func(t *testing.T) {
		for id, count := range countsByLocation(StockScope{}) {
			if count != nil {
				t.Fatalf("location %s carries item_count without visibility", id)
			}
		}
	})
}

// TestStockFieldsFollowBalanceAccess runs the real authenticator in both modes.
// A staff caller holds no balance read, so it gets rows without stock fields and
// is refused the whole-table stock filters and sorts; organization-wide
// inventory.write allows one location at a time, not the whole table. A
// supervisor scoped to location B sees B's counts only.
// /items and /locations need an organization-wide catalog grant, which no system
// role has once scoped, so the scoped supervisor is checked on /balances.
func TestStockFieldsFollowBalanceAccess(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx := testContext()
	fx := insertStockFixture(t, ctx, db)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"test-key": &key.PublicKey}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	defer jwksServer.Close()
	verifier, err := orbittoken.NewRemoteVerifier(jwksServer.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	// The scoped checker reads the system roles from the database, which
	// start-up syncs from code.
	if err := identity.SyncSystemRoles(context.Background(), db, testOrg); err != nil {
		t.Fatal(err)
	}
	authorizer, err := identity.NewAuthorizer(identity.NewPostgresAuthorizationStore(db))
	if err != nil {
		t.Fatal(err)
	}
	newApp := func(authorizer authorization.Authorizer) *fiber.App {
		authenticator := identity.Authenticator{
			FallbackOrg: testutil.OrgID,
			Verifier:    verifier,
			Repository:  identity.Repository{Store: identity.NewPostgresAccessStore(db), Evaluator: evaluator},
			Authorizer:  authorizer,
			Evaluator:   evaluator,
		}
		app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
		NewHandler(newTestStore(db)).RegisterRoutes(app, authenticator)
		return app
	}
	legacyApp := newApp(nil)
	scopedApp := newApp(authorizer)

	assign := func(subject, role, scopeType, scopeID string) {
		t.Helper()
		if _, err := db.Exec(`INSERT INTO access_subjects(subject_id,org_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, subject, testOrg); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, testOrg, subject, role, scopeType, scopeID); err != nil {
			t.Fatal(err)
		}
	}
	assign("staff-stock", "staff", "", "")
	assign("scoped-stock", "supervisor", "location", fx.locB.String())
	tokens := make(map[string]string, 2)
	for _, subject := range []string{"staff-stock", "scoped-stock"} {
		raw, err := orbittoken.SignAccessToken(key, "test-key", subject, time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		tokens[subject] = raw
	}
	get := func(app *fiber.App, path, subject string) (int, []byte) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+tokens[subject])
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, body
	}
	refusal := func(body []byte) string {
		t.Helper()
		var envelope middleware.ErrorResponse
		if err := json.Unmarshal(body, &envelope); err != nil {
			t.Fatal(err)
		}
		return envelope.Error
	}

	t.Run("legacy evaluator without balance read omits stock fields and refuses stock filters", func(t *testing.T) {
		status, body := get(legacyApp, "/api/v1/items?category_id="+fx.category.String(), "staff-stock")
		if status != http.StatusOK {
			t.Fatalf("staff items = %d %s, want 200", status, body)
		}
		if bytes.Contains(body, []byte(`"current_stock"`)) || bytes.Contains(body, []byte(`"stock_status"`)) {
			t.Fatalf("staff items carry stock fields: %s", body)
		}
		if status, body := get(legacyApp, "/api/v1/items?in_stock=true", "staff-stock"); status != http.StatusForbidden || refusal(body) != string(apierr.PermissionRequired) {
			t.Fatalf("staff in_stock = %d %s, want 403 permission_required", status, body)
		}
		if status, body := get(legacyApp, "/api/v1/items?sort=stock_desc", "staff-stock"); status != http.StatusForbidden || refusal(body) != string(apierr.PermissionRequired) {
			t.Fatalf("staff stock_desc = %d %s, want 403 permission_required", status, body)
		}
		status, body = get(legacyApp, "/api/v1/locations", "staff-stock")
		if status != http.StatusOK || bytes.Contains(body, []byte(`"item_count"`)) {
			t.Fatalf("staff locations = %d, item_count present = %v, want 200 without item_count", status, bytes.Contains(body, []byte(`"item_count"`)))
		}
	})

	t.Run("scoped checker keeps whole-table stock hidden from staff", func(t *testing.T) {
		status, body := get(scopedApp, "/api/v1/items?category_id="+fx.category.String(), "staff-stock")
		if status != http.StatusOK {
			t.Fatalf("staff items = %d %s, want 200", status, body)
		}
		if bytes.Contains(body, []byte(`"current_stock"`)) || bytes.Contains(body, []byte(`"stock_status"`)) {
			t.Fatalf("staff items carry stock fields: %s", body)
		}
		if status, body := get(scopedApp, "/api/v1/items?in_stock=true", "staff-stock"); status != http.StatusForbidden || refusal(body) != string(apierr.PermissionRequired) {
			t.Fatalf("staff in_stock = %d %s, want 403 permission_required", status, body)
		}
		status, body = get(scopedApp, "/api/v1/locations", "staff-stock")
		if status != http.StatusOK || bytes.Contains(body, []byte(`"item_count"`)) {
			t.Fatalf("staff locations = %d, item_count present = %v, want 200 without item_count", status, bytes.Contains(body, []byte(`"item_count"`)))
		}
		if status, body := get(scopedApp, "/api/v1/balances", "staff-stock"); status != http.StatusForbidden || refusal(body) != string(apierr.PermissionRequired) {
			t.Fatalf("staff balances = %d %s, want 403 permission_required", status, body)
		}
	})

	t.Run("legacy by-id rows and item-count sort follow the list rule", func(t *testing.T) {
		status, body := get(legacyApp, "/api/v1/items/"+fx.itemX.String(), "staff-stock")
		if status != http.StatusOK || bytes.Contains(body, []byte(`"current_stock"`)) || bytes.Contains(body, []byte(`"stock_status"`)) {
			t.Fatalf("staff item by id = %d %s, want 200 without stock fields", status, body)
		}
		status, body = get(legacyApp, "/api/v1/locations/"+fx.locA.String(), "staff-stock")
		if status != http.StatusOK || bytes.Contains(body, []byte(`"item_count"`)) {
			t.Fatalf("staff location by id = %d %s, want 200 without item_count", status, body)
		}
		if status, body := get(legacyApp, "/api/v1/locations?sort=items_desc", "staff-stock"); status != http.StatusForbidden || refusal(body) != string(apierr.PermissionRequired) {
			t.Fatalf("staff items_desc = %d %s, want 403 permission_required", status, body)
		}
		if status, body := get(legacyApp, "/api/v1/items/"+uuid.New().String(), "staff-stock"); status != http.StatusNotFound || refusal(body) != string(apierr.ItemNotFound) {
			t.Fatalf("unknown item by id = %d %s, want 404 item_not_found", status, body)
		}
	})

	t.Run("scoped checker hides stock on staff by-id rows", func(t *testing.T) {
		status, body := get(scopedApp, "/api/v1/items/"+fx.itemX.String(), "staff-stock")
		if status != http.StatusOK || bytes.Contains(body, []byte(`"current_stock"`)) || bytes.Contains(body, []byte(`"stock_status"`)) {
			t.Fatalf("staff item by id = %d %s, want 200 without stock fields", status, body)
		}
		status, body = get(scopedApp, "/api/v1/locations/"+fx.locB.String(), "staff-stock")
		if status != http.StatusOK || bytes.Contains(body, []byte(`"item_count"`)) {
			t.Fatalf("staff location by id = %d %s, want 200 without item_count", status, body)
		}
	})

	t.Run("scoped supervisor reads balances at its location only", func(t *testing.T) {
		// /items and /locations need an organization-wide catalog grant, which
		// no system role has once scoped. GET /balances takes a scoped grant and
		// shares the stock scope helper with the lists.
		status, body := get(scopedApp, "/api/v1/balances?page_size=100", "scoped-stock")
		if status != http.StatusOK {
			t.Fatalf("scoped balances = %d %s, want 200", status, body)
		}
		var page struct {
			Items []models.InventoryBalance `json:"items"`
		}
		if err := json.Unmarshal(body, &page); err != nil {
			t.Fatal(err)
		}
		if len(page.Items) == 0 {
			t.Fatalf("scoped balances empty, want the rows at B")
		}
		for _, row := range page.Items {
			if row.LocationID != fx.locB {
				t.Fatalf("scoped balances include location %s, want B only", row.LocationID)
			}
		}
	})
}
