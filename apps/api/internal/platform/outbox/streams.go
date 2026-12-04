package outbox

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
)

// StreamDeclarer creates the JetStream stream a domain publishes into. The bus
// creates a stream only when something subscribes to the domain, and the relay
// can publish before that. The stream config matches orbit-kit messagebus
// v0.1.1 ensureStream, so whichever process creates a stream first fixes the
// same shape for all of them. Remove this once the shared bus declares streams
// on publish.
type StreamDeclarer struct {
	nc *nats.Conn
	js nats.JetStreamContext
}

// NewStreamDeclarer connects to the JetStream server at url.
func NewStreamDeclarer(url string) (*StreamDeclarer, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("outbox: stream declarer connect: %w", err)
	}
	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("outbox: stream declarer jetstream: %w", err)
	}
	return &StreamDeclarer{nc: nc, js: js}, nil
}

// Ensure creates the stream for domain if it does not exist. A stream that
// already exists with a different config is accepted, not changed.
func (d *StreamDeclarer) Ensure(ctx context.Context, domain string) error {
	if domain == "" || strings.ContainsAny(domain, ".*> ") {
		return fmt.Errorf("outbox: invalid stream domain %q", domain)
	}
	_, err := d.js.AddStream(&nats.StreamConfig{
		Name:      domain,
		Subjects:  []string{domain + ".>"},
		Retention: nats.LimitsPolicy,
		MaxAge:    7 * 24 * time.Hour,
		MaxBytes:  1 << 30,
	}, nats.Context(ctx))
	if err == nil || errors.Is(err, nats.ErrStreamNameAlreadyInUse) {
		return nil
	}
	return fmt.Errorf("outbox: declare stream %s: %w", domain, err)
}

// Close closes the connection.
func (d *StreamDeclarer) Close() {
	d.nc.Close()
}
