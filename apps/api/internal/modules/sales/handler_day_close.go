package sales

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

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
	if err := requireSiteAnyPermission(c.Context(), siteID, identity.PermSalesDayCloseRead, identity.PermSalesChannelsRead); err != nil {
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
	if err := requireSiteAnyPermission(c.Context(), siteID, identity.PermSalesChannelsManage, identity.PermSalesDayCloseFinalize); err != nil {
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
	scope, err := siteScopeFor(c.Context(), identity.PermSalesDayCloseRead)
	if err != nil {
		return err
	}
	filter.SiteScope = scope
	if filter.Search != "" && h.Sites != nil {
		matchingSites, mErr := h.matchingSiteIDsForSearch(c.Context(), filter.Search)
		if mErr != nil {
			return salesError(mErr)
		}
		filter.MatchingSiteIDs = matchingSites
	}

	items, total, err := h.DayCloses.ListDayCloses(c.Context(), filter)
	if err != nil {
		return salesError(err)
	}
	if err := h.enrichTipPartyNamesMany(c.Context(), items); err != nil {
		return salesError(err)
	}
	if err := h.enrichClosedArtifactsMany(c.Context(), items); err != nil {
		return salesError(err)
	}
	populateDayClosesAllowedActions(c.Context(), items)
	return c.JSON(pagination.Result[DayClose]{
		Items:    items,
		Page:     filter.Page,
		PageSize: filter.PageSize,
		Total:    total,
	})
}

func (h Handler) dayCloseRevenueSummary(c fiber.Ctx) error {
	if h.DayCloses == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales day close service unavailable")
	}
	filter, err := parseDayCloseListFilter(c)
	if err != nil {
		return err
	}
	scope, err := siteScopeFor(c.Context(), identity.PermSalesDayCloseRead)
	if err != nil {
		return err
	}
	filter.SiteScope = scope
	filter.Page = 1
	filter.PageSize = 5000
	items, _, err := h.DayCloses.ListDayCloses(c.Context(), filter)
	if err != nil {
		return salesError(err)
	}
	var openCount, closedCount int
	var totalMinor, tipsMinor int64
	var orderCount int
	byMethod := make(map[string]int64)
	for _, dc := range items {
		if dc.Status == DayCloseStatusOpen {
			openCount++
		} else {
			closedCount++
		}
		totalMinor += dc.TotalMinor
		tipsMinor += dc.TipsTotalMinor
		for _, ln := range dc.Lines {
			byMethod[ln.PaymentMethod] += ln.AmountMinor
			if ln.OrderCount != nil {
				orderCount += int(*ln.OrderCount)
			}
		}
	}
	return c.JSON(fiber.Map{
		"close_count":             len(items),
		"open_count":              openCount,
		"closed_count":            closedCount,
		"total_sales_minor_units": totalMinor,
		"tips_minor_units":        tipsMinor,
		"order_count":             orderCount,
		"by_payment_method_minor": byMethod,
	})
}

func (h Handler) dayCloseSummary(c fiber.Ctx) error {
	if h.DayCloses == nil || h.Sites == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales day close service unavailable")
	}
	var targetSiteID *uuid.UUID
	if raw := strings.TrimSpace(c.Query("site_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil || parsed == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid site_id")
		}
		if err := requireSiteAnyPermission(c.Context(), parsed, identity.PermSalesDayCloseRead); err != nil {
			return err
		}
		if err := h.validateSiteExists(c.Context(), parsed); err != nil {
			return err
		}
		targetSiteID = &parsed
	}
	scope, err := siteScopeFor(c.Context(), identity.PermSalesDayCloseRead)
	if err != nil {
		return err
	}
	if scope.Restrict && len(scope.SiteIDs) == 0 {
		return c.JSON(DayCloseSummary{BySite: []DayCloseSiteSummary{}})
	}

	sites, err := h.Sites.ListSites(c.Context())
	if err != nil {
		return salesError(err)
	}
	allowedSet := make(map[uuid.UUID]struct{}, len(scope.SiteIDs))
	for _, id := range scope.SiteIDs {
		allowedSet[id] = struct{}{}
	}

	now := time.Now().UTC()
	selected := make([]SiteInfo, 0, len(sites))
	siteDates := make(map[uuid.UUID]businessday.Date, len(sites))
	for _, s := range sites {
		if targetSiteID != nil && s.ID != *targetSiteID {
			continue
		}
		if scope.Restrict {
			if _, ok := allowedSet[s.ID]; !ok {
				continue
			}
		}
		selected = append(selected, s)
		siteDates[s.ID] = businessday.BusinessDate(now, s.BusinessDayCutoff)
	}

	counts, err := h.DayCloses.SummaryUnclosedPrevious(c.Context(), siteDates)
	if err != nil {
		return salesError(err)
	}

	sort.Slice(selected, func(i, j int) bool {
		if selected[i].Name != selected[j].Name {
			return selected[i].Name < selected[j].Name
		}
		return selected[i].ID.String() < selected[j].ID.String()
	})
	bySite := make([]DayCloseSiteSummary, 0, len(selected))
	total := 0
	for _, s := range selected {
		cnt := counts[s.ID]
		total += cnt
		bySite = append(bySite, DayCloseSiteSummary{
			SiteID:                s.ID,
			SiteName:              s.Name,
			CurrentBusinessDate:   siteDates[s.ID].String(),
			UnclosedPreviousCount: cnt,
		})
	}
	return c.JSON(DayCloseSummary{
		UnclosedPreviousCount: total,
		BySite:                bySite,
	})
}

type dayCloseLineReqItem struct {
	ChannelID     json.RawMessage `json:"channel_id"`
	PaymentMethod string          `json:"payment_method"`
	AmountMinor   int64           `json:"amount_minor"`
	OrderCount    *int32          `json:"order_count"`
}

type dayCloseTipReqItem struct {
	PaymentMethod string          `json:"payment_method"`
	PersonPartyID json.RawMessage `json:"person_party_id"`
	SplitMode     *string         `json:"split_mode"`
	AmountMinor   int64           `json:"amount_minor"`
}

type createDayCloseRequest struct {
	SiteID             string                `json:"site_id"`
	BusinessDate       *string               `json:"business_date"`
	OccurredAt         *string               `json:"occurred_at"`
	Notes              *string               `json:"notes"`
	OpeningCashMinor   *int64                `json:"opening_cash_minor"`
	CountedCashMinor   *int64                `json:"counted_cash_minor"`
	TipBoxOpeningMinor *int64                `json:"tip_box_opening_minor"`
	TipBoxCountedMinor *int64                `json:"tip_box_counted_minor"`
	Lines              []dayCloseLineReqItem `json:"lines"`
	Tips               []dayCloseTipReqItem  `json:"tips"`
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
	if err := requireSiteAnyPermission(c.Context(), siteID, identity.PermSalesDayCloseWrite); err != nil {
		return err
	}
	if err := h.validateSiteExists(c.Context(), siteID); err != nil {
		return err
	}

	bDate, err := h.resolveDayCloseBusinessDate(c.Context(), siteID, req.BusinessDate, req.OccurredAt)
	if err != nil {
		return err
	}
	if h.Sites != nil {
		currentDate, cErr := h.Sites.BusinessDateForSite(c.Context(), siteID, time.Now().UTC())
		if cErr == nil && !currentDate.IsZero() && bDate.String() > currentDate.String() {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "business_date cannot be in the future")
		}
	}
	notes, err := normalizeNotes(req.Notes)
	if err != nil {
		return salesError(err)
	}
	lines, err := h.parseAndValidateDayCloseLines(c.Context(), req.Lines)
	if err != nil {
		return err
	}
	tips, err := h.parseAndValidateDayCloseTips(c.Context(), req.Tips)
	if err != nil {
		return err
	}

	created, err := h.DayCloses.CreateDayClose(c.Context(), CreateDayCloseInput{
		SiteID:             siteID,
		BusinessDate:       bDate,
		Notes:              notes,
		Lines:              lines,
		OpeningCashMinor:   req.OpeningCashMinor,
		CountedCashMinor:   req.CountedCashMinor,
		TipBoxOpeningMinor: req.TipBoxOpeningMinor,
		TipBoxCountedMinor: req.TipBoxCountedMinor,
		Tips:               tips,
		ActorSubject:       identity.Subject(c),
	})
	if err != nil {
		return salesError(err)
	}
	if err := h.enrichTipPartyNames(c.Context(), &created); err != nil {
		return salesError(err)
	}
	if err := h.enrichDayCloseBoxPreview(c.Context(), &created); err != nil {
		return salesError(err)
	}
	populateDayCloseAllowedActions(c.Context(), &created)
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
	if err := requireSiteAnyPermission(c.Context(), dc.SiteID, identity.PermSalesDayCloseRead); err != nil {
		return err
	}
	if err := h.enrichTipPartyNames(c.Context(), &dc); err != nil {
		return salesError(err)
	}
	if err := h.enrichDayCloseBoxPreview(c.Context(), &dc); err != nil {
		return salesError(err)
	}
	if err := h.enrichClosedArtifacts(c.Context(), &dc); err != nil {
		return salesError(err)
	}
	populateDayCloseAllowedActions(c.Context(), &dc)
	return c.JSON(dc)
}

type updateDayCloseRequest struct {
	ExpectedVersion    *int                   `json:"expected_version"`
	Notes              json.RawMessage        `json:"notes"`
	Lines              *[]dayCloseLineReqItem `json:"lines"`
	OpeningCashMinor   json.RawMessage        `json:"opening_cash_minor"`
	CountedCashMinor   json.RawMessage        `json:"counted_cash_minor"`
	TipBoxOpeningMinor json.RawMessage        `json:"tip_box_opening_minor"`
	TipBoxCountedMinor json.RawMessage        `json:"tip_box_counted_minor"`
	Tips               *[]dayCloseTipReqItem  `json:"tips"`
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
	if err := requireSiteAnyPermission(c.Context(), current.SiteID, identity.PermSalesDayCloseWrite); err != nil {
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
	if v, set, iErr := parseOptionalInt64(req.OpeningCashMinor, "opening_cash_minor"); iErr != nil {
		return iErr
	} else if set {
		hasField = true
		patch.SetOpeningCash = true
		patch.OpeningCashMinor = v
	}
	if v, set, iErr := parseOptionalInt64(req.CountedCashMinor, "counted_cash_minor"); iErr != nil {
		return iErr
	} else if set {
		hasField = true
		patch.SetCountedCash = true
		patch.CountedCashMinor = v
	}
	if v, set, iErr := parseOptionalInt64(req.TipBoxOpeningMinor, "tip_box_opening_minor"); iErr != nil {
		return iErr
	} else if set {
		hasField = true
		patch.SetTipBoxOpening = true
		patch.TipBoxOpeningMinor = v
	}
	if v, set, iErr := parseOptionalInt64(req.TipBoxCountedMinor, "tip_box_counted_minor"); iErr != nil {
		return iErr
	} else if set {
		hasField = true
		patch.SetTipBoxCounted = true
		patch.TipBoxCountedMinor = v
	}
	if req.Tips != nil {
		hasField = true
		patch.SetTips = true
		tips, tErr := h.parseAndValidateDayCloseTips(c.Context(), *req.Tips)
		if tErr != nil {
			return tErr
		}
		patch.Tips = tips
	}
	if !hasField {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "at least one field is required")
	}

	updated, err := h.DayCloses.UpdateDayClose(c.Context(), id, patch)
	if err != nil {
		return salesError(err)
	}
	if err := h.enrichTipPartyNames(c.Context(), &updated); err != nil {
		return salesError(err)
	}
	if err := h.enrichDayCloseBoxPreview(c.Context(), &updated); err != nil {
		return salesError(err)
	}
	populateDayCloseAllowedActions(c.Context(), &updated)
	return c.JSON(updated)
}

type closeDayCloseRequest struct {
	ExpectedVersion    *int                  `json:"expected_version"`
	DifferenceNote     *string               `json:"difference_note"`
	OpeningCashMinor   json.RawMessage       `json:"opening_cash_minor"`
	CountedCashMinor   json.RawMessage       `json:"counted_cash_minor"`
	TipBoxOpeningMinor json.RawMessage       `json:"tip_box_opening_minor"`
	TipBoxCountedMinor json.RawMessage       `json:"tip_box_counted_minor"`
	Tips               *[]dayCloseTipReqItem `json:"tips"`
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
	if err := requireSiteAnyPermission(c.Context(), current.SiteID, identity.PermSalesDayCloseFinalize); err != nil {
		return err
	}

	closeInput := CloseDayCloseInput{
		ExpectedVersion: req.ExpectedVersion,
		DifferenceNote:  req.DifferenceNote,
		ActorSubject:    identity.Subject(c),
		Boxes:           h.Boxes,
		Poster:          h.Finance,
		Discrepancies:   h.Discrepancies,
	}
	if v, set, iErr := parseOptionalInt64(req.OpeningCashMinor, "opening_cash_minor"); iErr != nil {
		return iErr
	} else if set {
		closeInput.SetOpeningCash = true
		closeInput.OpeningCashMinor = v
	}
	if v, set, iErr := parseOptionalInt64(req.CountedCashMinor, "counted_cash_minor"); iErr != nil {
		return iErr
	} else if set {
		closeInput.SetCountedCash = true
		closeInput.CountedCashMinor = v
	}
	if v, set, iErr := parseOptionalInt64(req.TipBoxOpeningMinor, "tip_box_opening_minor"); iErr != nil {
		return iErr
	} else if set {
		closeInput.SetTipBoxOpening = true
		closeInput.TipBoxOpeningMinor = v
	}
	if v, set, iErr := parseOptionalInt64(req.TipBoxCountedMinor, "tip_box_counted_minor"); iErr != nil {
		return iErr
	} else if set {
		closeInput.SetTipBoxCounted = true
		closeInput.TipBoxCountedMinor = v
	}
	if req.Tips != nil {
		tips, tErr := h.parseAndValidateDayCloseTips(c.Context(), *req.Tips)
		if tErr != nil {
			return tErr
		}
		closeInput.SetTips = true
		closeInput.Tips = tips
	}

	bDate, err := businessday.ParseDate(current.BusinessDate)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "invalid stored business_date")
	}
	cutoff, err := h.Sites.BusinessDayCutoff(c.Context(), current.SiteID)
	if err != nil {
		return salesError(err)
	}
	windowStart, windowEnd := businessday.BusinessDayRange(bDate, cutoff)
	closeInput.OccurredAt = businessday.BusinessDayEnd(bDate, cutoff)
	closeInput.WindowStart = windowStart
	closeInput.WindowEnd = windowEnd

	closed, err := h.DayCloses.CloseDayClose(c.Context(), id, closeInput)
	if err != nil {
		return salesError(err)
	}
	if err := h.enrichTipPartyNames(c.Context(), &closed); err != nil {
		return salesError(err)
	}
	if err := h.enrichDayCloseBoxPreview(c.Context(), &closed); err != nil {
		return salesError(err)
	}
	if err := h.enrichClosedArtifacts(c.Context(), &closed); err != nil {
		return salesError(err)
	}
	populateDayCloseAllowedActions(c.Context(), &closed)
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
	if err := requireSiteAnyPermission(c.Context(), current.SiteID, identity.PermSalesDayCloseReopen); err != nil {
		return err
	}

	reopened, err := h.DayCloses.ReopenDayClose(c.Context(), id, ReopenDayCloseInput{
		ExpectedVersion: req.ExpectedVersion,
		Reason:          req.Reason,
		ActorSubject:    identity.Subject(c),
		Poster:          h.Finance,
		Discrepancies:   h.Discrepancies,
	})
	if err != nil {
		return salesError(err)
	}
	if err := h.enrichTipPartyNames(c.Context(), &reopened); err != nil {
		return salesError(err)
	}
	if err := h.enrichDayCloseBoxPreview(c.Context(), &reopened); err != nil {
		return salesError(err)
	}
	populateDayCloseAllowedActions(c.Context(), &reopened)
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
	if err := requireSiteAnyPermission(c.Context(), dc.SiteID, identity.PermSalesDayCloseRead); err != nil {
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

func (h Handler) parseAndValidateDayCloseTips(ctx context.Context, raw []dayCloseTipReqItem) ([]DayCloseTipInput, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	allowedMethods, err := h.allowedPaymentMethodsMap()
	if err != nil {
		return nil, err
	}
	inputs := make([]DayCloseTipInput, 0, len(raw))
	for _, item := range raw {
		personID, _, err := parseOptionalUUID(item.PersonPartyID, "person_party_id")
		if err != nil {
			return nil, err
		}
		var mode string
		if item.SplitMode != nil {
			mode = *item.SplitMode
		}
		inputs = append(inputs, DayCloseTipInput{
			PaymentMethod: item.PaymentMethod,
			PersonPartyID: personID,
			SplitMode:     mode,
			AmountMinor:   item.AmountMinor,
		})
	}
	normalized, err := NormalizeAndValidateDayCloseTips(inputs, allowedMethods)
	if err != nil {
		return nil, salesError(err)
	}
	seenParties := make(map[uuid.UUID]struct{})
	for _, tip := range normalized {
		if tip.PersonPartyID == nil {
			continue
		}
		if _, dup := seenParties[*tip.PersonPartyID]; dup {
			continue
		}
		seenParties[*tip.PersonPartyID] = struct{}{}
		if err := h.validatePartyExists(ctx, tip.PersonPartyID); err != nil {
			return nil, err
		}
	}
	return normalized, nil
}

func parseOptionalInt64(raw json.RawMessage, field string) (*int64, bool, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, false, nil
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return nil, true, nil
	}
	var v int64
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return nil, false, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, field+" must be an integer or null")
	}
	return &v, true, nil
}

func (h Handler) enrichTipPartyNames(ctx context.Context, dc *DayClose) error {
	if dc == nil || len(dc.Tips) == 0 {
		return nil
	}
	items := []DayClose{*dc}
	if err := h.enrichTipPartyNamesMany(ctx, items); err != nil {
		return err
	}
	dc.Tips = items[0].Tips
	return nil
}

func (h Handler) enrichTipPartyNamesMany(ctx context.Context, items []DayClose) error {
	if h.Parties == nil || len(items) == 0 {
		return nil
	}
	seen := make(map[uuid.UUID]struct{})
	var ids []uuid.UUID
	for _, dc := range items {
		for _, tip := range dc.Tips {
			if tip.PersonPartyID == nil {
				continue
			}
			if _, dup := seen[*tip.PersonPartyID]; dup {
				continue
			}
			seen[*tip.PersonPartyID] = struct{}{}
			ids = append(ids, *tip.PersonPartyID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	names, err := h.Parties.PartyNames(ctx, ids)
	if err != nil {
		return err
	}
	for i := range items {
		for j := range items[i].Tips {
			if items[i].Tips[j].PersonPartyID == nil {
				continue
			}
			if name, ok := names[*items[i].Tips[j].PersonPartyID]; ok && name != "" {
				n := name
				items[i].Tips[j].PersonName = &n
			}
		}
	}
	return nil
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
	if raw := strings.TrimSpace(c.Query("search")); raw != "" {
		if utf8.RuneCountInString(raw) > 200 {
			return DayCloseListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "search must be at most 200 characters")
		}
		filter.Search = raw
	}
	return filter, nil
}

func (h Handler) enrichDayCloseBoxPreview(ctx context.Context, dc *DayClose) error {
	if dc == nil || h.Sites == nil || h.Boxes == nil {
		return nil
	}
	bDate, err := businessday.ParseDate(dc.BusinessDate)
	if err != nil {
		return err
	}
	cutoff, err := h.Sites.BusinessDayCutoff(ctx, dc.SiteID)
	if err != nil {
		return err
	}
	windowStart, windowEnd := businessday.BusinessDayRange(bDate, cutoff)

	var preferredCashBox *uuid.UUID
	if dc.CashBoxID != nil && *dc.CashBoxID != uuid.Nil {
		id := *dc.CashBoxID
		preferredCashBox = &id
	} else {
		mappings, err := h.DayCloses.ListPaymentMethodAccounts(ctx, dc.SiteID)
		if err != nil {
			return err
		}
		preferredCashBox = PreferredCashAccountFromMappings(mappings)
	}

	boxes, err := h.Boxes.SiteCashBoxesSummary(ctx, SiteCashBoxesQuery{
		SiteID:             dc.SiteID,
		PreferredCashBoxID: preferredCashBox,
		WindowStart:        windowStart,
		WindowEnd:          windowEnd,
		ExcludeDayCloseID:  &dc.ID,
	})
	if err != nil {
		return err
	}

	cashSales := CashSalesMinor(dc.Lines)
	dc.CashSalesMinor = &cashSales
	if boxes.CashBox != nil {
		inVal := boxes.CashBox.InMinor
		outVal := boxes.CashBox.OutMinor
		dc.CashInMinor = &inVal
		dc.CashOutMinor = &outVal
		if dc.Status == DayCloseStatusOpen {
			cbID := boxes.CashBox.AccountID
			dc.CashBoxID = &cbID
			openVal := boxes.CashBox.OpeningMinor
			if dc.OpeningCashMinor != nil {
				openVal = *dc.OpeningCashMinor
			} else {
				dc.OpeningCashMinor = &openVal
			}
			expVal := ExpectedCash(openVal, cashSales, inVal, outVal)
			dc.ExpectedCashMinor = &expVal
			if dc.CountedCashMinor != nil {
				osVal := OverOrShort(*dc.CountedCashMinor, expVal)
				dc.OverShortMinor = &osVal
			}
		}
	} else if dc.Status == DayCloseStatusOpen {
		zero := int64(0)
		dc.CashInMinor = &zero
		dc.CashOutMinor = &zero
	}

	if boxes.TipBox != nil && dc.Status == DayCloseStatusOpen {
		tbID := boxes.TipBox.AccountID
		dc.TipBoxID = &tbID
		tipOpenVal := boxes.TipBox.OpeningMinor
		if dc.TipBoxOpeningMinor != nil {
			tipOpenVal = *dc.TipBoxOpeningMinor
		} else {
			dc.TipBoxOpeningMinor = &tipOpenVal
		}
		tipExpVal := ExpectedCash(tipOpenVal, CashTipsMinor(dc.Tips), boxes.TipBox.InMinor, boxes.TipBox.OutMinor)
		dc.TipBoxExpectedMinor = &tipExpVal
		if dc.TipBoxCountedMinor != nil {
			tipOsVal := OverOrShort(*dc.TipBoxCountedMinor, tipExpVal)
			dc.TipBoxOverShortMinor = &tipOsVal
		}
	}
	return nil
}

func (h Handler) enrichClosedArtifacts(ctx context.Context, dc *DayClose) error {
	if dc == nil || dc.Status != DayCloseStatusClosed {
		return nil
	}
	items := []DayClose{*dc}
	if err := h.enrichClosedArtifactsMany(ctx, items); err != nil {
		return err
	}
	*dc = items[0]
	return nil
}

func (h Handler) enrichClosedArtifactsMany(ctx context.Context, items []DayClose) error {
	if len(items) == 0 {
		return nil
	}
	keys := make([]DayCloseArtifactKey, 0, len(items))
	tipDiffIDs := make([]uuid.UUID, 0)
	for i := range items {
		if items[i].PostedEntryIDs == nil {
			items[i].PostedEntryIDs = []uuid.UUID{}
		}
		if items[i].Valuations == nil {
			items[i].Valuations = []DayCloseValuation{}
		}
		if items[i].Status != DayCloseStatusClosed {
			continue
		}
		keys = append(keys, DayCloseArtifactKey{
			DayCloseID: items[i].ID,
			Version:    items[i].Version,
		})
		if items[i].TipBoxOverShortMinor != nil && *items[i].TipBoxOverShortMinor != 0 && items[i].TipBoxDiscrepancyID == nil {
			tipDiffIDs = append(tipDiffIDs, items[i].ID)
		}
	}

	if len(keys) > 0 && h.Finance != nil {
		artifacts, err := h.Finance.DayCloseArtifacts(ctx, keys)
		if err != nil {
			return err
		}
		for i := range items {
			if items[i].Status != DayCloseStatusClosed {
				continue
			}
			art, ok := artifacts[items[i].ID]
			if !ok {
				continue
			}
			if art.PostedEntryIDs != nil {
				items[i].PostedEntryIDs = art.PostedEntryIDs
			}
			if art.Valuations != nil {
				items[i].Valuations = art.Valuations
			}
		}
	}

	if len(tipDiffIDs) > 0 && h.Discrepancies != nil {
		refsList, err := h.Discrepancies.DiscrepanciesByDayClose(ctx, tipDiffIDs)
		if err != nil {
			return err
		}
		byKey := make(map[uuid.UUID][]DayCloseDiscrepancyRef, len(tipDiffIDs))
		for _, r := range refsList {
			byKey[r.DayCloseID] = append(byKey[r.DayCloseID], r)
		}
		for i := range items {
			if items[i].Status != DayCloseStatusClosed || items[i].TipBoxDiscrepancyID != nil {
				continue
			}
			if items[i].TipBoxOverShortMinor == nil || *items[i].TipBoxOverShortMinor == 0 {
				continue
			}
			for _, r := range byKey[items[i].ID] {
				if r.Version != int64(items[i].Version) {
					continue
				}
				if items[i].DiscrepancyID != nil && r.DiscrepancyID == *items[i].DiscrepancyID {
					continue
				}
				idCopy := r.DiscrepancyID
				items[i].TipBoxDiscrepancyID = &idCopy
				break
			}
		}
	}
	return nil
}

func (h Handler) matchingSiteIDsForSearch(ctx context.Context, rawSearch string) ([]uuid.UUID, error) {
	needle := normalizeSearchText(rawSearch)
	if needle == "" || h.Sites == nil {
		return nil, nil
	}
	sites, err := h.Sites.ListSites(ctx)
	if err != nil {
		return nil, err
	}
	var out []uuid.UUID
	for _, s := range sites {
		if strings.Contains(normalizeSearchText(s.Name), needle) {
			out = append(out, s.ID)
		}
	}
	return out, nil
}

var searchCharReplacer = strings.NewReplacer(
	"ي", "ی",
	"ى", "ی",
	"ك", "ک",
	"أ", "ا",
	"إ", "ا",
	"آ", "ا",
	"ة", "ه",
	"\u200c", "",
	"\u0640", "",
	"۰", "0", "۱", "1", "۲", "2", "۳", "3", "۴", "4",
	"۵", "5", "۶", "6", "۷", "7", "۸", "8", "۹", "9",
	"٠", "0", "١", "1", "٢", "2", "٣", "3", "٤", "4",
	"٥", "5", "٦", "6", "٧", "7", "٨", "8", "٩", "9",
)

func normalizeSearchText(raw string) string {
	replaced := searchCharReplacer.Replace(strings.ToLower(strings.TrimSpace(raw)))
	var b strings.Builder
	b.Grow(len(replaced))
	inSpace := false
	for _, r := range replaced {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if unicode.IsSpace(r) {
			if !inSpace && b.Len() > 0 {
				b.WriteByte(' ')
				inSpace = true
			}
			continue
		}
		inSpace = false
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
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

func requireSiteAnyPermission(ctx context.Context, siteID uuid.UUID, perms ...authorization.Permission) error {
	scope := identity.SiteScope(siteID.String())
	if !identity.HasAuthorization(ctx) {
		return identity.ContextForbiddenAnyError(ctx, []authorization.Scope{scope}, perms...)
	}
	for _, perm := range perms {
		allowed, err := identity.ContextHasPermission(ctx, perm, scope)
		if err == nil && allowed {
			return nil
		}
	}
	return identity.ContextForbiddenAnyError(ctx, []authorization.Scope{scope}, perms...)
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
