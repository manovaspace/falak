package tenantdata_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/launcher"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
	"github.com/manovaspace/falak/apps/api/internal/modules/tenantdata"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
	"github.com/manovaspace/orbit-auth/token"
)

type fakeOps struct {
	prod       bool
	resetCalls int
	seedCalls  int
	lastOpts   tenantdata.SeedOptions
}

func (f *fakeOps) IsProduction() bool { return f.prod }
func (f *fakeOps) Reset(_ context.Context, orgID uuid.UUID, _, _ string) (tenantdata.Result, error) {
	f.resetCalls++
	return tenantdata.Result{Action: "reset", OrgID: orgID}, nil
}
func (f *fakeOps) Seed(_ context.Context, orgID uuid.UUID, opts tenantdata.SeedOptions, _, _ string) (tenantdata.Result, error) {
	f.seedCalls++
	f.lastOpts = opts
	return tenantdata.Result{Action: "seed", OrgID: orgID, OffsetDays: opts.OffsetDays, Profile: opts.Profile}, nil
}
func (f *fakeOps) ResetAndSeed(_ context.Context, orgID uuid.UUID, opts tenantdata.SeedOptions, _, _ string) (tenantdata.Result, error) {
	f.resetCalls++
	f.seedCalls++
	f.lastOpts = opts
	return tenantdata.Result{Action: "reset_and_seed", OrgID: orgID, OffsetDays: opts.OffsetDays, Profile: opts.Profile}, nil
}

type stubVerifier struct{ orgID string }

func (v stubVerifier) ParseAccessToken(raw string) (*token.AccessClaims, error) {
	claims := &token.AccessClaims{OrgID: v.orgID}
	claims.Subject = raw
	return claims, nil
}

type stubRoles struct {
	identity.RoleReader
}

func (stubRoles) EnsureSubject(context.Context, string) error { return nil }
func (stubRoles) Roles(context.Context, string) ([]authorization.Role, error) {
	return nil, nil
}

type fakeStepUp struct{ allow bool }

func (f fakeStepUp) VerifyStepUp(string, string) error {
	if f.allow {
		return nil
	}
	return errors.New("invalid step-up")
}

func newTestTenantApp(t *testing.T, orgID uuid.UUID, ops *fakeOps) *fiber.App {
	t.Helper()
	ms := memstore.New()
	ms.SetRoles(orgID.String(), []authorization.RoleDef{
		{Key: "owner", Permissions: []authorization.Permission{identity.PermTenantDataManage}},
		{Key: "viewer", Permissions: []authorization.Permission{identity.PermReportsRead}},
	})
	ms.SetAssignments(orgID.String(), "owner-user", []authorization.Assignment{
		{OrgID: orgID.String(), Subject: "owner-user", RoleKey: "owner"},
	})
	ms.SetAssignments(orgID.String(), "viewer-user", []authorization.Assignment{
		{OrgID: orgID.String(), Subject: "viewer-user", RoleKey: "viewer"},
	})
	authz, err := identity.NewAuthorizer(ms)
	if err != nil {
		t.Fatal(err)
	}
	auth := identity.Authenticator{
		Verifier:   stubVerifier{orgID: orgID.String()},
		Repository: identity.Repository{Roles: stubRoles{}},
		Authorizer: authz,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	tenantdata.Handler{Ops: ops, Auth: auth, Env: func() string {
		if ops.prod {
			return "production"
		}
		return "staging"
	}}.RegisterTenantRoutes(app.Group("/api/v1"))
	return app
}

func doJSON(t *testing.T, app *fiber.App, method, path, bearer string, body any, headers map[string]string) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestTenantRoutes_EnvAndPermissionGuards(t *testing.T) {
	orgID := uuid.New()
	ops := &fakeOps{prod: false}
	app := newTestTenantApp(t, orgID, ops)

	// Viewer lacks PermTenantDataManage -> 403.
	if resp := doJSON(t, app, http.MethodPost, "/api/v1/tenant-data/reset", "viewer-user", map[string]any{"confirm": "RESET"}, nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("viewer reset = %d, want 403", resp.StatusCode)
	}
	// Missing confirm -> 400.
	if resp := doJSON(t, app, http.MethodPost, "/api/v1/tenant-data/reset", "owner-user", map[string]any{"confirm": "NO"}, nil); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad confirm reset = %d, want 400", resp.StatusCode)
	}
	// Valid non-prod owner reset + seed.
	if resp := doJSON(t, app, http.MethodPost, "/api/v1/tenant-data/reset-and-seed", "owner-user", map[string]any{
		"confirm":     "RESET",
		"offset_days": -3,
		"profile":     "generic",
	}, nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("owner reset-and-seed = %d, want 200", resp.StatusCode)
	}
	if ops.resetCalls != 1 || ops.seedCalls != 1 || ops.lastOpts.OffsetDays != -3 || ops.lastOpts.Profile != "generic" {
		t.Fatalf("unexpected ops state: %+v", ops)
	}

	// Production blocks all tenant mutations -> 403.
	ops.prod = true
	if resp := doJSON(t, app, http.MethodPost, "/api/v1/tenant-data/seed", "owner-user", map[string]any{"offset_days": 0}, nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("prod tenant seed = %d, want 403", resp.StatusCode)
	}
}

func TestStaffRoutes_ProductionRequiresMFAAndReason(t *testing.T) {
	orgID := uuid.New()
	ops := &fakeOps{prod: true}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	staffGroup := app.Group("/api/v1/staff", func(c fiber.Ctx) error {
		ctx := staff.WithStaffSubject(c.Context(), "staff:dev-1")
		if c.Get("X-Test-MFA") == "true" {
			ctx = staff.WithStaffMFA(ctx, true)
		}
		c.SetContext(ctx)
		return c.Next()
	})
	tenantdata.Handler{
		Ops:    ops,
		StepUp: fakeStepUp{allow: true},
		Env:    func() string { return "production" },
	}.RegisterStaffRoutes(staffGroup)

	path := "/api/v1/staff/tenants/" + orgID.String() + "/data/reset"

	// Missing reason -> 400.
	if resp := doJSON(t, app, http.MethodPost, path, "", map[string]any{"confirm": "RESET"}, map[string]string{"X-Test-MFA": "true"}); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("missing reason = %d, want 400", resp.StatusCode)
	}
	// Missing MFA and no step-up token -> 403.
	if resp := doJSON(t, app, http.MethodPost, path, "", map[string]any{"confirm": "RESET", "reason": "incident"}, nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("no MFA = %d, want 403", resp.StatusCode)
	}
	// With Keycloak MFA -> 200.
	if resp := doJSON(t, app, http.MethodPost, path, "", map[string]any{"confirm": "RESET", "reason": "incident"}, map[string]string{"X-Test-MFA": "true"}); resp.StatusCode != http.StatusOK {
		t.Fatalf("with MFA = %d, want 200", resp.StatusCode)
	}
	// With X-Step-Up-Token -> 200.
	if resp := doJSON(t, app, http.MethodPost, path, "", map[string]any{"confirm": "RESET", "reason": "incident"}, map[string]string{"X-Step-Up-Token": "valid"}); resp.StatusCode != http.StatusOK {
		t.Fatalf("with step-up token = %d, want 200", resp.StatusCode)
	}
}
