package sales

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

func siteQueryScopes(c fiber.Ctx) []authorization.Scope {
	raw := strings.TrimSpace(c.Query("site_id"))
	if raw == "" {
		return nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil || parsed == uuid.Nil {
		return nil
	}
	return []authorization.Scope{identity.SiteScope(parsed.String())}
}

func siteParamScopes(c fiber.Ctx) []authorization.Scope {
	raw := strings.TrimSpace(c.Params("siteId"))
	if raw == "" {
		return nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil || parsed == uuid.Nil {
		return nil
	}
	return []authorization.Scope{identity.SiteScope(parsed.String())}
}

func (h Handler) listPaymentMethodAccounts(c fiber.Ctx) error {
	if h.DayCloses == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales day close service unavailable")
	}
	siteID, err := pathSiteID(c)
	if err != nil {
		return err
	}
	if err := requireSiteAnyPermission(c, siteID, identity.PermSalesDayCloseRead, identity.PermSalesChannelsRead); err != nil {
		return err
	}
	if err := h.validateSiteExists(c.Context(), siteID); err != nil {
		return err
	}
	items, err := h.DayCloses.ListPaymentMethodAccounts(c.Context(), siteID)
	if err != nil {
		return salesError(err)
	}
	if err := h.enrichAccountNames(c.Context(), items); err != nil {
		return salesError(err)
	}
	return c.JSON(items)
}

type putPaymentMethodAccountsRequest struct {
	Mappings []paymentMethodAccountReqItem `json:"mappings"`
}

type paymentMethodAccountReqItem struct {
	PaymentMethod  string          `json:"payment_method"`
	ChannelID      json.RawMessage `json:"channel_id"`
	MoneyAccountID string          `json:"money_account_id"`
}

func (h Handler) replacePaymentMethodAccounts(c fiber.Ctx) error {
	if h.DayCloses == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales day close service unavailable")
	}
	siteID, err := pathSiteID(c)
	if err != nil {
		return err
	}
	if err := requireSiteAnyPermission(c, siteID, identity.PermSalesChannelsManage, identity.PermSalesDayCloseClose); err != nil {
		return err
	}
	if err := h.validateSiteExists(c.Context(), siteID); err != nil {
		return err
	}

	var req putPaymentMethodAccountsRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid payment-method accounts body")
	}
	if req.Mappings == nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "mappings array is required")
	}

	allowedMethods, err := h.allowedPaymentMethodsMap()
	if err != nil {
		return err
	}

	rawInputs := make([]PaymentMethodAccountInput, 0, len(req.Mappings))
	for _, item := range req.Mappings {
		chID, _, err := parseOptionalUUID(item.ChannelID, "channel_id")
		if err != nil {
			return err
		}
		accID, err := uuid.Parse(strings.TrimSpace(item.MoneyAccountID))
		if err != nil || accID == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid money_account_id")
		}
		rawInputs = append(rawInputs, PaymentMethodAccountInput{
			PaymentMethod:  item.PaymentMethod,
			ChannelID:      chID,
			MoneyAccountID: accID,
		})
	}

	normalized, err := normalizeAndValidateMappings(rawInputs, allowedMethods)
	if err != nil {
		return salesError(err)
	}
	if err := h.validateChannelsExist(c.Context(), mappingChannelIDs(normalized)); err != nil {
		return err
	}
	if err := h.validateMoneyAccountsForSite(c.Context(), siteID, normalized); err != nil {
		return err
	}

	saved, err := h.DayCloses.ReplacePaymentMethodAccounts(c.Context(), siteID, normalized)
	if err != nil {
		return salesError(err)
	}
	if err := h.enrichAccountNames(c.Context(), saved); err != nil {
		return salesError(err)
	}
	return c.JSON(saved)
}

func (h Handler) listDayCloses(c fiber.Ctx) error {
	if h.DayCloses == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales day close service unavailable")
	}
	filter, err := parseDayCloseListFilter(c)
	if err != nil {
		return err
	}
	scope, err := siteScopeFor(c, identity.PermSalesDayCloseRead)
	if err != nil {
		return err
	}
	filter.SiteScope = scope

	items, total, err := h.DayCloses.ListDayCloses(c.Context(), filter)
	if err != nil {
		return salesError(err)
	}
	return c.JSON(pagination.Result[DayClose]{
		Items:    items,
		Page:     filter.Page,
		PageSize: filter.PageSize,
		Total:    total,
	})
}

type dayCloseLineReqItem struct {
	ChannelID     json.RawMessage `json:"channel_id"`
	PaymentMethod string          `json:"payment_method"`
	AmountMinor   int64           `json:"amount_minor"`
	OrderCount    *int32          `json:"order_count"`
}

type createDayCloseRequest struct {
	SiteID       string                `json:"site_id"`
	BusinessDate *string               `json:"business_date"`
	OccurredAt   *string               `json:"occurred_at"`
	Notes        *string               `json:"notes"`
	Lines        []dayCloseLineReqItem `json:"lines"`
}

func (h Handler) createDayClose(c fiber.Ctx) error {
	if h.DayCloses == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales day close service unavailable")
	}
	var req createDayCloseRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid day close body")
	}
	siteID, err := uuid.Parse(strings.TrimSpace(req.SiteID))
	if err != nil || siteID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid site_id")
	}
	if err := requireSiteAnyPermission(c, siteID, identity.PermSalesDayCloseWrite); err != nil {
		return err
	}
	if err := h.validateSiteExists(c.Context(), siteID); err != nil {
		return err
	}

	bDate, err := h.resolveDayCloseBusinessDate(c.Context(), siteID, req.BusinessDate, req.OccurredAt)
	if err != nil {
		return err
	}
	notes, err := normalizeNotes(req.Notes)
	if err != nil {
		return salesError(err)
	}
	lines, err := h.parseAndValidateDayCloseLines(c.Context(), req.Lines)
	if err != nil {
		return err
	}

	created, err := h.DayCloses.CreateDayClose(c.Context(), CreateDayCloseInput{
		SiteID:       siteID,
		BusinessDate: bDate,
		Notes:        notes,
		Lines:        lines,
		ActorSubject: identity.Subject(c),
	})
	if err != nil {
		return salesError(err)
	}
	return c.Status(fiber.StatusCreated).JSON(created)
}

func (h Handler) getDayClose(c fiber.Ctx) error {
	if h.DayCloses == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales day close service unavailable")
	}
	id, err := pathDayCloseID(c)
	if err != nil {
		return err
	}
	dc, err := h.DayCloses.GetDayClose(c.Context(), id)
	if err != nil {
		return salesError(err)
	}
	if err := requireSiteAnyPermission(c, dc.SiteID, identity.PermSalesDayCloseRead); err != nil {
		return err
	}
	return c.JSON(dc)
}

type updateDayCloseRequest struct {
	ExpectedVersion *int                   `json:"expected_version"`
	Notes           json.RawMessage        `json:"notes"`
	Lines           *[]dayCloseLineReqItem `json:"lines"`
}

func (h Handler) updateDayClose(c fiber.Ctx) error {
	if h.DayCloses == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales day close service unavailable")
	}
	id, err := pathDayCloseID(c)
	if err != nil {
		return err
	}
	var req updateDayCloseRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid day close body")
	}

	current, err := h.DayCloses.GetDayClose(c.Context(), id)
	if err != nil {
		return salesError(err)
	}
	if err := requireSiteAnyPermission(c, current.SiteID, identity.PermSalesDayCloseWrite); err != nil {
		return err
	}

	patch := UpdateDayCloseInput{
		ExpectedVersion: req.ExpectedVersion,
		ActorSubject:    identity.Subject(c),
	}
	hasField := false
	if len(strings.TrimSpace(string(req.Notes))) > 0 {
		hasField = true
		patch.SetNotes = true
		trimmedRaw := strings.TrimSpace(string(req.Notes))
		if trimmedRaw != "null" {
			var noteStr string
			if err := json.Unmarshal(req.Notes, &noteStr); err != nil {
				return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "notes must be a string or null")
			}
			normalized, nErr := normalizeNotes(&noteStr)
			if nErr != nil {
				return salesError(nErr)
			}
			patch.Notes = normalized
		}
	}
	if req.Lines != nil {
		hasField = true
		patch.SetLines = true
		lines, lErr := h.parseAndValidateDayCloseLines(c.Context(), *req.Lines)
		if lErr != nil {
			return lErr
		}
		patch.Lines = lines
	}
	if !hasField {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "at least one field is required")
	}

	updated, err := h.DayCloses.UpdateDayClose(c.Context(), id, patch)
	if err != nil {
		return salesError(err)
	}
	return c.JSON(updated)
}

type closeDayCloseRequest struct {
	ExpectedVersion *int `json:"expected_version"`
}

func (h Handler) closeDayClose(c fiber.Ctx) error {
	if h.DayCloses == nil || h.Finance == nil || h.Sites == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales day close service unavailable")
	}
	id, err := pathDayCloseID(c)
	if err != nil {
		return err
	}
	var req closeDayCloseRequest
	if len(strings.TrimSpace(string(c.Body()))) > 0 {
		if err := json.Unmarshal(c.Body(), &req); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid close day close body")
		}
	}

	current, err := h.DayCloses.GetDayClose(c.Context(), id)
	if err != nil {
		return salesError(err)
	}
	if err := requireSiteAnyPermission(c, current.SiteID, identity.PermSalesDayCloseClose); err != nil {
		return err
	}

	bDate, err := businessday.ParseDate(current.BusinessDate)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "invalid stored business_date")
	}
	cutoff, err := h.Sites.BusinessDayCutoff(c.Context(), current.SiteID)
	if err != nil {
		return salesError(err)
	}
	occurredAt := businessday.BusinessDayEnd(bDate, cutoff)

	closed, err := h.DayCloses.CloseDayClose(c.Context(), id, CloseDayCloseInput{
		ExpectedVersion: req.ExpectedVersion,
		OccurredAt:      occurredAt,
		ActorSubject:    identity.Subject(c),
		Poster:          h.Finance,
	})
	if err != nil {
		return salesError(err)
	}
	return c.JSON(closed)
}

type reopenDayCloseRequest struct {
	Reason          string `json:"reason"`
	ExpectedVersion *int   `json:"expected_version"`
}

func (h Handler) reopenDayClose(c fiber.Ctx) error {
	if h.DayCloses == nil || h.Finance == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales day close service unavailable")
	}
	id, err := pathDayCloseID(c)
	if err != nil {
		return err
	}
	var req reopenDayCloseRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid reopen day close body")
	}
	if strings.TrimSpace(req.Reason) == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.ReasonRequired, "reason is required")
	}

	current, err := h.DayCloses.GetDayClose(c.Context(), id)
	if err != nil {
		return salesError(err)
	}
	if err := requireSiteAnyPermission(c, current.SiteID, identity.PermSalesDayCloseReopen); err != nil {
		return err
	}

	reopened, err := h.DayCloses.ReopenDayClose(c.Context(), id, ReopenDayCloseInput{
		ExpectedVersion: req.ExpectedVersion,
		Reason:          req.Reason,
		ActorSubject:    identity.Subject(c),
		Poster:          h.Finance,
	})
	if err != nil {
		return salesError(err)
	}
	return c.JSON(reopened)
}

func (h Handler) listDayCloseRevisions(c fiber.Ctx) error {
	if h.DayCloses == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales day close service unavailable")
	}
	id, err := pathDayCloseID(c)
	if err != nil {
		return err
	}
	dc, err := h.DayCloses.GetDayClose(c.Context(), id)
	if err != nil {
		return salesError(err)
	}
	if err := requireSiteAnyPermission(c, dc.SiteID, identity.PermSalesDayCloseRead); err != nil {
		return err
	}
	revs, err := h.DayCloses.ListDayCloseRevisions(c.Context(), id)
	if err != nil {
		return salesError(err)
	}
	return c.JSON(revs)
}

func (h Handler) allowedPaymentMethodsMap() (map[string]struct{}, error) {
	if h.PaymentMethods == nil {
		return nil, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "payment methods unavailable")
	}
	list := h.PaymentMethods.PaymentMethods()
	allowed := make(map[string]struct{}, len(list))
	for _, m := range list {
		allowed[m.Key] = struct{}{}
	}
	return allowed, nil
}

func (h Handler) parseAndValidateDayCloseLines(ctx context.Context, raw []dayCloseLineReqItem) ([]DayCloseLineInput, error) {
	allowedMethods, err := h.allowedPaymentMethodsMap()
	if err != nil {
		return nil, err
	}
	inputs := make([]DayCloseLineInput, 0, len(raw))
	for _, item := range raw {
		chID, _, err := parseOptionalUUID(item.ChannelID, "channel_id")
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, DayCloseLineInput{
			ChannelID:     chID,
			PaymentMethod: item.PaymentMethod,
			AmountMinor:   item.AmountMinor,
			OrderCount:    item.OrderCount,
		})
	}
	normalized, err := normalizeAndValidateDayCloseLines(inputs, allowedMethods)
	if err != nil {
		return nil, salesError(err)
	}
	if err := h.validateChannelsExist(ctx, lineChannelIDs(normalized)); err != nil {
		return nil, err
	}
	return normalized, nil
}

func (h Handler) resolveDayCloseBusinessDate(ctx context.Context, siteID uuid.UUID, rawDate, rawOccurred *string) (businessday.Date, error) {
	hasDate := rawDate != nil && strings.TrimSpace(*rawDate) != ""
	hasOccurred := rawOccurred != nil && strings.TrimSpace(*rawOccurred) != ""
	if !hasDate && !hasOccurred {
		return businessday.Date{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "business_date or occurred_at is required")
	}
	if hasDate {
		d, err := businessday.ParseDate(*rawDate)
		if err != nil {
			return businessday.Date{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "business_date must be YYYY-MM-DD")
		}
		if hasOccurred {
			if h.Sites == nil {
				return businessday.Date{}, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "structure service unavailable")
			}
			occ, err := parseRFC3339Instant(*rawOccurred)
			if err != nil {
				return businessday.Date{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "occurred_at must be an RFC3339 timestamp")
			}
			derived, err := h.Sites.BusinessDateForSite(ctx, siteID, occ)
			if err != nil {
				return businessday.Date{}, salesError(err)
			}
			if derived != d {
				return businessday.Date{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "business_date does not match occurred_at for site cutoff")
			}
		}
		return d, nil
	}
	if h.Sites == nil {
		return businessday.Date{}, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "structure service unavailable")
	}
	occ, err := parseRFC3339Instant(*rawOccurred)
	if err != nil {
		return businessday.Date{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "occurred_at must be an RFC3339 timestamp")
	}
	return h.Sites.BusinessDateForSite(ctx, siteID, occ)
}

func parseRFC3339Instant(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if t, err := time.Parse(time.RFC3339Nano, trimmed); err == nil {
		return t.UTC(), nil
	}
	t, err := time.Parse(time.RFC3339, trimmed)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func parseDayCloseListFilter(c fiber.Ctx) (DayCloseListFilter, error) {
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return DayCloseListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	filter := DayCloseListFilter{
		Page:     page.Page,
		PageSize: page.PageSize,
	}
	if raw := strings.TrimSpace(c.Query("site_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil || parsed == uuid.Nil {
			return DayCloseListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid site_id")
		}
		filter.SiteID = &parsed
	}
	if raw := strings.TrimSpace(c.Query("from")); raw != "" {
		d, err := businessday.ParseDate(raw)
		if err != nil {
			return DayCloseListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD")
		}
		filter.FromDate = &d
	}
	if raw := strings.TrimSpace(c.Query("to")); raw != "" {
		d, err := businessday.ParseDate(raw)
		if err != nil {
			return DayCloseListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD")
		}
		filter.ToDate = &d
	}
	if filter.FromDate != nil && filter.ToDate != nil && filter.FromDate.String() > filter.ToDate.String() {
		return DayCloseListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDateRange, "from must be on or before to")
	}
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		if raw != DayCloseStatusOpen && raw != DayCloseStatusClosed {
			return DayCloseListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidStatus, "status must be open or closed")
		}
		filter.Status = &raw
	}
	return filter, nil
}

func (h Handler) validateSiteExists(ctx context.Context, siteID uuid.UUID) error {
	if h.Sites == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "structure service unavailable")
	}
	exists, err := h.Sites.SiteExists(ctx, siteID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify site")
	}
	if !exists {
		return apierr.New(fiber.StatusNotFound, apierr.SiteNotFound, "site not found")
	}
	return nil
}

func (h Handler) validateChannelsExist(ctx context.Context, channelIDs []uuid.UUID) error {
	if len(channelIDs) == 0 {
		return nil
	}
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales service unavailable")
	}
	for _, id := range channelIDs {
		if _, err := h.Store.GetChannel(ctx, id); err != nil {
			if errors.Is(err, ErrNotFound) {
				return apierr.New(fiber.StatusNotFound, apierr.SalesChannelNotFound, "sales channel not found")
			}
			return salesError(err)
		}
	}
	return nil
}

func (h Handler) validateMoneyAccountsForSite(ctx context.Context, siteID uuid.UUID, items []PaymentMethodAccountInput) error {
	if len(items) == 0 {
		return nil
	}
	if h.Accounts == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "money account lookup unavailable")
	}
	seen := make(map[uuid.UUID]struct{}, len(items))
	for _, item := range items {
		if _, dup := seen[item.MoneyAccountID]; dup {
			continue
		}
		seen[item.MoneyAccountID] = struct{}{}
		info, err := h.Accounts.AccountInfo(ctx, item.MoneyAccountID)
		if err != nil {
			if errors.Is(err, ErrMoneyAccountNotFound) {
				return apierr.New(fiber.StatusNotFound, apierr.SalesMoneyAccountNotFound, "money account not found")
			}
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify money account")
		}
		if !info.IsActive {
			return apierr.New(fiber.StatusBadRequest, apierr.SalesMoneyAccountInvalid, "money account is inactive")
		}
		if info.SiteID != nil && *info.SiteID != siteID {
			return apierr.New(fiber.StatusBadRequest, apierr.SalesMoneyAccountInvalid, "money account belongs to a different site")
		}
	}
	return nil
}

func (h Handler) enrichAccountNames(ctx context.Context, items []PaymentMethodAccount) error {
	if h.Accounts == nil || len(items) == 0 {
		return nil
	}
	seen := make(map[uuid.UUID]struct{}, len(items))
	ids := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		if _, dup := seen[item.MoneyAccountID]; dup {
			continue
		}
		seen[item.MoneyAccountID] = struct{}{}
		ids = append(ids, item.MoneyAccountID)
	}
	labels, err := h.Accounts.AccountLabels(ctx, ids)
	if err != nil {
		return err
	}
	for i := range items {
		if lbl, ok := labels[items[i].MoneyAccountID]; ok && lbl != "" {
			l := lbl
			items[i].MoneyAccountName = &l
		}
	}
	return nil
}

func siteScopeFor(c fiber.Ctx, perm authorization.Permission) (SiteScopeFilter, error) {
	if identity.CheckerFromCtx(c) == nil {
		return SiteScopeFilter{}, nil
	}
	all, values, err := identity.AllowedSites(c.Context(), perm)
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

func requireSiteAnyPermission(c fiber.Ctx, siteID uuid.UUID, perms ...authorization.Permission) error {
	if identity.CheckerFromCtx(c) == nil {
		return nil
	}
	scope := identity.SiteScope(siteID.String())
	for _, perm := range perms {
		if identity.HasPermissionOn(c, perm, scope) {
			return nil
		}
	}
	return apierr.New(fiber.StatusForbidden, apierr.Forbidden, "insufficient permission")
}

func pathSiteID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("siteId"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid site_id")
	}
	return id, nil
}

func pathDayCloseID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid day close id")
	}
	return id, nil
}

func mappingChannelIDs(items []PaymentMethodAccountInput) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{})
	var ids []uuid.UUID
	for _, item := range items {
		if item.ChannelID == nil {
			continue
		}
		if _, dup := seen[*item.ChannelID]; dup {
			continue
		}
		seen[*item.ChannelID] = struct{}{}
		ids = append(ids, *item.ChannelID)
	}
	return ids
}

func lineChannelIDs(items []DayCloseLineInput) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{})
	var ids []uuid.UUID
	for _, item := range items {
		if item.ChannelID == nil {
			continue
		}
		if _, dup := seen[*item.ChannelID]; dup {
			continue
		}
		seen[*item.ChannelID] = struct{}{}
		ids = append(ids, *item.ChannelID)
	}
	return ids
}
