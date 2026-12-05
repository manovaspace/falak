package expenses

import (
	"testing"

	"github.com/google/uuid"
)

// TestDroppedLineIDsNamesOnlyTheStoredLinesTheEditLeavesOut (#676): a line keeps its stored id
// when the edit sends it. A line sent without an id, or with one that is not stored, drops
// nothing by itself; a stored line the edit does not name is dropped.
func TestDroppedLineIDsNamesOnlyTheStoredLinesTheEditLeavesOut(t *testing.T) {
	kept, removed := uuid.New(), uuid.New()
	stored := []uuid.UUID{kept, removed}

	got := droppedLineIDs(stored, []ExpenseLine{{ID: kept.String()}, {ID: ""}, {ID: "  "}, {ID: uuid.NewString()}})
	if len(got) != 1 || got[0] != removed {
		t.Fatalf("dropped = %v, want only %s", got, removed)
	}

	if got := droppedLineIDs(stored, nil); len(got) != 2 {
		t.Fatalf("dropped by an edit with no lines = %v, want both stored lines", got)
	}

	if got := droppedLineIDs(nil, []ExpenseLine{{ID: kept.String()}}); len(got) != 0 {
		t.Fatalf("dropped with nothing stored = %v, want none", got)
	}
}
