package staff

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

// TenantStore provisions a tenant that the console creates and writes the staff
// audit rows of the tenant. StoreAdapter implements it.
type TenantStore interface {
	// ProvisionTenant provisions the organization with its name and slug and
	// reports whether this call created the provisioning row.
	ProvisionTenant(ctx context.Context, orgID uuid.UUID, name, slug string) (bool, error)
	// RecordStaffAudit writes one platform audit row for a staff action.
	RecordStaffAudit(ctx context.Context, orgID uuid.UUID, entry iamaudit.Entry) error
}

// CreateTenantRequest creates a tenant organization and invites its first owner.
type CreateTenantRequest struct {
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	OwnerPhone     string `json:"owner_phone"`
	OwnerEmail     string `json:"owner_email"`
	PlanKey        string `json:"plan_key"`
	IdempotencyKey string `json:"idempotency_key"`
	Reason         string `json:"reason"`
}

// OwnerInviteRequest invites an owner to an existing tenant.
type OwnerInviteRequest struct {
	OwnerPhone string `json:"owner_phone"`
	OwnerEmail string `json:"owner_email"`
	Reason     string `json:"reason"`
}

// OwnerInviteDTO is an owner invitation. The contact is the one the staff member
// entered; a pending invitation shows it masked instead.
type OwnerInviteDTO struct {
	ID        string `json:"id"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`
	ExpiresAt string `json:"expires_at"`
}

// CreateTenantResponse is the answer of a tenant creation. Exactly one of
// invite_url and invite_token is set when the gateway returned a phone token.
// Domain tells whether the tenant host was registered; a failed registration
// does not fail the creation, and the retry route registers the host again.
type CreateTenantResponse struct {
	Tenant      TenantDetailDTO `json:"tenant"`
	OwnerInvite OwnerInviteDTO  `json:"owner_invite"`
	InviteURL   string          `json:"invite_url,omitempty"`
	InviteToken string          `json:"invite_token,omitempty"`
	Domain      DomainStatusDTO `json:"domain"`
}

// DomainStatusDTO is the registration state of a tenant host on the edge hosting
// provider. Status is registered, failed or skipped. A failed status carries a
// stable error_code. Skipped means the provider is not configured for this
// environment, for example in development.
type DomainStatusDTO struct {
	Host      string `json:"host,omitempty"`
	Status    string `json:"status"`
	ErrorCode string `json:"error_code,omitempty"`
}

// RetryTenantDomainRequest is the payload of a domain registration retry.
type RetryTenantDomainRequest struct {
	Reason string `json:"reason"`
}

// TenantDomainResponse is the answer of a domain registration retry.
type TenantDomainResponse struct {
	Domain DomainStatusDTO `json:"domain"`
}

// OwnerInviteResponse is the answer of an owner invitation.
type OwnerInviteResponse struct {
	OwnerInvite OwnerInviteDTO `json:"owner_invite"`
	InviteURL   string         `json:"invite_url,omitempty"`
	InviteToken string         `json:"invite_token,omitempty"`
}

// TenantOwnerDTO is one owner or admin of a tenant.
type TenantOwnerDTO struct {
	Subject  string `json:"subject"`
	Tier     string `json:"tier"`
	Status   string `json:"status"`
	JoinedAt string `json:"joined_at"`
}

// PendingOwnerInviteDTO is one pending owner or admin invitation of a tenant. The contact is masked.
type PendingOwnerInviteDTO struct {
	ID            string `json:"id"`
	Channel       string `json:"channel"`
	ContactMasked string `json:"contact_masked"`
	Role          string `json:"role"`
	ExpiresAt     string `json:"expires_at"`
}

// TenantOwnersResponse lists a tenant's owners and admins and their pending invitations.
type TenantOwnersResponse struct {
	Members        []TenantOwnerDTO        `json:"members"`
	PendingInvites []PendingOwnerInviteDTO `json:"pending_invites"`
}

const (
	maxTenantNameRunes = 200
	maxOwnerPhone      = 32
	maxOwnerEmail      = 320
)

// Domain status values of DomainStatusDTO.
const (
	domainRegistered = "registered"
	domainFailed     = "failed"
	domainSkipped    = "skipped"
)

// createTenant provisions a tenant organization through Orbit Auth, then sets up
// its Falak defaults, plan and audit rows, and answers with its first owner invitation.
// A retry with the same idempotency_key is safe: Orbit Auth answers the same
// organization, and provisioning and the subscription write are idempotent.
func (h Handler) createTenant(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	var req CreateTenantRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.NameRequired, "name is required")
	}
	if utf8.RuneCountInString(name) > maxTenantNameRunes {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidName, "name must be at most 200 characters")
	}
	phone, email, err := ownerContact(req.OwnerPhone, req.OwnerEmail)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	idempotencyKey, err := parseIdempotencyKey(req.IdempotencyKey)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	reason, err := entitlements.ValidateReason(req.Reason)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ReasonRequired, "reason of at least 3 characters is required")
	}
	planKey := strings.TrimSpace(req.PlanKey)
	if planKey != "" {
		if err := h.checkPlanActive(c, planKey); err != nil {
			return middleware.RespondFailure(c, err)
		}
	}
	actor, _ := StaffSubjectFrom(c.Context())

	var provisioned gatewayProvisioned
	if err := h.gatewayCall(c, http.MethodPost, gatewayStaffOrgsPath, gatewayCreateBody{
		Name:           name,
		Slug:           strings.TrimSpace(req.Slug),
		OwnerPhone:     phone,
		OwnerEmail:     email,
		AcceptURL:      h.acceptURL(),
		IdempotencyKey: idempotencyKey,
		Reason:         reason,
	}, &provisioned); err != nil {
		return middleware.RespondFailure(c, err)
	}

	// Orbit Auth has created the organization. Any failure from here on is
	// answered with a code that tells the operator to retry with the same key.
	org := provisioned.Organization
	orgID, err := uuid.Parse(org.ID)
	if err != nil {
		return tenantIncomplete(c, "organization_id", err)
	}
	ctx := c.Context()
	created, err := h.Tenants.ProvisionTenant(ctx, orgID, org.Name, org.Slug)
	if err != nil {
		return tenantIncomplete(c, "provision", err)
	}
	if planKey != "" {
		apply := created
		if !created {
			// A subscription an operator changed since provisioning is not overridden.
			sub, err := h.Store.GetSubscription(ctx, orgID)
			if err != nil {
				return tenantIncomplete(c, "read_subscription", err)
			}
			apply = sub != nil && entitlements.IsDefaultSubscription(*sub)
		}
		if apply {
			if _, err := h.Store.SetSubscription(ctx, orgID, planKey, entitlements.SubscriptionActive, actor, reason); err != nil {
				return tenantIncomplete(c, "set_subscription", err)
			}
		}
	}
	if err := h.Tenants.RecordStaffAudit(ctx, orgID, iamaudit.Entry{
		ActorSubject: actor,
		Action:       iamaudit.ActionStaffTenantCreate,
		TargetType:   "org",
		TargetID:     orgID.String(),
		After:        map[string]any{"name": org.Name, "slug": org.Slug, "plan_key": planKey},
		Reason:       reason,
	}); err != nil {
		return tenantIncomplete(c, "audit_tenant", err)
	}
	if err := h.recordOwnerInviteAudit(ctx, orgID, actor, reason, provisioned.OwnerInvite); err != nil {
		return tenantIncomplete(c, "audit_owner_invite", err)
	}
	detail, err := h.buildTenantDetail(ctx, orgID)
	if err != nil {
		return tenantIncomplete(c, "read_tenant", err)
	}
	domain, domainErr := h.ensureTenantDomain(ctx, org.Slug)
	logDomainFailure(ctx, orgID, domain, domainErr)
	inviteURL, inviteToken := h.inviteLink(org.Slug, provisioned.Token)
	return c.Status(fiber.StatusCreated).JSON(CreateTenantResponse{
		Tenant:      detail,
		OwnerInvite: ownerInviteDTO(provisioned.OwnerInvite),
		InviteURL:   inviteURL,
		InviteToken: inviteToken,
		Domain:      domain,
	})
}

// isOwnerTier reports whether an Orbit Auth organization role is one the console
// lists. Ordinary members and their invitations belong to the tenant, not to staff.
func isOwnerTier(role string) bool {
	return role == "owner" || role == "admin"
}

// listTenantOwners returns the owners and admins of a tenant and its pending
// owner and admin invitations, with masked contacts.
func (h Handler) listTenantOwners(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	orgID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid organization UUID")
	}
	var detail gatewayOrgDetail
	if err := h.gatewayCall(c, http.MethodGet, gatewayOrgPath(orgID), nil, &detail); err != nil {
		return middleware.RespondFailure(c, err)
	}
	response := TenantOwnersResponse{Members: []TenantOwnerDTO{}, PendingInvites: []PendingOwnerInviteDTO{}}
	for _, member := range detail.Members {
		if !isOwnerTier(member.Role) {
			continue
		}
		response.Members = append(response.Members, TenantOwnerDTO{
			Subject:  member.UserID,
			Tier:     member.Role,
			Status:   member.Status,
			JoinedAt: member.JoinedAt,
		})
	}
	for _, invite := range detail.PendingInvites {
		if !isOwnerTier(invite.Role) {
			continue
		}
		channel, contact := inviteChannel(invite)
		response.PendingInvites = append(response.PendingInvites, PendingOwnerInviteDTO{
			ID:            invite.ID,
			Channel:       channel,
			ContactMasked: maskContact(channel, contact),
			Role:          invite.Role,
			ExpiresAt:     invite.ExpiresAt,
		})
	}
	return c.JSON(response)
}

// inviteTenantOwner invites one more owner to an existing tenant.
func (h Handler) inviteTenantOwner(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	orgID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid organization UUID")
	}
	var req OwnerInviteRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	phone, email, err := ownerContact(req.OwnerPhone, req.OwnerEmail)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	reason, err := entitlements.ValidateReason(req.Reason)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ReasonRequired, "reason of at least 3 characters is required")
	}
	// The slug of the invitation link comes from the local record, so an unknown
	// tenant is refused before Orbit Auth is asked to invite anyone.
	org, err := h.Store.GetOrg(c.Context(), orgID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.TenantNotFound, "tenant does not exist")
		}
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load tenant")
	}
	actor, _ := StaffSubjectFrom(c.Context())

	var created gatewayOwnerInvite
	if err := h.gatewayCall(c, http.MethodPost, gatewayOrgPath(orgID)+"/owner-invites", gatewayOwnerInviteBody{
		OwnerPhone: phone,
		OwnerEmail: email,
		AcceptURL:  h.acceptURL(),
		Reason:     reason,
	}, &created); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := h.recordOwnerInviteAudit(c.Context(), orgID, actor, reason, created.Invite); err != nil {
		orbit.Logger().ErrorContext(c.Context(), "staff owner invitation audit failed", "org_id", orgID.String(), "invite_id", created.Invite.ID, "error", err)
		return middleware.RespondError(c, fiber.StatusBadGateway, apierr.TenantProvisionIncomplete,
			"owner invitation was created but its audit record was not written; check the pending invitations before inviting again")
	}
	inviteURL, inviteToken := h.inviteLink(org.Slug, created.Token)
	return c.Status(fiber.StatusCreated).JSON(OwnerInviteResponse{
		OwnerInvite: ownerInviteDTO(created.Invite),
		InviteURL:   inviteURL,
		InviteToken: inviteToken,
	})
}

// checkPlanActive refuses a plan that does not exist or is not active.
func (h Handler) checkPlanActive(c fiber.Ctx, planKey string) error {
	plan, err := h.Store.GetPlan(c.Context(), planKey)
	if errors.Is(err, entitlements.ErrPlanNotFound) {
		return apierr.New(fiber.StatusNotFound, apierr.PlanNotFound, "plan does not exist")
	}
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load plan")
	}
	if !plan.Active {
		return apierr.New(fiber.StatusConflict, apierr.Conflict, "plan is not active")
	}
	return nil
}

// recordOwnerInviteAudit writes the audit row of an owner invitation. The row
// names the invitation and its channel only, never the contact or the token.
func (h Handler) recordOwnerInviteAudit(ctx context.Context, orgID uuid.UUID, actor, reason string, invite gatewayInvite) error {
	channel, _ := inviteChannel(invite)
	return h.Tenants.RecordStaffAudit(ctx, orgID, iamaudit.Entry{
		ActorSubject: actor,
		Action:       iamaudit.ActionStaffOwnerInvite,
		TargetType:   "invite",
		TargetID:     invite.ID,
		After:        map[string]any{"channel": channel},
		Reason:       reason,
	})
}

// inviteLink builds the invitation link of a phone token from the tenant URL
// template, or returns the token itself when no template is configured. An
// answer without a token (an email invitation) carries neither.
func (h Handler) inviteLink(slug, token string) (inviteURL, inviteToken string) {
	if token == "" {
		return "", ""
	}
	if h.TenantURLTemplate == "" {
		return "", token
	}
	return strings.ReplaceAll(h.TenantURLTemplate, "{slug}", slug) + "/invite#" + url.PathEscape(token), ""
}

// ensureTenantDomain registers the tenant host on Vercel. It returns the host's
// status, and the registration error when the status is failed. A failure does
// not roll back the tenant; callers answer with the status.
func (h Handler) ensureTenantDomain(ctx context.Context, slug string) (DomainStatusDTO, error) {
	host, registrable, err := h.tenantDomainHost(slug)
	if err != nil {
		return DomainStatusDTO{Status: domainFailed, ErrorCode: domainErrInvalidHost}, err
	}
	if !registrable || h.Domains == nil {
		return DomainStatusDTO{Host: host, Status: domainSkipped}, nil
	}
	if err := h.Domains.EnsureTenantDomain(ctx, host); err != nil {
		return DomainStatusDTO{Host: host, Status: domainFailed, ErrorCode: domainErrorCode(err)}, err
	}
	return DomainStatusDTO{Host: host, Status: domainRegistered}, nil
}

// currentDomainStatus reads from Vercel whether the tenant host is attached to
// the project. A failed read is answered as failed, never as an error.
func (h Handler) currentDomainStatus(ctx context.Context, orgID uuid.UUID, slug string) DomainStatusDTO {
	host, registrable, err := h.tenantDomainHost(slug)
	if err != nil {
		status := DomainStatusDTO{Status: domainFailed, ErrorCode: domainErrInvalidHost}
		logDomainFailure(ctx, orgID, status, err)
		return status
	}
	if !registrable || h.Domains == nil {
		return DomainStatusDTO{Host: host, Status: domainSkipped}
	}
	attached, err := h.Domains.TenantDomainAttached(ctx, host)
	if err != nil {
		status := DomainStatusDTO{Host: host, Status: domainFailed, ErrorCode: domainErrorCode(err)}
		logDomainFailure(ctx, orgID, status, err)
		return status
	}
	if !attached {
		return DomainStatusDTO{Host: host, Status: domainFailed, ErrorCode: domainErrNotRegistered}
	}
	return DomainStatusDTO{Host: host, Status: domainRegistered}
}

// tenantDomainHost returns the host that TenantURLTemplate gives the slug.
// registrable is false for an empty slug, an empty template and a local host.
func (h Handler) tenantDomainHost(slug string) (host string, registrable bool, err error) {
	if h.TenantURLTemplate == "" || slug == "" {
		return "", false, nil
	}
	parsed, err := url.Parse(strings.ReplaceAll(h.TenantURLTemplate, "{slug}", slug))
	if err != nil {
		return "", false, err
	}
	host = parsed.Hostname()
	if host == "" || host == "localhost" || host == "127.0.0.1" {
		return host, false, nil
	}
	return host, true, nil
}

// logDomainFailure logs a failed registration with its error_code. The Vercel
// detail stays in the log and never reaches a response.
func logDomainFailure(ctx context.Context, orgID uuid.UUID, domain DomainStatusDTO, err error) {
	if err == nil {
		return
	}
	orbit.Logger().ErrorContext(ctx, "tenant domain registration failed", "org_id", orgID.String(), "host", domain.Host, "error_code", domain.ErrorCode, "error", err)
}

// retryTenantDomain registers the tenant host again. A host that is already
// attached is answered as registered, so a repeated retry changes nothing.
// The answer is 200 for every outcome, so the console reads one shape.
func (h Handler) retryTenantDomain(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	orgID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid organization UUID")
	}
	var req RetryTenantDomainRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	reason, err := entitlements.ValidateReason(req.Reason)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ReasonRequired, "reason of at least 3 characters is required")
	}
	org, err := h.Store.GetOrg(c.Context(), orgID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.TenantNotFound, "tenant does not exist")
		}
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load tenant")
	}
	actor, _ := StaffSubjectFrom(c.Context())

	domain, domainErr := h.ensureTenantDomain(c.Context(), org.Slug)
	logDomainFailure(c.Context(), orgID, domain, domainErr)
	if err := h.Tenants.RecordStaffAudit(c.Context(), orgID, iamaudit.Entry{
		ActorSubject: actor,
		Action:       iamaudit.ActionStaffTenantDomainRetry,
		TargetType:   "org",
		TargetID:     orgID.String(),
		After:        map[string]any{"host": domain.Host, "status": domain.Status, "error_code": domain.ErrorCode},
		Reason:       reason,
	}); err != nil {
		return middleware.RespondError(c, fiber.StatusBadGateway, apierr.TenantProvisionIncomplete,
			"The domain step ran, but its audit record was not written. Retry the action.")
	}
	return c.JSON(TenantDomainResponse{Domain: domain})
}

// ownerContact returns the single owner contact of a request. A request names
// exactly one of a phone or an email.
func ownerContact(rawPhone, rawEmail string) (phone, email string, err error) {
	phone = strings.TrimSpace(rawPhone)
	email = strings.TrimSpace(rawEmail)
	if (phone == "") == (email == "") {
		return "", "", apierr.New(fiber.StatusBadRequest, apierr.OwnerContactInvalid, "exactly one of owner_phone or owner_email is required")
	}
	if len(phone) > maxOwnerPhone || len(email) > maxOwnerEmail {
		return "", "", apierr.New(fiber.StatusBadRequest, apierr.OwnerContactInvalid, "owner contact is too long")
	}
	return phone, email, nil
}

// parseIdempotencyKey checks that the key is a UUID and returns its canonical form.
func parseIdempotencyKey(raw string) (string, error) {
	key, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", apierr.New(fiber.StatusBadRequest, apierr.InvalidIdempotencyKey, "idempotency_key must be a UUID")
	}
	return key.String(), nil
}

// tenantIncomplete answers a tenant creation that Orbit Auth accepted but Falak
// did not finish. The retry with the same key completes it. The step and the cause
// are logged; neither holds the owner's contact or the invitation token.
func tenantIncomplete(c fiber.Ctx, step string, cause error) error {
	orbit.Logger().ErrorContext(c.Context(), "staff tenant setup incomplete", "step", step, "error", cause)
	return middleware.RespondError(c, fiber.StatusBadGateway, apierr.TenantProvisionIncomplete,
		"organization was created but its Falak setup did not finish; retry with the same idempotency_key")
}

func gatewayOrgPath(orgID uuid.UUID) string {
	return gatewayStaffOrgsPath + "/" + orgID.String()
}

func ownerInviteDTO(invite gatewayInvite) OwnerInviteDTO {
	return OwnerInviteDTO{ID: invite.ID, Email: invite.Email, Phone: invite.Phone, ExpiresAt: invite.ExpiresAt}
}
