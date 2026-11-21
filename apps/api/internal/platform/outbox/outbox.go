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
// the consumer's idempotency key.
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
}

// RunOnce publishes up to BatchSize pending rows in id order. A transient publish
// failure stops the batch, records attempts and last_error, and commits the rows
// that did publish, so a retry never duplicates them; it returns an error so Run
// backs off. A row that can never publish is parked instead: an envelope that
// fails UnmarshalEnvelope is parked at once, and a row whose next failure reaches
// MaxAttempts is parked and the batch continues. Parked rows get failed_at set and
// are never selected again.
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

	rows, err := tx.QueryContext(ctx,
		`SELECT id, subject, envelope::text, attempts FROM `+Table+
			` WHERE published_at IS NULL AND failed_at IS NULL ORDER BY id FOR UPDATE SKIP LOCKED LIMIT $1`,
		limit,
	)
	if err != nil {
		return 0, fmt.Errorf("outbox: select pending: %w", err)
	}
	type pendingRow struct {
		id       int64
		subject  string
		envelope string
		attempts int64
	}
	var pending []pendingRow
	for rows.Next() {
		var p pendingRow
		if err := rows.Scan(&p.id, &p.subject, &p.envelope, &p.attempts); err != nil {
			_ = rows.Close()
			return 0, fmt.Errorf("outbox: scan pending: %w", err)
		}
		pending = append(pending, p)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, fmt.Errorf("outbox: read pending: %w", err)
	}
	_ = rows.Close()

	type parkedRow struct {
		id       int64
		subject  string
		attempts int64
		reason   error
	}
	published := make([]int64, 0, len(pending))
	var parked []parkedRow
	var (
		failedID   int64
		publishErr error
	)
	for _, p := range pending {
		env, err := messagebus.UnmarshalEnvelope([]byte(p.envelope))
		if err != nil {
			// Permanent: retrying the same bytes cannot help.
			parked = append(parked, parkedRow{id: p.id, subject: p.subject, attempts: p.attempts, reason: err})
			continue
		}
		if err := r.Bus.Publish(ctx, p.subject, env); err != nil {
			if p.attempts+1 >= maxAttempts {
				parked = append(parked, parkedRow{id: p.id, subject: p.subject, attempts: p.attempts, reason: err})
				continue
			}
			// Transient: keep order and stop the batch so the retry starts here.
			failedID = p.id
			publishErr = err
			break
		}
		published = append(published, p.id)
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
	if publishErr != nil {
		if _, err := tx.ExecContext(ctx,
			`UPDATE `+Table+` SET attempts = attempts + 1, last_error = $2 WHERE id = $1`,
			failedID, publishErr.Error(),
		); err != nil {
			return 0, fmt.Errorf("outbox: record failure for event %d: %w", failedID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("outbox: commit: %w", err)
	}
	logger := r.logger()
	for _, p := range parked {
		logger.Error("outbox event parked; it will not be retried",
			"event_id", p.id, "subject", p.subject, "attempts", p.attempts+1)
	}
	if publishErr != nil {
		return len(published), fmt.Errorf("outbox: publish event %d: %w", failedID, publishErr)
	}
	return len(published), nil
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
// sleeps Interval after an empty or failed poll and immediately continues when
// it published something.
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
