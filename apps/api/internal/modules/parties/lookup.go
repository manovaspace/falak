package parties

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

const (
	lookupDefaultLimit = 20
	lookupMaxLimit     = 50
)

// PartyLookupFilter narrows a name lookup. Search matches display names only.
type PartyLookupFilter struct {
	Search string
	Kind   PartyKind
	Role   PartyRole
	SiteID *uuid.UUID
	// EngagementType keeps parties with an active engagement of this type (hourly or daily).
	// With SiteID set, the engagement must be at that site too.
	EngagementType EngagementType
	Limit          int
}

// PartyLookupRecord is one lookup row: the name and the kind, nothing else.
type PartyLookupRecord struct {
	ID       uuid.UUID
	Name     string
	Kind     PartyKind
	IsActive bool
}

// PartyLookupItem is the only party shape the name lookup returns. It has no
// contact, identifier, payment or engagement field, so a caller who holds only
// parties.names.read cannot read those fields through this route.
type PartyLookupItem struct {
	ID     uuid.UUID   `json:"id"`
	Name   string      `json:"name"`
	Type   PartyKind   `json:"type"`
	Roles  []PartyRole `json:"roles"`
	Status string      `json:"status"`
}

// PartyLookupResponse is the body of GET /api/v1/parties/lookup.
type PartyLookupResponse struct {
	Items []PartyLookupItem `json:"items"`
}

// lookup is GET /api/v1/parties/lookup?q=&type=&role=&site_id=&limit=. It
// returns active parties by name only, so accountants and cashiers can pick a
// party without reading its contact or payment details.
func (h Handler) lookup(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	filter, err := parseLookupFilter(c)
	if err != nil {
		return err
	}
	records, err := h.Store.LookupPartyNames(c.Context(), filter)
	if err != nil {
		return partyError(err)
	}
	ids := make([]uuid.UUID, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.ID)
	}
	roles, err := h.Store.PartyRoles(c.Context(), ids)
	if err != nil {
		return partyError(err)
	}
	items := make([]PartyLookupItem, 0, len(records))
	for _, record := range records {
		partyRoles := roles[record.ID]
		if partyRoles == nil {
			partyRoles = []PartyRole{}
		}
		status := "inactive"
		if record.IsActive {
			status = "active"
		}
		items = append(items, PartyLookupItem{
			ID:     record.ID,
			Name:   record.Name,
			Type:   record.Kind,
			Roles:  partyRoles,
			Status: status,
		})
	}
	return c.JSON(PartyLookupResponse{Items: items})
}

func parseLookupFilter(c fiber.Ctx) (PartyLookupFilter, error) {
	filter := PartyLookupFilter{
		Search: strings.TrimSpace(c.Query("q")),
		Kind:   PartyKind(strings.TrimSpace(c.Query("type"))),
		Role:   PartyRole(strings.TrimSpace(c.Query("role"))),
		Limit:  lookupDefaultLimit,
	}
	if filter.Kind != "" && !ValidPartyKind(filter.Kind) {
		return PartyLookupFilter{}, apierr.New(fiber.StatusBadRequest, apierr.PartyInvalidKind, "invalid type filter")
	}
	if filter.Role != "" && !ValidPartyRole(filter.Role) {
		return PartyLookupFilter{}, apierr.New(fiber.StatusBadRequest, apierr.PartyInvalidRole, "invalid role filter")
	}
	if rawType := strings.TrimSpace(c.Query("engagement_type")); rawType != "" {
		engagement := EngagementType(rawType)
		if engagement != EngagementHourly && engagement != EngagementDaily {
			return PartyLookupFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "engagement_type must be hourly or daily")
		}
		filter.EngagementType = engagement
	}
	if rawSite := strings.TrimSpace(c.Query("site_id")); rawSite != "" {
		parsed, err := uuid.Parse(rawSite)
		if err != nil {
			return PartyLookupFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "invalid site_id filter")
		}
		filter.SiteID = &parsed
	}
	if rawLimit := strings.TrimSpace(c.Query("limit")); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil || limit < 1 {
			return PartyLookupFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "limit must be a positive integer")
		}
		filter.Limit = min(limit, lookupMaxLimit)
	}
	return filter, nil
}
