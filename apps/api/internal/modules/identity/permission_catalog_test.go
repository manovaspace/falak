package identity

import (
	"bytes"
	"context"
	"encoding/json"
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

func TestPermissionCatalogValidationAndOneLevelImplies(t *testing.T) {
	specs := RegisteredPermissions()
	if len(specs) != 78 {
		t.Fatalf("registered permission count = %d, want 78", len(specs))
	}
	for _, spec := range specs {
		if err := spec.Validate(); err != nil {
			t.Fatalf("spec %s invalid: %v", spec.Key, err)
		}
	}

	t.Run("one-level implies at check time", func(t *testing.T) {
		customSpecs := []PermissionSpec{
			{
				Key: "alpha.manage", Module: "alpha",
				TitleFA: "الف", TitleEN: "Alpha manage",
				DescriptionFA: "الف", DescriptionEN: "Alpha manage",
				Risk: RiskMedium, Scopes: []ScopeType{ScopeOrg, ScopeSite},
				Implies: []authorization.Permission{"alpha.read"},
			},
			{
				Key: "alpha.read", Module: "alpha",
				TitleFA: "خواندن الف", TitleEN: "Alpha read",
				DescriptionFA: "خواندن الف", DescriptionEN: "Alpha read",
				Risk: RiskLow, Scopes: []ScopeType{ScopeOrg, ScopeSite},
				Implies: []authorization.Permission{"alpha.base"},
			},
			{
				Key: "alpha.base", Module: "alpha",
				TitleFA: "پایه الف", TitleEN: "Alpha base",
				DescriptionFA: "پایه الف", DescriptionEN: "Alpha base",
				Risk: RiskLow, Scopes: []ScopeType{ScopeOrg, ScopeSite},
			},
		}
		catalog, err := NewCatalogFromSpecs(customSpecs)
		if err != nil {
			t.Fatalf("NewCatalogFromSpecs() error = %v", err)
		}

		const orgID = "org-1"
		const subject = "user-1"
		roles := []authorization.RoleDef{
			{Key: "manager", Permissions: []authorization.Permission{"alpha.manage"}},
		}
		store := memstore.New()
		store.SetRoles(orgID, roles)
		store.SetAssignments(orgID, subject, []authorization.Assignment{
			{OrgID: orgID, Subject: subject, RoleKey: "manager"},
		})
		authz := authorization.NewRBAC(catalog, store)
		principal := authorization.Principal{Subject: subject, OrgID: orgID}
		resource := authorization.Resource{OrgID: orgID}

		tests := []struct {
			permission authorization.Permission
			want       bool
		}{
			{"alpha.manage", true},
			{"alpha.read", true},
			{"alpha.base", false},
		}
		for _, tt := range tests {
			decision, err := authz.Check(context.Background(), principal, tt.permission, resource)
			if err != nil {
				t.Fatalf("Check(%s) error = %v", tt.permission, err)
			}
			if decision.Allowed != tt.want {
				t.Errorf("Check(%s) allowed = %v, want %v", tt.permission, decision.Allowed, tt.want)
			}
		}

		// Admin holding movements.read.all can grant a custom role carrying
		// movements.read.own through one-level catalog implication.
		catalog, err = NewCatalog()
		if err != nil {
			t.Fatalf("NewCatalog() error = %v", err)
		}
		adminRoles := []authorization.RoleDef{
			{Key: "admin", Permissions: []authorization.Permission{PermMovementsReadAll}},
			{Key: "viewer", Permissions: []authorization.Permission{PermMovementsReadOwn}},
		}
		granter := []authorization.Assignment{{OrgID: orgID, Subject: "admin-1", RoleKey: "admin"}}
		if !authorization.CanGrantWithCatalog(catalog, granter, adminRoles, authorization.Assignment{OrgID: orgID, Subject: "staff-1", RoleKey: "viewer"}) {
			t.Fatal("CanGrantWithCatalog() = false when granter holds implying permission movements.read.all")
		}
	})

	t.Run("cycles and invalid specs fail startup", func(t *testing.T) {
		validSpec := func(key authorization.Permission, implies ...authorization.Permission) PermissionSpec {
			return PermissionSpec{
				Key: key, Module: "test",
				TitleFA: "تست", TitleEN: "Test",
				DescriptionFA: "تست", DescriptionEN: "Test",
				Risk: RiskLow, Scopes: []ScopeType{ScopeOrg},
				Implies: implies,
			}
		}

		tests := []struct {
			name    string
			specs   []PermissionSpec
			roles   []authorization.RoleDef
			handler []authorization.Permission
		}{
			{
				name:  "self implication cycle",
				specs: []PermissionSpec{validSpec("test.read", "test.read")},
			},
			{
				name: "two-step implication cycle",
				specs: []PermissionSpec{
					validSpec("test.one", "test.two"),
					validSpec("test.two", "test.one"),
				},
			},
			{
				name: "three-step implication cycle",
				specs: []PermissionSpec{
					validSpec("test.one", "test.two"),
					validSpec("test.two", "test.three"),
					validSpec("test.three", "test.one"),
				},
			},
			{
				name:  "unknown implied permission",
				specs: []PermissionSpec{validSpec("test.write", "test.missing")},
			},
			{
				name: "missing fa title",
				specs: []PermissionSpec{{
					Key: "test.read", Module: "test", TitleEN: "Read",
					DescriptionFA: "تست", DescriptionEN: "Read",
					Risk: RiskLow, Scopes: []ScopeType{ScopeOrg},
				}},
			},
			{
				name:  "system role references key missing from catalog",
				specs: []PermissionSpec{validSpec("test.read")},
				roles: []authorization.RoleDef{{Key: "admin", Permissions: []authorization.Permission{"test.missing"}}},
			},
			{
				name:    "handler references key missing from catalog",
				specs:   []PermissionSpec{validSpec("test.read")},
				roles:   []authorization.RoleDef{{Key: "admin", Permissions: []authorization.Permission{"test.read"}}},
				handler: []authorization.Permission{"test.missing"},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if _, err := ValidateStartup(tt.specs, tt.roles, tt.handler); err == nil {
					t.Fatalf("ValidateStartup() succeeded for %s", tt.name)
				}
			})
		}
	})
}

func TestPermissionCatalogEndpointFiltersByEnabledModules(t *testing.T) {
	h := newIAMHarness(t)

	// Wire a harness variant with Modules returning only "inventory" enabled.
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	authorizer, err := NewAuthorizer(NewPostgresAuthorizationStore(h.db))
	if err != nil {
		t.Fatal(err)
	}
	authenticator := Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    nil,
		Repository:  Repository{Store: h.store, Locations: iamLocations{}},
		Authorizer:  authorizer,
	}
	_ = authenticator
	repo := Repository{
		Store: h.store,
		Modules: func(context.Context, uuid.UUID) ([]string, error) {
			return []string{"inventory"}, nil
		},
		SwitchableModules: []string{"inventory", "finance", "people"},
	}
	app.Use(func(c fiber.Ctx) error {
		principal := Principal{Subject: "iam-admin", OrgID: testutil.OrgID}
		c.Locals("principal", principal)
		c.Locals("checker", authorizer)
		c.SetContext(WithAuthorization(c.Context(), authorizer, principal.AuthorizationPrincipal()))
		return c.Next()
	})
	app.Get("/api/v1/iam/permissions", repo.ListPermissions)

	req, err := http.NewRequest(http.MethodGet, "/api/v1/iam/permissions", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	iamStatus(t, resp, http.StatusOK)
	groups := iamDecode[[]IAMPermissionGroup](t, resp)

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
		t.Fatal("disabled module finance must be hidden from catalog")
	}
	if _, ok := byModule["people"]; ok {
		t.Fatal("disabled module people must be hidden from catalog")
	}
}

func TestFinancePermissionAliases(t *testing.T) {
	tests := []struct {
		alias     authorization.Permission
		canonical authorization.Permission
	}{
		{"expenses.read", PermFinanceEntriesRead},
		{"expenses.write", PermFinanceEntriesWrite},
		{"expenses.export", PermFinanceEntriesExport},
		{"expenses.payments.record", PermFinancePaymentsRecord},
		{"expenses.categories.manage", PermFinanceCategoriesManage},
		{"expenses.history.read", PermFinanceHistoryRead},
		{"expenses.history.restore", PermFinanceHistoryRestore},
	}

	// Catalog lists only the canonical finance.* keys, never the old aliases.
	catalog, err := NewCatalog()
	if err != nil {
		t.Fatalf("NewCatalog() error = %v", err)
	}
	for _, tt := range tests {
		if got := CanonicalPermission(tt.alias); got != tt.canonical {
			t.Errorf("CanonicalPermission(%q) = %q, want %q", tt.alias, got, tt.canonical)
		}
		if catalog.Has(tt.alias) {
			t.Errorf("catalog must not list deprecated alias %q", tt.alias)
		}
		if !catalog.Has(tt.canonical) {
			t.Errorf("catalog missing canonical key %q", tt.canonical)
		}
	}

	// A pre-migration role saved with old expenses.* keys passes checks for
	// the new finance.* keys (including one-level implies).
	const orgID = "org-alias"
	const subject = "user-alias"
	store := memstore.New()
	store.SetRoles(orgID, []authorization.RoleDef{
		{Key: "legacy-accountant", Permissions: []authorization.Permission{"expenses.write", "expenses.payments.record"}},
	})
	store.SetAssignments(orgID, subject, []authorization.Assignment{
		{OrgID: orgID, Subject: subject, RoleKey: "legacy-accountant"},
	})
	authz, err := NewAuthorizer(store)
	if err != nil {
		t.Fatalf("NewAuthorizer() error = %v", err)
	}
	principal := authorization.Principal{Subject: subject, OrgID: orgID}
	resource := authorization.Resource{OrgID: orgID}

	for _, perm := range []authorization.Permission{
		PermFinanceEntriesWrite,
		PermFinanceEntriesRead, // implied by finance.entries.write
		PermFinancePaymentsRecord,
		"expenses.read",
		"expenses.write",
	} {
		decision, err := authz.Check(context.Background(), principal, perm, resource)
		if err != nil {
			t.Fatalf("Check(%q) error = %v", perm, err)
		}
		if !decision.Allowed {
			t.Errorf("Check(%q) allowed = false, want true for legacy-saved role", perm)
		}
	}

	// Role writes accept deprecated expenses.* keys and persist canonical finance.* keys.
	roleStore, _ := iamRoleWriteFixture()
	app := iamRoleWriteApp(roleStore, "admin-user", RoleAdmin)
	body, _ := json.Marshal(roleInput{
		Key:         "legacy-input",
		Name:        "Legacy input",
		Permissions: []string{"expenses.read", "expenses.categories.manage"},
	})
	req := httptest.NewRequest(http.MethodPost, "/iam/roles", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	iamStatus(t, resp, http.StatusCreated)
	created := iamDecode[IAMRole](t, resp)
	if !containsString(created.Permissions, string(PermFinanceEntriesRead)) ||
		!containsString(created.Permissions, string(PermFinanceCategoriesManage)) {
		t.Fatalf("created role permissions = %v, want canonical finance.* keys", created.Permissions)
	}
	for _, p := range created.Permissions {
		if strings.HasPrefix(p, "expenses.") {
			t.Fatalf("created role stored deprecated key %q", p)
		}
	}
}

func TestSalesDayCloseFinalizeAlias(t *testing.T) {
	const oldKey = authorization.Permission("sales.day_close.close")
	const newKey = PermSalesDayCloseFinalize

	catalog, err := NewCatalog()
	if err != nil {
		t.Fatalf("NewCatalog() error = %v", err)
	}
	if got := CanonicalPermission(oldKey); got != newKey {
		t.Errorf("CanonicalPermission(%q) = %q, want %q", oldKey, got, newKey)
	}
	if catalog.Has(oldKey) {
		t.Errorf("catalog must not list deprecated alias %q", oldKey)
	}
	if !catalog.Has(newKey) {
		t.Errorf("catalog missing canonical key %q", newKey)
	}

	const orgID = "org-dc-alias"
	const subject = "user-dc-alias"
	store := memstore.New()
	store.SetRoles(orgID, []authorization.RoleDef{
		{Key: "legacy-closer", Permissions: []authorization.Permission{oldKey}},
	})
	store.SetAssignments(orgID, subject, []authorization.Assignment{
		{OrgID: orgID, Subject: subject, RoleKey: "legacy-closer"},
	})
	authz, err := NewAuthorizer(store)
	if err != nil {
		t.Fatalf("NewAuthorizer() error = %v", err)
	}
	principal := authorization.Principal{Subject: subject, OrgID: orgID}
	resource := authorization.Resource{OrgID: orgID}

	for _, perm := range []authorization.Permission{
		newKey,
		PermSalesDayCloseRead, // implied by sales.day_close.finalize
		oldKey,
	} {
		decision, err := authz.Check(context.Background(), principal, perm, resource)
		if err != nil {
			t.Fatalf("Check(%q) error = %v", perm, err)
		}
		if !decision.Allowed {
			t.Errorf("Check(%q) allowed = false, want true for legacy-saved role", perm)
		}
	}

	// Role writes accept deprecated sales.day_close.close and persist canonical sales.day_close.finalize.
	roleStore, _ := iamRoleWriteFixture()
	app := iamRoleWriteApp(roleStore, "admin-user", RoleAdmin)
	body, _ := json.Marshal(roleInput{
		Key:         "legacy-closer-input",
		Name:        "Legacy closer",
		Permissions: []string{string(oldKey)},
		Reason:      "legacy test",
	})
	req := httptest.NewRequest(http.MethodPost, "/iam/roles", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	iamStatus(t, resp, http.StatusCreated)
	created := iamDecode[IAMRole](t, resp)
	if !containsString(created.Permissions, string(newKey)) {
		t.Fatalf("created role permissions = %v, want %q", created.Permissions, newKey)
	}
	if containsString(created.Permissions, string(oldKey)) {
		t.Fatalf("created role stored deprecated key %q", oldKey)
	}
}
