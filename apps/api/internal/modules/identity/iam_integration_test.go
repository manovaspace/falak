package identity

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type iamHarness struct {
	app    *fiber.App
	db     *sql.DB
	store  *PostgresAccessStore
	tokens map[string]string
	key    *rsa.PrivateKey
}

func newIAMHarness(t *testing.T) iamHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := NewPostgresAccessStore(db)
	ctxA := tenancy.WithOrg(context.Background(), testutil.OrgID)
	ctxB := tenancy.WithOrg(context.Background(), identityOtherOrg)

	for subject, ctx := range map[string]context.Context{
		"iam-admin":       ctxA,
		"iam-developer":   ctxA,
		"iam-supervisor":  ctxA,
		"iam-target":      ctxA,
		"iam-b-developer": ctxB,
	} {
		if err := store.TouchSubject(ctx, subject); err != nil {
			t.Fatalf("record subject %s: %v", subject, err)
		}
	}
	if err := SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("seed system roles: %v", err)
	}
	for _, assignment := range []struct {
		ctx     context.Context
		subject string
		role    string
	}{
		{ctxA, "iam-admin", "admin"},
		{ctxA, "iam-developer", "developer"},
		{ctxA, "iam-supervisor", "supervisor"},
		{ctxB, "iam-b-developer", "developer"},
	} {
		if err := store.ReplaceAssignment(assignment.ctx, ReplaceAssignmentInput{
			Subject: assignment.subject, Roles: []string{assignment.role},
			ActorSubject: "fixture", CanManageAdmins: true,
		}); err != nil {
			t.Fatalf("assign %s %s: %v", assignment.subject, assignment.role, err)
		}
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"iam-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	authorizer, err := NewAuthorizer(NewPostgresAuthorizationStore(db))
	if err != nil {
		t.Fatal(err)
	}
	authenticator := Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository: Repository{
			Store: store, Locations: iamLocations{}, Sites: iamSites{}, ScopeContainment: iamContainment{},
		},
		Authorizer: authorizer,
		Evaluator:  evaluator,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	repository := Repository{Store: store, MCPAudit: store, Locations: iamLocations{}, Sites: iamSites{}, ScopeContainment: iamContainment{}, Members: testutil.ActiveMembers{}}
	RegisterIAM(app.Group("/api/v1"), authenticator, repository)

	tokens := make(map[string]string)
	for subject, org := range map[string]uuid.UUID{
		"iam-admin":       testutil.OrgID,
		"iam-developer":   testutil.OrgID,
		"iam-supervisor":  testutil.OrgID,
		"iam-b-developer": identityOtherOrg,
	} {
		token, err := orbittoken.SignAccessTokenWithOrg(key, "iam-key", subject, org.String(), time.Now().Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		tokens[subject] = token
	}
	return iamHarness{app: app, db: db, store: store, tokens: tokens, key: key}
}

// token signs an access token for a subject in one organization with the
// harness key, for subjects the harness does not sign in up front.
func (h iamHarness) token(t *testing.T, subject string, org uuid.UUID) string {
	t.Helper()
	token, err := orbittoken.SignAccessTokenWithOrg(h.key, "iam-key", subject, org.String(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

type iamLocations struct{}

func (iamLocations) LocationExists(context.Context, uuid.UUID) (bool, error) { return true, nil }

type iamSites struct{}

func (iamSites) SiteExists(context.Context, uuid.UUID) (bool, error) { return true, nil }

type iamContainment struct{}

func (iamContainment) LocationSite(context.Context, uuid.UUID) (uuid.UUID, bool, error) {
	return uuid.Nil, false, nil
}

func (iamContainment) LocationsBySite(context.Context, uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func (h iamHarness) request(t *testing.T, method, path, subject string, body any) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, reader)
	if subject != "" {
		request.Header.Set("Authorization", "Bearer "+h.tokens[subject])
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := h.app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func iamDecode[T any](t *testing.T, response *http.Response) T {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var value T
	if err := json.NewDecoder(response.Body).Decode(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func iamCodeError(t *testing.T, response *http.Response, status int, code string) {
	t.Helper()
	if response.StatusCode != status {
		body, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		t.Fatalf("status = %d, want %d; body = %s", response.StatusCode, status, body)
	}
	envelope := iamDecode[middleware.ErrorResponse](t, response)
	if envelope.Error != code {
		t.Fatalf("code = %q, want %q", envelope.Error, code)
	}
}

func iamStatus(t *testing.T, response *http.Response, status int) {
	t.Helper()
	if response.StatusCode != status {
		body, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		t.Fatalf("status = %d, want %d; body = %s", response.StatusCode, status, body)
	}
}

// TestIAMRoleAndAssignmentContract covers every /iam route plus the escalation,
// system-role, role-in-use, unknown-permission and cross-organization rules.
func TestIAMRoleAndAssignmentContract(t *testing.T) {
	h := newIAMHarness(t)

	permissions := h.request(t, http.MethodGet, "/api/v1/iam/permissions", "iam-admin", nil)
	iamStatus(t, permissions, http.StatusOK)
	groups := iamDecode[[]IAMPermissionGroup](t, permissions)
	foundManage := false
	for _, group := range groups {
		for _, permission := range group.Permissions {
			if permission.Key == string(PermIAMRolesManage) &&
				permission.TitleFA != "" &&
				permission.TitleEN != "" &&
				permission.Description != "" &&
				permission.Risk != "" &&
				len(permission.Scopes) > 0 {
				foundManage = true
			}
		}
	}
	if !foundManage {
		t.Fatalf("permission catalog does not contain %s with full metadata", PermIAMRolesManage)
	}

	roles := h.request(t, http.MethodGet, "/api/v1/iam/roles", "iam-admin", nil)
	iamStatus(t, roles, http.StatusOK)
	roleList := iamDecode[[]IAMRole](t, roles)
	for _, role := range roleList {
		if role.Key == string(RoleDeveloper) {
			t.Fatalf("GET /iam/roles lists the Manova-only developer role: %+v", role)
		}
	}

	created := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-admin", roleInput{
		Key: "barista", Name: "Barista",
		Permissions: []string{string(PermInventoryCatalogRead), string(PermReportsRead)},
	})
	iamStatus(t, created, http.StatusCreated)
	createdRole := iamDecode[IAMRole](t, created)
	if createdRole.Key != "barista" || createdRole.System || len(createdRole.Permissions) != 2 {
		t.Fatalf("created role = %+v", createdRole)
	}

	escalated := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-admin", roleInput{
		Key: "escalated-custom", Name: "Escalated custom", Permissions: []string{string(PermUsersAdminsManage)},
	})
	iamCodeError(t, escalated, http.StatusForbidden, "role_escalation")

	unknown := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-admin", roleInput{
		Key: "unknown", Name: "Unknown", Permissions: []string{"not.in.the.catalog"},
	})
	iamCodeError(t, unknown, http.StatusBadRequest, "unknown_permission")

	// developer is Manova-only, so the refusal comes before the system-role check.
	systemEdit := h.request(t, http.MethodPatch, "/api/v1/iam/roles/developer", "iam-admin", rolePatch{
		Name: stringPointer("Renamed developer"),
	})
	iamCodeError(t, systemEdit, http.StatusForbidden, "role_escalation")

	updated := h.request(t, http.MethodPatch, "/api/v1/iam/roles/barista", "iam-admin", rolePatch{
		Name:        stringPointer("Head barista"),
		Permissions: stringSlicePointer([]string{string(PermInventoryCatalogRead)}),
	})
	iamStatus(t, updated, http.StatusOK)
	updatedRole := iamDecode[IAMRole](t, updated)
	if updatedRole.Name != "Head barista" || len(updatedRole.Permissions) != 1 {
		t.Fatalf("updated role = %+v", updatedRole)
	}

	escalatingEdit := h.request(t, http.MethodPatch, "/api/v1/iam/roles/barista", "iam-admin", rolePatch{
		Permissions: stringSlicePointer([]string{string(PermUsersAdminsManage)}),
	})
	iamCodeError(t, escalatingEdit, http.StatusForbidden, "role_escalation")

	assigned := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", assignmentInput{
		Subject: "iam-target", Role: "barista",
	})
	iamStatus(t, assigned, http.StatusCreated)
	assignment := iamDecode[IAMAssignment](t, assigned)
	if assignment.ID == "" || assignment.Subject != "iam-target" || assignment.Role != "barista" || assignment.Scope != nil {
		t.Fatalf("assignment = %+v", assignment)
	}

	listed := h.request(t, http.MethodGet, "/api/v1/iam/assignments?subject=iam-target", "iam-admin", nil)
	iamStatus(t, listed, http.StatusOK)
	assignments := iamDecode[[]IAMAssignment](t, listed)
	if len(assignments) != 1 || assignments[0].ID != assignment.ID {
		t.Fatalf("assignments = %+v, want the created assignment", assignments)
	}

	inUse := h.request(t, http.MethodDelete, "/api/v1/iam/roles/barista", "iam-admin", nil)
	iamCodeError(t, inUse, http.StatusConflict, "role_in_use")

	deleted := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+assignment.ID, "iam-admin", nil)
	iamStatus(t, deleted, http.StatusNoContent)
	_ = deleted.Body.Close()

	removed := h.request(t, http.MethodDelete, "/api/v1/iam/roles/barista", "iam-admin", nil)
	iamStatus(t, removed, http.StatusNoContent)
	_ = removed.Body.Close()

	crossOrgRole := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-developer", roleInput{
		Key: "cross-org", Name: "Cross org", Permissions: []string{string(PermInventoryCatalogRead)},
	})
	iamStatus(t, crossOrgRole, http.StatusCreated)
	_ = crossOrgRole.Body.Close()
	crossOrgEdit := h.request(t, http.MethodPatch, "/api/v1/iam/roles/cross-org", "iam-b-developer", rolePatch{
		Name: stringPointer("Not mine"),
	})
	iamCodeError(t, crossOrgEdit, http.StatusNotFound, "role_not_found")

	elevated := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-developer", roleInput{
		Key: "elevated", Name: "Elevated", Permissions: []string{string(PermUsersAdminsManage)}, Reason: "test",
	})
	iamStatus(t, elevated, http.StatusCreated)
	_ = elevated.Body.Close()
	assignEscalated := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", assignmentInput{
		Subject: "iam-target", Role: "elevated",
	})
	iamCodeError(t, assignEscalated, http.StatusForbidden, "role_escalation")

	deniedRead := h.request(t, http.MethodGet, "/api/v1/iam/roles", "iam-supervisor", nil)
	iamStatus(t, deniedRead, http.StatusForbidden)
	_ = deniedRead.Body.Close()
}

// TestIAMLastAdminGuard keeps the final org-wide admin or developer grant.
func TestIAMLastAdminGuard(t *testing.T) {
	h := newIAMHarness(t)

	assignments := h.request(t, http.MethodGet, "/api/v1/iam/assignments?subject=iam-b-developer", "iam-b-developer", nil)
	iamStatus(t, assignments, http.StatusOK)
	entries := iamDecode[[]IAMAssignment](t, assignments)
	if len(entries) != 1 {
		t.Fatalf("assignments = %+v, want one", entries)
	}
	// A tenant caller cannot revoke a developer grant at all, so the last-admin
	// guard is checked on the store path that the staff tooling uses.
	removed := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+entries[0].ID+"?reason=cleanup", "iam-b-developer", nil)
	iamCodeError(t, removed, http.StatusForbidden, "role_escalation")

	id, err := uuid.Parse(entries[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	ctxB := tenancy.WithOrg(context.Background(), identityOtherOrg)
	if err := h.store.DeleteRoleAssignmentEntry(ctxB, id, "staff-test"); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("store revoke of the last developer = %v, want ErrLastAdmin", err)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func stringPointer(value string) *string { return &value }

func stringSlicePointer(value []string) *[]string { return &value }

// TestIAMPrivilegedGrantsAndRevokes covers the privileged-role rules against the
// database: an Admin cannot grant or revoke Owner, Admin or Developer, an Owner
// can, and a revoke of another organization's grant is not found.
func TestIAMPrivilegedGrantsAndRevokes(t *testing.T) {
	h := newIAMHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	ctxB := tenancy.WithOrg(context.Background(), identityOtherOrg)

	for _, subject := range []string{"iam-owner", "iam-second"} {
		if err := h.store.TouchSubject(ctx, subject); err != nil {
			t.Fatalf("record subject %s: %v", subject, err)
		}
	}
	ownerGrant, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "iam-owner", Role: string(RoleOwner), ActorSubject: "fixture",
	})
	if err != nil {
		t.Fatalf("grant owner: %v", err)
	}
	h.tokens["iam-owner"] = h.token(t, "iam-owner", testutil.OrgID)

	for _, role := range []string{"admin", "owner", "developer"} {
		denied := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", assignmentInput{
			Subject: "iam-target", Role: role,
		})
		iamCodeError(t, denied, http.StatusForbidden, "role_escalation")
	}
	plain := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", assignmentInput{
		Subject: "iam-target", Role: "supervisor", Reason: "test",
	})
	iamStatus(t, plain, http.StatusCreated)
	_ = plain.Body.Close()

	adminByOwner := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-owner", assignmentInput{
		Subject: "iam-target", Role: "admin", Reason: "test",
	})
	iamStatus(t, adminByOwner, http.StatusCreated)
	adminGrant := iamDecode[IAMAssignment](t, adminByOwner)

	adminByDeveloper := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-developer", assignmentInput{
		Subject: "iam-second", Role: "admin", Reason: "test",
	})
	iamStatus(t, adminByDeveloper, http.StatusCreated)
	_ = adminByDeveloper.Body.Close()

	supervisors, err := h.store.ListRoleAssignmentEntries(ctx, "iam-supervisor")
	if err != nil || len(supervisors) != 1 {
		t.Fatalf("supervisor grants = %+v, %v; want one", supervisors, err)
	}
	plainRevoke := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+supervisors[0].ID.String()+"?reason=test", "iam-admin", nil)
	iamStatus(t, plainRevoke, http.StatusNoContent)
	_ = plainRevoke.Body.Close()

	adminRevoke := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+adminGrant.ID, "iam-admin", nil)
	iamCodeError(t, adminRevoke, http.StatusForbidden, "role_escalation")
	ownerRevoke := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+ownerGrant.ID.String(), "iam-admin", nil)
	iamCodeError(t, ownerRevoke, http.StatusForbidden, "role_escalation")

	ownerAdminRevoke := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+adminGrant.ID+"?reason=test", "iam-owner", nil)
	iamStatus(t, ownerAdminRevoke, http.StatusNoContent)
	_ = ownerAdminRevoke.Body.Close()

	bGrants, err := h.store.ListRoleAssignmentEntries(ctxB, "iam-b-developer")
	if err != nil || len(bGrants) != 1 {
		t.Fatalf("org B grants = %+v, %v; want one", bGrants, err)
	}
	otherOrg := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+bGrants[0].ID.String(), "iam-admin", nil)
	iamCodeError(t, otherOrg, http.StatusNotFound, "assignment_not_found")
}

// TestIAMMemberDisplayName covers PUT /api/v1/iam/members/:subject/display-name:
// iam.assignments.manage is required, admins cannot rename admin/developer
// accounts without users.admins.manage, whitespace is normalized, and unknown
// subjects return 404.
func TestIAMMemberDisplayName(t *testing.T) {
	h := newIAMHarness(t)

	denied := h.request(t, http.MethodPut, "/api/v1/iam/members/iam-target/display-name", "iam-supervisor", map[string]string{"display_name": "Sara"})
	iamStatus(t, denied, http.StatusForbidden)
	_ = denied.Body.Close()

	renamed := h.request(t, http.MethodPut, "/api/v1/iam/members/iam-target/display-name", "iam-admin", map[string]string{"display_name": "  Sara   Rad  "})
	iamStatus(t, renamed, http.StatusOK)
	body := iamDecode[map[string]string](t, renamed)
	if body["subject"] != "iam-target" || body["display_name"] != "Sara Rad" {
		t.Fatalf("rename body = %+v, want normalized Sara Rad", body)
	}

	adminDenied := h.request(t, http.MethodPut, "/api/v1/iam/members/iam-developer/display-name", "iam-admin", map[string]string{"display_name": "Dev"})
	iamCodeError(t, adminDenied, http.StatusForbidden, "account_rename_forbidden")

	devAllowed := h.request(t, http.MethodPut, "/api/v1/iam/members/iam-developer/display-name", "iam-developer", map[string]string{"display_name": "Lead Dev"})
	iamStatus(t, devAllowed, http.StatusOK)
	devBody := iamDecode[map[string]string](t, devAllowed)
	if devBody["display_name"] != "Lead Dev" {
		t.Fatalf("developer rename body = %+v", devBody)
	}

	missing := h.request(t, http.MethodPut, "/api/v1/iam/members/no-such-subject/display-name", "iam-admin", map[string]string{"display_name": "Someone"})
	iamCodeError(t, missing, http.StatusNotFound, "not_found")

	blank := h.request(t, http.MethodPut, "/api/v1/iam/members/iam-target/display-name", "iam-admin", map[string]string{"display_name": "   "})
	iamCodeError(t, blank, http.StatusBadRequest, "invalid_display_name")
}

// TestIAMDeveloperIsManovaOnly covers the Manova-only developer role against the
// database. No tenant caller grants, revokes, edits, clones or deletes it, not
// even an Owner or a developer, and GET /iam/roles omits it. The store path that
// cmd/assign-role uses still assigns it, its grant stays listed, and a developer
// grant never counts as the tenant's owner.
func TestIAMDeveloperIsManovaOnly(t *testing.T) {
	h := newIAMHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	for _, subject := range []string{"iam-owner", "iam-staff-dev"} {
		if err := h.store.TouchSubject(ctx, subject); err != nil {
			t.Fatalf("record subject %s: %v", subject, err)
		}
	}
	ownerGrant, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "iam-owner", Role: string(RoleOwner), ActorSubject: "fixture",
	})
	if err != nil {
		t.Fatalf("grant owner: %v", err)
	}
	h.tokens["iam-owner"] = h.token(t, "iam-owner", testutil.OrgID)

	staffGrant, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "iam-staff-dev", Role: string(RoleDeveloper), ActorSubject: "cmd-assign-role",
	})
	if err != nil {
		t.Fatalf("staff path grant developer: %v", err)
	}

	custom := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-owner", roleInput{
		Key: "ops-two", Name: "Ops two", Permissions: []string{string(PermInventoryCatalogRead)}, Reason: "test",
	})
	iamStatus(t, custom, http.StatusCreated)
	_ = custom.Body.Close()

	refused := []struct {
		name, method, path, subject string
		body                        any
	}{
		{"owner grants developer", http.MethodPost, "/api/v1/iam/assignments", "iam-owner", assignmentInput{Subject: "iam-target", Role: "developer", Reason: "test"}},
		{"developer grants developer", http.MethodPost, "/api/v1/iam/assignments", "iam-developer", assignmentInput{Subject: "iam-target", Role: "developer", Reason: "test"}},
		{"owner revokes developer", http.MethodDelete, "/api/v1/iam/assignments/" + staffGrant.ID.String() + "?reason=test", "iam-owner", nil},
		{"owner changes developer expiry", http.MethodPatch, "/api/v1/iam/assignments/" + staffGrant.ID.String(), "iam-owner", map[string]any{"expires_at": nil, "reason": "test"}},
		{"owner renames developer", http.MethodPatch, "/api/v1/iam/roles/developer", "iam-owner", rolePatch{Name: stringPointer("Renamed"), Reason: "test"}},
		{"owner deletes developer", http.MethodDelete, "/api/v1/iam/roles/developer", "iam-owner", nil},
		{"owner clones developer", http.MethodPost, "/api/v1/iam/roles/developer/clone", "iam-owner", roleCloneInput{Key: "dev-copy", Name: "Copy", Reason: "test"}},
		{"owner moves holders into developer", http.MethodDelete, "/api/v1/iam/roles/ops-two?move_to=developer&reason=test", "iam-owner", nil},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			response := h.request(t, tt.method, tt.path, tt.subject, tt.body)
			iamCodeError(t, response, http.StatusForbidden, "role_escalation")
		})
	}

	roles := h.request(t, http.MethodGet, "/api/v1/iam/roles", "iam-owner", nil)
	iamStatus(t, roles, http.StatusOK)
	roleList := iamDecode[[]IAMRole](t, roles)
	keys := make(map[string]bool, len(roleList))
	for _, role := range roleList {
		keys[role.Key] = true
	}
	if keys[string(RoleDeveloper)] || !keys[string(RoleOwner)] || !keys["ops-two"] {
		t.Fatalf("GET /iam/roles keys = %v, want owner and ops-two without developer", keys)
	}

	grants, err := h.store.ListRoleAssignmentEntries(ctx, "iam-staff-dev")
	if err != nil || len(grants) != 1 || grants[0].Role != string(RoleDeveloper) || grants[0].ID != staffGrant.ID {
		t.Fatalf("developer grant after refused writes = %+v, %v; want the staff grant intact", grants, err)
	}
	listed := h.request(t, http.MethodGet, "/api/v1/iam/assignments?subject=iam-staff-dev", "iam-owner", nil)
	iamStatus(t, listed, http.StatusOK)
	assignments := iamDecode[[]IAMAssignment](t, listed)
	if len(assignments) != 1 || assignments[0].Role != string(RoleDeveloper) {
		t.Fatalf("assignments listing = %+v, want the developer grant", assignments)
	}
	review := h.request(t, http.MethodGet, "/api/v1/iam/review/members/iam-staff-dev", "iam-owner", nil)
	iamStatus(t, review, http.StatusOK)
	if body := iamDecode[map[string]any](t, review); !strings.Contains(fmt.Sprint(body), string(RoleDeveloper)) {
		t.Fatalf("access review of the developer member = %v, want the developer grant shown", body)
	}

	// A developer grant does not count as an owner, so the only owner stays protected.
	lastOwner := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+ownerGrant.ID.String()+"?reason=test", "iam-owner", nil)
	iamCodeError(t, lastOwner, http.StatusConflict, "last_owner")
}
