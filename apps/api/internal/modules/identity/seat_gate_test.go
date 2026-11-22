package identity

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSeatGateAdmitsOneSectionPerOrganizationAndAFewInAll(t *testing.T) {
	gate := newSeatGate()
	short := func() context.Context {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		t.Cleanup(cancel)
		return ctx
	}

	org := uuid.New()
	leave, ok := gate.enter(short(), org)
	if !ok {
		t.Fatal("the first section was not admitted")
	}
	if _, ok := gate.enter(short(), org); ok {
		t.Fatal("a second section of the organization was admitted")
	}
	leave()
	leave, ok = gate.enter(short(), org)
	if !ok {
		t.Fatal("the organization was not admitted after its section ended")
	}
	leave()

	leaves := make([]func(), 0, seatSections)
	for range seatSections {
		leave, ok := gate.enter(short(), uuid.New())
		if !ok {
			t.Fatal("a section within the bound was not admitted")
		}
		leaves = append(leaves, leave)
	}
	waiting := uuid.New()
	if _, ok := gate.enter(short(), waiting); ok {
		t.Fatal("a section over the bound was admitted")
	}
	leaves[0]()
	if leave, ok = gate.enter(short(), waiting); !ok {
		t.Fatal("a refused organization kept its turn")
	}
	leave()
	for _, leave := range leaves[1:] {
		leave()
	}
}
