package refs

import (
	"testing"

	"github.com/google/uuid"
)

func TestReceiveRequestIDIsDeterministicAndPerAllocation(t *testing.T) {
	org, bill, line := uuid.New(), uuid.New(), uuid.New()
	a := ReceiveRequestID(org, bill, line, 0)
	if a != ReceiveRequestID(org, bill, line, 0) {
		t.Fatal("same inputs must give the same request id")
	}
	if a == ReceiveRequestID(org, bill, line, 1) {
		t.Fatal("allocation index must change the request id")
	}
	if a == ReceiveRequestID(uuid.New(), bill, line, 0) {
		t.Fatal("org must change the request id")
	}
	if a == ReceiveRequestID(org, bill, uuid.New(), 0) {
		t.Fatal("bill line must change the request id")
	}
	if a.Version() != 5 {
		t.Fatalf("request id must be a UUIDv5, got version %d", a.Version())
	}
}
