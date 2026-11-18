// Package outbox is the expenses producer's transactional outbox.
//
// A payment writes its event in the same transaction as the ledger row, and a
// Relay publishes committed rows to the message bus. The schema mirrors
// orbit-message-bus/outbox so this package can be replaced by the shared one if
// the service ever moves to a pgx.Tx-shaped transaction helper.
package outbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	messagebus "github.com/manovaspace/orbit-message-bus"
)

const (
	// Table is the outbox table created by migration 00032.
	Table = "outbox_events"

	defaultBatchSize    = 50
	defaultBatchTimeout = 10 * time.Second
	defaultInterval     = 500 * time.Millisecond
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
}

// RunOnce publishes up to BatchSize pending rows in id order. A publish failure
// stops the batch, records attempts and last_error, and commits the rows that
// did publish, so a retry never duplicates them.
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

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("outbox: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx,
		`SELECT id, subject, envelope::text FROM `+Table+
			` WHERE published_at IS NULL ORDER BY id FOR UPDATE SKIP LOCKED LIMIT $1`,
		limit,
	)
	if err != nil {
		return 0, fmt.Errorf("outbox: select pending: %w", err)
	}
	type pendingRow struct {
		id       int64
		subject  string
		envelope string
	}
	var pending []pendingRow
	for rows.Next() {
		var p pendingRow
		if err := rows.Scan(&p.id, &p.subject, &p.envelope); err != nil {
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

	published := make([]int64, 0, len(pending))
	var (
		failedID   int64
		publishErr error
	)
	for _, p := range pending {
		env, err := messagebus.UnmarshalEnvelope([]byte(p.envelope))
		if err == nil {
			err = r.Bus.Publish(ctx, p.subject, env)
		}
		if err != nil {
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
	if publishErr != nil {
		return len(published), fmt.Errorf("outbox: publish event %d: %w", failedID, publishErr)
	}
	return len(published), nil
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
