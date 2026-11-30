package refs

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

func TestRefValidate(t *testing.T) {
	validID := uuid.New()

	cases := []struct {
		name string
		ref  Ref
		want bool
	}{
		{
			name: "valid version zero immutable",
			ref:  Ref{Module: "inventory", Type: "receive_batch", ID: validID, Version: 0},
			want: true,
		},
		{
			name: "valid positive version",
			ref:  Ref{Module: "finance", Type: "document", ID: validID, Version: 3},
			want: true,
		},
		{
			name: "empty module",
			ref:  Ref{Module: "", Type: "document", ID: validID, Version: 0},
			want: false,
		},
		{
			name: "whitespace module",
			ref:  Ref{Module: "   ", Type: "document", ID: validID, Version: 0},
			want: false,
		},
		{
			name: "module with surrounding space",
			ref:  Ref{Module: " finance", Type: "document", ID: validID, Version: 0},
			want: false,
		},
		{
			name: "empty type",
			ref:  Ref{Module: "finance", Type: "", ID: validID, Version: 0},
			want: false,
		},
		{
			name: "whitespace type",
			ref:  Ref{Module: "finance", Type: "\t", ID: validID, Version: 0},
			want: false,
		},
		{
			name: "type with surrounding space",
			ref:  Ref{Module: "finance", Type: "document ", ID: validID, Version: 0},
			want: false,
		},
		{
			name: "nil id",
			ref:  Ref{Module: "finance", Type: "document", ID: uuid.Nil, Version: 0},
			want: false,
		},
		{
			name: "negative version",
			ref:  Ref{Module: "finance", Type: "document", ID: validID, Version: -1},
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.ref.Validate()
			if tc.want && err != nil {
				t.Fatalf("Validate() unexpected error: %v", err)
			}
			if !tc.want {
				if err == nil {
					t.Fatalf("Validate() = nil, want error wrapping ErrInvalidRef")
				}
				if !errors.Is(err, ErrInvalidRef) {
					t.Fatalf("Validate() error = %v, want ErrInvalidRef", err)
				}
			}
			if got := tc.ref.Valid(); got != tc.want {
				t.Fatalf("Valid() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestValidateMany(t *testing.T) {
	id := uuid.New()
	if err := ValidateMany(nil); err != nil {
		t.Fatalf("ValidateMany(nil) = %v", err)
	}
	if err := ValidateMany([]Ref{
		{Module: "inventory", Type: "receive_batch", ID: id, Version: 0},
		{Module: "finance", Type: "document", ID: id, Version: 2},
	}); err != nil {
		t.Fatalf("ValidateMany valid = %v", err)
	}
	err := ValidateMany([]Ref{
		{Module: "inventory", Type: "receive_batch", ID: id, Version: 0},
		{Module: "finance", Type: "document", ID: uuid.Nil, Version: 1},
	})
	if !errors.Is(err, ErrInvalidRef) {
		t.Fatalf("ValidateMany invalid = %v, want ErrInvalidRef", err)
	}
}

func TestClosedRelations(t *testing.T) {
	want := []Relation{
		RelationDerivedFrom,
		RelationMatches,
		RelationSettles,
		RelationReverses,
		RelationReturns,
	}
	wantStrings := []string{"derived_from", "matches", "settles", "reverses", "returns"}
	got := Relations()
	if !slices.Equal(got, want) {
		t.Fatalf("Relations() = %v, want %v", got, want)
	}
	for i, raw := range wantStrings {
		rel, err := ParseRelation(raw)
		if err != nil {
			t.Fatalf("ParseRelation(%q): %v", raw, err)
		}
		if rel != want[i] || !rel.Valid() || rel.Validate() != nil {
			t.Fatalf("relation %q failed validation", raw)
		}
	}

	// Mutating returned slice must not affect the closed set.
	got[0] = "tampered"
	if Relations()[0] != RelationDerivedFrom {
		t.Fatal("Relations() shared backing slice")
	}

	for _, invalid := range []string{"", " ", "links", "references", "DERIVED_FROM", "unknown"} {
		if Relation(invalid).Valid() {
			t.Fatalf("Relation(%q).Valid() = true, want false", invalid)
		}
		if err := Relation(invalid).Validate(); !errors.Is(err, ErrInvalidRelation) {
			t.Fatalf("Relation(%q).Validate() = %v, want ErrInvalidRelation", invalid, err)
		}
		if _, err := ParseRelation(invalid); !errors.Is(err, ErrInvalidRelation) {
			t.Fatalf("ParseRelation(%q) = %v, want ErrInvalidRelation", invalid, err)
		}
	}
}

func TestRestrictedAndSanitizeSummary(t *testing.T) {
	ref := Ref{Module: "finance", Type: "document", ID: uuid.New(), Version: 1}
	restricted := RestrictedSummary(ref)
	if restricted.Accessible || restricted.Amount != nil || restricted.Label != GenericRestrictedLabel || restricted.Status != "" || restricted.Path != "" {
		t.Fatalf("RestrictedSummary = %+v", restricted)
	}

	sanitized := SanitizeSummary(Summary{
		Ref:        ref,
		Accessible: false,
		Label:      "",
		Status:     "posted",
		Path:       "/finance/expenses/1",
		Amount:     &Money{AmountMinorUnits: "1000", Currency: "IRR"},
	})
	if sanitized.Accessible || sanitized.Amount != nil || sanitized.Status != "" || sanitized.Path != "" || sanitized.Label != GenericRestrictedLabel {
		t.Fatalf("SanitizeSummary(inaccessible) = %+v", sanitized)
	}

	accessible := Summary{
		Ref:        ref,
		Accessible: true,
		Label:      "Bill 123",
		Status:     "posted",
		Path:       "/finance/expenses/1",
		Amount:     &Money{AmountMinorUnits: "1000", Currency: "IRR"},
	}
	if got := SanitizeSummary(accessible); !got.Accessible || got.Amount == nil || got.Amount.AmountMinorUnits != "1000" || got.Path != "/finance/expenses/1" {
		t.Fatalf("SanitizeSummary(accessible) = %+v", got)
	}
}
