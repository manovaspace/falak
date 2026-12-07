package inventory

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type visibilityContainment struct {
	db    *sql.DB
	orgID uuid.UUID
}

func (c visibilityContainment) LocationSite(ctx context.Context, locationID uuid.UUID) (uuid.UUID, bool, error) {
	var siteID uuid.UUID
	err := c.db.QueryRowContext(ctx, `SELECT site_id FROM inventory.locations WHERE id=$1 AND org_id=$2`, locationID, c.orgID).Scan(&siteID)
	if err == sql.ErrNoRows {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	return siteID, true, nil
}

func (c visibilityContainment) LocationsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := c.db.QueryContext(ctx, `SELECT id FROM inventory.locations WHERE site_id=$1 AND org_id=$2`, siteID, c.orgID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []uuid.UUID
	for rows.Next() {
		var locID uuid.UUID
		if err := rows.Scan(&locID); err != nil {
			return nil, err
		}
		out = append(out, locID)
	}
	return out, rows.Err()
}

func TestMovementVisibilityByRoleAndScope(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}

	orgID := testutil.OrgID
	ctx := testContext()
	if err := identity.SyncSystemRoles(ctx, db, orgID); err != nil {
		t.Fatal(err)
	}
	idStore := identity.NewPostgresAccessStore(db)
	if err := idStore.CreateRoleDefinition(ctx, identity.RoleDefinition{
		Key:         "custom_reader",
		Name:        "Custom reader",
		Permissions: []authorization.Permission{identity.PermInventoryCatalogRead, identity.PermMovementsReadAll},
	}, "setup"); err != nil {
		t.Fatal(err)
	}

	siteStore := structure.NewPostgresStore(db)
	createdX, err := siteStore.CreateSite(ctx, structure.CreateSiteInput{Name: "Site X", Type: structure.SiteBranch})
	if err != nil {
		t.Fatal(err)
	}
	createdY, err := siteStore.CreateSite(ctx, structure.CreateSiteInput{Name: "Site Y", Type: structure.SiteBranch})
	if err != nil {
		t.Fatal(err)
	}
	siteX, siteY := createdX.ID, createdY.ID
	locX := uuid.New()
	locY := uuid.New()
	_, err = db.ExecContext(ctx, `INSERT INTO inventory.locations (id,site_id,code,name_fa,name_en,type,path,org_id) VALUES ($1,$3,'LX','انبار X','Loc X','STORE',text2ltree('loc_x'),$5), ($2,$4,'LY','انبار Y','Loc Y','STORE',text2ltree('loc_y'),$5)`, locX, locY, siteX, siteY, orgID)
	if err != nil {
		t.Fatal(err)
	}

	var catID uuid.UUID
	if err := db.QueryRowContext(ctx, `SELECT id FROM inventory.categories WHERE org_id=$1 LIMIT 1`, orgID).Scan(&catID); err != nil {
		t.Fatal(err)
	}
	itemID := uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO inventory.items (id,category_id,sku,name_fa,name_en,unit,storage_requirement,org_id) VALUES ($1,$2,'VIS-SKU','کالا','Item','kg','ambient',$3)`, itemID, catID, orgID); err != nil {
		t.Fatal(err)
	}

	// Insert movements:
	// - batchOther: 2 lines (one at locX, one at locY) by "other-op"
	// - batchComboX: 1 line at locX by "combo-user"
	// - batchComboY: 1 line at locY by "combo-user"
	batchOther := uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO inventory_movement_batches (id,request_id,request_hash,action,operator_id,org_id) VALUES ($1,$2,repeat('a',64),'receive','other-op',$3)`, batchOther, batchOther.String(), orgID); err != nil {
		t.Fatal(err)
	}
	movOtherX := uuid.New()
	movOtherY := uuid.New()
	movComboX := uuid.New()
	movComboY := uuid.New()
	now := time.Now().UTC()
	_, err = db.ExecContext(ctx, `INSERT INTO inventory.stock_movements (id,item_id,location_id,movement_type,quantity,batch_id,operator_id,operator_name,org_id,created_at) VALUES
		($1,$6,$7,'INBOUND',5,$5,'other-op','Other Op',$9,$10),
		($2,$6,$8,'INBOUND',7,$5,'other-op','Other Op',$9,$10),
		($3,$6,$7,'INBOUND',3,NULL,'combo-user','Combo User',$9,$10),
		($4,$6,$8,'INBOUND',4,NULL,'combo-user','Combo User',$9,$10)`,
		movOtherX, movOtherY, movComboX, movComboY, batchOther, itemID, locX, locY, orgID, now)
	if err != nil {
		t.Fatal(err)
	}

	type grant struct {
		sub       string
		role      string
		scopeType string
		scopeID   string
	}
	grants := []grant{
		{"owner-u", string(identity.RoleOwner), "", ""},
		{"admin-u", string(identity.RoleAdmin), "", ""},
		{"sitemgr-u", string(identity.RoleSiteManager), "", ""},
		{"sup-u", string(identity.RoleSupervisor), "", ""},
		{"staff-u", string(identity.RoleStaff), "", ""},
		{"custom-u", "custom_reader", "", ""},
		{"combo-user", string(identity.RoleStaff), "", ""},
		{"combo-user", string(identity.RoleSupervisor), string(identity.ScopeSite), siteX.String()},
		{"loc-reader", "custom_reader", string(identity.ScopeLocation), locX.String()},
	}
	for _, g := range grants {
		_ = idStore.TouchSubject(ctx, g.sub)
		if _, err := idStore.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
			Subject: g.sub, Role: g.role, ScopeType: g.scopeType, ScopeID: g.scopeID, ActorSubject: "setup",
		}); err != nil {
			t.Fatal(err)
		}
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"vis-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	defer jwks.Close()
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	containment := visibilityContainment{db: db, orgID: orgID}
	authorizer, err := identity.NewAuthorizerWithScopes(identity.NewPostgresAuthorizationStore(db), containment)
	if err != nil {
		t.Fatal(err)
	}
	authenticator := identity.Authenticator{
		Verifier:    verifier,
		FallbackOrg: orgID,
		Repository:  identity.Repository{Store: idStore, ScopeContainment: containment},
		Authorizer:  authorizer,
	}
	app := newErrorEnvelopeApp()
	NewHandler(newTestStore(db)).RegisterRoutes(app, authenticator)

	do := func(subject, path string) (int, []byte) {
		t.Helper()
		tok, err := orbittoken.SignAccessToken(key, "vis-key", subject, time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		raw := make([]byte, 0, 1024)
		tmp := make([]byte, 1024)
		for {
			n, rerr := res.Body.Read(tmp)
			if n > 0 {
				raw = append(raw, tmp[:n]...)
			}
			if rerr != nil {
				break
			}
		}
		return res.StatusCode, raw
	}

	// 1. owner, admin, site_manager, custom_reader see all 4 movements (all operators).
	for _, sub := range []string{"owner-u", "admin-u", "sitemgr-u", "custom-u"} {
		code, raw := do(sub, "/api/v1/movements")
		if code != http.StatusOK {
			t.Fatalf("%s GET /movements = %d %s", sub, code, raw)
		}
		var page MovementPage
		if err := json.Unmarshal(raw, &page); err != nil {
			t.Fatal(err)
		}
		if page.Total != 4 {
			t.Fatalf("%s GET /movements total = %d, want 4", sub, page.Total)
		}
	}

	// 2. supervisor opens transaction_id made by another person -> returns 2 rows.
	code, raw := do("sup-u", "/api/v1/movements?transaction_id="+batchOther.String())
	if code != http.StatusOK {
		t.Fatalf("sup-u GET /movements?transaction_id = %d %s", code, raw)
	}
	var supTx MovementPage
	_ = json.Unmarshal(raw, &supTx)
	if supTx.Total != 2 || supTx.HasHiddenLines {
		t.Fatalf("sup-u transaction = %+v, want Total=2 HasHiddenLines=false", supTx)
	}

	// 3. staff opens transaction_id made by another person -> returns 0 rows.
	code, raw = do("staff-u", "/api/v1/movements?transaction_id="+batchOther.String())
	if code != http.StatusOK {
		t.Fatalf("staff-u GET /movements?transaction_id = %d %s", code, raw)
	}
	var staffTx MovementPage
	_ = json.Unmarshal(raw, &staffTx)
	if staffTx.Total != 0 {
		t.Fatalf("staff-u transaction total = %d, want 0", staffTx.Total)
	}

	// 4. combo-user (staff org-wide + supervisor at siteX):
	//    sees movOtherX + movComboX + movComboY = 3 rows (NOT movOtherY).
	code, raw = do("combo-user", "/api/v1/movements")
	if code != http.StatusOK {
		t.Fatalf("combo-user GET /movements = %d %s", code, raw)
	}
	var comboPage MovementPage
	_ = json.Unmarshal(raw, &comboPage)
	if comboPage.Total != 3 {
		t.Fatalf("combo-user GET /movements total = %d, want 3", comboPage.Total)
	}

	// 5. loc-reader (location-scoped at locX only):
	//    - GET /movements?transaction_id=batchOther -> 1 visible line + HasHiddenLines=true (M8)
	//    - GET /movements/summary -> only 2 ops (movOtherX + movComboX)
	//    - GET /movements/operators -> both other-op and combo-user (since both operated at locX)
	code, raw = do("loc-reader", "/api/v1/movements?transaction_id="+batchOther.String())
	if code != http.StatusOK {
		t.Fatalf("loc-reader GET /movements?transaction_id = %d %s", code, raw)
	}
	var locTx MovementPage
	_ = json.Unmarshal(raw, &locTx)
	if locTx.Total != 1 || !locTx.HasHiddenLines {
		t.Fatalf("loc-reader transaction = %+v, want Total=1 HasHiddenLines=true", locTx)
	}

	from := now.Add(-time.Hour).Format(time.RFC3339)
	to := now.Add(time.Hour).Format(time.RFC3339)
	code, raw = do("loc-reader", "/api/v1/movements/summary?from="+from+"&to="+to+"&timezone=UTC")
	if code != http.StatusOK {
		t.Fatalf("loc-reader GET /movements/summary = %d %s", code, raw)
	}
	var summary MovementSummary
	_ = json.Unmarshal(raw, &summary)
	intakeCount := 0
	for _, b := range summary.Buckets {
		intakeCount += b.Intake
	}
	if intakeCount != 2 {
		t.Fatalf("loc-reader summary intake = %d, want 2 (locX only)", intakeCount)
	}

	code, raw = do("loc-reader", "/api/v1/movements/operators")
	if code != http.StatusOK {
		t.Fatalf("loc-reader GET /movements/operators = %d %s", code, raw)
	}
	var ops pagination.Result[MovementOperator]
	_ = json.Unmarshal(raw, &ops)
	if ops.Total != 2 {
		t.Fatalf("loc-reader operators total = %d, want 2", ops.Total)
	}
}
