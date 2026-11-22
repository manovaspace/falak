package identity

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
)

// Invitation seats. An invitation takes a seat when it is accepted, so the plan
// seat limit counts the subjects that hold a role plus the open invitations
// (pending and not past their expiry). Two checks use this file:
//
//   - create: the open invitations are counted with the roles (members.go).
//   - accept: only the roles are counted (a seat is needed for the one subject
//     accepting), under WithSeatLock of the invitation's organization.
//
// The invitation token only ever travels in a request body. It is never logged
// and never part of an error message.

// inviteSeatOrg asks the gateway's public preview which organization a token
// belongs to. checked is false when the gateway refuses the token (a 4xx): the
// caller forwards the request, and the gateway answers the refusal itself. A
// 5xx, a transport failure or an answer without a usable organization returns
// errInvitePreviewUnavailable. The organization comes from org_id; when the
// answer has none, from org_slug through the tenant lookup.
func inviteSeatOrg(c fiber.Ctx, client *http.Client, gatewayURL string, tenants TenantLookup, token string) (org uuid.UUID, checked bool, err error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return uuid.Nil, false, nil
	}
	body, err := json.Marshal(map[string]string{"token": token})
	if err != nil {
		return uuid.Nil, false, errInvitePreviewUnavailable
	}
	response, err := gatewayRequest(c, client, gatewayURL, http.MethodPost, invitePreviewPath, body, false)
	if err != nil {
		return uuid.Nil, false, errInvitePreviewUnavailable
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(response.Body, inviteUpstreamMaxBody))
	if err != nil {
		return uuid.Nil, false, errInvitePreviewUnavailable
	}
	switch {
	case response.StatusCode >= 200 && response.StatusCode < 300:
	case response.StatusCode >= 400 && response.StatusCode < 500:
		return uuid.Nil, false, nil
	default:
		return uuid.Nil, false, errInvitePreviewUnavailable
	}
	var preview struct {
		OrgID   string `json:"org_id"`
		OrgSlug string `json:"org_slug"`
	}
	if err := json.Unmarshal(raw, &preview); err != nil {
		return uuid.Nil, false, errInvitePreviewUnavailable
	}
	if id, err := uuid.Parse(strings.TrimSpace(preview.OrgID)); err == nil && id != uuid.Nil {
		return id, true, nil
	}
	slug := strings.ToLower(strings.TrimSpace(preview.OrgSlug))
	if slug == "" || tenants == nil {
		return uuid.Nil, false, errInvitePreviewUnavailable
	}
	tenant, err := tenants(c.Context(), slug)
	if err != nil || tenant.OrgID == uuid.Nil {
		return uuid.Nil, false, errInvitePreviewUnavailable
	}
	return tenant.OrgID, true, nil
}

// errInvitePreviewUnavailable is returned when the seat check cannot learn the
// organization of a token. The caller answers 502 and never admits the accept.
var errInvitePreviewUnavailable = errors.New("invitation preview is unavailable")

// seatFailure maps an error from a seat check onto the refusal to answer. A
// plan refusal is workspace_full; a busy seat lock or an expired section is 503;
// any other failure is a 500 with no detail. A refusal that already carries a
// code passes through unchanged. The create path answers a plan refusal itself
// (plan_limit_reached) before it calls this.
func seatFailure(err error) error {
	var failure *apierr.Failure
	if errors.As(err, &failure) {
		return failure
	}
	var limit *planlimits.LimitError
	if errors.As(err, &limit) {
		return apierr.New(fiber.StatusForbidden, apierr.WorkspaceFull, "the workspace is full")
	}
	if errors.Is(err, errSeatLockBusy) || errors.Is(err, context.DeadlineExceeded) {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "the workspace is busy; try again")
	}
	return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check the workspace seats")
}

// openInviteSeats counts the open invitations that would take a seat: pending and
// not past their expiry. The invitation a new one for the same contact replaces
// is left out, because the gateway withdraws it. email and phone are the trimmed
// contact of the new invitation; exactly one is set.
func openInviteSeats(invites []gatewayInvite, email, phone string, now time.Time) int64 {
	var open int64
	for _, invite := range invites {
		if inviteStatusAt(invite, now) != inviteStatusPending {
			continue
		}
		if email != "" && strings.EqualFold(strings.TrimSpace(invite.Email), email) {
			continue
		}
		if phone != "" && strings.TrimSpace(invite.Phone) == phone {
			continue
		}
		open++
	}
	return open
}

const (
	inviteStatusPending = "pending"
	inviteStatusExpired = "expired"
)

// inviteStatusAt is the status an invitation has at now. The gateway answers
// expired itself; a pending invitation whose expires_at is in the past is
// reported as expired too. An expiry that does not parse leaves it pending.
func inviteStatusAt(invite gatewayInvite, now time.Time) string {
	if invite.Status == inviteStatusExpired {
		return inviteStatusExpired
	}
	if invite.Status != inviteStatusPending {
		return invite.Status
	}
	expires, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(invite.ExpiresAt))
	if err == nil && expires.Before(now) {
		return inviteStatusExpired
	}
	return inviteStatusPending
}
