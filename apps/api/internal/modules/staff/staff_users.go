package staff

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// Orbit Auth staff account routes. Accounts belong to Orbit Auth; Falak relays each
// call with the caller's own staff bearer token. Account bodies carry identifiers
// (email, mobile, username) and are never logged. Every answer is no-store.

const (
	gatewayStaffUsersPath       = "/api/v1/staff/users"
	gatewayStaffAuditEventsPath = "/api/v1/staff/audit-events"
	maxUserQueryRunes           = 200
	maxUserReasonRunes          = 500
	defaultUserPageSize         = 25
	maxUserPageSize             = 100
)

// userStatusFilters are the account states the status query parameter accepts.
var userStatusFilters = []string{"active", "disabled", "signup_pending"}

// StaffUserDTO is one account as the console shows it. Optional strings are
// omitted when absent.
type StaffUserDTO struct {
	ID              string `json:"id"`
	Email           string `json:"email,omitempty"`
	Mobile          string `json:"mobile,omitempty"`
	Username        string `json:"username,omitempty"`
	DisplayName     string `json:"display_name,omitempty"`
	Status          string `json:"status"`
	EmailVerified   bool   `json:"email_verified"`
	MobileVerified  bool   `json:"mobile_verified"`
	HasPassword     bool   `json:"has_password"`
	GoogleLinked    bool   `json:"google_linked"`
	CreatedAt       string `json:"created_at"`
	LastLoginAt     string `json:"last_login_at,omitempty"`
	DisabledAt      string `json:"disabled_at,omitempty"`
	DisabledReason  string `json:"disabled_reason,omitempty"`
	MembershipCount int64  `json:"membership_count"`
}

// StaffUserMembershipDTO is one organization membership of an account. The org name
// and slug come from the Falak tenant record when Falak knows the organization;
// an unknown organization shows its Orbit Auth name, or its id without one.
type StaffUserMembershipDTO struct {
	OrgID     string `json:"org_id"`
	OrgName   string `json:"org_name"`
	OrgSlug   string `json:"org_slug"`
	OrgStatus string `json:"org_status"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	JoinedAt  string `json:"joined_at"`
}

// StaffUserDetailDTO is one account with its organization memberships.
type StaffUserDetailDTO struct {
	User        StaffUserDTO             `json:"user"`
	Memberships []StaffUserMembershipDTO `json:"memberships"`
}

// StaffUserPageDTO is one page of accounts. An empty next_page_token ends the list.
type StaffUserPageDTO struct {
	Users         []StaffUserDTO `json:"users"`
	NextPageToken string         `json:"next_page_token"`
}

// StaffUserEventDTO is one account audit row. Details is the JSON object the upstream
// stored; anything else answers {}.
type StaffUserEventDTO struct {
	ID            int64           `json:"id"`
	OccurredAt    string          `json:"occurred_at"`
	Action        string          `json:"action"`
	ActorKind     string          `json:"actor_kind"`
	ActorID       string          `json:"actor_id,omitempty"`
	OrgID         string          `json:"org_id,omitempty"`
	SubjectUserID string          `json:"subject_user_id,omitempty"`
	InviteID      string          `json:"invite_id,omitempty"`
	Reason        string          `json:"reason,omitempty"`
	Details       json.RawMessage `json:"details"`
}

// StaffUserEventPageDTO is one page of account audit rows.
type StaffUserEventPageDTO struct {
	Events        []StaffUserEventDTO `json:"events"`
	NextPageToken string              `json:"next_page_token"`
}

// StaffUserReasonRequest is the body of an account state change. The reason is audited.
type StaffUserReasonRequest struct {
	Reason string `json:"reason"`
}

// listUsers pages through the accounts. q, status and page_token pass through to Orbit Auth.
func (h Handler) listUsers(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	query := strings.TrimSpace(c.Query("q"))
	if utf8.RuneCountInString(query) > maxUserQueryRunes {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidFilter, "q must be at most 200 characters")
	}
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && !slices.Contains(userStatusFilters, status) {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidFilter, "status must be one of active, disabled, signup_pending")
	}
	pageSize, err := userPageSize(c.Query("page_size"))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	values := url.Values{}
	values.Set("page_size", strconv.Itoa(pageSize))
	if query != "" {
		values.Set("q", query)
	}
	if status != "" {
		values.Set("status", status)
	}
	if token := strings.TrimSpace(c.Query("page_token")); token != "" {
		values.Set("page_token", token)
	}

	var page StaffUserPageDTO
	if err := h.gatewayCallMapped(c, http.MethodGet, gatewayStaffUsersPath+"?"+values.Encode(), nil, &page, userReadFailure); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if page.Users == nil {
		page.Users = []StaffUserDTO{}
	}
	return c.JSON(page)
}

// getUser answers one account with its memberships joined to the Falak tenant records.
func (h Handler) getUser(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid user UUID")
	}
	var detail StaffUserDetailDTO
	if err := h.gatewayCallMapped(c, http.MethodGet, userPath(userID), nil, &detail, userReadFailure); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if detail.Memberships == nil {
		detail.Memberships = []StaffUserMembershipDTO{}
	}
	for i, membership := range detail.Memberships {
		detail.Memberships[i] = h.joinMembership(c.Context(), membership)
	}
	return c.JSON(detail)
}

// listUserEvents answers the audit rows of one account.
func (h Handler) listUserEvents(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid user UUID")
	}
	pageSize, err := userPageSize(c.Query("page_size"))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	values := url.Values{}
	values.Set("user_id", userID.String())
	values.Set("page_size", strconv.Itoa(pageSize))
	if token := strings.TrimSpace(c.Query("page_token")); token != "" {
		values.Set("page_token", token)
	}

	var page StaffUserEventPageDTO
	if err := h.gatewayCallMapped(c, http.MethodGet, gatewayStaffAuditEventsPath+"?"+values.Encode(), nil, &page, userReadFailure); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if page.Events == nil {
		page.Events = []StaffUserEventDTO{}
	}
	return c.JSON(page)
}

// disableUser blocks an account: it is signed out everywhere and cannot sign in
// until it is enabled. Its memberships are kept.
func (h Handler) disableUser(c fiber.Ctx) error {
	return h.changeUserState(c, "disable")
}

// enableUser lets a disabled account sign in again.
func (h Handler) enableUser(c fiber.Ctx) error {
	return h.changeUserState(c, "enable")
}

// changeUserState runs one account state change with the audited reason and answers
// the account as it is afterwards.
func (h Handler) changeUserState(c fiber.Ctx, action string) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid user UUID")
	}
	var req StaffUserReasonRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	reason, err := validateUserReason(req.Reason)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}

	var user StaffUserDTO
	if err := h.gatewayCallMapped(c, http.MethodPost, userPath(userID)+"/"+action, StaffUserReasonRequest{Reason: reason}, &user, userStateFailure); err != nil {
		return middleware.RespondFailure(c, err)
	}
	return c.JSON(user)
}

// joinMembership sets the org name and slug from the Falak tenant record. An
// organization Falak does not know keeps the name Orbit Auth gave it, or its id
// when it has none, and has no slug: only a Falak tenant has a console page.
func (h Handler) joinMembership(ctx context.Context, membership StaffUserMembershipDTO) StaffUserMembershipDTO {
	orgID, err := uuid.Parse(membership.OrgID)
	if err == nil {
		if org, err := h.Store.GetOrg(ctx, orgID); err == nil {
			membership.OrgName = org.Name
			membership.OrgSlug = org.Slug
			return membership
		}
	}
	if strings.TrimSpace(membership.OrgName) == "" {
		membership.OrgName = membership.OrgID
	}
	membership.OrgSlug = ""
	return membership
}

// userPageSize reads the optional page_size query value. Empty means the default;
// anything that is not an integer from 1 to 100 is refused.
func userPageSize(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultUserPageSize, nil
	}
	size, err := strconv.Atoi(raw)
	if err != nil || size < 1 || size > maxUserPageSize {
		return 0, apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, "page_size must be an integer from 1 to 100")
	}
	return size, nil
}

// validateUserReason trims the audited reason: at least 3 and at most 500 characters.
func validateUserReason(raw string) (string, error) {
	reason, err := entitlements.ValidateReason(raw)
	if err != nil {
		return "", apierr.New(fiber.StatusBadRequest, apierr.ReasonRequired, "reason of at least 3 characters is required")
	}
	if utf8.RuneCountInString(reason) > maxUserReasonRunes {
		return "", apierr.New(fiber.StatusBadRequest, apierr.InvalidReason, "reason must be at most 500 characters")
	}
	return reason, nil
}

func userPath(userID uuid.UUID) string {
	return gatewayStaffUsersPath + "/" + userID.String()
}

// gatewayErrorMessage returns the message of the gateway's JSON error, or "".
func gatewayErrorMessage(raw []byte) string {
	var upstream struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(raw, &upstream)
	return strings.TrimSpace(upstream.Error)
}

// userReadFailure maps a non-2xx account answer. A 404 with a JSON error is an
// unknown account; a 404 without one keeps the gatewayFailure meaning (routes not registered).
func userReadFailure(status int, raw []byte) error {
	if status == http.StatusNotFound && gatewayErrorMessage(raw) != "" {
		return apierr.New(fiber.StatusNotFound, apierr.UserNotFound, "user does not exist")
	}
	return gatewayFailure(status, raw)
}

// userStateFailure maps a non-2xx answer of an account state change. Orbit Auth
// answers 409 when the account cannot take the change (for example a pending
// sign-up) and 400 when it refuses the request; both answer user_state_conflict.
func userStateFailure(status int, raw []byte) error {
	if status == http.StatusBadRequest || status == http.StatusConflict {
		return apierr.New(fiber.StatusConflict, apierr.UserStateConflict,
			messageOr(gatewayErrorMessage(raw), "account state does not allow this change"))
	}
	return userReadFailure(status, raw)
}
