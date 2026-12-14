package parties

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// Handler serves the core party directory endpoints under /api/v1/parties.
type Handler struct {
	Store Store
	Sites SiteReader
	Auth  identity.Authenticator
}

// RegisterRoutes mounts /parties routes on api (/api/v1).
func (h Handler) RegisterRoutes(api fiber.Router) {
	read := h.Auth.MiddlewareAnyScopedAcrossSites(partyQuerySiteScopes, identity.PermPartiesRead)
	lookupRead := h.Auth.MiddlewareAnyScopedAcrossSites(partyQuerySiteScopes, identity.PermPartiesNamesRead, identity.PermPartiesRead)
	write := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermPartiesWrite)
	merge := h.Auth.Middleware(identity.PermPartiesMerge)
	pdManage := h.Auth.Middleware(identity.PermPartiesPaymentDetailsManage)

	g := api.Group("/parties")
	g.Get("", read, h.list)
	g.Get("/export.csv", read, h.exportCSV)
	// Registered before /:id so "lookup" is never read as a party id.
	g.Get("/lookup", lookupRead, h.lookup)
	g.Post("", write, h.create)
	g.Get("/:id", read, h.get)
	g.Patch("/:id", write, h.update)
	g.Post("/:id/link", write, h.linkMember)
	g.Post("/:id/merge", merge, h.merge)
	g.Post("/:id/roles", write, h.addRole)
	g.Delete("/:id/roles/:role", write, h.removeRole)
	g.Get("/:id/payment-details", read, h.listPaymentDetails)
	g.Post("/:id/payment-details", pdManage, h.addPaymentDetail)
	g.Put("/:id/payment-details/:detailId", pdManage, h.replacePaymentDetail)
	g.Post("/:id/payment-details/:detailId/deactivate", pdManage, h.deactivatePaymentDetail)
	g.Get("/:id/engagements", read, h.listEngagements)
	g.Post("/:id/engagements", write, h.addEngagement)
	g.Patch("/:id/engagements/:engagementId", write, h.updateEngagement)
	g.Get("/:id/revisions", read, h.listRevisions)
	g.Get("/:id/revisions/:revision", read, h.getRevision)
}

func partyQuerySiteScopes(c fiber.Ctx) []authorization.Scope {
	raw := strings.TrimSpace(c.Query("site_id"))
	if raw == "" {
		return nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return nil
	}
	return []authorization.Scope{identity.SiteScope(parsed.String())}
}

func (h Handler) list(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	filter, err := parseListFilter(c, true)
	if err != nil {
		return err
	}
	items, total, err := h.Store.ListParties(c.Context(), filter)
	if err != nil {
		return partyError(err)
	}
	items = h.populatePartiesAllowedActions(c.Context(), MaskParties(items, canUnmaskSensitive(c.Context())))
	return c.JSON(pagination.Result[Party]{
		Items:    items,
		Page:     filter.Page,
		PageSize: filter.PageSize,
		Total:    total,
	})
}

func (h Handler) exportCSV(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	filter, err := parseListFilter(c, false)
	if err != nil {
		return err
	}
	items, err := h.Store.ExportParties(c.Context(), filter)
	if err != nil {
		return partyError(err)
	}
	unmasked := canUnmaskSensitive(c.Context())
	items = MaskParties(items, unmasked)

	var buf bytes.Buffer
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{
		"id", "kind", "display_name", "first_name", "last_name", "national_code",
		"legal_name", "national_id", "economic_code", "mobile", "email",
		"user_subject", "is_active", "roles", "payment_details",
	})
	for _, p := range items {
		roles := make([]string, 0, len(p.Roles))
		for _, r := range p.Roles {
			roles = append(roles, string(r.Role))
		}
		pds := make([]string, 0, len(p.PaymentDetails))
		for _, pd := range p.PaymentDetails {
			pds = append(pds, fmt.Sprintf("%s:%s", pd.Kind, pd.Value))
		}
		_ = w.Write([]string{
			csvCell(p.ID.String()),
			csvCell(string(p.Kind)),
			csvCell(p.DisplayName),
			csvCell(derefStr(p.FirstName)),
			csvCell(derefStr(p.LastName)),
			csvCell(derefStr(p.NationalCode)),
			csvCell(derefStr(p.LegalName)),
			csvCell(derefStr(p.NationalID)),
			csvCell(derefStr(p.EconomicCode)),
			csvCell(derefStr(p.Mobile)),
			csvCell(derefStr(p.Email)),
			csvCell(derefStr(p.UserSubject)),
			csvCell(strconv.FormatBool(p.IsActive)),
			csvCell(strings.Join(roles, ",")),
			csvCell(strings.Join(pds, ";")),
		})
	}
	w.Flush()

	c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
	c.Set("Content-Disposition", "attachment; filename=parties.csv")
	return c.Send(buf.Bytes())
}

func (h Handler) get(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	party, err := h.Store.GetParty(c.Context(), id)
	if err != nil {
		return partyError(err)
	}
	scope, err := siteScopeFor(c.Context(), identity.PermPartiesRead)
	if err != nil {
		return err
	}
	if scope.Restrict && len(party.Engagements) > 0 {
		filtered := make([]Engagement, 0, len(party.Engagements))
		for _, eg := range party.Engagements {
			if engagementVisibleInScope(eg, scope) {
				filtered = append(filtered, eg)
			}
		}
		party.Engagements = filtered
	}
	return c.JSON(h.populatePartyAllowedActions(c.Context(), MaskParty(party, canUnmaskSensitive(c.Context()))))
}

func (h Handler) create(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	var input CreatePartyInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid party body")
	}
	for _, eg := range input.Engagements {
		if err := requireEngagementSitePerm(c.Context(), eg.SiteID, identity.PermPartiesWrite); err != nil {
			return err
		}
	}
	input.ActorSubject = identity.Subject(c)
	created, err := h.Store.CreateParty(c.Context(), input)
	if err != nil {
		return partyError(err)
	}
	return c.Status(fiber.StatusCreated).JSON(h.populatePartyAllowedActions(c.Context(), MaskParty(created, canUnmaskSensitive(c.Context()))))
}

func (h Handler) update(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(c.Body(), &raw); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid party body")
	}
	var input UpdatePartyInput
	if err := json.Unmarshal(c.Body(), &input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid party body")
	}
	_, input.SetExtras = raw["extras"]
	input.ActorSubject = identity.Subject(c)
	updated, err := h.Store.UpdateParty(c.Context(), id, input)
	if err != nil {
		return partyError(err)
	}
	return c.JSON(h.populatePartyAllowedActions(c.Context(), MaskParty(updated, canUnmaskSensitive(c.Context()))))
}

func (h Handler) linkMember(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	var body struct {
		Subject string `json:"subject"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid link body")
	}
	linked, err := h.Store.LinkMember(c.Context(), id, body.Subject, identity.Subject(c))
	if err != nil {
		return partyError(err)
	}
	return c.JSON(h.populatePartyAllowedActions(c.Context(), MaskParty(linked, canUnmaskSensitive(c.Context()))))
}

func (h Handler) merge(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	var input MergePartyInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid merge body")
	}
	input.ActorSubject = identity.Subject(c)
	merged, err := h.Store.MergeParties(c.Context(), id, input)
	if err != nil {
		return partyError(err)
	}
	return c.JSON(h.populatePartyAllowedActions(c.Context(), MaskParty(merged, canUnmaskSensitive(c.Context()))))
}

func (h Handler) addRole(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	var input RoleInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid role body")
	}
	role, err := h.Store.AddRole(c.Context(), id, input, identity.Subject(c))
	if err != nil {
		return partyError(err)
	}
	return c.Status(fiber.StatusCreated).JSON(role)
}

func (h Handler) removeRole(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	role := PartyRole(strings.TrimSpace(c.Params("role")))
	if err := h.Store.RemoveRole(c.Context(), id, role, identity.Subject(c)); err != nil {
		return partyError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h Handler) listPaymentDetails(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	includeInactive, err := parseBoolQuery(c, "include_inactive")
	if err != nil {
		return err
	}
	items, err := h.Store.ListPaymentDetails(c.Context(), id, includeInactive)
	if err != nil {
		return partyError(err)
	}
	return c.JSON(MaskPaymentDetails(items, canUnmaskSensitive(c.Context())))
}

func (h Handler) addPaymentDetail(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	var input PaymentDetailInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid payment detail body")
	}
	input.ActorSubject = identity.Subject(c)
	detail, err := h.Store.AddPaymentDetail(c.Context(), id, input)
	if err != nil {
		return partyError(err)
	}
	return c.Status(fiber.StatusCreated).JSON(MaskPaymentDetail(detail, canUnmaskSensitive(c.Context())))
}

func (h Handler) replacePaymentDetail(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	detailID, err := parseUUIDParam(c, "detailId", "invalid payment detail id")
	if err != nil {
		return err
	}
	var input PaymentDetailInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid payment detail body")
	}
	input.ActorSubject = identity.Subject(c)
	detail, err := h.Store.ReplacePaymentDetail(c.Context(), id, detailID, input)
	if err != nil {
		return partyError(err)
	}
	return c.JSON(MaskPaymentDetail(detail, canUnmaskSensitive(c.Context())))
}

func (h Handler) deactivatePaymentDetail(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	detailID, err := parseUUIDParam(c, "detailId", "invalid payment detail id")
	if err != nil {
		return err
	}
	if err := h.Store.DeactivatePaymentDetail(c.Context(), id, detailID, identity.Subject(c)); err != nil {
		return partyError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h Handler) listEngagements(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	includeInactive, err := parseBoolQuery(c, "include_inactive")
	if err != nil {
		return err
	}
	scope, err := siteScopeFor(c.Context(), identity.PermPartiesRead)
	if err != nil {
		return err
	}
	items, err := h.Store.ListEngagements(c.Context(), id, scope, includeInactive)
	if err != nil {
		return partyError(err)
	}
	return c.JSON(items)
}

func (h Handler) addEngagement(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	var input EngagementInput
	if err := c.Bind().Body(&input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid engagement body")
	}
	if err := requireEngagementSitePerm(c.Context(), input.SiteID, identity.PermPartiesWrite); err != nil {
		return err
	}
	input.ActorSubject = identity.Subject(c)
	eg, err := h.Store.AddEngagement(c.Context(), id, input)
	if err != nil {
		return partyError(err)
	}
	return c.Status(fiber.StatusCreated).JSON(eg)
}

func (h Handler) updateEngagement(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	engID, err := parseUUIDParam(c, "engagementId", "invalid engagement id")
	if err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(c.Body(), &raw); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid engagement body")
	}
	var input UpdateEngagementInput
	if err := json.Unmarshal(c.Body(), &input); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid engagement body")
	}
	_, input.SetSiteID = raw["site_id"]

	current, err := h.Store.GetEngagement(c.Context(), id, engID)
	if err != nil {
		return partyError(err)
	}
	if err := requireEngagementSitePerm(c.Context(), current.SiteID, identity.PermPartiesWrite); err != nil {
		return err
	}
	if input.SetSiteID {
		if err := requireEngagementSitePerm(c.Context(), input.SiteID, identity.PermPartiesWrite); err != nil {
			return err
		}
	}
	input.ActorSubject = identity.Subject(c)
	eg, err := h.Store.UpdateEngagement(c.Context(), id, engID, input)
	if err != nil {
		return partyError(err)
	}
	return c.JSON(eg)
}

func (h Handler) listRevisions(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	items, err := h.Store.ListRevisions(c.Context(), id)
	if err != nil {
		return partyError(err)
	}
	unmasked := canUnmaskSensitive(c.Context())
	for i := range items {
		items[i] = MaskRevision(items[i], unmasked)
	}
	return c.JSON(items)
}

func (h Handler) getRevision(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "parties service unavailable")
	}
	id, err := parseUUIDParam(c, "id", "invalid party id")
	if err != nil {
		return err
	}
	rev, err := strconv.Atoi(c.Params("revision"))
	if err != nil || rev < 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid revision number")
	}
	item, err := h.Store.GetRevision(c.Context(), id, rev)
	if err != nil {
		return partyError(err)
	}
	return c.JSON(MaskRevision(item, canUnmaskSensitive(c.Context())))
}

func parseListFilter(c fiber.Ctx, withPaging bool) (ListPartiesFilter, error) {
	filter := ListPartiesFilter{
		Search: strings.TrimSpace(c.Query("q")),
		Role:   strings.TrimSpace(c.Query("role")),
		Kind:   strings.TrimSpace(c.Query("kind")),
	}
	if filter.Role != "" && !ValidPartyRole(PartyRole(filter.Role)) {
		return ListPartiesFilter{}, apierr.New(fiber.StatusBadRequest, apierr.PartyInvalidRole, "invalid role filter")
	}
	if filter.Kind != "" && !ValidPartyKind(PartyKind(filter.Kind)) {
		return ListPartiesFilter{}, apierr.New(fiber.StatusBadRequest, apierr.PartyInvalidKind, "invalid kind filter")
	}
	if rawSite := strings.TrimSpace(c.Query("site_id")); rawSite != "" {
		parsed, err := uuid.Parse(rawSite)
		if err != nil {
			return ListPartiesFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "invalid site_id filter")
		}
		filter.SiteID = &parsed
	}
	includeInactive, err := parseBoolQuery(c, "include_inactive")
	if err != nil {
		return ListPartiesFilter{}, err
	}
	filter.IncludeInactive = includeInactive
	if withPaging {
		page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
		if err != nil {
			return ListPartiesFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
		}
		filter.Page = page.Page
		filter.PageSize = page.PageSize
	}
	return filter, nil
}

func parseUUIDParam(c fiber.Ctx, name, msg string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params(name))
	if err != nil {
		return uuid.Nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, msg)
	}
	return id, nil
}

func parseBoolQuery(c fiber.Ctx, name string) (bool, error) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return false, nil
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return false, apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, name+" must be true or false")
	}
	return parsed, nil
}

func siteScopeFor(ctx context.Context, perm authorization.Permission) (SiteScopeFilter, error) {
	if !identity.HasAuthorization(ctx) {
		return SiteScopeFilter{Restrict: true, SiteIDs: []uuid.UUID{}}, nil
	}
	all, values, err := identity.AllowedSites(ctx, perm)
	if err != nil {
		return SiteScopeFilter{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve site access")
	}
	if all {
		return SiteScopeFilter{}, nil
	}
	ids := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err == nil && id != uuid.Nil {
			ids = append(ids, id)
		}
	}
	return SiteScopeFilter{Restrict: true, SiteIDs: ids}, nil
}

func requireEngagementSitePerm(ctx context.Context, siteID *uuid.UUID, perm authorization.Permission) error {
	if !identity.HasAuthorization(ctx) {
		if siteID != nil && *siteID != uuid.Nil {
			return identity.ContextForbiddenError(ctx, perm, identity.SiteScope(siteID.String()))
		}
		return identity.ContextForbiddenError(ctx, perm)
	}
	if siteID != nil && *siteID != uuid.Nil {
		allowed, err := identity.ContextHasPermission(ctx, perm, identity.SiteScope(siteID.String()))
		if err != nil || !allowed {
			return identity.ContextForbiddenError(ctx, perm, identity.SiteScope(siteID.String()))
		}
		return nil
	}
	allowed, err := identity.ContextHasPermission(ctx, perm)
	if err != nil || !allowed {
		return identity.ContextForbiddenError(ctx, perm)
	}
	return nil
}

func partyError(err error) error {
	var coded *codedError
	switch {
	case errors.As(err, &coded):
		return apierr.New(coded.status, coded.code, coded.message)
	case errors.Is(err, ErrInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.PartyNotFound, "party not found")
	case errors.Is(err, ErrPaymentDetailNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.PartyPaymentDetailNotFound, "party payment detail not found")
	case errors.Is(err, ErrPaymentDetailInactive):
		return apierr.New(fiber.StatusConflict, apierr.PartyPaymentDetailInactive, "party payment detail is already inactive")
	case errors.Is(err, ErrEngagementNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.PartyEngagementNotFound, "party engagement not found")
	case errors.Is(err, ErrRevisionNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.PartyRevisionNotFound, "party revision not found")
	case errors.Is(err, ErrSiteNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.SiteNotFound, "site not found")
	case errors.Is(err, ErrVersionConflict):
		return apierr.New(fiber.StatusConflict, apierr.VersionConflict, "party changed since last read")
	case errors.Is(err, ErrConflict):
		return apierr.New(fiber.StatusConflict, apierr.Conflict, err.Error())
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "party operation failed")
	}
}

func csvCell(value string) string {
	if value == "" {
		return ""
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	default:
		return value
	}
}

func derefStr(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
