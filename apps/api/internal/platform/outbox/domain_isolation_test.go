package outbox_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// domainOf returns the first subject segment, the stream name the bus uses.
func domainOf(subject string) string {
	return strings.SplitN(subject, ".", 2)[0]
}

// rejectDomainBus fails every publish into one domain, as a bus with no stream
// for that domain does, and delivers the rest.
type rejectDomainBus struct {
	fakeBus
	domain string
}

func (b *rejectDomainBus) Publish(ctx context.Context, subject string, env messagebus.Envelope) error {
	if domainOf(subject) == b.domain {
		return errors.New("nats: no response from stream")
	}
	return b.fakeBus.Publish(ctx, subject, env)
}

// failSubjectOnceBus fails the first publish to one subject and delivers the rest.
type failSubjectOnceBus struct {
	fakeBus
	subject string
	failed  bool
}

func (b *failSubjectOnceBus) Publish(ctx context.Context, subject string, env messagebus.Envelope) error {
	if subject == b.subject && !b.failed {
		b.failed = true
		return errors.New("bus hiccup")
	}
	return b.fakeBus.Publish(ctx, subject, env)
}

// streamGateBus refuses a domain until its stream is declared, as JetStream does
// for a subject with no stream.
type streamGateBus struct {
	fakeBus
	ready map[string]bool
}

func (b *streamGateBus) Publish(ctx context.Context, subject string, env messagebus.Envelope) error {
	if !b.ready[domainOf(subject)] {
		return errors.New("nats: no response from stream")
	}
	return b.fakeBus.Publish(ctx, subject, env)
}

// TestRelayFailingDomainDoesNotBlockOtherDomains proves a domain that cannot
// publish, here with more failing rows than one batch holds, does not hold back
// a row of another domain in the same pass. The failing rows keep their order:
// only the first one is charged an attempt.
func TestRelayFailingDomainDoesNotBlockOtherDomains(t *testing.T) {
	db := setup(t)
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := outbox.Insert(ctx, tx, "meter.items.active", envelope(t, "meter.items.active")); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	if err := outbox.Insert(ctx, tx, "payments.payment.created", envelope(t, "payments.payment.created")); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	bus := &rejectDomainBus{domain: "meter"}
	relay := &outbox.Relay{DB: db, Bus: bus, BatchSize: 2}
	n, err := relay.RunOnce(ctx)
	if err == nil {
		t.Fatal("want the meter publish error reported")
	}
	if n != 1 || len(bus.published) != 1 || !strings.HasPrefix(bus.published[0], "payments.payment.created/") {
		t.Fatalf("published = %d %v, want the payments row only", n, bus.published)
	}

	rows, err := db.Query(`SELECT attempts FROM outbox_events WHERE subject LIKE 'meter.%' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var attempts []int
	for rows.Next() {
		var a int
		if err := rows.Scan(&a); err != nil {
			t.Fatal(err)
		}
		attempts = append(attempts, a)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 3 || attempts[0] != 1 || attempts[1] != 0 || attempts[2] != 0 {
		t.Fatalf("meter attempts = %v, want [1 0 0]: one attempt on the head, the rest untouched", attempts)
	}
}

// TestRelayKeepsOrderWithinDomainWhenOneRowFails proves rows of one domain publish
// in id order even when a row in the middle fails once: the row behind the failed
// one waits for it.
func TestRelayKeepsOrderWithinDomainWhenOneRowFails(t *testing.T) {
	db := setup(t)
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, subject := range []string{"payments.payment.created", "payments.payment.refunded", "payments.payment.succeeded"} {
		if err := outbox.Insert(ctx, tx, subject, envelope(t, subject)); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	bus := &failSubjectOnceBus{subject: "payments.payment.refunded"}
	relay := &outbox.Relay{DB: db, Bus: bus}
	if n, err := relay.RunOnce(ctx); err == nil || n != 1 {
		t.Fatalf("first pass = %d, %v; want 1 and an error", n, err)
	}
	if n, err := relay.RunOnce(ctx); err != nil || n != 2 {
		t.Fatalf("second pass = %d, %v; want 2, nil", n, err)
	}

	want := []string{"payments.payment.created", "payments.payment.refunded", "payments.payment.succeeded"}
	if len(bus.published) != len(want) {
		t.Fatalf("published %v, want %d rows", bus.published, len(want))
	}
	for i, subject := range want {
		if !strings.HasPrefix(bus.published[i], subject+"/") {
			t.Fatalf("publish %d = %s, want %s (order broken)", i, bus.published[i], subject)
		}
	}
}

// TestRelayEnsuresStreamOnceBeforePublishing proves the relay asks for the stream
// of a domain before its first publish, once per process, so a domain with no
// consumer still accepts its events.
func TestRelayEnsuresStreamOnceBeforePublishing(t *testing.T) {
	db := setup(t)
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, subject := range []string{"meter.items.active", "meter.expenses.created"} {
		if err := outbox.Insert(ctx, tx, subject, envelope(t, subject)); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	bus := &streamGateBus{ready: map[string]bool{}}
	var ensured []string
	relay := &outbox.Relay{DB: db, Bus: bus, EnsureStream: func(_ context.Context, domain string) error {
		ensured = append(ensured, domain)
		bus.ready[domain] = true
		return nil
	}}
	n, err := relay.RunOnce(ctx)
	if err != nil || n != 2 {
		t.Fatalf("RunOnce = %d, %v; want 2, nil", n, err)
	}
	if len(ensured) != 1 || ensured[0] != "meter" {
		t.Fatalf("ensured domains = %v, want [meter] once", ensured)
	}
}
