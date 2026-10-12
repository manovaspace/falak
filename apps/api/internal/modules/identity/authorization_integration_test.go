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

	"github.com/gofiber/fiber/v2"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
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
	authenticator := Authenticator{Verifier: verifier, Repository: Repository{DB: db}, Evaluator: evaluator}

	app := fiber.New()
	for route, permission := range map[string]authorization.Permission{
		"/inventory/read":     PermissionInventoryRead,
		"/inventory/write":    PermissionInventoryWrite,
		"/catalog":            PermissionCatalogManage,
		"/receipts/read":      PermissionReceiptsRead,
		"/receipts/write":     PermissionReceiptsWrite,
		"/receipts/export":    PermissionReceiptsExport,
		"/users/roles/manage": PermissionRolesManage,
	} {
		app.Get(route, authenticator.Middleware(permission), func(c *fiber.Ctx) error {
			return c.SendStatus(fiber.StatusNoContent)
		})
	}
	AuthHandler{Authenticator: authenticator}.Register(app.Group("/api/v1"))
	admin := app.Group("/api/v1/admin", authenticator.Middleware(PermissionRolesManage))
	admin.Get("/users/roles", Repository{DB: db}.ListAssignments)
	admin.Put("/users/:subject/roles", Repository{DB: db}.ReplaceAssignment)

	for _, role := range []string{"staff", "manager", "admin"} {
		subject := role + "-subject"
		if _, err := db.Exec(`INSERT INTO fryto_user_roles(subject_id,role,assigned_by) VALUES($1,$2,'test')`, subject, role); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO fryto_access_subjects(subject_id) SELECT subject_id FROM fryto_user_roles`); err != nil {
		t.Fatal(err)
	}
	tokens := make(map[string]string)
	for _, subject := range []string{"pending-subject", "staff-subject", "manager-subject", "admin-subject"} {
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
		response, err := app.Test(req, -1)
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
	if err := db.QueryRow(`SELECT COUNT(*) FROM fryto_access_subjects WHERE subject_id='pending-subject'`).Scan(&seen); err != nil || seen != 1 {
		t.Fatalf("pending account was not recorded (count=%d, error=%v)", seen, err)
	}

	permissions := map[authorization.Role]map[string]authorization.Permission{
		RoleStaff: {
			"/inventory/read": PermissionInventoryRead, "/inventory/write": PermissionInventoryWrite,
		},
		RoleManager: {
			"/inventory/read": PermissionInventoryRead, "/inventory/write": PermissionInventoryWrite,
			"/receipts/read": PermissionReceiptsRead, "/receipts/write": PermissionReceiptsWrite,
			"/receipts/export": PermissionReceiptsExport,
		},
		RoleAdmin: {
			"/inventory/read": PermissionInventoryRead, "/inventory/write": PermissionInventoryWrite,
			"/catalog": PermissionCatalogManage, "/receipts/read": PermissionReceiptsRead,
			"/receipts/write": PermissionReceiptsWrite, "/receipts/export": PermissionReceiptsExport,
			"/users/roles/manage": PermissionRolesManage,
		},
	}
	for role, assigned := range permissions {
		t.Run(string(role), func(t *testing.T) {
			subject := string(role) + "-subject"
			for path, permission := range map[string]authorization.Permission{
				"/inventory/read":     PermissionInventoryRead,
				"/inventory/write":    PermissionInventoryWrite,
				"/catalog":            PermissionCatalogManage,
				"/receipts/read":      PermissionReceiptsRead,
				"/receipts/write":     PermissionReceiptsWrite,
				"/receipts/export":    PermissionReceiptsExport,
				"/users/roles/manage": PermissionRolesManage,
			} {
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

	if got := request(http.MethodPut, "/api/v1/admin/users/pending-subject/roles", tokens["manager-subject"], `{"roles":["staff"]}`).StatusCode; got != fiber.StatusForbidden {
		t.Fatalf("manager role assignment status = %d, want 403", got)
	}
	if got := request(http.MethodPut, "/api/v1/admin/users/admin-subject/roles", tokens["admin-subject"], `{"roles":[]}`).StatusCode; got != fiber.StatusConflict {
		t.Fatalf("removing the last admin status = %d, want 409", got)
	}
	assigned := request(http.MethodPut, "/api/v1/admin/users/pending-subject/roles", tokens["admin-subject"], `{"roles":["staff"]}`)
	if assigned.StatusCode != fiber.StatusOK {
		t.Fatalf("admin assigning pending subject status = %d, want 200", assigned.StatusCode)
	}
	_ = assigned.Body.Close()
	list := request(http.MethodGet, "/api/v1/admin/users/roles?role=staff&access_state=assigned&page=1&page_size=10", tokens["admin-subject"], "")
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
	if result.Total != 2 {
		t.Fatalf("staff assignment filter total = %d, want existing staff plus newly assigned user", result.Total)
	}
	foundPending := false
	for _, item := range result.Items {
		if item.Subject == "pending-subject" && len(item.Roles) == 1 && item.Roles[0] == "staff" {
			foundPending = true
		}
	}
	if !foundPending {
		t.Fatalf("assignment listing did not include the newly assigned subject: %+v", result.Items)
	}
}
