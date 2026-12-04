package identity_test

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
	"slices"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/notifications"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type forbiddenEnvelope struct {
	StatusCode        int      `json:"statusCode"`
	Error             string   `json:"error"`
	Message           string   `json:"message"`
	Reason            string   `json:"reason"`
	MissingPermission string   `json:"missing_permission"`
	FixableBy         []string `json:"fixable_by"`
}

func newStructured403Harness(t *testing.T) (
	*fiber.App,
	*sql.DB,
	*identity.PostgresAccessStore,
	*notifications.PostgresStore,
	*structure.PostgresStore,
	*inventory.PostgresStore,
	func(orgID uuid.UUID, subject string) string,
) {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrations.Up: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("SyncSystemRoles: %v", err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"s403-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	access := identity.NewPostgresAccessStore(db)
	identityClient := identity.NewClient(access)
	structureStore := structure.NewPostgresStore(db)
	inventoryStore := inventory.NewPostgresStore(db, identityClient)
	sitePort := structure.NewPort(structureStore, inventoryStore)
	authorizer, err := identity.NewAuthorizerWithScopes(
		identity.NewPostgresAuthorizationStore(db),
		httpapi.NewScopeContainmentPort(sitePort),
	)
	if err != nil {
		t.Fatal(err)
	}
	identityClient.Authorizer = authorizer
	notifStore := notifications.NewPostgresStore(db)
	provStore := provisioning.NewStore(db, nil, "")

	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}

	auth := identity.Authenticator{
		FallbackOrg:  testutil.OrgID,
		Verifier:     verifier,
		Repository:   identity.Repository{Store: access, Roles: identityClient},
		Authorizer:   authorizer,
		Evaluator:    evaluator,
		Provisioning: provStore,
		States:       identity.NewPostgresAccessStates(db),
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	deps := httpapi.RouteDependencies{
		Database:          db,
		AccessStore:       access,
		InventoryStore:    inventoryStore,
		StructureStore:    structureStore,
		NotificationStore: notifStore,
		ObjectStore:       storage.NewDisabledStore("test"),
		Authenticator:     auth,
		Version:           versioning.GetCurrentIdentity(),
	}
	httpapi.RegisterIdentity(app, deps)
	httpapi.RegisterInventory(app, deps)
	httpapi.RegisterNotifications(app, deps)
	httpapi.RegisterModules(app, deps)

	sign := func(orgID uuid.UUID, subject string) string {
		t.Helper()
		tok, err := orbittoken.SignAccessTokenWithOrg(key, "s403-key", subject, orgID.String(), time.Now().Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}

	return app, db, access, notifStore, structureStore, inventoryStore, sign
}

func doTestRequest(t *testing.T, app *fiber.App, method, path, token string, payload any) (int, []byte) {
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
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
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

func setMemberSuspendedForTest(t *testing.T, db *sql.DB, orgID uuid.UUID, subject string) {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), orgID)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := identity.SetMembershipStatusTx(ctx, tx, orgID, subject, identity.MembershipSuspended, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestAuthorizationStructured403ForbiddenScopeAndSuspended(t *testing.T) {
	app, db, access, _, structureStore, inventoryStore, sign := newStructured403Harness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	siteA, err := structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	siteB, err := structureStore.CreateSite(ctx, structure.CreateSiteInput{Name: "Branch B", Type: structure.SiteBranch})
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

	// 1. Custom role with iam.assignments.manage + inventory.catalog.manage should appear in fixable_by.
	if err := access.CreateRoleDefinition(ctx, identity.RoleDefinition{
		Key:         "catalog_lead",
		Name:        "Catalog Lead",
		Permissions: []authorization.Permission{identity.PermIAMAssignmentsManage, identity.PermInventoryCatalogManage},
	}, "setup"); err != nil {
		t.Fatal(err)
	}

	// Staff scoped at locA.
	if err := access.TouchSubject(ctx, "staff-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := access.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject: "staff-a", Role: string(identity.RoleStaff),
		ScopeType: string(identity.ScopeLocation), ScopeID: locA.ID.String(), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	staffToken := sign(testutil.OrgID, "staff-a")

	// A. Missing permission -> error=forbidden, reason=forbidden, missing_permission=inventory.catalog.manage, fixable_by=[owner, admin, catalog_lead]
	st, raw := doTestRequest(t, app, http.MethodPost, "/api/v1/items", staffToken, map[string]any{})
	if st != http.StatusForbidden {
		t.Fatalf("missing permission status = %d, want 403 (%s)", st, raw)
	}
	var env forbiddenEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	if env.Error != "forbidden" || env.Reason != "forbidden" {
		t.Fatalf("forbidden envelope = %+v, want error=forbidden reason=forbidden", env)
	}
	if env.MissingPermission != string(identity.PermInventoryCatalogManage) {
		t.Fatalf("missing_permission = %q, want %q", env.MissingPermission, identity.PermInventoryCatalogManage)
	}
	for _, wantRole := range []string{"owner", "admin", "catalog_lead"} {
		if !slices.Contains(env.FixableBy, wantRole) {
			t.Fatalf("fixable_by = %v, missing %q", env.FixableBy, wantRole)
		}
	}
	if slices.Contains(env.FixableBy, "developer") {
		t.Fatalf("fixable_by = %v must not expose developer", env.FixableBy)
	}

	// B. Scope mismatch: staff-a holds inventory.receive at locA, requests a receive at locB -> reason=scope
	st, raw = doTestRequest(t, app, http.MethodPost, "/api/v1/movements/batches", staffToken, map[string]any{
		"request_id": uuid.NewString(),
		"action":     "receive",
		"entries": []map[string]any{{
			"item_id":     uuid.NewString(),
			"location_id": locB.ID.String(),
			"quantity":    1,
		}},
	})
	if st != http.StatusForbidden {
		t.Fatalf("scope mismatch status = %d, want 403 (%s)", st, raw)
	}
	var scopeEnv forbiddenEnvelope
	if err := json.Unmarshal(raw, &scopeEnv); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	if scopeEnv.Error != "forbidden" || scopeEnv.Reason != "scope" {
		t.Fatalf("scope envelope = %+v, want error=forbidden reason=scope", scopeEnv)
	}
	if scopeEnv.MissingPermission != string(identity.PermInventoryReceive) {
		t.Fatalf("missing_permission = %q, want %q", scopeEnv.MissingPermission, identity.PermInventoryReceive)
	}
	for _, wantRole := range []string{"owner", "admin", "site_manager"} {
		if !slices.Contains(scopeEnv.FixableBy, wantRole) {
			t.Fatalf("fixable_by = %v, missing %q", scopeEnv.FixableBy, wantRole)
		}
	}

	// C. Suspended member -> error=membership_suspended, reason=member_suspended, fixable_by=[owner, admin]
	if err := access.TouchSubject(ctx, "sus-user"); err != nil {
		t.Fatal(err)
	}
	if _, err := access.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject: "sus-user", Role: string(identity.RoleStaff), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	setMemberSuspendedForTest(t, db, testutil.OrgID, "sus-user")
	susToken := sign(testutil.OrgID, "sus-user")
	st, raw = doTestRequest(t, app, http.MethodGet, "/api/v1/items", susToken, nil)
	if st != http.StatusForbidden {
		t.Fatalf("suspended status = %d, want 403 (%s)", st, raw)
	}
	var susEnv forbiddenEnvelope
	if err := json.Unmarshal(raw, &susEnv); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	if susEnv.Error != "membership_suspended" || susEnv.Reason != "member_suspended" {
		t.Fatalf("suspended envelope = %+v, want error=membership_suspended reason=member_suspended", susEnv)
	}
	if !slices.Contains(susEnv.FixableBy, "owner") || !slices.Contains(susEnv.FixableBy, "admin") {
		t.Fatalf("suspended fixable_by = %v, want owner and admin", susEnv.FixableBy)
	}
}

func TestAccessRequestsNotifyAndAreVisibleToRightManagersOnly(t *testing.T) {
	app, db, access, notifStore, structureStore, inventoryStore, sign := newStructured403Harness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	siteA, err := structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	siteB, err := structureStore.CreateSite(ctx, structure.CreateSiteInput{Name: "Branch B", Type: structure.SiteBranch})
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

	// Setup actors:
	// - owner-1 (org-wide owner)
	// - admin-1 (org-wide admin)
	// - site-a-mgr (site_manager at siteA)
	// - site-b-mgr (site_manager at siteB)
	// - staff-1 (staff at siteA, requester)
	// - expired-mgr (expired site_manager at siteA)
	// - suspended-mgr (suspended admin)
	grant := func(subject, role string, scope *identity.AssignmentScope, exp *time.Time) {
		t.Helper()
		if err := access.TouchSubject(ctx, subject); err != nil {
			t.Fatal(err)
		}
		in := identity.CreateRoleAssignmentInput{
			Subject: subject, Role: role, ExpiresAt: exp, ActorSubject: "setup",
		}
		if scope != nil {
			in.ScopeType = scope.Type
			in.ScopeID = scope.ID
		}
		if _, err := access.CreateRoleAssignmentEntry(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().UTC().Add(-time.Hour)
	grant("owner-1", string(identity.RoleOwner), nil, nil)
	grant("admin-1", string(identity.RoleAdmin), nil, nil)
	grant("site-a-mgr", string(identity.RoleSiteManager), &identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()}, nil)
	grant("site-b-mgr", string(identity.RoleSiteManager), &identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteB.ID.String()}, nil)
	grant("staff-1", string(identity.RoleStaff), &identity.AssignmentScope{Type: string(identity.ScopeLocation), ID: locA.ID.String()}, nil)
	grant("expired-mgr", string(identity.RoleSiteManager), &identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()}, &past)
	grant("suspended-mgr", string(identity.RoleAdmin), nil, nil)
	setMemberSuspendedForTest(t, db, testutil.OrgID, "suspended-mgr")

	// 1. Staff requests inventory.write at locA (contained in siteA).
	st, raw := doTestRequest(t, app, http.MethodPost, "/api/v1/me/access-requests", sign(testutil.OrgID, "staff-1"), map[string]any{
		"permission": "inventory.write",
		"scope":      map[string]string{"type": "location", "id": locA.ID.String()},
		"note":       "Need to receive stock at locA",
	})
	if st != http.StatusCreated {
		t.Fatalf("POST /me/access-requests = %d, want 201 (%s)", st, raw)
	}

	// Check notifications via #528: owner-1, admin-1, site-a-mgr notified; site-b-mgr, staff-1, expired-mgr NOT notified.
	notifiedCount := func(subject string) int {
		res, err := notifStore.List(ctx, subject, notifications.ListFilter{Page: 1, PageSize: 50})
		if err != nil {
			t.Fatal(err)
		}
		return res.Total
	}
	if got := notifiedCount("owner-1"); got != 1 {
		t.Fatalf("owner-1 notifications = %d, want 1", got)
	}
	if got := notifiedCount("admin-1"); got != 1 {
		t.Fatalf("admin-1 notifications = %d, want 1", got)
	}
	if got := notifiedCount("site-a-mgr"); got != 1 {
		t.Fatalf("site-a-mgr notifications = %d, want 1", got)
	}
	if got := notifiedCount("site-b-mgr"); got != 0 {
		t.Fatalf("site-b-mgr notifications = %d, want 0", got)
	}
	if got := notifiedCount("staff-1"); got != 0 {
		t.Fatalf("staff-1 notifications = %d, want 0", got)
	}
	if got := notifiedCount("expired-mgr"); got != 0 {
		t.Fatalf("expired-mgr notifications = %d, want 0", got)
	}
	if got := notifiedCount("suspended-mgr"); got != 0 {
		t.Fatalf("suspended-mgr notifications = %d, want 0", got)
	}

	// 2. Staff requests settings.modules.manage (org-wide, owner-only).
	st, raw = doTestRequest(t, app, http.MethodPost, "/api/v1/me/access-requests", sign(testutil.OrgID, "staff-1"), map[string]any{
		"permission": "settings.modules.manage",
		"note":       "Enable people module",
	})
	if st != http.StatusCreated {
		t.Fatalf("POST /me/access-requests (modules) = %d, want 201 (%s)", st, raw)
	}
	if got := notifiedCount("owner-1"); got != 2 {
		t.Fatalf("owner-1 notifications after owner-only request = %d, want 2", got)
	}
	if got := notifiedCount("admin-1"); got != 1 {
		t.Fatalf("admin-1 notifications after owner-only request = %d, want 1 (must not see owner-only)", got)
	}

	// 3. Manager listing GET /api/v1/iam/access-requests visibility:
	listFor := func(subject string) (int, []map[string]any) {
		st, raw := doTestRequest(t, app, http.MethodGet, "/api/v1/iam/access-requests", sign(testutil.OrgID, subject), nil)
		if st != http.StatusOK {
			return st, nil
		}
		var page struct {
			Items []map[string]any `json:"items"`
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			t.Fatalf("decode access-requests: %v (%s)", err, raw)
		}
		return st, page.Items
	}
	if st, _ := listFor("staff-1"); st != http.StatusForbidden {
		t.Fatalf("staff GET /iam/access-requests = %d, want 403", st)
	}
	if st, items := listFor("site-b-mgr"); st != http.StatusOK || len(items) != 0 {
		t.Fatalf("site-b-mgr list = %d len=%d, want 200 len=0", st, len(items))
	}
	if st, items := listFor("site-a-mgr"); st != http.StatusOK || len(items) != 1 {
		t.Fatalf("site-a-mgr list = %d len=%d, want 200 len=1", st, len(items))
	}
	if st, items := listFor("admin-1"); st != http.StatusOK || len(items) != 1 {
		t.Fatalf("admin-1 list = %d len=%d, want 200 len=1", st, len(items))
	}
	if st, items := listFor("owner-1"); st != http.StatusOK || len(items) != 2 {
		t.Fatalf("owner-1 list = %d len=%d, want 200 len=2", st, len(items))
	}

	// 4. Privileged permission 403 fixable_by excludes admin & developer, and
	// privileged access-request notifies only owner and is visible only to owner.
	st, raw = doTestRequest(t, app, http.MethodPost, "/api/v1/iam/roles", sign(testutil.OrgID, "staff-1"), map[string]any{})
	if st != http.StatusForbidden {
		t.Fatalf("staff POST /iam/roles = %d, want 403 (%s)", st, raw)
	}
	var privEnv forbiddenEnvelope
	if err := json.Unmarshal(raw, &privEnv); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	if privEnv.MissingPermission != string(identity.PermIAMRolesManage) || !slices.Equal(privEnv.FixableBy, []string{"owner"}) {
		t.Fatalf("privileged 403 = %+v, want missing_permission=%s fixable_by=[owner]", privEnv, identity.PermIAMRolesManage)
	}

	st, raw = doTestRequest(t, app, http.MethodPost, "/api/v1/me/access-requests", sign(testutil.OrgID, "staff-1"), map[string]any{
		"permission": "iam.roles.manage",
		"note":       "Need role management",
	})
	if st != http.StatusCreated {
		t.Fatalf("POST /me/access-requests (iam.roles.manage) = %d, want 201 (%s)", st, raw)
	}
	if got := notifiedCount("owner-1"); got != 3 {
		t.Fatalf("owner-1 notifications after privileged request = %d, want 3", got)
	}
	if got := notifiedCount("admin-1"); got != 1 {
		t.Fatalf("admin-1 notifications after privileged request = %d, want 1 (must not see privileged)", got)
	}
	if st, items := listFor("admin-1"); st != http.StatusOK || len(items) != 1 {
		t.Fatalf("admin-1 list after privileged = %d len=%d, want 200 len=1", st, len(items))
	}
	if st, items := listFor("owner-1"); st != http.StatusOK || len(items) != 3 {
		t.Fatalf("owner-1 list after privileged = %d len=%d, want 200 len=3", st, len(items))
	}

	// 5. Validation on POST /api/v1/me/access-requests.
	if st, _ := doTestRequest(t, app, http.MethodPost, "/api/v1/me/access-requests", sign(testutil.OrgID, "staff-1"), map[string]any{}); st != http.StatusBadRequest {
		t.Fatalf("missing permission = %d, want 400", st)
	}
	if st, _ := doTestRequest(t, app, http.MethodPost, "/api/v1/me/access-requests", sign(testutil.OrgID, "staff-1"), map[string]any{
		"permission": "not.a.permission",
	}); st != http.StatusBadRequest {
		t.Fatalf("unknown permission = %d, want 400", st)
	}
	if st, _ := doTestRequest(t, app, http.MethodPost, "/api/v1/me/access-requests", sign(testutil.OrgID, "staff-1"), map[string]any{
		"permission": "settings.modules.manage",
		"scope":      map[string]string{"type": "site", "id": siteA.ID.String()},
	}); st != http.StatusBadRequest {
		t.Fatalf("org-only permission with site scope = %d, want 400", st)
	}
	if st, _ := doTestRequest(t, app, http.MethodPost, "/api/v1/me/access-requests", sign(testutil.OrgID, "staff-1"), map[string]any{
		"permission": "inventory.write",
		"scope":      map[string]string{"type": "site", "id": uuid.NewString()},
	}); st != http.StatusNotFound {
		t.Fatalf("unknown site scope = %d, want 404", st)
	}
}
