package identity

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/gateway"
	"github.com/manovaspace/falak/apps/api/internal/platform/ratelimit"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

const refreshCookie = "falak_refresh"

// ModuleLister returns the module names enabled for the active organization.
// The entitlement module supplies it so identity never reads another module's
// tables.
type ModuleLister func(ctx context.Context, orgID uuid.UUID) ([]string, error)

// SessionPlan is the plan the active organization is subscribed to. The session
// response shows it so the web app can name the plan.
type SessionPlan struct {
	Key    string `json:"key"`
	NameFA string `json:"name_fa"`
	NameEN string `json:"name_en"`
	// State is the effective subscription state: active, trial, suspended or expired.
	State string `json:"state"`
}

// PlanLister returns the organization's plan, or nil when it has no
// subscription. The entitlement module supplies it, as for ModuleLister.
type PlanLister func(ctx context.Context, orgID uuid.UUID) (*SessionPlan, error)

// BrandingInfo is the tenant branding the session response carries so the web
// app can theme the shell on the first call. It has the same shape as
// GET /branding.
type BrandingInfo struct {
	DisplayName       *string `json:"display_name"`
	Primary           *string `json:"primary"`
	Accent            *string `json:"accent"`
	PrimaryForeground *string `json:"primary_foreground"`
	LogoURL           *string `json:"logo_url"`
	IconURL           *string `json:"icon_url"`
}

// BrandingProvider returns one organization's branding. The branding module
// supplies it through route wiring, so identity never reads branding tables.
type BrandingProvider func(ctx context.Context, orgID uuid.UUID) (BrandingInfo, error)

type AuthHandler struct {
	GatewayURL    string
	Client        *http.Client
	CookieSecure  bool
	Authenticator Authenticator
	Audit         IAMAuditRecorder
	// MCPAllowance optionally verifies product-level MCP permission before
	// issuing a delegated OAuth authorization code.
	MCPAllowance func(ctx context.Context, subject string, orgID uuid.UUID) error
	// Modules lists the enabled modules for the session response. A nil
	// lister keeps older tests working and returns an empty list.
	Modules ModuleLister
	// SwitchableModules lists the entitlement-gated module keys used to filter
	// capability manifest permissions when Modules is set.
	SwitchableModules []string
	// Plan supplies the plan for the session response. A nil lister, or a nil
	// plan, answers plan: null.
	Plan PlanLister
	// Branding supplies the tenant branding for the session response. A nil
	// provider returns the platform defaults.
	Branding BrandingProvider
	// Limits bounds sign-in attempts. The zero value takes the defaults.
	Limits AuthLimits
	// DemoLogin maps each demo role to its sign-in account. When it is empty,
	// the demo routes are not registered. Set only from DEMO_FAST_LOGIN_ACCOUNTS.
	DemoLogin map[string]DemoAccount
}

// AuthLimits bounds the sign-in routes. Zero fields take the defaults.
type AuthLimits struct {
	Disabled               bool              // tests only
	Limiter                ratelimit.Limiter // nil uses an in-memory limiter per Register call
	PerIPPerMinute         int               // default 30, all three routes, counts every request
	FailuresPerIdentity    int               // default 5, login and otp/verify, counts only failed responses
	OTPRequestsPerIdentity int               // default 3, otp/request, counts every request
	IdentityWindow         time.Duration     // default 15 * time.Minute
}

// withDefaults returns the limits with every zero (or negative) field replaced
// by its default.
func (l AuthLimits) withDefaults() AuthLimits {
	if l.PerIPPerMinute <= 0 {
		l.PerIPPerMinute = 30
	}
	if l.FailuresPerIdentity <= 0 {
		l.FailuresPerIdentity = 5
	}
	if l.OTPRequestsPerIdentity <= 0 {
		l.OTPRequestsPerIdentity = 3
	}
	if l.IdentityWindow <= 0 {
		l.IdentityWindow = 15 * time.Minute
	}
	return l
}

// authIdentity returns the normalised identity (identifier, then email, then
// phone) from a JSON body, or "" when the body is not a JSON object or names
// none. The body is read, never logged, and left in place for the proxy.
func authIdentity(c fiber.Ctx) string {
	var body map[string]any
	if err := json.Unmarshal(c.Body(), &body); err != nil {
		return ""
	}
	for _, field := range []string{"identifier", "email", "phone"} {
		value, _ := body[field].(string)
		if identity := strings.ToLower(strings.TrimSpace(value)); identity != "" {
			return identity
		}
	}
	return ""
}

const authRateLimitMsg = "too many attempts; try again later"

// postGuarded registers a POST route with the non-nil guards in front of the
// handler, in the order given.
func postGuarded(app fiber.Router, path string, handler fiber.Handler, guards ...fiber.Handler) {
	handlers := make([]any, 0, len(guards))
	for _, guard := range guards {
		if guard != nil {
			handlers = append(handlers, guard)
		}
	}
	handlers = append(handlers, handler)
	app.Post(path, handlers[0], handlers[1:]...)
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    string `json:"expires_at"`
}

func (h AuthHandler) Register(app fiber.Router) {
	// The limiters are nil when Limits.Disabled, and postGuarded skips nil
	// guards, so the routes then register without them.
	var perIP, failures, otpSends fiber.Handler
	if !h.Limits.Disabled {
		limits := h.Limits.withDefaults()
		lim := limits.Limiter
		if lim == nil {
			lim = ratelimit.NewMemoryLimiter()
		}
		// An identity limiter skips a request whose body names no identity; the
		// per-IP limiter still applies to it.
		perIP = ratelimit.FiberMiddleware(ratelimit.MiddlewareConfig{
			Limiter: lim,
			KeyFunc: func(c fiber.Ctx) string { return "auth-ip:" + c.IP() },
			Limit:   limits.PerIPPerMinute,
			Window:  time.Minute,
			Message: authRateLimitMsg,
		})
		failures = ratelimit.FiberMiddleware(ratelimit.MiddlewareConfig{
			Limiter: lim,
			KeyFunc: func(c fiber.Ctx) string {
				if id := authIdentity(c); id != "" {
					return "auth-fail:" + id
				}
				return ""
			},
			Limit:                  limits.FailuresPerIdentity,
			Window:                 limits.IdentityWindow,
			Message:                authRateLimitMsg,
			SkipSuccessfulRequests: true,
		})
		otpSends = ratelimit.FiberMiddleware(ratelimit.MiddlewareConfig{
			Limiter: lim,
			KeyFunc: func(c fiber.Ctx) string {
				if id := authIdentity(c); id != "" {
					return "auth-otp:" + id
				}
				return ""
			},
			Limit:   limits.OTPRequestsPerIdentity,
			Window:  limits.IdentityWindow,
			Message: authRateLimitMsg,
		})
	}
	postGuarded(app, "/auth/otp/request", h.requestOTP, perIP, otpSends)
	postGuarded(app, "/auth/otp/verify", h.verifyOTP, perIP, failures)
	postGuarded(app, "/auth/login", h.login, perIP, failures)
	if len(h.DemoLogin) > 0 {
		// Demo only: the per-IP limiter applies, but demo sign-ins do not count
		// toward the identity failure limit.
		app.Get("/auth/demo-accounts", h.demoAccounts)
		postGuarded(app, "/auth/demo-login", h.demoLogin, perIP)
	}
	app.Post("/auth/refresh", h.refresh)
	app.Post("/auth/logout", h.logout)
	auth := h.withCapabilityDefaults()
	app.Get("/auth/session", auth.Middleware(""), h.session)
	app.Put("/auth/profile", auth.Middleware(""), h.updateProfile)
	app.Get("/me/capabilities", auth.Middleware(""), h.capabilities)
	// Organization listing and selection sit beside the auth proxies: they
	// need a verified token but no active organization, provisioning or
	// entitlement.
	app.Get("/orgs", h.Authenticator.MiddlewareVerified(), h.listOrgs)
	app.Post("/session/org", h.Authenticator.MiddlewareVerified(), h.sessionOrg)
	h.registerOAuth(app)
}

func (h AuthHandler) requestOTP(c fiber.Ctx) error {
	return h.proxy(c, "/api/v1/auth/otp/request")
}

func (h AuthHandler) verifyOTP(c fiber.Ctx) error {
	return h.proxyBound(c, "/api/v1/auth/otp/verify")
}

func (h AuthHandler) login(c fiber.Ctx) error {
	return h.proxyBound(c, "/api/v1/auth/login")
}

func (h AuthHandler) refresh(c fiber.Ctx) error {
	cookie := c.Cookies(refreshCookie)
	if cookie == "" {
		return apierr.New(fiber.StatusUnauthorized, apierr.SessionExpired, "session expired")
	}
	body, _ := json.Marshal(map[string]string{"refresh_token": cookie})
	return h.forwardTokens(c, "/api/v1/auth/token/refresh", body)
}

// logout revokes the refresh token held in the cookie, then clears the cookie.
// Revocation calls the gateway's POST /api/v1/auth/token/revoke, which is
// idempotent and answers 204; the response carries no tokens and is never set
// as a cookie or returned. Revocation is best-effort: a gateway failure is
// logged and the logout still completes. The cookie is cleared either way.
//
// Fallback: gateways without the revoke route (added in manovaspace/orbit-api-gateway#77) have none and
// answer 404 or 405. revokeRefreshToken then rotates through token/refresh,
// which also revokes the presented token. This fallback exists only for those
// older gateways and can be removed once every environment runs a gateway release that includes it.
func (h AuthHandler) logout(c fiber.Ctx) error {
	if token := c.Cookies(refreshCookie); token != "" {
		h.revokeRefreshToken(c, token)
	}
	c.Cookie(&fiber.Cookie{Name: refreshCookie, Value: "", Path: "/api/v1", HTTPOnly: true, Secure: h.CookieSecure, SameSite: "Strict", MaxAge: -1})
	return c.SendStatus(fiber.StatusNoContent)
}

// revokeRefreshToken asks the gateway to revoke the refresh token and drops the
// response body. A 404 or 405 means the gateway predates the revoke route
// (manovaspace/orbit-api-gateway#77): the token is rotated through
// token/refresh instead, and the new pair is discarded. Any other status or a
// transport error is logged and never triggers rotation, because rotation
// issues a fresh pair. Logs never include the token.
func (h AuthHandler) revokeRefreshToken(c fiber.Ctx, token string) {
	status, err := h.logoutCall(c, "/api/v1/auth/token/revoke", token)
	if err == nil && (status == fiber.StatusNotFound || status == fiber.StatusMethodNotAllowed) {
		orbit.Logger().InfoContext(c.Context(), "logout: gateway has no token/revoke; rotated instead")
		status, err = h.logoutCall(c, "/api/v1/auth/token/refresh", token)
	}
	if err != nil {
		orbit.Logger().WarnContext(c.Context(), "logout: refresh token revocation failed",
			"error.type", fmt.Sprintf("%T", err))
		return
	}
	if status < 200 || status >= 300 {
		orbit.Logger().WarnContext(c.Context(), "logout: refresh token revocation failed",
			"http.response.status_code", status)
	}
}

// logoutCall posts the refresh token to one gateway path, drains and closes the
// response body, and returns only the status code.
func (h AuthHandler) logoutCall(c fiber.Ctx, path, token string) (int, error) {
	body, _ := json.Marshal(map[string]string{"refresh_token": token})
	response, err := h.request(c, path, body)
	if err != nil {
		return 0, err
	}
	defer func() { _ = response.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1<<20))
	return response.StatusCode, nil
}

func (h AuthHandler) session(c fiber.Ctx) error {
	principal, _ := c.Locals("principal").(Principal)
	if err := h.Authenticator.Repository.Store.TouchSubject(c.Context(), principal.Subject); err != nil {
		return apierr.New(500, apierr.InternalError, "unable to record Falak account")
	}
	displayName, err := h.Authenticator.Repository.Store.DisplayName(c.Context(), principal.Subject)
	if err != nil {
		return apierr.New(500, apierr.InternalError, "unable to load Falak account")
	}
	roleStrings, permissionStrings, scopedPermissions, err := SessionScopedAccess(c.Context(), h.Authenticator.Repository.Store, principal.Subject)
	if err != nil {
		return apierr.New(500, apierr.InternalError, "unable to load Falak access")
	}
	modules := make([]string, 0)
	if h.Modules != nil {
		modules, err = h.Modules(c.Context(), principal.OrgID)
		if err != nil {
			return apierr.New(500, apierr.InternalError, "unable to load modules")
		}
	}
	var plan *SessionPlan
	if h.Plan != nil {
		plan, err = h.Plan(c.Context(), principal.OrgID)
		if err != nil {
			return apierr.New(500, apierr.InternalError, "unable to load plan")
		}
	}
	branding := BrandingInfo{}
	if h.Branding != nil {
		branding, err = h.Branding(c.Context(), principal.OrgID)
		if err != nil {
			return apierr.New(500, apierr.InternalError, "unable to load branding")
		}
	}
	payload := fiber.Map{"subject": principal.Subject, "display_name": displayName, "org_id": principal.OrgID.String(), "roles": roleStrings, "permissions": permissionStrings, "scoped_permissions": scopedPermissions, "modules": modules, "plan": plan, "branding": branding}
	if manifest, capErr := h.resolveCapabilitiesForCtx(c); capErr == nil {
		payload["capabilities"] = manifest
	}
	return c.JSON(payload)
}

// normalizeDisplayName trims the name and collapses runs of whitespace.
func normalizeDisplayName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	if name == "" || len([]rune(name)) > 120 {
		return "", apierr.New(400, apierr.InvalidDisplayName, "display_name must be 1 to 120 characters")
	}
	return name, nil
}

// updateProfile lets any signed-in account, including one still waiting for a
// Falak role, set the name shown on its profile and in shared history.
func (h AuthHandler) updateProfile(c fiber.Ctx) error {
	var request struct {
		DisplayName string `json:"display_name"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(400, apierr.DisplayNameRequired, "display_name is required")
	}
	name, err := normalizeDisplayName(request.DisplayName)
	if err != nil {
		return err
	}
	principal, _ := c.Locals("principal").(Principal)
	if err := h.Authenticator.Repository.Store.SetDisplayName(c.Context(), principal.Subject, name); err != nil {
		return apierr.New(500, apierr.InternalError, "unable to save display name")
	}
	return c.JSON(fiber.Map{"display_name": name})
}

func (h AuthHandler) proxy(c fiber.Ctx, path string) error {
	response, err := h.request(c, path, c.Body())
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	c.Set(fiber.HeaderContentType, response.Header.Get(fiber.HeaderContentType))
	return c.Status(response.StatusCode).Send(body)
}

// proxyBound forwards a sign-in request and answers with tokens already bound to
// an organization whenever the server can decide which one (see bindOrg). The
// optional org_id field belongs to Falak and is stripped before the body reaches
// Orbit Auth.
func (h AuthHandler) proxyBound(c fiber.Ctx, path string) error {
	body, requested := splitOrgID(c.Body())
	tokens, err := h.upstreamTokens(c, path, body)
	if err != nil {
		return err
	}
	return h.completeTokenResponse(c, h.bindOrg(c, tokens, requested))
}

// splitOrgID removes the optional org_id field from a sign-in body. It returns
// the body to forward and the trimmed organization id, or "" when none was sent
// or it is not a valid id (blank or longer than 128 characters). The body is
// re-marshalled only when the field was present; any other body is returned
// unchanged. Nothing is logged.
func splitOrgID(body []byte) ([]byte, string) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return body, ""
	}
	raw, present := fields["org_id"]
	if !present {
		return body, ""
	}
	delete(fields, "org_id")
	// Marshalling values that came from a valid object cannot fail.
	forward, err := json.Marshal(fields)
	if err != nil {
		return body, ""
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return forward, ""
	}
	orgID := strings.TrimSpace(value)
	if orgID == "" || len(orgID) > 128 {
		return forward, ""
	}
	return forward, orgID
}

// bindOrg returns the sign-in tokens bound to one organization when the server
// can decide which one. A token that already names the requested organization,
// or names any organization when none was requested, is returned unchanged. A
// requested organization is switched to. Otherwise the account's only
// organization is bound. Every failure keeps the original tokens, so the web
// falls back to its organization picker.
func (h AuthHandler) bindOrg(c fiber.Ctx, tokens tokenResponse, requested string) tokenResponse {
	if h.Authenticator.Verifier == nil || tokens.RefreshToken == "" {
		return tokens
	}
	claims, err := h.Authenticator.Verifier.ParseAccessToken(tokens.AccessToken)
	if err != nil {
		return tokens
	}
	current, bound := claims.OrganizationID()
	if requested != "" {
		if bound && current.String() == requested {
			return tokens
		}
		if switched, ok := h.switchTokens(c, tokens, requested); ok {
			return switched
		}
		// The account is not a member of the requested organization (a tenant
		// host it does not belong to). Fall through and bind its only
		// organization, so the web can show the wrong-host screen.
	}
	if bound {
		return tokens
	}
	orgID, ok := h.soleOrgID(c, tokens.AccessToken)
	if !ok {
		return tokens
	}
	if switched, ok := h.switchTokens(c, tokens, orgID); ok {
		return switched
	}
	return tokens
}

// switchTokens binds orgID to a fresh token pair. ok is false when the switch
// failed or answered incomplete tokens.
func (h AuthHandler) switchTokens(c fiber.Ctx, tokens tokenResponse, orgID string) (tokenResponse, bool) {
	switched, err := h.switchOrgUpstream(c, "Bearer "+tokens.AccessToken, tokens.RefreshToken, orgID)
	if err != nil || switched.AccessToken == "" || switched.RefreshToken == "" {
		return tokens, false
	}
	return switched, true
}

// upstreamTokens posts a body to one Orbit Auth path and decodes the session
// tokens it answers with. Upstream client errors keep their status and a
// generic message; server failures become 502.
func (h AuthHandler) upstreamTokens(c fiber.Ctx, path string, body []byte) (tokenResponse, error) {
	response, err := h.request(c, path, body)
	if err != nil {
		return tokenResponse{}, apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	var tokens tokenResponse
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		var upstream map[string]any
		if json.Unmarshal(responseBody, &upstream) == nil {
			message, _ := upstream["error"].(string)
			if message != "" {
				return tokenResponse{}, apierr.New(response.StatusCode, apierr.FromStatus(response.StatusCode), message)
			}
		}
		return tokenResponse{}, apierr.New(response.StatusCode, apierr.FromStatus(response.StatusCode), "authentication failed")
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&tokens); err != nil {
		return tokenResponse{}, apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "invalid Orbit Auth response")
	}
	return tokens, nil
}

func (h AuthHandler) forwardTokens(c fiber.Ctx, path string, body []byte) error {
	tokens, err := h.upstreamTokens(c, path, body)
	if err != nil {
		return err
	}
	return h.completeTokenResponse(c, tokens)
}

// completeTokenResponse validates the gateway's session tokens, rotates the
// HttpOnly refresh cookie and returns the public token shape. The refresh token
// never appears in the response body.
func (h AuthHandler) completeTokenResponse(c fiber.Ctx, tokens tokenResponse) error {
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth returned incomplete session tokens")
	}
	setRefreshCookie(c, tokens.RefreshToken, h.CookieSecure)
	return c.JSON(fiber.Map{"access_token": tokens.AccessToken, "expires_at": tokens.ExpiresAt})
}

// setRefreshCookie sets the HttpOnly refresh cookie that every sign-in path
// shares: scoped to the API, strict same-site, valid for 30 days.
func setRefreshCookie(c fiber.Ctx, refreshToken string, secure bool) {
	c.Cookie(&fiber.Cookie{Name: refreshCookie, Value: refreshToken, Path: "/api/v1", HTTPOnly: true, Secure: secure, SameSite: "Strict", Expires: time.Now().Add(30 * 24 * time.Hour)})
}

func (h AuthHandler) request(c fiber.Ctx, path string, body []byte) (*http.Response, error) {
	return h.requestWith(c, http.MethodPost, path, body, false)
}

// requestWith sends one gateway request. Callers that proxy an authenticated
// endpoint set forwardAuthorization so Orbit Auth sees the same raw bearer
// token the Falak API already verified.
func (h AuthHandler) requestWith(c fiber.Ctx, method, path string, body []byte, forwardAuthorization bool) (*http.Response, error) {
	return gatewayRequest(c, h.Client, h.GatewayURL, method, path, body, forwardAuthorization)
}

// gatewayRequest is the one place the Falak API calls Orbit Auth. Every
// gateway call, including the member administration proxies, sends the same
// client IP, trace and request headers.
func gatewayRequest(c fiber.Ctx, client *http.Client, gatewayURL, method, path string, body []byte, forwardAuthorization bool) (*http.Response, error) {
	authorization := ""
	if forwardAuthorization {
		authorization = c.Get(fiber.HeaderAuthorization)
	}
	return gatewayRequestAuthorized(c, client, gatewayURL, method, path, body, authorization)
}

// gatewayRequestAuthorized is gatewayRequest for a call made under an explicit
// Authorization header value, such as the access token a sign-in has just
// received. An empty value sends no Authorization header.
func gatewayRequestAuthorized(c fiber.Ctx, client *http.Client, gatewayURL, method, path string, body []byte, authorization string) (*http.Response, error) {
	return gateway.Request(c, client, gatewayURL, method, path, body, authorization)
}

type RoleAssignment struct {
	Subject     string           `json:"subject"`
	DisplayName string           `json:"display_name,omitempty"`
	Roles       []string         `json:"roles"`
	Scope       *AssignmentScope `json:"scope,omitempty"`
	FirstSeen   time.Time        `json:"first_seen_at"`
	LastSeen    time.Time        `json:"last_seen_at"`
}

// AssignmentScope limits an assignment to one resource. The zero value is the
// whole organization.
type AssignmentScope struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// assignmentScope normalizes the optional scope on a role assignment. An absent
// scope keeps the assignment organization-wide.
func assignmentScope(scope *AssignmentScope) (string, string, error) {
	if scope == nil {
		return "", "", nil
	}
	scopeType := strings.TrimSpace(scope.Type)
	scopeID := strings.TrimSpace(scope.ID)
	if scopeType == "" && scopeID == "" {
		return "", "", nil
	}
	if scopeType != "location" && scopeType != "site" {
		return "", "", &middleware.Failure{Status: 400, Code: apierr.InvalidScope, Message: "scope.type must be site or location"}
	}
	if scopeID == "" || len(scopeID) > 128 {
		return "", "", &middleware.Failure{Status: 400, Code: apierr.InvalidScope, Message: "scope.id is required and must be at most 128 characters"}
	}
	return scopeType, scopeID, nil
}
