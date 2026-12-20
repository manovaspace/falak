package discrepancies

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// MemberLookupItem is the minimal identity returned to discrepancy readers/resolvers
// without requiring IAM permissions.
type MemberLookupItem struct {
	Subject     string `json:"subject"`
	DisplayName string `json:"display_name"`
}

// MemberLookup returns active organization members for assignee picking and display.
type MemberLookup interface {
	ListActiveMemberNames(ctx context.Context) ([]MemberLookupItem, error)
}

// Handler serves the cross-module discrepancy inbox endpoints under /api/v1/discrepancies.
type Handler struct {
	Store                     Store
	Describer                 refs.Describer
	Auth                      identity.Authenticator
	Members                   MemberLookup
	UnitConversionMiddlewares []fiber.Handler
	OnUnitConversionChanged   func(ctx context.Context, supplierPartyID, itemID uuid.UUID, supplierUnit string)
}

// RegisterRoutes mounts /discrepancies routes on api (/api/v1).
// /summary and /members are registered before /:id so Fiber does not treat them as IDs.
func (h Handler) RegisterRoutes(api fiber.Router) {
	readList := h.Auth.MiddlewareAnyScopedAcrossSites(siteQueryScopes, identity.PermDiscrepanciesRead)
	readOne := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermDiscrepanciesRead)
	resolve := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermDiscrepanciesResolve)

	g := api.Group("/discrepancies")
	g.Get("", readList, h.list)
	g.Get("/summary", readList, h.summary)
	g.Get("/members", readOne, h.listMembers)

	readConv := make([]any, 0, len(h.UnitConversionMiddlewares)+1)
	manageConv := make([]any, 0, len(h.UnitConversionMiddlewares)+1)
	for _, mw := range h.UnitConversionMiddlewares {
		readConv = append(readConv, mw)
		manageConv = append(manageConv, mw)
	}
	readConv = append(readConv, h.Auth.MiddlewareAny(identity.PermDiscrepanciesRead, identity.PermInventoryCatalogRead), h.listUnitConversions)
	manageConvUpsert := append(append([]any{}, manageConv...), h.Auth.MiddlewareAny(identity.PermInventoryCatalogManage), h.upsertUnitConversion)
	manageConvDelete := append(append([]any{}, manageConv...), h.Auth.MiddlewareAny(identity.PermInventoryCatalogManage), h.deleteUnitConversion)
	g.Get("/unit-conversions", readConv[0], readConv[1:]...)
	g.Put("/unit-conversions", manageConvUpsert[0], manageConvUpsert[1:]...)
	g.Delete("/unit-conversions/:id", manageConvDelete[0], manageConvDelete[1:]...)

	readTol := append(append([]any{}, manageConv...), h.Auth.MiddlewareAny(identity.PermDiscrepanciesRead, identity.PermInventoryCatalogRead), h.getTolerance)
	manageTol := append(append([]any{}, manageConv...), h.Auth.MiddlewareAny(identity.PermInventoryCatalogManage), h.upsertTolerance)
	g.Get("/tolerances", readTol[0], readTol[1:]...)
	g.Put("/tolerances", manageTol[0], manageTol[1:]...)

	g.Get("/:id", readOne, h.get)
	g.Patch("/:id", resolve, h.update)
	g.Get("/:id/history", readOne, h.history)
	g.Post("/:id/resolve", resolve, h.resolve)
	g.Post("/:id/dismiss", resolve, h.dismiss)
	g.Post("/:id/reassign", resolve, h.reassign)
}

func (h Handler) listMembers(c fiber.Ctx) error {
	if h.Members == nil {
		return c.JSON(fiber.Map{"items": []MemberLookupItem{}})
	}
	items, err := h.Members.ListActiveMemberNames(c.Context())
	if err != nil {
		return discrepancyError(err)
	}
	if items == nil {
		items = []MemberLookupItem{}
	}
	return c.JSON(fiber.Map{"items": items})
}

func siteQueryScopes(c fiber.Ctx) []authorization.Scope {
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
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	filter, err := parseListFilter(c)
	if err != nil {
		return err
	}
	scope, err := siteScopeFor(c.Context(), identity.PermDiscrepanciesRead)
	if err != nil {
		return err
	}
	filter.SiteScope = scope

	items, total, err := h.Store.List(c.Context(), filter)
	if err != nil {
		return discrepancyError(err)
	}
	h.attachSummaries(c.Context(), items)
	maskSensitiveFields(c.Context(), items)
	populateManyAllowedActions(c.Context(), items)
	return c.JSON(pagination.Result[Discrepancy]{
		Items:    items,
		Page:     filter.Page,
		PageSize: filter.PageSize,
		Total:    total,
	})
}

func (h Handler) summary(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	var siteID *uuid.UUID
	if raw := strings.TrimSpace(c.Query("site_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil || parsed == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid site_id")
		}
		siteID = &parsed
	}
	scope, err := siteScopeFor(c.Context(), identity.PermDiscrepanciesRead)
	if err != nil {
		return err
	}
	sum, err := h.Store.Summary(c.Context(), siteID, scope)
	if err != nil {
		return discrepancyError(err)
	}
	return c.JSON(sum)
}

func (h Handler) get(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	id, err := pathDiscrepancyID(c)
	if err != nil {
		return err
	}
	item, err := h.Store.Get(c.Context(), id)
	if err != nil {
		return discrepancyError(err)
	}
	if err := requireSitePermission(c.Context(), item.SiteID, identity.PermDiscrepanciesRead); err != nil {
		return err
	}
	slice := []Discrepancy{item}
	h.attachSummaries(c.Context(), slice)
	maskSensitiveFields(c.Context(), slice)
	populateAllowedActions(c.Context(), &slice[0])
	return c.JSON(slice[0])
}

func (h Handler) history(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	id, err := pathDiscrepancyID(c)
	if err != nil {
		return err
	}
	item, err := h.Store.Get(c.Context(), id)
	if err != nil {
		return discrepancyError(err)
	}
	if err := requireSitePermission(c.Context(), item.SiteID, identity.PermDiscrepanciesRead); err != nil {
		return err
	}
	entries, err := h.Store.ListHistory(c.Context(), id)
	if err != nil {
		return discrepancyError(err)
	}
	return c.JSON(HistoryResult{Items: entries})
}

type optionalStringPatch struct {
	Set   bool
	Value *string
}

func (p *optionalStringPatch) UnmarshalJSON(data []byte) error {
	p.Set = true
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		p.Value = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return err
	}
	p.Value = &s
	return nil
}

type updateDiscrepancyRequest struct {
	AssignedRole    optionalStringPatch `json:"assigned_role"`
	AssigneeSubject optionalStringPatch `json:"assignee_subject"`
	ClearAssignee   bool                `json:"clear_assignee"`
	DueOn           optionalStringPatch `json:"due_on"`
	ClearDueOn      bool                `json:"clear_due_on"`
}

func (h Handler) update(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	id, err := pathDiscrepancyID(c)
	if err != nil {
		return err
	}
	var req updateDiscrepancyRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid discrepancy update body")
	}

	input := ReassignInput{
		ClearAssignee: req.ClearAssignee,
		ClearDueOn:    req.ClearDueOn,
		ActorSubject:  identity.Subject(c),
	}
	if req.AssignedRole.Set {
		if req.AssignedRole.Value == nil || strings.TrimSpace(*req.AssignedRole.Value) == "" {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "assigned_role cannot be empty")
		}
		input.AssignedRole = req.AssignedRole.Value
	}
	if req.AssigneeSubject.Set {
		if req.AssigneeSubject.Value == nil || strings.TrimSpace(*req.AssigneeSubject.Value) == "" {
			input.ClearAssignee = true
		} else {
			input.AssigneeSubject = req.AssigneeSubject.Value
		}
	}
	if req.DueOn.Set {
		if req.DueOn.Value == nil || strings.TrimSpace(*req.DueOn.Value) == "" {
			input.ClearDueOn = true
		} else {
			input.DueOn = req.DueOn.Value
		}
	}

	current, err := h.Store.Get(c.Context(), id)
	if err != nil {
		return discrepancyError(err)
	}
	if err := requireSitePermission(c.Context(), current.SiteID, identity.PermDiscrepanciesResolve); err != nil {
		return err
	}
	updated, err := h.Store.Reassign(c.Context(), id, input)
	if err != nil {
		return discrepancyError(err)
	}
	slice := []Discrepancy{updated}
	h.attachSummaries(c.Context(), slice)
	maskSensitiveFields(c.Context(), slice)
	populateAllowedActions(c.Context(), &slice[0])
	return c.JSON(slice[0])
}

func (h Handler) resolve(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	id, err := pathDiscrepancyID(c)
	if err != nil {
		return err
	}
	var req ResolveInput
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid resolve body")
	}
	current, err := h.Store.Get(c.Context(), id)
	if err != nil {
		return discrepancyError(err)
	}
	if err := requireSitePermission(c.Context(), current.SiteID, identity.PermDiscrepanciesResolve); err != nil {
		return err
	}
	req.ActorSubject = identity.Subject(c)
	updated, err := h.Store.Resolve(c.Context(), id, req)
	if err != nil {
		return discrepancyError(err)
	}
	slice := []Discrepancy{updated}
	h.attachSummaries(c.Context(), slice)
	maskSensitiveFields(c.Context(), slice)
	populateAllowedActions(c.Context(), &slice[0])
	return c.JSON(slice[0])
}

func (h Handler) dismiss(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	id, err := pathDiscrepancyID(c)
	if err != nil {
		return err
	}
	var req DismissInput
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid dismiss body")
	}
	current, err := h.Store.Get(c.Context(), id)
	if err != nil {
		return discrepancyError(err)
	}
	if err := requireSitePermission(c.Context(), current.SiteID, identity.PermDiscrepanciesResolve); err != nil {
		return err
	}
	req.ActorSubject = identity.Subject(c)
	updated, err := h.Store.Dismiss(c.Context(), id, req)
	if err != nil {
		return discrepancyError(err)
	}
	slice := []Discrepancy{updated}
	h.attachSummaries(c.Context(), slice)
	maskSensitiveFields(c.Context(), slice)
	populateAllowedActions(c.Context(), &slice[0])
	return c.JSON(slice[0])
}

func (h Handler) reassign(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "discrepancies service unavailable")
	}
	id, err := pathDiscrepancyID(c)
	if err != nil {
		return err
	}
	var req ReassignInput
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid reassign body")
	}
	current, err := h.Store.Get(c.Context(), id)
	if err != nil {
		return discrepancyError(err)
	}
	if err := requireSitePermission(c.Context(), current.SiteID, identity.PermDiscrepanciesResolve); err != nil {
		return err
	}
	req.ActorSubject = identity.Subject(c)
	updated, err := h.Store.Reassign(c.Context(), id, req)
	if err != nil {
		return discrepancyError(err)
	}
	slice := []Discrepancy{updated}
	h.attachSummaries(c.Context(), slice)
	maskSensitiveFields(c.Context(), slice)
	populateAllowedActions(c.Context(), &slice[0])
	return c.JSON(slice[0])
}

func (h Handler) attachSummaries(ctx context.Context, items []Discrepancy) {
	if h.Describer == nil || len(items) == 0 {
		return
	}
	var allRefs []refs.Ref
	for _, item := range items {
		allRefs = append(allRefs, item.SourceRefs...)
		allRefs = append(allRefs, item.ResultingRefs...)
	}
	if len(allRefs) == 0 {
		return
	}
	summaries, err := h.Describer.DescribeMany(ctx, allRefs)
	if err != nil || len(summaries) != len(allRefs) {
		return
	}
	offset := 0
	for i := range items {
		count := len(items[i].SourceRefs) + len(items[i].ResultingRefs)
		if count > 0 {
			items[i].RefSummaries = summaries[offset : offset+count]
			offset += count
		}
	}
}

func parseListFilter(c fiber.Ctx) (ListFilter, error) {
	pg, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return ListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	defaultStatus := StatusOpen
	filter := ListFilter{
		Status:   &defaultStatus,
		Sort:     SortOldest,
		Page:     pg.Page,
		PageSize: pg.PageSize,
	}
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		if raw == "all" {
			filter.Status = nil
		} else {
			st, err := ParseStatus(raw)
			if err != nil {
				return ListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidStatus, "status must be open, resolved, dismissed, or all")
			}
			filter.Status = &st
		}
	}
	if raw := strings.TrimSpace(c.Query("sort")); raw != "" {
		sortVal, err := ParseListSort(raw)
		if err != nil {
			return ListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidSort, err.Error())
		}
		filter.Sort = sortVal
	}
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		q = strings.TrimSpace(c.Query("search"))
	}
	if len(q) > 200 {
		return ListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "q must be at most 200 characters")
	}
	filter.Search = q

	if raw := strings.TrimSpace(c.Query("kind")); raw != "" {
		k, err := ParseKind(raw)
		if err != nil {
			return ListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.DiscrepancyInvalidKind, "invalid discrepancy kind")
		}
		filter.Kind = &k
	}
	if raw := strings.TrimSpace(c.Query("site_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil {
			return ListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid site_id")
		}
		filter.SiteID = &id
	}
	if raw := strings.TrimSpace(c.Query("module")); raw != "" {
		filter.Module = &raw
	}
	if raw := strings.TrimSpace(c.Query("from")); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return ListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD")
		}
		u := t.UTC()
		filter.From = &u
	}
	if raw := strings.TrimSpace(c.Query("to")); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return ListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD")
		}
		u := t.AddDate(0, 0, 1).UTC()
		filter.To = &u
	}
	if raw := strings.TrimSpace(c.Query("assignee")); raw != "" {
		filter.Assignee = &raw
	}
	if raw := strings.TrimSpace(c.Query("due")); raw != "" {
		switch raw {
		case DuePresetAll:
			// Keep all due dates unfiltered.
		case DuePresetOverdue, DuePresetDueToday, DuePresetUpcoming:
			filter.DuePreset = raw
		default:
			t, err := time.Parse("2006-01-02", raw)
			if err != nil {
				return ListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due must be overdue, due_today, upcoming, all, or YYYY-MM-DD")
			}
			filter.Due = &t
		}
	}
	if raw := strings.TrimSpace(c.Query("due_before")); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return ListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_before must be YYYY-MM-DD")
		}
		filter.DueBefore = &t
	}
	if raw := strings.TrimSpace(c.Query("overdue")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return ListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "overdue must be true or false")
		}
		filter.Overdue = parsed
	}
	return filter, nil
}

func pathDiscrepancyID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid discrepancy ID")
	}
	return id, nil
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
	seen := make(map[uuid.UUID]struct{}, len(values))
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return SiteScopeFilter{Restrict: true, SiteIDs: ids}, nil
}

func requireSitePermission(ctx context.Context, siteID *uuid.UUID, perm authorization.Permission) error {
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

func discrepancyError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.DiscrepancyNotFound, "discrepancy not found")
	case errors.Is(err, ErrAlreadyClosed):
		return apierr.New(fiber.StatusConflict, apierr.DiscrepancyAlreadyClosed, "discrepancy is already resolved or dismissed")
	case errors.Is(err, ErrResolutionKindRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.DiscrepancyResolutionKindRequired, "resolution_kind is required")
	case errors.Is(err, ErrInvalidResolutionKind):
		return apierr.New(fiber.StatusBadRequest, apierr.DiscrepancyInvalidResolutionKind, err.Error())
	case errors.Is(err, ErrResolutionNoteRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.DiscrepancyResolutionNoteRequired, err.Error())
	case errors.Is(err, ErrDismissReasonRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.ReasonRequired, "reason is required")
	case errors.Is(err, ErrInvalidKind):
		return apierr.New(fiber.StatusBadRequest, apierr.DiscrepancyInvalidKind, "invalid discrepancy kind")
	case errors.Is(err, ErrInvalidDueOn):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, err.Error())
	case errors.Is(err, ErrInvalidSort):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidSort, err.Error())
	case errors.Is(err, ErrInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
	case errors.Is(err, ErrResolutionForbidden):
		return apierr.New(fiber.StatusForbidden, apierr.Forbidden, "insufficient permission for this discrepancy")
	case errors.Is(err, ErrResolutionRefused):
		return apierr.New(fiber.StatusConflict, apierr.DiscrepancyResolutionRefused, err.Error())
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "discrepancy operation failed")
	}
}
