package identity

import (
	"context"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authv1 "github.com/manovaspace/orbit-auth/api/auth/v1"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
	orbittoken "github.com/manovaspace/orbit-auth/token"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mapTokenVerifier map[string]*orbittoken.AccessClaims

func (v mapTokenVerifier) ParseAccessToken(raw string) (*orbittoken.AccessClaims, error) {
	claims, ok := v[raw]
	if !ok {
		return nil, fiber.ErrUnauthorized
	}
	copyClaims := *claims
	return &copyClaims, nil
}

type fakeMCPConnectionChecker struct {
	statuses map[string]MCPConnectionStatus
	err      error
}

func (f fakeMCPConnectionChecker) CheckConnection(_ context.Context, connID string) (MCPConnectionStatus, error) {
	if f.err != nil {
		return MCPConnectionStatus{}, f.err
	}
	st, ok := f.statuses[connID]
	if !ok {
		return MCPConnectionStatus{Active: false, RevokedReason: "not_found"}, nil
	}
	return st, nil
}

type fakeMCPModules map[string]bool

func (m fakeMCPModules) Enabled(_ context.Context, _ uuid.UUID, module string) (bool, error) {
	return m[module], nil
}

func TestPublicAPIRefusesDelegatedOAuthTokens(t *testing.T) {
	orgID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	verifier := mapTokenVerifier{
		"human-token": {
			RegisteredClaims: jwt.RegisteredClaims{Subject: "user-1"},
			OrgID:            orgID.String(),
		},
		"mcp-aud-token": {
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:  "user-1",
				Audience: jwt.ClaimStrings{"https://mcp.falak.demo.manova.space/mcp"},
			},
			OrgID:        orgID.String(),
			ClientID:     "chatgpt-mcp",
			Scope:        MCPScopeRead,
			ConnectionID: "conn-1",
		},
		"mcp-conn-only": {
			RegisteredClaims: jwt.RegisteredClaims{Subject: "user-1"},
			OrgID:            orgID.String(),
			ConnectionID:     "conn-2",
		},
	}

	store := memstore.New()
	store.SetRoles(orgID.String(), SystemRoles())
	store.AddAssignment(authorization.Assignment{
		OrgID: orgID.String(), Subject: "user-1", RoleKey: string(RoleOwner),
	})
	authorizer, err := NewAuthorizer(store)
	if err != nil {
		t.Fatalf("NewAuthorizer() error = %v", err)
	}

	auth := Authenticator{
		Verifier:     verifier,
		Provisioning: stubOAuthProvisioning(true),
		States:       &fakeAccessStates{},
		Authorizer:   authorizer,
		Repository: Repository{
			Roles: oauthStubRoleReader{roles: []authorization.Role{RoleOwner}},
		},
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Get("/verified", auth.MiddlewareVerified(), func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	app.Get("/protected", auth.Middleware(PermFinanceAccountsRead), func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

	for _, tc := range []struct {
		name   string
		path   string
		token  string
		status int
	}{
		{"human on verified", "/verified", "human-token", http.StatusOK},
		{"human on protected", "/protected", "human-token", http.StatusOK},
		{"delegated aud on verified", "/verified", "mcp-aud-token", http.StatusUnauthorized},
		{"delegated aud on protected", "/protected", "mcp-aud-token", http.StatusUnauthorized},
		{"delegated conn_id on verified", "/verified", "mcp-conn-only", http.StatusUnauthorized},
		{"delegated conn_id on protected", "/protected", "mcp-conn-only", http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("Authorization", "Bearer "+tc.token)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test error = %v", err)
			}
			if resp.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.status)
			}
		})
	}
}

func TestMCPUserRoleDelegation(t *testing.T) {
	specs := RegisteredPermissions()
	var found bool
	for _, spec := range specs {
		if spec.Key == PermSettingsMCPUse {
			found = true
			if spec.Privileged {
				t.Fatal("settings.mcp.use must have Privileged=false")
			}
			if !slices.Equal(spec.Scopes, []ScopeType{ScopeOrg}) || spec.Risk != RiskHigh {
				t.Fatalf("unexpected spec metadata: scopes=%v risk=%s", spec.Scopes, spec.Risk)
			}
		}
	}
	if !found {
		t.Fatal("settings.mcp.use missing from RegisteredPermissions()")
	}

	catalog, err := NewCatalog()
	if err != nil {
		t.Fatalf("NewCatalog() error = %v", err)
	}
	sysRoles := SystemRoles()
	defs := make([]authorization.RoleDef, 0, len(sysRoles))
	roleDefs := make([]RoleDefinition, 0, len(sysRoles))
	for _, r := range sysRoles {
		defs = append(defs, r)
		roleDefs = append(roleDefs, RoleDefinition{Key: r.Key, System: r.System, Permissions: r.Permissions})
	}
	if privilegedRole(roleDefs, string(RoleMCPUser)) {
		t.Fatal("mcp_user must not be treated as a privileged role")
	}

	orgID := uuid.NewString()
	adminAssignments := []authorization.Assignment{
		{OrgID: orgID, Subject: "admin-user", RoleKey: string(RoleAdmin)},
	}
	adminAllowed, err := canGrantWithScopes(context.Background(), catalog, adminAssignments, defs, authorization.Assignment{
		OrgID: orgID, Subject: "target-user", RoleKey: string(RoleMCPUser),
	}, nil)
	if err != nil || !adminAllowed {
		t.Fatalf("admin should be allowed to grant mcp_user: allowed=%v err=%v", adminAllowed, err)
	}

	siteAssignments := []authorization.Assignment{
		{OrgID: orgID, Subject: "site-user", RoleKey: string(RoleSiteManager)},
	}
	siteAllowed, err := canGrantWithScopes(context.Background(), catalog, siteAssignments, defs, authorization.Assignment{
		OrgID: orgID, Subject: "target-user", RoleKey: string(RoleMCPUser),
	}, nil)
	if err != nil || siteAllowed {
		t.Fatalf("site_manager must NOT be allowed to grant mcp_user: allowed=%v err=%v", siteAllowed, err)
	}
}

func TestMCPAuthorizerDecisions(t *testing.T) {
	orgID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	locA := uuid.MustParse("aaaa0000-0000-0000-0000-000000000001")
	locB := uuid.MustParse("bbbb0000-0000-0000-0000-000000000002")
	const resource = "https://mcp.falak.demo.manova.space/mcp"

	store := memstore.New()
	store.SetRoles(orgID.String(), SystemRoles())
	// site-mgr-mcp: has site_manager (which lacks settings.mcp.use) + mcp_user
	store.AddAssignment(authorization.Assignment{OrgID: orgID.String(), Subject: "site-mgr-mcp", RoleKey: string(RoleSiteManager)})
	store.AddAssignment(authorization.Assignment{OrgID: orgID.String(), Subject: "site-mgr-mcp", RoleKey: string(RoleMCPUser)})
	// supervisor-mcp: scoped to locA + mcp_user (no inventory.cost.read)
	store.AddAssignment(authorization.Assignment{OrgID: orgID.String(), Subject: "supervisor-mcp", RoleKey: string(RoleSupervisor), Scope: authorization.Scope{Type: "location", ID: locA.String()}})
	store.AddAssignment(authorization.Assignment{OrgID: orgID.String(), Subject: "supervisor-mcp", RoleKey: string(RoleMCPUser)})
	// cashier-no-mcp: lacks settings.mcp.use
	store.AddAssignment(authorization.Assignment{OrgID: orgID.String(), Subject: "cashier-no-mcp", RoleKey: string(RoleCashier)})

	authorizer, err := NewAuthorizer(store)
	if err != nil {
		t.Fatalf("NewAuthorizer() error = %v", err)
	}

	verifier := mapTokenVerifier{
		"site-mgr-token": {
			RegisteredClaims: jwt.RegisteredClaims{Subject: "site-mgr-mcp", Audience: jwt.ClaimStrings{resource}},
			OrgID:            orgID.String(),
			ClientID:         "chatgpt-mcp",
			Scope:            MCPScopeRead,
			ConnectionID:     "conn-site-mgr",
		},
		"supervisor-token": {
			RegisteredClaims: jwt.RegisteredClaims{Subject: "supervisor-mcp", Audience: jwt.ClaimStrings{resource}},
			OrgID:            orgID.String(),
			ClientID:         "chatgpt-mcp",
			Scope:            MCPScopeRead,
			ConnectionID:     "conn-sup",
		},
		"no-mcp-token": {
			RegisteredClaims: jwt.RegisteredClaims{Subject: "cashier-no-mcp", Audience: jwt.ClaimStrings{resource}},
			OrgID:            orgID.String(),
			ClientID:         "chatgpt-mcp",
			Scope:            MCPScopeRead,
			ConnectionID:     "conn-cashier",
		},
		"wrong-aud-token": {
			RegisteredClaims: jwt.RegisteredClaims{Subject: "site-mgr-mcp", Audience: jwt.ClaimStrings{"https://api.falak.demo.manova.space"}},
			OrgID:            orgID.String(),
			ClientID:         "chatgpt-mcp",
			Scope:            MCPScopeRead,
			ConnectionID:     "conn-site-mgr",
		},
		"disallowed-scope-token": {
			RegisteredClaims: jwt.RegisteredClaims{Subject: "site-mgr-mcp", Audience: jwt.ClaimStrings{resource}},
			OrgID:            orgID.String(),
			ClientID:         "chatgpt-mcp",
			Scope:            "mcp:read mcp:admin",
			ConnectionID:     "conn-site-mgr",
		},
	}

	checker := fakeMCPConnectionChecker{
		statuses: map[string]MCPConnectionStatus{
			"conn-site-mgr": {Active: true, UserID: "site-mgr-mcp", OrgID: orgID.String(), ClientID: "chatgpt-mcp", Resource: resource, Scopes: []string{MCPScopeRead}},
			"conn-sup":      {Active: true, UserID: "supervisor-mcp", OrgID: orgID.String(), ClientID: "chatgpt-mcp", Resource: resource, Scopes: []string{MCPScopeRead}},
			"conn-cashier":  {Active: true, UserID: "cashier-no-mcp", OrgID: orgID.String(), ClientID: "chatgpt-mcp", Resource: resource, Scopes: []string{MCPScopeRead}},
		},
	}

	authz := MCPAuthorizer{
		Verifier:          verifier,
		ExpectedResource:  resource,
		ConnectionChecker: checker,
		Provisioning:      stubOAuthProvisioning(true),
		States:            &fakeAccessStates{},
		Modules:           fakeMCPModules{"inventory": true, "finance": true, "assets": true, "sales": true, "reports": false},
		Authorizer:        authorizer,
	}

	t.Run("site_manager + mcp_user gets unmasked inventory cost", func(t *testing.T) {
		dec, err := authz.Authorize(context.Background(), "site-mgr-token", MCPAuthRequest{
			ToolName:           "stock_levels",
			RequiredPermission: PermInventoryBalanceRead,
			Module:             "inventory",
			SensitivityChecks: []MCPSensitivityCheck{
				{Category: "cost", Permission: PermInventoryCostRead},
			},
		})
		if err != nil {
			t.Fatalf("Authorize() error = %v", err)
		}
		if !dec.AllowedSensitive["cost"] || !slices.Equal(dec.UnmaskedCategories, []string{"cost"}) {
			t.Fatalf("expected unmasked cost, got %+v", dec)
		}
	})

	t.Run("supervisor scoped to locA sees masked cost and scope restriction", func(t *testing.T) {
		dec, err := authz.Authorize(context.Background(), "supervisor-token", MCPAuthRequest{
			ToolName:           "stock_levels",
			RequiredPermission: PermInventoryBalanceRead,
			Module:             "inventory",
			AcrossScopeType:    "location",
			SensitivityChecks: []MCPSensitivityCheck{
				{Category: "cost", Permission: PermInventoryCostRead},
			},
		})
		if err != nil {
			t.Fatalf("Authorize() error = %v", err)
		}
		if dec.AllScopes || !slices.Equal(dec.AllowedScopeIDs, []string{locA.String()}) {
			t.Fatalf("expected scope locA only, got all=%v ids=%v", dec.AllScopes, dec.AllowedScopeIDs)
		}
		if dec.AllowedSensitive["cost"] || len(dec.UnmaskedCategories) != 0 {
			t.Fatalf("supervisor must not see unmasked cost, got %+v", dec.UnmaskedCategories)
		}

		// Asking explicitly for locB fails with scope reason.
		_, err = authz.Authorize(context.Background(), "supervisor-token", MCPAuthRequest{
			ToolName:           "stock_levels",
			RequiredPermission: PermInventoryBalanceRead,
			Module:             "inventory",
			Scopes:             []authorization.Scope{LocationScope(locB.String())},
		})
		var authErr *MCPAuthError
		if !errors.As(err, &authErr) || authErr.HTTPStatus != http.StatusForbidden || authErr.Reason != "scope" {
			t.Fatalf("expected 403 scope refusal for locB, got %v", err)
		}
	})

	t.Run("site_manager sees assets_cost unmasked while supervisor gets assets_cost masked", func(t *testing.T) {
		dec, err := authz.Authorize(context.Background(), "site-mgr-token", MCPAuthRequest{
			ToolName:           "assets",
			RequiredPermission: PermAssetsRead,
			Module:             "assets",
			AcrossScopeType:    "site",
			SensitivityChecks: []MCPSensitivityCheck{
				{Category: "assets_cost", Permission: PermAssetsCostRead},
			},
		})
		if err != nil {
			t.Fatalf("site-mgr assets error = %v", err)
		}
		if !dec.AllowedSensitive["assets_cost"] || !slices.Equal(dec.UnmaskedCategories, []string{"assets_cost"}) {
			t.Fatalf("expected unmasked assets_cost for site_manager, got %+v", dec.UnmaskedCategories)
		}

		// Location-scoped supervisor lacks site-scoped assets.read (locA != site).
		if _, err := authz.Authorize(context.Background(), "supervisor-token", MCPAuthRequest{
			ToolName:           "assets",
			RequiredPermission: PermAssetsRead,
			Module:             "assets",
			AcrossScopeType:    "site",
		}); err == nil {
			t.Fatal("expected location-scoped supervisor to be denied site-scoped assets.read")
		}
	})

	t.Run("enforces global read-only cap", func(t *testing.T) {
		_, err := authz.Authorize(context.Background(), "site-mgr-token", MCPAuthRequest{
			ToolName:           "create_entry",
			RequiredPermission: PermFinanceEntriesWrite,
		})
		var authErr *MCPAuthError
		if !errors.As(err, &authErr) || authErr.Reason != "read_only_cap" {
			t.Fatalf("expected read_only_cap refusal, got %v", err)
		}
	})

	t.Run("rejects wrong aud, extra write scope, missing settings.mcp.use, disabled module, revoked conn", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			token  string
			req    MCPAuthRequest
			status int
			code   apierr.Code
		}{
			{"wrong aud", "wrong-aud-token", MCPAuthRequest{ToolName: "whoami"}, http.StatusUnauthorized, apierr.InvalidToken},
			{"disallowed scope", "disallowed-scope-token", MCPAuthRequest{ToolName: "whoami"}, http.StatusForbidden, apierr.Forbidden},
			{"missing mcp.use", "no-mcp-token", MCPAuthRequest{ToolName: "whoami"}, http.StatusForbidden, apierr.Forbidden},
			{"disabled module", "site-mgr-token", MCPAuthRequest{ToolName: "profit_and_loss", RequiredPermission: PermReportsRead, Module: "reports"}, http.StatusForbidden, apierr.ModuleNotEnabled},
		} {
			t.Run(tc.name, func(t *testing.T) {
				_, err := authz.Authorize(context.Background(), tc.token, tc.req)
				var authErr *MCPAuthError
				if !errors.As(err, &authErr) || authErr.HTTPStatus != tc.status || authErr.Code != tc.code {
					t.Fatalf("got (%v), want status=%d code=%s", err, tc.status, tc.code)
				}
			})
		}

		// Revoke conn_id live -> immediate 401 invalid_token.
		checker.statuses["conn-site-mgr"] = MCPConnectionStatus{Active: false, RevokedReason: "user_revoked"}
		_, err := authz.Authorize(context.Background(), "site-mgr-token", MCPAuthRequest{ToolName: "whoami"})
		var authErr *MCPAuthError
		if !errors.As(err, &authErr) || authErr.HTTPStatus != http.StatusUnauthorized {
			t.Fatalf("expected 401 after revocation, got %v", err)
		}
	})
}

type stubOAuthGRPCClient struct {
	authv1.OAuthServiceClient
	resp *authv1.GetOAuthConnectionStatusResponse
	err  error
}

func (s stubOAuthGRPCClient) GetOAuthConnectionStatus(context.Context, *authv1.GetOAuthConnectionStatusRequest, ...grpc.CallOption) (*authv1.GetOAuthConnectionStatusResponse, error) {
	return s.resp, s.err
}

func TestGRPCMCPConnectionChecker(t *testing.T) {
	ctx := context.Background()

	checker := NewGRPCMCPConnectionCheckerFromClient(stubOAuthGRPCClient{
		resp: &authv1.GetOAuthConnectionStatusResponse{
			Active:   true,
			UserId:   "u1",
			OrgId:    "o1",
			ClientId: "chatgpt-mcp",
			Resource: "https://mcp.falak.demo.manova.space/mcp",
			Scopes:   []string{MCPScopeRead},
		},
	})
	got, err := checker.CheckConnection(ctx, "conn-1")
	if err != nil || !got.Active || got.UserID != "u1" || got.ClientID != "chatgpt-mcp" {
		t.Fatalf("CheckConnection active = (%+v, %v)", got, err)
	}

	notFoundChecker := NewGRPCMCPConnectionCheckerFromClient(stubOAuthGRPCClient{
		err: status.Error(codes.NotFound, "missing"),
	})
	got, err = notFoundChecker.CheckConnection(ctx, "conn-missing")
	if err != nil || got.Active || got.RevokedReason != "not_found" {
		t.Fatalf("CheckConnection NotFound = (%+v, %v)", got, err)
	}

	unavailChecker := NewGRPCMCPConnectionCheckerFromClient(stubOAuthGRPCClient{
		err: status.Error(codes.Unavailable, "down"),
	})
	if _, err := unavailChecker.CheckConnection(ctx, "conn-down"); err == nil {
		t.Fatal("expected error when gRPC upstream is unavailable")
	}
}

type fakeMCPSettingsReader struct {
	settings MCPSettings
	err      error
}

func (f fakeMCPSettingsReader) GetMCPSettings(context.Context) (MCPSettings, error) {
	return f.settings, f.err
}

type fakeAmountLimitAuthorizer struct {
	authorization.Authorizer
	limits map[string]int64
}

func (f fakeAmountLimitAuthorizer) ResolveMaxAmountLimit(ctx context.Context, principal authorization.Principal, permission authorization.Permission, resource authorization.Resource) (bool, bool, *big.Int, error) {
	dec, err := f.Check(ctx, principal, permission, resource)
	if err != nil || !dec.Allowed {
		return false, false, nil, err
	}
	if lim, ok := f.limits[principal.Subject]; ok {
		return true, false, big.NewInt(lim), nil
	}
	return true, true, nil, nil
}

func TestMCPAuthorizerWriteChecks(t *testing.T) {
	orgID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	const resource = "https://mcp.falak.demo.manova.space/mcp"

	store := memstore.New()
	store.SetRoles(orgID.String(), SystemRoles())
	store.AddAssignment(authorization.Assignment{OrgID: orgID.String(), Subject: "owner-mcp", RoleKey: string(RoleAdmin)})
	store.AddAssignment(authorization.Assignment{OrgID: orgID.String(), Subject: "limited-mgr", RoleKey: string(RoleSiteManager)})
	store.AddAssignment(authorization.Assignment{OrgID: orgID.String(), Subject: "limited-mgr", RoleKey: string(RoleMCPUser)})

	authorizer, err := NewAuthorizer(store)
	if err != nil {
		t.Fatalf("NewAuthorizer() error = %v", err)
	}
	limitAuthz := fakeAmountLimitAuthorizer{
		Authorizer: authorizer,
		limits:     map[string]int64{"limited-mgr": 500_000},
	}

	verifier := mapTokenVerifier{
		"read-only-token": {
			RegisteredClaims: jwt.RegisteredClaims{Subject: "owner-mcp", Audience: jwt.ClaimStrings{resource}},
			OrgID:            orgID.String(),
			ClientID:         "chatgpt-mcp",
			Scope:            MCPScopeRead,
			ConnectionID:     "conn-write",
		},
		"write-token": {
			RegisteredClaims: jwt.RegisteredClaims{Subject: "owner-mcp", Audience: jwt.ClaimStrings{resource}},
			OrgID:            orgID.String(),
			ClientID:         "chatgpt-mcp",
			Scope:            MCPScopeRead + " " + MCPScopeWrite,
			ConnectionID:     "conn-write",
		},
		"limited-write-token": {
			RegisteredClaims: jwt.RegisteredClaims{Subject: "limited-mgr", Audience: jwt.ClaimStrings{resource}},
			OrgID:            orgID.String(),
			ClientID:         "chatgpt-mcp",
			Scope:            MCPScopeRead + " " + MCPScopeWrite,
			ConnectionID:     "conn-limited",
		},
	}

	checker := fakeMCPConnectionChecker{
		statuses: map[string]MCPConnectionStatus{
			"conn-write":   {Active: true, UserID: "owner-mcp", OrgID: orgID.String(), ClientID: "chatgpt-mcp", Resource: resource, Scopes: []string{MCPScopeRead, MCPScopeWrite}},
			"conn-limited": {Active: true, UserID: "limited-mgr", OrgID: orgID.String(), ClientID: "chatgpt-mcp", Resource: resource, Scopes: []string{MCPScopeRead, MCPScopeWrite}},
		},
	}

	baseAuthz := MCPAuthorizer{
		Verifier:          verifier,
		ExpectedResource:  resource,
		ConnectionChecker: checker,
		Provisioning:      stubOAuthProvisioning(true),
		States:            &fakeAccessStates{},
		Modules:           fakeMCPModules{"finance": true},
		Authorizer:        limitAuthz,
		Settings:          fakeMCPSettingsReader{settings: MCPSettings{WritesEnabled: true}},
	}

	amtSmall := int64(250_000)
	amtOverOrg := int64(400_000)
	amtOverRole := int64(600_000)

	writeReq := MCPAuthRequest{
		ToolName:           "create_expense_draft",
		RequiredScope:      MCPScopeWrite,
		IsWrite:            true,
		RequiredPermission: PermFinanceEntriesWrite,
		AlternatePerm:      PermFinanceEntriesWriteOwn,
		Module:             "finance",
		AmountMinorUnits:   &amtSmall,
	}

	// 1. Read-only token rejected for write tool.
	if _, err := baseAuthz.Authorize(context.Background(), "read-only-token", writeReq); err == nil {
		t.Fatal("expected read-only token to be rejected for write tool")
	}

	// 2. Writes disabled in org settings (or nil Settings) -> 403 mcp_writes_disabled.
	disabledAuthz := baseAuthz
	disabledAuthz.Settings = nil
	_, err = disabledAuthz.Authorize(context.Background(), "write-token", writeReq)
	var authErr *MCPAuthError
	if !errors.As(err, &authErr) || authErr.Reason != "mcp_writes_disabled" {
		t.Fatalf("nil settings err = %v, want mcp_writes_disabled", err)
	}

	// 3. Org ceiling lower than role limit -> enforces min(role, org) = 300_000.
	orgLimit := int64(300_000)
	orgCappedAuthz := baseAuthz
	orgCappedAuthz.Settings = fakeMCPSettingsReader{settings: MCPSettings{WritesEnabled: true, MaxWriteAmountMinorUnits: &orgLimit}}

	overOrgReq := writeReq
	overOrgReq.AmountMinorUnits = &amtOverOrg
	_, err = orgCappedAuthz.Authorize(context.Background(), "limited-write-token", overOrgReq)
	if !errors.As(err, &authErr) || authErr.Code != apierr.AmountLimitExceeded || authErr.LimitMinorUnits == nil || *authErr.LimitMinorUnits != orgLimit {
		t.Fatalf("over org limit err = %+v, want amount_limit_exceeded with limit=%d", err, orgLimit)
	}

	// 4. Role limit lower than org ceiling -> enforces min(role, org) = 500_000.
	highOrgLimit := int64(1_000_000)
	roleCappedAuthz := baseAuthz
	roleCappedAuthz.Settings = fakeMCPSettingsReader{settings: MCPSettings{WritesEnabled: true, MaxWriteAmountMinorUnits: &highOrgLimit}}

	overRoleReq := writeReq
	overRoleReq.AmountMinorUnits = &amtOverRole
	_, err = roleCappedAuthz.Authorize(context.Background(), "limited-write-token", overRoleReq)
	if !errors.As(err, &authErr) || authErr.Code != apierr.AmountLimitExceeded || authErr.LimitMinorUnits == nil || *authErr.LimitMinorUnits != 500_000 {
		t.Fatalf("over role limit err = %+v, want amount_limit_exceeded with limit=500000", err)
	}

	// 5. Allowed write returns effective ceiling.
	dec, err := roleCappedAuthz.Authorize(context.Background(), "limited-write-token", writeReq)
	if err != nil {
		t.Fatalf("allowed write err = %v", err)
	}
	if dec.EffectiveMaxAmountMinorUnits == nil || *dec.EffectiveMaxAmountMinorUnits != 500_000 {
		t.Fatalf("EffectiveMaxAmountMinorUnits = %v, want 500000", dec.EffectiveMaxAmountMinorUnits)
	}
}
