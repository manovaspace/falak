package sales

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

const (
	revActionClosed   = "closed"
	revActionReopened = "reopened"
)

var dayCloseRecorder = mustDayCloseRecorder()

func mustDayCloseRecorder() *revisions.Recorder {
	rec, err := revisions.NewRecorder(revisions.Config{
		EntityTable:         "sales.day_closes",
		RevisionTable:       "sales.day_close_revisions",
		EntityIDColumn:      "day_close_id",
		BaselineActorColumn: "created_by_subject",
		StatusColumn:        "status",
	})
	if err != nil {
		panic(err)
	}
	return rec
}

func mapDayCloseRecorderError(err error) error {
	switch {
	case errors.Is(err, revisions.ErrEntityNotFound):
		return ErrDayCloseNotFound
	case errors.Is(err, revisions.ErrVersionConflict):
		return ErrVersionConflict
	default:
		return err
	}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// ListPaymentMethodAccounts returns the site's configured payment-method and
// channel money-account mappings.
func (s *PostgresStore) ListPaymentMethodAccounts(ctx context.Context, siteID uuid.UUID) ([]PaymentMethodAccount, error) {
	rows, err := s.queries.ListPaymentMethodAccounts(ctx, sqlcgen.ListPaymentMethodAccountsParams{
		OrgID:  orgID(ctx),
		SiteID: siteID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]PaymentMethodAccount, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapPaymentMethodAccountRow(r))
	}
	return out, nil
}

// ReplacePaymentMethodAccounts atomically replaces a site's payment-method
// money-account mappings inside a transaction.
func (s *PostgresStore) ReplacePaymentMethodAccounts(ctx context.Context, siteID uuid.UUID, items []PaymentMethodAccountInput) ([]PaymentMethodAccount, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	qtx := s.queries.WithTx(tx)
	if err := qtx.DeleteSitePaymentMethodAccounts(ctx, sqlcgen.DeleteSitePaymentMethodAccountsParams{
		OrgID:  org,
		SiteID: siteID,
	}); err != nil {
		return nil, err
	}
	for _, item := range items {
		if _, err := qtx.InsertPaymentMethodAccount(ctx, sqlcgen.InsertPaymentMethodAccountParams{
			ID:             uuid.New(),
			OrgID:          org,
			SiteID:         siteID,
			PaymentMethod:  item.PaymentMethod,
			ChannelID:      toNullUUID(item.ChannelID),
			MoneyAccountID: item.MoneyAccountID,
		}); err != nil {
			if isUniqueViolation(err) {
				return nil, invalidError(apierr.InvalidBody, "duplicate payment_method and channel_id mapping")
			}
			return nil, err
		}
	}
	rows, err := qtx.ListPaymentMethodAccounts(ctx, sqlcgen.ListPaymentMethodAccountsParams{
		OrgID:  org,
		SiteID: siteID,
	})
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	out := make([]PaymentMethodAccount, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapPaymentMethodAccountRow(r))
	}
	return out, nil
}

// ListDayCloses lists day closes matching filter, constrained by SiteScope.
func (s *PostgresStore) ListDayCloses(ctx context.Context, filter DayCloseListFilter) ([]DayClose, int, error) {
	org := orgID(ctx)
	if filter.SiteScope.Restrict && len(filter.SiteScope.SiteIDs) == 0 {
		return []DayClose{}, 0, nil
	}

	var siteParam uuid.NullUUID
	if filter.SiteID != nil {
		siteParam = uuid.NullUUID{UUID: *filter.SiteID, Valid: true}
	}
	var fromParam, toParam sql.NullTime
	if filter.FromDate != nil {
		t := time.Date(filter.FromDate.Year, filter.FromDate.Month, filter.FromDate.Day, 0, 0, 0, 0, time.UTC)
		fromParam = sql.NullTime{Time: t, Valid: true}
	}
	if filter.ToDate != nil {
		t := time.Date(filter.ToDate.Year, filter.ToDate.Month, filter.ToDate.Day, 0, 0, 0, 0, time.UTC)
		toParam = sql.NullTime{Time: t, Valid: true}
	}
	var statusParam sql.NullString
	if filter.Status != nil {
		statusParam = sql.NullString{String: *filter.Status, Valid: true}
	}
	allowedCSV := uuidCSV(filter.SiteScope.SiteIDs)
	searchTerm := likeEscaped(strings.TrimSpace(filter.Search))
	matchingSitesCSV := uuidCSV(filter.MatchingSiteIDs)

	total, err := s.queries.CountDayCloses(ctx, sqlcgen.CountDayClosesParams{
		OrgID:              org,
		SiteID:             siteParam,
		FromDate:           fromParam,
		ToDate:             toParam,
		Status:             statusParam,
		RestrictSites:      filter.SiteScope.Restrict,
		AllowedSitesCsv:    allowedCSV,
		Search:             searchTerm,
		MatchingSiteIdsCsv: matchingSitesCSV,
	})
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []DayClose{}, 0, nil
	}

	offset := (filter.Page - 1) * filter.PageSize
	rows, err := s.queries.ListDayCloses(ctx, sqlcgen.ListDayClosesParams{
		OrgID:              org,
		Limit:              int32(filter.PageSize),
		Offset:             int32(offset),
		SiteID:             siteParam,
		FromDate:           fromParam,
		ToDate:             toParam,
		Status:             statusParam,
		RestrictSites:      filter.SiteScope.Restrict,
		AllowedSitesCsv:    allowedCSV,
		Search:             searchTerm,
		MatchingSiteIdsCsv: matchingSitesCSV,
	})
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return []DayClose{}, int(total), nil
	}

	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	lineRows, err := s.queries.ListDayCloseLinesByIDs(ctx, sqlcgen.ListDayCloseLinesByIDsParams{
		OrgID:          org,
		DayCloseIdsCsv: uuidCSV(ids),
	})
	if err != nil {
		return nil, 0, err
	}
	channelNames, err := s.loadChannelNamesForLines(ctx, s.queries, org, lineRows)
	if err != nil {
		return nil, 0, err
	}
	linesByDC := make(map[uuid.UUID][]DayCloseLine, len(rows))
	for _, lr := range lineRows {
		linesByDC[lr.DayCloseID] = append(linesByDC[lr.DayCloseID], mapDayCloseLineRow(lr, channelNames))
	}

	tipRows, err := s.queries.ListDayCloseTipsByIDs(ctx, sqlcgen.ListDayCloseTipsByIDsParams{
		OrgID:          org,
		DayCloseIdsCsv: uuidCSV(ids),
	})
	if err != nil {
		return nil, 0, err
	}
	tipsByDC := make(map[uuid.UUID][]DayCloseTip, len(rows))
	for _, tr := range tipRows {
		tipsByDC[tr.DayCloseID] = append(tipsByDC[tr.DayCloseID], mapDayCloseTipRow(tr))
	}

	items := make([]DayClose, 0, len(rows))
	for _, r := range rows {
		dc := mapDayCloseRow(sqlcgen.GetDayCloseRow(r), linesByDC[r.ID], tipsByDC[r.ID])
		items = append(items, dc)
	}
	return items, int(total), nil
}

// GetDayClose returns one day close with its breakdown lines and tips.
func (s *PostgresStore) GetDayClose(ctx context.Context, id uuid.UUID) (DayClose, error) {
	org := orgID(ctx)
	row, err := s.queries.GetDayClose(ctx, sqlcgen.GetDayCloseParams{
		OrgID: org,
		ID:    id,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return DayClose{}, ErrDayCloseNotFound
	}
	if err != nil {
		return DayClose{}, err
	}
	lineRows, err := s.queries.ListDayCloseLines(ctx, sqlcgen.ListDayCloseLinesParams{
		OrgID:      org,
		DayCloseID: id,
	})
	if err != nil {
		return DayClose{}, err
	}
	channelNames, err := s.loadChannelNamesForLines(ctx, s.queries, org, lineRows)
	if err != nil {
		return DayClose{}, err
	}
	lines := make([]DayCloseLine, 0, len(lineRows))
	for _, lr := range lineRows {
		lines = append(lines, mapDayCloseLineRow(lr, channelNames))
	}
	tipRows, err := s.queries.ListDayCloseTips(ctx, sqlcgen.ListDayCloseTipsParams{
		OrgID:      org,
		DayCloseID: id,
	})
	if err != nil {
		return DayClose{}, err
	}
	tips := make([]DayCloseTip, 0, len(tipRows))
	for _, tr := range tipRows {
		tips = append(tips, mapDayCloseTipRow(tr))
	}
	return mapDayCloseRow(row, lines, tips), nil
}

// CreateDayClose creates a new open day close and records revision 1.
func (s *PostgresStore) CreateDayClose(ctx context.Context, input CreateDayCloseInput) (DayClose, error) {
	if input.CountedCashMinor != nil && *input.CountedCashMinor < 0 {
		return DayClose{}, invalidError(apierr.InvalidAmount, "counted_cash_minor must be zero or positive")
	}
	if input.TipBoxCountedMinor != nil && *input.TipBoxCountedMinor < 0 {
		return DayClose{}, invalidError(apierr.InvalidAmount, "tip_box_counted_minor must be zero or positive")
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return DayClose{}, err
	}
	defer func() { _ = tx.Rollback() }()

	qtx := s.queries.WithTx(tx)
	dcID := uuid.New()
	bDate := time.Date(input.BusinessDate.Year, input.BusinessDate.Month, input.BusinessDate.Day, 0, 0, 0, 0, time.UTC)
	var notesParam sql.NullString
	if input.Notes != nil {
		notesParam = sql.NullString{String: *input.Notes, Valid: true}
	}
	if _, err := qtx.InsertDayClose(ctx, sqlcgen.InsertDayCloseParams{
		ID:                 dcID,
		OrgID:              org,
		SiteID:             input.SiteID,
		BusinessDate:       bDate,
		Notes:              notesParam,
		OpeningCashMinor:   toNullInt64(input.OpeningCashMinor),
		CountedCashMinor:   toNullInt64(input.CountedCashMinor),
		TipBoxOpeningMinor: toNullInt64(input.TipBoxOpeningMinor),
		TipBoxCountedMinor: toNullInt64(input.TipBoxCountedMinor),
		CreatedBySubject:   input.ActorSubject,
	}); err != nil {
		if isUniqueViolation(err) {
			return DayClose{}, conflictError(apierr.SalesDayCloseAlreadyExists, "day close already exists for this site and business date")
		}
		return DayClose{}, err
	}

	if err := insertDayCloseLinesTx(ctx, qtx, org, dcID, input.Lines); err != nil {
		return DayClose{}, err
	}
	if err := insertDayCloseTipsTx(ctx, qtx, org, dcID, input.Tips); err != nil {
		return DayClose{}, err
	}

	created, err := loadDayCloseTx(ctx, qtx, org, dcID)
	if err != nil {
		return DayClose{}, err
	}
	if _, err := dayCloseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           org,
		EntityID:        dcID,
		Action:          revisions.ActionCreated,
		Actor:           input.ActorSubject,
		After:           dayCloseSnapshot(created),
		RecordUnchanged: true,
	}); err != nil {
		return DayClose{}, mapDayCloseRecorderError(err)
	}
	if err := tx.Commit(); err != nil {
		return DayClose{}, err
	}
	return created, nil
}

// UpdateDayClose updates notes/lines/cash counts/tips on an open day close and appends a revision.
func (s *PostgresStore) UpdateDayClose(ctx context.Context, id uuid.UUID, input UpdateDayCloseInput) (DayClose, error) {
	if input.SetCountedCash && input.CountedCashMinor != nil && *input.CountedCashMinor < 0 {
		return DayClose{}, invalidError(apierr.InvalidAmount, "counted_cash_minor must be zero or positive")
	}
	if input.SetTipBoxCounted && input.TipBoxCountedMinor != nil && *input.TipBoxCountedMinor < 0 {
		return DayClose{}, invalidError(apierr.InvalidAmount, "tip_box_counted_minor must be zero or positive")
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return DayClose{}, err
	}
	defer func() { _ = tx.Rollback() }()

	locked, err := dayCloseRecorder.Lock(ctx, tx, org, id, input.ExpectedVersion)
	if err != nil {
		return DayClose{}, mapDayCloseRecorderError(err)
	}
	if locked.Status != DayCloseStatusOpen {
		return DayClose{}, conflictError(apierr.SalesDayCloseAlreadyClosed, "closed day close cannot be edited")
	}

	qtx := s.queries.WithTx(tx)
	before, err := loadDayCloseTx(ctx, qtx, org, id)
	if err != nil {
		return DayClose{}, err
	}
	beforeSnap := dayCloseSnapshot(before)

	if err := applyDayCloseOpenUpdatesTx(ctx, tx, qtx, org, id, input); err != nil {
		return DayClose{}, err
	}

	after, err := loadDayCloseTx(ctx, qtx, org, id)
	if err != nil {
		return DayClose{}, err
	}
	res, err := dayCloseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           org,
		EntityID:        id,
		ExpectedVersion: input.ExpectedVersion,
		Action:          revisions.ActionUpdated,
		Actor:           input.ActorSubject,
		Before:          beforeSnap,
		After:           dayCloseSnapshot(after),
	})
	if err != nil {
		return DayClose{}, mapDayCloseRecorderError(err)
	}
	after.Version = res.Version
	if err := tx.Commit(); err != nil {
		return DayClose{}, err
	}
	return after, nil
}

// CloseDayClose validates mappings, computes cash/tip box expected & over/short,
// transitions the day close to closed, records a revision, posts Finance entries
// (sales, held_for_others tips, and over/short cash adjustment), and opens a
// cash_over_short discrepancy when over_short_minor != 0.
func (s *PostgresStore) CloseDayClose(ctx context.Context, id uuid.UUID, input CloseDayCloseInput) (DayClose, error) {
	if input.Poster == nil {
		return DayClose{}, errors.New("finance poster is required")
	}
	if input.SetCountedCash && input.CountedCashMinor != nil && *input.CountedCashMinor < 0 {
		return DayClose{}, invalidError(apierr.InvalidAmount, "counted_cash_minor must be zero or positive")
	}
	if input.SetTipBoxCounted && input.TipBoxCountedMinor != nil && *input.TipBoxCountedMinor < 0 {
		return DayClose{}, invalidError(apierr.InvalidAmount, "tip_box_counted_minor must be zero or positive")
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return DayClose{}, err
	}
	defer func() { _ = tx.Rollback() }()

	locked, err := dayCloseRecorder.Lock(ctx, tx, org, id, input.ExpectedVersion)
	if err != nil {
		return DayClose{}, mapDayCloseRecorderError(err)
	}
	if locked.Status != DayCloseStatusOpen {
		return DayClose{}, conflictError(apierr.SalesDayCloseAlreadyClosed, "day close is already closed")
	}

	qtx := s.queries.WithTx(tx)
	before, err := loadDayCloseTx(ctx, qtx, org, id)
	if err != nil {
		return DayClose{}, err
	}
	beforeSnap := dayCloseSnapshot(before)

	if input.SetOpeningCash || input.SetCountedCash || input.SetTipBoxOpening || input.SetTipBoxCounted || input.SetTips {
		if err := applyDayCloseOpenUpdatesTx(ctx, tx, qtx, org, id, UpdateDayCloseInput{
			SetOpeningCash:     input.SetOpeningCash,
			OpeningCashMinor:   input.OpeningCashMinor,
			SetCountedCash:     input.SetCountedCash,
			CountedCashMinor:   input.CountedCashMinor,
			SetTipBoxOpening:   input.SetTipBoxOpening,
			TipBoxOpeningMinor: input.TipBoxOpeningMinor,
			SetTipBoxCounted:   input.SetTipBoxCounted,
			TipBoxCountedMinor: input.TipBoxCountedMinor,
			SetTips:            input.SetTips,
			Tips:               input.Tips,
		}); err != nil {
			return DayClose{}, err
		}
	}

	current, err := loadDayCloseTx(ctx, qtx, org, id)
	if err != nil {
		return DayClose{}, err
	}

	mappingRows, err := qtx.ListPaymentMethodAccounts(ctx, sqlcgen.ListPaymentMethodAccountsParams{
		OrgID:  org,
		SiteID: current.SiteID,
	})
	if err != nil {
		return DayClose{}, err
	}
	mappings := make([]PaymentMethodAccount, 0, len(mappingRows))
	for _, r := range mappingRows {
		mappings = append(mappings, mapPaymentMethodAccountRow(r))
	}

	totals, err := AggregateDayCloseByAccount(current.Lines, mappings, input.ChannelNames)
	if err != nil {
		return DayClose{}, err
	}

	var (
		boxes            SiteCashBoxesSummary
		tipBoxID         *uuid.UUID
		cashBoxID        *uuid.UUID
		openingCash      = current.OpeningCashMinor
		expectedCash     *int64
		overShort        *int64
		tipBoxOpening    = current.TipBoxOpeningMinor
		tipBoxExpected   *int64
		tipBoxOverShort  *int64
		cashAdjustment   *DayCloseCashAdjustment
		tipBoxAdjustment *DayCloseCashAdjustment
		cashUnit         = "IRR"
		tipBoxUnit       = "IRR"
	)

	if current.CountedCashMinor == nil {
		return DayClose{}, invalidError(apierr.InvalidRequest, "counted_cash_minor is required to close a day")
	}

	diffNote, err := normalizeNoteField(input.DifferenceNote, "difference_note")
	if err != nil {
		return DayClose{}, err
	}

	cashTipsTotal := CashTipsMinor(current.Tips)
	needBoxes := current.CountedCashMinor != nil || current.TipBoxCountedMinor != nil || cashTipsTotal > 0
	if needBoxes {
		if input.Boxes == nil {
			return DayClose{}, errors.New("site cash box reader is required")
		}
		boxes, err = input.Boxes.SiteCashBoxesSummary(database.WithTx(ctx, tx), SiteCashBoxesQuery{
			SiteID:             current.SiteID,
			PreferredCashBoxID: PreferredCashAccountFromMappings(mappings),
			WindowStart:        input.WindowStart,
			WindowEnd:          input.WindowEnd,
			ExcludeDayCloseID:  &id,
		})
		if err != nil {
			return DayClose{}, err
		}
		if boxes.TipBox != nil {
			idCopy := boxes.TipBox.AccountID
			tipBoxID = &idCopy
			if strings.TrimSpace(boxes.TipBox.Currency) != "" {
				tipBoxUnit = boxes.TipBox.Currency
			}
		}
	}

	tipPostings, err := AggregateDayCloseTips(current.Tips, mappings, tipBoxID)
	if err != nil {
		return DayClose{}, err
	}

	if current.CountedCashMinor != nil {
		if boxes.CashBox == nil {
			return DayClose{}, invalidError(apierr.SalesCashBoxNotFound, "no active cash box found for site")
		}
		cbID := boxes.CashBox.AccountID
		cashBoxID = &cbID
		if strings.TrimSpace(boxes.CashBox.Currency) != "" {
			cashUnit = boxes.CashBox.Currency
		}
		openVal := boxes.CashBox.OpeningMinor
		if openingCash != nil {
			openVal = *openingCash
		} else {
			openingCash = &openVal
		}
		expVal := ExpectedCash(openVal, CashSalesMinor(current.Lines), boxes.CashBox.InMinor, boxes.CashBox.OutMinor)
		osVal := OverOrShort(*current.CountedCashMinor, expVal)
		expectedCash = &expVal
		overShort = &osVal
		if osVal != 0 {
			cashAdjustment = &DayCloseCashAdjustment{
				MoneyAccountID: cbID,
				DeltaMinor:     osVal,
			}
		}
	}

	if current.TipBoxCountedMinor != nil {
		if boxes.TipBox == nil {
			return DayClose{}, invalidError(apierr.SalesTipBoxNotFound, "no active tip box found for site")
		}
		tipOpenVal := boxes.TipBox.OpeningMinor
		if tipBoxOpening != nil {
			tipOpenVal = *tipBoxOpening
		} else {
			tipBoxOpening = &tipOpenVal
		}
		tipExpVal := ExpectedCash(tipOpenVal, cashTipsTotal, boxes.TipBox.InMinor, boxes.TipBox.OutMinor)
		tipOsVal := OverOrShort(*current.TipBoxCountedMinor, tipExpVal)
		tipBoxExpected = &tipExpVal
		tipBoxOverShort = &tipOsVal
		if tipOsVal != 0 {
			tipBoxAdjustment = &DayCloseCashAdjustment{
				MoneyAccountID: boxes.TipBox.AccountID,
				DeltaMinor:     tipOsVal,
			}
		}
	}

	hasCashDiff := overShort != nil && *overShort != 0
	hasTipBoxDiff := tipBoxOverShort != nil && *tipBoxOverShort != 0
	if (hasCashDiff || hasTipBoxDiff) && diffNote == nil {
		return DayClose{}, invalidError(apierr.SalesDayCloseDifferenceNoteRequired, "difference_note is required when cash or tip-box difference is non-zero")
	}

	var diffNoteParam sql.NullString
	if diffNote != nil {
		diffNoteParam = sql.NullString{String: *diffNote, Valid: true}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE sales.day_closes
		SET status = 'closed',
		    closed_at = now(),
		    closed_by_subject = $3,
		    opening_cash_minor = $4,
		    expected_cash_minor = $5,
		    over_short_minor = $6,
		    cash_box_id = $7,
		    tip_box_opening_minor = $8,
		    tip_box_expected_minor = $9,
		    tip_box_over_short_minor = $10,
		    tip_box_id = $11,
		    difference_note = $12,
		    discrepancy_id = NULL,
		    tip_box_discrepancy_id = NULL,
		    updated_at = now()
		WHERE org_id = $1 AND id = $2`,
		org, id, input.ActorSubject,
		toNullInt64(openingCash),
		toNullInt64(expectedCash),
		toNullInt64(overShort),
		toNullUUID(cashBoxID),
		toNullInt64(tipBoxOpening),
		toNullInt64(tipBoxExpected),
		toNullInt64(tipBoxOverShort),
		toNullUUID(tipBoxID),
		diffNoteParam,
	); err != nil {
		return DayClose{}, err
	}

	after, err := loadDayCloseTx(ctx, qtx, org, id)
	if err != nil {
		return DayClose{}, err
	}
	res, err := dayCloseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           org,
		EntityID:        id,
		ExpectedVersion: input.ExpectedVersion,
		Action:          revActionClosed,
		Actor:           input.ActorSubject,
		Before:          beforeSnap,
		After:           dayCloseSnapshot(after),
		RecordUnchanged: true,
	})
	if err != nil {
		return DayClose{}, mapDayCloseRecorderError(err)
	}
	after.Version = res.Version

	parsedDate, err := businessday.ParseDate(after.BusinessDate)
	if err != nil {
		return DayClose{}, err
	}
	postedIDs, err := input.Poster.PostDayCloseEntries(database.WithTx(ctx, tx), PostDayCloseInput{
		DayCloseID:       id,
		SiteID:           after.SiteID,
		BusinessDate:     parsedDate,
		Version:          res.Version,
		OccurredAt:       input.OccurredAt,
		ActorSubject:     input.ActorSubject,
		AccountTotals:    totals,
		TipPostings:      tipPostings,
		CashAdjustment:   cashAdjustment,
		TipBoxAdjustment: tipBoxAdjustment,
	})
	if err != nil {
		return DayClose{}, err
	}
	if postedIDs != nil {
		after.PostedEntryIDs = postedIDs
	}

	discWriter := input.Discrepancies
	if discWriter == nil {
		discWriter = s.discrepancies
	}
	if cashAdjustment != nil && cashAdjustment.DeltaMinor != 0 && discWriter != nil {
		discID, err := discWriter.OpenCashOverShortDiscrepancy(database.WithTx(ctx, tx), CashOverShortDiscrepancyInput{
			DayCloseID:     id,
			SiteID:         after.SiteID,
			Version:        res.Version,
			ExpectedMinor:  *expectedCash,
			ActualMinor:    *current.CountedCashMinor,
			OverShortMinor: cashAdjustment.DeltaMinor,
			Unit:           cashUnit,
			OccurredAt:     input.OccurredAt,
		})
		if err != nil {
			return DayClose{}, err
		}
		if discID != uuid.Nil {
			if _, err := tx.ExecContext(ctx, `
				UPDATE sales.day_closes
				SET discrepancy_id = $3
				WHERE org_id = $1 AND id = $2`,
				org, id, discID,
			); err != nil {
				return DayClose{}, err
			}
			after.DiscrepancyID = &discID
		}
	}
	if hasTipBoxDiff && discWriter != nil {
		tipDiscID, err := discWriter.OpenCashOverShortDiscrepancy(database.WithTx(ctx, tx), CashOverShortDiscrepancyInput{
			DayCloseID:     id,
			SiteID:         after.SiteID,
			Version:        res.Version,
			ExpectedMinor:  *tipBoxExpected,
			ActualMinor:    *current.TipBoxCountedMinor,
			OverShortMinor: *tipBoxOverShort,
			Unit:           tipBoxUnit,
			OccurredAt:     input.OccurredAt,
		})
		if err != nil {
			return DayClose{}, err
		}
		if tipDiscID != uuid.Nil {
			if _, err := tx.ExecContext(ctx, `
				UPDATE sales.day_closes
				SET tip_box_discrepancy_id = $3
				WHERE org_id = $1 AND id = $2`,
				org, id, tipDiscID,
			); err != nil {
				return DayClose{}, err
			}
			after.TipBoxDiscrepancyID = &tipDiscID
		}
	}

	if err := tx.Commit(); err != nil {
		return DayClose{}, err
	}
	return after, nil
}

// ReopenDayClose transitions a closed day close back to open, records a
// revision with reason, reverses the posted Finance entries, and closes any
// open cash_over_short discrepancy atomically.
func (s *PostgresStore) ReopenDayClose(ctx context.Context, id uuid.UUID, input ReopenDayCloseInput) (DayClose, error) {
	if input.Poster == nil {
		return DayClose{}, errors.New("finance poster is required")
	}
	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return DayClose{}, invalidError(apierr.ReasonRequired, "reason is required")
	}
	if utf8.RuneCountInString(reason) > maxReopenReasonLen {
		return DayClose{}, invalidError(apierr.InvalidReason, "reason must be 500 characters or fewer")
	}

	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return DayClose{}, err
	}
	defer func() { _ = tx.Rollback() }()

	locked, err := dayCloseRecorder.Lock(ctx, tx, org, id, input.ExpectedVersion)
	if err != nil {
		return DayClose{}, mapDayCloseRecorderError(err)
	}
	if locked.Status != DayCloseStatusClosed {
		return DayClose{}, conflictError(apierr.SalesDayCloseAlreadyOpen, "day close is already open")
	}
	closedVersion := locked.Version

	qtx := s.queries.WithTx(tx)
	before, err := loadDayCloseTx(ctx, qtx, org, id)
	if err != nil {
		return DayClose{}, err
	}
	beforeSnap := dayCloseSnapshot(before)

	if _, err := tx.ExecContext(ctx, `
		UPDATE sales.day_closes
		SET status = 'open',
		    closed_at = NULL,
		    closed_by_subject = NULL,
		    reopened_at = now(),
		    reopened_by_subject = $3,
		    reopen_reason = $4,
		    expected_cash_minor = NULL,
		    over_short_minor = NULL,
		    tip_box_expected_minor = NULL,
		    tip_box_over_short_minor = NULL,
		    difference_note = NULL,
		    discrepancy_id = NULL,
		    tip_box_discrepancy_id = NULL,
		    updated_at = now()
		WHERE org_id = $1 AND id = $2`,
		org, id, input.ActorSubject, reason,
	); err != nil {
		return DayClose{}, err
	}

	after, err := loadDayCloseTx(ctx, qtx, org, id)
	if err != nil {
		return DayClose{}, err
	}
	res, err := dayCloseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           org,
		EntityID:        id,
		ExpectedVersion: input.ExpectedVersion,
		Action:          revActionReopened,
		Actor:           input.ActorSubject,
		Details:         map[string]any{"reason": reason},
		Before:          beforeSnap,
		After:           dayCloseSnapshot(after),
		RecordUnchanged: true,
	})
	if err != nil {
		return DayClose{}, mapDayCloseRecorderError(err)
	}
	after.Version = res.Version

	txCtx := database.WithTx(ctx, tx)
	if err := input.Poster.ReverseDayCloseEntries(txCtx, ReverseDayCloseInput{
		DayCloseID:    id,
		ClosedVersion: closedVersion,
		ReopenVersion: res.Version,
		ActorSubject:  input.ActorSubject,
		Reason:        reason,
	}); err != nil {
		return DayClose{}, err
	}

	discWriter := input.Discrepancies
	if discWriter == nil {
		discWriter = s.discrepancies
	}
	if discWriter != nil {
		sourceRef := refs.Ref{Module: "sales", Type: "day_close", ID: id, Version: int64(closedVersion)}
		closingRef := refs.Ref{Module: "sales", Type: "day_close", ID: id, Version: int64(res.Version)}
		if _, err := discWriter.CloseBySource(txCtx, sourceRef, closingRef, input.ActorSubject, "بازگشایی مجدد بست روز: "+reason); err != nil {
			return DayClose{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return DayClose{}, err
	}
	return after, nil
}

// ListDayCloseRevisions returns the ordered audit trail of revisions for a day close.
func (s *PostgresStore) ListDayCloseRevisions(ctx context.Context, dayCloseID uuid.UUID) ([]DayCloseRevision, error) {
	org := orgID(ctx)
	if _, err := s.queries.GetDayClose(ctx, sqlcgen.GetDayCloseParams{
		OrgID: org,
		ID:    dayCloseID,
	}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDayCloseNotFound
		}
		return nil, err
	}
	rows, err := s.queries.ListDayCloseRevisions(ctx, sqlcgen.ListDayCloseRevisionsParams{
		OrgID:      org,
		DayCloseID: dayCloseID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]DayCloseRevision, 0, len(rows))
	for _, r := range rows {
		var changes []revisions.Change
		if len(r.Changes) > 0 {
			if err := json.Unmarshal(r.Changes, &changes); err != nil {
				return nil, fmt.Errorf("decode revision changes: %w", err)
			}
		}
		if changes == nil {
			changes = []revisions.Change{}
		}
		var parentPtr, restoredPtr *int
		if r.ParentRevision.Valid {
			v := int(r.ParentRevision.Int32)
			parentPtr = &v
		}
		if r.RestoredFrom.Valid {
			v := int(r.RestoredFrom.Int32)
			restoredPtr = &v
		}
		var detailsRaw json.RawMessage
		if strings.TrimSpace(r.Details) != "" {
			detailsRaw = json.RawMessage(r.Details)
		}
		out = append(out, DayCloseRevision{
			Revision:       int(r.Revision),
			ParentRevision: parentPtr,
			RestoredFrom:   restoredPtr,
			Action:         r.Action,
			ActorSubject:   r.ActorSubject,
			CreatedAt:      r.CreatedAt.UTC(),
			Snapshot:       json.RawMessage(r.Snapshot),
			Changes:        changes,
			Details:        detailsRaw,
		})
	}
	return out, nil
}

func applyDayCloseOpenUpdatesTx(ctx context.Context, tx *sql.Tx, qtx *sqlcgen.Queries, org, id uuid.UUID, input UpdateDayCloseInput) error {
	var sets []string
	args := []any{org, id}
	if input.SetNotes {
		args = append(args, sql.NullString{String: derefStr(input.Notes), Valid: input.Notes != nil})
		sets = append(sets, fmt.Sprintf("notes = $%d", len(args)))
	}
	if input.SetOpeningCash {
		args = append(args, toNullInt64(input.OpeningCashMinor))
		sets = append(sets, fmt.Sprintf("opening_cash_minor = $%d", len(args)))
	}
	if input.SetCountedCash {
		args = append(args, toNullInt64(input.CountedCashMinor))
		sets = append(sets, fmt.Sprintf("counted_cash_minor = $%d", len(args)))
	}
	if input.SetTipBoxOpening {
		args = append(args, toNullInt64(input.TipBoxOpeningMinor))
		sets = append(sets, fmt.Sprintf("tip_box_opening_minor = $%d", len(args)))
	}
	if input.SetTipBoxCounted {
		args = append(args, toNullInt64(input.TipBoxCountedMinor))
		sets = append(sets, fmt.Sprintf("tip_box_counted_minor = $%d", len(args)))
	}
	if len(sets) > 0 || input.SetLines || input.SetTips {
		sets = append(sets, "updated_at = now()")
		query := "UPDATE sales.day_closes SET " + strings.Join(sets, ", ") + " WHERE org_id = $1 AND id = $2"
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}
	if input.SetLines {
		if err := qtx.DeleteDayCloseLines(ctx, sqlcgen.DeleteDayCloseLinesParams{
			OrgID:      org,
			DayCloseID: id,
		}); err != nil {
			return err
		}
		if err := insertDayCloseLinesTx(ctx, qtx, org, id, input.Lines); err != nil {
			return err
		}
	}
	if input.SetTips {
		if err := qtx.DeleteDayCloseTips(ctx, sqlcgen.DeleteDayCloseTipsParams{
			OrgID:      org,
			DayCloseID: id,
		}); err != nil {
			return err
		}
		if err := insertDayCloseTipsTx(ctx, qtx, org, id, input.Tips); err != nil {
			return err
		}
	}
	return nil
}

func insertDayCloseLinesTx(ctx context.Context, qtx *sqlcgen.Queries, org, dcID uuid.UUID, lines []DayCloseLineInput) error {
	for idx, line := range lines {
		if _, err := qtx.InsertDayCloseLine(ctx, sqlcgen.InsertDayCloseLineParams{
			ID:            uuid.New(),
			OrgID:         org,
			DayCloseID:    dcID,
			ChannelID:     toNullUUID(line.ChannelID),
			PaymentMethod: line.PaymentMethod,
			AmountMinor:   line.AmountMinor,
			OrderCount:    toNullInt32(line.OrderCount),
			Position:      int32(idx),
		}); err != nil {
			if isUniqueViolation(err) {
				return invalidError(apierr.InvalidBody, "duplicate payment_method and channel_id line")
			}
			return err
		}
	}
	return nil
}

func insertDayCloseTipsTx(ctx context.Context, qtx *sqlcgen.Queries, org, dcID uuid.UUID, tips []DayCloseTipInput) error {
	for idx, tip := range tips {
		mode := strings.TrimSpace(tip.SplitMode)
		if mode == "" {
			if tip.PersonPartyID == nil {
				mode = TipSplitShared
			} else {
				mode = TipSplitPerson
			}
		}
		if _, err := qtx.InsertDayCloseTip(ctx, sqlcgen.InsertDayCloseTipParams{
			ID:            uuid.New(),
			OrgID:         org,
			DayCloseID:    dcID,
			PaymentMethod: tip.PaymentMethod,
			PersonPartyID: toNullUUID(tip.PersonPartyID),
			SplitMode:     mode,
			AmountMinor:   tip.AmountMinor,
			Position:      int32(idx),
		}); err != nil {
			if isUniqueViolation(err) {
				return invalidError(apierr.InvalidBody, "duplicate tip payment_method and person_party_id")
			}
			return err
		}
	}
	return nil
}

func loadDayCloseTx(ctx context.Context, qtx *sqlcgen.Queries, org, id uuid.UUID) (DayClose, error) {
	row, err := qtx.GetDayClose(ctx, sqlcgen.GetDayCloseParams{
		OrgID: org,
		ID:    id,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return DayClose{}, ErrDayCloseNotFound
	}
	if err != nil {
		return DayClose{}, err
	}
	lineRows, err := qtx.ListDayCloseLines(ctx, sqlcgen.ListDayCloseLinesParams{
		OrgID:      org,
		DayCloseID: id,
	})
	if err != nil {
		return DayClose{}, err
	}
	channelNames, err := (&PostgresStore{}).loadChannelNamesForLines(ctx, qtx, org, lineRows)
	if err != nil {
		return DayClose{}, err
	}
	lines := make([]DayCloseLine, 0, len(lineRows))
	for _, lr := range lineRows {
		lines = append(lines, mapDayCloseLineRow(lr, channelNames))
	}
	tipRows, err := qtx.ListDayCloseTips(ctx, sqlcgen.ListDayCloseTipsParams{
		OrgID:      org,
		DayCloseID: id,
	})
	if err != nil {
		return DayClose{}, err
	}
	tips := make([]DayCloseTip, 0, len(tipRows))
	for _, tr := range tipRows {
		tips = append(tips, mapDayCloseTipRow(tr))
	}
	return mapDayCloseRow(row, lines, tips), nil
}

func (s *PostgresStore) loadChannelNamesForLines(ctx context.Context, q *sqlcgen.Queries, org uuid.UUID, lineRows []sqlcgen.SalesDayCloseLine) (map[uuid.UUID]string, error) {
	seen := make(map[uuid.UUID]struct{})
	ids := make([]uuid.UUID, 0)
	for _, lr := range lineRows {
		if !lr.ChannelID.Valid {
			continue
		}
		if _, dup := seen[lr.ChannelID.UUID]; dup {
			continue
		}
		seen[lr.ChannelID.UUID] = struct{}{}
		ids = append(ids, lr.ChannelID.UUID)
	}
	out := make(map[uuid.UUID]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := q.ChannelNamesByIDs(ctx, sqlcgen.ChannelNamesByIDsParams{
		OrgID:  org,
		IdsCsv: uuidCSV(ids),
	})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ID] = r.Name
	}
	return out, nil
}

func mapPaymentMethodAccountRow(r sqlcgen.SalesPaymentMethodAccount) PaymentMethodAccount {
	out := PaymentMethodAccount{
		ID:             r.ID,
		SiteID:         r.SiteID,
		PaymentMethod:  r.PaymentMethod,
		MoneyAccountID: r.MoneyAccountID,
		CreatedAt:      r.CreatedAt.UTC(),
		UpdatedAt:      r.UpdatedAt.UTC(),
	}
	if r.ChannelID.Valid {
		id := r.ChannelID.UUID
		out.ChannelID = &id
	}
	return out
}

func mapDayCloseLineRow(r sqlcgen.SalesDayCloseLine, channelNames map[uuid.UUID]string) DayCloseLine {
	out := DayCloseLine{
		ID:            r.ID,
		PaymentMethod: r.PaymentMethod,
		AmountMinor:   r.AmountMinor,
		Position:      r.Position,
	}
	if r.ChannelID.Valid {
		id := r.ChannelID.UUID
		out.ChannelID = &id
		if name, ok := channelNames[id]; ok {
			n := name
			out.ChannelName = &n
		}
	}
	if r.OrderCount.Valid {
		c := r.OrderCount.Int32
		out.OrderCount = &c
	}
	return out
}

func mapDayCloseTipRow(r sqlcgen.SalesDayCloseTip) DayCloseTip {
	out := DayCloseTip{
		ID:            r.ID,
		PaymentMethod: r.PaymentMethod,
		SplitMode:     r.SplitMode,
		AmountMinor:   r.AmountMinor,
		Position:      r.Position,
	}
	if r.PersonPartyID.Valid {
		id := r.PersonPartyID.UUID
		out.PersonPartyID = &id
	}
	return out
}

func mapDayCloseRow(r sqlcgen.GetDayCloseRow, lines []DayCloseLine, tips []DayCloseTip) DayClose {
	if lines == nil {
		lines = []DayCloseLine{}
	}
	if tips == nil {
		tips = []DayCloseTip{}
	}
	var total int64
	for _, l := range lines {
		total += l.AmountMinor
	}
	var tipsTotal int64
	for _, t := range tips {
		tipsTotal += t.AmountMinor
	}
	dc := DayClose{
		ID:                   r.ID,
		SiteID:               r.SiteID,
		BusinessDate:         r.BusinessDate.Format("2006-01-02"),
		Status:               r.Status,
		Version:              int(r.Version),
		TotalMinor:           total,
		TipsTotalMinor:       tipsTotal,
		Lines:                lines,
		Tips:                 tips,
		OpeningCashMinor:     fromNullInt64(r.OpeningCashMinor),
		CountedCashMinor:     fromNullInt64(r.CountedCashMinor),
		ExpectedCashMinor:    fromNullInt64(r.ExpectedCashMinor),
		OverShortMinor:       fromNullInt64(r.OverShortMinor),
		CashBoxID:            fromNullUUID(r.CashBoxID),
		TipBoxOpeningMinor:   fromNullInt64(r.TipBoxOpeningMinor),
		TipBoxCountedMinor:   fromNullInt64(r.TipBoxCountedMinor),
		TipBoxExpectedMinor:  fromNullInt64(r.TipBoxExpectedMinor),
		TipBoxOverShortMinor: fromNullInt64(r.TipBoxOverShortMinor),
		TipBoxID:             fromNullUUID(r.TipBoxID),
		DiscrepancyID:        fromNullUUID(r.DiscrepancyID),
		TipBoxDiscrepancyID:  fromNullUUID(r.TipBoxDiscrepancyID),
		PostedEntryIDs:       []uuid.UUID{},
		Valuations:           []DayCloseValuation{},
		AllowedActions:       []string{},
		CreatedBySubject:     r.CreatedBySubject,
		CreatedAt:            r.CreatedAt.UTC(),
		UpdatedAt:            r.UpdatedAt.UTC(),
	}
	if r.Notes.Valid {
		v := r.Notes.String
		dc.Notes = &v
	}
	if r.DifferenceNote.Valid {
		v := r.DifferenceNote.String
		dc.DifferenceNote = &v
	}
	if r.ClosedAt.Valid {
		t := r.ClosedAt.Time.UTC()
		dc.ClosedAt = &t
	}
	if r.ClosedBySubject.Valid {
		v := r.ClosedBySubject.String
		dc.ClosedBySubject = &v
	}
	if r.ReopenedAt.Valid {
		t := r.ReopenedAt.Time.UTC()
		dc.ReopenedAt = &t
	}
	if r.ReopenedBySubject.Valid {
		v := r.ReopenedBySubject.String
		dc.ReopenedBySubject = &v
	}
	if r.ReopenReason.Valid {
		v := r.ReopenReason.String
		dc.ReopenReason = &v
	}
	return dc
}

func dayCloseSnapshot(dc DayClose) map[string]any {
	lineSnaps := make([]map[string]any, 0, len(dc.Lines))
	for _, l := range dc.Lines {
		var chVal any
		if l.ChannelID != nil {
			chVal = l.ChannelID.String()
		}
		var cntVal any
		if l.OrderCount != nil {
			cntVal = *l.OrderCount
		}
		lineSnaps = append(lineSnaps, map[string]any{
			"channel_id":     chVal,
			"payment_method": l.PaymentMethod,
			"amount_minor":   l.AmountMinor,
			"order_count":    cntVal,
			"position":       l.Position,
		})
	}
	tipSnaps := make([]map[string]any, 0, len(dc.Tips))
	for _, tip := range dc.Tips {
		var personVal any
		if tip.PersonPartyID != nil {
			personVal = tip.PersonPartyID.String()
		}
		tipSnaps = append(tipSnaps, map[string]any{
			"payment_method":  tip.PaymentMethod,
			"person_party_id": personVal,
			"split_mode":      tip.SplitMode,
			"amount_minor":    tip.AmountMinor,
			"position":        tip.Position,
		})
	}
	var notesVal any
	if dc.Notes != nil {
		notesVal = *dc.Notes
	}
	var diffNoteVal any
	if dc.DifferenceNote != nil {
		diffNoteVal = *dc.DifferenceNote
	}
	var closedAtVal any
	if dc.ClosedAt != nil {
		closedAtVal = dc.ClosedAt.UTC().Format(time.RFC3339Nano)
	}
	var closedByVal any
	if dc.ClosedBySubject != nil {
		closedByVal = *dc.ClosedBySubject
	}
	var reopenedAtVal any
	if dc.ReopenedAt != nil {
		reopenedAtVal = dc.ReopenedAt.UTC().Format(time.RFC3339Nano)
	}
	var reopenedByVal any
	if dc.ReopenedBySubject != nil {
		reopenedByVal = *dc.ReopenedBySubject
	}
	var reopenReasonVal any
	if dc.ReopenReason != nil {
		reopenReasonVal = *dc.ReopenReason
	}
	return map[string]any{
		"id":                       dc.ID.String(),
		"site_id":                  dc.SiteID.String(),
		"business_date":            dc.BusinessDate,
		"status":                   dc.Status,
		"notes":                    notesVal,
		"difference_note":          diffNoteVal,
		"total_minor":              dc.TotalMinor,
		"tips_total_minor":         dc.TipsTotalMinor,
		"lines":                    lineSnaps,
		"tips":                     tipSnaps,
		"opening_cash_minor":       int64Any(dc.OpeningCashMinor),
		"counted_cash_minor":       int64Any(dc.CountedCashMinor),
		"expected_cash_minor":      int64Any(dc.ExpectedCashMinor),
		"over_short_minor":         int64Any(dc.OverShortMinor),
		"cash_box_id":              uuidAny(dc.CashBoxID),
		"tip_box_opening_minor":    int64Any(dc.TipBoxOpeningMinor),
		"tip_box_counted_minor":    int64Any(dc.TipBoxCountedMinor),
		"tip_box_expected_minor":   int64Any(dc.TipBoxExpectedMinor),
		"tip_box_over_short_minor": int64Any(dc.TipBoxOverShortMinor),
		"tip_box_id":               uuidAny(dc.TipBoxID),
		"discrepancy_id":           uuidAny(dc.DiscrepancyID),
		"tip_box_discrepancy_id":   uuidAny(dc.TipBoxDiscrepancyID),
		"closed_at":                closedAtVal,
		"closed_by_subject":        closedByVal,
		"reopened_at":              reopenedAtVal,
		"reopened_by_subject":      reopenedByVal,
		"reopen_reason":            reopenReasonVal,
	}
}

func toNullInt64(v *int64) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *v, Valid: true}
}

func fromNullInt64(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	x := v.Int64
	return &x
}

func fromNullUUID(v uuid.NullUUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	id := v.UUID
	return &id
}

func int64Any(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

func uuidAny(v *uuid.UUID) any {
	if v == nil {
		return nil
	}
	return v.String()
}

func derefStr(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func uuidCSV(ids []uuid.UUID) string {
	if len(ids) == 0 {
		return ""
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = id.String()
	}
	return strings.Join(parts, ",")
}

func likeEscaped(value string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(value)
}

func normalizeNoteField(note *string, field string) (*string, error) {
	if note == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*note)
	if trimmed == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(trimmed) > maxDayCloseNoteLen {
		return nil, invalidError(apierr.InvalidRequest, field+" must be 2000 characters or fewer")
	}
	return &trimmed, nil
}

// SummaryUnclosedPrevious counts open day closes whose business_date is
// strictly before each site's current business date.
func (s *PostgresStore) SummaryUnclosedPrevious(ctx context.Context, siteDates map[uuid.UUID]businessday.Date) (map[uuid.UUID]int, error) {
	counts := make(map[uuid.UUID]int, len(siteDates))
	if len(siteDates) == 0 {
		return counts, nil
	}
	ids := make([]uuid.UUID, 0, len(siteDates))
	var maxDate businessday.Date
	for siteID, d := range siteDates {
		if siteID == uuid.Nil || d.IsZero() {
			continue
		}
		ids = append(ids, siteID)
		if maxDate.IsZero() || d.String() > maxDate.String() {
			maxDate = d
		}
	}
	if len(ids) == 0 {
		return counts, nil
	}

	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	beforeDate := time.Date(maxDate.Year, maxDate.Month, maxDate.Day, 0, 0, 0, 0, time.UTC)
	rows, err := s.queries.WithTx(tx).ListOpenDayClosesBeforeDateBySites(ctx, sqlcgen.ListOpenDayClosesBeforeDateBySitesParams{
		OrgID:      orgID(ctx),
		SiteIdsCsv: uuidCSV(ids),
		BeforeDate: beforeDate,
	})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		siteCurrent, ok := siteDates[r.SiteID]
		if !ok {
			continue
		}
		rowDate := r.BusinessDate.Format("2006-01-02")
		if rowDate < siteCurrent.String() {
			counts[r.SiteID]++
		}
	}
	return counts, nil
}
