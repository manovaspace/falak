package provisioning

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
)

// TestListOrgsOnlyExceptAndEmptyOnly proves the id filters against the database.
// The migrations seed a default organization, so the assertions check the
// listed ids rather than the whole table.
func TestListOrgsOnlyExceptAndEmptyOnly(t *testing.T) {
	_, store := openProvisioningStore(t, entitlements.ModuleInventory)
	ctx := context.Background()
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{a, b, c} {
		if err := store.ProvisionOrg(ctx, id); err != nil {
			t.Fatalf("ProvisionOrg: %v", err)
		}
	}

	only, total, err := store.ListOrgs(ctx, OrgFilter{FilterOnly: true, OnlyIDs: []uuid.UUID{a, b}}, 100, 0)
	if err != nil {
		t.Fatalf("only-set: %v", err)
	}
	if total != 2 || len(only) != 2 {
		t.Fatalf("only-set total = %d rows = %d, want 2 and 2", total, len(only))
	}
	for _, row := range only {
		if row.OrgID != a && row.OrgID != b {
			t.Fatalf("only-set returned %s, which is not in the set", row.OrgID)
		}
	}

	except, _, err := store.ListOrgs(ctx, OrgFilter{ExceptIDs: []uuid.UUID{a}}, 100, 0)
	if err != nil {
		t.Fatalf("except-set: %v", err)
	}
	seen := make(map[uuid.UUID]bool, len(except))
	for _, row := range except {
		seen[row.OrgID] = true
	}
	if seen[a] || !seen[b] || !seen[c] {
		t.Fatalf("except-set rows contain a=%v b=%v c=%v, want a excluded and b, c kept", seen[a], seen[b], seen[c])
	}

	empty, total, err := store.ListOrgs(ctx, OrgFilter{FilterOnly: true}, 100, 0)
	if err != nil {
		t.Fatalf("empty only-set: %v", err)
	}
	if len(empty) != 0 || total != 0 {
		t.Fatalf("empty only-set rows = %d total = %d, want 0 and 0", len(empty), total)
	}
}
