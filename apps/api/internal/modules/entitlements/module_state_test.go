package entitlements_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
)

func TestModuleStateMapsPlanAndSwitch(t *testing.T) {
	for _, tc := range []struct {
		name            string
		inPlan, enabled bool
		want            string
	}{
		{"in plan and on", true, true, entitlements.StateEnabled},
		{"in plan and off", true, false, entitlements.StateAvailable},
		{"outside plan and off", false, false, entitlements.StateNotInPlan},
		{"outside plan but switched on still shows not in plan", false, true, entitlements.StateNotInPlan},
	} {
		if got := entitlements.ModuleState(tc.inPlan, tc.enabled); got != tc.want {
			t.Fatalf("%s: ModuleState(%v, %v) = %q, want %q", tc.name, tc.inPlan, tc.enabled, got, tc.want)
		}
	}
}

func TestValidateRequestNoteTrimsAndCapsLength(t *testing.T) {
	note, err := entitlements.ValidateRequestNote("  need it for the spring count  ")
	if err != nil || note != "need it for the spring count" {
		t.Fatalf("ValidateRequestNote trimmed = %q, %v", note, err)
	}
	if note, err := entitlements.ValidateRequestNote(""); err != nil || note != "" {
		t.Fatalf("empty note = %q, %v; want empty and no error", note, err)
	}
	atLimit := strings.Repeat("ا", 500)
	if _, err := entitlements.ValidateRequestNote(atLimit); err != nil {
		t.Fatalf("500-character note refused: %v", err)
	}
	_, err = entitlements.ValidateRequestNote(strings.Repeat("ا", 501))
	if !errors.Is(err, entitlements.ErrRequestNoteTooLong) || !errors.Is(err, entitlements.ErrInvalidRequest) {
		t.Fatalf("501-character note error = %v, want ErrRequestNoteTooLong wrapping ErrInvalidRequest", err)
	}
}
