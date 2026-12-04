package app

import (
	"testing"

	"github.com/nats-io/nats.go"
)

// TestOpenRelayStreamDeclarerOnlyForNATS proves the relay's stream declarer is
// built only when orbit-kit's transport picks nats. Any other transport gets no
// declarer, so no NATS connection is attempted: a redis or inproc process must
// start without a NATS server. An unreachable NATS URL still fails.
func TestOpenRelayStreamDeclarerOnlyForNATS(t *testing.T) {
	const unreachable = "nats://127.0.0.1:1"

	for _, name := range []string{"", "inproc", "redis"} {
		declarer, err := openRelayStreamDeclarer(name, unreachable)
		if err != nil {
			t.Fatalf("transport %q: unexpected error %v", name, err)
		}
		if declarer != nil {
			declarer.Close()
			t.Fatalf("transport %q: got a declarer, want none", name)
		}
	}

	// orbit-kit compares the name exactly, so "NATS" is not nats for the bus and
	// must not open a declarer either.
	if declarer, err := openRelayStreamDeclarer("NATS", unreachable); err != nil || declarer != nil {
		t.Fatalf("transport \"NATS\": declarer %v, err %v; want none, nil", declarer, err)
	}

	if declarer, err := openRelayStreamDeclarer("nats", unreachable); err == nil {
		declarer.Close()
		t.Fatal("transport nats with an unreachable URL: want an error")
	}
}

// TestNATSURLOrDefaultMatchesBus proves an empty BUS_NATS_URL resolves to the same
// default server messagebus.New dials.
func TestNATSURLOrDefaultMatchesBus(t *testing.T) {
	if got := natsURLOrDefault(""); got != nats.DefaultURL {
		t.Fatalf("empty URL = %q, want %q", got, nats.DefaultURL)
	}
	if got := natsURLOrDefault("nats://bus:4222"); got != "nats://bus:4222" {
		t.Fatalf("set URL = %q, want it unchanged", got)
	}
}
