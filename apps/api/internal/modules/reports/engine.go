package reports

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/jalali"
)

var (
	// ErrInvalidGroupBy indicates an unsupported group_by parameter for totals.
	ErrInvalidGroupBy = errors.New("group_by must be one of site, category, recorder, nature, party, month, payment_status")
	// ErrInvalidUnit indicates an invalid or unknown valuation unit.
	ErrInvalidUnit = errors.New("unsupported valuation unit")
)

var natureMappings = map[string]map[string]NatureSectionMapping{
	NatureSales: {
		EntryTypeIn:  {Section: SectionSales, AffectsProfit: true, SignInSection: 1, ProfitSign: 1},
		EntryTypeOut: {Section: SectionSalesRefunds, AffectsProfit: true, SignInSection: 1, ProfitSign: -1},
	},
	NatureCostOfSales: {
		EntryTypeOut: {Section: SectionCostOfSales, AffectsProfit: true, SignInSection: 1, ProfitSign: -1},
		EntryTypeIn:  {Section: SectionCostOfSales, AffectsProfit: true, SignInSection: -1, ProfitSign: 1},
	},
	NatureStaff: {
		EntryTypeOut: {Section: SectionStaff, AffectsProfit: true, SignInSection: 1, ProfitSign: -1},
		EntryTypeIn:  {Section: SectionStaff, AffectsProfit: true, SignInSection: -1, ProfitSign: 1},
	},
	NatureOperating: {
		EntryTypeOut: {Section: SectionOperating, AffectsProfit: true, SignInSection: 1, ProfitSign: -1},
		EntryTypeIn:  {Section: SectionOperating, AffectsProfit: true, SignInSection: -1, ProfitSign: 1},
	},
	NatureOtherIncome: {
		EntryTypeIn:  {Section: SectionOtherIncome, AffectsProfit: true, SignInSection: 1, ProfitSign: 1},
		EntryTypeOut: {Section: SectionOtherIncome, AffectsProfit: true, SignInSection: -1, ProfitSign: -1},
	},
	NatureTax: {
		EntryTypeOut: {Section: SectionTax, AffectsProfit: true, SignInSection: 1, ProfitSign: -1},
		EntryTypeIn:  {Section: SectionTax, AffectsProfit: true, SignInSection: -1, ProfitSign: 1},
	},
	NatureAssets: {
		EntryTypeIn:  {Section: SectionOutsideProfit, AffectsProfit: false, SignInSection: 1, ProfitSign: 0},
		EntryTypeOut: {Section: SectionOutsideProfit, AffectsProfit: false, SignInSection: -1, ProfitSign: 0},
	},
	NatureOwner: {
		EntryTypeIn:  {Section: SectionOutsideProfit, AffectsProfit: false, SignInSection: 1, ProfitSign: 0},
		EntryTypeOut: {Section: SectionOutsideProfit, AffectsProfit: false, SignInSection: -1, ProfitSign: 0},
	},
	NatureFinancing: {
		EntryTypeIn:  {Section: SectionOutsideProfit, AffectsProfit: false, SignInSection: 1, ProfitSign: 0},
		EntryTypeOut: {Section: SectionOutsideProfit, AffectsProfit: false, SignInSection: -1, ProfitSign: 0},
	},
	NatureHeldForOthers: {
		EntryTypeIn:  {Section: SectionOutsideProfit, AffectsProfit: false, SignInSection: 1, ProfitSign: 0},
		EntryTypeOut: {Section: SectionOutsideProfit, AffectsProfit: false, SignInSection: -1, ProfitSign: 0},
	},
}

type natureLabel struct {
	FA string
	EN string
}

var natureLabels = map[string]natureLabel{
	NatureSales:         {FA: "فروش", EN: "Sales"},
	NatureCostOfSales:   {FA: "مواد اولیه و بسته‌بندی", EN: "Cost of sales"},
	NatureStaff:         {FA: "پرسنل", EN: "Staff"},
	NatureOperating:     {FA: "هزینه‌های جاری", EN: "Operating"},
	NatureOtherIncome:   {FA: "سایر درآمدها", EN: "Other income"},
	NatureTax:           {FA: "مالیات و عوارض", EN: "Tax"},
	NatureAssets:        {FA: "دارایی و تجهیزات", EN: "Assets"},
	NatureOwner:         {FA: "شرکا", EN: "Owner"},
	NatureFinancing:     {FA: "وام، ودیعه، مساعده", EN: "Financing"},
	NatureHeldForOthers: {FA: "امانی (انعام)", EN: "Held for others"},
}

// MapNatureToSection maps an entry type and category nature onto the fixed P&L
// report sections (Money doc §3).
func MapNatureToSection(entryType string, nature *string) (NatureSectionMapping, bool) {
	if entryType == EntryTypeTransfer {
		return NatureSectionMapping{
			Section:       SectionOutsideProfit,
			AffectsProfit: false,
			SignInSection: 0,
			ProfitSign:    0,
		}, true
	}
	if nature == nil {
		return NatureSectionMapping{}, false
	}
	byType, ok := natureMappings[strings.TrimSpace(*nature)]
	if !ok {
		return NatureSectionMapping{}, false
	}
	mapping, ok := byType[entryType]
	if !ok {
		return NatureSectionMapping{}, false
	}
	return mapping, true
}

func resolveEntryMapping(entry EntryRecord) (effectiveType string, mapping NatureSectionMapping, ok bool) {
	if entry.Type == EntryTypeReversal {
		if entry.ReversesEntryType == nil {
			return "", NatureSectionMapping{}, false
		}
		base, found := MapNatureToSection(*entry.ReversesEntryType, entry.Nature)
		if !found {
			return "", NatureSectionMapping{}, false
		}
		base.SignInSection = -base.SignInSection
		base.ProfitSign = -base.ProfitSign
		return *entry.ReversesEntryType, base, true
	}
	m, found := MapNatureToSection(entry.Type, entry.Nature)
	return entry.Type, m, found
}

type siteSlice struct {
	SiteID      *uuid.UUID
	Weight      *big.Rat
	TransferIn  bool
	TransferOut bool
}

func resolveUnit(raw string) (string, error) {
	u := strings.ToUpper(strings.TrimSpace(raw))
	if u == "" {
		return UnitTOMAN, nil
	}
	return u, nil
}

func validateComputeUnit(unit string, decimals int) error {
	if unit != UnitIRR && unit != UnitTOMAN && (decimals < 0 || decimals > 6) {
		return ErrInvalidUnit
	}
	return nil
}

func containsUUID(list []uuid.UUID, id uuid.UUID) bool {
	for _, candidate := range list {
		if candidate == id {
			return true
		}
	}
	return false
}

func sitePermitted(siteID *uuid.UUID, filter ReportFilter) bool {
	if filter.SiteID != nil {
		if siteID == nil || *siteID != *filter.SiteID {
			return false
		}
	}
	if filter.SiteScope.Restrict {
		if siteID == nil || !containsUUID(filter.SiteScope.SiteIDs, *siteID) {
			return false
		}
	}
	return true
}

func occurredInWindow(occurredAt time.Time, filter ReportFilter) bool {
	if filter.From != nil && occurredAt.Before(*filter.From) {
		return false
	}
	if filter.To != nil && !occurredAt.Before(*filter.To) {
		return false
	}
	return true
}

func resolveTransferSiteSlices(entry EntryRecord, filter ReportFilter, splitBySite bool) []siteSlice {
	if filter.SiteID == nil && !filter.SiteScope.Restrict {
		if !splitBySite {
			return []siteSlice{{
				SiteID:      nil,
				Weight:      big.NewRat(1, 1),
				TransferIn:  true,
				TransferOut: true,
			}}
		}
		if sameOptionalSite(entry.FromAccountSiteID, entry.ToAccountSiteID) {
			return []siteSlice{{
				SiteID:      entry.FromAccountSiteID,
				Weight:      big.NewRat(1, 1),
				TransferIn:  true,
				TransferOut: true,
			}}
		}
		return []siteSlice{
			{SiteID: entry.FromAccountSiteID, Weight: big.NewRat(1, 1), TransferOut: true},
			{SiteID: entry.ToAccountSiteID, Weight: big.NewRat(1, 1), TransferIn: true},
		}
	}
	fromOK := sitePermitted(entry.FromAccountSiteID, filter)
	toOK := sitePermitted(entry.ToAccountSiteID, filter)
	if !fromOK && !toOK {
		return nil
	}
	if fromOK && toOK && entry.FromAccountSiteID != nil && entry.ToAccountSiteID != nil && *entry.FromAccountSiteID == *entry.ToAccountSiteID {
		id := *entry.FromAccountSiteID
		return []siteSlice{{
			SiteID:      &id,
			Weight:      big.NewRat(1, 1),
			TransferIn:  true,
			TransferOut: true,
		}}
	}
	var out []siteSlice
	if fromOK {
		id := *entry.FromAccountSiteID
		out = append(out, siteSlice{SiteID: &id, Weight: big.NewRat(1, 1), TransferOut: true})
	}
	if toOK {
		id := *entry.ToAccountSiteID
		out = append(out, siteSlice{SiteID: &id, Weight: big.NewRat(1, 1), TransferIn: true})
	}
	return out
}

func sameOptionalSite(a, b *uuid.UUID) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func resolveEntrySiteSlices(entry EntryRecord, filter ReportFilter, splitTransfersBySite bool) []siteSlice {
	if !occurredInWindow(entry.OccurredAt, filter) {
		return nil
	}
	if entry.Type == EntryTypeTransfer {
		return resolveTransferSiteSlices(entry, filter, splitTransfersBySite)
	}

	if len(entry.Allocations) > 0 {
		var out []siteSlice
		for _, alloc := range entry.Allocations {
			if alloc.BasisPoints <= 0 {
				continue
			}
			siteID := alloc.SiteID
			if !sitePermitted(&siteID, filter) {
				continue
			}
			out = append(out, siteSlice{
				SiteID: &siteID,
				Weight: big.NewRat(int64(alloc.BasisPoints), 10000),
			})
		}
		return out
	}

	if !sitePermitted(entry.SiteID, filter) {
		return nil
	}
	return []siteSlice{{
		SiteID: entry.SiteID,
		Weight: big.NewRat(1, 1),
	}}
}

func combineSliceWeight(slices []siteSlice) *big.Rat {
	total := new(big.Rat)
	for _, sl := range slices {
		total.Add(total, sl.Weight)
	}
	return total
}

func entryUnitValue(entry EntryRecord, unit string) (amount *big.Rat, stale bool, missing bool) {
	irr := big.NewRat(entry.AmountMinorUnits, 1)
	switch unit {
	case UnitIRR:
		return irr, false, false
	case UnitTOMAN:
		return new(big.Rat).Quo(irr, big.NewRat(10, 1)), false, false
	default:
		for _, v := range entry.Valuations {
			if !strings.EqualFold(v.UnitCode, unit) {
				continue
			}
			if v.Missing || v.EquivalentAmount == nil {
				return new(big.Rat), false, true
			}
			rat, ok := new(big.Rat).SetString(strings.TrimSpace(*v.EquivalentAmount))
			if !ok {
				return new(big.Rat), false, true
			}
			return rat, v.IsStale, false
		}
		return new(big.Rat), false, true
	}
}

func isPayrollEntry(entry EntryRecord) bool {
	if entry.SourceModule != nil && strings.EqualFold(strings.TrimSpace(*entry.SourceModule), "people") {
		return true
	}
	if len(entry.Extras) > 0 {
		if src, ok := entry.Extras["source_module"].(string); ok && strings.EqualFold(strings.TrimSpace(src), "people") {
			return true
		}
		if flag, ok := entry.Extras["is_payroll"].(bool); ok && flag {
			return true
		}
		if runID, ok := entry.Extras["payroll_run_id"]; ok && runID != nil {
			return true
		}
	}
	switch strings.ToLower(strings.TrimSpace(entry.StandardCode)) {
	case "salary", "overtime_bonus", "employer_insurance":
		return true
	}
	switch strings.ToLower(strings.TrimSpace(entry.CategorySlug)) {
	case "salary", "overtime-bonus", "employer-insurance":
		return true
	}
	return false
}

type categoryAcc struct {
	CategoryID     string
	CategorySlug   string
	CategoryNameFA string
	CategoryNameEN string
	Amount         *big.Rat
	EntryCount     int
	Masked         bool
	MaskedCount    int
	StaleCount     int
	MissingCount   int
}

type sectionAcc struct {
	Total        *big.Rat
	EntryCount   int
	StaleCount   int
	MissingCount int
	Categories   map[string]*categoryAcc
}

func newSectionAcc() *sectionAcc {
	return &sectionAcc{
		Total:      new(big.Rat),
		Categories: make(map[string]*categoryAcc),
	}
}

func (s *sectionAcc) add(entry EntryRecord, delta *big.Rat, stale, missing, masked bool) {
	s.Total.Add(s.Total, delta)
	s.EntryCount++
	if stale {
		s.StaleCount++
	}
	if missing {
		s.MissingCount++
	}
	catID := "uncategorized"
	if entry.CategoryID != nil && *entry.CategoryID != uuid.Nil {
		catID = entry.CategoryID.String()
	}
	row, ok := s.Categories[catID]
	if !ok {
		row = &categoryAcc{
			CategoryID:     catID,
			CategorySlug:   entry.CategorySlug,
			CategoryNameFA: entry.CategoryNameFA,
			CategoryNameEN: entry.CategoryNameEN,
			Amount:         new(big.Rat),
		}
		s.Categories[catID] = row
	}
	row.Amount.Add(row.Amount, delta)
	row.EntryCount++
	if masked {
		row.Masked = true
		row.MaskedCount++
	}
	if stale {
		row.StaleCount++
	}
	if missing {
		row.MissingCount++
	}
}

func (s *sectionAcc) rows(unit string, decimals int) []PLCategoryRow {
	out := make([]PLCategoryRow, 0, len(s.Categories))
	for _, c := range s.Categories {
		out = append(out, PLCategoryRow{
			CategoryID:     c.CategoryID,
			CategorySlug:   c.CategorySlug,
			CategoryNameFA: c.CategoryNameFA,
			CategoryNameEN: c.CategoryNameEN,
			Amount:         formatAmount(c.Amount, unit, decimals),
			EntryCount:     c.EntryCount,
			Masked:         c.Masked,
			MaskedCount:    c.MaskedCount,
			StaleCount:     c.StaleCount,
			MissingCount:   c.MissingCount,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CategorySlug != out[j].CategorySlug {
			return out[i].CategorySlug < out[j].CategorySlug
		}
		return out[i].CategoryID < out[j].CategoryID
	})
	return out
}

type flowBucketAcc struct {
	In           *big.Rat
	Out          *big.Rat
	EntryCount   int
	StaleCount   int
	MissingCount int
	Categories   map[string]*categoryAcc
}

func newFlowBucketAcc() *flowBucketAcc {
	return &flowBucketAcc{
		In:         new(big.Rat),
		Out:        new(big.Rat),
		Categories: make(map[string]*categoryAcc),
	}
}

func (b *flowBucketAcc) add(entry EntryRecord, inDelta, outDelta *big.Rat, stale, missing bool) {
	b.In.Add(b.In, inDelta)
	b.Out.Add(b.Out, outDelta)
	b.EntryCount++
	if stale {
		b.StaleCount++
	}
	if missing {
		b.MissingCount++
	}
	if entry.CategoryID == nil || *entry.CategoryID == uuid.Nil {
		return
	}
	catID := entry.CategoryID.String()
	row, ok := b.Categories[catID]
	if !ok {
		row = &categoryAcc{
			CategoryID:     catID,
			CategorySlug:   entry.CategorySlug,
			CategoryNameFA: entry.CategoryNameFA,
			CategoryNameEN: entry.CategoryNameEN,
			Amount:         new(big.Rat),
		}
		b.Categories[catID] = row
	}
	netDelta := new(big.Rat).Sub(inDelta, outDelta)
	row.Amount.Add(row.Amount, netDelta)
	row.EntryCount++
	if stale {
		row.StaleCount++
	}
	if missing {
		row.MissingCount++
	}
}

func (b *flowBucketAcc) finalize(unit string, decimals int) PLFlowBucket {
	net := new(big.Rat).Sub(b.In, b.Out)
	var rows []PLCategoryRow
	if len(b.Categories) > 0 {
		rows = make([]PLCategoryRow, 0, len(b.Categories))
		for _, c := range b.Categories {
			rows = append(rows, PLCategoryRow{
				CategoryID:     c.CategoryID,
				CategorySlug:   c.CategorySlug,
				CategoryNameFA: c.CategoryNameFA,
				CategoryNameEN: c.CategoryNameEN,
				Amount:         formatAmount(c.Amount, unit, decimals),
				EntryCount:     c.EntryCount,
				StaleCount:     c.StaleCount,
				MissingCount:   c.MissingCount,
			})
		}
		sort.Slice(rows, func(i, j int) bool {
			if rows[i].CategorySlug != rows[j].CategorySlug {
				return rows[i].CategorySlug < rows[j].CategorySlug
			}
			return rows[i].CategoryID < rows[j].CategoryID
		})
	}
	return PLFlowBucket{
		In:           formatAmount(b.In, unit, decimals),
		Out:          formatAmount(b.Out, unit, decimals),
		Net:          formatAmount(net, unit, decimals),
		EntryCount:   b.EntryCount,
		StaleCount:   b.StaleCount,
		MissingCount: b.MissingCount,
		Rows:         rows,
	}
}

// ComputeProfitAndLoss computes a P&L report in pure Go from entries and unit metadata.
func ComputeProfitAndLoss(entries []EntryRecord, filter ReportFilter, unitDecimals int) (ProfitAndLossReport, error) {
	unit, err := resolveUnit(filter.Unit)
	if err != nil {
		return ProfitAndLossReport{}, err
	}
	if err := validateComputeUnit(unit, unitDecimals); err != nil {
		return ProfitAndLossReport{}, err
	}
	if unit == UnitIRR || unit == UnitTOMAN {
		unitDecimals = 0
	}

	salesSec := newSectionAcc()
	refundsSec := newSectionAcc()
	cogsSec := newSectionAcc()
	staffSec := newSectionAcc()
	opSec := newSectionAcc()
	otherIncomeSec := newSectionAcc()
	taxSec := newSectionAcc()

	outsideAssets := newFlowBucketAcc()
	outsideOwner := newFlowBucketAcc()
	outsideFinancing := newFlowBucketAcc()
	outsideHeld := newFlowBucketAcc()
	outsideTransfers := newFlowBucketAcc()

	type personAcc struct {
		ID           string
		Name         string
		Amount       *big.Rat
		EntryCount   int
		StaleCount   int
		MissingCount int
	}
	staffByPerson := make(map[string]*personAcc)
	maskedCount := 0

	var (
		warnStale      int
		warnMissing    int
		warnMissingIRR = new(big.Rat)
	)

	for _, entry := range entries {
		slices := resolveEntrySiteSlices(entry, filter, false)
		if len(slices) == 0 {
			continue
		}

		if entry.Type == EntryTypeTransfer {
			unitVal, stale, missing := entryUnitValue(entry, unit)
			var inDelta, outDelta *big.Rat
			inDelta = new(big.Rat)
			outDelta = new(big.Rat)
			for _, sl := range slices {
				weighted := new(big.Rat).Mul(unitVal, sl.Weight)
				if sl.TransferIn {
					inDelta.Add(inDelta, weighted)
				}
				if sl.TransferOut {
					outDelta.Add(outDelta, weighted)
				}
			}
			outsideTransfers.add(entry, inDelta, outDelta, stale, missing)
			if stale {
				warnStale++
			}
			if missing {
				warnMissing++
				warnMissingIRR.Add(warnMissingIRR, big.NewRat(entry.AmountMinorUnits, 1))
			}
			continue
		}

		effType, mapping, ok := resolveEntryMapping(entry)
		if !ok {
			continue
		}

		weight := combineSliceWeight(slices)
		if weight.Sign() <= 0 {
			continue
		}

		unitVal, stale, missing := entryUnitValue(entry, unit)
		weightedVal := new(big.Rat).Mul(unitVal, weight)
		if stale {
			warnStale++
		}
		if missing {
			warnMissing++
			irrDelta := new(big.Rat).Mul(big.NewRat(entry.AmountMinorUnits, 1), weight)
			if entry.Type == EntryTypeReversal {
				irrDelta.Neg(irrDelta)
			}
			warnMissingIRR.Add(warnMissingIRR, irrDelta)
		}

		if !mapping.AffectsProfit {
			inDelta := new(big.Rat)
			outDelta := new(big.Rat)
			if mapping.SignInSection > 0 {
				inDelta.Set(weightedVal)
			} else if mapping.SignInSection < 0 {
				outDelta.Set(weightedVal)
			}
			// Reversal flips SignInSection; subtracting from the original direction
			// keeps inflows and outflows accurate if a day-close tip entry is reversed.
			if entry.Type == EntryTypeReversal {
				switch effType {
				case EntryTypeIn:
					inDelta.Neg(weightedVal)
					outDelta.SetInt64(0)
				case EntryTypeOut:
					outDelta.Neg(weightedVal)
					inDelta.SetInt64(0)
				}
			}
			switch strings.TrimSpace(*entry.Nature) {
			case NatureAssets:
				outsideAssets.add(entry, inDelta, outDelta, stale, missing)
			case NatureOwner:
				outsideOwner.add(entry, inDelta, outDelta, stale, missing)
			case NatureFinancing:
				outsideFinancing.add(entry, inDelta, outDelta, stale, missing)
			case NatureHeldForOthers:
				outsideHeld.add(entry, inDelta, outDelta, stale, missing)
			}
			continue
		}

		signedDelta := new(big.Rat).Mul(weightedVal, big.NewRat(int64(mapping.SignInSection), 1))
		switch mapping.Section {
		case SectionSales:
			salesSec.add(entry, signedDelta, stale, missing, false)
		case SectionSalesRefunds:
			refundsSec.add(entry, signedDelta, stale, missing, false)
		case SectionCostOfSales:
			cogsSec.add(entry, signedDelta, stale, missing, false)
		case SectionStaff:
			payroll := isPayrollEntry(entry)
			maskedRow := payroll && !filter.CanReadPayroll
			if maskedRow {
				maskedCount++
			}
			staffSec.add(entry, signedDelta, stale, missing, maskedRow)
			if filter.CanReadPayroll && entry.PersonPartyID != nil && *entry.PersonPartyID != uuid.Nil {
				pid := entry.PersonPartyID.String()
				pa, found := staffByPerson[pid]
				if !found {
					pa = &personAcc{
						ID:     pid,
						Name:   entry.PersonName,
						Amount: new(big.Rat),
					}
					staffByPerson[pid] = pa
				}
				if pa.Name == "" && entry.PersonName != "" {
					pa.Name = entry.PersonName
				}
				pa.Amount.Add(pa.Amount, signedDelta)
				pa.EntryCount++
				if stale {
					pa.StaleCount++
				}
				if missing {
					pa.MissingCount++
				}
			}
		case SectionOperating:
			opSec.add(entry, signedDelta, stale, missing, false)
		case SectionOtherIncome:
			otherIncomeSec.add(entry, signedDelta, stale, missing, false)
		case SectionTax:
			taxSec.add(entry, signedDelta, stale, missing, false)
		}
	}

	netSales := new(big.Rat).Sub(salesSec.Total, refundsSec.Total)
	grossProfit := new(big.Rat).Sub(netSales, cogsSec.Total)
	operatingProfit := new(big.Rat).Sub(new(big.Rat).Sub(grossProfit, staffSec.Total), opSec.Total)
	netProfit := new(big.Rat).Sub(new(big.Rat).Add(operatingProfit, otherIncomeSec.Total), taxSec.Total)

	var foodPct, laborPct *string
	if netSales.Sign() > 0 {
		hundred := big.NewRat(100, 1)
		food := new(big.Rat).Mul(new(big.Rat).Quo(cogsSec.Total, netSales), hundred)
		fStr := formatDecimalHalfAwayFromZero(food, 2)
		foodPct = &fStr

		labor := new(big.Rat).Mul(new(big.Rat).Quo(staffSec.Total, netSales), hundred)
		lStr := formatDecimalHalfAwayFromZero(labor, 2)
		laborPct = &lStr
	}

	var byPerson []PLPersonRow
	if filter.CanReadPayroll && len(staffByPerson) > 0 {
		byPerson = make([]PLPersonRow, 0, len(staffByPerson))
		for _, pa := range staffByPerson {
			byPerson = append(byPerson, PLPersonRow{
				PersonPartyID: pa.ID,
				PersonName:    pa.Name,
				Amount:        formatAmount(pa.Amount, unit, unitDecimals),
				EntryCount:    pa.EntryCount,
				StaleCount:    pa.StaleCount,
				MissingCount:  pa.MissingCount,
			})
		}
		sort.Slice(byPerson, func(i, j int) bool {
			if byPerson[i].PersonName != byPerson[j].PersonName {
				return byPerson[i].PersonName < byPerson[j].PersonName
			}
			return byPerson[i].PersonPartyID < byPerson[j].PersonPartyID
		})
	}

	return ProfitAndLossReport{
		Unit:     unit,
		Decimals: unitDecimals,
		From:     formatOptionalTime(filter.From),
		To:       formatOptionalTime(filter.To),
		SiteID:   formatOptionalUUID(filter.SiteID),
		Sales: PLSalesSection{
			Gross:        formatAmount(salesSec.Total, unit, unitDecimals),
			Refunds:      formatAmount(refundsSec.Total, unit, unitDecimals),
			Net:          formatAmount(netSales, unit, unitDecimals),
			EntryCount:   salesSec.EntryCount + refundsSec.EntryCount,
			StaleCount:   salesSec.StaleCount + refundsSec.StaleCount,
			MissingCount: salesSec.MissingCount + refundsSec.MissingCount,
			Rows:         salesSec.rows(unit, unitDecimals),
			RefundRows:   refundsSec.rows(unit, unitDecimals),
		},
		CostOfSales: PLSection{
			Total:        formatAmount(cogsSec.Total, unit, unitDecimals),
			EntryCount:   cogsSec.EntryCount,
			StaleCount:   cogsSec.StaleCount,
			MissingCount: cogsSec.MissingCount,
			Rows:         cogsSec.rows(unit, unitDecimals),
		},
		GrossProfit:     formatAmount(grossProfit, unit, unitDecimals),
		FoodCostPercent: foodPct,
		Staff: PLStaffSection{
			Total:         formatAmount(staffSec.Total, unit, unitDecimals),
			EntryCount:    staffSec.EntryCount,
			StaleCount:    staffSec.StaleCount,
			MissingCount:  staffSec.MissingCount,
			PayrollMasked: maskedCount > 0 && !filter.CanReadPayroll,
			MaskedCount:   maskedCount,
			Rows:          staffSec.rows(unit, unitDecimals),
			ByPerson:      byPerson,
		},
		Operating: PLSection{
			Total:        formatAmount(opSec.Total, unit, unitDecimals),
			EntryCount:   opSec.EntryCount,
			StaleCount:   opSec.StaleCount,
			MissingCount: opSec.MissingCount,
			Rows:         opSec.rows(unit, unitDecimals),
		},
		OperatingProfit:  formatAmount(operatingProfit, unit, unitDecimals),
		LaborCostPercent: laborPct,
		OtherIncome: PLSection{
			Total:        formatAmount(otherIncomeSec.Total, unit, unitDecimals),
			EntryCount:   otherIncomeSec.EntryCount,
			StaleCount:   otherIncomeSec.StaleCount,
			MissingCount: otherIncomeSec.MissingCount,
			Rows:         otherIncomeSec.rows(unit, unitDecimals),
		},
		Tax: PLSection{
			Total:        formatAmount(taxSec.Total, unit, unitDecimals),
			EntryCount:   taxSec.EntryCount,
			StaleCount:   taxSec.StaleCount,
			MissingCount: taxSec.MissingCount,
			Rows:         taxSec.rows(unit, unitDecimals),
		},
		NetProfit: formatAmount(netProfit, unit, unitDecimals),
		OutsideProfit: PLOutsideProfitSection{
			Assets:        outsideAssets.finalize(unit, unitDecimals),
			Owner:         outsideOwner.finalize(unit, unitDecimals),
			Financing:     outsideFinancing.finalize(unit, unitDecimals),
			HeldForOthers: outsideHeld.finalize(unit, unitDecimals),
			Transfers:     outsideTransfers.finalize(unit, unitDecimals),
		},
		ValuationWarnings: ValuationWarnings{
			Unit:            unit,
			StaleCount:      warnStale,
			MissingCount:    warnMissing,
			MissingIRRMinor: formatDecimalHalfAwayFromZero(warnMissingIRR, 0),
		},
	}, nil
}

// ComputeCash computes a cash-per-account report in pure Go.
func ComputeCash(accounts []MoneyAccountBalance, sites []SiteInfo, filter ReportFilter) CashReport {
	siteNames := make(map[uuid.UUID]string, len(sites))
	for _, s := range sites {
		siteNames[s.ID] = s.Name
	}

	rows := make([]CashAccountRow, 0, len(accounts))
	var totalBalance int64
	currency := UnitIRR

	for _, acc := range accounts {
		if !sitePermitted(acc.SiteID, filter) {
			continue
		}
		if !acc.IsActive && acc.BalanceMinorUnits == 0 {
			continue
		}
		if strings.TrimSpace(acc.Currency) != "" {
			currency = acc.Currency
		}
		var siteIDStr, siteName *string
		if acc.SiteID != nil && *acc.SiteID != uuid.Nil {
			s := acc.SiteID.String()
			siteIDStr = &s
			if name, ok := siteNames[*acc.SiteID]; ok && name != "" {
				n := name
				siteName = &n
			}
		}
		if acc.Kind != "personal" {
			totalBalance += acc.BalanceMinorUnits
		}
		rows = append(rows, CashAccountRow{
			AccountID:               acc.AccountID.String(),
			Kind:                    acc.Kind,
			Label:                   acc.Label,
			SiteID:                  siteIDStr,
			SiteName:                siteName,
			Currency:                acc.Currency,
			IsTipBox:                acc.IsTipBox,
			IsActive:                acc.IsActive,
			BalanceMinorUnits:       strconv.FormatInt(acc.BalanceMinorUnits, 10),
			LastReconciledAt:        acc.LastReconciledAt,
			LastReconciledDiffMinor: acc.LastReconciledDiffMinor,
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Label != rows[j].Label {
			return rows[i].Label < rows[j].Label
		}
		return rows[i].AccountID < rows[j].AccountID
	})

	return CashReport{
		At:                formatOptionalTime(filter.At),
		SiteID:            formatOptionalUUID(filter.SiteID),
		Currency:          currency,
		TotalBalanceMinor: strconv.FormatInt(totalBalance, 10),
		Accounts:          rows,
	}
}

type totalsGroupAcc struct {
	Key          string
	Label        string
	LabelFA      *string
	LabelEN      *string
	Nature       *string
	PartyRoles   []string
	InAmount     *big.Rat
	OutAmount    *big.Rat
	NetAmount    *big.Rat
	Amount       *big.Rat
	EntryCount   int
	Masked       bool
	MaskedCount  int
	StaleCount   int
	MissingCount int
}

// ComputeTotals computes grouped totals (by site, category, recorder, or nature) in pure Go.
func ComputeTotals(entries []EntryRecord, sites []SiteInfo, groupBy string, filter ReportFilter, unitDecimals int) (TotalsReport, error) {
	gb := strings.ToLower(strings.TrimSpace(groupBy))
	switch gb {
	case GroupBySite, GroupByCategory, GroupByRecorder, GroupByNature, GroupByParty, GroupByMonth, GroupByPaymentStatus:
	default:
		return TotalsReport{}, ErrInvalidGroupBy
	}
	unit, err := resolveUnit(filter.Unit)
	if err != nil {
		return TotalsReport{}, err
	}
	if err := validateComputeUnit(unit, unitDecimals); err != nil {
		return TotalsReport{}, err
	}
	if unit == UnitIRR || unit == UnitTOMAN {
		unitDecimals = 0
	}

	siteNames := make(map[uuid.UUID]string, len(sites))
	for _, s := range sites {
		siteNames[s.ID] = s.Name
	}

	groups := make(map[string]*totalsGroupAcc)
	getGroup := func(key, label string, labelFA, labelEN, nature *string) *totalsGroupAcc {
		g, ok := groups[key]
		if !ok {
			g = &totalsGroupAcc{
				Key:       key,
				Label:     label,
				LabelFA:   labelFA,
				LabelEN:   labelEN,
				Nature:    nature,
				InAmount:  new(big.Rat),
				OutAmount: new(big.Rat),
				NetAmount: new(big.Rat),
				Amount:    new(big.Rat),
			}
			groups[key] = g
		}
		if g.Label == "" && label != "" {
			g.Label = label
		}
		return g
	}

	totalIn := new(big.Rat)
	totalOut := new(big.Rat)
	totalNet := new(big.Rat)
	totalEntries := 0
	warnStale := 0
	warnMissing := 0
	warnMissingIRR := new(big.Rat)

	for _, entry := range entries {
		slices := resolveEntrySiteSlices(entry, filter, gb == GroupBySite)
		if len(slices) == 0 {
			continue
		}

		var effType string
		switch entry.Type {
		case EntryTypeIn, EntryTypeOut, EntryTypeTransfer:
			effType = entry.Type
		case EntryTypeReversal:
			if entry.ReversesEntryType == nil {
				continue
			}
			effType = *entry.ReversesEntryType
		default:
			continue
		}
		if filter.EntryType != "" && effType != filter.EntryType {
			continue
		}
		if filter.Nature != "" && (entry.Nature == nil || *entry.Nature != filter.Nature) {
			continue
		}
		if filter.CategoryID != nil && *filter.CategoryID != uuid.Nil && (entry.CategoryID == nil || *entry.CategoryID != *filter.CategoryID) {
			continue
		}
		if filter.PartyRole != "" && !hasString(entry.PartyRoles, filter.PartyRole) {
			continue
		}

		unitVal, stale, missing := entryUnitValue(entry, unit)
		maskedPayroll := isPayrollEntry(entry) && !filter.CanReadPayroll

		totalEntries++
		if stale {
			warnStale++
		}
		if missing {
			warnMissing++
			weight := combineSliceWeight(slices)
			irrDelta := new(big.Rat).Mul(big.NewRat(entry.AmountMinorUnits, 1), weight)
			if entry.Type == EntryTypeReversal {
				irrDelta.Neg(irrDelta)
			}
			warnMissingIRR.Add(warnMissingIRR, irrDelta)
		}

		// For non-site groupings, coalesce slices so a split entry only increments EntryCount once per group.
		if gb != GroupBySite {
			weight := combineSliceWeight(slices)
			weightedVal := new(big.Rat).Mul(unitVal, weight)
			inDelta, outDelta, netDelta, amtDelta := entryDeltas(entry.Type, effType, weightedVal, slices, false)

			var g *totalsGroupAcc
			switch gb {
			case GroupByCategory:
				if entry.Type == EntryTypeTransfer {
					fa, en := "انتقال بین حساب‌ها", "Transfer"
					g = getGroup("transfer", en, &fa, &en, nil)
				} else if entry.CategoryID != nil && *entry.CategoryID != uuid.Nil {
					fa, en := entry.CategoryNameFA, entry.CategoryNameEN
					lbl := en
					if lbl == "" {
						lbl = fa
					}
					g = getGroup(entry.CategoryID.String(), lbl, nonEmptyPtr(fa), nonEmptyPtr(en), entry.Nature)
				} else {
					fa, en := "بدون دسته‌بندی", "Uncategorized"
					g = getGroup("uncategorized", en, &fa, &en, entry.Nature)
				}
			case GroupByNature:
				if entry.Type == EntryTypeTransfer {
					fa, en := "انتقال بین حساب‌ها", "Transfer"
					g = getGroup("transfer", en, &fa, &en, nil)
				} else if entry.Nature != nil && *entry.Nature != "" {
					n := *entry.Nature
					lbls := natureLabels[n]
					lbl := lbls.EN
					if lbl == "" {
						lbl = n
					}
					g = getGroup(n, lbl, nonEmptyPtr(lbls.FA), nonEmptyPtr(lbls.EN), &n)
				} else {
					fa, en := "سایر", "Unclassified"
					g = getGroup("unclassified", en, &fa, &en, nil)
				}
			case GroupByRecorder:
				if maskedPayroll {
					fa, en := "حقوق و دستمزد (محدود)", "Payroll (restricted)"
					g = getGroup("masked:payroll", en, &fa, &en, nil)
				} else {
					subj := strings.TrimSpace(entry.RecordedBySubject)
					if subj == "" {
						subj = "unknown"
					}
					lbl := strings.TrimSpace(entry.RecordedByName)
					if lbl == "" {
						lbl = subj
					}
					g = getGroup(subj, lbl, nil, nil, nil)
				}
			case GroupByParty:
				if maskedPayroll {
					fa, en := "حقوق و دستمزد (محدود)", "Payroll (restricted)"
					g = getGroup("masked:payroll", en, &fa, &en, nil)
				} else {
					var pid uuid.UUID
					var pname string
					if entry.CounterpartyPartyID != nil && *entry.CounterpartyPartyID != uuid.Nil {
						pid = *entry.CounterpartyPartyID
						pname = strings.TrimSpace(entry.CounterpartyName)
					} else if entry.PersonPartyID != nil && *entry.PersonPartyID != uuid.Nil {
						pid = *entry.PersonPartyID
						pname = strings.TrimSpace(entry.PersonName)
					}
					if pid == uuid.Nil {
						fa, en := "بدون طرف حساب", "Unassigned"
						g = getGroup("unassigned", en, &fa, &en, nil)
					} else {
						if pname == "" {
							pname = pid.String()
						}
						g = getGroup(pid.String(), pname, nil, nil, nil)
						if len(g.PartyRoles) == 0 && len(entry.PartyRoles) > 0 {
							g.PartyRoles = append([]string(nil), entry.PartyRoles...)
						}
					}
				}
			case GroupByMonth:
				jDate := jalali.DateOf(entry.OccurredAt.In(jalali.Tehran))
				key := fmt.Sprintf("%04d-%02d", jDate.Year, jDate.Month)
				fa := jalali.MonthNameFA(jDate.Month) + " " + jalali.FoldDigits(strconv.Itoa(jDate.Year))
				en := key
				g = getGroup(key, key, &fa, &en, nil)
			case GroupByPaymentStatus:
				st := strings.TrimSpace(entry.PaymentStatus)
				if st == "" {
					st = "none"
				}
				g = getGroup(st, st, nil, nil, nil)
			}

			g.InAmount.Add(g.InAmount, inDelta)
			g.OutAmount.Add(g.OutAmount, outDelta)
			g.NetAmount.Add(g.NetAmount, netDelta)
			g.Amount.Add(g.Amount, amtDelta)
			g.EntryCount++
			if maskedPayroll {
				g.Masked = true
				g.MaskedCount++
			}
			if stale {
				g.StaleCount++
			}
			if missing {
				g.MissingCount++
			}

			totalIn.Add(totalIn, inDelta)
			totalOut.Add(totalOut, outDelta)
			totalNet.Add(totalNet, netDelta)
			continue
		}

		// GroupBySite: distribute each site slice to its site bucket.
		seenSitesForEntry := make(map[string]bool, len(slices))
		for _, sl := range slices {
			weightedVal := new(big.Rat).Mul(unitVal, sl.Weight)
			inDelta, outDelta, netDelta, amtDelta := entryDeltas(entry.Type, effType, weightedVal, []siteSlice{sl}, true)

			key := "unassigned"
			label := "Organization / Unassigned"
			var labelFA, labelEN *string
			if sl.SiteID != nil && *sl.SiteID != uuid.Nil {
				key = sl.SiteID.String()
				if name, ok := siteNames[*sl.SiteID]; ok && name != "" {
					label = name
				} else {
					label = key
				}
			} else {
				fa, en := "سازمان / بدون مرکز", "Organization / Unassigned"
				labelFA = &fa
				labelEN = &en
			}
			g := getGroup(key, label, labelFA, labelEN, nil)
			g.InAmount.Add(g.InAmount, inDelta)
			g.OutAmount.Add(g.OutAmount, outDelta)
			g.NetAmount.Add(g.NetAmount, netDelta)
			g.Amount.Add(g.Amount, amtDelta)
			if !seenSitesForEntry[key] {
				seenSitesForEntry[key] = true
				g.EntryCount++
				if maskedPayroll {
					g.Masked = true
					g.MaskedCount++
				}
				if stale {
					g.StaleCount++
				}
				if missing {
					g.MissingCount++
				}
			}
			totalIn.Add(totalIn, inDelta)
			totalOut.Add(totalOut, outDelta)
			totalNet.Add(totalNet, netDelta)
		}
	}

	groupList := make([]*totalsGroupAcc, 0, len(groups))
	for _, g := range groups {
		groupList = append(groupList, g)
	}
	sort.Slice(groupList, func(i, j int) bool {
		switch filter.SortBy {
		case "total_desc", "amount_desc":
			if cmp := groupList[i].Amount.Cmp(groupList[j].Amount); cmp != 0 {
				return cmp > 0
			}
		case "total_asc", "amount_asc":
			if cmp := groupList[i].Amount.Cmp(groupList[j].Amount); cmp != 0 {
				return cmp < 0
			}
		case "count_desc":
			if groupList[i].EntryCount != groupList[j].EntryCount {
				return groupList[i].EntryCount > groupList[j].EntryCount
			}
		}
		if groupList[i].Key != groupList[j].Key {
			return groupList[i].Key < groupList[j].Key
		}
		return groupList[i].Label < groupList[j].Label
	})
	if filter.Limit > 0 && len(groupList) > filter.Limit {
		groupList = groupList[:filter.Limit]
	}

	groupRows := make([]TotalsGroupRow, 0, len(groupList))
	for _, g := range groupList {
		groupRows = append(groupRows, TotalsGroupRow{
			Key:          g.Key,
			Label:        g.Label,
			LabelFA:      g.LabelFA,
			LabelEN:      g.LabelEN,
			Nature:       g.Nature,
			PartyRoles:   g.PartyRoles,
			InAmount:     formatAmount(g.InAmount, unit, unitDecimals),
			OutAmount:    formatAmount(g.OutAmount, unit, unitDecimals),
			NetAmount:    formatAmount(g.NetAmount, unit, unitDecimals),
			Amount:       formatAmount(g.Amount, unit, unitDecimals),
			EntryCount:   g.EntryCount,
			Masked:       g.Masked,
			MaskedCount:  g.MaskedCount,
			StaleCount:   g.StaleCount,
			MissingCount: g.MissingCount,
		})
	}

	return TotalsReport{
		GroupBy:    gb,
		Unit:       unit,
		Decimals:   unitDecimals,
		From:       formatOptionalTime(filter.From),
		To:         formatOptionalTime(filter.To),
		SiteID:     formatOptionalUUID(filter.SiteID),
		Groups:     groupRows,
		TotalIn:    formatAmount(totalIn, unit, unitDecimals),
		TotalOut:   formatAmount(totalOut, unit, unitDecimals),
		TotalNet:   formatAmount(totalNet, unit, unitDecimals),
		EntryCount: totalEntries,
		ValuationWarnings: ValuationWarnings{
			Unit:            unit,
			StaleCount:      warnStale,
			MissingCount:    warnMissing,
			MissingIRRMinor: formatDecimalHalfAwayFromZero(warnMissingIRR, 0),
		},
	}, nil
}

func hasString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

func entryDeltas(rawType, effType string, weightedVal *big.Rat, slices []siteSlice, splitTransfersBySite bool) (inD, outD, netD, amtD *big.Rat) {
	inD = new(big.Rat)
	outD = new(big.Rat)
	netD = new(big.Rat)
	amtD = new(big.Rat)

	sign := int64(1)
	if rawType == EntryTypeReversal {
		sign = -1
	}
	signed := new(big.Rat).Mul(weightedVal, big.NewRat(sign, 1))

	switch effType {
	case EntryTypeIn:
		inD.Set(signed)
		netD.Set(signed)
		amtD.Set(signed)
	case EntryTypeOut:
		outD.Set(signed)
		netD.Neg(signed)
		amtD.Set(signed)
	case EntryTypeTransfer:
		amtD.Set(signed)
		for _, sl := range slices {
			if sl.SiteID == nil && !splitTransfersBySite {
				continue
			}
			if sl.TransferIn && !sl.TransferOut {
				inD.Add(inD, signed)
				netD.Add(netD, signed)
			} else if sl.TransferOut && !sl.TransferIn {
				outD.Add(outD, signed)
				netD.Sub(netD, signed)
			}
		}
	}
	return inD, outD, netD, amtD
}

func formatAmount(val *big.Rat, unit string, decimals int) string {
	if val == nil {
		val = new(big.Rat)
	}
	if unit == UnitTOMAN {
		s := val.FloatString(8)
		if strings.Contains(s, ".") {
			s = strings.TrimRight(s, "0")
			s = strings.TrimSuffix(s, ".")
		}
		if s == "-0" {
			return "0"
		}
		return s
	}
	return formatDecimalHalfAwayFromZero(val, decimals)
}

func formatDecimalHalfAwayFromZero(val *big.Rat, decimals int) string {
	if val == nil {
		val = new(big.Rat)
	}
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	scaled := new(big.Rat).Mul(val, new(big.Rat).SetInt(scale))
	num := new(big.Int).Set(scaled.Num())
	den := new(big.Int).Set(scaled.Denom())

	sign := ""
	if num.Sign() < 0 {
		sign = "-"
		num.Abs(num)
	}
	q, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	twiceRem := new(big.Int).Mul(rem, big.NewInt(2))
	if twiceRem.Cmp(den) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if q.Sign() == 0 {
		sign = ""
	}
	if decimals == 0 {
		return sign + q.String()
	}
	digits := q.String()
	if len(digits) <= decimals {
		digits = strings.Repeat("0", decimals+1-len(digits)) + digits
	}
	split := len(digits) - decimals
	return sign + digits[:split] + "." + digits[split:]
}

func formatOptionalTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

func formatOptionalUUID(id *uuid.UUID) *string {
	if id == nil || *id == uuid.Nil {
		return nil
	}
	s := id.String()
	return &s
}

func nonEmptyPtr(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	v := s
	return &v
}

// ProfitAndLossCSV serializes a ProfitAndLossReport as RFC 4180 CSV with formula injection protection.
func ProfitAndLossCSV(report ProfitAndLossReport) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := writeCSVRow(w, []string{
		"section", "category_id", "category_slug", "category_name_fa", "category_name_en",
		"amount", "unit", "entry_count", "masked", "masked_count", "stale_count", "missing_count",
	}); err != nil {
		return nil, err
	}

	writeSection := func(secName string, total string, entryCount, staleCount, missingCount int, rows []PLCategoryRow) error {
		for _, r := range rows {
			if err := writeCSVRow(w, []string{
				secName, r.CategoryID, r.CategorySlug, r.CategoryNameFA, r.CategoryNameEN,
				r.Amount, report.Unit, strconv.Itoa(r.EntryCount), strconv.FormatBool(r.Masked),
				strconv.Itoa(r.MaskedCount), strconv.Itoa(r.StaleCount), strconv.Itoa(r.MissingCount),
			}); err != nil {
				return err
			}
		}
		return writeCSVRow(w, []string{
			secName + "_total", "", "", "", "",
			total, report.Unit, strconv.Itoa(entryCount), "false", "0",
			strconv.Itoa(staleCount), strconv.Itoa(missingCount),
		})
	}

	if err := writeSection("sales", report.Sales.Gross, report.Sales.EntryCount, report.Sales.StaleCount, report.Sales.MissingCount, report.Sales.Rows); err != nil {
		return nil, err
	}
	if err := writeSection("sales_refunds", report.Sales.Refunds, 0, 0, 0, report.Sales.RefundRows); err != nil {
		return nil, err
	}
	if err := writeCSVRow(w, []string{"net_sales", "", "", "", "", report.Sales.Net, report.Unit, strconv.Itoa(report.Sales.EntryCount), "false", "0", strconv.Itoa(report.Sales.StaleCount), strconv.Itoa(report.Sales.MissingCount)}); err != nil {
		return nil, err
	}
	if err := writeSection("cost_of_sales", report.CostOfSales.Total, report.CostOfSales.EntryCount, report.CostOfSales.StaleCount, report.CostOfSales.MissingCount, report.CostOfSales.Rows); err != nil {
		return nil, err
	}
	if err := writeCSVRow(w, []string{"gross_profit", "", "", "", "", report.GrossProfit, report.Unit, "0", "false", "0", "0", "0"}); err != nil {
		return nil, err
	}
	if report.FoodCostPercent != nil {
		if err := writeCSVRow(w, []string{"food_cost_percent", "", "", "", "", *report.FoodCostPercent, "%", "0", "false", "0", "0", "0"}); err != nil {
			return nil, err
		}
	}
	for _, r := range report.Staff.Rows {
		if err := writeCSVRow(w, []string{
			"staff", r.CategoryID, r.CategorySlug, r.CategoryNameFA, r.CategoryNameEN,
			r.Amount, report.Unit, strconv.Itoa(r.EntryCount), strconv.FormatBool(r.Masked),
			strconv.Itoa(r.MaskedCount), strconv.Itoa(r.StaleCount), strconv.Itoa(r.MissingCount),
		}); err != nil {
			return nil, err
		}
	}
	if !report.Staff.PayrollMasked {
		for _, p := range report.Staff.ByPerson {
			if err := writeCSVRow(w, []string{
				"staff_person", p.PersonPartyID, "", p.PersonName, p.PersonName,
				p.Amount, report.Unit, strconv.Itoa(p.EntryCount), "false", "0",
				strconv.Itoa(p.StaleCount), strconv.Itoa(p.MissingCount),
			}); err != nil {
				return nil, err
			}
		}
	}
	if err := writeCSVRow(w, []string{
		"staff_total", "", "", "", "", report.Staff.Total, report.Unit,
		strconv.Itoa(report.Staff.EntryCount), strconv.FormatBool(report.Staff.PayrollMasked),
		strconv.Itoa(report.Staff.MaskedCount), strconv.Itoa(report.Staff.StaleCount), strconv.Itoa(report.Staff.MissingCount),
	}); err != nil {
		return nil, err
	}
	if err := writeSection("operating", report.Operating.Total, report.Operating.EntryCount, report.Operating.StaleCount, report.Operating.MissingCount, report.Operating.Rows); err != nil {
		return nil, err
	}
	if err := writeCSVRow(w, []string{"operating_profit", "", "", "", "", report.OperatingProfit, report.Unit, "0", "false", "0", "0", "0"}); err != nil {
		return nil, err
	}
	if report.LaborCostPercent != nil {
		if err := writeCSVRow(w, []string{"labor_cost_percent", "", "", "", "", *report.LaborCostPercent, "%", "0", "false", "0", "0", "0"}); err != nil {
			return nil, err
		}
	}
	if err := writeSection("other_income", report.OtherIncome.Total, report.OtherIncome.EntryCount, report.OtherIncome.StaleCount, report.OtherIncome.MissingCount, report.OtherIncome.Rows); err != nil {
		return nil, err
	}
	if err := writeSection("tax", report.Tax.Total, report.Tax.EntryCount, report.Tax.StaleCount, report.Tax.MissingCount, report.Tax.Rows); err != nil {
		return nil, err
	}
	if err := writeCSVRow(w, []string{"net_profit", "", "", "", "", report.NetProfit, report.Unit, "0", "false", "0", "0", "0"}); err != nil {
		return nil, err
	}

	for _, b := range []struct {
		name   string
		bucket PLFlowBucket
	}{
		{"outside_assets", report.OutsideProfit.Assets},
		{"outside_owner", report.OutsideProfit.Owner},
		{"outside_financing", report.OutsideProfit.Financing},
		{"outside_held_for_others", report.OutsideProfit.HeldForOthers},
		{"outside_transfers", report.OutsideProfit.Transfers},
	} {
		if err := writeCSVRow(w, []string{
			b.name + "_net", "", "", "", "", b.bucket.Net, report.Unit,
			strconv.Itoa(b.bucket.EntryCount), "false", "0",
			strconv.Itoa(b.bucket.StaleCount), strconv.Itoa(b.bucket.MissingCount),
		}); err != nil {
			return nil, err
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// CashCSV serializes a CashReport as RFC 4180 CSV with formula injection protection.
func CashCSV(report CashReport) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := writeCSVRow(w, []string{
		"account_id", "kind", "label", "site_id", "site_name", "currency",
		"is_tip_box", "is_active", "balance_minor_units", "last_reconciled_at", "last_reconciled_diff_minor",
	}); err != nil {
		return nil, err
	}
	for _, acc := range report.Accounts {
		siteID := ""
		if acc.SiteID != nil {
			siteID = *acc.SiteID
		}
		siteName := ""
		if acc.SiteName != nil {
			siteName = *acc.SiteName
		}
		recAt := ""
		if acc.LastReconciledAt != nil {
			recAt = acc.LastReconciledAt.UTC().Format(time.RFC3339)
		}
		recDiff := ""
		if acc.LastReconciledDiffMinor != nil {
			recDiff = strconv.FormatInt(*acc.LastReconciledDiffMinor, 10)
		}
		if err := writeCSVRow(w, []string{
			acc.AccountID, acc.Kind, acc.Label, siteID, siteName, acc.Currency,
			strconv.FormatBool(acc.IsTipBox), strconv.FormatBool(acc.IsActive),
			acc.BalanceMinorUnits, recAt, recDiff,
		}); err != nil {
			return nil, err
		}
	}
	if err := writeCSVRow(w, []string{
		"total", "", "Total", "", "", report.Currency, "", "", report.TotalBalanceMinor, "", "",
	}); err != nil {
		return nil, err
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// TotalsCSV serializes a TotalsReport as RFC 4180 CSV with formula injection protection.
func TotalsCSV(report TotalsReport) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := writeCSVRow(w, []string{
		"group_by", "key", "label", "label_fa", "label_en", "nature",
		"in_amount", "out_amount", "net_amount", "amount", "unit",
		"entry_count", "masked", "masked_count", "stale_count", "missing_count",
	}); err != nil {
		return nil, err
	}
	for _, g := range report.Groups {
		if err := writeCSVRow(w, []string{
			report.GroupBy, g.Key, g.Label, derefStr(g.LabelFA), derefStr(g.LabelEN), derefStr(g.Nature),
			g.InAmount, g.OutAmount, g.NetAmount, g.Amount, report.Unit,
			strconv.Itoa(g.EntryCount), strconv.FormatBool(g.Masked), strconv.Itoa(g.MaskedCount),
			strconv.Itoa(g.StaleCount), strconv.Itoa(g.MissingCount),
		}); err != nil {
			return nil, err
		}
	}
	if err := writeCSVRow(w, []string{
		report.GroupBy, "total", "Total", "", "", "",
		report.TotalIn, report.TotalOut, report.TotalNet, "", report.Unit,
		strconv.Itoa(report.EntryCount), "false", "0",
		strconv.Itoa(report.ValuationWarnings.StaleCount), strconv.Itoa(report.ValuationWarnings.MissingCount),
	}); err != nil {
		return nil, err
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func writeCSVRow(w *csv.Writer, record []string) error {
	safe := make([]string, len(record))
	for i, v := range record {
		safe[i] = csvCellSafe(v)
	}
	return w.Write(safe)
}

func csvCellSafe(value string) string {
	if isPlainNumber(value) {
		return value
	}
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if len(trimmed) > 0 && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + value
	}
	return value
}

func isPlainNumber(value string) bool {
	if value == "" {
		return false
	}
	s := value
	if s[0] == '-' {
		s = s[1:]
		if s == "" {
			return false
		}
	}
	dotSeen := false
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			if dotSeen || i == 0 || i == len(s)-1 {
				return false
			}
			dotSeen = true
			continue
		}
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
