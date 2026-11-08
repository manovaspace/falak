package outbox_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	messagebus "github.com/manovaspace/orbit-message-bus"
)

type fakeBus struct {
	published []string
	fail      error
}

func (f *fakeBus) Publish(_ context.Context, subject string, env messagebus.Envelope) error {
	if f.fail != nil {
		return f.fail
	}
	f.published = append(f.published, subject+"/"+env.ID)
	return nil
}

func (f *fakeBus) Subscribe(context.Context, string, messagebus.Handler) error { return nil }
func (f *fakeBus) Request(context.Context, string, messagebus.Envelope) (*messagebus.Envelope, error) {
	return nil, nil
}
func (f *fakeBus) Close() error { return nil }

func setup(t *testing.T) *sql.DB {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func envelope(t *testing.T, subject string) messagebus.Envelope {
	t.Helper()
	env, err := messagebus.NewEnvelope(subject,
		[]byte(`{"payment_id":"`+uuid.NewString()+`"}`), "falak", "1")
	if err != nil {
		t.Fatalf("envelope: %v", err)
	}
	return env
}

// TestRelayPublishesCommittedRowsOnce proves the relay publishes a committed
// row exactly once and marks it, so a second pass is a no-op.
func TestRelayPublishesCommittedRowsOnce(t *testing.T) {
	db := setup(t)
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := outbox.Insert(ctx, tx, "payments.payment.created", envelope(t, "payments.payment.created")); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	bus := &fakeBus{}
	relay := &outbox.Relay{DB: db, Bus: bus}
	n, err := relay.RunOnce(ctx)
	if err != nil {
		t.Fatalf("relay: %v", err)
	}
	if n != 1 || len(bus.published) != 1 {
		t.Fatalf("published = %d/%d, want 1/1", n, len(bus.published))
	}
	n, err = relay.RunOnce(ctx)
	if err != nil || n != 0 {
		t.Fatalf("second pass = %d, %v; want 0, nil", n, err)
	}

	var publishedAt *time.Time
	if err := db.QueryRow(`SELECT published_at FROM outbox_events`).Scan(&publishedAt); err != nil {
		t.Fatal(err)
	}
	if publishedAt == nil {
		t.Fatal("published_at is null after a successful relay")
	}
}

// TestInsertRollbackLeavesNoEvent proves a rolled-back payment cannot publish:
// the outbox row is written in the same transaction, so it disappears with it.
func TestInsertRollbackLeavesNoEvent(t *testing.T) {
	db := setup(t)
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := outbox.Insert(ctx, tx, "payments.payment.created", envelope(t, "payments.payment.created")); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}

	var count int
	if err := db.QueryRow(`SELECT count(*) FROM outbox_events`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("rows after rollback = %d, want 0", count)
	}
}

// TestRelayRecordsFailureAndRetries proves a publish failure keeps the row
// pending with attempts recorded, and a later pass delivers it.
func TestRelayRecordsFailureAndRetries(t *testing.T) {
	db := setup(t)
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := outbox.Insert(ctx, tx, "payments.payment.refunded", envelope(t, "payments.payment.refunded")); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	bus := &fakeBus{fail: errors.New("bus down")}
	relay := &outbox.Relay{DB: db, Bus: bus}
	if _, err := relay.RunOnce(ctx); err == nil {
		t.Fatal("want a publish error")
	}
	var attempts int
	var publishedAt *time.Time
	if err := db.QueryRow(`SELECT attempts, published_at FROM outbox_events`).Scan(&attempts, &publishedAt); err != nil {
		t.Fatal(err)
	}
	if attempts != 1 || publishedAt != nil {
		t.Fatalf("attempts/published = %d/%v, want 1/nil", attempts, publishedAt)
	}

	bus.fail = nil
	n, err := relay.RunOnce(ctx)
	if err != nil || n != 1 {
		t.Fatalf("retry = %d, %v; want 1, nil", n, err)
	}
}

// blockingBus blocks every Publish until release is closed. entered receives a
// value when a Publish call starts.
type blockingBus struct {
	fakeBus
	entered chan struct{}
	release chan struct{}
}

func (b *blockingBus) Publish(_ context.Context, _ string, _ messagebus.Envelope) error {
	select {
	case b.entered <- struct{}{}:
	default:
	}
	<-b.release
	return nil
}

// TestRelayDrainPublishesEverything proves Drain keeps calling RunOnce past a
// single batch until no pending rows remain.
func TestRelayDrainPublishesEverything(t *testing.T) {
	db := setup(t)
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		if err := outbox.Insert(ctx, tx, "payments.payment.created", envelope(t, "payments.payment.created")); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	bus := &fakeBus{}
	relay := &outbox.Relay{DB: db, Bus: bus, BatchSize: 2}
	n, err := relay.Drain(ctx)
	if err != nil || n != 5 {
		t.Fatalf("Drain = %d, %v; want 5, nil", n, err)
	}

	var pending int
	if err := db.QueryRow(`SELECT count(*) FROM outbox_events WHERE published_at IS NULL`).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if pending != 0 {
		t.Fatalf("pending rows after Drain = %d, want 0", pending)
	}
}

// TestRelayRunFinishesBatchAfterStop proves a stop signal does not cut a batch
// in flight: Run returns only after the blocked publish completes and the rows
// are marked published.
func TestRelayRunFinishesBatchAfterStop(t *testing.T) {
	db := setup(t)
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := outbox.Insert(ctx, tx, "payments.payment.created", envelope(t, "payments.payment.created")); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	bus := &blockingBus{entered: make(chan struct{}, 1), release: make(chan struct{})}
	relay := &outbox.Relay{DB: db, Bus: bus, BatchSize: 10, Interval: 10 * time.Millisecond}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan struct{})
	go func() {
		relay.Run(runCtx)
		close(done)
	}()

	select {
	case <-bus.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("publish was never entered")
	}
	cancel()
	close(bus.release)

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after the stop signal")
	}

	var pending int
	if err := db.QueryRow(`SELECT count(*) FROM outbox_events WHERE published_at IS NULL`).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if pending != 0 {
		t.Fatalf("pending rows after stop = %d, want 0 (batch was cut)", pending)
	}
}
