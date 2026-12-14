package identity

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// Organization members. Orbit Auth owns memberships, tiers, suspension and
// invitations, and it decides who may change them. This file joins the
// gateway's memberships with the Falak display names and role grants, and it
// proxies every change to the gateway unchanged.

const (
	tierOwner  = "owner"
	tierAdmin  = "admin"
	tierMember = "member"

	maxMemberSearch = 200
	maxInviteEmail  = 320
	maxInvitePhone  = 32
	maxSubjectLen   = 128
	maxInviteRole   = 64
)

// MembersHandler serves the member list and member administration routes.
type MembersHandler struct {
	GatewayURL string
	Client     *http.Client
	// Store reads the Falak display names and role grants of the members, and
	// keeps the Falak role each invitation carries until it is accepted.
	Store AccessStore
	// Parties links invitations to parties and populates member.party_id. Optional in unit tests.
	Parties PartyLinker
	// Locations validates location-scoped invitations without reading inventory tables.
	Locations LocationValidator
	// Sites validates site-scoped invitations without reading structure tables.
	Sites SiteValidator
	// ScopeContainment resolves location->site containment when delegating scoped invites/suspends.
	ScopeContainment ScopeContainmentLookup
	// Offboarding collects remaining open items recorded in iam_audit when suspending or removing members.
	Offboarding OffboardingPorts
	// TenantURLTemplate is TENANT_URL_TEMPLATE, for example
	// https://{slug}.falak.demo.manova.space. When set, a new invitation sends
	// accept_url = template + "/invite" and Orbit Auth replaces {slug}. Empty
	// sends no accept_url.
	TenantURLTemplate string
	// Logger records best-effort failures. nil uses slog.Default.
	Logger *slog.Logger
}

// Member is one organization membership joined with Falak data. DisplayName is
// empty when the member has no Falak name; Roles is empty when the member has no
// Falak role. Phone and Email are the contact the member arrived with, from the
// invitation they accepted; they are absent (null in the spec) when none is stored.
type Member struct {
	Subject     string       `json:"subject"`
	DisplayName string       `json:"display_name"`
	Phone       *string      `json:"phone,omitempty"`
	Email       *string      `json:"email,omitempty"`
	Tier        string       `json:"tier"`
	Status      string       `json:"status"`
	JoinedAt    string       `json:"joined_at"`
	PartyID     *uuid.UUID   `json:"party_id,omitempty"`
	Roles       []MemberRole `json:"roles"`
}

// MemberRole is one Falak role grant. Scope is absent for an organization-wide
// grant.
type MemberRole struct {
	Key                 string           `json:"key"`
	Name                string           `json:"name"`
	Scope               *AssignmentScope `json:"scope,omitempty"`
	ExpiresAt           *time.Time       `json:"expires_at,omitempty"`
	MaxAmountMinorUnits *int64           `json:"max_amount_minor_units,omitempty"`
	// MaxAmountSource is explicit or org_default. max_amount_minor_units is the
	// effective limit in member payloads.
	MaxAmountSource string `json:"max_amount_source,omitempty"`
}

// MemberInvite is one invitation as the member routes return it.
type MemberInvite struct {
	ID    string `json:"id"`
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
	Tier  string `json:"tier,omitempty"`
	// Role is the Falak role the invitation grants on acceptance, when one was
	// requested. Only a member-tier invitation carries one.
	Role                string           `json:"role,omitempty"`
	Scope               *AssignmentScope `json:"scope,omitempty"`
	RoleExpiresAt       *time.Time       `json:"role_expires_at,omitempty"`
	MaxAmountMinorUnits *int64           `json:"max_amount_minor_units,omitempty"`
	MaxAmountSource     string           `json:"max_amount_source,omitempty"`
	PartyID             *uuid.UUID       `json:"party_id,omitempty"`
	Status              string           `json:"status"`
	InviterID           string           `json:"inviter_id,omitempty"`
	ExpiresAt           string           `json:"expires_at,omitempty"`
	AcceptedAt          string           `json:"accepted_at,omitempty"`
	CreatedAt           string           `json:"created_at,omitempty"`
}

// gatewayMembership is the Orbit Auth membership JSON. Orbit Auth carries no
// name or phone; those come from Falak.
type gatewayMembership struct {
	OrgID     string `json:"org_id"`
	UserID    string `json:"user_id"`
	Status    string `json:"status"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type gatewayInvite struct {
	ID         string `json:"id"`
	OrgID      string `json:"org_id"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Role       string `json:"role"`
	InviterID  string `json:"inviter_id"`
	Status     string `json:"status"`
	ExpiresAt  string `json:"expires_at"`
	AcceptedAt string `json:"accepted_at"`
	CreatedAt  string `json:"created_at"`
	// Token is the invitation secret. It is never logged and only leaves the
	// API as part of invite_url, or as token when no link can be built.
	Token string `json:"token"`
}

// Register mounts the member routes on the versioned group. Read and invite
// routes enforce Falak permissions (accepting site-scoped grants where
// applicable), and Orbit Auth additionally enforces owner/admin/member tiers.
func (h MembersHandler) Register(v1 fiber.Router, authenticator Authenticator) {
	if h.Locations == nil {
		h.Locations = authenticator.Repository.Locations
	}
	if h.Sites == nil {
		h.Sites = authenticator.Repository.Sites
	}
	if h.ScopeContainment == nil {
		h.ScopeContainment = authenticator.Repository.ScopeContainment
	}
	guard := authenticator.Middleware("")
	readMembersGuard := authenticator.MiddlewareAnyScopedAcrossSites(
		nil,
		PermIAMRolesRead,
		PermIAMMembersInvite,
		PermIAMMembersSuspend,
		PermIAMAssignmentsManage,
	)
	readInvitesGuard := authenticator.MiddlewareAnyScopedAcrossSites(
		nil,
		PermIAMMembersInvite,
		PermIAMRolesRead,
		PermIAMAssignmentsManage,
	)
	revokeInviteGuard := authenticator.MiddlewareAnyScopedAcrossSites(nil, PermIAMMembersInvite)
	v1.Get("/members", readMembersGuard, h.list)
	v1.Get("/members/invites", readInvitesGuard, h.listInvites)
	v1.Post("/members/invites", guard, h.createInvite)
	v1.Delete("/members/invites/:id", revokeInviteGuard, h.revokeInvite)
	v1.Put("/members/:subject/tier", guard, h.setTier)
	v1.Post("/members/:subject/suspend", guard, h.suspend)
	v1.Post("/members/:subject/reactivate", guard, h.reactivate)
	v1.Delete("/members/:subject", guard, h.remove)
}

func (h MembersHandler) repo() Repository {
	return Repository{
		Store:            h.Store,
		Locations:        h.Locations,
		Sites:            h.Sites,
		ScopeContainment: h.ScopeContainment,
	}
}

// list joins every membership of the active organization with the Falak display
// name and role grants of its subject, then filters, sorts and pages the result.
func (h MembersHandler) list(c fiber.Ctx) error {
	principal, err := memberPrincipal(c)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	term, err := memberSearchTerm(c.Query("q"))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	var listing struct {
		Members []gatewayMembership `json:"members"`
	}
	if err := h.gatewayCall(c, http.MethodGet, orgMembersPath(principal.OrgID), nil, &listing); err != nil {
		return middleware.RespondFailure(c, err)
	}
	subjects := memberSubjects(listing.Members)
	ctx := c.Context()
	names, err := h.Store.MemberNames(ctx, subjects)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load members")
	}
	var contacts map[string]MemberContact
	canReadSensitive, err := ContextHasPermission(ctx, PermPartiesSensitiveRead)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load members")
	}
	if canReadSensitive {
		contacts, err = h.Store.MemberContacts(ctx, subjects)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load members")
		}
	}
	grants, err := h.Store.MemberGrants(ctx, subjects)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load members")
	}
	definitions, err := h.Store.ListRoleDefinitions(ctx)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load members")
	}
	roleNames := make(map[string]string, len(definitions))
	for _, definition := range definitions {
		roleNames[definition.Key] = definition.Name
	}
	var matched map[string]bool
	if term != "" {
		matched, err = h.Store.MatchMemberSubjects(ctx, subjects, term)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to search members")
		}
	}
	var partyIDs map[string]uuid.UUID
	if h.Parties != nil {
		partyIDs, err = h.Parties.PartyIDsBySubjects(ctx, subjects)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load member parties")
		}
	}

	members := make([]Member, 0, len(listing.Members))
	for _, membership := range listing.Members {
		subject := strings.TrimSpace(membership.UserID)
		if subject == "" || (term != "" && !matched[subject]) {
			continue
		}
		m := joinMember(membership, subject, names[subject], contacts[subject], grants[subject], roleNames)
		if pid, ok := partyIDs[subject]; ok && pid != uuid.Nil {
			idCopy := pid
			m.PartyID = &idCopy
		}
		members = append(members, m)
	}
	sortMembers(members)

	total := len(members)
	start := min(page.Offset(), total)
	end := min(start+page.PageSize, total)
	items := make([]Member, 0, end-start)
	items = append(items, members[start:end]...)
	return c.JSON(pagination.Result[Member]{Items: items, Page: page.Page, PageSize: page.PageSize, Total: total})
}

// listInvites returns the invitations of the active organization.
func (h MembersHandler) listInvites(c fiber.Ctx) error {
	principal, err := memberPrincipal(c)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	var listing struct {
		Invites []gatewayInvite `json:"invites"`
	}
	if err := h.gatewayCall(c, http.MethodGet, orgInvitesPath(principal.OrgID), nil, &listing); err != nil {
		return middleware.RespondFailure(c, err)
	}
	ids := make([]string, 0, len(listing.Invites))
	for _, invite := range listing.Invites {
		if invite.ID != "" {
			ids = append(ids, invite.ID)
		}
	}
	// One query for every listed invitation, not one per invitation.
	var roles map[string]string
	var roleGrants map[string]InviteRoleSpec
	if limitStore, ok := h.Store.(InviteRoleLimitStore); ok {
		roleGrants, err = limitStore.InviteRoleGrants(c.Context(), ids)
	} else {
		roles, err = h.Store.InviteRoles(c.Context(), ids)
	}
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load invitations")
	}
	inviteParties, err := h.Store.InviteParties(c.Context(), ids)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load invitations")
	}
	canReadInviteContacts, err := canReadInviteContactDetails(c)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check invitation permissions")
	}
	now := time.Now()
	invites := make([]MemberInvite, 0, len(listing.Invites))
	for _, invite := range listing.Invites {
		member := memberInviteFrom(invite)
		if !canReadInviteContacts {
			member.Email = ""
			member.Phone = ""
		}
		member.Status = inviteStatusAt(invite, now)
		if spec, ok := roleGrants[invite.ID]; ok {
			member.Role = spec.RoleKey
			member.Scope = assignmentScopePtr(spec.ScopeType, spec.ScopeID)
			member.RoleExpiresAt = spec.ExpiresAt
			member.MaxAmountMinorUnits = spec.MaxAmountMinorUnits
			member.MaxAmountSource = spec.MaxAmountSource
		} else {
			member.Role = roles[invite.ID]
		}
		if pid, ok := inviteParties[invite.ID]; ok && pid != uuid.Nil {
			idCopy := pid
			member.PartyID = &idCopy
		}
		invites = append(invites, member)
	}
	return c.JSON(fiber.Map{"invites": invites})
}

func canReadInviteContactDetails(c fiber.Ctx) (bool, error) {
	ctx := c.Context()
	canReadSensitive, err := ContextHasPermission(ctx, PermPartiesSensitiveRead)
	if err != nil {
		return false, err
	}
	if canReadSensitive {
		return true, nil
	}
	allSites, allowedSites, err := AllowedSites(ctx, PermIAMMembersInvite)
	if err != nil {
		return false, err
	}
	return allSites || len(allowedSites) > 0, nil
}

// createInviteResponse carries the invitation and its token. invite_path is the
// acceptance page with the token in the fragment (/invite#<token>): browsers
// never send a fragment to a server, so access logs never record the token. The
// web builds the full URL from its own origin.
type createInviteResponse struct {
	Invite     MemberInvite `json:"invite"`
	Token      string       `json:"token,omitempty"`
	InvitePath string       `json:"invite_path,omitempty"`
}

// createInvite sends an invitation by phone or email with the requested tier.
// A member-tier invitation carries a Falak role key, granted when the invitation
// is accepted through Falak; it is validated before the gateway is called and
// stored with the invitation after the gateway answers. Before the gateway is
// called, the invitation must fit the plan's seats: the roles and the open
// invitations count, and a full plan answers 403 plan_limit_reached. The gateway
// may not accept phone yet; its error is passed through.
func (h MembersHandler) createInvite(c fiber.Ctx) error {
	principal, err := memberPrincipal(c)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	var request struct {
		Email               string           `json:"email"`
		Phone               string           `json:"phone"`
		Tier                string           `json:"tier"`
		Role                string           `json:"role"`
		Scope               *AssignmentScope `json:"scope"`
		PartyID             string           `json:"party_id"`
		ExpiresAt           json.RawMessage  `json:"expires_at"`
		RoleExpiresAt       json.RawMessage  `json:"role_expires_at"`
		MaxAmountMinorUnits json.RawMessage  `json:"max_amount_minor_units"`
		MaxAmount           json.RawMessage  `json:"max_amount"`
		MaxAmountSource     string           `json:"max_amount_source"`
		Reason              string           `json:"reason"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidContact, "email or phone and tier are required")
	}
	email := strings.TrimSpace(request.Email)
	phone := strings.TrimSpace(request.Phone)
	if (email == "") == (phone == "") {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidContact, "exactly one of email or phone is required")
	}
	if len(email) > maxInviteEmail || len(phone) > maxInvitePhone {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidContact, "email or phone is too long")
	}
	tier, err := memberTier(request.Tier)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	setRoleExp, roleExpiresAt, err := parseInviteRoleExpiry(request.RoleExpiresAt, request.ExpiresAt)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	maxSet, maxAmount, err := parseThreeStateMaxAmount(request.MaxAmountMinorUnits, request.MaxAmount)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if tier != tierMember && (setRoleExp || maxSet || request.Scope != nil) {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidTier, "scope, expires_at and max_amount_minor_units can only be set with the member tier")
	}
	inviteCheck, err := h.checkInviteRoleWithLimits(c, request.Role, tier, request.Scope, roleExpiresAt, maxSet, maxAmount, request.MaxAmountSource, request.Reason)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	roleKey, scopeType, scopeID, effectiveMax, reason := inviteCheck.roleKey, inviteCheck.scopeType, inviteCheck.scopeID, inviteCheck.effectiveMax, inviteCheck.reason
	maxSource, explicitMax := inviteCheck.maxSource, inviteCheck.explicitMax
	var partyID *uuid.UUID
	if rawParty := strings.TrimSpace(request.PartyID); rawParty != "" {
		parsed, err := uuid.Parse(rawParty)
		if err != nil || parsed == uuid.Nil {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid party_id")
		}
		if h.Parties != nil {
			if err := h.Parties.ValidateInviteParty(c.Context(), parsed); err != nil {
				switch {
				case errors.Is(err, ErrInvitePartyNotFound):
					return middleware.RespondError(c, fiber.StatusNotFound, apierr.PartyNotFound, "party not found")
				case errors.Is(err, ErrInvitePartyAlreadyLinked):
					return middleware.RespondError(c, fiber.StatusConflict, apierr.PartyAlreadyLinked, "party is already linked to a member")
				default:
					return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to validate party")
				}
			}
		}
		partyID = &parsed
	}
	body := struct {
		Email     string `json:"email,omitempty"`
		Phone     string `json:"phone,omitempty"`
		Role      string `json:"role"`
		AcceptURL string `json:"accept_url,omitempty"`
	}{Email: email, Phone: phone, Role: tier, AcceptURL: h.acceptURL()}
	var created struct {
		Invite gatewayInvite `json:"invite"`
		Token  string        `json:"token"`
	}
	// The seat check counts the roles and the open invitations, and the gateway
	// create runs under the same organization's seat lock, so two creates cannot
	// both take the last seat. A refused create never reaches the gateway.
	err = h.Store.WithSeatLock(c.Context(), principal.OrgID, func(ctx context.Context) error {
		var listing struct {
			Invites []gatewayInvite `json:"invites"`
		}
		if err := h.gatewayCall(c, http.MethodGet, orgInvitesPath(principal.OrgID), nil, &listing); err != nil {
			return err
		}
		pending := openInviteSeats(listing.Invites, email, phone, time.Now())
		if err := h.Store.AdmitSeat(ctx, principal.OrgID, pending); err != nil {
			return err
		}
		if err := h.gatewayCall(c, http.MethodPost, orgInvitesPath(principal.OrgID), body, &created); err != nil {
			return err
		}
		if roleKey != "" {
			var storeErr error
			if limitStore, ok := h.Store.(InviteRoleLimitStore); ok {
				storeErr = limitStore.PutInviteRoleGrant(ctx, created.Invite.ID, InviteRoleSpec{
					RoleKey:             roleKey,
					ScopeType:           scopeType,
					ScopeID:             scopeID,
					ExpiresAt:           roleExpiresAt,
					MaxAmountMinorUnits: explicitMax,
					MaxAmountSource:     maxSource,
					Reason:              reason,
				}, principal.Subject)
			} else {
				storeErr = h.Store.PutInviteRole(ctx, created.Invite.ID, roleKey, principal.Subject)
			}
			if storeErr != nil {
				// No invitation may exist without the role it was created with, so the
				// new invitation is revoked. The revoke is best effort.
				h.revokeUnstoredInvite(c, principal, created.Invite.ID)
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to store the invitation role")
			}
		}
		if partyID != nil {
			if err := h.Store.PutInviteParty(ctx, created.Invite.ID, *partyID, principal.Subject); err != nil {
				_ = h.Store.DeleteInviteRole(ctx, created.Invite.ID)
				h.revokeUnstoredInvite(c, principal, created.Invite.ID)
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to store the invitation party")
			}
		}
		return nil
	})
	if err != nil {
		var limit *planlimits.LimitError
		if errors.As(err, &limit) {
			return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
		}
		return middleware.RespondFailure(c, seatFailure(err))
	}
	token := created.Invite.Token
	if token == "" {
		token = created.Token
	}
	response := createInviteResponse{Invite: memberInviteFrom(created.Invite)}
	response.Invite.Role = roleKey
	if roleKey != "" {
		response.Invite.Scope = assignmentScopePtr(scopeType, scopeID)
		response.Invite.RoleExpiresAt = roleExpiresAt
		response.Invite.MaxAmountMinorUnits = effectiveMax
		response.Invite.MaxAmountSource = maxSource
	}
	response.Invite.PartyID = partyID
	if token != "" {
		response.Token = token
		response.InvitePath = "/invite#" + url.PathEscape(token)
	}
	return c.Status(fiber.StatusCreated).JSON(response)
}

// revokeInvite revokes one pending invitation.
func (h MembersHandler) revokeInvite(c fiber.Ctx) error {
	principal, err := memberPrincipal(c)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	id := strings.TrimSpace(c.Params("id"))
	if id == "" || len(id) > maxSubjectLen {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidInvite, "invalid invite id")
	}
	var result struct {
		Status string `json:"status"`
	}
	if err := h.gatewayCall(c, http.MethodDelete, orgInvitesPath(principal.OrgID, id), nil, &result); err != nil {
		return middleware.RespondFailure(c, err)
	}
	// The stored role goes with the invitation. A failure here leaves an orphan
	// row that no invitation refers to; it is logged, not returned.
	if err := h.Store.DeleteInviteRole(c.Context(), id); err != nil {
		h.logger().WarnContext(c.Context(), "revoked invitation role was not deleted",
			"org_id", principal.OrgID.String(), "invite_id", id, "error", err.Error())
	}
	if err := h.Store.DeleteInviteParty(c.Context(), id); err != nil {
		h.logger().WarnContext(c.Context(), "revoked invitation party link was not deleted",
			"org_id", principal.OrgID.String(), "invite_id", id, "error", err.Error())
	}
	return c.JSON(fiber.Map{"id": id, "status": result.Status})
}

type checkedInviteRole struct {
	roleKey   string
	scopeType string
	scopeID   string
	maxSource string
	// explicitMax is the stored value of an explicit limit; it is nil for an
	// organization default, which the store resolves inside its transaction.
	explicitMax  *int64
	effectiveMax *int64
	reason       string
}

// checkInviteRoleWithLimits validates the Falak role, optional scope, and
// delegation/audit-reason rules of a new invitation.
func (h MembersHandler) checkInviteRoleWithLimits(
	c fiber.Ctx,
	raw, tier string,
	scope *AssignmentScope,
	roleExpiresAt *time.Time,
	maxSet bool,
	maxAmount *int64,
	rawSource string,
	rawReason string,
) (checkedInviteRole, error) {
	ctx := c.Context()
	roleKey := strings.TrimSpace(raw)
	if roleKey == "" {
		if tier == tierMember {
			return checkedInviteRole{}, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.RoleRequired, Message: "a member needs a Falak role"}
		}
		allowed, err := ContextHasPermission(ctx, PermIAMMembersInvite)
		if err != nil {
			return checkedInviteRole{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check invite permission")
		}
		if !allowed {
			return checkedInviteRole{}, forbiddenFixable("insufficient permission to invite members", []string{"owner", "admin"})
		}
		return checkedInviteRole{}, nil
	}
	if tier != tierMember {
		return checkedInviteRole{}, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidTier, Message: "a role can only be granted with the member tier"}
	}
	if len(roleKey) > maxInviteRole {
		return checkedInviteRole{}, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidRole, Message: "role must be at most 64 characters"}
	}
	switch roleKey {
	case string(RoleOwner), string(RoleAdmin), string(RoleDeveloper):
		return checkedInviteRole{}, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidRole, Message: "owner, admin and developer are not granted with an invitation"}
	}
	repo := h.repo()
	scopeType, scopeID, err := repo.validateAssignmentScope(ctx, scope)
	if err != nil {
		return checkedInviteRole{}, err
	}
	var inviteScopes []authorization.Scope
	if scopeType != "" {
		inviteScopes = []authorization.Scope{{Type: scopeType, ID: scopeID}}
	}
	canInvite, err := ContextHasPermission(ctx, PermIAMMembersInvite, inviteScopes...)
	if err != nil {
		return checkedInviteRole{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check invite permission")
	}
	if !canInvite {
		return checkedInviteRole{}, forbiddenFixable("insufficient permission to invite members for this scope", []string{"owner", "admin"})
	}
	canAssign, err := ContextHasPermission(ctx, PermIAMAssignmentsManage, inviteScopes...)
	if err != nil {
		return checkedInviteRole{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check invite permission")
	}
	if !canAssign {
		return checkedInviteRole{}, forbiddenFixable("insufficient permission to assign roles for this scope", []string{"owner", "admin"})
	}
	roles, err := h.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return checkedInviteRole{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	found := false
	for _, candidate := range roles {
		if candidate.Key == roleKey {
			found = true
			break
		}
	}
	if !found {
		return checkedInviteRole{}, &middleware.Failure{Status: fiber.StatusNotFound, Code: apierr.RoleNotFound, Message: "role not found"}
	}
	source, explicitMax, err := limitForCreate(roleKey, maxSet, maxAmount, rawSource)
	if err != nil {
		return checkedInviteRole{}, err
	}
	effectiveMax, err := repo.effectiveLimitFor(c, roleKey, source, explicitMax)
	if err != nil {
		return checkedInviteRole{}, err
	}
	if err := repo.requireCanGrantWithLimits(c, roles, roleKey, scopeType, scopeID, roleExpiresAt, effectiveMax); err != nil {
		return checkedInviteRole{}, err
	}
	if err := validateRoleScopeSupport(roles, roleKey, scopeType); err != nil {
		return checkedInviteRole{}, err
	}
	if err := requirePrivilegedGrant(c, roles, roleKey); err != nil {
		return checkedInviteRole{}, err
	}
	reason, err := normalizeAuditReason(rawReason, roleRequiresAuditReason(roles, roleKey))
	if err != nil {
		return checkedInviteRole{}, err
	}
	return checkedInviteRole{
		roleKey:      roleKey,
		scopeType:    scopeType,
		scopeID:      scopeID,
		maxSource:    source,
		explicitMax:  explicitMax,
		effectiveMax: effectiveMax,
		reason:       reason,
	}, nil
}

func parseInviteRoleExpiry(rawPrimary, rawAlias json.RawMessage) (bool, *time.Time, error) {
	setPrimary, valPrimary, err := parseOptionalTimestamp(rawPrimary)
	if err != nil {
		return false, nil, err
	}
	setAlias, valAlias, err := parseOptionalTimestamp(rawAlias)
	if err != nil {
		return false, nil, err
	}
	if setPrimary && setAlias {
		same := (valPrimary == nil && valAlias == nil) || (valPrimary != nil && valAlias != nil && valPrimary.Equal(*valAlias))
		if !same {
			return false, nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidAssignment, Message: "role_expires_at and expires_at cannot conflict"}
		}
	}
	if setPrimary {
		return true, valPrimary, nil
	}
	if setAlias {
		return true, valAlias, nil
	}
	return false, nil, nil
}

// revokeUnstoredInvite revokes an invitation whose role could not be stored.
// It is best effort: a failure is logged with the identifiers only.
func (h MembersHandler) revokeUnstoredInvite(c fiber.Ctx, principal Principal, inviteID string) {
	if inviteID == "" {
		return
	}
	var result struct {
		Status string `json:"status"`
	}
	if err := h.gatewayCall(c, http.MethodDelete, orgInvitesPath(principal.OrgID, inviteID), nil, &result); err != nil {
		h.logger().WarnContext(c.Context(), "invitation not revoked after its role failed to store",
			"org_id", principal.OrgID.String(), "invite_id", inviteID, "error", err.Error())
	}
}

// acceptURL is the accept_url sent to Orbit Auth, or "" when no tenant URL
// template is configured.
func (h MembersHandler) acceptURL() string {
	if h.TenantURLTemplate == "" {
		return ""
	}
	return h.TenantURLTemplate + "/invite"
}

func (h MembersHandler) logger() *slog.Logger {
	if h.Logger != nil {
		return h.Logger
	}
	return slog.Default()
}

// setTier changes one member's organization tier.
func (h MembersHandler) setTier(c fiber.Ctx) error {
	principal, subject, err := memberTarget(c)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	var request struct {
		Tier string `json:"tier"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidTier, "tier is required")
	}
	tier, err := memberTier(request.Tier)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	var result struct {
		Membership gatewayMembership `json:"membership"`
	}
	if err := h.gatewayCall(c, http.MethodPut, orgMembersPath(principal.OrgID, subject, "role"), map[string]string{"role": tier}, &result); err != nil {
		return middleware.RespondFailure(c, err)
	}
	return c.JSON(fiber.Map{"subject": subject, "tier": result.Membership.Role, "status": result.Membership.Status})
}

// suspend suspends one membership without deleting it.
func (h MembersHandler) suspend(c fiber.Ctx) error {
	return h.transitionMemberLifecycle(
		c,
		http.MethodPost,
		func(orgID uuid.UUID, subject string) string { return orgMembersPath(orgID, subject, "suspend") },
		AuditActionMemberSuspended,
		false,
	)
}

// reactivate lifts a suspension. The gateway owns the rules and answers the
// membership, as for suspend.
func (h MembersHandler) reactivate(c fiber.Ctx) error {
	principal, subject, err := memberTarget(c)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := h.requireMemberSuspensionDelegation(c, subject, false); err != nil {
		return middleware.RespondFailure(c, err)
	}
	var result struct {
		Status string `json:"status"`
	}
	if err := h.gatewayCall(c, http.MethodPost, orgMembersPath(principal.OrgID, subject, "reactivate"), nil, &result); err != nil {
		return middleware.RespondFailure(c, err)
	}
	return c.JSON(fiber.Map{"subject": subject, "status": result.Status})
}

func parseOptionalLifecycleReason(c fiber.Ctx, allowQuery bool) (string, error) {
	rawBody := strings.TrimSpace(string(c.Body()))
	var reason string
	if rawBody != "" {
		var body struct {
			Reason string `json:"reason"`
		}
		if err := json.Unmarshal([]byte(rawBody), &body); err != nil {
			return "", apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid JSON request body")
		}
		reason = body.Reason
	}
	if strings.TrimSpace(reason) == "" && allowQuery {
		reason = c.Query("reason")
	}
	return normalizeAuditReason(reason, false)
}

func (h MembersHandler) transitionMemberLifecycle(
	c fiber.Ctx,
	method string,
	pathFn func(uuid.UUID, string) string,
	auditAction string,
	allowReasonQuery bool,
) error {
	principal, subject, err := memberTarget(c)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	reason, err := parseOptionalLifecycleReason(c, allowReasonQuery)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := h.requireMemberSuspensionDelegation(c, subject, true); err != nil {
		return middleware.RespondFailure(c, err)
	}
	openItems, err := collectOffboardingChecklist(c.Context(), subject, h.Parties, h.Offboarding)
	if err != nil {
		return middleware.RespondFailure(c, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to collect member offboarding items"))
	}
	var result struct {
		Status string `json:"status"`
	}
	if err := h.gatewayCall(c, method, pathFn(principal.OrgID, subject), nil, &result); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if auditStore, ok := h.Store.(MemberAuditStore); ok {
		if err := auditStore.RecordMemberLifecycleAudit(
			c.Context(),
			principal.Subject,
			auditAction,
			subject,
			map[string]any{
				"subject":    subject,
				"status":     result.Status,
				"open_items": openItems,
			},
			reason,
		); err != nil {
			return middleware.RespondFailure(c, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to record member lifecycle audit"))
		}
	}
	return c.JSON(fiber.Map{"subject": subject, "status": result.Status})
}

func (h MembersHandler) requireMemberSuspensionDelegation(c fiber.Ctx, subject string, checkLastOwner bool) error {
	return h.repo().requireMemberSuspensionDelegation(c, subject, checkLastOwner)
}

func (r Repository) requireMemberSuspensionDelegation(c fiber.Ctx, subject string, checkLastOwner bool) error {
	ctx := c.Context()
	allSites, allowedSites, err := AllowedSites(ctx, PermIAMMembersSuspend)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check suspension permission")
	}
	if !allSites && len(allowedSites) == 0 {
		return forbiddenFixable("insufficient permission to suspend members", []string{"owner", "admin"})
	}

	targetAssignments, err := r.Store.ListRoleAssignmentEntries(ctx, subject)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load member assignments")
	}
	if checkLastOwner && hasOrgWideOwnerEntry(targetAssignments) {
		if guard, ok := r.Store.(interface {
			CheckNotLastOwner(context.Context, string) error
		}); ok {
			if err := guard.CheckNotLastOwner(ctx, subject); err != nil {
				if errors.Is(err, ErrLastOwner) {
					return &middleware.Failure{Status: fiber.StatusConflict, Code: apierr.LastOwner, Message: "at least one owner must remain assigned"}
				}
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check owner guard")
			}
		}
	}
	if len(targetAssignments) == 0 {
		if !allSites {
			return forbiddenFixable("site managers can only suspend members assigned within their site", []string{"owner", "admin"})
		}
		return nil
	}
	roles, err := r.Store.ListRoleDefinitions(ctx)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	for _, entry := range targetAssignments {
		var entryScopes []authorization.Scope
		if entry.ScopeType != "" {
			entryScopes = []authorization.Scope{{Type: entry.ScopeType, ID: entry.ScopeID}}
		}
		canSuspend, err := ContextHasPermission(ctx, PermIAMMembersSuspend, entryScopes...)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check suspension permission")
		}
		if !canSuspend {
			return forbiddenFixable("insufficient permission to suspend member on this scope", []string{"owner", "admin"})
		}
		canManage, err := ContextHasPermission(ctx, PermIAMAssignmentsManage, entryScopes...)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check suspension permission")
		}
		if !canManage {
			return forbiddenFixable("insufficient permission to manage member on this scope", []string{"owner", "admin"})
		}
		if err := r.requireCanGrant(c, roles, entry.Role, entry.ScopeType, entry.ScopeID); err != nil {
			return err
		}
		if err := requirePrivilegedGrant(c, roles, entry.Role); err != nil {
			return err
		}
	}
	return nil
}

// remove deletes one membership. Falak role grants of the member are revoked by
// the provisioning consumer of auth.membership.removed.
func (h MembersHandler) remove(c fiber.Ctx) error {
	return h.transitionMemberLifecycle(
		c,
		http.MethodDelete,
		func(orgID uuid.UUID, subject string) string { return orgMembersPath(orgID, subject) },
		AuditActionMemberRemoved,
		true,
	)
}

// gatewayCall sends one authorized request to Orbit Auth and decodes a 2xx body
// into out when out is not nil. A 4xx keeps its status and the gateway's message;
// any other failure is a 502 that carries no gateway detail. Bodies are never
// logged, because an invitation response carries a token.
func (h MembersHandler) gatewayCall(c fiber.Ctx, method, path string, payload, out any) error {
	return gatewayJSON(c, h.Client, h.GatewayURL, method, path, payload, out)
}

// gatewayJSON is gatewayCall for any holder of the gateway URL and client. It
// forwards the caller's access token, so Orbit Auth decides what the caller may read.
func gatewayJSON(c fiber.Ctx, client *http.Client, gatewayURL, method, path string, payload, out any) error {
	var body []byte
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to prepare Orbit Auth request")
		}
		body = encoded
	}
	response, err := gatewayRequest(c, client, gatewayURL, method, path, body, true)
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return gatewayFailure(response.StatusCode, raw)
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "invalid Orbit Auth response")
		}
	}
	return nil
}

// gatewayFailure maps an Orbit Auth error status onto the same status for the
// caller, with the gateway's message: a 403 keeps the refusal, a 409 keeps the
// conflict such as the last owner. Every 5xx becomes 502.
func gatewayFailure(status int, raw []byte) error {
	if status < 400 || status >= 500 {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	var upstream struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	_ = json.Unmarshal(raw, &upstream)
	message := strings.TrimSpace(upstream.Error)
	if message == "" {
		switch status {
		case http.StatusUnauthorized:
			message = "authentication failed"
		case http.StatusForbidden:
			message = "insufficient access"
		case http.StatusNotFound:
			message = "member not found"
		case http.StatusConflict:
			message = "conflict"
		default:
			message = "request rejected"
		}
	}
	return apierr.New(status, gatewayCode(status, strings.TrimSpace(upstream.Code), message), message)
}

// upstreamCodes maps the Orbit Auth codes Falak's web already branches on onto
// the catalog. Any other upstream code is not forwarded.
var upstreamCodes = map[string]apierr.Code{
	"last_owner":      apierr.LastOwner,
	"invalid_tier":    apierr.InvalidTier,
	"invalid_contact": apierr.InvalidContact,
}

// gatewayCode picks the catalog code for an Orbit Auth refusal. A known upstream
// code maps to its catalog code. Otherwise an expired invitation (a 410, or a
// message that says expired) is invite_expired, and a 403 whose message names
// the owner is not_owner. Anything else is the generic code for the status.
func gatewayCode(status int, upstreamCode, message string) apierr.Code {
	if code, ok := upstreamCodes[upstreamCode]; ok {
		return code
	}
	reason := strings.ToLower(message)
	switch {
	case status == http.StatusGone || strings.Contains(reason, "expired"):
		return apierr.InviteExpired
	case status == http.StatusForbidden && strings.Contains(reason, "owner"):
		return apierr.NotOwner
	case status == http.StatusConflict && strings.Contains(reason, "owner"):
		return apierr.LastOwner
	}
	return apierr.FromStatus(status)
}

// memberPrincipal returns the principal the authentication middleware stored.
func memberPrincipal(c fiber.Ctx) (Principal, error) {
	principal, ok := c.Locals("principal").(Principal)
	if !ok || principal.OrgID == uuid.Nil {
		return Principal{}, &middleware.Failure{Status: fiber.StatusUnauthorized, Code: apierr.AuthenticationRequired, Message: "authentication required"}
	}
	return principal, nil
}

// memberTarget returns the principal and the validated subject path parameter.
func memberTarget(c fiber.Ctx) (Principal, string, error) {
	principal, err := memberPrincipal(c)
	if err != nil {
		return Principal{}, "", err
	}
	subject := strings.TrimSpace(c.Params("subject"))
	if subject == "" || len(subject) > maxSubjectLen {
		return Principal{}, "", &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidSubject, Message: "invalid subject"}
	}
	return principal, subject, nil
}

// orgMembersPath is the gateway path of one organization's members.
func orgMembersPath(orgID uuid.UUID, parts ...string) string {
	return orgPath(orgID, "members", parts...)
}

// orgInvitesPath is the gateway path of one organization's invitations.
func orgInvitesPath(orgID uuid.UUID, parts ...string) string {
	return orgPath(orgID, "invites", parts...)
}

func orgPath(orgID uuid.UUID, collection string, parts ...string) string {
	path := "/api/v1/orgs/" + url.PathEscape(orgID.String()) + "/" + collection
	for _, part := range parts {
		path += "/" + url.PathEscape(part)
	}
	return path
}

// memberTier accepts the three organization tiers Orbit Auth defines.
func memberTier(raw string) (string, error) {
	tier := strings.TrimSpace(raw)
	switch tier {
	case tierOwner, tierAdmin, tierMember:
		return tier, nil
	default:
		return "", &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidTier, Message: "tier must be owner, admin or member"}
	}
}

// memberSearchTerm returns the escaped LIKE fragment for q. The escapes keep a
// % or _ typed by the user literal.
func memberSearchTerm(raw string) (string, error) {
	term := strings.TrimSpace(raw)
	if len([]rune(term)) > maxMemberSearch {
		return "", &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidQuery, Message: "q must be at most 200 characters"}
	}
	if term == "" {
		return "", nil
	}
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(term), nil
}

// memberSubjects returns the distinct non-empty subjects in membership order.
func memberSubjects(memberships []gatewayMembership) []string {
	seen := make(map[string]bool, len(memberships))
	subjects := make([]string, 0, len(memberships))
	for _, membership := range memberships {
		subject := strings.TrimSpace(membership.UserID)
		if subject == "" || seen[subject] {
			continue
		}
		seen[subject] = true
		subjects = append(subjects, subject)
	}
	return subjects
}

func joinMember(membership gatewayMembership, subject, name string, contact MemberContact, grants []AssignmentEntry, roleNames map[string]string) Member {
	roles := make([]MemberRole, 0, len(grants))
	for _, grant := range grants {
		role := MemberRole{
			Key:                 grant.Role,
			Name:                roleNames[grant.Role],
			ExpiresAt:           grant.ExpiresAt,
			MaxAmountMinorUnits: grant.MaxAmountMinorUnits,
			MaxAmountSource:     grant.MaxAmountSource,
		}
		if role.Name == "" {
			role.Name = grant.Role
		}
		if grant.ScopeType != "" {
			role.Scope = &AssignmentScope{Type: grant.ScopeType, ID: grant.ScopeID}
		}
		roles = append(roles, role)
	}
	return Member{
		Subject:     subject,
		DisplayName: name,
		Phone:       optionalText(contact.Phone),
		Email:       optionalText(contact.Email),
		Tier:        membership.Role,
		Status:      membership.Status,
		JoinedAt:    membership.CreatedAt,
		Roles:       roles,
	}
}

// optionalText returns a pointer to value, or nil when value is empty.
func optionalText(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// sortMembers orders owners, then admins, then members, then by display name
// with unnamed members last, then by subject.
func sortMembers(members []Member) {
	rank := func(tier string) int {
		switch tier {
		case tierOwner:
			return 0
		case tierAdmin:
			return 1
		case tierMember:
			return 2
		default:
			return 3
		}
	}
	sort.SliceStable(members, func(i, j int) bool {
		a, b := members[i], members[j]
		if rank(a.Tier) != rank(b.Tier) {
			return rank(a.Tier) < rank(b.Tier)
		}
		nameA, nameB := strings.ToLower(a.DisplayName), strings.ToLower(b.DisplayName)
		if (nameA == "") != (nameB == "") {
			return nameB == ""
		}
		if nameA != nameB {
			return nameA < nameB
		}
		return a.Subject < b.Subject
	})
}

func memberInviteFrom(invite gatewayInvite) MemberInvite {
	return MemberInvite{
		ID:         invite.ID,
		Email:      invite.Email,
		Phone:      invite.Phone,
		Tier:       invite.Role,
		Status:     invite.Status,
		InviterID:  invite.InviterID,
		ExpiresAt:  invite.ExpiresAt,
		AcceptedAt: invite.AcceptedAt,
		CreatedAt:  invite.CreatedAt,
	}
}
