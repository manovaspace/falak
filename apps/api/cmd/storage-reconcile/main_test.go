package main

import (
	"testing"

	"github.com/google/uuid"
)

func TestReportIsDefaultAndApplyIsExplicit(t *testing.T) {
	o, err := parse(nil)
	if err != nil || o.apply || o.org != uuid.Nil || o.maxBytes != 64<<20 {
		t.Fatalf("defaults = %+v, %v", o, err)
	}
	id := uuid.New()
	o, err = parse([]string{"-apply", "-org", id.String()})
	if err != nil || !o.apply || o.org != id {
		t.Fatalf("apply = %+v, %v", o, err)
	}
	for _, args := range [][]string{{"-org", "bad"}, {"-org", uuid.Nil.String()}, {"-max-object-bytes", "0"}, {"-timeout", "0s"}, {"apply"}} {
		if _, err := parse(args); err == nil {
			t.Fatalf("accepted %q", args)
		}
	}
}
