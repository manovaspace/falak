// Package outbox is the expenses producer's transactional outbox.
//
// A payment writes its event in the same transaction as the ledger row, and a
// Relay publishes committed rows to the message bus. The schema mirrors
// orbit-kit/messagebus/outbox so this package can be replaced by the shared one if
// the service ever moves to a pgx.Tx-shaped transaction helper.
package outbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

const (
	// Table is the outbox table created by migration 00032.
	Table = "outbox_events"

	defaultBatchSize    = 50
	defaultBatchTimeout = 10 * time.Second
	defaultInterval     = 500 * time.Millisecond
	defaultMaxAttempts  = 20
)

// Insert writes one event inside the caller's transaction. The subject and the
// envelope are validated first, so a malformed event fails the transaction
// instead of committing a payment nobody can consume.
func Insert(ctx context.Context, tx *sql.Tx, subject string, env messagebus.Envelope) error {
	if err := messagebus.ValidateSubject(subject); err != nil {
		return fmt.Errorf("%w: %v", messagebus.ErrInvalidSubject, err)
	}
	if err := env.Validate(); err != nil {
		return err
	}
	data, err := env.Marshal()
	if err != nil {
		return err
	}
	// jsonb from database/sql: pass text, not []byte, or pgx encodes bytea.
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO `+Table+` (subject, envelope) VALUES ($1, $2)`,
		subject, string(data),
	); err != nil {
		return fmt.Errorf("outbox: insert: %w", err)
	}
	return nil
}

// Relay publishes committed rows. Several relays may run at once: each
// transaction locks its rows with FOR UPDATE SKIP LOCKED, so a pending row is
// handled by one relay at a time. Delivery is at-least-once; the envelope id is
// the consumer's idempotency key. A single Relay value must not run RunOnce
// concurrently with itself; Run and Drain never overlap.
type Relay struct {
	DB        *sql.DB
	Bus       messagebus.Bus
	Logger    *slog.Logger
	BatchSize int
	Interval  time.Duration
	// BatchTimeout bounds one batch. Run sets it at the default of 10s when it
	// is zero.
	BatchTimeout time.Duration
	// MaxAttempts is how many publish failures a row may take before it is parked
	// (failed_at set) so the rows behind it can flow. Zero means 20.
	MaxAttempts int
	// EnsureStream declares the message stream of a domain before its first
	// publish from this relay. The bus creates a stream only when something
	// subscribes, so a domain with no consumer would refuse every publish. A
	// failure is logged and the publish is still attempted, because another
	// stream may already cover the subject. Nil means no declaration.
	EnsureStream func(ctx context.Context, domain string) error

	// ensured records domains whose stream EnsureStream declared successfully.
	ensured map[string]bool
}

// pendingRow is one unpublished row read in a batch.
type pendingRow struct {
	id       int64
	subject  string
	envelope string
	attempts int64
}

// domainOf returns the first subject segment, the stream name the bus uses. It
// matches split_part(subject, '.', 1) in the pending query.
func domainOf(subject string) string {
	if i := strings.IndexByte(subject, '.'); i >= 0 {
		return subject[:i]
	}
	return subject
}

// RunOnce publishes up to BatchSize pending rows and returns how many it
// published. Order is kept within a domain: when a publish fails, the row
// records one attempt and its domain is held for the rest of the pass, so the
// later rows of that domain wait for it. Other domains keep publishing in the
// same pass. A row that can never publish is parked instead: an envelope that
// fails UnmarshalEnvelope is parked at once, and a row whose next failure reaches
// MaxAttempts is parked, which releases its domain. Parked rows get failed_at
// set and are never selected again; see docs/migrations.md for requeueing them.
// A transient failure returns an error after the rows that did publish are
// committed, so Run backs off before it retries.
func (r *Relay) RunOnce(ctx context.Context) (int, error) {
	if r.DB == nil {
		return 0, errors.New("outbox: relay needs a database")
	}
	if r.Bus == nil {
		return 0, errors.New("outbox: relay needs a bus")
	}
	limit := r.BatchSize
	if limit <= 0 {
		limit = defaultBatchSize
	}
	maxAttempts := int64(r.MaxAttempts)
	if maxAttempts <= 0 {
		maxAttempts = defaultMaxAttempts
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("outbox: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	type parkedRow struct {
		id       int64
		subject  string
		attempts int64
		reason   error
	}
	type failedRow struct {
		id  int64
		err error
	}
	var (
		published   []int64
		parked      []parkedRow
		failures    []failedRow
		blocked     = map[string]bool{}
		held        []string
		cursor      int64
		processed   int
		firstErr    error
		firstFailed int64
	)
	for processed < limit {
		// Each page skips the domains already held, so a long run of failing rows
		// cannot fill the batch and starve the other domains.
		page, err := selectPending(ctx, tx, cursor, held, int64(limit-processed))
		if err != nil {
			return 0, err
		}
		if len(page) == 0 {
			break
		}
		for _, p := range page {
			cursor = p.id
			domain := domainOf(p.subject)
			if blocked[domain] {
				continue
			}
			env, err := messagebus.UnmarshalEnvelope([]byte(p.envelope))
			if err != nil {
				// Permanent: retrying the same bytes cannot help.
				parked = append(parked, parkedRow{id: p.id, subject: p.subject, attempts: p.attempts, reason: err})
				processed++
				continue
			}
			r.ensureStream(ctx, domain)
			if err := r.Bus.Publish(ctx, p.subject, env); err != nil {
				if p.attempts+1 >= maxAttempts {
					parked = append(parked, parkedRow{id: p.id, subject: p.subject, attempts: p.attempts, reason: err})
					processed++
					continue
				}
				// Transient: hold this domain so its later rows wait for this one.
				blocked[domain] = true
				held = append(held, domain)
				failures = append(failures, failedRow{id: p.id, err: err})
				if firstErr == nil {
					firstErr = err
					firstFailed = p.id
				}
				continue
			}
			published = append(published, p.id)
			processed++
		}
	}

	if len(published) > 0 {
		if _, err := tx.ExecContext(ctx,
			`UPDATE `+Table+` SET published_at = now() WHERE id = ANY($1)`, published,
		); err != nil {
			return 0, fmt.Errorf("outbox: mark published: %w", err)
		}
	}
	for _, p := range parked {
		if _, err := tx.ExecContext(ctx,
			`UPDATE `+Table+` SET failed_at = now(), attempts = attempts + 1, last_error = $2 WHERE id = $1`,
			p.id, p.reason.Error(),
		); err != nil {
			return 0, fmt.Errorf("outbox: park event %d: %w", p.id, err)
		}
	}
	for _, f := range failures {
		if _, err := tx.ExecContext(ctx,
			`UPDATE `+Table+` SET attempts = attempts + 1, last_error = $2 WHERE id = $1`,
			f.id, f.err.Error(),
		); err != nil {
			return 0, fmt.Errorf("outbox: record failure for event %d: %w", f.id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("outbox: commit: %w", err)
	}
	logger := r.logger()
	for _, p := range parked {
		logger.Error("outbox event parked; it stays parked until requeued",
			"event_id", p.id, "subject", p.subject, "attempts", p.attempts+1)
	}
	if firstErr != nil {
		return len(published), fmt.Errorf("outbox: publish event %d: %w", firstFailed, firstErr)
	}
	return len(published), nil
}

// selectPending reads up to limit pending rows after id after, skipping the held
// domains, in id order, locking them for the transaction.
func selectPending(ctx context.Context, tx *sql.Tx, after int64, held []string, limit int64) ([]pendingRow, error) {
	query := `SELECT id, subject, envelope::text, attempts FROM ` + Table +
		` WHERE published_at IS NULL AND failed_at IS NULL AND id > $1`
	args := []any{after}
	for _, domain := range held {
		args = append(args, domain)
		query += fmt.Sprintf(` AND split_part(subject, '.', 1) <> $%d`, len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(` ORDER BY id FOR UPDATE SKIP LOCKED LIMIT $%d`, len(args))

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("outbox: select pending: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var page []pendingRow
	for rows.Next() {
		var p pendingRow
		if err := rows.Scan(&p.id, &p.subject, &p.envelope, &p.attempts); err != nil {
			return nil, fmt.Errorf("outbox: scan pending: %w", err)
		}
		page = append(page, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("outbox: read pending: %w", err)
	}
	return page, nil
}

// ensureStream declares the stream of a domain once per relay. A failure is
// logged and retried on the next publish to that domain.
func (r *Relay) ensureStream(ctx context.Context, domain string) {
	if r.EnsureStream == nil || r.ensured[domain] {
		return
	}
	if err := r.EnsureStream(ctx, domain); err != nil {
		r.logger().Warn("outbox could not declare stream; publishing anyway",
			"domain", domain, "error", err.Error())
		return
	}
	if r.ensured == nil {
		r.ensured = map[string]bool{}
	}
	r.ensured[domain] = true
}

// logger returns the relay's logger, or the default one when none is set.
func (r *Relay) logger() *slog.Logger {
	if r.Logger != nil {
		return r.Logger
	}
	return slog.Default()
}

// Run calls RunOnce until the context is done. A stop signal is checked only
// between batches: each batch runs on a context that ignores the stop signal
// and is bounded by BatchTimeout, so a batch in flight always finishes. It
// sleeps Interval after any failed poll, even one that published rows, so a
// failing domain is not retried in a tight loop. It continues at once only after
// a clean poll that published something.
func (r *Relay) Run(ctx context.Context) {
	logger := r.Logger
	if logger == nil {
		logger = slog.Default()
	}
	interval := r.Interval
	if interval <= 0 {
		interval = defaultInterval
	}
	timeout := r.BatchTimeout
	if timeout <= 0 {
		timeout = defaultBatchTimeout
	}
	for {
		if ctx.Err() != nil {
			return
		}
		batchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		n, err := r.RunOnce(batchCtx)
		cancel()
		// The batch context never sees the stop signal, so every error here is
		// real, a BatchTimeout expiry included.
		if err != nil {
			logger.Warn("outbox relay failed", "error", err.Error())
		}
		if n > 0 {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

// Drain calls RunOnce until a call publishes no rows, a call fails, or ctx is
// done, and returns the total published. It is called once at shutdown after the
// HTTP server has stopped, so events committed by the last requests are
// published before exit.
func (r *Relay) Drain(ctx context.Context) (int, error) {
	total := 0
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		n, err := r.RunOnce(ctx)
		total += n
		if err != nil {
			return total, err
		}
		if n == 0 {
			return total, nil
		}
	}
}
