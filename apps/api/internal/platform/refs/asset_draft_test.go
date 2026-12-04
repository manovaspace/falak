package refs

import (
	"testing"

	"github.com/google/uuid"
)

func TestAssetDraftIDIsDeterministicPerUnit(t *testing.T) {
	org, line := uuid.New(), uuid.New()
	a := AssetDraftID(org, line, 1)
	if a != AssetDraftID(org, line, 1) {
		t.Fatal("same org, line and unit must give the same draft id")
	}
	if a == AssetDraftID(org, line, 2) {
		t.Fatal("each unit must have its own draft id")
	}
	if a == AssetDraftID(uuid.New(), line, 1) {
		t.Fatal("another organization must not share the draft id")
	}
	if a == ReceiveRequestID(org, uuid.Nil, line, 0) {
		t.Fatal("draft ids must not collide with receive request ids")
	}
}
