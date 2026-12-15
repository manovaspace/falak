package identity

import (
	"context"
	"errors"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authv1 "github.com/manovaspace/orbit-auth/api/auth/v1"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbit "github.com/manovaspace/orbit-kit/observability"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

const (
	// MCPScopeRead is the OAuth scope for read-only MCP tool access.
	MCPScopeRead = "mcp:read"
	// MCPScopeWrite is the OAuth scope for controlled staging MCP write tools.
	MCPScopeWrite = "mcp:write"
)

// allowedMCPReadPermissions enumerates the read-only permissions any v1 MCP
// tool may check. Any permission outside this set is refused by the global
// read-only cap regardless of token or user role.
var allowedMCPReadPermissions = map[authorization.Permission]struct{}{
	"":                        {}, // whoami uses settings.mcp.use only
	PermSettingsMCPUse:        {},
	PermFinanceAccountsRead:   {},
	PermFinanceEntriesRead:    {},
	PermFinanceEntriesReadOwn: {},
	PermFinanceCategoriesRead: {},
	PermFinanceChequesRead:    {},
	PermReportsRead:           {},
	PermInventoryBalanceRead:  {},
	PermInventoryCatalogRead:  {},
	PermInventoryCostRead:     {},
	PermMovementsReadAll:      {},
	PermMovementsReadOwn:      {},
	PermPartiesRead:           {},
	PermPartiesNamesRead:      {},
	PermPartiesSensitiveRead:  {},
	PermStructureSitesRead:    {},
	PermSalesDayCloseRead:     {},
	PermDiscrepanciesRead:     {},
	PermAssetsRead:            {},
	PermAssetsCostRead:        {},
	PermPeoplePayrollRead:     {},
	PermPeopleWorkLogsRecord:  {},
}

// IsAllowedMCPReadPermission reports whether permission falls within the v1
// global read-only MCP cap.
func IsAllowedMCPReadPermission(permission authorization.Permission) bool {
	_, ok := allowedMCPReadPermissions[CanonicalPermission(permission)]
	return ok
}

var allowedMCPWritePermissions = map[authorization.Permission]struct{}{
	PermFinanceEntriesWrite:    {},
	PermFinanceEntriesWriteOwn: {},
}

// IsAllowedMCPWritePermission reports whether permission is in the explicit
// controlled MCP write permission allowlist.
func IsAllowedMCPWritePermission(permission authorization.Permission) bool {
	_, ok := allowedMCPWritePermissions[CanonicalPermission(permission)]
	return ok
}

// IsAllowedMCPPermission reports whether permission is allowed for the given
// read or write MCP tool mode.
func IsAllowedMCPPermission(permission authorization.Permission, isWrite bool) bool {
	if IsAllowedMCPReadPermission(permission) {
		return true
	}
	return isWrite && IsAllowedMCPWritePermission(permission)
}

// MCPConnectionStatus mirrors Orbit Auth's live OAuth connection status for an
// active delegated token.
type MCPConnectionStatus struct {
	Active        bool
	RevokedReason string
	UserID        string
	OrgID         string
	ClientID      string
	Resource      string
	Scopes        []string
}

// MCPConnectionChecker verifies that an OAuth connection ID remains active in
// Orbit Auth. Implementations must fail closed on revocation or lookup failure.
type MCPConnectionChecker interface {
	CheckConnection(ctx context.Context, connectionID string) (MCPConnectionStatus, error)
}

// GRPCMCPConnectionChecker queries Orbit Auth's OAuthService.GetOAuthConnectionStatus
// over internal gRPC.
type GRPCMCPConnectionChecker struct {
	conn    *grpc.ClientConn
	client  authv1.OAuthServiceClient
	timeout time.Duration
}

// NewGRPCMCPConnectionChecker dials Orbit Auth's gRPC endpoint with internal auth
// and tracing interceptors.
func NewGRPCMCPConnectionChecker(addr string) (*GRPCMCPConnectionChecker, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return nil, errors.New("AUTH_GRPC_ADDR is required for live MCP connection verification")
	}
	dialOpts := append(
		orbit.GRPCDialOptions(),
		orbit.InternalAuthDialOption(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	conn, err := grpc.NewClient(addr, dialOpts...)
	if err != nil {
		return nil, err
	}
	return &GRPCMCPConnectionChecker{
		conn:    conn,
		client:  authv1.NewOAuthServiceClient(conn),
		timeout: 3 * time.Second,
	}, nil
}

// NewGRPCMCPConnectionCheckerFromClient constructs a checker around an existing
// gRPC client stub (primarily for tests).
func NewGRPCMCPConnectionCheckerFromClient(client authv1.OAuthServiceClient) *GRPCMCPConnectionChecker {
	return &GRPCMCPConnectionChecker{client: client, timeout: 3 * time.Second}
}

// Close closes the underlying gRPC connection if owned by the checker.
func (c *GRPCMCPConnectionChecker) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

// CheckConnection queries Orbit Auth for the live status of connectionID.
func (c *GRPCMCPConnectionChecker) CheckConnection(ctx context.Context, connectionID string) (MCPConnectionStatus, error) {
	if c == nil || c.client == nil || strings.TrimSpace(connectionID) == "" {
		return MCPConnectionStatus{}, errors.New("connection checker is unavailable")
	}
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	resp, err := c.client.GetOAuthConnectionStatus(callCtx, &authv1.GetOAuthConnectionStatusRequest{
		ConnectionId: connectionID,
	})
	if err != nil {
		if st, ok := status.FromError(err); ok && st.Code() == codes.NotFound {
			return MCPConnectionStatus{Active: false, RevokedReason: "not_found"}, nil
		}
		return MCPConnectionStatus{}, err
	}
	return MCPConnectionStatus{
		Active:        resp.GetActive(),
		RevokedReason: resp.GetRevokedReason(),
		UserID:        resp.GetUserId(),
		OrgID:         resp.GetOrgId(),
		ClientID:      resp.GetClientId(),
		Resource:      resp.GetResource(),
		Scopes:        append([]string(nil), resp.GetScopes()...),
	}, nil
}

// MCPModuleChecker reports whether a product module is enabled for an organization.
type MCPModuleChecker interface {
	Enabled(ctx context.Context, orgID uuid.UUID, module string) (bool, error)
}

// MCPSensitivityCheck requests evaluation of a field-masking companion permission
// (for example, inventory.cost.read -> "cost" or parties.sensitive.read -> "sensitive").
type MCPSensitivityCheck struct {
	Category   string
	Permission authorization.Permission
}

// MCPAuthRequest describes one MCP tool authorization check.
type MCPAuthRequest struct {
	ToolName           string
	RequiredScope      string
	IsWrite            bool
	AmountMinorUnits   *int64
	RequiredPermission authorization.Permission
	AlternatePerm      authorization.Permission // e.g., finance.entries.read.own or parties.names.read
	Module             string
	Scopes             []authorization.Scope
	AcrossScopeType    string // e.g., "site" or "location" for list queries when Scopes is empty
	SensitivityChecks  []MCPSensitivityCheck
}

// MCPAuthDecision holds the resolved caller context and authorized scopes for one
// allowed MCP tool call.
type MCPAuthDecision struct {
	Subject                      string
	OrgID                        uuid.UUID
	ClientID                     string
	ConnectionID                 string
	TokenScopes                  []string
	RequestedScopes              []string
	AllScopes                    bool
	AllowedScopeIDs              []string
	GrantedPermission            authorization.Permission
	EffectiveMaxAmountMinorUnits *int64
	AllowedSensitive             map[string]bool
	UnmaskedCategories           []string
}

// MCPAuthError carries HTTP + MCP structured refusal details from Authorize.
type MCPAuthError struct {
	HTTPStatus        int
	Code              apierr.Code
	Message           string
	Reason            string
	MissingPermission string
	FixableBy         []string
	LimitMinorUnits   *int64
	Subject           string
	OrgID             uuid.UUID
	ClientID          string
	ConnectionID      string
}

func (e *MCPAuthError) Error() string {
	return e.Message
}

// MCPAuthorizer is the single unified authorization decision point for all
// delegated MCP requests. Every check fails closed.
type MCPAuthorizer struct {
	Verifier          AccessTokenVerifier
	ExpectedResource  string
	ConnectionChecker MCPConnectionChecker
	Provisioning      ProvisioningChecker
	States            AccessStates
	Modules           MCPModuleChecker
	Authorizer        authorization.Authorizer
	Store             AccessStore
	Settings          MCPSettingsReader
}

// Authorize validates a delegated OAuth 2.1 bearer token, verifies the live
// connection in Orbit Auth, checks provisioning, lifecycle states, entitlements,
// the read/write capability gate, settings.mcp.use, and the target Falak permission/scopes.
func (a MCPAuthorizer) Authorize(ctx context.Context, rawToken string, req MCPAuthRequest) (MCPAuthDecision, error) {
	requiredScope := strings.TrimSpace(req.RequiredScope)
	if requiredScope == "" {
		requiredScope = MCPScopeRead
	}
	if requiredScope != MCPScopeRead && requiredScope != MCPScopeWrite {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus: fiber.StatusForbidden,
			Code:       apierr.Forbidden,
			Message:    "requested MCP scope is not supported",
			Reason:     "unsupported_scope",
		}
	}
	if req.IsWrite && requiredScope != MCPScopeWrite {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus: fiber.StatusForbidden,
			Code:       apierr.Forbidden,
			Message:    "write MCP tool requires mcp:write scope",
			Reason:     "insufficient_scope",
		}
	}
	altAllowed := req.AlternatePerm == "" || IsAllowedMCPPermission(req.AlternatePerm, req.IsWrite) ||
		(req.ToolName == "stock_levels" && CanonicalPermission(req.AlternatePerm) == PermInventoryWrite)
	if !IsAllowedMCPPermission(req.RequiredPermission, req.IsWrite) || !altAllowed {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus: fiber.StatusForbidden,
			Code:       apierr.Forbidden,
			Message:    "tool operation exceeds allowed MCP capability",
			Reason:     "read_only_cap",
		}
	}
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" || a.Verifier == nil {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus: fiber.StatusUnauthorized,
			Code:       apierr.InvalidToken,
			Message:    "invalid or missing access token",
			Reason:     "invalid_token",
		}
	}
	claims, err := a.Verifier.ParseAccessToken(rawToken)
	if err != nil || claims == nil {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus: fiber.StatusUnauthorized,
			Code:       apierr.InvalidToken,
			Message:    "invalid or expired access token",
			Reason:     "invalid_token",
		}
	}
	expectedResource := strings.TrimRight(strings.TrimSpace(a.ExpectedResource), "/")
	if expectedResource == "" || (!claims.HasAudience(expectedResource) && !claims.HasAudience(strings.TrimSpace(a.ExpectedResource))) {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus: fiber.StatusUnauthorized,
			Code:       apierr.InvalidToken,
			Message:    "token audience does not match MCP resource",
			Reason:     "invalid_audience",
			Subject:    claims.Subject,
			ClientID:   claims.ClientID,
		}
	}
	orgID, hasOrg := claims.OrganizationID()
	if !hasOrg || orgID == uuid.Nil || strings.TrimSpace(claims.Subject) == "" ||
		strings.TrimSpace(claims.ConnectionID) == "" || strings.TrimSpace(claims.ClientID) == "" {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus:   fiber.StatusUnauthorized,
			Code:         apierr.InvalidToken,
			Message:      "delegated token is missing required claims",
			Reason:       "invalid_claims",
			Subject:      claims.Subject,
			OrgID:        orgID,
			ClientID:     claims.ClientID,
			ConnectionID: claims.ConnectionID,
		}
	}
	if !claims.HasScope(requiredScope) {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus:   fiber.StatusForbidden,
			Code:         apierr.Forbidden,
			Message:      "token lacks " + requiredScope + " scope",
			Reason:       "insufficient_scope",
			Subject:      claims.Subject,
			OrgID:        orgID,
			ClientID:     claims.ClientID,
			ConnectionID: claims.ConnectionID,
		}
	}
	if !tokenScopesSupported(claims.Scope) {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus:   fiber.StatusForbidden,
			Code:         apierr.Forbidden,
			Message:      "token carries disallowed MCP scope",
			Reason:       "read_only_cap",
			Subject:      claims.Subject,
			OrgID:        orgID,
			ClientID:     claims.ClientID,
			ConnectionID: claims.ConnectionID,
		}
	}

	if a.ConnectionChecker == nil {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus:   fiber.StatusServiceUnavailable,
			Code:         apierr.UpstreamUnavailable,
			Message:      "connection verification unavailable",
			Reason:       "connection_checker_unavailable",
			Subject:      claims.Subject,
			OrgID:        orgID,
			ClientID:     claims.ClientID,
			ConnectionID: claims.ConnectionID,
		}
	}
	connStatus, err := a.ConnectionChecker.CheckConnection(ctx, claims.ConnectionID)
	if err != nil {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus:   fiber.StatusServiceUnavailable,
			Code:         apierr.UpstreamUnavailable,
			Message:      "unable to verify OAuth connection status",
			Reason:       "connection_lookup_failed",
			Subject:      claims.Subject,
			OrgID:        orgID,
			ClientID:     claims.ClientID,
			ConnectionID: claims.ConnectionID,
		}
	}
	if !connStatus.Active ||
		connStatus.UserID != claims.Subject ||
		connStatus.OrgID != orgID.String() ||
		connStatus.ClientID != claims.ClientID ||
		!slices.Contains(connStatus.Scopes, requiredScope) ||
		(connStatus.Resource != "" && strings.TrimRight(connStatus.Resource, "/") != expectedResource) {
		reason := "connection_revoked"
		if strings.TrimSpace(connStatus.RevokedReason) != "" {
			reason = "connection_" + strings.TrimSpace(connStatus.RevokedReason)
		}
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus:   fiber.StatusUnauthorized,
			Code:         apierr.InvalidToken,
			Message:      "OAuth connection is no longer active",
			Reason:       reason,
			Subject:      claims.Subject,
			OrgID:        orgID,
			ClientID:     claims.ClientID,
			ConnectionID: claims.ConnectionID,
		}
	}

	orgCtx := tenancy.WithOrg(ctx, orgID)
	if a.Provisioning != nil {
		provisioned, provErr := a.Provisioning.Provisioned(orgCtx, orgID)
		if provErr != nil {
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusInternalServerError,
				Code:         apierr.InternalError,
				Message:      "unable to check organization provisioning",
				Reason:       "provisioning_check_failed",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		}
		if !provisioned {
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusForbidden,
				Code:         apierr.OrgNotProvisioned,
				Message:      "organization is not provisioned",
				Reason:       "org_not_provisioned",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		}
	}
	if a.States != nil {
		state, stErr := a.States.AccessState(orgCtx, orgID, claims.Subject)
		if stErr != nil {
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusInternalServerError,
				Code:         apierr.InternalError,
				Message:      "unable to check Falak access",
				Reason:       "access_state_failed",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		}
		switch {
		case state.Account == AccountDisabled:
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusUnauthorized,
				Code:         apierr.InvalidToken,
				Message:      "account is disabled",
				Reason:       "account_disabled",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		case state.Org == OrgSuspended:
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusForbidden,
				Code:         apierr.OrgSuspended,
				Message:      "organization is suspended",
				Reason:       "org_suspended",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		case state.Membership == MembershipSuspended:
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusForbidden,
				Code:         apierr.MembershipSuspended,
				Message:      "membership is suspended",
				Reason:       "membership_suspended",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		case state.Membership == MembershipRemoved:
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusForbidden,
				Code:         apierr.MembershipRemoved,
				Message:      "not a member of this organization",
				Reason:       "membership_removed",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		}
	}

	if req.Module != "" && a.Modules != nil {
		enabled, modErr := a.Modules.Enabled(orgCtx, orgID, req.Module)
		if modErr != nil {
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusInternalServerError,
				Code:         apierr.InternalError,
				Message:      "unable to verify module entitlement",
				Reason:       "entitlement_check_failed",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		}
		if !enabled {
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusForbidden,
				Code:         apierr.ModuleNotEnabled,
				Message:      "module is not enabled for this organization",
				Reason:       "module_not_enabled",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		}
	}

	if a.Authorizer == nil {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus:   fiber.StatusInternalServerError,
			Code:         apierr.InternalError,
			Message:      "authorization engine is unavailable",
			Reason:       "authorizer_unavailable",
			Subject:      claims.Subject,
			OrgID:        orgID,
			ClientID:     claims.ClientID,
			ConnectionID: claims.ConnectionID,
		}
	}

	principal := authorization.Principal{Subject: claims.Subject, OrgID: orgID.String()}
	mcpGate, err := a.Authorizer.Check(orgCtx, principal, PermSettingsMCPUse, authorization.Resource{OrgID: orgID.String()})
	if err != nil {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus:   fiber.StatusInternalServerError,
			Code:         apierr.InternalError,
			Message:      "unable to evaluate MCP access",
			Reason:       "authz_check_failed",
			Subject:      claims.Subject,
			OrgID:        orgID,
			ClientID:     claims.ClientID,
			ConnectionID: claims.ConnectionID,
		}
	}
	if !mcpGate.Allowed {
		return MCPAuthDecision{}, &MCPAuthError{
			HTTPStatus:        fiber.StatusForbidden,
			Code:              apierr.Forbidden,
			Message:           "insufficient permission",
			Reason:            "forbidden",
			MissingPermission: string(PermSettingsMCPUse),
			FixableBy:         fixableByFromStoreOrFallback(orgCtx, a.Store, PermSettingsMCPUse),
			Subject:           claims.Subject,
			OrgID:             orgID,
			ClientID:          claims.ClientID,
			ConnectionID:      claims.ConnectionID,
		}
	}

	decision := MCPAuthDecision{
		Subject:          claims.Subject,
		OrgID:            orgID,
		ClientID:         claims.ClientID,
		ConnectionID:     claims.ConnectionID,
		TokenScopes:      strings.Fields(claims.Scope),
		RequestedScopes:  formatScopes(req.Scopes),
		AllowedSensitive: make(map[string]bool),
	}

	if req.RequiredPermission != "" {
		grantedPerm, allScopes, scopeIDs, authErr := a.evaluateToolPermission(orgCtx, principal, req)
		if authErr != nil {
			authErr.Subject = claims.Subject
			authErr.OrgID = orgID
			authErr.ClientID = claims.ClientID
			authErr.ConnectionID = claims.ConnectionID
			return MCPAuthDecision{}, authErr
		}
		decision.GrantedPermission = grantedPerm
		decision.AllScopes = allScopes
		decision.AllowedScopeIDs = scopeIDs
	}

	if req.IsWrite {
		settingsReader := a.Settings
		if settingsReader == nil {
			if sr, ok := a.Store.(MCPSettingsReader); ok {
				settingsReader = sr
			}
		}
		if settingsReader == nil {
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusForbidden,
				Code:         apierr.Forbidden,
				Message:      "MCP write tools are disabled for this organization.",
				Reason:       "mcp_writes_disabled",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		}
		settings, err := settingsReader.GetMCPSettings(orgCtx)
		if err != nil {
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusInternalServerError,
				Code:         apierr.InternalError,
				Message:      "unable to check organization MCP write settings",
				Reason:       "mcp_settings_error",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		}
		if !settings.WritesEnabled {
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusForbidden,
				Code:         apierr.Forbidden,
				Message:      "MCP write tools are disabled for this organization.",
				Reason:       "mcp_writes_disabled",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		}
		effectiveLimit := cloneInt64Ptr(settings.MaxWriteAmountMinorUnits)
		if resolver, ok := a.Authorizer.(AmountLimitResolver); ok && decision.GrantedPermission != "" {
			allowed, unlimited, roleLimit, err := resolver.ResolveMaxAmountLimit(orgCtx, principal, decision.GrantedPermission, authorization.Resource{OrgID: orgID.String(), Scopes: req.Scopes})
			if err != nil {
				return MCPAuthDecision{}, &MCPAuthError{
					HTTPStatus:   fiber.StatusInternalServerError,
					Code:         apierr.InternalError,
					Message:      "unable to resolve role amount limit",
					Reason:       "authz_check_failed",
					Subject:      claims.Subject,
					OrgID:        orgID,
					ClientID:     claims.ClientID,
					ConnectionID: claims.ConnectionID,
				}
			}
			if allowed && !unlimited && roleLimit != nil && roleLimit.IsInt64() {
				roleVal := roleLimit.Int64()
				if effectiveLimit == nil || roleVal < *effectiveLimit {
					effectiveLimit = &roleVal
				}
			}
		}
		decision.EffectiveMaxAmountMinorUnits = effectiveLimit
		if req.AmountMinorUnits != nil && effectiveLimit != nil && *req.AmountMinorUnits > *effectiveLimit {
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:      fiber.StatusForbidden,
				Code:            apierr.AmountLimitExceeded,
				Message:         "requested amount exceeds the effective MCP write ceiling",
				Reason:          "amount_limit_exceeded",
				LimitMinorUnits: cloneInt64Ptr(effectiveLimit),
				Subject:         claims.Subject,
				OrgID:           orgID,
				ClientID:        claims.ClientID,
				ConnectionID:    claims.ConnectionID,
			}
		}
	}

	for _, sc := range req.SensitivityChecks {
		if sc.Permission == "" || !IsAllowedMCPReadPermission(sc.Permission) {
			continue
		}
		allowed, err := a.checkSensitivity(orgCtx, principal, sc.Permission, req)
		if err != nil {
			return MCPAuthDecision{}, &MCPAuthError{
				HTTPStatus:   fiber.StatusInternalServerError,
				Code:         apierr.InternalError,
				Message:      "unable to check field visibility permissions",
				Reason:       "authz_check_failed",
				Subject:      claims.Subject,
				OrgID:        orgID,
				ClientID:     claims.ClientID,
				ConnectionID: claims.ConnectionID,
			}
		}
		decision.AllowedSensitive[sc.Category] = allowed
		if allowed && !slices.Contains(decision.UnmaskedCategories, sc.Category) {
			decision.UnmaskedCategories = append(decision.UnmaskedCategories, sc.Category)
		}
	}
	sort.Strings(decision.UnmaskedCategories)
	return decision, nil
}

func (a MCPAuthorizer) evaluateToolPermission(ctx context.Context, principal authorization.Principal, req MCPAuthRequest) (authorization.Permission, bool, []string, *MCPAuthError) {
	candidates := []authorization.Permission{CanonicalPermission(req.RequiredPermission)}
	if req.AlternatePerm != "" {
		alt := CanonicalPermission(req.AlternatePerm)
		if alt != candidates[0] {
			candidates = append(candidates, alt)
		}
	}
	resource := authorization.Resource{OrgID: principal.OrgID, Scopes: req.Scopes}
	for _, perm := range candidates {
		dec, err := a.Authorizer.Check(ctx, principal, perm, resource)
		if err != nil {
			return "", false, nil, &MCPAuthError{
				HTTPStatus: fiber.StatusInternalServerError,
				Code:       apierr.InternalError,
				Message:    "unable to check Falak access",
				Reason:     "authz_check_failed",
			}
		}
		if dec.Allowed {
			allScopes := len(req.Scopes) == 0
			var scopeIDs []string
			if req.AcrossScopeType != "" && len(req.Scopes) == 0 {
				var scopeErr error
				allScopes, scopeIDs, scopeErr = a.Authorizer.AllowedScopes(ctx, principal, perm, req.AcrossScopeType)
				if scopeErr != nil {
					return "", false, nil, &MCPAuthError{
						HTTPStatus: fiber.StatusInternalServerError,
						Code:       apierr.InternalError,
						Message:    "unable to resolve allowed scopes",
						Reason:     "authz_check_failed",
					}
				}
			}
			return perm, allScopes, scopeIDs, nil
		}
	}

	if req.AcrossScopeType != "" && len(req.Scopes) == 0 {
		for _, perm := range candidates {
			all, ids, err := a.Authorizer.AllowedScopes(ctx, principal, perm, req.AcrossScopeType)
			if err != nil {
				return "", false, nil, &MCPAuthError{
					HTTPStatus: fiber.StatusInternalServerError,
					Code:       apierr.InternalError,
					Message:    "unable to resolve allowed scopes",
					Reason:     "authz_check_failed",
				}
			}
			if all || len(ids) > 0 {
				return perm, all, ids, nil
			}
		}
	}

	missingPerm := candidates[0]
	reason := "forbidden"
	if len(req.Scopes) > 0 {
		if held, matched := holdsAnyPermissionAnywhere(ctx, a.Authorizer, principal, candidates...); held {
			reason = "scope"
			if matched != "" {
				missingPerm = matched
			}
		}
	}
	code := apierr.Forbidden
	msg := "insufficient permission"
	if a.Store != nil {
		if entries, err := a.Store.ListRoleAssignmentEntries(ctx, principal.Subject); err == nil && len(entries) == 0 {
			code = apierr.AccessNotAssigned
			msg = "Falak access has not been assigned"
		}
	}
	return "", false, nil, &MCPAuthError{
		HTTPStatus:        fiber.StatusForbidden,
		Code:              code,
		Message:           msg,
		Reason:            reason,
		MissingPermission: string(missingPerm),
		FixableBy:         fixableByFromStoreOrFallback(ctx, a.Store, missingPerm),
	}
}

func (a MCPAuthorizer) checkSensitivity(ctx context.Context, principal authorization.Principal, perm authorization.Permission, req MCPAuthRequest) (bool, error) {
	dec, err := a.Authorizer.Check(ctx, principal, perm, authorization.Resource{
		OrgID:  principal.OrgID,
		Scopes: req.Scopes,
	})
	if err != nil {
		return false, err
	}
	if dec.Allowed {
		return true, nil
	}
	if req.AcrossScopeType != "" && len(req.Scopes) == 0 {
		all, ids, err := a.Authorizer.AllowedScopes(ctx, principal, perm, req.AcrossScopeType)
		if err != nil {
			return false, err
		}
		return all || len(ids) > 0, nil
	}
	return false, nil
}

func tokenScopesSupported(rawScope string) bool {
	fields := strings.Fields(rawScope)
	if len(fields) == 0 {
		return false
	}
	for _, s := range fields {
		if s != MCPScopeRead && s != MCPScopeWrite {
			return false
		}
	}
	return true
}

func formatScopes(scopes []authorization.Scope) []string {
	if len(scopes) == 0 {
		return nil
	}
	out := make([]string, 0, len(scopes))
	for _, s := range scopes {
		if s.Type != "" && s.ID != "" {
			out = append(out, s.Type+":"+s.ID)
		}
	}
	sort.Strings(out)
	return out
}
