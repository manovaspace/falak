package identity

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

// Invitation proxies. Orbit Auth owns the invitation rules, the per-IP budgets
// and the account creation; the gateway serves the same three paths. These
// routes forward the request body byte for byte through gatewayRequest, so the
// client IP and trace headers match sign-in, and relay the answer. A 2xx keeps
// the gateway body, a 4xx keeps the gateway's {"error": ...} message, and every
// other outcome is a 502 with a fixed message. The token travels in the JSON
// body and is never read, logged or used as a key here.
const (
	invitePreviewPath      = "/api/v1/public/invites/preview"
	inviteSignupAcceptPath = "/api/v1/public/invites/accept"
	inviteAcceptPath       = "/api/v1/invites/accept"
	inviteUpstreamMaxBody  = 1 << 20
)

// InvitesHandler proxies the invitation routes to Orbit Auth.
type InvitesHandler struct {
	GatewayURL string
	Client     *http.Client
	// Authenticator guards the signed-in accept. It verifies the bearer token and
	// runs no organization gate, because a person invited to a first organization
	// has no active organization yet.
	Authenticator Authenticator
}

// Register mounts the invitation proxies on the versioned group. The two public
// routes take no credentials and forward none. The signed-in route needs a
// verified bearer token and nothing else.
func (h InvitesHandler) Register(v1 fiber.Router) {
	v1.Post("/public/invites/preview", h.preview)
	v1.Post("/public/invites/accept", h.acceptWithSignup)
	v1.Post("/invites/accept", h.Authenticator.MiddlewareVerified(), h.acceptSigned)
}

func (h InvitesHandler) preview(c fiber.Ctx) error {
	return h.relay(c, invitePreviewPath, false)
}

func (h InvitesHandler) acceptWithSignup(c fiber.Ctx) error {
	return h.relay(c, inviteSignupAcceptPath, false)
}

func (h InvitesHandler) acceptSigned(c fiber.Ctx) error {
	return h.relay(c, inviteAcceptPath, true)
}

// relay sends the raw request body to the gateway path and writes the answer.
// The caller's bearer token goes upstream only when forwardAuthorization is set.
func (h InvitesHandler) relay(c fiber.Ctx, path string, forwardAuthorization bool) error {
	response, err := gatewayRequest(c, h.Client, h.GatewayURL, http.MethodPost, path, c.Body(), forwardAuthorization)
	if err != nil {
		return inviteUpstreamFailure(c)
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(response.Body, inviteUpstreamMaxBody))
	if err != nil {
		return inviteUpstreamFailure(c)
	}
	// Preview answers carry a bearer secret's details, so no cache may keep them.
	c.Set(fiber.HeaderCacheControl, "no-store")
	status := response.StatusCode
	switch {
	case status >= 200 && status < 300:
		contentType := response.Header.Get(fiber.HeaderContentType)
		if contentType == "" {
			contentType = fiber.MIMEApplicationJSON
		}
		c.Set(fiber.HeaderContentType, contentType)
		return c.Status(status).Send(raw)
	case status >= 400 && status < 500:
		return c.Status(status).JSON(fiber.Map{"error": inviteUpstreamMessage(status, raw)})
	default:
		return inviteUpstreamFailure(c)
	}
}

// inviteUpstreamFailure answers 502 with a fixed message. No gateway detail leaves
// the API when the upstream call fails or answers a 5xx.
func inviteUpstreamFailure(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "upstream error"})
}

// inviteUpstreamMessage returns the gateway's {"error": ...} message. A body of
// any other shape gets a fixed message for its status, so unexpected text never
// reaches the client.
func inviteUpstreamMessage(status int, raw []byte) string {
	var upstream struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(raw, &upstream) == nil && upstream.Error != "" {
		return upstream.Error
	}
	switch status {
	case http.StatusBadRequest:
		return "invalid request"
	case http.StatusUnauthorized:
		return "authentication required"
	case http.StatusForbidden:
		return "not allowed"
	case http.StatusNotFound:
		return "invite not found"
	case http.StatusConflict:
		return "conflict"
	case http.StatusTooManyRequests:
		return "too many attempts; try again later"
	default:
		return "request rejected"
	}
}
