package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type stubOAuthVerifier struct{}

func (stubOAuthVerifier) ParseAccessToken(raw string) (*orbittoken.AccessClaims, error) {
	if raw != "user-token" {
		return nil, fiber.ErrUnauthorized
	}
	return &orbittoken.AccessClaims{Subject: "user-1", OrgID: "11111111-1111-1111-1111-111111111111"}, nil
}

type stubOAuthProvisioning bool

func (p stubOAuthProvisioning) Provisioned(context.Context, uuid.UUID) (bool, error) {
	return bool(p), nil
}

type oauthStubRoleReader struct {
	roles []authorization.Role
}

func (r oauthStubRoleReader) Roles(context.Context, string) ([]authorization.Role, error) {
	return r.roles, nil
}

func TestOAuthConsentProxyHandlers(t *testing.T) {
	var seenPath string
	var seenQuery string
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		seenQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/oauth/clients/resolve":
			_, _ = w.Write([]byte(`{"client_id":"chatgpt-mcp","client_name":"ChatGPT","redirect_uris":["https://chatgpt.com/connector_platform_oauth_redirect"],"scopes":["mcp:read"],"is_public":true,"source":"predefined"}`))
		case "/api/v1/oauth/codes":
			_, _ = w.Write([]byte(`{"code":"code-1","connection_id":"22222222-2222-2222-2222-222222222222","client_name":"ChatGPT","scopes":["mcp:read"],"expires_at":"2026-12-14T10:10:00Z"}`))
		case "/api/v1/oauth/connections":
			_, _ = w.Write([]byte(`{"connections":[{"id":"22222222-2222-2222-2222-222222222222","user_id":"user-1","org_id":"11111111-1111-1111-1111-111111111111","client_id":"chatgpt-mcp","client_name":"ChatGPT","scopes":["mcp:read"],"created_at":"2026-12-14T10:00:00Z"}]}`))
		default:
			_, _ = w.Write([]byte(`{"status":"revoked"}`))
		}
	}))
	t.Cleanup(gw.Close)

	authzStore := memstore.New()
	const oauthTestOrgID = "11111111-1111-1111-1111-111111111111"
	authzStore.SetRoles(oauthTestOrgID, SystemRoles())
	authzStore.SetAssignments(oauthTestOrgID, "user-1", []authorization.Assignment{
		{OrgID: oauthTestOrgID, Subject: "user-1", RoleKey: string(RoleStaff)},
	})
	authz, err := NewAuthorizer(authzStore)
	if err != nil {
		t.Fatal(err)
	}
	auth := Authenticator{
		Verifier:     stubOAuthVerifier{},
		States:       &fakeAccessStates{},
		Provisioning: stubOAuthProvisioning(true),
		Authorizer:   authz,
		Repository: Repository{
			Roles: oauthStubRoleReader{roles: []authorization.Role{RoleStaff}},
		},
	}

	var mcpErr error
	handler := AuthHandler{
		GatewayURL:    gw.URL,
		Client:        gw.Client(),
		Authenticator: auth,
		Limits:        AuthLimits{Disabled: true},
		MCPAllowance: func(context.Context, string, uuid.UUID) error {
			return mcpErr
		},
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	handler.Register(app.Group("/api/v1"))

	reqResolve := httptest.NewRequest(http.MethodPost, "/api/v1/oauth/clients/resolve", bytes.NewBufferString(`{"client_id":"chatgpt-mcp"}`))
	reqResolve.Header.Set("Authorization", "Bearer user-token")
	reqResolve.Header.Set("Content-Type", "application/json")
	respResolve, err := app.Test(reqResolve)
	if err != nil || respResolve.StatusCode != http.StatusOK || seenPath != "/api/v1/oauth/clients/resolve" {
		t.Fatalf("resolve = (%d, %v, %q)", statusOrZero(respResolve), err, seenPath)
	}

	codeBody := `{"org_id":"11111111-1111-1111-1111-111111111111","client_id":"chatgpt-mcp","redirect_uri":"https://chatgpt.com/connector_platform_oauth_redirect","resource":"https://mcp.falak.demo.manova.space/mcp","code_challenge":"abc","code_challenge_method":"S256"}`
	reqCode := httptest.NewRequest(http.MethodPost, "/api/v1/oauth/codes", bytes.NewBufferString(codeBody))
	reqCode.Header.Set("Authorization", "Bearer user-token")
	reqCode.Header.Set("Content-Type", "application/json")
	respCode, err := app.Test(reqCode)
	if err != nil || respCode.StatusCode != http.StatusOK || seenPath != "/api/v1/oauth/codes" {
		t.Fatalf("create code = (%d, %v, %q)", statusOrZero(respCode), err, seenPath)
	}

	// Denied when MCPAllowance returns Forbidden.
	mcpErr = apierr.New(fiber.StatusForbidden, apierr.Forbidden, "missing settings.mcp.use")
	reqDenied := httptest.NewRequest(http.MethodPost, "/api/v1/oauth/codes", bytes.NewBufferString(codeBody))
	reqDenied.Header.Set("Authorization", "Bearer user-token")
	reqDenied.Header.Set("Content-Type", "application/json")
	respDenied, _ := app.Test(reqDenied)
	if respDenied.StatusCode != http.StatusForbidden {
		t.Fatalf("denied code status = %d, want 403", respDenied.StatusCode)
	}
	mcpErr = nil

	// Self connection listing.
	reqList := httptest.NewRequest(http.MethodGet, "/api/v1/oauth/connections", nil)
	reqList.Header.Set("Authorization", "Bearer user-token")
	respList, err := app.Test(reqList)
	if err != nil || respList.StatusCode != http.StatusOK {
		t.Fatalf("list connections = (%d, %v)", statusOrZero(respList), err)
	}
	var payload map[string]any
	_ = json.NewDecoder(respList.Body).Decode(&payload)
	if _, ok := payload["connections"]; !ok {
		t.Fatalf("expected connections key, got %v", payload)
	}

	// Revoke connection.
	reqDel := httptest.NewRequest(http.MethodDelete, "/api/v1/oauth/connections/22222222-2222-2222-2222-222222222222?reason=done", nil)
	reqDel.Header.Set("Authorization", "Bearer user-token")
	respDel, err := app.Test(reqDel)
	if err != nil || respDel.StatusCode != http.StatusOK || seenQuery == "" {
		t.Fatalf("revoke = (%d, %v, %q)", statusOrZero(respDel), err, seenQuery)
	}
}

func TestOAuthRevokeConnectionHierarchy(t *testing.T) {
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"connections":[
				{"id":"11111111-1111-1111-1111-111111111111","user_id":"user-owner","client_id":"chatgpt-mcp"},
				{"id":"22222222-2222-2222-2222-222222222222","user_id":"user-member","client_id":"chatgpt-mcp"}
			]}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"revoked"}`))
	}))
	t.Cleanup(gw.Close)

	verifier := mapTokenVerifier{
		"staff-tok": {OrgID: "11111111-1111-1111-1111-111111111111"},
		"admin-tok": {OrgID: "11111111-1111-1111-1111-111111111111"},
		"owner-tok": {OrgID: "11111111-1111-1111-1111-111111111111"},
	}
	verifier["staff-tok"].Subject = "user-member"
	verifier["admin-tok"].Subject = "user-admin"
	verifier["owner-tok"].Subject = "user-owner"

	rolesBySub := roleMapReader{
		"user-member": {RoleStaff},
		"user-admin":  {RoleAdmin},
		"user-owner":  {RoleOwner},
	}
	authzStore := memstore.New()
	const oauthTestOrgID = "11111111-1111-1111-1111-111111111111"
	authzStore.SetRoles(oauthTestOrgID, SystemRoles())
	for subject, roles := range rolesBySub {
		var assignments []authorization.Assignment
		for _, r := range roles {
			assignments = append(assignments, authorization.Assignment{
				OrgID:   oauthTestOrgID,
				Subject: subject,
				RoleKey: string(r),
			})
		}
		authzStore.SetAssignments(oauthTestOrgID, subject, assignments)
	}
	authz, err := NewAuthorizer(authzStore)
	if err != nil {
		t.Fatal(err)
	}
	handler := AuthHandler{
		GatewayURL: gw.URL,
		Client:     gw.Client(),
		Limits:     AuthLimits{Disabled: true},
		Authenticator: Authenticator{
			Verifier:     verifier,
			Provisioning: stubOAuthProvisioning(true),
			States:       &fakeAccessStates{},
			Authorizer:   authz,
			Repository:   Repository{Roles: rolesBySub},
		},
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	handler.Register(app.Group("/api/v1"))

	// Admin can revoke plain member's connection.
	rAdminMember := httptest.NewRequest(http.MethodDelete, "/api/v1/oauth/connections/22222222-2222-2222-2222-222222222222", nil)
	rAdminMember.Header.Set("Authorization", "Bearer admin-tok")
	resp, _ := app.Test(rAdminMember)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin revoking member = %d, want 200", resp.StatusCode)
	}

	// Admin cannot revoke owner's connection.
	rAdminOwner := httptest.NewRequest(http.MethodDelete, "/api/v1/oauth/connections/11111111-1111-1111-1111-111111111111", nil)
	rAdminOwner.Header.Set("Authorization", "Bearer admin-tok")
	resp, _ = app.Test(rAdminOwner)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("admin revoking owner = %d, want 403", resp.StatusCode)
	}

	// Plain member can revoke own connection.
	rSelf := httptest.NewRequest(http.MethodDelete, "/api/v1/oauth/connections/22222222-2222-2222-2222-222222222222", nil)
	rSelf.Header.Set("Authorization", "Bearer staff-tok")
	resp, _ = app.Test(rSelf)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("member revoking self = %d, want 200", resp.StatusCode)
	}

	// Plain member cannot revoke owner's connection.
	rOther := httptest.NewRequest(http.MethodDelete, "/api/v1/oauth/connections/11111111-1111-1111-1111-111111111111", nil)
	rOther.Header.Set("Authorization", "Bearer staff-tok")
	resp, _ = app.Test(rOther)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("member revoking owner = %d, want 403", resp.StatusCode)
	}
}

type roleMapReader map[string][]authorization.Role

func (m roleMapReader) Roles(_ context.Context, subject string) ([]authorization.Role, error) {
	return m[subject], nil
}

func statusOrZero(r *http.Response) int {
	if r == nil {
		return 0
	}
	return r.StatusCode
}
