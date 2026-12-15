package reports

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var tehranLocation = time.FixedZone("Asia/Tehran", 3*3600+30*60)

// Handler serves /api/v1/reports endpoints.
type Handler struct {
	Finance      FinanceReader
	Sales        SalesReader
	Structure    StructureReader
	Entitlements entitlements.Entitlements
	Auth         identity.Authenticator
	// Ledger reads the posted journal for reports whose source flag is "ledger".
	// Nil means the entry-based path is the only source.
	Ledger LedgerReader
}

// RegisterRoutes mounts the reports routes on api (/api/v1).
func (h Handler) RegisterRoutes(api fiber.Router) {
	read := h.Auth.MiddlewareAnyScopedAcrossSites(reportQuerySiteScopes, identity.PermReportsRead)

	g := api.Group("/reports")
	g.Get("/profit-and-loss", read, h.profitAndLoss)
	g.Get("/profit-and-loss.csv", read, h.profitAndLossCSV)
	g.Get("/cash", read, h.cash)
	g.Get("/cash.csv", read, h.cashCSV)
	g.Get("/totals", read, h.totals)
	g.Get("/totals.csv", read, h.totalsCSV)
}

func reportQuerySiteScopes(c fiber.Ctx) []authorization.Scope {
	raw := strings.TrimSpace(c.Query("site"))
	if raw == "" {
		raw = strings.TrimSpace(c.Query("site_id"))
	}
	if raw == "" {
		return nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil || parsed == uuid.Nil {
		return nil
	}
	return []authorization.Scope{identity.SiteScope(parsed.String())}
}

func (h Handler) profitAndLoss(c fiber.Ctx) error {
	report, err := h.buildProfitAndLoss(c)
	if err != nil {
		return err
	}
	if strings.EqualFold(strings.TrimSpace(c.Query("format")), "csv") {
		return sendCSV(c, "profit-and-loss.csv", func() ([]byte, error) {
			return ProfitAndLossCSV(report)
		})
	}
	return c.JSON(report)
}

func (h Handler) profitAndLossCSV(c fiber.Ctx) error {
	report, err := h.buildProfitAndLoss(c)
	if err != nil {
		return err
	}
	return sendCSV(c, "profit-and-loss.csv", func() ([]byte, error) {
		return ProfitAndLossCSV(report)
	})
}

func (h Handler) cash(c fiber.Ctx) error {
	report, err := h.buildCash(c)
	if err != nil {
		return err
	}
	if strings.EqualFold(strings.TrimSpace(c.Query("format")), "csv") {
		return sendCSV(c, "cash.csv", func() ([]byte, error) {
			return CashCSV(report)
		})
	}
	return c.JSON(report)
}

func (h Handler) cashCSV(c fiber.Ctx) error {
	report, err := h.buildCash(c)
	if err != nil {
		return err
	}
	return sendCSV(c, "cash.csv", func() ([]byte, error) {
		return CashCSV(report)
	})
}

func (h Handler) totals(c fiber.Ctx) error {
	report, err := h.buildTotals(c)
	if err != nil {
		return err
	}
	if strings.EqualFold(strings.TrimSpace(c.Query("format")), "csv") {
		return sendCSV(c, "totals.csv", func() ([]byte, error) {
			return TotalsCSV(report)
		})
	}
	return c.JSON(report)
}

func (h Handler) totalsCSV(c fiber.Ctx) error {
	report, err := h.buildTotals(c)
	if err != nil {
		return err
	}
	return sendCSV(c, "totals.csv", func() ([]byte, error) {
		return TotalsCSV(report)
	})
}

func sendCSV(c fiber.Ctx, filename string, encode func() ([]byte, error)) error {
	payload, err := encode()
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to encode CSV report")
	}
	c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
	c.Set("Content-Disposition", "attachment; filename="+filename)
	return c.Send(payload)
}

func (h Handler) buildProfitAndLoss(c fiber.Ctx) (ProfitAndLossReport, error) {
	if h.Finance == nil {
		return ProfitAndLossReport{}, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "finance reporting store is unavailable")
	}
	filter, unitDecimals, err := h.parsePeriodReportFilter(c, true)
	if err != nil {
		return ProfitAndLossReport{}, err
	}
	entries, err := h.loadReportEntries(c, FinanceEntryFilter{
		From: filter.From,
		To:   filter.To,
	})
	if err != nil {
		return ProfitAndLossReport{}, err
	}
	report, err := ComputeProfitAndLoss(entries, filter, unitDecimals)
	if err != nil {
		return ProfitAndLossReport{}, mapComputeError(err)
	}

	if h.Sales != nil {
		salesEnabled := true
		if h.Entitlements != nil {
			enabled, entErr := h.Entitlements.Enabled(c.Context(), tenancy.MustOrg(c.Context()), entitlements.ModuleSales)
			if entErr != nil {
				return ProfitAndLossReport{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check sales entitlement")
			}
			salesEnabled = enabled
		}
		if salesEnabled {
			summary, sumErr := h.Sales.SummarizeDayCloses(c.Context(), SalesDayCloseFilter{
				From:      filter.From,
				To:        filter.To,
				SiteID:    filter.SiteID,
				SiteScope: filter.SiteScope,
			})
			if sumErr != nil {
				return ProfitAndLossReport{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load sales day close summary")
			}
			report.SalesSummary = summary
		}
	}
	return report, nil
}

// rejectCashUnit accepts only the account currency (IRR or TOMAN) on the cash
// report. Reference units such as USD are refused: cash is a count of money held.
func rejectCashUnit(c fiber.Ctx) error {
	raw := strings.ToUpper(strings.TrimSpace(c.Query("unit")))
	if raw == "" || raw == UnitIRR || raw == UnitTOMAN {
		return nil
	}
	return apierr.New(fiber.StatusBadRequest, apierr.UnitNotSupported, "The cash report shows money in the account currency only.")
}

func (h Handler) buildCash(c fiber.Ctx) (CashReport, error) {
	if err := rejectCashUnit(c); err != nil {
		return CashReport{}, err
	}
	if h.Finance == nil {
		return CashReport{}, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "finance reporting store is unavailable")
	}
	siteID, err := parseQuerySiteID(c)
	if err != nil {
		return CashReport{}, err
	}
	var atPtr *time.Time
	if rawAt := strings.TrimSpace(c.Query("at")); rawAt != "" {
		parsed, err := parseFilterTime(rawAt, true, true)
		if err != nil {
			return CashReport{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "at must be YYYY-MM-DD or an ISO-8601 instant")
		}
		atPtr = &parsed
	}
	scope, err := siteScopeFor(c.Context(), identity.PermReportsRead)
	if err != nil {
		return CashReport{}, err
	}
	accounts, err := h.Finance.ListMoneyAccountBalances(c.Context(), atPtr)
	if err != nil {
		return CashReport{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load money account balances")
	}
	source, err := h.reportSource(c)
	if err != nil {
		return CashReport{}, err
	}
	if source == ReportSourceLedger {
		balances, balErr := h.Ledger.BalancesByMoneyAccount(c.Context(), atPtr)
		if balErr != nil {
			return CashReport{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load ledger money account balances")
		}
		accounts = WithJournalBalances(accounts, balances)
	}
	var sites []SiteInfo
	if h.Structure != nil {
		sites, err = h.Structure.ListSites(c.Context())
		if err != nil {
			return CashReport{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load organization sites")
		}
	}
	return ComputeCash(accounts, sites, ReportFilter{
		At:        atPtr,
		SiteID:    siteID,
		SiteScope: scope,
	}), nil
}

func (h Handler) buildTotals(c fiber.Ctx) (TotalsReport, error) {
	if h.Finance == nil {
		return TotalsReport{}, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "finance reporting store is unavailable")
	}
	groupBy := strings.ToLower(strings.TrimSpace(c.Query("group_by")))
	if groupBy == "" {
		groupBy = GroupBySite
	}
	switch groupBy {
	case GroupBySite, GroupByCategory, GroupByRecorder, GroupByNature, GroupByParty, GroupByMonth, GroupByPaymentStatus:
	default:
		return TotalsReport{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "group_by must be site, category, recorder, nature, party, month, or payment_status")
	}

	filter, unitDecimals, err := h.parsePeriodReportFilter(c, true)
	if err != nil {
		return TotalsReport{}, err
	}
	if rawType := strings.ToLower(strings.TrimSpace(c.Query("type"))); rawType != "" {
		switch rawType {
		case EntryTypeIn, EntryTypeOut, EntryTypeTransfer:
			filter.EntryType = rawType
		default:
			return TotalsReport{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "type must be in, out, or transfer")
		}
	}
	if rawNature := strings.ToLower(strings.TrimSpace(c.Query("nature"))); rawNature != "" {
		filter.Nature = rawNature
	}
	if rawCat := strings.TrimSpace(c.Query("category_id")); rawCat != "" {
		cid, err := uuid.Parse(rawCat)
		if err != nil || cid == uuid.Nil {
			return TotalsReport{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "category_id must be a UUID")
		}
		filter.CategoryID = &cid
	}
	if rawRole := strings.ToLower(strings.TrimSpace(c.Query("party_role"))); rawRole != "" {
		filter.PartyRole = rawRole
	}
	if rawSort := strings.ToLower(strings.TrimSpace(c.Query("sort_by"))); rawSort != "" {
		switch rawSort {
		case "total_desc", "amount_desc", "total_asc", "amount_asc", "count_desc":
			filter.SortBy = rawSort
		default:
			return TotalsReport{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidSort, "sort_by must be total_desc, total_asc, or count_desc")
		}
	}
	if rawLimit := strings.TrimSpace(c.Query("limit")); rawLimit != "" {
		lim, err := strconv.Atoi(rawLimit)
		if err != nil || lim < 1 || lim > 100 {
			return TotalsReport{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "limit must be between 1 and 100")
		}
		filter.Limit = lim
	}
	entries, err := h.loadReportEntries(c, FinanceEntryFilter{
		From: filter.From,
		To:   filter.To,
	})
	if err != nil {
		return TotalsReport{}, err
	}
	var sites []SiteInfo
	if h.Structure != nil {
		sites, err = h.Structure.ListSites(c.Context())
		if err != nil {
			return TotalsReport{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load organization sites")
		}
	}
	report, err := ComputeTotals(entries, sites, groupBy, filter, unitDecimals)
	if err != nil {
		return TotalsReport{}, mapComputeError(err)
	}
	return report, nil
}

// reportSource returns the tenant's report source (flag reports.source). Without
// a ledger reader, or on a read failure, the request fails rather than falling
// back silently: a flag that cannot be read must not change the numbers.
func (h Handler) reportSource(c fiber.Ctx) (string, error) {
	if h.Ledger == nil {
		return ReportSourceEntries, nil
	}
	raw, err := h.Ledger.ReportSource(c.Context())
	if err != nil {
		return "", apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to read report source")
	}
	return ReportSource(raw), nil
}

// loadReportEntries returns the entry read model for the tenant's report source.
// The entries port always runs: on the ledger path it supplies the category,
// recorder, allocation and valuation fields that the journal does not carry.
func (h Handler) loadReportEntries(c fiber.Ctx, filter FinanceEntryFilter) ([]EntryRecord, error) {
	entries, err := h.Finance.ListReportEntries(c.Context(), filter)
	if err != nil {
		return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load finance entries")
	}
	source, err := h.reportSource(c)
	if err != nil {
		return nil, err
	}
	if source == ReportSourceEntries {
		return entries, nil
	}
	journal, err := h.Ledger.JournalEntries(c.Context())
	if err != nil {
		return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load ledger journal")
	}
	meta := make(map[uuid.UUID]EntryRecord, len(entries))
	for _, e := range entries {
		meta[e.ID] = e
	}
	out, err := EntriesFromJournal(journal, meta)
	if err != nil {
		return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "ledger journal is inconsistent")
	}
	return out, nil
}

func (h Handler) parsePeriodReportFilter(c fiber.Ctx, withUnit bool) (ReportFilter, int, error) {
	var fromPtr, toPtr *time.Time
	if raw := strings.TrimSpace(c.Query("from")); raw != "" {
		parsed, err := parseFilterTime(raw, false, false)
		if err != nil {
			return ReportFilter{}, 0, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD or an ISO-8601 instant")
		}
		fromPtr = &parsed
	}
	if raw := strings.TrimSpace(c.Query("to")); raw != "" {
		parsed, err := parseFilterTime(raw, true, false)
		if err != nil {
			return ReportFilter{}, 0, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD or an ISO-8601 instant")
		}
		toPtr = &parsed
	}
	if fromPtr != nil && toPtr != nil && !fromPtr.Before(*toPtr) {
		return ReportFilter{}, 0, apierr.New(fiber.StatusBadRequest, apierr.InvalidDateRange, "from must be before to")
	}
	siteID, err := parseQuerySiteID(c)
	if err != nil {
		return ReportFilter{}, 0, err
	}
	scope, err := siteScopeFor(c.Context(), identity.PermReportsRead)
	if err != nil {
		return ReportFilter{}, 0, err
	}

	unit := UnitTOMAN
	decimals := 0
	if withUnit {
		unit, decimals, err = h.resolveQueryUnit(c)
		if err != nil {
			return ReportFilter{}, 0, err
		}
	}

	return ReportFilter{
		From:           fromPtr,
		To:             toPtr,
		SiteID:         siteID,
		Unit:           unit,
		SiteScope:      scope,
		CanReadPayroll: canUnmaskPayroll(c.Context()),
	}, decimals, nil
}

func (h Handler) resolveQueryUnit(c fiber.Ctx) (string, int, error) {
	raw := strings.ToUpper(strings.TrimSpace(c.Query("unit")))
	if raw == "" || raw == UnitTOMAN {
		return UnitTOMAN, 0, nil
	}
	if raw == UnitIRR {
		return UnitIRR, 0, nil
	}
	units, err := h.Finance.ListValuationUnits(c.Context())
	if err != nil {
		return "", 0, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load valuation units")
	}
	for _, u := range units {
		if strings.EqualFold(u.Code, raw) {
			return u.Code, u.Decimals, nil
		}
	}
	return "", 0, apierr.New(fiber.StatusBadRequest, apierr.ValuationUnitNotFound, "unsupported valuation unit")
}

func parseQuerySiteID(c fiber.Ctx) (*uuid.UUID, error) {
	rawSite := strings.TrimSpace(c.Query("site"))
	rawSiteID := strings.TrimSpace(c.Query("site_id"))
	if rawSite != "" && rawSiteID != "" && rawSite != rawSiteID {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "site and site_id cannot conflict")
	}
	raw := rawSite
	if raw == "" {
		raw = rawSiteID
	}
	if raw == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil || parsed == uuid.Nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "site must be a valid UUID")
	}
	return &parsed, nil
}

func parseFilterTime(value string, endOfDay bool, inclusiveEnd bool) (time.Time, error) {
	if date, err := time.ParseInLocation("2006-01-02", value, tehranLocation); err == nil {
		if endOfDay {
			nextDay := date.AddDate(0, 0, 1)
			if inclusiveEnd {
				return nextDay.Add(-time.Nanosecond).UTC(), nil
			}
			return nextDay.UTC(), nil
		}
		return date.UTC(), nil
	}
	instant, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, err
	}
	return instant.UTC(), nil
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
		id, parseErr := uuid.Parse(value)
		if parseErr != nil || id == uuid.Nil {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return SiteScopeFilter{Restrict: true, SiteIDs: ids}, nil
}

func canUnmaskPayroll(ctx context.Context) bool {
	allowed, err := identity.ContextHasPermission(ctx, identity.PermPeoplePayrollRead)
	return err == nil && allowed
}

func mapComputeError(err error) error {
	switch {
	case errors.Is(err, ErrInvalidGroupBy):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, err.Error())
	case errors.Is(err, ErrInvalidUnit):
		return apierr.New(fiber.StatusBadRequest, apierr.ValuationUnitNotFound, err.Error())
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to compute report")
	}
}
