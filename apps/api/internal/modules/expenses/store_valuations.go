package expenses

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var errRatesUnavailable = errors.New("rate service is unavailable")

// OverrideValuationInput carries validated inputs for a manual valuation override.
type OverrideValuationInput struct {
	EntryID   uuid.UUID
	UnitCode  string
	RateInIRR string
	Reason    string
	Actor     string
}

// WithRates sets the platform reference-unit and rate-quote port (ADR-052).
func (s *PostgresStore) WithRates(rates ValuationRateReader) *PostgresStore {
	s.rates = rates
	return s
}

func (s *PostgresStore) ListReferenceUnits(ctx context.Context) ([]ValuationUnit, error) {
	if s.rates == nil {
		return nil, errRatesUnavailable
	}
	return s.rates.ListReferenceUnits(ctx)
}

func (s *PostgresStore) ListRateQuotes(ctx context.Context, filter RateQuoteFilter) ([]RateQuote, int, error) {
	if s.rates == nil {
		return nil, 0, errRatesUnavailable
	}
	return s.rates.ListRateQuotes(ctx, filter)
}

func (s *PostgresStore) unitDecimalsMap(ctx context.Context) (map[string]int, error) {
	decimals := make(map[string]int, len(defaultValuationDecimals))
	for k, v := range defaultValuationDecimals {
		decimals[k] = v
	}
	if s.rates == nil {
		return decimals, nil
	}
	units, err := s.rates.ListReferenceUnits(ctx)
	if err != nil {
		return nil, err
	}
	for _, u := range units {
		decimals[u.Code] = u.Decimals
	}
	return decimals, nil
}

func (s *PostgresStore) orgValuationUnitsTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) ([]ValuationUnit, error) {
	codes, err := sqlcgen.New(tx).ListOrgValuationUnitCodes(ctx, orgID)
	if err != nil {
		return nil, err
	}

	if len(codes) == 0 {
		codes = []string{"USD", "GOLD_18K_GRAM"}
	}

	var byCode map[string]ValuationUnit
	if s.rates != nil {
		byCode, err = s.rates.ReferenceUnitsTx(ctx, tx, codes)
		if err != nil {
			return nil, err
		}
	} else {
		byCode = make(map[string]ValuationUnit, len(defaultValuationUnitList))
		for _, u := range defaultValuationUnitList {
			byCode[u.Code] = u
		}
	}

	units := make([]ValuationUnit, 0, len(codes))
	for _, code := range codes {
		if u, ok := byCode[code]; ok {
			units = append(units, u)
		}
	}
	return units, nil
}

func (s *PostgresStore) snapshotRecordValuationsTx(
	ctx context.Context,
	tx *sql.Tx,
	orgID uuid.UUID,
	recordType string,
	recordID uuid.UUID,
	amountMinorUnits string,
	occurredAt time.Time,
	recordVersion int,
) ([]Valuation, error) {
	units, err := s.orgValuationUnitsTx(ctx, tx, orgID)
	if err != nil {
		return nil, err
	}
	if len(units) == 0 {
		return []Valuation{}, nil
	}
	codes := make([]string, len(units))
	for i, u := range units {
		codes[i] = u.Code
	}
	var quotesByUnit map[string]RateQuote
	if s.rates != nil {
		quotesByUnit, err = s.rates.LatestQuotesTx(ctx, tx, codes, occurredAt.UTC())
		if err != nil {
			return nil, err
		}
	}

	queries := sqlcgen.New(tx)
	out := make([]Valuation, 0, len(units))
	for _, unit := range units {
		var unitQuotes []RateQuote
		if q, ok := quotesByUnit[unit.Code]; ok {
			unitQuotes = []RateQuote{q}
		}
		val, err := ComputeValuation(unit, amountMinorUnits, occurredAt.UTC(), unitQuotes)
		if err != nil {
			return nil, err
		}
		var (
			quoteIDArg uuid.NullUUID
			rateArg    sql.NullString
			quotedArg  sql.NullTime
			equivArg   sql.NullString
		)
		if !val.Missing {
			qid, parseErr := uuid.Parse(*val.RateQuoteID)
			if parseErr != nil {
				return nil, parseErr
			}
			quoteIDArg = uuid.NullUUID{UUID: qid, Valid: true}
			rateArg = sql.NullString{String: *val.RateInIRR, Valid: true}
			quotedArg = sql.NullTime{Time: *val.QuotedAt, Valid: true}
			equivArg = sql.NullString{String: *val.EquivalentAmount, Valid: true}
		}
		if err := queries.InsertValuationSnapshot(ctx, sqlcgen.InsertValuationSnapshotParams{
			ID:               uuid.New(),
			OrgID:            orgID,
			RecordType:       recordType,
			RecordID:         recordID,
			UnitCode:         unit.Code,
			RateQuoteID:      quoteIDArg,
			RateInIrr:        rateArg,
			QuotedAt:         quotedArg,
			EquivalentAmount: equivArg,
			IsStale:          val.IsStale,
			RecordVersion:    int32(recordVersion),
		}); err != nil {
			return nil, err
		}
		out = append(out, val)
	}
	return out, nil
}

func (s *PostgresStore) supersedeAndSnapshotEntryValuationsTx(
	ctx context.Context,
	tx *sql.Tx,
	orgID uuid.UUID,
	entryID uuid.UUID,
	amountMinorUnits string,
	occurredAt time.Time,
	nextVersion int,
) ([]Valuation, []Valuation, error) {
	units, err := s.orgValuationUnitsTx(ctx, tx, orgID)
	if err != nil {
		return nil, nil, err
	}
	decimalsByUnit := make(map[string]int, len(defaultValuationDecimals)+len(units))
	for k, v := range defaultValuationDecimals {
		decimalsByUnit[k] = v
	}
	for _, u := range units {
		decimalsByUnit[u.Code] = u.Decimals
	}

	rawRows, _, err := queryCurrentValuationRows(ctx, tx, orgID, "entry", []uuid.UUID{entryID})
	if err != nil {
		return nil, nil, err
	}
	beforeVals := make([]Valuation, 0, len(rawRows))
	for _, r := range rawRows {
		beforeVals = append(beforeVals, buildValuationFromRow(r, nil, decimalsByUnit))
	}

	if err := sqlcgen.New(tx).SupersedeCurrentEntryValuations(ctx, sqlcgen.SupersedeCurrentEntryValuationsParams{
		OrgID: orgID, RecordID: entryID,
	}); err != nil {
		return nil, nil, err
	}
	afterVals, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", entryID, amountMinorUnits, occurredAt.UTC(), nextVersion)
	if err != nil {
		return nil, nil, err
	}
	return beforeVals, afterVals, nil
}

type rawValuationRow struct {
	recordID         string
	id               string
	unitCode         string
	rateQuoteID      sql.NullString
	rateInIRR        sql.NullString
	quotedAt         sql.NullTime
	equivalentAmount sql.NullString
	isStale          bool
	isManualOverride bool
	overrideActor    sql.NullString
	overrideReason   sql.NullString
	computedAt       time.Time
	recordVersion    int
	supersededAt     sql.NullTime
	supersededReason sql.NullString
}

// emptyAsNull turns the empty-string sentinel that the valuation queries return
// for a NULL text-cast column back into a sql.NullString.
func emptyAsNull(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func rawValuationRowFromCurrent(row sqlcgen.ListCurrentValuationRowsRow) rawValuationRow {
	return rawValuationRow{
		recordID:         row.RecordID,
		id:               row.ID,
		unitCode:         row.UnitCode,
		rateQuoteID:      emptyAsNull(row.RateQuoteID),
		rateInIRR:        emptyAsNull(row.RateInIrr),
		quotedAt:         row.QuotedAt,
		equivalentAmount: emptyAsNull(row.EquivalentAmount),
		isStale:          row.IsStale,
		isManualOverride: row.IsManualOverride,
	}
}

func rawValuationRowFromHistory(row sqlcgen.ListEntryValuationHistoryRow) rawValuationRow {
	return rawValuationRow{
		recordID:         row.RecordID,
		id:               row.ID,
		unitCode:         row.UnitCode,
		rateQuoteID:      emptyAsNull(row.RateQuoteID),
		rateInIRR:        emptyAsNull(row.RateInIrr),
		quotedAt:         row.QuotedAt,
		equivalentAmount: emptyAsNull(row.EquivalentAmount),
		isStale:          row.IsStale,
		isManualOverride: row.IsManualOverride,
		overrideActor:    row.OverrideActor,
		overrideReason:   row.OverrideReason,
		computedAt:       row.ComputedAt,
		recordVersion:    int(row.RecordVersion),
		supersededAt:     row.SupersededAt,
		supersededReason: row.SupersededReason,
	}
}

// collectQuoteIDs gathers the parsable rate quote ids referenced by rows.
func collectQuoteIDs(rawRows []rawValuationRow) map[uuid.UUID]struct{} {
	quoteIDSet := make(map[uuid.UUID]struct{})
	for _, r := range rawRows {
		if r.rateQuoteID.Valid {
			if qid, parseErr := uuid.Parse(r.rateQuoteID.String); parseErr == nil {
				quoteIDSet[qid] = struct{}{}
			}
		}
	}
	return quoteIDSet
}

func queryCurrentValuationRows(
	ctx context.Context,
	db sqlcgen.DBTX,
	orgID uuid.UUID,
	recordType string,
	recordIDs []uuid.UUID,
) ([]rawValuationRow, map[uuid.UUID]struct{}, error) {
	rows, err := sqlcgen.New(db).ListCurrentValuationRows(ctx, sqlcgen.ListCurrentValuationRowsParams{
		OrgID:        orgID,
		RecordType:   recordType,
		RecordIdsCsv: uuidListCSV(recordIDs),
	})
	if err != nil {
		return nil, nil, err
	}
	var rawRows []rawValuationRow
	for _, row := range rows {
		rawRows = append(rawRows, rawValuationRowFromCurrent(row))
	}
	return rawRows, collectQuoteIDs(rawRows), nil
}

func (s *PostgresStore) loadCurrentValuationsMap(
	ctx context.Context,
	db sqlcgen.DBTX,
	orgID uuid.UUID,
	recordType string,
	recordIDs []uuid.UUID,
) (map[string][]Valuation, error) {
	result := make(map[string][]Valuation, len(recordIDs))
	if len(recordIDs) == 0 {
		return result, nil
	}
	rawRows, quoteIDSet, err := queryCurrentValuationRows(ctx, db, orgID, recordType, recordIDs)
	if err != nil {
		return nil, err
	}

	if len(rawRows) == 0 {
		return result, nil
	}
	quoteSources, err := s.resolveQuoteSources(ctx, quoteIDSet)
	if err != nil {
		return nil, err
	}
	decimalsByUnit, err := s.unitDecimalsMap(ctx)
	if err != nil {
		return nil, err
	}

	for _, r := range rawRows {
		val := buildValuationFromRow(r, quoteSources, decimalsByUnit)
		result[r.recordID] = append(result[r.recordID], val)
	}
	return result, nil
}

func (s *PostgresStore) resolveQuoteSources(ctx context.Context, quoteIDSet map[uuid.UUID]struct{}) (map[uuid.UUID]string, error) {
	if s.rates == nil || len(quoteIDSet) == 0 {
		return map[uuid.UUID]string{}, nil
	}
	quoteIDs := make([]uuid.UUID, 0, len(quoteIDSet))
	for qid := range quoteIDSet {
		quoteIDs = append(quoteIDs, qid)
	}
	return s.rates.QuoteSources(ctx, quoteIDs)
}

func buildValuationFromRow(r rawValuationRow, quoteSources map[uuid.UUID]string, decimalsByUnit map[string]int) Valuation {
	val := Valuation{
		Unit:             r.unitCode,
		IsStale:          r.isStale,
		Missing:          !r.rateInIRR.Valid,
		IsManualOverride: r.isManualOverride,
	}
	if r.rateQuoteID.Valid {
		qidStr := r.rateQuoteID.String
		val.RateQuoteID = &qidStr
		if qid, err := uuid.Parse(qidStr); err == nil {
			if src, ok := quoteSources[qid]; ok && src != "" {
				val.Source = &src
			}
		}
	}
	if r.isManualOverride {
		manualSrc := "manual"
		val.Source = &manualSrc
	}
	if r.rateInIRR.Valid {
		rate := TrimRateDecimal(r.rateInIRR.String)
		val.RateInIRR = &rate
	}
	if r.quotedAt.Valid {
		qt := r.quotedAt.Time.UTC()
		val.QuotedAt = &qt
	}
	if r.equivalentAmount.Valid {
		dec, ok := decimalsByUnit[r.unitCode]
		if !ok {
			dec = 2
		}
		equiv := FormatEquivalentFromDB(r.equivalentAmount.String, dec)
		val.EquivalentAmount = &equiv
	}
	return val
}

func (s *PostgresStore) ListEntryValuations(ctx context.Context, entryID uuid.UUID) ([]ValuationHistoryItem, error) {
	orgID := tenancy.MustOrg(ctx)
	exists, err := s.queries.EntryValuationRecordExists(ctx, sqlcgen.EntryValuationRecordExistsParams{
		OrgID: orgID, ID: entryID,
	})
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrExpenseNotFound
	}

	historyRows, err := s.queries.ListEntryValuationHistory(ctx, sqlcgen.ListEntryValuationHistoryParams{
		OrgID: orgID, RecordID: entryID,
	})
	if err != nil {
		return nil, err
	}
	rawRows := make([]rawValuationRow, 0, len(historyRows))
	for _, row := range historyRows {
		rawRows = append(rawRows, rawValuationRowFromHistory(row))
	}
	quoteIDSet := collectQuoteIDs(rawRows)

	quoteSources, err := s.resolveQuoteSources(ctx, quoteIDSet)
	if err != nil {
		return nil, err
	}
	decimalsByUnit, err := s.unitDecimalsMap(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]ValuationHistoryItem, 0, len(rawRows))
	for _, r := range rawRows {
		v := buildValuationFromRow(r, quoteSources, decimalsByUnit)
		item := ValuationHistoryItem{
			ID:               r.id,
			Unit:             v.Unit,
			RateQuoteID:      v.RateQuoteID,
			RateInIRR:        v.RateInIRR,
			QuotedAt:         v.QuotedAt,
			Source:           v.Source,
			EquivalentAmount: v.EquivalentAmount,
			IsStale:          v.IsStale,
			Missing:          v.Missing,
			IsManualOverride: v.IsManualOverride,
			OverrideActor:    nullStrPtr(r.overrideActor),
			OverrideReason:   nullStrPtr(r.overrideReason),
			ComputedAt:       r.computedAt.UTC(),
			RecordVersion:    r.recordVersion,
			SupersededReason: nullStrPtr(r.supersededReason),
		}
		if r.supersededAt.Valid {
			st := r.supersededAt.Time.UTC()
			item.SupersededAt = &st
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *PostgresStore) OverrideEntryValuation(ctx context.Context, input OverrideValuationInput) (Valuation, error) {
	rate, err := ParsePositiveRate(input.RateInIRR)
	if err != nil {
		return Valuation{}, ErrValuationRateInvalid
	}
	reason := strings.TrimSpace(input.Reason)
	if n := utf8.RuneCountInString(reason); n < 1 || n > 500 {
		return Valuation{}, ErrValuationReason
	}
	actor := strings.TrimSpace(input.Actor)
	if actor == "" {
		return Valuation{}, errPaymentActor
	}
	unitCode := strings.TrimSpace(input.UnitCode)

	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Valuation{}, err
	}
	defer func() { _ = tx.Rollback() }()

	locked, err := expenseRecorder.Lock(ctx, tx, orgID, input.EntryID, nil)
	if err != nil {
		return Valuation{}, mapRecorderError(err)
	}

	units, err := s.orgValuationUnitsTx(ctx, tx, orgID)
	if err != nil {
		return Valuation{}, err
	}
	var (
		targetUnit ValuationUnit
		unitFound  bool
	)
	for _, u := range units {
		if u.Code == unitCode {
			targetUnit = u
			unitFound = true
			break
		}
	}
	if !unitFound {
		return Valuation{}, ErrValuationUnitNotFound
	}

	queries := sqlcgen.New(tx)
	amountMinor, err := queries.GetExpenseAmountMinorUnits(ctx, sqlcgen.GetExpenseAmountMinorUnitsParams{
		OrgID: orgID, ID: input.EntryID,
	})
	if err != nil {
		return Valuation{}, err
	}
	equiv, err := ComputeEquivalent(amountMinor, rate, targetUnit.Decimals)
	if err != nil {
		return Valuation{}, err
	}

	oldRate, err := queries.GetCurrentEntryValuationRate(ctx, sqlcgen.GetCurrentEntryValuationRateParams{
		OrgID: orgID, RecordID: input.EntryID, UnitCode: unitCode,
	})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Valuation{}, err
	}
	var oldRateAny any
	if oldRate != "" {
		oldRateAny = TrimRateDecimal(oldRate)
	}

	if err := queries.SupersedeCurrentEntryUnitValuation(ctx, sqlcgen.SupersedeCurrentEntryUnitValuationParams{
		OrgID: orgID, RecordID: input.EntryID, UnitCode: unitCode,
	}); err != nil {
		return Valuation{}, err
	}

	nextVersion := locked.Version + 1
	if err := queries.InsertManualValuationOverride(ctx, sqlcgen.InsertManualValuationOverrideParams{
		ID:               uuid.New(),
		OrgID:            orgID,
		RecordID:         input.EntryID,
		UnitCode:         unitCode,
		RateInIrr:        rate,
		EquivalentAmount: equiv,
		OverrideActor:    sql.NullString{String: actor, Valid: true},
		OverrideReason:   sql.NullString{String: reason, Valid: true},
		RecordVersion:    int32(nextVersion),
	}); err != nil {
		return Valuation{}, err
	}

	snapshot, err := expenseSnapshotTx(ctx, tx, orgID, input.EntryID)
	if err != nil {
		return Valuation{}, err
	}
	if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        input.EntryID,
		Action:          revisions.ActionValuationOverridden,
		Actor:           actor,
		Before:          snapshot,
		After:           snapshot,
		RecordUnchanged: true,
		Details: map[string]any{
			"unit":            unitCode,
			"old_rate_in_irr": oldRateAny,
			"new_rate_in_irr": rate,
			"reason":          reason,
		},
	}); err != nil {
		return Valuation{}, mapRecorderError(err)
	}
	if err := tx.Commit(); err != nil {
		return Valuation{}, err
	}

	manualSrc := "manual"
	return Valuation{
		Unit:             unitCode,
		RateInIRR:        &rate,
		Source:           &manualSrc,
		EquivalentAmount: &equiv,
		IsStale:          false,
		Missing:          false,
		IsManualOverride: true,
	}, nil
}

func minorUnitsEqual(a, b string) bool {
	ai, okA := new(big.Int).SetString(strings.TrimSpace(a), 10)
	bi, okB := new(big.Int).SetString(strings.TrimSpace(b), 10)
	if okA && okB {
		return ai.Cmp(bi) == 0
	}
	return strings.TrimSpace(a) == strings.TrimSpace(b)
}
