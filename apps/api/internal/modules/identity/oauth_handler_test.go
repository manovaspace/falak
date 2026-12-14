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

	auth := Authenticator{
		Verifier:     stubOAuthVerifier{},
		States:       &fakeAccessStates{},
		Provisioning: stubOAuthProvisioning(true),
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

func statusOrZero(r *http.Response) int {
	if r == nil {
		return 0
	}
	return r.StatusCode
}
