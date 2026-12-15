package expenses

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ReportEntryFilter narrows posted entries fetched for reports.
type ReportEntryFilter struct {
	From *time.Time
	To   *time.Time
}

// ReportEntryValuation holds one stored current valuation snapshot on an entry.
type ReportEntryValuation struct {
	UnitCode         string
	EquivalentAmount *string
	IsStale          bool
	Missing          bool
}

// ReportEntryAllocation holds one entry-level site allocation in basis points.
type ReportEntryAllocation struct {
	SiteID      uuid.UUID
	BasisPoints int
}

// ReportEntry is the narrow posted-entry read model exposed to reports via port (ADR-052).
type ReportEntry struct {
	ID                  uuid.UUID
	Type                string
	ReversesEntryType   *string
	CategoryID          *uuid.UUID
	CategorySlug        string
	CategoryNameFA      string
	CategoryNameEN      string
	StandardCode        string
	Nature              *string
	AmountMinorUnits    int64
	OccurredAt          time.Time
	SiteID              *uuid.UUID
	FromAccountSiteID   *uuid.UUID
	ToAccountSiteID     *uuid.UUID
	Allocations         []ReportEntryAllocation
	PersonPartyID       *uuid.UUID
	PersonName          string
	CounterpartyPartyID *uuid.UUID
	CounterpartyName    string
	ProviderID          *uuid.UUID
	PartyRoles          []string
	PaymentStatus       string
	SourceModule        *string
	Extras              map[string]any
	RecordedBySubject   string
	RecordedByName      string
	Valuations          []ReportEntryValuation
}

// ReportMoneyAccount is the narrow money-account balance read model exposed to reports via port (ADR-052).
type ReportMoneyAccount struct {
	AccountID               uuid.UUID
	Kind                    string
	Label                   string
	SiteID                  *uuid.UUID
	Currency                string
	IsTipBox                bool
	IsActive                bool
	BalanceMinorUnits       int64
	LastReconciledAt        *time.Time
	LastReconciledDiffMinor *int64
}

// ReportValuationUnit describes an organization-configured valuation unit.
type ReportValuationUnit struct {
	Code     string
	Name     string
	Kind     string
	Decimals int
}

// ListReportEntries loads posted finance entries (in, out, transfer, reversal)
// with category natures, entry-level site allocations, current valuations, and
// resolved display names for the active organization.
func (s *PostgresStore) ListReportEntries(ctx context.Context, filter ReportEntryFilter) ([]ReportEntry, error) {
	orgID := tenancy.MustOrg(ctx)
	params := sqlcgen.ListReportEntriesParams{OrgID: orgID}
	if filter.From != nil {
		params.FromAt = sql.NullTime{Time: filter.From.UTC(), Valid: true}
	}
	if filter.To != nil {
		params.ToAt = sql.NullTime{Time: filter.To.UTC(), Valid: true}
	}
	rows, err := sqlcgen.New(s.db).ListReportEntries(ctx, params)
	if err != nil {
		return nil, err
	}
	var entries []ReportEntry
	for _, row := range rows {
		rec := ReportEntry{
			ID:                row.ID,
			Type:              row.Type,
			CategorySlug:      row.Slug,
			CategoryNameFA:    row.NameFa,
			CategoryNameEN:    row.NameEn,
			StandardCode:      row.StandardCategoryCode,
			AmountMinorUnits:  row.AmountMinorUnits,
			OccurredAt:        row.PurchaseAt.Time.UTC(),
			RecordedBySubject: row.UploaderSubject,
		}
		rec.ReversesEntryType = nullStrPtr(row.ReversesEntryType)
		rec.CategoryID = nullUUIDPtr(row.CategoryID)
		rec.Nature = nullStrPtr(row.Nature)
		rec.SiteID = nullUUIDPtr(row.SiteID)
		rec.FromAccountSiteID = nullUUIDPtr(row.FromAccountSiteID)
		rec.ToAccountSiteID = nullUUIDPtr(row.ToAccountSiteID)
		rec.PersonPartyID = nullUUIDPtr(row.PersonPartyID)
		rec.CounterpartyPartyID = nullUUIDPtr(row.CounterpartyPartyID)
		rec.ProviderID = nullUUIDPtr(row.ProviderID)
		rec.PaymentStatus = deriveReportPaymentStatus(row.AmountMinorUnits, row.PayableReductionMinorUnits, row.PaidMinorUnits, row.DueOn)
		rec.SourceModule = nullStrPtr(row.SourceModule)
		decodedExtras, decErr := decodeExpenseExtras(row.Extras)
		if decErr != nil {
			return nil, decErr
		}
		rec.Extras = decodedExtras
		entries = append(entries, rec)
	}
	if len(entries) == 0 {
		return []ReportEntry{}, nil
	}

	entryIDs := make([]uuid.UUID, len(entries))
	subjects := make([]string, 0, len(entries))
	personSet := make(map[uuid.UUID]struct{})
	var personIDs []uuid.UUID
	for i, e := range entries {
		entryIDs[i] = e.ID
		if e.RecordedBySubject != "" {
			subjects = append(subjects, e.RecordedBySubject)
		}
		if e.PersonPartyID != nil && *e.PersonPartyID != uuid.Nil {
			if _, seen := personSet[*e.PersonPartyID]; !seen {
				personSet[*e.PersonPartyID] = struct{}{}
				personIDs = append(personIDs, *e.PersonPartyID)
			}
		}
		if e.CounterpartyPartyID != nil && *e.CounterpartyPartyID != uuid.Nil {
			if _, seen := personSet[*e.CounterpartyPartyID]; !seen {
				personSet[*e.CounterpartyPartyID] = struct{}{}
				personIDs = append(personIDs, *e.CounterpartyPartyID)
			}
		}
	}

	allocsByEntry, err := loadReportEntryAllocations(ctx, s.db, orgID, entryIDs)
	if err != nil {
		return nil, err
	}
	valRows, _, err := queryCurrentValuationRows(ctx, s.db, orgID, "entry", entryIDs)
	if err != nil {
		return nil, err
	}
	valsByEntry := make(map[string][]ReportEntryValuation, len(entries))
	for _, vr := range valRows {
		valsByEntry[vr.recordID] = append(valsByEntry[vr.recordID], ReportEntryValuation{
			UnitCode:         vr.unitCode,
			EquivalentAmount: optionalStringPointer(vr.equivalentAmount),
			IsStale:          vr.isStale,
			Missing:          !vr.equivalentAmount.Valid,
		})
	}

	names, err := s.displayNames(ctx, subjects)
	if err != nil {
		return nil, err
	}
	personNames := map[uuid.UUID]string{}
	partyRoles := map[uuid.UUID][]PartyRole{}
	if s.partyReader != nil && len(personIDs) > 0 {
		personNames, err = s.partyReader.PartyNames(ctx, personIDs)
		if err != nil {
			return nil, err
		}
		partyRoles, err = s.partyReader.PartyRoles(ctx, personIDs)
		if err != nil {
			return nil, err
		}
	}

	for i := range entries {
		entries[i].Allocations = allocsByEntry[entries[i].ID]
		entries[i].Valuations = valsByEntry[entries[i].ID.String()]
		entries[i].RecordedByName = names[entries[i].RecordedBySubject]
		if entries[i].PersonPartyID != nil {
			entries[i].PersonName = personNames[*entries[i].PersonPartyID]
		}
		if entries[i].CounterpartyPartyID != nil {
			entries[i].CounterpartyName = personNames[*entries[i].CounterpartyPartyID]
		}
		var effPartyID uuid.UUID
		if entries[i].CounterpartyPartyID != nil && *entries[i].CounterpartyPartyID != uuid.Nil {
			effPartyID = *entries[i].CounterpartyPartyID
		} else if entries[i].PersonPartyID != nil && *entries[i].PersonPartyID != uuid.Nil {
			effPartyID = *entries[i].PersonPartyID
		}
		if effPartyID != uuid.Nil {
			if roles := partyRoles[effPartyID]; len(roles) > 0 {
				rs := make([]string, len(roles))
				for j, r := range roles {
					rs[j] = string(r)
				}
				entries[i].PartyRoles = rs
			}
		}
	}
	return entries, nil
}

func deriveReportPaymentStatus(amountMinor, reductionMinor, paidMinor int64, dueOn sql.NullTime) string {
	netDue := amountMinor - reductionMinor
	if dueOn.Valid && paidMinor < netDue {
		tehranLoc, _ := time.LoadLocation("Asia/Tehran")
		if tehranLoc == nil {
			tehranLoc = time.FixedZone("Asia/Tehran", 3*3600+1800)
		}
		today := time.Now().In(tehranLoc).Format("2006-01-02")
		if dueOn.Time.Format("2006-01-02") < today {
			return "overdue"
		}
	}
	if paidMinor == 0 && netDue > 0 {
		return "unpaid"
	}
	if paidMinor >= netDue {
		return "paid"
	}
	return "partial"
}

func loadReportEntryAllocations(ctx context.Context, db sqlcgen.DBTX, orgID uuid.UUID, entryIDs []uuid.UUID) (map[uuid.UUID][]ReportEntryAllocation, error) {
	out := make(map[uuid.UUID][]ReportEntryAllocation)
	rows, err := sqlcgen.New(db).ListReportEntryAllocations(ctx, sqlcgen.ListReportEntryAllocationsParams{OrgID: orgID, EntryIdsCsv: uuidListCSV(entryIDs)})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.EntryID] = append(out[row.EntryID], ReportEntryAllocation{
			SiteID:      row.SiteID,
			BasisPoints: int(row.BasisPoints),
		})
	}
	return out, nil
}

// ListMoneyAccountBalances derives each money account's balance up to at (or
// current balance when at is nil) using DeriveBalance over non-voided movements.
func (s *PostgresStore) ListMoneyAccountBalances(ctx context.Context, at *time.Time) ([]ReportMoneyAccount, error) {
	orgID := tenancy.MustOrg(ctx)
	rows, err := s.queries.ListMoneyAccounts(ctx, sqlcgen.ListMoneyAccountsParams{
		OrgID:           orgID,
		IncludeInactive: true,
	})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []ReportMoneyAccount{}, nil
	}

	accountIDs := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		accountIDs[i] = r.ID
	}
	movementsByAcc, err := s.ListAccountsMovements(ctx, accountIDs)
	if err != nil {
		return nil, err
	}

	type recSnapshot struct {
		at   time.Time
		diff int64
	}
	var recAtCutoff map[uuid.UUID]recSnapshot
	if at != nil {
		recAtCutoff = make(map[uuid.UUID]recSnapshot, len(accountIDs))
		recRows, recErr := sqlcgen.New(s.db).ListReconciliationSnapshotsAtCutoff(ctx, sqlcgen.ListReconciliationSnapshotsAtCutoffParams{
			OrgID: orgID, AccountIdsCsv: uuidListCSV(accountIDs), Cutoff: at.UTC(),
		})
		if recErr != nil {
			return nil, recErr
		}
		for _, snap := range recRows {
			recAtCutoff[snap.MoneyAccountID] = recSnapshot{at: snap.ReconciledAt.UTC(), diff: snap.DifferenceMinor}
		}
	}

	out := make([]ReportMoneyAccount, 0, len(rows))
	for _, r := range rows {
		movements := movementsByAcc[r.ID]
		if at != nil {
			cutoff := at.UTC()
			filtered := make([]AccountMovement, 0, len(movements))
			for _, m := range movements {
				if !m.OccurredAt.After(cutoff) {
					filtered = append(filtered, m)
				}
			}
			movements = filtered
		}
		bal := DeriveBalance(0, movements)
		if !r.IsActive && bal == 0 {
			continue
		}
		var (
			lastRecAt   *time.Time
			lastRecDiff *int64
		)
		if at != nil {
			if snap, ok := recAtCutoff[r.ID]; ok {
				t := snap.at
				d := snap.diff
				lastRecAt = &t
				lastRecDiff = &d
			}
		} else {
			lastRecAt = optionalTimePointer(r.LastReconciledAt)
			lastRecDiff = optionalInt64Pointer(r.LastReconciledDiffMinor)
		}
		out = append(out, ReportMoneyAccount{
			AccountID:               r.ID,
			Kind:                    r.Kind,
			Label:                   r.Label,
			SiteID:                  nullUUIDPtr(r.SiteID),
			Currency:                r.Currency,
			IsTipBox:                r.IsTipBox,
			IsActive:                r.IsActive,
			BalanceMinorUnits:       bal,
			LastReconciledAt:        lastRecAt,
			LastReconciledDiffMinor: lastRecDiff,
		})
	}
	return out, nil
}

// ListReportValuationUnits returns the organization's configured valuation units
// with their display names and decimal scales.
func (s *PostgresStore) ListReportValuationUnits(ctx context.Context) ([]ReportValuationUnit, error) {
	orgID := tenancy.MustOrg(ctx)
	codes, err := sqlcgen.New(s.db).ListOrgValuationUnitCodes(ctx, orgID)
	if err != nil {
		return nil, err
	}
	if len(codes) == 0 {
		codes = []string{"USD", "GOLD_18K_GRAM"}
	}

	byCode := make(map[string]ValuationUnit, len(defaultValuationUnitList))
	for _, u := range defaultValuationUnitList {
		byCode[u.Code] = u
	}
	if s.rates != nil {
		units, err := s.rates.ListReferenceUnits(ctx)
		if err != nil {
			return nil, err
		}
		for _, u := range units {
			byCode[u.Code] = u
		}
	}

	out := make([]ReportValuationUnit, 0, len(codes))
	for _, code := range codes {
		if u, ok := byCode[code]; ok {
			out = append(out, ReportValuationUnit(u))
		}
	}
	return out, nil
}
