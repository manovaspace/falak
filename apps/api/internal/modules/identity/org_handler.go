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
	body, err := json.Marshal(map[string]string{"org_id": orgID, "refresh_token": refresh})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to prepare organization switch")
	}
	response, err := h.requestWith(c, http.MethodPost, "/api/v1/session/org", body, true)
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return gatewayStatusError(response.StatusCode, "organization not found")
	}
	var tokens tokenResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&tokens); err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "invalid Orbit Auth response")
	}
	return h.completeTokenResponse(c, tokens)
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
