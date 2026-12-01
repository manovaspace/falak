package identity

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Invitation proxies. Orbit Auth owns the invitation rules, the per-IP budgets
// and the account creation; the gateway serves the same paths. These
// routes forward the request body byte for byte through gatewayRequest, so the
// client IP and trace headers match sign-in, and relay the answer. A 2xx keeps
// the gateway body, a 4xx keeps the gateway's {"error": ...} message, and every
// other outcome is a 502 with a fixed message. The token travels in the JSON
// body and is never read, logged or used as a key here.
const (
	invitePreviewPath      = "/api/v1/public/invites/preview"
	invitePhoneCodePath    = "/api/v1/public/invites/phone-code"
	inviteSignupAcceptPath = "/api/v1/public/invites/accept"
	inviteAcceptPath       = "/api/v1/invites/accept"
	inviteUpstreamMaxBody  = 1 << 20
)

// OrgProvisioner seeds an organization's Falak defaults (system roles,
// subscription, entitlements). It is idempotent. The provisioning module supplies
// it through route wiring, so identity never imports provisioning.
type OrgProvisioner interface {
	ProvisionOrg(ctx context.Context, orgID uuid.UUID) error
}

// InvitesHandler proxies the invitation routes to Orbit Auth. After a 2xx accept
// it grants the Falak roles the invitation carries. The grant never changes the
// answer: the membership already exists at the gateway.
type InvitesHandler struct {
	GatewayURL string
	Client     *http.Client
	// Authenticator guards the signed-in accept. It verifies the bearer token and
	// runs no organization gate, because a person invited to a first organization
	// has no active organization yet.
	Authenticator Authenticator
	// Store reads the Falak role an invitation carries and grants roles on accept.
	Store AccessStore
	// Provisioner provisions the accepted organization before its roles are granted.
	Provisioner OrgProvisioner
	// Parties links accepted invitations to named parties or creates a staff
	// party for directly invited members (ADR-081). Optional in unit tests.
	Parties PartyLinker
	// Tenants resolves an organization slug when the preview answers no org_id.
	// nil leaves such an accept without a seat check, so it is refused with 502.
	Tenants TenantLookup
	// Logger records grant failures. nil uses slog.Default.
	Logger *slog.Logger
}

// acceptGrant grants the Falak roles of an accepted invitation. It runs on a 2xx
// answer, before the answer is written, and under the seat lock of the accept.
type acceptGrant func(ctx context.Context, c fiber.Ctx, raw []byte)

// Register mounts the invitation proxies on the versioned group. The public
// routes take no credentials and forward none. The signed-in route needs a
// verified bearer token and nothing else.
func (h InvitesHandler) Register(v1 fiber.Router) {
	v1.Post("/public/invites/preview", h.preview)
	v1.Post("/public/invites/phone-code", h.phoneCode)
	v1.Post("/public/invites/accept", h.acceptWithSignup)
	v1.Post("/invites/accept", h.Authenticator.MiddlewareVerified(), h.acceptSigned)
}

func (h InvitesHandler) preview(c fiber.Ctx) error {
	return h.relay(c.Context(), c, invitePreviewPath, false, nil)
}

// phoneCode relays the request for a one-time code to accept a phone invitation.
// The body carries the token only; the gateway answers the expiry or a refusal.
func (h InvitesHandler) phoneCode(c fiber.Ctx) error {
	return h.relay(c.Context(), c, invitePhoneCodePath, false, nil)
}

func (h InvitesHandler) acceptWithSignup(c fiber.Ctx) error {
	return h.acceptGuarded(c, inviteSignupAcceptPath, false, "", h.grantSignupAccept)
}

func (h InvitesHandler) acceptSigned(c fiber.Ctx) error {
	return h.acceptGuarded(c, inviteAcceptPath, true, middleware.SubjectFromContext(c.Context()), h.grantSignedAccept)
}

// acceptGuarded runs an accept under the seat check of its organization. The
// token is previewed first to learn the organization. A preview refusal (4xx) is
// forwarded, so the gateway answers it; a preview failure is a 502 and nothing is
// forwarded. Under WithSeatLock, a signed-in subject that already holds a role
// adds no seat and skips the check. Any other accept is refused with 403
// workspace_full when the roles fill the plan's seats; a refused accept never
// reaches the gateway, so the invitation stays usable. An admitted accept is
// forwarded and granted while the lock is held. subject is empty for the
// sign-up accept, whose account is new and holds no role.
func (h InvitesHandler) acceptGuarded(c fiber.Ctx, path string, forwardAuthorization bool, subject string, afterAccept acceptGrant) error {
	var request struct {
		Token string `json:"token"`
	}
	// A body that does not parse has no token; it is forwarded and the gateway refuses it.
	_ = json.Unmarshal(c.Body(), &request)
	org, checked, err := inviteSeatOrg(c, h.Client, h.GatewayURL, h.Tenants, request.Token)
	if err != nil {
		return inviteUpstreamFailure(c)
	}
	if !checked {
		return h.relay(c.Context(), c, path, forwardAuthorization, afterAccept)
	}
	if h.Store == nil {
		return middleware.RespondFailure(c, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "invitation seats are not configured"))
	}
	var answer error
	err = h.Store.WithSeatLock(c.Context(), org, func(ctx context.Context) error {
		if err := h.admitAccept(ctx, org, subject); err != nil {
			answer = middleware.RespondFailure(c, seatFailure(err))
			return nil
		}
		answer = h.relay(ctx, c, path, forwardAuthorization, afterAccept)
		return nil
	})
	if err != nil {
		return middleware.RespondFailure(c, seatFailure(err))
	}
	return answer
}

// admitAccept checks the seat of one accept: nil admits it. A signed-in subject
// that holds a role keeps its seat; anyone else needs a free seat, counted over
// the roles only (open invitations are not seats here). The caller holds the
// seat lock of org.
func (h InvitesHandler) admitAccept(ctx context.Context, org uuid.UUID, subject string) error {
	if subject != "" {
		holds, err := h.Store.SubjectHoldsSeat(ctx, org, subject)
		if err != nil {
			return err
		}
		if holds {
			return nil
		}
	}
	return h.Store.AdmitSeat(ctx, org, 0)
}

// relay sends the raw request body to the gateway path and writes the answer.
// The caller's bearer token goes upstream only when forwardAuthorization is set.
// afterAccept, when not nil, runs on a 2xx answer before it is written, with ctx
// for its own database work; it sees the gateway body and never changes the answer.
func (h InvitesHandler) relay(ctx context.Context, c fiber.Ctx, path string, forwardAuthorization bool, afterAccept acceptGrant) error {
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
		if afterAccept != nil {
			afterAccept(ctx, c, raw)
		}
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

// acceptedInvite is what an accepted invitation grants: the organization and
// invitation as the gateway answered, the tier the invitation carries, and the
// subject that receives the roles.
type acceptedInvite struct {
	orgID       string
	inviteID    string
	tier        string
	subject     string
	displayName string
	// phone and email are the contact the invitation carried, when the gateway
	// answer names one. They are stored on the subject, never used for sign-in.
	phone string
	email string
}

// grantSignupAccept reads the account-creating accept answer. The display name
// is the one the request body carries; the subject is the new user_id.
func (h InvitesHandler) grantSignupAccept(ctx context.Context, c fiber.Ctx, raw []byte) {
	var accepted struct {
		UserID   string `json:"user_id"`
		OrgID    string `json:"org_id"`
		InviteID string `json:"invite_id"`
		Role     string `json:"role"`
		// Identifier is the invited phone (E.164) or email the account signs in with.
		Identifier string `json:"identifier"`
	}
	if err := json.Unmarshal(raw, &accepted); err != nil {
		h.logger().DebugContext(ctx, "accepted invitation answer is not readable; no Falak role granted")
		return
	}
	// The display name is optional. A request body that does not parse gives none.
	var request struct {
		DisplayName string `json:"display_name"`
	}
	_ = json.Unmarshal(c.Body(), &request)
	h.grantAccepted(ctx, acceptedInvite{
		orgID: accepted.OrgID, inviteID: accepted.InviteID, tier: accepted.Role,
		subject: accepted.UserID, displayName: request.DisplayName,
		phone: phoneOrEmpty(accepted.Identifier), email: emailOrEmpty(accepted.Identifier),
	})
}

// grantSignedAccept reads the signed-in accept answer. The subject is the
// verified principal, never a value the gateway or the client names.
func (h InvitesHandler) grantSignedAccept(ctx context.Context, c fiber.Ctx, raw []byte) {
	var accepted struct {
		Invite struct {
			ID    string `json:"id"`
			OrgID string `json:"org_id"`
			Role  string `json:"role"`
			Phone string `json:"phone"`
			Email string `json:"email"`
		} `json:"invite"`
	}
	if err := json.Unmarshal(raw, &accepted); err != nil {
		h.logger().DebugContext(ctx, "accepted invitation answer is not readable; no Falak role granted")
		return
	}
	h.grantAccepted(ctx, acceptedInvite{
		orgID: accepted.Invite.OrgID, inviteID: accepted.Invite.ID, tier: accepted.Invite.Role,
		subject: middleware.SubjectFromContext(c.Context()),
		phone:   accepted.Invite.Phone,
		email:   accepted.Invite.Email,
	})
}

// grantAccepted provisions the accepted organization, lifts a stored removal of
// the subject, and grants the Falak roles of the invitation: tier owner gets the
// owner role, tier admin the admin role, and tier member the role stored with
// the invitation, if any. The organization
// is the gateway's answer, never client input. An older gateway that answers no
// invite_id or role grants nothing. Every failure is logged with the identifiers
// only; the token and the body are never logged, and nothing is returned.
func (h InvitesHandler) grantAccepted(ctx context.Context, accepted acceptedInvite) {
	logger := h.logger()
	inviteID := strings.TrimSpace(accepted.inviteID)
	if inviteID == "" || strings.TrimSpace(accepted.tier) == "" {
		logger.DebugContext(ctx, "accepted invitation carries no invite_id or role; no Falak role granted")
		return
	}
	subject := strings.TrimSpace(accepted.subject)
	orgID, err := uuid.Parse(strings.TrimSpace(accepted.orgID))
	if subject == "" || err != nil || orgID == uuid.Nil {
		logger.WarnContext(ctx, "accepted invitation names no usable organization or subject; no Falak role granted",
			"invite_id", inviteID)
		return
	}
	failed := func(step string, err error) {
		logger.WarnContext(ctx, "accepted invitation role grant failed",
			"action", "invite_role_grant", "step", step,
			"org_id", orgID.String(), "invite_id", inviteID, "subject", subject, "error", err.Error())
	}
	if h.Provisioner == nil || h.Store == nil {
		failed("configure", errInviteGrantNotConfigured)
		return
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	if err := h.Provisioner.ProvisionOrg(orgCtx, orgID); err != nil {
		failed("provision", err)
		return
	}
	// The acceptance lifts a stored removal even when the invitation grants no
	// Falak role; GrantInviteRoles lifts it too when it grants one.
	if err := h.Store.ActivateAcceptedMembership(orgCtx, subject); err != nil {
		failed("activate membership", err)
		return
	}
	// The contact the invitation carried is kept for the member list. The accept
	// has already succeeded, so a failure here is logged and does not stop the
	// role grant.
	if phone, email := strings.TrimSpace(accepted.phone), strings.TrimSpace(accepted.email); phone != "" || email != "" {
		if err := h.Store.RecordInviteContacts(orgCtx, subject, phone, email); err != nil {
			logger.WarnContext(ctx, "accepted invitation contact record failed",
				"action", "invite_contact_record",
				"org_id", orgID.String(), "invite_id", inviteID, "subject", subject, "error", err.Error())
		}
	}
	if h.Parties != nil {
		h.linkAcceptedParty(orgCtx, logger, orgID, inviteID, accepted)
	}

	var roleKeys []string
	var roleSpecs []InviteRoleSpec
	switch strings.TrimSpace(accepted.tier) {
	case tierOwner:
		roleKeys = []string{string(RoleOwner)}
	case tierAdmin:
		roleKeys = []string{string(RoleAdmin)}
	case tierMember:
		if limitStore, ok := h.Store.(InviteRoleLimitStore); ok {
			stored, err := limitStore.InviteRoleGrants(orgCtx, []string{inviteID})
			if err != nil {
				failed("read role", err)
				return
			}
			if spec, found := stored[inviteID]; found && spec.RoleKey != "" {
				roleSpecs = []InviteRoleSpec{spec}
			}
		} else {
			stored, err := h.Store.InviteRoles(orgCtx, []string{inviteID})
			if err != nil {
				failed("read role", err)
				return
			}
			if role := stored[inviteID]; role != "" {
				roleKeys = []string{role}
			}
		}
	}
	if len(roleSpecs) == 0 && len(roleKeys) == 0 {
		logger.DebugContext(ctx, "accepted invitation grants no Falak role",
			"org_id", orgID.String(), "invite_id", inviteID)
		return
	}
	var grantErr error
	if len(roleSpecs) > 0 {
		if limitStore, ok := h.Store.(InviteRoleLimitStore); ok {
			grantErr = limitStore.GrantInviteRoleSpecs(orgCtx, subject, accepted.displayName, roleSpecs...)
		} else {
			grantErr = h.Store.GrantInviteRoles(orgCtx, subject, accepted.displayName, roleSpecs[0].RoleKey)
		}
	} else {
		grantErr = h.Store.GrantInviteRoles(orgCtx, subject, accepted.displayName, roleKeys...)
	}
	if grantErr != nil {
		failed("grant", grantErr)
		return
	}
	if err := h.Store.DeleteInviteRole(orgCtx, inviteID); err != nil {
		failed("delete invite role", err)
	}
}

func (h InvitesHandler) linkAcceptedParty(orgCtx context.Context, logger *slog.Logger, orgID uuid.UUID, inviteID string, accepted acceptedInvite) {
	partiesMap, err := h.Store.InviteParties(orgCtx, []string{inviteID})
	if err != nil {
		logger.WarnContext(orgCtx, "accepted invitation party lookup failed; falling back to member party",
			"action", "invite_party_link", "org_id", orgID.String(), "invite_id", inviteID, "subject", accepted.subject, "error", err.Error())
	} else if partyID := partiesMap[inviteID]; partyID != uuid.Nil {
		if err := h.Parties.LinkAcceptedInviteParty(orgCtx, partyID, accepted.subject, accepted.displayName, accepted.phone, accepted.email); err != nil {
			logger.WarnContext(orgCtx, "accepted invitation party link failed; falling back to member party",
				"action", "invite_party_link", "org_id", orgID.String(), "invite_id", inviteID, "party_id", partyID.String(), "subject", accepted.subject, "error", err.Error())
		} else {
			if err := h.Store.DeleteInviteParty(orgCtx, inviteID); err != nil {
				logger.WarnContext(orgCtx, "accepted invitation party cleanup failed",
					"action", "invite_party_link", "org_id", orgID.String(), "invite_id", inviteID, "error", err.Error())
			}
			return
		}
	}
	if _, err := h.Parties.EnsureMemberParty(orgCtx, accepted.subject, accepted.displayName, accepted.phone, accepted.email); err != nil {
		logger.WarnContext(orgCtx, "accepted invitation staff party create failed",
			"action", "invite_party_create", "org_id", orgID.String(), "invite_id", inviteID, "subject", accepted.subject, "error", err.Error())
	}
}

// errInviteGrantNotConfigured is logged when an accept has no store or
// provisioner wired. It is a deployment error, not a client error.
var errInviteGrantNotConfigured = errors.New("invitation role grant is not configured")

func (h InvitesHandler) logger() *slog.Logger {
	if h.Logger != nil {
		return h.Logger
	}
	return slog.Default()
}

// phoneOrEmpty returns identifier when it is an E.164 phone number.
func phoneOrEmpty(identifier string) string {
	identifier = strings.TrimSpace(identifier)
	if strings.HasPrefix(identifier, "+") {
		return identifier
	}
	return ""
}

// emailOrEmpty returns identifier when it is an email address.
func emailOrEmpty(identifier string) string {
	identifier = strings.TrimSpace(identifier)
	if strings.Contains(identifier, "@") {
		return identifier
	}
	return ""
}
