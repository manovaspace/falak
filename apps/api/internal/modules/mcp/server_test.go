package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/catalog"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/mcp"
	"github.com/manovaspace/falak/apps/api/internal/platform/ratelimit"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type stubVerifier map[string]*orbittoken.AccessClaims

func (v stubVerifier) ParseAccessToken(raw string) (*orbittoken.AccessClaims, error) {
	c, ok := v[raw]
	if !ok {
		return nil, fiber.ErrUnauthorized
	}
	copyClaims := *c
	return &copyClaims, nil
}

type stubProvisioning bool

func (p stubProvisioning) Provisioned(context.Context, uuid.UUID) (bool, error) {
	return bool(p), nil
}

type stubAccessStates struct{}

func (stubAccessStates) AccessState(context.Context, uuid.UUID, string) (identity.AccessState, error) {
	return identity.AccessState{}, nil
}

func (stubAccessStates) AccountState(context.Context, string) (string, error) {
	return "", nil
}

type stubConnChecker struct {
	active map[string]identity.MCPConnectionStatus
}

func (c stubConnChecker) CheckConnection(_ context.Context, connID string) (identity.MCPConnectionStatus, error) {
	st, ok := c.active[connID]
	if !ok {
		return identity.MCPConnectionStatus{Active: false, RevokedReason: "revoked"}, nil
	}
	return st, nil
}

type stubAuditRecorder struct {
	entries []identity.MCPAuditEntry
}

func (r *stubAuditRecorder) RecordMCPAudit(_ context.Context, orgID uuid.UUID, entry identity.MCPAuditEntry) error {
	entry.OrgID = orgID
	r.entries = append(r.entries, entry)
	return nil
}

func TestMCPProtectedResourceAndStreamableHTTPEndpoints(t *testing.T) {
	const resource = "https://mcp.falak.demo.manova.space/mcp"
	orgID := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	store := memstore.New()
	store.SetRoles(orgID.String(), identity.SystemRoles())
	store.AddAssignment(authorization.Assignment{
		OrgID: orgID.String(), Subject: "owner-1", RoleKey: string(identity.RoleOwner),
	})
	authz, err := identity.NewAuthorizer(store)
	if err != nil {
		t.Fatal(err)
	}

	verifier := stubVerifier{
		"good-tok": {
			RegisteredClaims: jwt.RegisteredClaims{Subject: "owner-1", Audience: jwt.ClaimStrings{resource}},
			OrgID:            orgID.String(),
			ClientID:         "chatgpt-mcp",
			Scope:            identity.MCPScopeRead + " " + identity.MCPScopeWrite,
			ConnectionID:     "conn-1",
		},
	}
	checker := &stubConnChecker{
		active: map[string]identity.MCPConnectionStatus{
			"conn-1": {Active: true, UserID: "owner-1", OrgID: orgID.String(), ClientID: "chatgpt-mcp", Resource: resource, Scopes: []string{identity.MCPScopeRead, identity.MCPScopeWrite}},
		},
	}
	audit := &stubAuditRecorder{}
	internalApp := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	internalVerifier := &mcp.InternalAccessVerifier{Base: verifier}
	internalApp.Get("/api/v1/auth/session", func(c fiber.Ctx) error {
		return c.JSON(map[string]any{"user_id": "owner-1", "org_id": orgID.String()})
	})
	internalApp.Get("/api/v1/me/capabilities", func(c fiber.Ctx) error {
		return c.JSON(map[string]any{"roles": []string{"owner"}, "permissions": []string{"settings.mcp.use"}})
	})

	srv := &mcp.Server{
		Config: mcp.ServerConfig{
			ResourceURL:   resource,
			AuthIssuerURL: "https://auth.falak.demo.manova.space",
			ServerVersion: "1.0.0",
			UserClientRPM: 3,
			IPRPM:         20,
			CallTimeout:   5 * time.Second,
		},
		Authorizer: identity.MCPAuthorizer{
			Verifier:          verifier,
			ExpectedResource:  resource,
			ConnectionChecker: checker,
			Provisioning:      stubProvisioning(true),
			States:            stubAccessStates{},
			Authorizer:        authz,
		},
		Dispatcher: &mcp.InternalDispatcher{
			App:               internalApp,
			Verifier:          internalVerifier,
			TenantSlug:        func(context.Context, uuid.UUID) (string, error) { return "fryto", nil },
			TenantDisplayName: func(context.Context, uuid.UUID) (string, error) { return "فرایتو", nil },
		},
		Audit:   audit,
		Limiter: ratelimit.NewMemoryLimiter(),
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	srv.Register(app)

	// RFC 9728 metadata (both root and /mcp suffix).
	for _, metaPath := range []string{"/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp"} {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, metaPath, nil))
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("metadata %s = (%d, %v)", metaPath, resp.StatusCode, err)
		}
		var meta map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&meta)
		if meta["resource"] != resource {
			t.Fatalf("resource = %v, want %s", meta["resource"], resource)
		}
	}

	// GET /mcp returns 405 Method Not Allowed.
	getResp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/mcp", nil))
	if getResp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET /mcp = %d, want 405", getResp.StatusCode)
	}

	// initialize succeeds without bearer token (generic org description).
	initReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`))
	initResp, _ := app.Test(initReq)
	if initResp.StatusCode != http.StatusOK {
		t.Fatalf("initialize = %d, want 200", initResp.StatusCode)
	}
	var rpcInitUnauth mcp.RPCResponse
	_ = json.NewDecoder(initResp.Body).Decode(&rpcInitUnauth)
	initUnauthMap := rpcInitUnauth.Result.(map[string]any)
	if info := initUnauthMap["serverInfo"].(map[string]any); info["title"] != "Falak" {
		t.Fatalf("unauth serverInfo.title = %v, want Falak", info["title"])
	}

	// initialize with valid bearer token includes dynamic tenant identity.
	authInitReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":11,"method":"initialize","params":{}}`))
	authInitReq.Header.Set(fiber.HeaderAuthorization, "Bearer good-tok")
	authInitResp, _ := app.Test(authInitReq)
	if authInitResp.StatusCode != http.StatusOK {
		t.Fatalf("auth initialize = %d, want 200", authInitResp.StatusCode)
	}
	var rpcInitAuth mcp.RPCResponse
	_ = json.NewDecoder(authInitResp.Body).Decode(&rpcInitAuth)
	initAuthMap := rpcInitAuth.Result.(map[string]any)
	if info := initAuthMap["serverInfo"].(map[string]any); info["title"] != "Falak — فرایتو (fryto)" {
		t.Fatalf("auth serverInfo.title = %v, want Falak — فرایتو (fryto)", info["title"])
	}
	if instr, _ := initAuthMap["instructions"].(string); !strings.Contains(instr, "فرایتو (fryto)") {
		t.Fatalf("auth instructions missing tenant label: %q", instr)
	}

	// tools/list without bearer returns 401 with WWW-Authenticate resource_metadata.
	unauthReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	unauthResp, _ := app.Test(unauthReq)
	if unauthResp.StatusCode != http.StatusUnauthorized || !strings.Contains(unauthResp.Header.Get(fiber.HeaderWWWAuthenticate), "oauth-protected-resource") {
		t.Fatalf("unauthenticated tools/list = (%d, %q)", unauthResp.StatusCode, unauthResp.Header.Get(fiber.HeaderWWWAuthenticate))
	}

	// tools/list with valid bearer returns all 20 tools (19 read-only + create_expense_draft).
	listReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`))
	listReq.Header.Set(fiber.HeaderAuthorization, "Bearer good-tok")
	listResp, _ := app.Test(listReq)
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("tools/list = %d, want 200", listResp.StatusCode)
	}
	var rpcList mcp.RPCResponse
	_ = json.NewDecoder(listResp.Body).Decode(&rpcList)
	resultMap := rpcList.Result.(map[string]any)
	tools := resultMap["tools"].([]any)
	if len(tools) != 24 {
		t.Fatalf("tools/list count = %d, want 24 for owner role", len(tools))
	}
	for _, rawTool := range tools {
		toolObj := rawTool.(map[string]any)
		ann := toolObj["annotations"].(map[string]any)
		if toolObj["name"] == "create_expense_draft" {
			if ann["readOnlyHint"] != false || ann["destructiveHint"] != false || ann["idempotentHint"] != true {
				t.Fatalf("create_expense_draft annotations = %+v", ann)
			}
			continue
		}
		if ann["readOnlyHint"] != true || ann["destructiveHint"] != false {
			t.Fatalf("tool %v missing readOnlyHint/destructiveHint: %+v", toolObj["name"], ann)
		}
	}

	// Rate limiting on tools/call: UserClientRPM=3 allows 3 calls, blocks 4th with 429.
	for i := 0; i < 3; i++ {
		callReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"whoami","arguments":{}}}`))
		callReq.Header.Set(fiber.HeaderAuthorization, "Bearer good-tok")
		callResp, _ := app.Test(callReq)
		if callResp.StatusCode != http.StatusOK {
			t.Fatalf("whoami call %d = %d, want 200", i+1, callResp.StatusCode)
		}
	}
	limitedReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"whoami","arguments":{}}}`))
	limitedReq.Header.Set(fiber.HeaderAuthorization, "Bearer good-tok")
	limitedResp, _ := app.Test(limitedReq)
	if limitedResp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("4th call should be rate-limited 429, got %d", limitedResp.StatusCode)
	}
	if len(audit.entries) != 4 || audit.entries[3].Decision != identity.MCPAuditDecisionDenied || audit.entries[3].DenyReason != "rate_limited" {
		t.Fatalf("expected 4 audit entries ending with rate_limited, got %+v", audit.entries)
	}
}
