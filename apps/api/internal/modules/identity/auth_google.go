package identity

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/ratelimit"
)

// Google sign-in hand-off. Google accepts only exact redirect URIs, so every
// tenant's Google round trip returns to one fixed auth host. The callback there
// looks up the stored hand-off, then sends the browser to the tenant host, where
// the finish step completes the sign-in and sets the ordinary host-only refresh
// cookie. No central session exists: the auth host sets no cookie.
//
// The gateway owns the Google protocol (the PKCE verifier, the code exchange and
// the account rules). This file only stores the hand-off, checks it, and relays
// the gateway's answers. Authorization codes, states, invitation tokens and
// tokens never reach a URL other than the browser's own redirect and are never
// logged.

const (
	ssoCookie         = "falak_sso"
	ssoCookiePath     = "/api/v1/auth/google"
	ssoMaxAgeSeconds  = 600
	ssoHandoffTTL     = 10 * time.Minute
	ssoMaxCodeLen     = 2048
	ssoMaxStateLen    = 128
	ssoMaxReturnTo    = 1024
	ssoMaxSlugLen     = 64
	ssoGoogleHost     = "accounts.google.com"
	ssoFinishPath     = "/api/v1/auth/google/finish"
	ssoUpstreamMaxRaw = 1 << 20
	ssoLoginPath      = "/login"
	ssoInvitePath     = "/invite"
	ssoDefaultReturn  = "/"
)

// ErrSSOTenantNotFound is returned by a TenantLookup for an unknown slug.
var ErrSSOTenantNotFound = errors.New("tenant not found")

// SSOTenant is the organization a tenant slug resolves to.
type SSOTenant struct {
	OrgID   uuid.UUID
	Retired bool
}

// TenantLookup resolves a tenant slug the way the public tenant routes do. The
// tenant entry module supplies it through route wiring, so identity imports
// nothing from it.
type TenantLookup func(ctx context.Context, slug string) (SSOTenant, error)

// GoogleSSO serves the Google sign-in routes, the public sign-in options and the
// sign-in methods of the signed-in account. Google-specific routes answer 404
// not_found while RedirectURI or TenantURLTemplate is empty.
type GoogleSSO struct {
	GatewayURL   string
	Client       *http.Client
	CookieSecure bool
	// Authenticator guards the signed-in routes; the sign-in methods routes run no
	// organization gate.
	Authenticator Authenticator
	// States stores the hand-off states.
	States SSOStore
	// Access grants the invitation roles on a Google invitation sign-in.
	Access AccessStore
	// Provisioner provisions the accepted organization before its roles are granted.
	Provisioner OrgProvisioner
	// Parties links accepted invitations to named parties or creates a staff party.
	Parties PartyLinker
	// Tenants resolves the slug a sign-in starts from.
	Tenants TenantLookup
	// RedirectURI is GOOGLE_REDIRECT_URI. Empty turns Google off.
	RedirectURI string
	// TenantURLTemplate is TENANT_URL_TEMPLATE. Google is on only when it is set too.
	TenantURLTemplate string
	// Limits bounds the start route per IP and the password route per subject.
	// The zero value takes the defaults; Disabled removes the limiters (tests).
	Limits AuthLimits
	// Logger records failures without tokens, codes or states. nil uses slog.Default.
	Logger *slog.Logger
}

// enabled reports whether Google sign-in is configured.
func (h GoogleSSO) enabled() bool {
	return h.RedirectURI != "" && h.TenantURLTemplate != ""
}

// Register mounts the Google and sign-in method routes on the versioned group.
func (h GoogleSSO) Register(v1 fiber.Router) {
	var perIP, passwordFailures fiber.Handler
	if !h.Limits.Disabled {
		limits := h.Limits.withDefaults()
		lim := limits.Limiter
		if lim == nil {
			lim = ratelimit.NewMemoryLimiter()
		}
		perIP = ratelimit.FiberMiddleware(ratelimit.MiddlewareConfig{
			Limiter: lim,
			KeyFunc: func(c fiber.Ctx) string { return "sso-ip:" + c.IP() },
			Limit:   limits.PerIPPerMinute,
			Window:  time.Minute,
			Message: authRateLimitMsg,
		})
		passwordFailures = ratelimit.FiberMiddleware(ratelimit.MiddlewareConfig{
			Limiter: lim,
			KeyFunc: func(c fiber.Ctx) string {
				if sub := Subject(c); sub != "" {
					return "password-fail:" + sub
				}
				return ""
			},
			Limit:                  limits.FailuresPerIdentity,
			Window:                 limits.IdentityWindow,
			Message:                authRateLimitMsg,
			SkipSuccessfulRequests: true,
		})
	}
	verified := h.Authenticator.MiddlewareVerified()
	v1.Get("/public/auth-options", h.authOptions)
	postGuarded(v1, "/auth/google/start", h.gated(h.start), perIP)
	v1.Get("/sso/google/callback", h.gated(h.callback))
	v1.Get("/auth/google/finish", h.gated(h.finish))
	v1.Post("/auth/google/link/start", verified, h.gated(h.linkStart))
	v1.Post("/auth/google/link/complete", verified, h.gated(h.linkComplete))
	v1.Delete("/auth/google", verified, h.gated(h.unlink))
	v1.Get("/auth/sign-in-methods", verified, h.signInMethods)
	postGuardedPut(v1, "/auth/password", h.changePassword, verified, passwordFailures)
	v1.Post("/auth/sessions/revoke", verified, h.revokeSessions)
}

// gated answers 404 not_found while Google sign-in is off, and 503 when the
// hand-off store is not wired.
func (h GoogleSSO) gated(handler fiber.Handler) fiber.Handler {
	return func(c fiber.Ctx) error {
		if !h.enabled() {
			return apierr.New(fiber.StatusNotFound, apierr.NotFound, "not found")
		}
		if h.States == nil {
			return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "Google sign-in is unavailable")
		}
		return handler(c)
	}
}

// postGuardedPut registers a PUT route with the non-nil guards in front of the
// handler, in the order given. The verified guard comes first in the list.
func postGuardedPut(app fiber.Router, path string, handler fiber.Handler, guards ...fiber.Handler) {
	handlers := make([]any, 0, len(guards))
	for _, guard := range guards {
		if guard != nil {
			handlers = append(handlers, guard)
		}
	}
	handlers = append(handlers, handler)
	app.Put(path, handlers[0], handlers[1:]...)
}

// authOptions tells the sign-in page which methods are on.
func (h GoogleSSO) authOptions(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "max-age=300")
	return c.JSON(fiber.Map{"google": h.enabled()})
}

// start opens a Google sign-in for one tenant. It stores the hand-off and sets
// the state cookie, then answers the Google authorization URL.
func (h GoogleSSO) start(c fiber.Ctx) error {
	var request struct {
		Slug        string `json:"slug"`
		ReturnTo    string `json:"return_to"`
		InviteToken string `json:"invite_token"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "request body is invalid")
	}
	slug, err := h.activeTenantSlug(c, request.Slug)
	if err != nil {
		return err
	}
	returnTo, ok := validReturnTo(request.ReturnTo)
	if !ok {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "return_to is invalid")
	}
	token := strings.TrimSpace(request.InviteToken)
	purpose := ssoPurposeSignIn
	body := map[string]string{"redirect_uri": h.RedirectURI, "return_to": returnTo}
	if token != "" {
		if err := h.beforeInviteAccept(c, token); err != nil {
			return err
		}
		purpose = ssoPurposeInvite
		body["invite_token"] = token
	}
	authorizationURL, state, err := h.gatewayAuthorization(c, "/api/v1/auth/google/start", body, false, token != "")
	if err != nil {
		return err
	}
	if err := h.remember(c, state, slug, purpose, returnTo, nil); err != nil {
		return err
	}
	setSSOCookie(c, h.CookieSecure, state)
	noStoreNoReferrer(c)
	return c.JSON(fiber.Map{"authorization_url": authorizationURL})
}

// beforeInviteAccept is the seat check of a Google invitation, run when the
// sign-in starts. The subject is not known yet, so a signed-in holder of a role is
// checked like anyone else. The check holds the seat lock only while it counts:
// the sign-in continues after it. A Google invitation whose seat is taken
// between this check and the finish is refused by the role grant
// (GrantInviteRoles): the person still signs in, with membership and no Falak
// role, and the refusal is logged at WARN with the identifiers only. A refused
// start answers 403 workspace_full and creates no hand-off. A preview refusal
// passes, so the gateway answers the invitation error itself.
func (h GoogleSSO) beforeInviteAccept(c fiber.Ctx, token string) error {
	org, checked, err := inviteSeatOrg(c, h.Client, h.GatewayURL, h.Tenants, token)
	if err != nil {
		return ssoUnavailable()
	}
	if !checked {
		return nil
	}
	if h.Access == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "invitation seats are not configured")
	}
	err = h.Access.WithSeatLock(c.Context(), org, func(ctx context.Context) error {
		return h.Access.AdmitSeat(ctx, org, 0)
	})
	if err != nil {
		return seatFailure(err)
	}
	return nil
}

// callback receives Google's redirect on the auth host. It does not read the
// Host header: the stored hand-off names the tenant, and the browser is sent to
// that tenant's finish route with only the code and state (or the cancellation).
func (h GoogleSSO) callback(c fiber.Ctx) error {
	noStoreNoReferrer(c)
	code := c.Query("code")
	state := c.Query("state")
	errorParam := c.Query("error")
	if state == "" || len(state) > ssoMaxStateLen || len(code) > ssoMaxCodeLen || (code == "" && errorParam == "") {
		return expiredSignInPage(c)
	}
	stored, ok, err := h.States.Get(c.Context(), ssoHash(state))
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load the sign-in attempt")
	}
	if !ok {
		return expiredSignInPage(c)
	}
	values := url.Values{}
	values.Set("state", state)
	if errorParam != "" {
		values.Set("error", "cancelled")
	} else {
		values.Set("code", code)
	}
	return seeOther(c, h.tenantURL(stored.Slug)+ssoFinishPath+"?"+values.Encode())
}

// finish runs on the tenant host. It checks the state cookie, consumes the
// hand-off, and either completes the sign-in at the gateway or hands the code
// to the signed-in link page.
func (h GoogleSSO) finish(c fiber.Ctx) error {
	noStoreNoReferrer(c)
	ctx := c.Context()
	state := c.Query("state")
	code := c.Query("code")
	errorParam := c.Query("error")
	cookie := c.Cookies(ssoCookie)
	if state == "" || len(state) > ssoMaxStateLen || cookie == "" || subtle.ConstantTimeCompare([]byte(cookie), []byte(state)) != 1 {
		clearSSOCookie(c, h.CookieSecure)
		return seeOther(c, ssoLoginPath+"?error=state_expired")
	}
	hash := ssoHash(state)
	stored, ok, err := h.States.Get(ctx, hash)
	if err != nil {
		clearSSOCookie(c, h.CookieSecure)
		return seeOther(c, ssoLoginPath+"?error=google_failed")
	}
	if !ok {
		clearSSOCookie(c, h.CookieSecure)
		return seeOther(c, ssoLoginPath+"?error=state_expired")
	}
	if stored.Purpose != ssoPurposeLink {
		// The hand-off is single use. A link hand-off stays until link/complete.
		if err := h.States.Delete(ctx, hash); err != nil {
			clearSSOCookie(c, h.CookieSecure)
			return seeOther(c, ssoLoginPath+"?error=google_failed")
		}
	}
	if errorParam != "" {
		clearSSOCookie(c, h.CookieSecure)
		if stored.Purpose == ssoPurposeLink {
			_ = h.States.Delete(ctx, hash)
			return seeOther(c, withQuery(validOrDefault(stored.ReturnTo), "google", "cancelled"))
		}
		return seeOther(c, h.signInErrorPath(stored.Purpose, "google_cancelled"))
	}
	if code == "" || len(code) > ssoMaxCodeLen {
		clearSSOCookie(c, h.CookieSecure)
		return seeOther(c, h.signInErrorPath(stored.Purpose, "google_failed"))
	}
	if stored.Purpose == ssoPurposeLink {
		// The signed-in link page completes the link with the code and state.
		setSSOCookie(c, h.CookieSecure, state)
		return seeOther(c, validOrDefault(stored.ReturnTo)+"#"+url.Values{"google_code": {code}, "google_state": {state}}.Encode())
	}
	clearSSOCookie(c, h.CookieSecure)
	return h.completeSignIn(c, stored, state, code)
}

// completeSignIn exchanges the code at the gateway, grants the invitation roles
// when the answer names an invitation, binds the tenant's organization and sets
// the refresh cookie. The access token stays inside the API.
func (h GoogleSSO) completeSignIn(c fiber.Ctx, stored SSOState, state, code string) error {
	var answer struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresAt    string `json:"expires_at"`
		OrgID        string `json:"org_id"`
		InviteID     string `json:"invite_id"`
		Role         string `json:"role"`
		ReturnTo     string `json:"return_to"`
	}
	status, upstream, err := h.call(c, http.MethodPost, "/api/v1/auth/google/complete", map[string]string{"state": state, "code": code}, &answer, false)
	if err != nil {
		return h.signInErrorRedirect(c, stored.Purpose, "google_failed")
	}
	if status < 200 || status > 299 {
		return h.signInErrorRedirect(c, stored.Purpose, ssoCompleteFailure(status, upstream, stored.Purpose))
	}
	if answer.AccessToken == "" || answer.RefreshToken == "" || h.Authenticator.Verifier == nil {
		return h.signInErrorRedirect(c, stored.Purpose, "google_failed")
	}
	claims, err := h.Authenticator.Verifier.ParseAccessToken(answer.AccessToken)
	if err != nil || claims == nil {
		return h.signInErrorRedirect(c, stored.Purpose, "google_failed")
	}
	tenant, err := h.tenantFor(c.Context(), stored.Slug)
	if err != nil {
		return h.signInErrorRedirect(c, stored.Purpose, "google_failed")
	}
	if strings.TrimSpace(answer.InviteID) != "" {
		InvitesHandler{Store: h.Access, Provisioner: h.Provisioner, Parties: h.Parties, Logger: h.Logger}.grantAccepted(c.Context(), acceptedInvite{
			orgID: answer.OrgID, inviteID: answer.InviteID, tier: answer.Role, subject: claims.Subject,
		})
	}
	auth := AuthHandler{GatewayURL: h.GatewayURL, Client: h.Client, CookieSecure: h.CookieSecure, Authenticator: h.Authenticator}
	tokens := auth.bindOrg(c, tokenResponse{AccessToken: answer.AccessToken, RefreshToken: answer.RefreshToken, ExpiresAt: answer.ExpiresAt}, tenant.OrgID.String())
	if tokens.RefreshToken == "" {
		return h.signInErrorRedirect(c, stored.Purpose, "google_failed")
	}
	setRefreshCookie(c, tokens.RefreshToken, h.CookieSecure)
	return seeOther(c, validOrDefault(answer.ReturnTo))
}

// linkStart begins linking Google to the signed-in account. The answer is the
// Google authorization URL; the hand-off is a link purpose.
func (h GoogleSSO) linkStart(c fiber.Ctx) error {
	var request struct {
		Slug     string `json:"slug"`
		ReturnTo string `json:"return_to"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "request body is invalid")
	}
	slug, err := h.activeTenantSlug(c, request.Slug)
	if err != nil {
		return err
	}
	returnTo, ok := validReturnTo(request.ReturnTo)
	if !ok {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "return_to is invalid")
	}
	authorizationURL, state, err := h.gatewayAuthorization(c, "/api/v1/session/google/link/start",
		map[string]string{"redirect_uri": h.RedirectURI, "return_to": returnTo}, true, false)
	if err != nil {
		return err
	}
	if err := h.remember(c, state, slug, ssoPurposeLink, returnTo, nil); err != nil {
		return err
	}
	setSSOCookie(c, h.CookieSecure, state)
	noStoreNoReferrer(c)
	return c.JSON(fiber.Map{"authorization_url": authorizationURL})
}

// linkComplete finishes a link. The state cookie and the link hand-off must
// both match; the hand-off is deleted before the gateway call.
func (h GoogleSSO) linkComplete(c fiber.Ctx) error {
	noStoreNoReferrer(c)
	var request struct {
		Code  string `json:"code"`
		State string `json:"state"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "request body is invalid")
	}
	cookie := c.Cookies(ssoCookie)
	clearSSOCookie(c, h.CookieSecure)
	if request.State == "" || len(request.State) > ssoMaxStateLen || request.Code == "" || len(request.Code) > ssoMaxCodeLen ||
		cookie == "" || subtle.ConstantTimeCompare([]byte(cookie), []byte(request.State)) != 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.StateExpired, "the Google sign-in attempt has expired")
	}
	hash := ssoHash(request.State)
	stored, ok, err := h.States.Get(c.Context(), hash)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load the sign-in attempt")
	}
	if !ok || stored.Purpose != ssoPurposeLink {
		return apierr.New(fiber.StatusBadRequest, apierr.StateExpired, "the Google sign-in attempt has expired")
	}
	if err := h.States.Delete(c.Context(), hash); err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to close the sign-in attempt")
	}
	var answer struct {
		Email string `json:"email"`
	}
	status, upstream, err := h.call(c, http.MethodPost, "/api/v1/session/google/link/complete",
		map[string]string{"state": request.State, "code": request.Code}, &answer, true)
	if err != nil {
		return ssoUnavailable()
	}
	if status < 200 || status > 299 {
		return linkFailure(status, upstream)
	}
	return c.JSON(fiber.Map{"email": answer.Email})
}

// unlink removes the Google sign-in method from the signed-in account.
func (h GoogleSSO) unlink(c fiber.Ctx) error {
	status, _, err := h.call(c, http.MethodDelete, "/api/v1/session/google", nil, nil, true)
	if err != nil {
		return ssoUnavailable()
	}
	noStoreNoReferrer(c)
	switch {
	case status >= 200 && status < 300:
		return c.SendStatus(fiber.StatusNoContent)
	case status == fiber.StatusConflict:
		return apierr.New(fiber.StatusConflict, apierr.LastSignInMethod, "add a password or another sign-in method before removing Google")
	case status == fiber.StatusNotFound:
		return apierr.New(fiber.StatusNotFound, apierr.NotFound, "Google is not linked to this account")
	default:
		return gatewayRejection(status)
	}
}

// activeTenantSlug normalises the slug and checks it names an existing,
// non-retired tenant. Otherwise it answers 404 tenant_not_found.
func (h GoogleSSO) activeTenantSlug(c fiber.Ctx, raw string) (string, error) {
	slug := strings.ToLower(strings.TrimSpace(raw))
	if slug == "" || len(slug) > ssoMaxSlugLen {
		return "", apierr.New(fiber.StatusNotFound, apierr.TenantNotFound, "tenant not found")
	}
	tenant, err := h.tenantFor(c.Context(), slug)
	if err != nil {
		return "", err
	}
	if tenant.Retired {
		return "", apierr.New(fiber.StatusNotFound, apierr.TenantNotFound, "tenant not found")
	}
	return slug, nil
}

// tenantFor resolves a slug through the tenant lookup. An unknown slug is a 404;
// a missing lookup or a lookup failure is a 503 with no detail.
func (h GoogleSSO) tenantFor(ctx context.Context, slug string) (SSOTenant, error) {
	if h.Tenants == nil {
		return SSOTenant{}, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "tenant lookup is unavailable")
	}
	tenant, err := h.Tenants(ctx, slug)
	switch {
	case errors.Is(err, ErrSSOTenantNotFound):
		return SSOTenant{}, apierr.New(fiber.StatusNotFound, apierr.TenantNotFound, "tenant not found")
	case err != nil:
		return SSOTenant{}, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "tenant lookup is unavailable")
	}
	return tenant, nil
}

// remember stores one hand-off. The expired rows are deleted by the store.
func (h GoogleSSO) remember(c fiber.Ctx, state, slug, purpose, returnTo string, orgID *uuid.UUID) error {
	err := h.States.Put(c.Context(), SSOState{
		StateHash: ssoHash(state), Slug: slug, Purpose: purpose, ReturnTo: returnTo,
		OrgID: orgID, ExpiresAt: time.Now().Add(ssoHandoffTTL),
	})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to start the Google sign-in")
	}
	return nil
}

// gatewayAuthorization calls one gateway start route. The answer must name a
// Google authorization URL and a state; anything else is a 502. invite selects
// the invitation mapping of a refusal.
func (h GoogleSSO) gatewayAuthorization(c fiber.Ctx, path string, body map[string]string, forward, invite bool) (string, string, error) {
	var answer struct {
		AuthorizationURL string `json:"authorization_url"`
		State            string `json:"state"`
	}
	status, upstream, err := h.call(c, http.MethodPost, path, body, &answer, forward)
	if err != nil {
		return "", "", ssoUnavailable()
	}
	if status < 200 || status > 299 {
		if invite {
			return "", "", inviteStartFailure(status, upstream)
		}
		return "", "", startFailure(status, upstream, path)
	}
	if !googleAuthorizationURL(answer.AuthorizationURL) || answer.State == "" || len(answer.State) > ssoMaxStateLen {
		return "", "", ssoUnavailable()
	}
	return answer.AuthorizationURL, answer.State, nil
}

// call sends one gateway request and decodes a 2xx body into out. A non-2xx
// answer returns its status and upstream code; err is set only when the call or
// the decoding failed.
func (h GoogleSSO) call(c fiber.Ctx, method, path string, payload any, out any, forward bool) (int, string, error) {
	var body []byte
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return 0, "", err
		}
		body = encoded
	}
	response, err := gatewayRequest(c, h.Client, h.GatewayURL, method, path, body, forward)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(response.Body, ssoUpstreamMaxRaw))
	if err != nil {
		return 0, "", err
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		var upstream struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal(raw, &upstream)
		return response.StatusCode, strings.TrimSpace(upstream.Code), nil
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return 0, "", err
		}
	}
	return response.StatusCode, "", nil
}

func (h GoogleSSO) tenantURL(slug string) string {
	return strings.ReplaceAll(h.TenantURLTemplate, "{slug}", slug)
}

func (h GoogleSSO) logger() *slog.Logger {
	if h.Logger != nil {
		return h.Logger
	}
	return slog.Default()
}

// signInErrorPath is the page a failed sign-in returns to: the invitation page
// for an invitation, the sign-in page otherwise. return_to is never used here.
func (h GoogleSSO) signInErrorPath(purpose, code string) string {
	if purpose == ssoPurposeInvite {
		return ssoInvitePath + "?error=" + code
	}
	return ssoLoginPath + "?error=" + code
}

func (h GoogleSSO) signInErrorRedirect(c fiber.Ctx, purpose, code string) error {
	h.logger().InfoContext(c.Context(), "google sign-in did not complete", "error.code", code)
	return seeOther(c, h.signInErrorPath(purpose, code))
}

// ssoHash is the SHA-256 hex of a gateway state. Only the hash is stored.
func ssoHash(state string) string {
	sum := sha256.Sum256([]byte(state))
	return hex.EncodeToString(sum[:])
}

// validReturnTo checks a return path. An empty value is the default "/". A value
// must be a single-slash local path: no scheme, no host, no backslash and no
// control characters, at most 1024 bytes.
func validReturnTo(raw string) (string, bool) {
	if raw == "" {
		return ssoDefaultReturn, true
	}
	if len(raw) > ssoMaxReturnTo || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.Contains(raw, `\`) {
		return "", false
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return "", false
		}
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" || parsed.User != nil {
		return "", false
	}
	return raw, true
}

// validOrDefault returns a stored return path, or "/" when it is not valid.
func validOrDefault(raw string) string {
	if value, ok := validReturnTo(raw); ok {
		return value
	}
	return ssoDefaultReturn
}

// googleAuthorizationURL reports whether raw is an https URL on accounts.google.com.
func googleAuthorizationURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Hostname() == ssoGoogleHost && parsed.Port() == "" && parsed.User == nil
}

// withQuery adds one query parameter to a local path.
func withQuery(path, key, value string) string {
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	return path + separator + url.QueryEscape(key) + "=" + url.QueryEscape(value)
}

// ssoCompleteFailure maps a gateway refusal of the sign-in completion onto the
// code the sign-in page shows. An unknown refusal is google_failed.
func ssoCompleteFailure(status int, upstream, purpose string) string {
	switch upstream {
	case "google_not_allowed", "google_email_mismatch", "invite_invalid", "state_expired", "sign_up_disabled":
		return upstream
	}
	switch {
	case status == fiber.StatusForbidden:
		return "google_not_allowed"
	case status == fiber.StatusConflict:
		return "google_email_mismatch"
	case status == fiber.StatusNotFound:
		return "invite_invalid"
	case status == fiber.StatusBadRequest && purpose == ssoPurposeInvite:
		return "invite_invalid"
	case status == fiber.StatusBadRequest:
		return "state_expired"
	}
	return "google_failed"
}

// startFailure maps a gateway refusal of a start route. A 5xx, or a 4xx on a
// route whose request the API built itself, is a 502.
func startFailure(status int, upstream, path string) error {
	if status >= 500 || status < 400 {
		return ssoUnavailable()
	}
	if path == "/api/v1/session/google/link/start" && upstream == "google_already_linked" {
		return apierr.New(fiber.StatusConflict, apierr.GoogleAlreadyLinked, "this account already has a linked Google account")
	}
	return ssoUnavailable()
}

// inviteStartFailure maps a refused invitation start. A precondition failure
// (the invitation needs a password, not a phone sign-up) is 409
// invite_needs_password; a 5xx is a 502; any other refusal is 400 invite_invalid.
func inviteStartFailure(status int, upstream string) error {
	switch {
	case upstream == "failed_precondition" || status == fiber.StatusPreconditionFailed:
		return apierr.New(fiber.StatusConflict, apierr.InviteNeedsPassword, "this invitation needs a password sign-in")
	case status >= 500 || status < 400:
		return ssoUnavailable()
	}
	return apierr.New(fiber.StatusBadRequest, apierr.InviteInvalid, "the invitation is not valid")
}

// linkFailure maps a refused link completion.
func linkFailure(status int, upstream string) error {
	switch upstream {
	case "google_identity_taken":
		return apierr.New(fiber.StatusConflict, apierr.GoogleIdentityTaken, "this Google account is linked to another Falak account")
	case "google_already_linked":
		return apierr.New(fiber.StatusConflict, apierr.GoogleAlreadyLinked, "this account already has a linked Google account")
	case "state_expired":
		return apierr.New(fiber.StatusBadRequest, apierr.StateExpired, "the Google sign-in attempt has expired")
	}
	switch status {
	case fiber.StatusConflict:
		return apierr.New(fiber.StatusConflict, apierr.GoogleIdentityTaken, "this Google account is linked to another Falak account")
	case fiber.StatusBadRequest:
		return apierr.New(fiber.StatusBadRequest, apierr.StateExpired, "the Google sign-in attempt has expired")
	}
	return ssoUnavailable()
}

// gatewayRejection passes a gateway 4xx through with a fixed message and the
// generic code for its status; anything else is a 502.
func gatewayRejection(status int) error {
	if status < 400 || status >= 500 {
		return ssoUnavailable()
	}
	return apierr.New(status, apierr.FromStatus(status), "request rejected")
}

func ssoUnavailable() error {
	return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
}

// noStoreNoReferrer marks a sign-in answer as uncacheable and keeps the URL of
// the page out of Referer headers.
func noStoreNoReferrer(c fiber.Ctx) {
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set(fiber.HeaderReferrerPolicy, "no-referrer")
}

func seeOther(c fiber.Ctx, location string) error {
	noStoreNoReferrer(c)
	c.Set(fiber.HeaderLocation, location)
	return c.SendStatus(fiber.StatusSeeOther)
}

// expiredSignInPage answers an unknown or expired callback. It is a small page
// with no script and no external resource.
func expiredSignInPage(c fiber.Ctx) error {
	noStoreNoReferrer(c)
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	c.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	return c.Status(fiber.StatusBadRequest).SendString(`<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="referrer" content="no-referrer"><title>Falak</title></head>
<body>
<p lang="fa" dir="rtl">این تلاش برای ورود منقضی شده است. به فضای کاری خود برگردید و دوباره امتحان کنید.</p>
<p lang="en">This sign-in attempt has expired. Go back to your workspace and try again.</p>
</body>
</html>
`)
}

// setSSOCookie sets the state cookie: HttpOnly, host-only, scoped to the Google
// routes and valid for the hand-off lifetime.
func setSSOCookie(c fiber.Ctx, secure bool, state string) {
	c.Cookie(&fiber.Cookie{Name: ssoCookie, Value: state, Path: ssoCookiePath, HTTPOnly: true, Secure: secure, SameSite: "Lax", MaxAge: ssoMaxAgeSeconds})
}

// clearSSOCookie removes the state cookie.
func clearSSOCookie(c fiber.Ctx, secure bool) {
	c.Cookie(&fiber.Cookie{Name: ssoCookie, Value: "", Path: ssoCookiePath, HTTPOnly: true, Secure: secure, SameSite: "Lax", MaxAge: -1})
}
