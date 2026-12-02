package expenses

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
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
	ID                uuid.UUID
	Type              string
	ReversesEntryType *string
	CategoryID        *uuid.UUID
	CategorySlug      string
	CategoryNameFA    string
	CategoryNameEN    string
	StandardCode      string
	Nature            *string
	AmountMinorUnits  int64
	OccurredAt        time.Time
	SiteID            *uuid.UUID
	FromAccountSiteID *uuid.UUID
	ToAccountSiteID   *uuid.UUID
	Allocations       []ReportEntryAllocation
	PersonPartyID     *uuid.UUID
	PersonName        string
	SourceModule      *string
	Extras            map[string]any
	RecordedBySubject string
	RecordedByName    string
	Valuations        []ReportEntryValuation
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
	args := []any{orgID}
	conds := []string{
		"r.org_id = $1",
		"r.record_status = 'posted'",
		"r.type IN ('in', 'out', 'transfer', 'reversal')",
	}
	if filter.From != nil {
		args = append(args, filter.From.UTC())
		conds = append(conds, fmt.Sprintf("r.purchase_at >= $%d", len(args)))
	}
	if filter.To != nil {
		args = append(args, filter.To.UTC())
		conds = append(conds, fmt.Sprintf("r.purchase_at < $%d", len(args)))
	}

	query := `
		SELECT
			r.id,
			r.type,
			orig.type AS reverses_entry_type,
			r.category_id,
			COALESCE(c.slug, ''),
			COALESCE(c.name_fa, ''),
			COALESCE(c.name_en, ''),
			COALESCE(c.standard_category_code, ''),
			c.nature,
			r.amount_minor_units::bigint,
			r.purchase_at,
			r.site_id,
			pa.site_id AS from_account_site_id,
			pta.site_id AS to_account_site_id,
			r.person_party_id,
			r.source_module,
			r.extras,
			r.uploader_subject
		FROM expenses.expenses r
		LEFT JOIN expenses.expense_categories c ON c.org_id = r.org_id AND c.id = r.category_id
		LEFT JOIN expenses.accounts pa ON pa.org_id = r.org_id AND pa.id = r.account_id
		LEFT JOIN expenses.accounts pta ON pta.org_id = r.org_id AND pta.id = r.to_money_account_id
		LEFT JOIN expenses.expenses orig ON orig.org_id = r.org_id
			AND r.type = 'reversal'
			AND (r.extras->>'reversed_entry_id') ~ '^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$'
			AND orig.id = (r.extras->>'reversed_entry_id')::uuid
		WHERE ` + strings.Join(conds, " AND ") + `
		ORDER BY r.purchase_at ASC, r.id ASC`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	var entries []ReportEntry
	for rows.Next() {
		var (
			rec        ReportEntry
			revType    sql.NullString
			catID      uuid.NullUUID
			nature     sql.NullString
			siteID     uuid.NullUUID
			fromSiteID uuid.NullUUID
			toSiteID   uuid.NullUUID
			personID   uuid.NullUUID
			srcMod     sql.NullString
			extrasRaw  []byte
		)
		if scanErr := rows.Scan(
			&rec.ID,
			&rec.Type,
			&revType,
			&catID,
			&rec.CategorySlug,
			&rec.CategoryNameFA,
			&rec.CategoryNameEN,
			&rec.StandardCode,
			&nature,
			&rec.AmountMinorUnits,
			&rec.OccurredAt,
			&siteID,
			&fromSiteID,
			&toSiteID,
			&personID,
			&srcMod,
			&extrasRaw,
			&rec.RecordedBySubject,
		); scanErr != nil {
			_ = rows.Close()
			return nil, scanErr
		}
		rec.OccurredAt = rec.OccurredAt.UTC()
		rec.ReversesEntryType = nullStrPtr(revType)
		rec.CategoryID = nullUUIDPtr(catID)
		rec.Nature = nullStrPtr(nature)
		rec.SiteID = nullUUIDPtr(siteID)
		rec.FromAccountSiteID = nullUUIDPtr(fromSiteID)
		rec.ToAccountSiteID = nullUUIDPtr(toSiteID)
		rec.PersonPartyID = nullUUIDPtr(personID)
		rec.SourceModule = nullStrPtr(srcMod)
		decodedExtras, decErr := decodeExpenseExtras(extrasRaw)
		if decErr != nil {
			_ = rows.Close()
			return nil, decErr
		}
		rec.Extras = decodedExtras
		entries = append(entries, rec)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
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
	if s.partyReader != nil && len(personIDs) > 0 {
		personNames, err = s.partyReader.PartyNames(ctx, personIDs)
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
	}
	return entries, nil
}

func loadReportEntryAllocations(ctx context.Context, db sqlcgen.DBTX, orgID uuid.UUID, entryIDs []uuid.UUID) (map[uuid.UUID][]ReportEntryAllocation, error) {
	out := make(map[uuid.UUID][]ReportEntryAllocation)
	rows, err := db.QueryContext(ctx, `
		SELECT entry_id, site_id, basis_points
		FROM expenses.entry_allocations
		WHERE org_id = $1 AND line_id IS NULL AND entry_id = ANY($2::uuid[])
		ORDER BY entry_id ASC, site_id ASC`,
		orgID, entryIDs,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			entryID uuid.UUID
			siteID  uuid.UUID
			bps     int
		)
		if err := rows.Scan(&entryID, &siteID, &bps); err != nil {
			return nil, err
		}
		out[entryID] = append(out[entryID], ReportEntryAllocation{
			SiteID:      siteID,
			BasisPoints: bps,
		})
	}
	return out, rows.Err()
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
		recRows, recErr := s.db.QueryContext(ctx, `
			SELECT DISTINCT ON (money_account_id)
				money_account_id, reconciled_at, difference_minor
			FROM expenses.reconciliations
			WHERE org_id = $1 AND money_account_id = ANY($2::uuid[]) AND reconciled_at <= $3
			ORDER BY money_account_id, reconciled_at DESC, created_at DESC, id DESC`,
			orgID, accountIDs, at.UTC(),
		)
		if recErr != nil {
			return nil, recErr
		}
		for recRows.Next() {
			var (
				accID uuid.UUID
				recT  time.Time
				diff  int64
			)
			if scanErr := recRows.Scan(&accID, &recT, &diff); scanErr != nil {
				_ = recRows.Close()
				return nil, scanErr
			}
			recAtCutoff[accID] = recSnapshot{at: recT.UTC(), diff: diff}
		}
		if err := recRows.Err(); err != nil {
			_ = recRows.Close()
			return nil, err
		}
		if err := recRows.Close(); err != nil {
			return nil, err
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
	rows, err := s.db.QueryContext(ctx, `
		SELECT unit_code
		FROM expenses.org_valuation_units
		WHERE org_id = $1
		ORDER BY position ASC, unit_code ASC`, orgID)
	if err != nil {
		return nil, err
	}
	var codes []string
	for rows.Next() {
		var code string
		if scanErr := rows.Scan(&code); scanErr != nil {
			_ = rows.Close()
			return nil, scanErr
		}
		codes = append(codes, code)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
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
