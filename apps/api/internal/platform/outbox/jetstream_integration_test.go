package outbox_test

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
	"github.com/nats-io/nats.go"
)

// natsURLOrSkip returns the JetStream URL, or skips when none is set.
func natsURLOrSkip(t *testing.T) string {
	t.Helper()
	url := os.Getenv("FALAK_TEST_NATS_URL")
	if url == "" {
		t.Skip("FALAK_TEST_NATS_URL is unset; point it at a JetStream server to run this test")
	}
	return url
}

// uniqueDomain returns a domain no other test uses. Stream names are per domain
// and persist for the life of the server, so each test needs its own.
func uniqueDomain() string {
	return "falak" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
}

// TestRelayPublishesWithDeclaredStreamAndRetainsForLaterConsumer proves a domain
// with no consumer publishes once its stream is declared, and that the event stays
// in the stream for a consumer that subscribes afterwards.
func TestRelayPublishesWithDeclaredStreamAndRetainsForLaterConsumer(t *testing.T) {
	url := natsURLOrSkip(t)
	db := setup(t)
	ctx := context.Background()
	domain := uniqueDomain()
	t.Cleanup(func() {
		if nc, err := nats.Connect(url); err == nil {
			defer nc.Close()
			if js, err := nc.JetStream(); err == nil {
				_ = js.DeleteStream(domain)
			}
		}
	})
	subject := domain + ".items.active"

	env := envelope(t, subject)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := outbox.Insert(ctx, tx, subject, env); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	bus, err := messagebus.New(messagebus.Config{URL: url, Source: "falak", Version: "1"})
	if err != nil {
		t.Fatalf("open bus: %v", err)
	}
	defer func() { _ = bus.Close() }()
	declarer, err := outbox.NewStreamDeclarer(url)
	if err != nil {
		t.Fatalf("open declarer: %v", err)
	}
	defer declarer.Close()
	t.Cleanup(func() {
		if nc, err := nats.Connect(url); err == nil {
			defer nc.Close()
			if js, err := nc.JetStream(); err == nil {
				_ = js.DeleteStream(domain)
			}
		}
	})

	relay := &outbox.Relay{DB: db, Bus: bus, EnsureStream: declarer.Ensure}
	if n, err := relay.RunOnce(ctx); err != nil || n != 1 {
		t.Fatalf("RunOnce = %d, %v; want 1, nil", n, err)
	}

	var parked int
	if err := db.QueryRow(`SELECT count(*) FROM outbox_events WHERE failed_at IS NOT NULL OR published_at IS NULL`).Scan(&parked); err != nil {
		t.Fatal(err)
	}
	if parked != 0 {
		t.Fatalf("rows not published or parked = %d, want 0", parked)
	}

	got := make(chan string, 1)
	if err := bus.Subscribe(ctx, subject, func(_ context.Context, delivered messagebus.Envelope) error {
		select {
		case got <- delivered.ID:
		default:
		}
		return nil
	}); err != nil {
		t.Fatalf("late subscribe: %v", err)
	}
	select {
	case id := <-got:
		if id != env.ID {
			t.Fatalf("delivered id %s, want %s", id, env.ID)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("late consumer did not receive the retained event")
	}
}

// TestStreamDeclarerIsIdempotentAndAcceptsExistingStream proves Ensure succeeds
// when the stream already exists, including when several processes race to create
// it and when the existing stream was created with a different configuration.
func TestStreamDeclarerIsIdempotentAndAcceptsExistingStream(t *testing.T) {
	url := natsURLOrSkip(t)
	ctx := context.Background()

	domain := uniqueDomain()
	nc, err := nats.Connect(url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer nc.Close()
	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("jetstream: %v", err)
	}
	t.Cleanup(func() { _ = js.DeleteStream(domain) })
	if _, err := js.AddStream(&nats.StreamConfig{Name: domain, Subjects: []string{domain + ".>"}, MaxAge: time.Hour}); err != nil {
		t.Fatalf("pre-create stream: %v", err)
	}
	t.Cleanup(func() { _ = js.DeleteStream(domain) })

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, err := outbox.NewStreamDeclarer(url)
			if err != nil {
				errs <- err
				return
			}
			defer d.Close()
			errs <- d.Ensure(ctx, domain)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("Ensure against an existing stream: %v", err)
		}
	}
}
