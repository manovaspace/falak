package staff

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/gateway"
)

// Orbit Auth staff organization routes. Orbit Auth owns organizations, memberships
// and invitations; Falak relays each call with the caller's own staff bearer token
// and never with a credential of its own. Bodies are never logged: an invitation
// answer carries a token, and a request carries a contact.

const (
	gatewayStaffOrgsPath = "/api/v1/staff/orgs"
	gatewayStaffTimeout  = 8 * time.Second
	gatewayMaxBody       = 1 << 20

	msgOrgServiceNotConfigured = "organization service is not configured"
	msgOrgServiceUnavailable   = "organization service is unavailable"
	msgStaffNotAllowed         = "staff account is not allowed to manage organizations"
)

// gatewayOrganization is the organization object of the staff gateway answers.
type gatewayOrganization struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Slug         string   `json:"slug"`
	Status       string   `json:"status"`
	CreatedAt    string   `json:"created_at"`
	MemberCount  int64    `json:"member_count"`
	OwnerUserIDs []string `json:"owner_user_ids"`
}

// gatewayInvite is one invitation as the staff gateway answers it. The gateway
// sends no channel and no created_at.
type gatewayInvite struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Role      string `json:"role"`
	ExpiresAt string `json:"expires_at"`
}

// gatewayMember is one membership of the staff organization detail.
type gatewayMember struct {
	UserID   string `json:"user_id"`
	Role     string `json:"role"`
	Status   string `json:"status"`
	JoinedAt string `json:"joined_at"`
}

// gatewayProvisioned answers POST /api/v1/staff/orgs. Token is set only for a
// phone owner.
type gatewayProvisioned struct {
	Organization gatewayOrganization `json:"organization"`
	OwnerInvite  gatewayInvite       `json:"owner_invite"`
	Token        string              `json:"token"`
}

// gatewayOrgDetail answers GET /api/v1/staff/orgs/{org_id}.
type gatewayOrgDetail struct {
	Organization   gatewayOrganization `json:"organization"`
	Members        []gatewayMember     `json:"members"`
	PendingInvites []gatewayInvite     `json:"pending_invites"`
}

// gatewayOwnerInvite answers POST /api/v1/staff/orgs/{org_id}/owner-invites.
type gatewayOwnerInvite struct {
	Invite gatewayInvite `json:"invite"`
	Token  string        `json:"token"`
}

// gatewayCreateBody is the body of POST /api/v1/staff/orgs. The reason travels in
// the body, where the gateway reads it.
type gatewayCreateBody struct {
	Name           string `json:"name"`
	Slug           string `json:"slug,omitempty"`
	OwnerPhone     string `json:"owner_phone,omitempty"`
	OwnerEmail     string `json:"owner_email,omitempty"`
	AcceptURL      string `json:"accept_url,omitempty"`
	IdempotencyKey string `json:"idempotency_key"`
	Reason         string `json:"reason"`
}

// gatewayOwnerInviteBody is the body of POST /api/v1/staff/orgs/{org_id}/owner-invites.
type gatewayOwnerInviteBody struct {
	OwnerPhone string `json:"owner_phone,omitempty"`
	OwnerEmail string `json:"owner_email,omitempty"`
	AcceptURL  string `json:"accept_url,omitempty"`
	Reason     string `json:"reason"`
}

// gatewayCall sends one staff call to Orbit Auth under the caller's bearer token
// and decodes a 2xx answer into out when out is not nil. Every other outcome is
// an apierr failure with the status and code the caller sees.
func (h Handler) gatewayCall(c fiber.Ctx, method, path string, payload, out any) error {
	return h.gatewayCallMapped(c, method, path, payload, out, gatewayFailure)
}

// gatewayCallMapped is gatewayCall with the failure mapping of the route: the
// account routes map a 404 to user_not_found, not to tenant_not_found.
func (h Handler) gatewayCallMapped(c fiber.Ctx, method, path string, payload, out any, failure func(int, []byte) error) error {
	if h.GatewayURL == "" {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, msgOrgServiceNotConfigured)
	}
	var body []byte
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to prepare organization request")
		}
		body = encoded
	}
	client := h.Client
	if client == nil {
		client = &http.Client{Timeout: gatewayStaffTimeout}
	}
	response, err := gateway.Request(c, client, h.GatewayURL, method, path, body, c.Get(fiber.HeaderAuthorization))
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, msgOrgServiceUnavailable)
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(response.Body, gatewayMaxBody))
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, msgOrgServiceUnavailable)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return failure(response.StatusCode, raw)
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, msgOrgServiceUnavailable)
		}
	}
	return nil
}

// gatewayFailure maps a non-2xx staff gateway answer onto the caller's answer.
//
// A 401 or 403 means the staff account lacks the gateway's staff access. A 404 or
// 405 with no JSON error body means the staff routes are not registered at the
// gateway (its verifier or service token is not configured), so the organization
// service is not configured. A 404 with a JSON error is an unknown organization.
// Any 5xx, or an answer the gateway did not send in its error shape, is a 502.
func gatewayFailure(status int, raw []byte) error {
	var upstream struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(raw, &upstream)
	message := strings.TrimSpace(upstream.Error)
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return apierr.New(fiber.StatusForbidden, apierr.Forbidden, msgStaffNotAllowed)
	case status == http.StatusMethodNotAllowed || (status == http.StatusNotFound && message == ""):
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, msgOrgServiceNotConfigured)
	case status == http.StatusNotFound:
		return apierr.New(fiber.StatusNotFound, apierr.TenantNotFound, "tenant does not exist")
	case status == http.StatusConflict && strings.Contains(strings.ToLower(message), "slug"):
		return apierr.New(fiber.StatusConflict, apierr.SlugTaken, "slug is already taken")
	case status == http.StatusTooManyRequests:
		return apierr.New(fiber.StatusTooManyRequests, apierr.RateLimited, "too many requests; try again later")
	case status >= 400 && status < 500:
		return apierr.New(status, apierr.FromStatus(status), messageOr(message, "request rejected"))
	default:
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, msgOrgServiceUnavailable)
	}
}

// messageOr returns the gateway's message, or the fallback when it sent none.
func messageOr(message, fallback string) string {
	if message == "" {
		return fallback
	}
	return message
}

// acceptURL is the accept_url sent to Orbit Auth, or "" when no tenant URL
// template is configured. Orbit Auth replaces {slug} with the organization's slug.
func (h Handler) acceptURL() string {
	if h.TenantURLTemplate == "" {
		return ""
	}
	return h.TenantURLTemplate + "/invite"
}

// inviteChannel returns the channel of an invitation and its contact.
func inviteChannel(invite gatewayInvite) (channel, contact string) {
	if invite.Phone != "" {
		return "phone", invite.Phone
	}
	return "email", invite.Email
}

// maskContact hides most of a contact for display. A phone keeps its first four
// and last two characters. An email keeps its first character and its domain.
func maskContact(channel, contact string) string {
	runes := []rune(contact)
	if channel == "email" {
		at := strings.LastIndex(contact, "@")
		if at <= 0 {
			return "***"
		}
		local := []rune(contact[:at])
		return string(local[0]) + "***" + contact[at:]
	}
	if len(runes) <= 6 {
		return strings.Repeat("*", len(runes))
	}
	return string(runes[:4]) + strings.Repeat("*", len(runes)-6) + string(runes[len(runes)-2:])
}
