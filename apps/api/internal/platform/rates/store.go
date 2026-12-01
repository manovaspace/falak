package rates

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// PostgresStore persists and reads global platform reference units and rate quotes.
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore returns a store backed by the shared PostgreSQL pool.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

// InsertQuotes inserts feed quotes idempotently (ON CONFLICT DO NOTHING) and
// returns the number of newly inserted rows.
func (s *PostgresStore) InsertQuotes(ctx context.Context, quotes []Quote) (int, error) {
	if len(quotes) == 0 {
		return 0, nil
	}
	inserted := 0
	for _, q := range quotes {
		res, err := s.db.ExecContext(ctx, `
			INSERT INTO rates.rate_quotes (
				id, unit_code, rate_in_irr, quoted_at, source, source_version, source_key, is_manual
			) VALUES ($1, $2, $3, $4, $5, $6, $7, false)
			ON CONFLICT (unit_code, source, quoted_at) DO NOTHING`,
			uuid.New(), q.UnitCode, q.RateInIRR, q.QuotedAt.UTC(), q.Source, q.SourceVersion, q.SourceKey,
		)
		if err != nil {
			return inserted, err
		}
		affected, err := res.RowsAffected()
		if err == nil {
			inserted += int(affected)
		}
	}
	return inserted, nil
}

// InsertManualQuote validates and appends one staff-recorded manual quote.
func (s *PostgresStore) InsertManualQuote(ctx context.Context, in ManualQuoteInput) (RateQuote, error) {
	unitCode := strings.TrimSpace(in.UnitCode)
	var exists bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM rates.reference_units WHERE code=$1)`, unitCode).Scan(&exists); err != nil {
		return RateQuote{}, err
	}
	if !exists {
		return RateQuote{}, ErrUnknownUnit
	}
	rate, err := ParsePositiveDecimal(in.RateInIRR, 20, 4)
	if err != nil {
		return RateQuote{}, ErrInvalidQuoteRate
	}
	actor := strings.TrimSpace(in.Actor)
	if actor == "" {
		return RateQuote{}, ErrInvalidQuoteActor
	}
	reason := strings.TrimSpace(in.Reason)
	if n := utf8.RuneCountInString(reason); n < 1 || n > 500 {
		return RateQuote{}, ErrInvalidQuoteReason
	}
	quotedAt := in.QuotedAt.UTC()
	if quotedAt.IsZero() {
		quotedAt = time.Now().UTC()
	}

	var (
		out         RateQuote
		rateStr     string
		manualActor sql.NullString
		manualWhy   sql.NullString
	)
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO rates.rate_quotes (
			id, unit_code, rate_in_irr, quoted_at, source, source_version, source_key, is_manual, manual_actor, manual_reason
		) VALUES ($1, $2, $3, $4, 'manual', 'manual-v1', 'manual', true, $5, $6)
		RETURNING id::text, unit_code, rate_in_irr::text, quoted_at, fetched_at, source, source_version, source_key, is_manual, manual_actor, manual_reason`,
		uuid.New(), unitCode, rate, quotedAt, actor, reason,
	).Scan(
		&out.ID, &out.UnitCode, &rateStr, &out.QuotedAt, &out.FetchedAt,
		&out.Source, &out.SourceVersion, &out.SourceKey, &out.IsManual, &manualActor, &manualWhy,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return RateQuote{}, ErrQuoteConflict
		}
		return RateQuote{}, err
	}
	out.RateInIRR = TrimDecimal(rateStr)
	out.QuotedAt = out.QuotedAt.UTC()
	out.FetchedAt = out.FetchedAt.UTC()
	if manualActor.Valid {
		v := manualActor.String
		out.ManualActor = &v
	}
	if manualWhy.Valid {
		v := manualWhy.String
		out.ManualReason = &v
	}
	return out, nil
}

// ListReferenceUnits returns all configured platform reference units.
func (s *PostgresStore) ListReferenceUnits(ctx context.Context) ([]ReferenceUnit, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT code, name, kind, decimals
		FROM rates.reference_units
		ORDER BY CASE code WHEN 'USD' THEN 0 WHEN 'GOLD_18K_GRAM' THEN 1 ELSE 2 END, code ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]ReferenceUnit, 0)
	for rows.Next() {
		var u ReferenceUnit
		if err := rows.Scan(&u.Code, &u.Name, &u.Kind, &u.Decimals); err != nil {
			return nil, err
		}
		items = append(items, u)
	}
	return items, rows.Err()
}

// ListRateQuotes returns platform rate quotes newest first with total count.
func (s *PostgresStore) ListRateQuotes(ctx context.Context, filter RateQuoteFilter) ([]RateQuote, int, error) {
	var clauses []string
	var args []any
	if unit := strings.TrimSpace(filter.UnitCode); unit != "" {
		args = append(args, unit)
		clauses = append(clauses, fmt.Sprintf("unit_code = $%d", len(args)))
	}
	if filter.From != nil {
		args = append(args, filter.From.UTC())
		clauses = append(clauses, fmt.Sprintf("quoted_at >= $%d", len(args)))
	}
	if filter.To != nil {
		args = append(args, filter.To.UTC())
		clauses = append(clauses, fmt.Sprintf("quoted_at < $%d", len(args)))
	}
	where := ""
	if len(clauses) > 0 {
		where = " WHERE " + strings.Join(clauses, " AND ")
	}

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM rates.rate_quotes`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := max(0, filter.Offset)
	queryArgs := append(append([]any{}, args...), limit, offset)
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id::text, unit_code, rate_in_irr::text, quoted_at, fetched_at, source, source_version, source_key, is_manual, manual_actor, manual_reason
		FROM rates.rate_quotes %s
		ORDER BY quoted_at DESC, is_manual DESC, fetched_at DESC, id DESC
		LIMIT $%d OFFSET $%d`, where, len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]RateQuote, 0)
	for rows.Next() {
		q, err := scanRateQuote(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, q)
	}
	return items, total, rows.Err()
}

// ReferenceUnitsTx returns unit metadata for the requested codes inside tx.
func (s *PostgresStore) ReferenceUnitsTx(ctx context.Context, tx sqlcgen.DBTX, codes []string) (map[string]ReferenceUnit, error) {
	out := make(map[string]ReferenceUnit, len(codes))
	if len(codes) == 0 {
		return out, nil
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT code, name, kind, decimals
		FROM rates.reference_units
		WHERE code = ANY($1::text[])`, codes)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var u ReferenceUnit
		if err := rows.Scan(&u.Code, &u.Name, &u.Kind, &u.Decimals); err != nil {
			return nil, err
		}
		out[u.Code] = u
	}
	return out, rows.Err()
}

// LatestQuotesTx returns the latest quote for each unit code with quoted_at <= at.
// Manual quotes win ties on quoted_at.
func (s *PostgresStore) LatestQuotesTx(ctx context.Context, tx sqlcgen.DBTX, codes []string, at time.Time) (map[string]RateQuote, error) {
	out := make(map[string]RateQuote, len(codes))
	if len(codes) == 0 {
		return out, nil
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT ON (unit_code)
			id::text, unit_code, rate_in_irr::text, quoted_at, fetched_at, source, source_version, source_key, is_manual, manual_actor, manual_reason
		FROM rates.rate_quotes
		WHERE unit_code = ANY($1::text[]) AND quoted_at <= $2
		ORDER BY unit_code, quoted_at DESC, is_manual DESC, fetched_at DESC, id DESC`,
		codes, at.UTC(),
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		q, err := scanRateQuote(rows)
		if err != nil {
			return nil, err
		}
		out[q.UnitCode] = q
	}
	return out, rows.Err()
}

// QuoteSources batch-resolves the source ("tgju" | "manual") for quoteIDs.
func (s *PostgresStore) QuoteSources(ctx context.Context, quoteIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string, len(quoteIDs))
	if len(quoteIDs) == 0 {
		return out, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, source
		FROM rates.rate_quotes
		WHERE id = ANY($1::uuid[])`, quoteIDs)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			id  uuid.UUID
			src string
		)
		if err := rows.Scan(&id, &src); err != nil {
			return nil, err
		}
		out[id] = src
	}
	return out, rows.Err()
}

func scanRateQuote(scanner interface{ Scan(...any) error }) (RateQuote, error) {
	var (
		q           RateQuote
		rateStr     string
		manualActor sql.NullString
		manualWhy   sql.NullString
	)
	if err := scanner.Scan(
		&q.ID, &q.UnitCode, &rateStr, &q.QuotedAt, &q.FetchedAt,
		&q.Source, &q.SourceVersion, &q.SourceKey, &q.IsManual, &manualActor, &manualWhy,
	); err != nil {
		return RateQuote{}, err
	}
	q.RateInIRR = TrimDecimal(rateStr)
	q.QuotedAt = q.QuotedAt.UTC()
	q.FetchedAt = q.FetchedAt.UTC()
	if manualActor.Valid {
		v := manualActor.String
		q.ManualActor = &v
	}
	if manualWhy.Valid {
		v := manualWhy.String
		q.ManualReason = &v
	}
	return q, nil
}
