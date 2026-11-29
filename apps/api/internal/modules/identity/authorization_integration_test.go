package identity

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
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
	evaluator, err := NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	authenticator := Authenticator{FallbackOrg: testutil.OrgID, Verifier: verifier, Repository: Repository{Store: NewPostgresAccessStore(db), Evaluator: evaluator}, Evaluator: evaluator}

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
	AuthHandler{Authenticator: authenticator}.Register(app.Group("/api/v1"))
	admin := app.Group("/api/v1/admin", authenticator.Middleware(PermUsersStaffManage))
	admin.Get("/users/roles", Repository{Store: NewPostgresAccessStore(db), Evaluator: evaluator}.ListAssignments)
	admin.Put("/users/:subject/roles", Repository{Store: NewPostgresAccessStore(db), Evaluator: evaluator}.ReplaceAssignment)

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
			"/movements/read/all":     PermMovementsReadAll,
		},
		RoleAdmin: {
			"/inventory/read":         PermInventoryCatalogRead,
			"/inventory/balance/read": PermInventoryBalanceRead,
			"/inventory/adjust":       PermInventoryAdjust,
			"/inventory/write":        PermInventoryWrite,
			"/catalog":                PermInventoryCatalogManage,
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

	// Supervisor cannot manage roles (lacks PermUsersStaffManage)
	if got := request(http.MethodPut, "/api/v1/admin/users/pending-subject/roles", tokens["supervisor-subject"], `{"roles":["staff"]}`).StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("supervisor role assignment status = %d, want 403", got)
	}

	// Admin cannot assign admin or developer role (tiering)
	if got := request(http.MethodPut, "/api/v1/admin/users/pending-subject/roles", tokens["admin-subject"], `{"roles":["admin"]}`).StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("admin assigning admin role status = %d, want 403", got)
	}
	if got := request(http.MethodPut, "/api/v1/admin/users/pending-subject/roles", tokens["admin-subject"], `{"roles":["developer"]}`).StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("admin assigning developer role status = %d, want 403", got)
	}

	// Admin cannot modify an existing admin or developer user
	if got := request(http.MethodPut, "/api/v1/admin/users/developer-subject/roles", tokens["admin-subject"], `{"roles":["staff"]}`).StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("admin modifying developer status = %d, want 403", got)
	}

	// SystemAdmin can assign admin role to pending subject
	assignedAdmin := request(http.MethodPut, "/api/v1/admin/users/pending-subject/roles", tokens["developer-subject"], `{"roles":["admin"]}`)
	if assignedAdmin.StatusCode != fiber.StatusOK {
		t.Fatalf("developer assigning admin role status = %d, want 200", assignedAdmin.StatusCode)
	}
	_ = assignedAdmin.Body.Close()

	// Admin assigning staff to a non-admin subject succeeds
	assignedStaff := request(http.MethodPut, "/api/v1/admin/users/staff-subject/roles", tokens["admin-subject"], `{"roles":["supervisor"]}`)
	if assignedStaff.StatusCode != fiber.StatusOK {
		t.Fatalf("admin assigning supervisor to staff status = %d, want 200", assignedStaff.StatusCode)
	}
	_ = assignedStaff.Body.Close()

	// Removing the last admin/developer triggers conflict guard
	// First remove admin-subject's roles as developer
	_ = request(http.MethodPut, "/api/v1/admin/users/admin-subject/roles", tokens["developer-subject"], `{"roles":["staff"]}`)
	_ = request(http.MethodPut, "/api/v1/admin/users/pending-subject/roles", tokens["developer-subject"], `{"roles":["staff"]}`)
	// Now developer-subject is the only remaining admin/developer. Attempting to demote them should fail with 409
	if got := request(http.MethodPut, "/api/v1/admin/users/developer-subject/roles", tokens["developer-subject"], `{"roles":[]}`).StatusCode; got != fiber.StatusConflict {
		t.Fatalf("removing the last developer status = %d, want 409", got)
	}

	// admin-subject was demoted above, so list as the developer who is still an admin.
	list := request(http.MethodGet, "/api/v1/admin/users/roles?role=staff&access_state=assigned&page=1&page_size=10", tokens["developer-subject"], "")
	if list.StatusCode != fiber.StatusOK {
		t.Fatalf("admin assignment list status = %d, want 200", list.StatusCode)
	}
	var result struct {
		Items []RoleAssignment `json:"items"`
		Total int              `json:"total"`
	}
	if err := json.NewDecoder(list.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	_ = list.Body.Close()
	if result.Total < 2 {
		t.Fatalf("staff assignment filter total = %d, want at least 2", result.Total)
	}
}
