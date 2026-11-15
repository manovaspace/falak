package identity

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// listOrgs proxies Orbit Auth's organization list with the caller's raw bearer
// token. The Falak API has already verified that token; the gateway owns the
// membership filter. The response body is forwarded unchanged.
func (h AuthHandler) listOrgs(c fiber.Ctx) error {
	response, err := h.requestWith(c, http.MethodGet, "/api/v1/orgs", nil, true)
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return gatewayStatusError(response.StatusCode, "organization list not found")
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "invalid Orbit Auth response")
	}
	if contentType := response.Header.Get(fiber.HeaderContentType); contentType != "" {
		c.Set(fiber.HeaderContentType, contentType)
	}
	return c.Status(response.StatusCode).Send(body)
}

// sessionOrg exchanges the HttpOnly refresh cookie and the requested
// organization for a new session. The refresh token comes only from the cookie;
// a refresh_token in the request body is ignored. Orbit Auth rotates the
// refresh token and the rotated value is written back with the same attributes
// as the refresh handler.
func (h AuthHandler) sessionOrg(c fiber.Ctx) error {
	refresh := c.Cookies(refreshCookie)
	if refresh == "" {
		return apierr.New(fiber.StatusUnauthorized, apierr.SessionExpired, "session expired")
	}
	var request struct {
		OrgID string `json:"org_id"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.OrgIDRequired, "org_id is required")
	}
	orgID := strings.TrimSpace(request.OrgID)
	if orgID == "" || len(orgID) > 128 {
		return apierr.New(fiber.StatusBadRequest, apierr.OrgIDRequired, "org_id is required and must be at most 128 characters")
	}
	tokens, err := h.switchOrgUpstream(c, c.Get(fiber.HeaderAuthorization), refresh, orgID)
	if err != nil {
		return err
	}
	return h.completeTokenResponse(c, tokens)
}

// switchOrgUpstream asks Orbit Auth to bind orgID to a session and rotate its
// refresh token. authorization is the full Authorization header value the switch
// runs under. Upstream failures come back already mapped to client errors (see
// gatewayStatusError); the caller decides whether a failure is fatal.
func (h AuthHandler) switchOrgUpstream(c fiber.Ctx, authorization, refreshToken, orgID string) (tokenResponse, error) {
	body, err := json.Marshal(map[string]string{"org_id": orgID, "refresh_token": refreshToken})
	if err != nil {
		return tokenResponse{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to prepare organization switch")
	}
	response, err := gatewayRequestAuthorized(c, h.Client, h.GatewayURL, http.MethodPost, "/api/v1/session/org", body, authorization)
	if err != nil {
		return tokenResponse{}, apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return tokenResponse{}, gatewayStatusError(response.StatusCode, "organization not found")
	}
	var tokens tokenResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&tokens); err != nil {
		return tokenResponse{}, apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "invalid Orbit Auth response")
	}
	return tokens, nil
}

// soleOrgID lists the caller's organizations under the given access token and
// returns the id of the only one. Any other count, and any failed listing,
// reports false.
func (h AuthHandler) soleOrgID(c fiber.Ctx, accessToken string) (string, bool) {
	response, err := gatewayRequestAuthorized(c, h.Client, h.GatewayURL, http.MethodGet, "/api/v1/orgs", nil, "Bearer "+accessToken)
	if err != nil {
		return "", false
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", false
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return "", false
	}
	ids := orgIDs(body)
	if len(ids) != 1 {
		return "", false
	}
	return ids[0], true
}

// orgIDs reads the organization ids from a GET /api/v1/orgs body in the shapes
// the web reads (parseOrgDirectory in apps/web/src/lib/orgs.ts): a bare array, or
// an object holding the list under orgs, organizations, items or data. An entry
// is named by id, org_id or organization_id. Entries without an id are skipped
// and a repeated id counts once. An unknown shape yields no ids.
func orgIDs(body []byte) []string {
	var decoded any
	if err := json.Unmarshal(body, &decoded); err != nil {
		return nil
	}
	entries, isList := decoded.([]any)
	if !isList {
		object, isObject := decoded.(map[string]any)
		if !isObject {
			return nil
		}
		for _, key := range []string{"orgs", "organizations", "items", "data"} {
			if candidate, ok := object[key].([]any); ok {
				entries = candidate
				break
			}
		}
	}
	seen := make(map[string]bool, len(entries))
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		id := orgEntryID(entry)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids
}

// orgEntryID returns the first non-blank id, org_id or organization_id of one
// directory entry, or "" when the entry names none.
func orgEntryID(entry any) string {
	source, ok := entry.(map[string]any)
	if !ok {
		return ""
	}
	for _, key := range []string{"id", "org_id", "organization_id"} {
		if value, ok := source[key].(string); ok {
			if id := strings.TrimSpace(value); id != "" {
				return id
			}
		}
	}
	return ""
}

// gatewayStatusError maps an upstream status onto a client status without
// forwarding the gateway's error text. Client errors keep their status; every
// server failure becomes 502 so the gateway's internals never leak.
func gatewayStatusError(status int, notFound string) error {
	if status < 400 || status >= 500 {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	message := "request rejected"
	switch status {
	case http.StatusUnauthorized:
		message = "authentication failed"
	case http.StatusForbidden:
		message = "insufficient access"
	case http.StatusNotFound:
		message = notFound
	case http.StatusTooManyRequests:
		message = "too many requests"
	}
	return apierr.New(status, apierr.FromStatus(status), message)
}
