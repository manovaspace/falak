package identity

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func attachTestRoleAuthorization(c fiber.Ctx, subject string, orgID uuid.UUID, role authorization.Role) {
	store := memstore.New()
	orgStr := orgID.String()
	store.SetRoles(orgStr, SystemRoles())
	if role != "" {
		store.SetAssignments(orgStr, subject, []authorization.Assignment{
			{OrgID: orgStr, Subject: subject, RoleKey: string(role)},
		})
	}
	authz, err := NewAuthorizer(store)
	if err != nil {
		panic(err)
	}
	var roles []authorization.Role
	if role != "" {
		roles = []authorization.Role{role}
	}
	principal := Principal{Subject: subject, OrgID: orgID, Roles: roles}
	c.Locals("principal", principal)
	c.Locals("checker", authz)
	c.SetContext(WithAuthorization(c.Context(), authz, principal.AuthorizationPrincipal()))
}

// Each refusal below is returned before the store is read, so a zero
// Repository exercises the validation paths without a database.
func TestIAMRefusalsCarryCodes(t *testing.T) {
	repository := Repository{}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Post("/iam/roles", repository.CreateRole)
	app.Patch("/iam/roles/:key", repository.UpdateRole)
	app.Post("/iam/assignments", repository.CreateRoleAssignment)
	app.Delete("/iam/assignments/:id", repository.DeleteRoleAssignment)
	app.Put("/iam/members/:subject/display-name", repository.UpdateAccountDisplayName)

	store, _ := iamEscalationFixture()
	scopedRepo := Repository{Store: store, Members: testutil.ActiveMembers{}}
	scopedApp := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	scopedApp.Post("/iam/assignments", scopedRepo.CreateRoleAssignment)

	tests := []struct {
		name, method, path, body string
		status                   int
		code                     string
		targetApp                *fiber.App
	}{
		{"role body is not JSON", http.MethodPost, "/iam/roles", `not-json`, http.StatusBadRequest, "invalid_role", app},
		{"role key is empty", http.MethodPost, "/iam/roles", `{"key":"","name":"Ops","permissions":[]}`, http.StatusBadRequest, "invalid_role", app},
		{"unknown permission", http.MethodPost, "/iam/roles", `{"key":"ops","name":"Ops","permissions":["no.such.permission"]}`, http.StatusBadRequest, "unknown_permission", app},
		{"patch without fields", http.MethodPatch, "/iam/roles/ops", `{}`, http.StatusBadRequest, "invalid_role", app},
		{"assignment id is not a UUID", http.MethodDelete, "/iam/assignments/not-a-uuid", "", http.StatusNotFound, "assignment_not_found", app},
		{"assignment body is not JSON", http.MethodPost, "/iam/assignments", `not-json`, http.StatusBadRequest, "invalid_assignment", app},
		{"assignment subject is empty", http.MethodPost, "/iam/assignments", `{"subject":"","role":"staff"}`, http.StatusBadRequest, "invalid_subject", app},
		{"assignment role is unknown", http.MethodPost, "/iam/assignments", `{"subject":"sub-1","role":"no-such-role"}`, http.StatusNotFound, "role_not_found", scopedApp},
		{"assignment scope type is unknown", http.MethodPost, "/iam/assignments", `{"subject":"sub-1","role":"staff","scope":{"type":"team","id":"x"}}`, http.StatusBadRequest, "invalid_scope", scopedApp},
		{"location scope without a location validator", http.MethodPost, "/iam/assignments", `{"subject":"sub-1","role":"staff","scope":{"type":"location","id":"0b8e2f2c-8f5e-4a53-9a0b-1f0c1d2e3f40"}}`, http.StatusNotFound, "location_not_found", scopedApp},
		{"display name body is not JSON", http.MethodPut, "/iam/members/sub-1/display-name", `not-json`, http.StatusBadRequest, "display_name_required", app},
		{"display name is blank", http.MethodPut, "/iam/members/sub-1/display-name", `{"display_name":"   "}`, http.StatusBadRequest, "invalid_display_name", app},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			response, err := tt.targetApp.Test(request, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			iamCodeError(t, response, tt.status, tt.code)
		})
	}
}

// iamEscalationStore is an in-memory AccessStore for the grant and revoke
// matrix. Methods the matrix does not reach stay nil and panic if called.
type iamEscalationStore struct {
	AccessStore
	roles       []RoleDefinition
	assignments []AssignmentEntry
}

func (s *iamEscalationStore) ListRoleDefinitions(context.Context) ([]RoleDefinition, error) {
	return s.roles, nil
}

func (s *iamEscalationStore) ListRoleAssignmentEntries(_ context.Context, subject string) ([]AssignmentEntry, error) {
	var entries []AssignmentEntry
	for _, entry := range s.assignments {
		if entry.Subject == subject {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}

func (s *iamEscalationStore) CreateRoleAssignmentEntry(_ context.Context, input CreateRoleAssignmentInput) (AssignmentEntry, error) {
	entry := AssignmentEntry{ID: uuid.New(), Subject: input.Subject, Role: input.Role, ScopeType: input.ScopeType, ScopeID: input.ScopeID}
	s.assignments = append(s.assignments, entry)
	return entry, nil
}

func (s *iamEscalationStore) DeleteRoleAssignmentEntry(_ context.Context, id uuid.UUID, _ string) error {
	for i, entry := range s.assignments {
		if entry.ID == id {
			s.assignments = append(s.assignments[:i], s.assignments[i+1:]...)
			return nil
		}
	}
	return ErrAssignmentNotFound
}

func (s *iamEscalationStore) GetRoleAssignmentEntry(_ context.Context, id uuid.UUID) (AssignmentEntry, error) {
	for _, entry := range s.assignments {
		if entry.ID == id {
			return entry, nil
		}
	}
	return AssignmentEntry{}, ErrAssignmentNotFound
}

// iamEscalationFixture is one organization: owner-user holds Owner, admin-user
// and other-admin hold Admin, developer-user holds Developer and target-user
// holds Staff. The grant ids are keyed by name.
func iamEscalationFixture() (*iamEscalationStore, map[string]uuid.UUID) {
	store := &iamEscalationStore{}
	for _, def := range SystemRoles() {
		store.roles = append(store.roles, RoleDefinition{Key: def.Key, Name: def.Key, System: def.System, Permissions: def.Permissions})
	}
	grants := make(map[string]uuid.UUID)
	add := func(name, subject, role string) {
		id := uuid.New()
		grants[name] = id
		store.assignments = append(store.assignments, AssignmentEntry{ID: id, Subject: subject, Role: role})
	}
	add("owner", "owner-user", string(RoleOwner))
	add("developer", "developer-user", string(RoleDeveloper))
	add("admin-self", "admin-user", string(RoleAdmin))
	add("admin-other", "other-admin", string(RoleAdmin))
	add("staff", "target-user", string(RoleStaff))
	return store, grants
}

// iamEscalationApp mounts the two assignment routes with the caller as the
// principal, the way the authenticator sets it.
func iamEscalationApp(store *iamEscalationStore, caller string, role authorization.Role) *fiber.App {
	return iamGrantApp(store, caller, role, testutil.ActiveMembers{})
}

// iamGrantApp is iamEscalationApp with the membership port the grant checks.
func iamGrantApp(store *iamEscalationStore, caller string, role authorization.Role, members MembershipPort) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	orgID := uuid.New()
	app.Use(func(c fiber.Ctx) error {
		attachTestRoleAuthorization(c, caller, orgID, role)
		return c.Next()
	})
	repository := Repository{Store: store, Members: members}
	app.Post("/iam/assignments", repository.CreateRoleAssignment)
	app.Delete("/iam/assignments/:id", repository.DeleteRoleAssignment)
	return app
}

// TestIAMPrivilegedAssignmentsNeedUsersAdminsManage covers the Admin and Owner
// rules: only a holder of users.admins.manage grants or revokes Owner, Admin,
// Developer or any role with an iam.* or users.* permission, and a grant needs
// an active member of the organization.
func TestIAMPrivilegedAssignmentsNeedUsersAdminsManage(t *testing.T) {
	tests := []struct {
		name    string
		caller  string
		role    authorization.Role
		method  string
		grant   string // existing grant to delete, by fixture name
		unknown bool   // delete an id that is not in the organization
		body    string
		status  int
		code    string // empty when the status alone is the contract
	}{
		{"admin grants admin", "admin-user", RoleAdmin, http.MethodPost, "", false, `{"subject":"target-user","role":"admin"}`, http.StatusForbidden, "role_escalation"},
		{"admin grants owner", "admin-user", RoleAdmin, http.MethodPost, "", false, `{"subject":"target-user","role":"owner"}`, http.StatusForbidden, "role_escalation"},
		{"admin grants developer", "admin-user", RoleAdmin, http.MethodPost, "", false, `{"subject":"target-user","role":"developer"}`, http.StatusForbidden, "role_escalation"},
		{"admin grants a plain member role", "admin-user", RoleAdmin, http.MethodPost, "", false, `{"subject":"target-user","role":"staff"}`, http.StatusCreated, ""},
		{"owner grants admin", "owner-user", RoleOwner, http.MethodPost, "", false, `{"subject":"target-user","role":"admin","reason":"promote"}`, http.StatusCreated, ""},
		{"developer grants admin", "developer-user", RoleDeveloper, http.MethodPost, "", false, `{"subject":"target-user","role":"admin","reason":"promote"}`, http.StatusCreated, ""},
		{"admin deletes another admin's grant", "admin-user", RoleAdmin, http.MethodDelete, "admin-other", false, "", http.StatusForbidden, "role_escalation"},
		{"admin deletes an owner's grant", "admin-user", RoleAdmin, http.MethodDelete, "owner", false, "", http.StatusForbidden, "role_escalation"},
		{"admin deletes a plain member grant", "admin-user", RoleAdmin, http.MethodDelete, "staff", false, "", http.StatusNoContent, ""},
		{"owner deletes an admin's grant", "owner-user", RoleOwner, http.MethodDelete, "admin-other", false, `{"reason":"offboarding"}`, http.StatusNoContent, ""},
		{"delete an id outside the organization", "admin-user", RoleAdmin, http.MethodDelete, "", true, "", http.StatusNotFound, "assignment_not_found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, grants := iamEscalationFixture()
			app := iamEscalationApp(store, tt.caller, tt.role)
			path := "/iam/assignments"
			if tt.grant != "" {
				path += "/" + grants[tt.grant].String()
			}
			if tt.unknown {
				path += "/" + uuid.New().String()
			}
			request := httptest.NewRequest(tt.method, path, strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			if tt.code == "" {
				if response.StatusCode != tt.status {
					t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
				}
				_ = response.Body.Close()
				return
			}
			iamCodeError(t, response, tt.status, tt.code)
		})
	}
}

func (s *iamEscalationStore) CreateRoleDefinition(_ context.Context, role RoleDefinition, _ string) error {
	s.roles = append(s.roles, role)
	return nil
}

func (s *iamEscalationStore) UpdateRoleDefinition(_ context.Context, key, name string, permissions []authorization.Permission, _ string) error {
	for i := range s.roles {
		if s.roles[i].Key == key {
			s.roles[i].Name = name
			s.roles[i].Permissions = permissions
			return nil
		}
	}
	return ErrRoleNotFound
}

// iamRoleWriteFixture is the escalation fixture plus three custom roles: ops
// holds one catalog permission, auditor holds only iam.audit.read and
// role-admin holds iam.roles.manage, a privileged permission.
func iamRoleWriteFixture() (*iamEscalationStore, map[string]uuid.UUID) {
	store, grants := iamEscalationFixture()
	store.roles = append(store.roles,
		RoleDefinition{Key: "ops", Name: "Ops", Permissions: []authorization.Permission{PermInventoryCatalogRead}},
		RoleDefinition{Key: "auditor", Name: "Auditor", Permissions: []authorization.Permission{PermIAMAuditRead}},
		RoleDefinition{Key: "role-admin", Name: "Role admin", Permissions: []authorization.Permission{PermIAMRolesManage}},
	)
	return store, grants
}

// iamRoleWriteApp mounts the role and assignment writes with the caller as the
// principal.
func iamRoleWriteApp(store *iamEscalationStore, caller string, role authorization.Role) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	orgID := uuid.New()
	app.Use(func(c fiber.Ctx) error {
		attachTestRoleAuthorization(c, caller, orgID, role)
		return c.Next()
	})
	repository := Repository{Store: store, Members: testutil.ActiveMembers{}}
	app.Post("/iam/roles", repository.CreateRole)
	app.Patch("/iam/roles/:key", repository.UpdateRole)
	app.Post("/iam/assignments", repository.CreateRoleAssignment)
	return app
}

// TestIAMPrivilegedPermissionsNeedUsersAdminsManage covers rule 3 and the
// assignment of a privileged custom role: an Admin, which lacks
// users.admins.manage, cannot put a privileged permission into a role or edit
// one that already has it, while read-only iam.* permissions stay open.
func TestIAMPrivilegedPermissionsNeedUsersAdminsManage(t *testing.T) {
	tests := []struct {
		name   string
		caller string
		role   authorization.Role
		method string
		path   string
		body   string
		status int
		code   string
	}{
		{"admin creates a role with users.staff.manage", "admin-user", RoleAdmin, http.MethodPost, "/iam/roles", `{"key":"staffers","name":"Staffers","permissions":["users.staff.manage"]}`, http.StatusForbidden, "role_escalation"},
		{"admin creates a role with iam.roles.manage", "admin-user", RoleAdmin, http.MethodPost, "/iam/roles", `{"key":"roles-two","name":"Roles two","permissions":["iam.roles.manage"]}`, http.StatusForbidden, "role_escalation"},
		{"admin creates a role with only iam.audit.read", "admin-user", RoleAdmin, http.MethodPost, "/iam/roles", `{"key":"audit-two","name":"Audit two","permissions":["iam.audit.read"]}`, http.StatusCreated, ""},
		{"admin creates a role with a non-iam permission", "admin-user", RoleAdmin, http.MethodPost, "/iam/roles", `{"key":"catalog-two","name":"Catalog two","permissions":["inventory.catalog.read"]}`, http.StatusCreated, ""},
		{"admin patches a harmless role to add iam.assignments.manage", "admin-user", RoleAdmin, http.MethodPatch, "/iam/roles/ops", `{"permissions":["inventory.catalog.read","iam.assignments.manage"]}`, http.StatusForbidden, "role_escalation"},
		{"admin patches a harmless role to add iam.audit.read", "admin-user", RoleAdmin, http.MethodPatch, "/iam/roles/ops", `{"permissions":["inventory.catalog.read","iam.audit.read"]}`, http.StatusOK, ""},
		{"admin edits an already privileged custom role", "admin-user", RoleAdmin, http.MethodPatch, "/iam/roles/role-admin", `{"name":"Renamed"}`, http.StatusForbidden, "role_escalation"},
		{"admin assigns a privileged custom role", "admin-user", RoleAdmin, http.MethodPost, "/iam/assignments", `{"subject":"target-user","role":"role-admin"}`, http.StatusForbidden, "role_escalation"},
		{"admin assigns a read-only iam role", "admin-user", RoleAdmin, http.MethodPost, "/iam/assignments", `{"subject":"target-user","role":"auditor"}`, http.StatusCreated, ""},
		{"owner creates a role with users.staff.manage", "owner-user", RoleOwner, http.MethodPost, "/iam/roles", `{"key":"staffers","name":"Staffers","permissions":["users.staff.manage"],"reason":"policy"}`, http.StatusCreated, ""},
		{"owner edits an already privileged custom role", "owner-user", RoleOwner, http.MethodPatch, "/iam/roles/role-admin", `{"name":"Renamed","reason":"policy"}`, http.StatusOK, ""},
		{"owner assigns a privileged custom role", "owner-user", RoleOwner, http.MethodPost, "/iam/assignments", `{"subject":"target-user","role":"role-admin","reason":"policy"}`, http.StatusCreated, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, _ := iamRoleWriteFixture()
			app := iamRoleWriteApp(store, tt.caller, tt.role)
			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			if tt.code == "" {
				if response.StatusCode != tt.status {
					t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
				}
				_ = response.Body.Close()
				return
			}
			iamCodeError(t, response, tt.status, tt.code)
		})
	}
}

func TestPermissionsPrivilegedIgnoresReadOnlyIAMAndUsers(t *testing.T) {
	tests := []struct {
		permissions []authorization.Permission
		want        bool
	}{
		{[]authorization.Permission{PermIAMAuditRead, PermIAMRolesRead}, false},
		{[]authorization.Permission{"users.admins.read"}, false},
		{[]authorization.Permission{PermInventoryCatalogRead, PermReportsRead}, false},
		{[]authorization.Permission{PermIAMRolesManage}, true},
		{[]authorization.Permission{PermIAMAssignmentsManage}, true},
		{[]authorization.Permission{PermUsersStaffManage}, true},
		{[]authorization.Permission{PermIAMAuditRead, PermUsersAdminsManage}, true},
		{nil, false},
	}
	for _, tt := range tests {
		if got := permissionsPrivileged(tt.permissions); got != tt.want {
			t.Fatalf("permissionsPrivileged(%v) = %t, want %t", tt.permissions, got, tt.want)
		}
	}
}

func TestListPermissionsGroupsAndFiltersByEnabledModules(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	orgID := uuid.New()
	app.Use(func(c fiber.Ctx) error {
		attachTestRoleAuthorization(c, "admin-1", orgID, RoleAdmin)
		return c.Next()
	})
	repo := Repository{
		Modules: func(context.Context, uuid.UUID) ([]string, error) {
			return []string{"inventory"}, nil
		},
		SwitchableModules: []string{"inventory", "finance", "people"},
	}
	app.Get("/iam/permissions", repo.ListPermissions)

	req := httptest.NewRequest(http.MethodGet, "/iam/permissions", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	iamStatus(t, resp, http.StatusOK)
	groups := iamDecode[[]IAMPermissionGroup](t, resp)
	if len(groups) == 0 {
		t.Fatal("expected non-empty grouped permission catalog")
	}

	byModule := make(map[string][]IAMPermission, len(groups))
	for _, group := range groups {
		byModule[group.Module] = group.Permissions
	}
	if _, ok := byModule["inventory"]; !ok {
		t.Fatal("expected enabled module inventory in catalog")
	}
	if _, ok := byModule["iam"]; !ok {
		t.Fatal("expected core module iam in catalog")
	}
	if _, ok := byModule["finance"]; ok {
		t.Fatal("disabled module finance must be hidden")
	}
	if _, ok := byModule["people"]; ok {
		t.Fatal("disabled module people must be hidden")
	}
	for _, perm := range byModule["inventory"] {
		if perm.TitleFA == "" || perm.TitleEN == "" || perm.Risk == "" || len(perm.Scopes) == 0 {
			t.Fatalf("inventory permission %s missing metadata: %+v", perm.Key, perm)
		}
	}
}

func TestIAMListRolesMarksGrantable(t *testing.T) {
	store, _ := iamRoleWriteFixture()
	app := iamRoleWriteApp(store, "admin-user", RoleAdmin)
	app.Get("/iam/roles", Repository{Store: store, Members: testutil.ActiveMembers{}}.ListRoles)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/iam/roles", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	iamStatus(t, resp, http.StatusOK)
	roles := iamDecode[[]IAMRole](t, resp)
	grantableByKey := make(map[string]bool, len(roles))
	for _, r := range roles {
		grantableByKey[r.Key] = r.Grantable
	}
	for _, wantFalse := range []string{"owner", "admin", "role-admin"} {
		if grantableByKey[wantFalse] {
			t.Fatalf("admin should not see %s as grantable", wantFalse)
		}
	}
	if _, listed := grantableByKey[string(RoleDeveloper)]; listed {
		t.Fatalf("GET /iam/roles lists the Manova-only developer role")
	}
	for _, wantTrue := range []string{"ops", "auditor", "staff", "supervisor"} {
		if !grantableByKey[wantTrue] {
			t.Fatalf("admin should see %s as grantable", wantTrue)
		}
	}
}

// iamManovaOnlyApp mounts every route that writes a role or an assignment, with
// the caller as the principal, plus the role listing.
func iamManovaOnlyApp(store *iamEscalationStore, caller string, role authorization.Role) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	orgID := uuid.New()
	app.Use(func(c fiber.Ctx) error {
		attachTestRoleAuthorization(c, caller, orgID, role)
		return c.Next()
	})
	repository := Repository{Store: store, Members: testutil.ActiveMembers{}}
	app.Get("/iam/roles", repository.ListRoles)
	app.Post("/iam/roles/:key/clone", repository.CloneRole)
	app.Patch("/iam/roles/:key", repository.UpdateRole)
	app.Delete("/iam/roles/:key", repository.DeleteRole)
	app.Post("/iam/assignments", repository.CreateRoleAssignment)
	app.Patch("/iam/assignments/:id", repository.UpdateRoleAssignment)
	app.Delete("/iam/assignments/:id", repository.DeleteRoleAssignment)
	return app
}

// TestIAMDeveloperRefusedToTenantCallers refuses every tenant write to the developer role
// with the escalation code, for an Owner (who holds users.admins.manage) and for
// a developer caller (who holds every developer permission). The grant id in a
// path is the fixture name in braces.
func TestIAMDeveloperRefusedToTenantCallers(t *testing.T) {
	tests := []struct {
		name   string
		caller string
		role   authorization.Role
		method string
		path   string
		body   string
	}{
		{"owner grants developer", "owner-user", RoleOwner, http.MethodPost, "/iam/assignments", `{"subject":"target-user","role":"developer","reason":"promote"}`},
		{"developer grants developer", "developer-user", RoleDeveloper, http.MethodPost, "/iam/assignments", `{"subject":"target-user","role":"developer","reason":"promote"}`},
		{"owner revokes developer", "owner-user", RoleOwner, http.MethodDelete, "/iam/assignments/{developer}", ""},
		{"developer revokes its own developer grant", "developer-user", RoleDeveloper, http.MethodDelete, "/iam/assignments/{developer}", ""},
		{"owner changes developer expiry", "owner-user", RoleOwner, http.MethodPatch, "/iam/assignments/{developer}", `{"expires_at":null,"reason":"test"}`},
		{"owner renames developer", "owner-user", RoleOwner, http.MethodPatch, "/iam/roles/developer", `{"name":"Renamed","reason":"test"}`},
		{"owner deletes developer", "owner-user", RoleOwner, http.MethodDelete, "/iam/roles/developer", ""},
		{"owner clones developer", "owner-user", RoleOwner, http.MethodPost, "/iam/roles/developer/clone", `{"key":"dev-copy","name":"Copy","reason":"test"}`},
		{"owner moves holders of a custom role into developer", "owner-user", RoleOwner, http.MethodDelete, "/iam/roles/ops?move_to=developer&reason=test", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, grants := iamRoleWriteFixture()
			app := iamManovaOnlyApp(store, tt.caller, tt.role)
			path := strings.ReplaceAll(tt.path, "{developer}", grants["developer"].String())
			request := httptest.NewRequest(tt.method, path, strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			iamCodeError(t, response, http.StatusForbidden, "role_escalation")
			if len(store.assignments) != 5 {
				t.Fatalf("refused write changed %d assignments, want 5", len(store.assignments))
			}
		})
	}
}

// TestIAMListRolesOmitsDeveloper checks that a tenant caller who holds every
// permission still gets a role list without developer, and that the other system
// roles and custom roles are listed.
func TestIAMListRolesOmitsDeveloper(t *testing.T) {
	store, _ := iamRoleWriteFixture()
	app := iamManovaOnlyApp(store, "developer-user", RoleDeveloper)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/iam/roles", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	iamStatus(t, resp, http.StatusOK)
	keys := make(map[string]bool)
	for _, role := range iamDecode[[]IAMRole](t, resp) {
		keys[role.Key] = true
	}
	if keys[string(RoleDeveloper)] {
		t.Fatalf("GET /iam/roles lists developer for a developer caller")
	}
	for _, want := range []string{"owner", "admin", "ops"} {
		if !keys[want] {
			t.Fatalf("GET /iam/roles is missing %s", want)
		}
	}
}
