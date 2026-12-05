package imports

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PostgresStore persists import batches and staged lines in schema imports.
type PostgresStore struct {
	db *sql.DB
}

var _ Store = (*PostgresStore)(nil)

// NewPostgresStore builds an imports store over an already-open database.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func orgID(ctx context.Context) uuid.UUID { return tenancy.MustOrg(ctx) }

// CreateBatch stores the batch and its lines in one transaction.
func (s *PostgresStore) CreateBatch(ctx context.Context, in CreateInput) (CreateResult, error) {
	org := orgID(ctx)
	start, err := time.Parse(time.DateOnly, in.PeriodStart)
	if err != nil {
		return CreateResult{}, err
	}
	end, err := time.Parse(time.DateOnly, in.PeriodEnd)
	if err != nil {
		return CreateResult{}, err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return CreateResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)

	batchID := uuid.New()
	row, err := q.InsertImportBatch(ctx, sqlcgen.InsertImportBatchParams{
		ID:             batchID,
		OrgID:          org,
		ScopeKind:      string(in.ScopeKind),
		SiteID:         nullUUID(in.SiteID),
		AccountID:      nullUUID(in.AccountID),
		SourceKey:      in.SourceKey,
		PeriodStart:    start,
		PeriodEnd:      end,
		IdempotencyKey: in.IdempotencyKey,
		CreatedBy:      in.CreatedBy,
	})
	if errors.Is(err, sql.ErrNoRows) {
		// The idempotency key already names a batch. Nothing is written.
		existing, err := q.GetImportBatchByKey(ctx, sqlcgen.GetImportBatchByKeyParams{OrgID: org, IdempotencyKey: in.IdempotencyKey})
		if err != nil {
			return CreateResult{}, mapNotFound(err)
		}
		if err := tx.Commit(); err != nil {
			return CreateResult{}, err
		}
		batch := mapBatch(existing.ID, existing.ScopeKind, existing.SiteID, existing.AccountID, existing.SourceKey,
			existing.PeriodStart, existing.PeriodEnd, existing.IdempotencyKey, existing.Status, existing.CreatedBy,
			existing.CreatedAt, existing.UpdatedAt, existing.LineCount)
		return CreateResult{Batch: batch, Replayed: true}, nil
	}
	if err != nil {
		return CreateResult{}, err
	}

	result := CreateResult{AlreadySeen: []string{}}
	for i, line := range in.Lines {
		_, err := q.InsertStagedLine(ctx, sqlcgen.InsertStagedLineParams{
			ID:             uuid.New(),
			OrgID:          org,
			BatchID:        batchID,
			SourceKey:      in.SourceKey,
			ExternalID:     line.ExternalID,
			LineNo:         int32(i + 1),
			RawValues:      jsonOrObject(line.RawValues),
			MappingResult:  jsonOrNull(line.MappingResult),
			SuggestedMatch: jsonOrNull(line.SuggestedMatch),
		})
		if errors.Is(err, sql.ErrNoRows) {
			result.AlreadySeen = append(result.AlreadySeen, line.ExternalID)
			continue
		}
		if err != nil {
			return CreateResult{}, err
		}
		result.Created++
	}
	if err := tx.Commit(); err != nil {
		return CreateResult{}, err
	}
	result.Batch = mapBatch(row.ID, row.ScopeKind, row.SiteID, row.AccountID, row.SourceKey,
		row.PeriodStart, row.PeriodEnd, row.IdempotencyKey, row.Status, row.CreatedBy,
		row.CreatedAt, row.UpdatedAt, int64(result.Created))
	return result, nil
}

// ListBatches returns one page of batches with the total count.
func (s *PostgresStore) ListBatches(ctx context.Context, filter ListFilter) ([]Batch, int, error) {
	org := orgID(ctx)
	csv := siteIDsCSV(filter.Scope.SiteIDs)
	q := sqlcgen.New(s.db)
	total, err := q.CountImportBatches(ctx, sqlcgen.CountImportBatchesParams{
		OrgID:         org,
		RestrictSites: filter.Scope.Restrict,
		SiteIdsCsv:    csv,
		SiteID:        nullUUID(filter.SiteID),
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.ListImportBatches(ctx, sqlcgen.ListImportBatchesParams{
		OrgID:         org,
		RestrictSites: filter.Scope.Restrict,
		SiteIdsCsv:    csv,
		SiteID:        nullUUID(filter.SiteID),
		PageOffset:    int32((filter.Page - 1) * filter.PageSize),
		PageLimit:     int32(filter.PageSize),
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]Batch, 0, len(rows))
	for _, r := range rows {
		items = append(items, mapBatch(r.ID, r.ScopeKind, r.SiteID, r.AccountID, r.SourceKey,
			r.PeriodStart, r.PeriodEnd, r.IdempotencyKey, r.Status, r.CreatedBy, r.CreatedAt, r.UpdatedAt, r.LineCount))
	}
	return items, int(total), nil
}

// BatchHeader returns one batch without its lines.
func (s *PostgresStore) BatchHeader(ctx context.Context, id uuid.UUID) (Batch, error) {
	r, err := sqlcgen.New(s.db).GetImportBatch(ctx, sqlcgen.GetImportBatchParams{OrgID: orgID(ctx), ID: id})
	if err != nil {
		return Batch{}, mapNotFound(err)
	}
	return mapBatch(r.ID, r.ScopeKind, r.SiteID, r.AccountID, r.SourceKey,
		r.PeriodStart, r.PeriodEnd, r.IdempotencyKey, r.Status, r.CreatedBy, r.CreatedAt, r.UpdatedAt, r.LineCount), nil
}

// GetBatch returns one batch with its staged lines in line order.
func (s *PostgresStore) GetBatch(ctx context.Context, id uuid.UUID) (Batch, error) {
	org := orgID(ctx)
	batch, err := s.BatchHeader(ctx, id)
	if err != nil {
		return Batch{}, err
	}
	q := sqlcgen.New(s.db)
	lines, err := q.ListStagedLines(ctx, sqlcgen.ListStagedLinesParams{OrgID: org, BatchID: id})
	if err != nil {
		return Batch{}, err
	}
	batch.Lines = make([]Line, 0, len(lines))
	for _, l := range lines {
		batch.Lines = append(batch.Lines, mapLine(l))
	}
	return batch, nil
}

// ReviewLine locks the line, checks its transition and writes the new state.
// The batch status is refreshed in the same transaction.
func (s *PostgresStore) ReviewLine(ctx context.Context, batchID, lineID uuid.UUID, in ReviewInput) (Line, error) {
	org := orgID(ctx)
	if in.Action == ActionMatch && in.MatchedRecordID == nil {
		return Line{}, ErrInvalidAction
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Line{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)

	current, err := q.GetStagedLineForUpdate(ctx, sqlcgen.GetStagedLineForUpdateParams{OrgID: org, BatchID: batchID, ID: lineID})
	if err != nil {
		return Line{}, mapNotFound(err)
	}
	next, err := Transition(ReviewState(current.ReviewState), in.Action)
	if err != nil {
		return Line{}, err
	}
	var matched uuid.NullUUID
	if in.Action == ActionMatch {
		matched = uuid.NullUUID{UUID: *in.MatchedRecordID, Valid: true}
	}
	updated, err := q.UpdateStagedLineReview(ctx, sqlcgen.UpdateStagedLineReviewParams{
		ReviewState:     string(next),
		MatchedRecordID: matched,
		ReviewedBy:      sql.NullString{String: in.ReviewedBy, Valid: true},
		OrgID:           org,
		ID:              lineID,
	})
	if err != nil {
		return Line{}, err
	}
	if err := q.RefreshImportBatchStatus(ctx, sqlcgen.RefreshImportBatchStatusParams{OrgID: org, BatchID: batchID}); err != nil {
		return Line{}, err
	}
	if err := tx.Commit(); err != nil {
		return Line{}, err
	}
	return mapLine(updated), nil
}

func mapNotFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func nullUUID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}

func optUUID(v uuid.NullUUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	id := v.UUID
	return &id
}

// siteIDsCSV renders site ids for the restricted-list query. An empty list
// matches no batch because the SQL treats an empty string as NULL.
func siteIDsCSV(ids []uuid.UUID) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, id.String())
	}
	return strings.Join(parts, ",")
}

// jsonOrObject stores the raw values; an absent value is an empty object.
func jsonOrObject(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`{}`)
	}
	return raw
}

// jsonOrNull stores an absent mapping or suggestion as the JSON null value.
func jsonOrNull(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`null`)
	}
	return raw
}

func mapBatch(id uuid.UUID, scopeKind string, siteID, accountID uuid.NullUUID, sourceKey string,
	periodStart, periodEnd time.Time, idempotencyKey, status, createdBy string,
	createdAt, updatedAt time.Time, lineCount int64) Batch {
	return Batch{
		ID:             id,
		ScopeKind:      ScopeKind(scopeKind),
		SiteID:         optUUID(siteID),
		AccountID:      optUUID(accountID),
		SourceKey:      sourceKey,
		PeriodStart:    periodStart.Format(time.DateOnly),
		PeriodEnd:      periodEnd.Format(time.DateOnly),
		IdempotencyKey: idempotencyKey,
		Status:         BatchStatus(status),
		LineCount:      int(lineCount),
		CreatedBy:      createdBy,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	}
}

func mapLine(l sqlcgen.ImportsStagedLine) Line {
	line := Line{
		ID:              l.ID,
		BatchID:         l.BatchID,
		SourceKey:       l.SourceKey,
		ExternalID:      l.ExternalID,
		LineNo:          int(l.LineNo),
		RawValues:       l.RawValues,
		MappingResult:   l.MappingResult,
		SuggestedMatch:  l.SuggestedMatch,
		ReviewState:     ReviewState(l.ReviewState),
		MatchedRecordID: optUUID(l.MatchedRecordID),
		CreatedAt:       l.CreatedAt,
	}
	if l.ReviewedBy.Valid {
		by := l.ReviewedBy.String
		line.ReviewedBy = &by
	}
	if l.ReviewedAt.Valid {
		at := l.ReviewedAt.Time
		line.ReviewedAt = &at
	}
	return line
}
