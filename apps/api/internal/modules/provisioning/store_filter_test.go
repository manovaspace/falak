package provisioning

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

// An empty only-set must match nothing and must not reach SQL. The store has no
// database here, so any query would panic and fail the test.
func TestListOrgsEmptyOnlySetMatchesNothing(t *testing.T) {
	store := NewStore(nil, nil, "")

	rows, total, err := store.ListOrgs(context.Background(), OrgFilter{FilterOnly: true}, 50, 0)
	if err != nil {
		t.Fatalf("ListOrgs: %v", err)
	}
	if len(rows) != 0 || total != 0 {
		t.Fatalf("rows = %d total = %d, want 0 and 0 for an empty only-set", len(rows), total)
	}

	rows, total, err = store.ListOrgs(context.Background(), OrgFilter{FilterOnly: true, OnlyIDs: []uuid.UUID{}}, 50, 0)
	if err != nil {
		t.Fatalf("ListOrgs with empty slice: %v", err)
	}
	if len(rows) != 0 || total != 0 {
		t.Fatalf("rows = %d total = %d, want 0 and 0 for an empty slice", len(rows), total)
	}
}

func TestIDListArgEncodesListsAndDisabledNull(t *testing.T) {
	a, b := uuid.New(), uuid.New()

	disabled := idListArg(false, []uuid.UUID{a})
	if disabled.Valid {
		t.Fatal("disabled list must be NULL so SQL applies no restriction")
	}

	list := idListArg(true, []uuid.UUID{a, b})
	if !list.Valid || list.String != a.String()+","+b.String() {
		t.Fatalf("list = %+v, want comma-separated ids", list)
	}

	empty := idListArg(true, nil)
	if !empty.Valid || empty.String != "" {
		t.Fatalf("empty enabled list = %+v, want valid empty string", empty)
	}
}
