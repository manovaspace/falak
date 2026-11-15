package revisions

import (
	"reflect"
	"testing"
)

type lineFixture struct {
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
}

func TestDiffReturnsChangedFieldsSortedByName(t *testing.T) {
	before := map[string]any{"title": "a", "amount": "10", "notes": nil}
	after := map[string]any{"title": "b", "amount": "10", "notes": nil, "due_on": "2026-11-10"}

	got := Diff(before, after)
	want := []Change{
		{Field: "due_on", Before: nil, After: "2026-11-10"},
		{Field: "title", Before: "a", After: "b"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Diff() = %+v, want %+v", got, want)
	}
}

func TestDiffTreatsNilAndMissingAsEqual(t *testing.T) {
	before := map[string]any{"payer_account_id": nil}
	after := map[string]any{}
	if got := Diff(before, after); got != nil {
		t.Fatalf("Diff() = %+v, want no changes", got)
	}
}

func TestDiffIsNilWhenNothingChanged(t *testing.T) {
	snapshot := map[string]any{"title": "a", "extras": map[string]any{"x": 1.5}}
	if got := Diff(snapshot, snapshot); got != nil {
		t.Fatalf("Diff() = %+v, want nil", got)
	}
}

func TestDiffComparesMapsAndSlicesDeeply(t *testing.T) {
	before := map[string]any{
		"extras": map[string]any{"a": "1", "b": []any{"x", "y"}},
		"lines":  []any{map[string]any{"description": "bread", "quantity": 2.0}},
	}
	same := map[string]any{
		"extras": map[string]any{"b": []any{"x", "y"}, "a": "1"},
		"lines":  []any{map[string]any{"quantity": 2.0, "description": "bread"}},
	}
	if got := Diff(before, same); got != nil {
		t.Fatalf("equal nested values reported as changed: %+v", got)
	}

	changed := map[string]any{
		"extras": map[string]any{"a": "1", "b": []any{"x"}},
		"lines":  []any{map[string]any{"description": "bread", "quantity": 2.0}},
	}
	got := Diff(before, changed)
	if len(got) != 1 || got[0].Field != "extras" {
		t.Fatalf("Diff() = %+v, want one change to extras", got)
	}
}

func TestDiffMatchesStructAgainstDecodedMap(t *testing.T) {
	// A struct encodes its fields in declaration order; the map decoded from
	// the same JSON has sorted keys. They must still compare equal.
	before := map[string]any{"lines": []any{lineFixture{Description: "rice", Quantity: 1.5}}}
	after := map[string]any{"lines": []any{map[string]any{"quantity": 1.5, "description": "rice"}}}
	if got := Diff(before, after); got != nil {
		t.Fatalf("struct and decoded map reported as changed: %+v", got)
	}
}
