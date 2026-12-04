package app

import (
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/nats-io/nats.go"
)

// openRelayStreamDeclarer builds the relay's JetStream declarer only when the bus
// is NATS. It reads the transport the way orbit-kit's transport.FromEnv does: the
// exact name, and BUS_NATS_URL, or messagebus's default server when that is
// empty. Any other transport, inproc or redis included, returns nil and opens no
// connection, so the relay publishes without declaring streams.
func openRelayStreamDeclarer(transportName, natsURL string) (*outbox.StreamDeclarer, error) {
	if transportName != "nats" {
		return nil, nil
	}
	return outbox.NewStreamDeclarer(natsURLOrDefault(natsURL))
}

// natsURLOrDefault resolves an empty URL to the server messagebus.New dials.
func natsURLOrDefault(url string) string {
	if url == "" {
		return nats.DefaultURL
	}
	return url
}
