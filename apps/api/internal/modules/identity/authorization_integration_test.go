package identity

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func TestAuthorizationRoleMatrixAndPendingSession(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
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
	authorizer, err := NewAuthorizer(NewPostgresAuthorizationStore(db))
	if err != nil {
		t.Fatal(err)
	}
	authenticator := Authenticator{FallbackOrg: testutil.OrgID, Verifier: verifier, Repository: Repository{Store: NewPostgresAccessStore(db)}, Authorizer: authorizer}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	testRoutes := map[string]authorization.Permission{
		"/inventory/read":         PermInventoryCatalogRead,
		"/inventory/balance/read": PermInventoryBalanceRead,
		"/inventory/adjust":       PermInventoryAdjust,
		"/inventory/write":        PermInventoryWrite,
		"/catalog":                PermInventoryCatalogManage,
		"/movements/read/own":     PermMovementsReadOwn,
		"/movements/read/all":     PermMovementsReadAll,
		"/expenses/read":          PermFinanceEntriesRead,
		"/expenses/write":         PermFinanceEntriesWrite,
		"/expenses/export":        PermFinanceEntriesExport,
		"/users/staff/manage":     PermUsersStaffManage,
		"/users/admins/manage":    PermUsersAdminsManage,
		"/system/manage":          PermSystemManage,
		"/reports/read":           PermReportsRead,
	}
	for route, permission := range testRoutes {
		app.Get(route, authenticator.Middleware(permission), func(c fiber.Ctx) error {
			return c.SendStatus(fiber.StatusNoContent)
		})
	}
	if err := SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	AuthHandler{Authenticator: authenticator}.Register(app.Group("/api/v1"))
	RegisterIAM(app.Group("/api/v1"), authenticator, Repository{Store: NewPostgresAccessStore(db), Authorizer: authorizer, Members: testutil.ActiveMembers{}})

	for _, role := range []string{"staff", "supervisor", "admin", "developer"} {
		subject := role + "-subject"
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, testutil.OrgID, subject, role); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO access_subjects(subject_id,org_id) SELECT DISTINCT subject, $1::uuid FROM identity.role_assignments WHERE org_id=$1`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	tokens := make(map[string]string)
	for _, subject := range []string{"pending-subject", "staff-subject", "supervisor-subject", "admin-subject", "developer-subject"} {
		raw, err := orbittoken.SignAccessToken(key, "test-key", subject, time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		tokens[subject] = raw
	}

	request := func(method, path, rawToken, body string) *http.Response {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if rawToken != "" {
			req.Header.Set("Authorization", "Bearer "+rawToken)
		}
		if body != "" {
			req.Header.Set("Content-Type", fiber.MIMEApplicationJSON)
		}
		response, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		return response
	}

	if got := request(http.MethodGet, "/inventory/read", "", "").StatusCode; got != fiber.StatusUnauthorized {
		t.Fatalf("unauthenticated protected request status = %d, want 401", got)
	}
	pendingSession := request(http.MethodGet, "/api/v1/auth/session", tokens["pending-subject"], "")
	if pendingSession.StatusCode != fiber.StatusOK {
		t.Fatalf("pending session status = %d, want 200", pendingSession.StatusCode)
	}
	_ = pendingSession.Body.Close()
	if got := request(http.MethodGet, "/inventory/read", tokens["pending-subject"], "").StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("unassigned account status = %d, want 403", got)
	}
	var seen int
	if err := db.QueryRow(`SELECT COUNT(*) FROM access_subjects WHERE subject_id='pending-subject'`).Scan(&seen); err != nil || seen != 1 {
		t.Fatalf("pending account was not recorded (count=%d, error=%v)", seen, err)
	}
	var pendingOrg uuid.UUID
	if err := db.QueryRow(`SELECT org_id FROM access_subjects WHERE subject_id='pending-subject'`).Scan(&pendingOrg); err != nil || pendingOrg != testutil.OrgID {
		t.Fatalf("pending account organization = %s, error=%v, want %s", pendingOrg, err, testutil.OrgID)
	}

	permissions := map[authorization.Role]map[string]authorization.Permission{
		RoleStaff: {
			"/inventory/read":     PermInventoryCatalogRead,
			"/inventory/write":    PermInventoryWrite,
			"/movements/read/own": PermMovementsReadOwn,
		},
		RoleSupervisor: {
			"/inventory/read":         PermInventoryCatalogRead,
			"/inventory/balance/read": PermInventoryBalanceRead,
			"/inventory/adjust":       PermInventoryAdjust,
			"/inventory/write":        PermInventoryWrite,
			"/movements/read/own":     PermMovementsReadOwn,
			"/movements/read/all":     PermMovementsReadAll,
		},
		RoleAdmin: {
			"/inventory/read":         PermInventoryCatalogRead,
			"/inventory/balance/read": PermInventoryBalanceRead,
			"/inventory/adjust":       PermInventoryAdjust,
			"/inventory/write":        PermInventoryWrite,
			"/catalog":                PermInventoryCatalogManage,
			"/movements/read/own":     PermMovementsReadOwn,
			"/movements/read/all":     PermMovementsReadAll,
			"/expenses/read":          PermFinanceEntriesRead,
			"/expenses/write":         PermFinanceEntriesWrite,
			"/expenses/export":        PermFinanceEntriesExport,
			"/users/staff/manage":     PermUsersStaffManage,
			"/reports/read":           PermReportsRead,
		},
		RoleSystemAdmin: {
			"/inventory/read":         PermInventoryCatalogRead,
			"/inventory/balance/read": PermInventoryBalanceRead,
			"/inventory/adjust":       PermInventoryAdjust,
			"/inventory/write":        PermInventoryWrite,
			"/catalog":                PermInventoryCatalogManage,
			"/movements/read/own":     PermMovementsReadOwn,
			"/movements/read/all":     PermMovementsReadAll,
			"/expenses/read":          PermFinanceEntriesRead,
			"/expenses/write":         PermFinanceEntriesWrite,
			"/expenses/export":        PermFinanceEntriesExport,
			"/users/staff/manage":     PermUsersStaffManage,
			"/users/admins/manage":    PermUsersAdminsManage,
			"/system/manage":          PermSystemManage,
			"/reports/read":           PermReportsRead,
		},
	}
	for role, assigned := range permissions {
		t.Run(string(role), func(t *testing.T) {
			subject := string(role) + "-subject"
			for path, permission := range testRoutes {
				want := fiber.StatusForbidden
				if assigned[path] == permission {
					want = fiber.StatusNoContent
				}
				if got := request(http.MethodGet, path, tokens[subject], "").StatusCode; got != want {
					t.Errorf("GET %s as %s = %d, want %d", path, role, got, want)
				}
			}
		})
	}

	// Supervisor cannot manage roles (lacks PermIAMAssignmentsManage)
	if got := request(http.MethodPost, "/api/v1/iam/assignments", tokens["supervisor-subject"], `{"subject":"pending-subject","role":"staff"}`).StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("supervisor role assignment status = %d, want 403", got)
	}

	// Admin cannot assign admin or developer role (escalation)
	if got := request(http.MethodPost, "/api/v1/iam/assignments", tokens["admin-subject"], `{"subject":"pending-subject","role":"admin"}`).StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("admin assigning admin role status = %d, want 403", got)
	}
	if got := request(http.MethodPost, "/api/v1/iam/assignments", tokens["admin-subject"], `{"subject":"pending-subject","role":"developer"}`).StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("admin assigning developer role status = %d, want 403", got)
	}

	// Admin cannot revoke an existing developer grant
	var developerGrantID string
	if err := db.QueryRow(`SELECT id::text FROM identity.role_assignments WHERE org_id=$1 AND subject='developer-subject' AND role_key='developer'`, testutil.OrgID).Scan(&developerGrantID); err != nil {
		t.Fatal(err)
	}
	if got := request(http.MethodDelete, "/api/v1/iam/assignments/"+developerGrantID, tokens["admin-subject"], "").StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("admin revoking developer grant status = %d, want 403", got)
	}

	// SystemAdmin can assign admin role to pending subject
	assignedAdmin := request(http.MethodPost, "/api/v1/iam/assignments", tokens["developer-subject"], `{"subject":"pending-subject","role":"admin","reason":"promote"}`)
	if assignedAdmin.StatusCode != fiber.StatusCreated {
		t.Fatalf("developer assigning admin role status = %d, want 201", assignedAdmin.StatusCode)
	}
	var pendingAdminGrant IAMAssignment
	if err := json.NewDecoder(assignedAdmin.Body).Decode(&pendingAdminGrant); err != nil {
		t.Fatal(err)
	}
	_ = assignedAdmin.Body.Close()

	// Admin assigning supervisor to a non-admin subject succeeds
	assignedStaff := request(http.MethodPost, "/api/v1/iam/assignments", tokens["admin-subject"], `{"subject":"staff-subject","role":"supervisor","reason":"shift lead"}`)
	if assignedStaff.StatusCode != fiber.StatusCreated {
		t.Fatalf("admin assigning supervisor to staff status = %d, want 201", assignedStaff.StatusCode)
	}
	_ = assignedStaff.Body.Close()

	// Removing the last admin/developer triggers conflict guard
	// First revoke admin-subject's and pending-subject's admin grants as developer
	var adminGrantID string
	if err := db.QueryRow(`SELECT id::text FROM identity.role_assignments WHERE org_id=$1 AND subject='admin-subject' AND role_key='admin'`, testutil.OrgID).Scan(&adminGrantID); err != nil {
		t.Fatal(err)
	}
	if got := request(http.MethodDelete, "/api/v1/iam/assignments/"+adminGrantID+"?reason=cleanup", tokens["developer-subject"], "").StatusCode; got != fiber.StatusNoContent {
		t.Fatalf("developer revoking admin-subject grant status = %d, want 204", got)
	}
	if got := request(http.MethodDelete, "/api/v1/iam/assignments/"+pendingAdminGrant.ID+"?reason=cleanup", tokens["developer-subject"], "").StatusCode; got != fiber.StatusNoContent {
		t.Fatalf("developer revoking pending-subject admin grant status = %d, want 204", got)
	}
	// A developer grant is Manova-only: the tenant API refuses its revoke as an escalation.
	if got := request(http.MethodDelete, "/api/v1/iam/assignments/"+developerGrantID+"?reason=cleanup", tokens["developer-subject"], "").StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("tenant revoke of a developer grant status = %d, want 403", got)
	}
	// The last-admin guard still protects the final developer grant on the store path.
	developerID, err := uuid.Parse(developerGrantID)
	if err != nil {
		t.Fatal(err)
	}
	if err := NewPostgresAccessStore(db).DeleteRoleAssignmentEntry(tenancy.WithOrg(context.Background(), testutil.OrgID), developerID, "cleanup"); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("store revoke of the last developer = %v, want ErrLastAdmin", err)
	}

	// Listing assignments requires iam.roles.read and returns the subject's grants.
	if got := request(http.MethodGet, "/api/v1/iam/assignments?subject=staff-subject", tokens["staff-subject"], "").StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("staff assignment list status = %d, want 403", got)
	}
	list := request(http.MethodGet, "/api/v1/iam/assignments?subject=staff-subject", tokens["developer-subject"], "")
	if list.StatusCode != fiber.StatusOK {
		t.Fatalf("developer assignment list status = %d, want 200", list.StatusCode)
	}
	var result []IAMAssignment
	if err := json.NewDecoder(list.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	_ = list.Body.Close()
	if len(result) != 2 {
		t.Fatalf("staff-subject assignments = %+v, want 2", result)
	}
}

func TestSessionListsClonedAndCustomRolesAndKeepsPendingAccess(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	if err := SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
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
	store := NewPostgresAccessStore(db)
	authorizer, err := NewAuthorizer(NewPostgresAuthorizationStore(db))
	if err != nil {
		t.Fatal(err)
	}
	authenticator := Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  Repository{Store: store, Sites: iamSites{}},
		Authorizer:  authorizer,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	v1 := app.Group("/api/v1")
	AuthHandler{Authenticator: authenticator}.Register(v1)
	RegisterIAM(v1, authenticator, Repository{Store: store, Sites: iamSites{}, Members: testutil.ActiveMembers{}})
	app.Get("/api/v1/test/finance-read", authenticator.Middleware(PermFinanceEntriesRead), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})
	app.Get("/api/v1/test/finance-read-own", authenticator.Middleware(PermFinanceEntriesReadOwn), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})
	app.Get("/api/v1/test/catalog-manage", authenticator.Middleware(PermInventoryCatalogManage), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,'admin') ON CONFLICT DO NOTHING`, testutil.OrgID, "session-admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO identity.access_subjects(subject_id,org_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, "session-admin", testutil.OrgID); err != nil {
		t.Fatal(err)
	}

	sign := func(subject string) string {
		t.Helper()
		raw, err := orbittoken.SignAccessTokenWithOrg(key, "test-key", subject, testutil.OrgID.String(), time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	do := func(method, path, token, body string) *http.Response {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		if body != "" {
			req.Header.Set("Content-Type", fiber.MIMEApplicationJSON)
		}
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	adminToken := sign("session-admin")

	// Clone cashier via HTTP API and assign only the cloned role to cloned-only.
	cloneResp := do(http.MethodPost, "/api/v1/iam/roles/cashier/clone", adminToken, `{"key":"night_cashier","name":"Night cashier","reason":"clone cashier"}`)
	if cloneResp.StatusCode != fiber.StatusCreated {
		t.Fatalf("clone role status = %d, want 201", cloneResp.StatusCode)
	}
	_ = cloneResp.Body.Close()

	assignClone := do(http.MethodPost, "/api/v1/iam/assignments", adminToken, `{"subject":"cloned-only","role":"night_cashier","reason":"assign cloned cashier"}`)
	if assignClone.StatusCode != fiber.StatusCreated {
		t.Fatalf("assign cloned role status = %d, want 201", assignClone.StatusCode)
	}
	_ = assignClone.Body.Close()

	// Create a custom role with an implies-bearing permission (finance.entries.write -> finance.entries.read)
	// and assign it at two scopes so deduplication, sorting and implies are all exercised.
	createCustom := do(http.MethodPost, "/api/v1/iam/roles", adminToken, `{"key":"entry_writer","name":"Entry writer","permissions":["finance.entries.write"]}`)
	if createCustom.StatusCode != fiber.StatusCreated {
		t.Fatalf("create custom role status = %d, want 201", createCustom.StatusCode)
	}
	_ = createCustom.Body.Close()

	for _, siteID := range []string{uuid.NewString(), uuid.NewString()} {
		assignScoped := do(http.MethodPost, "/api/v1/iam/assignments", adminToken, `{"subject":"scoped-writer","role":"entry_writer","scope":{"type":"site","id":"`+siteID+`"}}`)
		if assignScoped.StatusCode != fiber.StatusCreated {
			t.Fatalf("assign scoped custom role status = %d, want 201", assignScoped.StatusCode)
		}
		_ = assignScoped.Body.Close()
	}

	type sessionBody struct {
		Roles       []string `json:"roles"`
		Permissions []string `json:"permissions"`
	}

	// 1. Cloned-role-only member sees the cloned role and its permissions.
	clonedToken := sign("cloned-only")
	clonedSessionResp := do(http.MethodGet, "/api/v1/auth/session", clonedToken, "")
	if clonedSessionResp.StatusCode != fiber.StatusOK {
		t.Fatalf("cloned-only session status = %d, want 200", clonedSessionResp.StatusCode)
	}
	var clonedSession sessionBody
	if err := json.NewDecoder(clonedSessionResp.Body).Decode(&clonedSession); err != nil {
		t.Fatal(err)
	}
	_ = clonedSessionResp.Body.Close()
	wantRoles := []string{"night_cashier"}
	wantPerms := []string{
		string(PermFinanceEntriesReadOwn),
		string(PermFinanceEntriesWriteOwn),
		string(PermPartiesNamesRead),
		string(PermSalesDayCloseFinalize),
		string(PermSalesDayCloseRead),
		string(PermSalesDayCloseWrite),
		string(PermStructureSitesRead),
	}
	if !slices.Equal(clonedSession.Roles, wantRoles) {
		t.Fatalf("cloned-only session roles = %v, want %v", clonedSession.Roles, wantRoles)
	}
	if !slices.Equal(clonedSession.Permissions, wantPerms) {
		t.Fatalf("cloned-only session permissions = %v, want %v", clonedSession.Permissions, wantPerms)
	}
	if got := do(http.MethodGet, "/api/v1/test/finance-read-own", clonedToken, "").StatusCode; got != fiber.StatusNoContent {
		t.Fatalf("cloned-only finance-read-own status = %d, want 204", got)
	}
	deniedReadAll := do(http.MethodGet, "/api/v1/test/finance-read", clonedToken, "")
	iamCodeError(t, deniedReadAll, fiber.StatusForbidden, "forbidden")
	deniedCatalog := do(http.MethodGet, "/api/v1/test/catalog-manage", clonedToken, "")
	iamCodeError(t, deniedCatalog, fiber.StatusForbidden, "forbidden")

	// 2. Multi-scoped custom-role member gets deduplicated roles and implied permissions.
	writerSessionResp := do(http.MethodGet, "/api/v1/auth/session", sign("scoped-writer"), "")
	if writerSessionResp.StatusCode != fiber.StatusOK {
		t.Fatalf("scoped-writer session status = %d, want 200", writerSessionResp.StatusCode)
	}
	var writerSession sessionBody
	if err := json.NewDecoder(writerSessionResp.Body).Decode(&writerSession); err != nil {
		t.Fatal(err)
	}
	_ = writerSessionResp.Body.Close()
	if !slices.Equal(writerSession.Roles, []string{"entry_writer"}) {
		t.Fatalf("scoped-writer session roles = %v, want [entry_writer]", writerSession.Roles)
	}
	wantWriterPerms := []string{string(PermFinanceEntriesRead), string(PermFinanceEntriesWrite), string(PermFinanceEntriesWriteOwn)}
	if !slices.Equal(writerSession.Permissions, wantWriterPerms) {
		t.Fatalf("scoped-writer session permissions = %v, want %v", writerSession.Permissions, wantWriterPerms)
	}

	// 3. Unassigned subject still gets empty session roles/permissions and access_not_assigned.
	pendingToken := sign("pending-subject")
	pendingSessionResp := do(http.MethodGet, "/api/v1/auth/session", pendingToken, "")
	if pendingSessionResp.StatusCode != fiber.StatusOK {
		t.Fatalf("pending session status = %d, want 200", pendingSessionResp.StatusCode)
	}
	var pendingSession sessionBody
	if err := json.NewDecoder(pendingSessionResp.Body).Decode(&pendingSession); err != nil {
		t.Fatal(err)
	}
	_ = pendingSessionResp.Body.Close()
	if len(pendingSession.Roles) != 0 || len(pendingSession.Permissions) != 0 {
		t.Fatalf("pending session = %+v, want empty roles and permissions", pendingSession)
	}
	pendingDenied := do(http.MethodGet, "/api/v1/test/finance-read", pendingToken, "")
	iamCodeError(t, pendingDenied, fiber.StatusForbidden, "access_not_assigned")
}
