package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/notifications"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/people"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type closedPeriodStub struct {
	closed bool
}

func (s *closedPeriodStub) IsPeriodClosed(_ context.Context, _ uuid.UUID, _ time.Time) (bool, error) {
	return s.closed, nil
}

type structured403Body struct {
	Error             string   `json:"error"`
	Reason            string   `json:"reason"`
	MissingPermission string   `json:"missing_permission"`
	FixableBy         []string `json:"fixable_by"`
	Module            string   `json:"module"`
	LimitMinorUnits   *int64   `json:"limit_minor_units"`
	Meter             string   `json:"meter"`
	Limit             *int64   `json:"limit"`
	Used              *int64   `json:"used"`
}

func TestStructured403AllReasonsAndAccessRequestsE2E(t *testing.T) {
	fixture := newModeFixture(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	db := fixture.db

	entitlementsStore := entitlements.NewPostgresStore(db)
	// Disable people module for module_not_enabled check while keeping inventory and finance enabled.
	if err := entitlementsStore.Disable(ctx, testutil.OrgID, entitlements.ModulePeople, "test"); err != nil {
		t.Fatalf("disable people: %v", err)
	}

	accessStore := identity.NewPostgresAccessStore(db).WithLimits(entitlementsStore)
	identityClient := identity.NewClient(accessStore)
	structureStore := structure.NewPostgresStore(db)
	inventoryStore := inventory.NewPostgresStore(db, identityClient).WithLimits(entitlementsStore)
	sitePort := structure.NewPort(structureStore, inventoryStore)
	inventoryStore = inventoryStore.WithSites(modeStructureSites{port: sitePort})
	structureStore = structureStore.WithLocationChecker(inventoryStore)

	authorizer, err := identity.NewAuthorizerWithScopes(
		identity.NewPostgresAuthorizationStore(db),
		httpapi.NewScopeContainmentPort(sitePort),
	)
	if err != nil {
		t.Fatal(err)
	}
	identityClient.Authorizer = authorizer

	periods := &closedPeriodStub{closed: false}
	partiesStore := parties.NewPostgresStore(db).WithSites(modeStructureSites{port: sitePort})
	ratesStore := rates.NewPostgresStore(db)
	expenseStore := expenses.NewPostgresStore(db, identityClient).
		WithLimits(entitlementsStore).
		WithPartySync(partiesStore).
		WithPartyReader(httpapi.NewPartyReaderPort(partiesStore)).
		WithRates(httpapi.NewRatePort(ratesStore)).
		WithPeriodChecker(periods)

	notifStore := notifications.NewPostgresStore(db)
	provStore := provisioning.NewStore(db, nil, "")

	auth := identity.Authenticator{
		FallbackOrg:  testutil.OrgID,
		Verifier:     fixture.verifier,
		Repository:   identity.Repository{Store: accessStore, Roles: identityClient},
		Authorizer:   authorizer,
		Evaluator:    fixture.evaluator,
		Provisioning: provStore,
		States:       identity.NewPostgresAccessStates(db),
	}

	router := app.NewRouter(app.ModeAll, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, httpapi.RouteDependencies{
		Database:          db,
		ExpenseStore:      expenseStore,
		AccessStore:       accessStore,
		InventoryStore:    inventoryStore,
		ObjectStore:       &modeObjectStore{objects: map[string][]byte{}},
		People:            people.NewStore(db).WithParties(app.NewPeoplePartyPort(parties.NewPostgresStore(db))),
		StructureStore:    structureStore,
		PartyStore:        partiesStore,
		NotificationStore: notifStore,
		Entitlements:      entitlementsStore,
		Subscriptions:     entitlementsStore,
		PlanUsages:        app.PlanUsages(),
		Authenticator:     auth,
		RatesStore:        ratesStore,
		Version:           versioning.GetCurrentIdentity(),
	})

	sign := func(subject string) string {
		t.Helper()
		tok, signErr := orbittoken.SignAccessTokenWithOrg(fixture.key, "test-key", subject, testutil.OrgID.String(), time.Now().Add(time.Hour))
		if signErr != nil {
			t.Fatal(signErr)
		}
		return tok
	}
	doReq := func(token, method, path string, payload any) (int, []byte) {
		t.Helper()
		var body io.Reader
		if payload != nil {
			b, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			body = bytes.NewReader(b)
		}
		req := httptest.NewRequest(method, path, body)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := router.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, raw
	}

	siteA, err := structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	siteB, err := structureStore.CreateSite(ctx, structure.CreateSiteInput{Name: "Site B", Type: structure.SiteBranch})
	if err != nil {
		t.Fatal(err)
	}
	ambient := "ambient"
	locA, err := inventoryStore.SaveLocation(ctx, uuid.Nil, models.LocationInput{
		SiteID: siteA.ID, Code: "LOC-A", NameFA: "انبار الف", Type: "storage",
		ZoneSlug: "inventory_storage", ClassSlug: "perishable", StorageCapability: &ambient,
	})
	if err != nil {
		t.Fatal(err)
	}
	locB, err := inventoryStore.SaveLocation(ctx, uuid.Nil, models.LocationInput{
		SiteID: siteB.ID, Code: "LOC-B", NameFA: "انبار ب", Type: "storage",
		ZoneSlug: "inventory_storage", ClassSlug: "perishable", StorageCapability: &ambient,
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = locA

	grant := func(subject, role string, scope *identity.AssignmentScope) {
		t.Helper()
		if err := accessStore.TouchSubject(ctx, subject); err != nil {
			t.Fatal(err)
		}
		in := identity.CreateRoleAssignmentInput{Subject: subject, Role: role, ActorSubject: "mode-admin"}
		if scope != nil {
			in.ScopeType = scope.Type
			in.ScopeID = scope.ID
		}
		if _, err := accessStore.CreateRoleAssignmentEntry(ctx, in); err != nil {
			t.Fatal(err)
		}
	}

	grant("owner-u", string(identity.RoleOwner), nil)
	grant("staff-a", string(identity.RoleStaff), &identity.AssignmentScope{Type: string(identity.ScopeLocation), ID: locA.ID.String()})
	grant("sup-a", string(identity.RoleSupervisor), &identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()})
	grant("cashier-a", string(identity.RoleCashier), &identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()})
	grant("site-mgr-a", string(identity.RoleSiteManager), &identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()})
	grant("site-mgr-b", string(identity.RoleSiteManager), &identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteB.ID.String()})

	adminToken := fixture.tokens["mode-admin"]
	ownerToken := sign("owner-u")
	staffToken := sign("staff-a")
	supToken := sign("sup-a")
	cashierToken := sign("cashier-a")

	// Seed an expense category so cashier can attempt entry creation.
	st, raw := doReq(adminToken, http.MethodPost, "/api/v1/expense-categories", map[string]any{
		"name_fa": "تست", "name_en": "Test Cat", "nature": "operating",
	})
	if st != http.StatusCreated {
		t.Fatalf("create category = %d (%s)", st, raw)
	}
	var cat struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &cat)

	// 1. forbidden (missing permission)
	st, raw = doReq(staffToken, http.MethodPost, "/api/v1/items", map[string]any{})
	if st != http.StatusForbidden {
		t.Fatalf("forbidden status = %d (%s)", st, raw)
	}
	var b1 structured403Body
	_ = json.Unmarshal(raw, &b1)
	if b1.Error != "forbidden" || b1.Reason != "forbidden" || b1.MissingPermission != "inventory.catalog.manage" ||
		!slices.Contains(b1.FixableBy, "owner") || !slices.Contains(b1.FixableBy, "admin") {
		t.Fatalf("1. forbidden body = %+v (raw=%s)", b1, raw)
	}

	// 2. module_not_enabled
	st, raw = doReq(ownerToken, http.MethodGet, "/api/v1/people/state", nil)
	if st != http.StatusForbidden {
		t.Fatalf("module_not_enabled status = %d (%s)", st, raw)
	}
	var b2 structured403Body
	_ = json.Unmarshal(raw, &b2)
	if b2.Error != "module_not_enabled" || b2.Reason != "module_not_enabled" || b2.Module != "people" ||
		!slices.Equal(b2.FixableBy, []string{"owner"}) {
		t.Fatalf("2. module_not_enabled body = %+v (raw=%s)", b2, raw)
	}

	// 3. amount_limit_exceeded (default cashier limit 100_000_000)
	st, raw = doReq(cashierToken, http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": cat.ID, "amount": "10000001", "site_id": siteA.ID.String(),
	})
	if st != http.StatusForbidden {
		t.Fatalf("amount_limit_exceeded status = %d (%s)", st, raw)
	}
	var b3 structured403Body
	_ = json.Unmarshal(raw, &b3)
	if b3.Error != "amount_limit_exceeded" || b3.Reason != "amount_limit_exceeded" ||
		b3.LimitMinorUnits == nil || *b3.LimitMinorUnits != 100_000_000 ||
		!slices.Contains(b3.FixableBy, "owner") || !slices.Contains(b3.FixableBy, "admin") {
		t.Fatalf("3. amount_limit_exceeded body = %+v (raw=%s)", b3, raw)
	}

	// 4. period_closed
	periods.closed = true
	st, raw = doReq(adminToken, http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": cat.ID, "amount": "500", "site_id": siteA.ID.String(),
	})
	periods.closed = false
	if st != http.StatusForbidden {
		t.Fatalf("period_closed status = %d (%s)", st, raw)
	}
	var b4 structured403Body
	_ = json.Unmarshal(raw, &b4)
	if b4.Error != "period_closed" || b4.Reason != "period_closed" ||
		!slices.Contains(b4.FixableBy, "owner") || !slices.Contains(b4.FixableBy, "accountant") {
		t.Fatalf("4. period_closed body = %+v (raw=%s)", b4, raw)
	}

	// 4b. period_closed on payment void through the route.
	st, raw = doReq(adminToken, http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": cat.ID, "amount": "2000", "site_id": siteA.ID.String(),
	})
	if st != http.StatusCreated {
		t.Fatalf("create entry for void test status = %d (%s)", st, raw)
	}
	var createdEntry struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &createdEntry)
	if createdEntry.ID == "" {
		t.Fatalf("create entry for void test missing id (%s)", raw)
	}
	st, raw = doReq(adminToken, http.MethodPost, "/api/v1/expenses/"+createdEntry.ID+"/payments", map[string]any{
		"amount": "500", "method": "cash", "idempotency_key": "closed-period-void",
	})
	if st != http.StatusCreated {
		t.Fatalf("create payment for void test status = %d (%s)", st, raw)
	}
	var createdPayment struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &createdPayment)
	if createdPayment.ID == "" {
		t.Fatalf("create payment for void test missing id (%s)", raw)
	}
	periods.closed = true
	st, raw = doReq(adminToken, http.MethodPost, "/api/v1/expenses/"+createdEntry.ID+"/payments/"+createdPayment.ID+"/void", map[string]any{
		"reason": "closed period test",
	})
	periods.closed = false
	if st != http.StatusForbidden {
		t.Fatalf("period_closed payment void status = %d (%s)", st, raw)
	}
	var b4b structured403Body
	_ = json.Unmarshal(raw, &b4b)
	if b4b.Error != "period_closed" || b4b.Reason != "period_closed" {
		t.Fatalf("4b. period_closed payment void body = %+v (raw=%s)", b4b, raw)
	}

	// 5. scope
	st, raw = doReq(supToken, http.MethodGet, fmt.Sprintf("/api/v1/balances?location_id=%s", locB.ID), nil)
	if st != http.StatusForbidden {
		t.Fatalf("scope status = %d (%s)", st, raw)
	}
	var b5 structured403Body
	_ = json.Unmarshal(raw, &b5)
	if b5.Error != "forbidden" || b5.Reason != "scope" || b5.MissingPermission != "inventory.balance.read" ||
		!slices.Contains(b5.FixableBy, "owner") || !slices.Contains(b5.FixableBy, "site_manager") {
		t.Fatalf("5. scope body = %+v (raw=%s)", b5, raw)
	}

	// 6. member_suspended
	grant("sus-member", string(identity.RoleStaff), nil)
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.membership_states (org_id, subject, status, status_at) VALUES ($1, $2, 'suspended', now()) ON CONFLICT (org_id, subject) DO UPDATE SET status='suspended', status_at=now()`, testutil.OrgID, "sus-member"); err != nil {
		t.Fatal(err)
	}
	st, raw = doReq(sign("sus-member"), http.MethodGet, "/api/v1/items", nil)
	if st != http.StatusForbidden {
		t.Fatalf("member_suspended status = %d (%s)", st, raw)
	}
	var b6 structured403Body
	_ = json.Unmarshal(raw, &b6)
	if b6.Error != "membership_suspended" || b6.Reason != "member_suspended" ||
		!slices.Contains(b6.FixableBy, "owner") || !slices.Contains(b6.FixableBy, "admin") {
		t.Fatalf("6. member_suspended body = %+v (raw=%s)", b6, raw)
	}

	// 7. plan_limit_reached keeps its current fields untouched
	testutil.CapPlan(t, db, entitlements.Limits{ActiveItems: testutil.Int64(0)})
	// Free plan has active_items=5, override=0 -> next item create triggers plan_limit_reached
	st, raw = doReq(adminToken, http.MethodPost, "/api/v1/items", map[string]any{
		"sku": "SKU-LIMIT-1", "name_fa": "محدود", "unit": "kg", "storage_requirement": "ambient",
		"category_id": func() string {
			stC, rawC := doReq(adminToken, http.MethodGet, "/api/v1/categories", nil)
			if stC != http.StatusOK {
				t.Fatalf("list cats = %d", stC)
			}
			var pg struct {
				Items []struct {
					ID string `json:"id"`
				} `json:"items"`
			}
			_ = json.Unmarshal(rawC, &pg)
			return pg.Items[0].ID
		}(),
	})
	if st != http.StatusForbidden {
		t.Fatalf("plan_limit_reached status = %d (%s)", st, raw)
	}
	var b7 structured403Body
	_ = json.Unmarshal(raw, &b7)
	if b7.Error != string(planlimits.ErrorCode) || b7.Meter != string(planlimits.MeterActiveItems) || b7.Limit == nil || *b7.Limit != 0 || b7.Used == nil ||
		b7.Reason != "" || b7.MissingPermission != "" || len(b7.FixableBy) != 0 {
		t.Fatalf("7. plan_limit_reached body = %+v (raw=%s)", b7, raw)
	}

	// 8. POST /api/v1/me/access-requests notifies site-mgr-a + admin/owner, NOT site-mgr-b.
	st, raw = doReq(supToken, http.MethodPost, "/api/v1/me/access-requests", map[string]any{
		"permission": "inventory.balance.read",
		"scope":      map[string]string{"type": "site", "id": siteA.ID.String()},
		"note":       "Need balance visibility for siteA",
	})
	if st != http.StatusCreated {
		t.Fatalf("8. POST /me/access-requests = %d (%s)", st, raw)
	}
	// site-mgr-a sees notification; site-mgr-b does not.
	stA, rawA := doReq(sign("site-mgr-a"), http.MethodGet, "/api/v1/me/notifications", nil)
	if stA != http.StatusOK {
		t.Fatalf("site-mgr-a notifications = %d (%s)", stA, rawA)
	}
	var notifA struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(rawA, &notifA)
	if notifA.Total != 1 {
		t.Fatalf("site-mgr-a notifications total = %d, want 1 (%s)", notifA.Total, rawA)
	}
	stB, rawB := doReq(sign("site-mgr-b"), http.MethodGet, "/api/v1/me/notifications", nil)
	if stB != http.StatusOK {
		t.Fatalf("site-mgr-b notifications = %d (%s)", stB, rawB)
	}
	var notifB struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(rawB, &notifB)
	if notifB.Total != 0 {
		t.Fatalf("site-mgr-b notifications total = %d, want 0 (%s)", notifB.Total, rawB)
	}
}
