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
	rows, err := tx.QueryContext(ctx, `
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
		if err := rows.Scan(&code); err != nil {
			_ = rows.Close()
			return nil, err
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
			quoteIDArg any
			rateArg    any
			quotedArg  any
			equivArg   any
		)
		if !val.Missing {
			qid, parseErr := uuid.Parse(*val.RateQuoteID)
			if parseErr != nil {
				return nil, parseErr
			}
			quoteIDArg = qid
			rateArg = *val.RateInIRR
			quotedArg = *val.QuotedAt
			equivArg = *val.EquivalentAmount
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO expenses.valuations (
				id, org_id, record_type, record_id, unit_code,
				rate_quote_id, rate_in_irr, quoted_at, equivalent_amount,
				is_stale, is_manual_override, record_version
			) VALUES (
				$1, $2, $3, $4, $5,
				$6, $7, $8, $9,
				$10, false, $11
			)`,
			uuid.New(), orgID, recordType, recordID, unit.Code,
			quoteIDArg, rateArg, quotedArg, equivArg,
			val.IsStale, recordVersion,
		); err != nil {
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

	if _, err := tx.ExecContext(ctx, `
		UPDATE expenses.valuations
		SET superseded_at = now(), superseded_reason = 'edited'
		WHERE org_id = $1 AND record_type = 'entry' AND record_id = $2 AND superseded_at IS NULL`,
		orgID, entryID,
	); err != nil {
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

func queryCurrentValuationRows(
	ctx context.Context,
	db sqlcgen.DBTX,
	orgID uuid.UUID,
	recordType string,
	recordIDs []uuid.UUID,
) ([]rawValuationRow, map[uuid.UUID]struct{}, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT v.record_id::text, v.id::text, v.unit_code, v.rate_quote_id::text,
		       v.rate_in_irr::text, v.quoted_at, v.equivalent_amount::text,
		       v.is_stale, v.is_manual_override
		FROM expenses.valuations v
		LEFT JOIN expenses.org_valuation_units ovu
		  ON ovu.org_id = v.org_id AND ovu.unit_code = v.unit_code
		WHERE v.org_id = $1 AND v.record_type = $2 AND v.record_id = ANY($3::uuid[]) AND v.superseded_at IS NULL
		ORDER BY COALESCE(ovu.position, 999) ASC, v.unit_code ASC`,
		orgID, recordType, recordIDs,
	)
	if err != nil {
		return nil, nil, err
	}
	var rawRows []rawValuationRow
	quoteIDSet := make(map[uuid.UUID]struct{})
	for rows.Next() {
		var r rawValuationRow
		if err := rows.Scan(
			&r.recordID, &r.id, &r.unitCode, &r.rateQuoteID,
			&r.rateInIRR, &r.quotedAt, &r.equivalentAmount,
			&r.isStale, &r.isManualOverride,
		); err != nil {
			_ = rows.Close()
			return nil, nil, err
		}
		if r.rateQuoteID.Valid {
			if qid, parseErr := uuid.Parse(r.rateQuoteID.String); parseErr == nil {
				quoteIDSet[qid] = struct{}{}
			}
		}
		rawRows = append(rawRows, r)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, nil, err
	}
	return rawRows, quoteIDSet, nil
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
	var exists bool
	if err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM expenses.expenses
			WHERE org_id = $1 AND id = $2 AND record_status IN ('posted', 'void')
		)`, orgID, entryID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrExpenseNotFound
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT v.record_id::text, v.id::text, v.unit_code, v.rate_quote_id::text,
		       v.rate_in_irr::text, v.quoted_at, v.equivalent_amount::text,
		       v.is_stale, v.is_manual_override, v.override_actor, v.override_reason,
		       v.computed_at, v.record_version, v.superseded_at, v.superseded_reason
		FROM expenses.valuations v
		LEFT JOIN expenses.org_valuation_units ovu
		  ON ovu.org_id = v.org_id AND ovu.unit_code = v.unit_code
		WHERE v.org_id = $1 AND v.record_type = 'entry' AND v.record_id = $2
		ORDER BY (v.superseded_at IS NOT NULL) ASC, COALESCE(ovu.position, 999) ASC, v.unit_code ASC, v.computed_at DESC, v.id DESC`,
		orgID, entryID,
	)
	if err != nil {
		return nil, err
	}
	var rawRows []rawValuationRow
	quoteIDSet := make(map[uuid.UUID]struct{})
	for rows.Next() {
		var r rawValuationRow
		if err := rows.Scan(
			&r.recordID, &r.id, &r.unitCode, &r.rateQuoteID,
			&r.rateInIRR, &r.quotedAt, &r.equivalentAmount,
			&r.isStale, &r.isManualOverride, &r.overrideActor, &r.overrideReason,
			&r.computedAt, &r.recordVersion, &r.supersededAt, &r.supersededReason,
		); err != nil {
			_ = rows.Close()
			return nil, err
		}
		if r.rateQuoteID.Valid {
			if qid, parseErr := uuid.Parse(r.rateQuoteID.String); parseErr == nil {
				quoteIDSet[qid] = struct{}{}
			}
		}
		rawRows = append(rawRows, r)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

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

	var amountMinor string
	if err := tx.QueryRowContext(ctx, `
		SELECT amount_minor_units::text
		FROM expenses.expenses
		WHERE org_id = $1 AND id = $2`, orgID, input.EntryID).Scan(&amountMinor); err != nil {
		return Valuation{}, err
	}
	equiv, err := ComputeEquivalent(amountMinor, rate, targetUnit.Decimals)
	if err != nil {
		return Valuation{}, err
	}

	var oldRateNull sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT rate_in_irr::text
		FROM expenses.valuations
		WHERE org_id = $1 AND record_type = 'entry' AND record_id = $2 AND unit_code = $3 AND superseded_at IS NULL`,
		orgID, input.EntryID, unitCode,
	).Scan(&oldRateNull)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Valuation{}, err
	}
	var oldRateAny any
	if oldRateNull.Valid {
		oldRateAny = TrimRateDecimal(oldRateNull.String)
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE expenses.valuations
		SET superseded_at = now(), superseded_reason = 'overridden'
		WHERE org_id = $1 AND record_type = 'entry' AND record_id = $2 AND unit_code = $3 AND superseded_at IS NULL`,
		orgID, input.EntryID, unitCode,
	); err != nil {
		return Valuation{}, err
	}

	nextVersion := locked.Version + 1
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO expenses.valuations (
			id, org_id, record_type, record_id, unit_code,
			rate_quote_id, rate_in_irr, quoted_at, equivalent_amount,
			is_stale, is_manual_override, override_actor, override_reason,
			record_version
		) VALUES (
			$1, $2, 'entry', $3, $4,
			NULL, $5, NULL, $6,
			false, true, $7, $8,
			$9
		)`,
		uuid.New(), orgID, input.EntryID, unitCode,
		rate, equiv, actor, reason, nextVersion,
	); err != nil {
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
