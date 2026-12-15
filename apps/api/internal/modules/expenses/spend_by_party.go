package expenses

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

type spendByPartyItem struct {
	PartyID         string   `json:"party_id"`
	PartyName       string   `json:"party_name"`
	PartyRoles      []string `json:"party_roles,omitempty"`
	TotalAmount     int64    `json:"total_amount"`
	TotalMinorUnits int64    `json:"total_minor_units"`
	EntryCount      int      `json:"entry_count"`
}

type spendByPartyResponse struct {
	Unit            string             `json:"unit"`
	Type            string             `json:"type,omitempty"`
	PartyRole       string             `json:"party_role,omitempty"`
	TotalAmount     int64              `json:"total_amount"`
	TotalMinorUnits int64              `json:"total_minor_units"`
	EntryCount      int                `json:"entry_count"`
	Items           []spendByPartyItem `json:"items"`
}

func (h Handler) spendByParty(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "expenses store is unavailable")
	}
	scope, err := siteScopeFor(c.Context(), identity.PermFinanceEntriesRead)
	if err != nil {
		return err
	}

	entryType := strings.ToLower(strings.TrimSpace(c.Query("type")))
	if entryType == "" {
		entryType = EntryTypeOut
	}
	switch entryType {
	case EntryTypeIn, EntryTypeOut, EntryTypeTransfer:
	default:
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "type must be in, out, or transfer")
	}

	natureFilter := strings.ToLower(strings.TrimSpace(c.Query("nature")))
	partyRole := strings.ToLower(strings.TrimSpace(c.Query("party_role")))

	var siteID *uuid.UUID
	if rawSite := strings.TrimSpace(c.Query("site_id")); rawSite != "" {
		id, err := uuid.Parse(rawSite)
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "site_id must be a UUID")
		}
		if scope.Restrict && !containsUUID(scope.SiteIDs, id) {
			return apierr.New(fiber.StatusForbidden, apierr.Forbidden, "site is outside caller scope")
		}
		siteID = &id
	}

	var categoryID *uuid.UUID
	if rawCat := strings.TrimSpace(c.Query("category_id")); rawCat != "" {
		id, err := uuid.Parse(rawCat)
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "category_id must be a UUID")
		}
		categoryID = &id
	}

	var fromPtr, toPtr *time.Time
	if rawFrom := strings.TrimSpace(c.Query("from")); rawFrom != "" {
		t, err := time.Parse("2006-01-02", rawFrom)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD")
		}
		u := t.UTC()
		fromPtr = &u
	}
	if rawTo := strings.TrimSpace(c.Query("to")); rawTo != "" {
		t, err := time.Parse("2006-01-02", rawTo)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD")
		}
		u := t.AddDate(0, 0, 1).UTC()
		toPtr = &u
	}

	sortBy := strings.ToLower(strings.TrimSpace(c.Query("sort_by")))
	if sortBy == "" {
		sortBy = "total_desc"
	}
	switch sortBy {
	case "total_desc", "total_asc", "count_desc":
	default:
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidSort, "sort_by must be total_desc, total_asc, or count_desc")
	}

	limit := 20
	if rawLim := strings.TrimSpace(c.Query("limit")); rawLim != "" {
		n, err := strconv.Atoi(rawLim)
		if err != nil || n < 1 || n > 50 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "limit must be between 1 and 50")
		}
		limit = n
	}

	unit := strings.ToUpper(strings.TrimSpace(c.Query("unit")))
	if unit == "" {
		unit = "TOMAN"
	}
	if unit != "TOMAN" && unit != "IRR" {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "unit must be TOMAN or IRR")
	}

	reportReader, ok := h.Store.(interface {
		ListReportEntries(context.Context, ReportEntryFilter) ([]ReportEntry, error)
	})
	if !ok {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "report entries reader is unavailable")
	}
	entries, err := reportReader.ListReportEntries(c.Context(), ReportEntryFilter{
		From: fromPtr,
		To:   toPtr,
	})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load finance entries")
	}

	hidePayroll := payrollRowsHidden(c.Context())

	type partyAcc struct {
		partyID    string
		partyName  string
		partyRoles []string
		minor      int64
		count      int
	}
	groups := make(map[string]*partyAcc)
	var grandMinor int64
	var grandCount int

	for _, e := range entries {
		effType := e.Type
		sign := int64(1)
		if e.Type == EntryTypeReversal {
			if e.ReversesEntryType == nil {
				continue
			}
			effType = *e.ReversesEntryType
			sign = -1
		}
		if effType != entryType {
			continue
		}
		if hidePayroll && isPayrollReportEntry(e) {
			continue
		}
		if natureFilter != "" && (e.Nature == nil || *e.Nature != natureFilter) {
			continue
		}
		if categoryID != nil && (e.CategoryID == nil || *e.CategoryID != *categoryID) {
			continue
		}
		if partyRole != "" && !containsString(e.PartyRoles, partyRole) {
			continue
		}

		bpWeight := matchingSiteBasisPoints(e, scope, siteID)
		if bpWeight <= 0 {
			continue
		}
		minor := sign * ((e.AmountMinorUnits * int64(bpWeight)) / 10000)

		pid := "unassigned"
		pname := "بدون طرف حساب"
		if e.CounterpartyPartyID != nil && *e.CounterpartyPartyID != uuid.Nil {
			pid = e.CounterpartyPartyID.String()
			pname = strings.TrimSpace(e.CounterpartyName)
		} else if e.PersonPartyID != nil && *e.PersonPartyID != uuid.Nil {
			pid = e.PersonPartyID.String()
			pname = strings.TrimSpace(e.PersonName)
		}
		if pname == "" {
			pname = pid
		}

		acc, ok := groups[pid]
		if !ok {
			acc = &partyAcc{
				partyID:    pid,
				partyName:  pname,
				partyRoles: e.PartyRoles,
			}
			groups[pid] = acc
		}
		acc.minor += minor
		acc.count++
		grandMinor += minor
		grandCount++
	}

	list := make([]*partyAcc, 0, len(groups))
	for _, g := range groups {
		list = append(list, g)
	}
	sort.Slice(list, func(i, j int) bool {
		switch sortBy {
		case "total_asc":
			if list[i].minor != list[j].minor {
				return list[i].minor < list[j].minor
			}
		case "count_desc":
			if list[i].count != list[j].count {
				return list[i].count > list[j].count
			}
		default: // total_desc
			if list[i].minor != list[j].minor {
				return list[i].minor > list[j].minor
			}
		}
		return list[i].partyName < list[j].partyName
	})
	if len(list) > limit {
		list = list[:limit]
	}

	items := make([]spendByPartyItem, 0, len(list))
	for _, g := range list {
		amt := g.minor
		if unit == "TOMAN" {
			amt = g.minor / 10
		}
		items = append(items, spendByPartyItem{
			PartyID:         g.partyID,
			PartyName:       g.partyName,
			PartyRoles:      g.partyRoles,
			TotalAmount:     amt,
			TotalMinorUnits: g.minor,
			EntryCount:      g.count,
		})
	}

	grandAmt := grandMinor
	if unit == "TOMAN" {
		grandAmt = grandMinor / 10
	}

	return c.JSON(spendByPartyResponse{
		Unit:            unit,
		Type:            entryType,
		PartyRole:       partyRole,
		TotalAmount:     grandAmt,
		TotalMinorUnits: grandMinor,
		EntryCount:      grandCount,
		Items:           items,
	})
}

func isPayrollReportEntry(e ReportEntry) bool {
	if e.SourceModule != nil && *e.SourceModule == "people" {
		return true
	}
	return strings.EqualFold(e.CategorySlug, "payroll")
}

func matchingSiteBasisPoints(e ReportEntry, scope SiteScopeFilter, siteID *uuid.UUID) int {
	matchSite := func(id *uuid.UUID) bool {
		if siteID != nil {
			return id != nil && *id == *siteID
		}
		if scope.Restrict {
			return id != nil && containsUUID(scope.SiteIDs, *id)
		}
		return true
	}
	if len(e.Allocations) > 0 {
		sum := 0
		for _, a := range e.Allocations {
			id := a.SiteID
			if matchSite(&id) {
				sum += a.BasisPoints
			}
		}
		return sum
	}
	if e.Type == EntryTypeTransfer || (e.ReversesEntryType != nil && *e.ReversesEntryType == EntryTypeTransfer) {
		if matchSite(e.FromAccountSiteID) || matchSite(e.ToAccountSiteID) {
			return 10000
		}
		return 0
	}
	if matchSite(e.SiteID) {
		return 10000
	}
	return 0
}

func containsUUID(list []uuid.UUID, target uuid.UUID) bool {
	for _, id := range list {
		if id == target {
			return true
		}
	}
	return false
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
