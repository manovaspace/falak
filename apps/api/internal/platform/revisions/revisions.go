// Package revisions holds the shared parts of the append-only version history
// every Falak module that audits record changes uses: the action names, the
// field change type and the diff between two snapshots. Each module owns its
// revision table and its SQL. A record carries a version equal to its latest
// revision; a write that edits the record appends one revision in the same
// transaction, and a stale expected version is refused. Restoring an earlier
// revision appends a new one, so history is never rewritten.
package revisions

import (
	"bytes"
	"encoding/json"
	"reflect"
	"sort"
)

// Action names stored in the action column of every revision table.
const (
	ActionCreated             = "created"
	ActionUpdated             = "updated"
	ActionRestored            = "restored"
	ActionPaymentRecorded     = "payment_recorded"
	ActionPaymentVoided       = "payment_voided"
	ActionVoided              = "voided"
	ActionValuationOverridden = "valuation_overridden"
)

// Change is one field that differs between two snapshots. Before and After are
// the field's values; a missing field reads as nil.
type Change struct {
	Field  string `json:"field"`
	Before any    `json:"before"`
	After  any    `json:"after"`
}

// Diff returns the fields whose values differ between before and after, sorted
// by field name. Values compare by their JSON encoding, so nil and a missing
// key are equal and maps and slices compare deeply. Diff returns nil when
// nothing changed.
func Diff(before, after map[string]any) []Change {
	fields := make([]string, 0, len(before)+len(after))
	seen := make(map[string]struct{}, len(before)+len(after))
	for field := range before {
		seen[field] = struct{}{}
		fields = append(fields, field)
	}
	for field := range after {
		if _, ok := seen[field]; !ok {
			fields = append(fields, field)
		}
	}
	sort.Strings(fields)

	var changes []Change
	for _, field := range fields {
		if sameValue(before[field], after[field]) {
			continue
		}
		changes = append(changes, Change{Field: field, Before: before[field], After: after[field]})
	}
	return changes
}

// sameValue compares two values by their canonical JSON form. Decoding the
// encoding back into generic values and encoding again sorts map keys and
// keeps number text, so a struct and the map decoded from its JSON compare
// equal.
func sameValue(a, b any) bool {
	if a == nil && b == nil {
		return true
	}
	ca, errA := canonical(a)
	cb, errB := canonical(b)
	if errA != nil || errB != nil {
		return reflect.DeepEqual(a, b)
	}
	return bytes.Equal(ca, cb)
}

func canonical(value any) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	var generic any
	if err := decoder.Decode(&generic); err != nil {
		return nil, err
	}
	return json.Marshal(generic)
}
