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
	before := map[string]any{"account_id": nil}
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

func TestMaskSharedHelpersAndOmitMode(t *testing.T) {
	if got := MaskLast4String("IR820540102680020817909876"); got != "****9876" {
		t.Fatalf("MaskLast4String = %q, want ****9876", got)
	}
	if got := MaskLast4String("1234"); got != "****" {
		t.Fatalf("MaskLast4String(short) = %q, want ****", got)
	}
	if got := MaskLast4Optional(nil); got != nil {
		t.Fatalf("MaskLast4Optional(nil) = %v, want nil", got)
	}
	raw := "  0012345678 "
	if got := MaskLast4Optional(&raw); got == nil || *got != "****5678" {
		t.Fatalf("MaskLast4Optional = %v, want ****5678", got)
	}

	rules := MergeMaskRules(PartySensitiveFieldRules(), map[string]MaskMode{
		"supplier_price": MaskOmit,
		"salary":         MaskRedact,
	})
	masked := MaskMap(map[string]any{
		"iban":           "IR820540102680020817909876",
		"supplier_price": 450000,
		"salary":         "35000000",
		"note":           "keep",
	}, rules)
	if _, exists := masked["supplier_price"]; exists {
		t.Fatalf("MaskOmit key leaked in MaskMap: %+v", masked)
	}
	if masked["iban"] != "****9876" || masked["salary"] != RedactedPlaceholder || masked["note"] != "keep" {
		t.Fatalf("MaskMap = %+v", masked)
	}

	changes := MaskChanges([]Change{
		{Field: "supplier_price", Before: 100, After: 200},
		{Field: "iban", Before: "IR123456", After: "IR654321"},
	}, rules)
	if len(changes) != 1 || changes[0].Field != "iban" || changes[0].After != "****4321" {
		t.Fatalf("MaskChanges = %+v", changes)
	}
}
