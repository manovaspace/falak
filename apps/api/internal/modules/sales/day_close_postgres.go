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

	total, err := s.queries.CountDayCloses(ctx, sqlcgen.CountDayClosesParams{
		OrgID:           org,
		SiteID:          siteParam,
		FromDate:        fromParam,
		ToDate:          toParam,
		Status:          statusParam,
		RestrictSites:   filter.SiteScope.Restrict,
		AllowedSitesCsv: allowedCSV,
	})
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []DayClose{}, 0, nil
	}

	offset := (filter.Page - 1) * filter.PageSize
	rows, err := s.queries.ListDayCloses(ctx, sqlcgen.ListDayClosesParams{
		OrgID:           org,
		Limit:           int32(filter.PageSize),
		Offset:          int32(offset),
		SiteID:          siteParam,
		FromDate:        fromParam,
		ToDate:          toParam,
		Status:          statusParam,
		RestrictSites:   filter.SiteScope.Restrict,
		AllowedSitesCsv: allowedCSV,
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

	items := make([]DayClose, 0, len(rows))
	for _, r := range rows {
		dc := mapDayCloseRow(r, linesByDC[r.ID])
		items = append(items, dc)
	}
	return items, int(total), nil
}

// GetDayClose returns one day close with its breakdown lines.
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
	return mapDayCloseRow(row, lines), nil
}

// CreateDayClose creates a new open day close and records revision 1.
func (s *PostgresStore) CreateDayClose(ctx context.Context, input CreateDayCloseInput) (DayClose, error) {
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
		ID:               dcID,
		OrgID:            org,
		SiteID:           input.SiteID,
		BusinessDate:     bDate,
		Notes:            notesParam,
		CreatedBySubject: input.ActorSubject,
	}); err != nil {
		if isUniqueViolation(err) {
			return DayClose{}, conflictError(apierr.SalesDayCloseAlreadyExists, "day close already exists for this site and business date")
		}
		return DayClose{}, err
	}

	if err := insertDayCloseLinesTx(ctx, qtx, org, dcID, input.Lines); err != nil {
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

// UpdateDayClose updates notes/lines on an open day close and appends a revision.
func (s *PostgresStore) UpdateDayClose(ctx context.Context, id uuid.UUID, input UpdateDayCloseInput) (DayClose, error) {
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

	if input.SetNotes {
		var notesParam sql.NullString
		if input.Notes != nil {
			notesParam = sql.NullString{String: *input.Notes, Valid: true}
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE sales.day_closes
			SET notes = $3, updated_at = now()
			WHERE org_id = $1 AND id = $2`,
			org, id, notesParam,
		); err != nil {
			return DayClose{}, err
		}
	}
	if input.SetLines {
		if err := qtx.DeleteDayCloseLines(ctx, sqlcgen.DeleteDayCloseLinesParams{
			OrgID:      org,
			DayCloseID: id,
		}); err != nil {
			return DayClose{}, err
		}
		if err := insertDayCloseLinesTx(ctx, qtx, org, id, input.Lines); err != nil {
			return DayClose{}, err
		}
		if !input.SetNotes {
			if _, err := tx.ExecContext(ctx, `UPDATE sales.day_closes SET updated_at = now() WHERE org_id = $1 AND id = $2`, org, id); err != nil {
				return DayClose{}, err
			}
		}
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

// CloseDayClose validates mappings, transitions the day close to closed,
// records a revision, and posts per-account Finance entries atomically.
func (s *PostgresStore) CloseDayClose(ctx context.Context, id uuid.UUID, input CloseDayCloseInput) (DayClose, error) {
	if input.Poster == nil {
		return DayClose{}, errors.New("finance poster is required")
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

	mappingRows, err := qtx.ListPaymentMethodAccounts(ctx, sqlcgen.ListPaymentMethodAccountsParams{
		OrgID:  org,
		SiteID: before.SiteID,
	})
	if err != nil {
		return DayClose{}, err
	}
	mappings := make([]PaymentMethodAccount, 0, len(mappingRows))
	for _, r := range mappingRows {
		mappings = append(mappings, mapPaymentMethodAccountRow(r))
	}

	totals, err := AggregateDayCloseByAccount(before.Lines, mappings, input.ChannelNames)
	if err != nil {
		return DayClose{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE sales.day_closes
		SET status = 'closed',
		    closed_at = now(),
		    closed_by_subject = $3,
		    updated_at = now()
		WHERE org_id = $1 AND id = $2`,
		org, id, input.ActorSubject,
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
	if _, err := input.Poster.PostDayCloseEntries(database.WithTx(ctx, tx), PostDayCloseInput{
		DayCloseID:    id,
		SiteID:        after.SiteID,
		BusinessDate:  parsedDate,
		Version:       res.Version,
		OccurredAt:    input.OccurredAt,
		ActorSubject:  input.ActorSubject,
		AccountTotals: totals,
	}); err != nil {
		return DayClose{}, err
	}

	if err := tx.Commit(); err != nil {
		return DayClose{}, err
	}
	return after, nil
}

// ReopenDayClose transitions a closed day close back to open, records a
// revision with reason, and reverses the posted Finance entries atomically.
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

	if err := input.Poster.ReverseDayCloseEntries(database.WithTx(ctx, tx), ReverseDayCloseInput{
		DayCloseID:    id,
		ClosedVersion: closedVersion,
		ReopenVersion: res.Version,
		ActorSubject:  input.ActorSubject,
		Reason:        reason,
	}); err != nil {
		return DayClose{}, err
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
	return mapDayCloseRow(row, lines), nil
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

func mapDayCloseRow(r sqlcgen.SalesDayClose, lines []DayCloseLine) DayClose {
	if lines == nil {
		lines = []DayCloseLine{}
	}
	var total int64
	for _, l := range lines {
		total += l.AmountMinor
	}
	dc := DayClose{
		ID:               r.ID,
		SiteID:           r.SiteID,
		BusinessDate:     r.BusinessDate.Format("2006-01-02"),
		Status:           r.Status,
		Version:          int(r.Version),
		TotalMinor:       total,
		Lines:            lines,
		CreatedBySubject: r.CreatedBySubject,
		CreatedAt:        r.CreatedAt.UTC(),
		UpdatedAt:        r.UpdatedAt.UTC(),
	}
	if r.Notes.Valid {
		v := r.Notes.String
		dc.Notes = &v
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
	var notesVal any
	if dc.Notes != nil {
		notesVal = *dc.Notes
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
		"id":                  dc.ID.String(),
		"site_id":             dc.SiteID.String(),
		"business_date":       dc.BusinessDate,
		"status":              dc.Status,
		"notes":               notesVal,
		"total_minor":         dc.TotalMinor,
		"lines":               lineSnaps,
		"closed_at":           closedAtVal,
		"closed_by_subject":   closedByVal,
		"reopened_at":         reopenedAtVal,
		"reopened_by_subject": reopenedByVal,
		"reopen_reason":       reopenReasonVal,
	}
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
