package identity

import (
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// Organization membership belongs to Orbit Auth. Falak does not keep a copy
// that a grant could rely on: a member who never opened Falak has no row here
// yet, so a role grant asks Orbit Auth whether the subject is an active member.

// MembershipPort answers whether a subject holds an active membership in an
// organization. The caller's own access token authorizes the lookup, as it does
// for the member routes.
type MembershipPort interface {
	ActiveMember(c fiber.Ctx, orgID uuid.UUID, subject string) (bool, error)
}

// GatewayMembership is the HTTP adapter of MembershipPort. It reads the member
// list of the organization from the Orbit Auth gateway and searches it for the
// subject. The gateway has no single-member route and the list is not paginated.
type GatewayMembership struct {
	GatewayURL string
	Client     *http.Client
}

// ActiveMember reports whether the gateway lists subject as an active member of
// orgID. Any other status (suspended, invited) and an absent subject are false.
func (g GatewayMembership) ActiveMember(c fiber.Ctx, orgID uuid.UUID, subject string) (bool, error) {
	var listing struct {
		Members []gatewayMembership `json:"members"`
	}
	if err := gatewayJSON(c, g.Client, g.GatewayURL, http.MethodGet, orgMembersPath(orgID), nil, &listing); err != nil {
		return false, err
	}
	for _, membership := range listing.Members {
		if strings.TrimSpace(membership.UserID) == subject && membership.Status == MembershipActive {
			return true, nil
		}
	}
	return false, nil
}

// requireActiveMember refuses a grant to a subject that is not an active member
// of the caller's organization. A nil port refuses every grant: a missing
// membership check must never widen access.
func (r Repository) requireActiveMember(c fiber.Ctx, subject string) error {
	if r.Members == nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "membership check is not configured")
	}
	principal, err := memberPrincipal(c)
	if err != nil {
		return err
	}
	active, err := r.Members.ActiveMember(c, principal.OrgID, subject)
	if err != nil {
		return err
	}
	if !active {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidSubject, "subject must be an active member of this organization")
	}
	return nil
}
