package entitlements_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

func TestMigrationSeedsInventoryAndFinanceForTheDefaultOrganization(t *testing.T) {
	db, store := openEntitlementStore(t)
	_ = db
	ctx := context.Background()
	for _, module := range []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance} {
		enabled, err := store.Enabled(ctx, testutil.OrgID, module)
		if err != nil {
			t.Fatal(err)
		}
		if !enabled {
			t.Fatalf("%s is not enabled for the default organization after migration", module)
		}
	}
	// People is a subscription of its own: no organization has it until an
	// operator enables it.
	if enabled, err := store.Enabled(ctx, testutil.OrgID, entitlements.ModulePeople); err != nil || enabled {
		t.Fatalf("people enabled = %v, %v; want off until subscribed", enabled, err)
	}
}

func TestPeopleCanBeEnabledAndDisabled(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()
	if err := store.Enable(ctx, testutil.OrgID, entitlements.ModulePeople, "test"); err != nil {
		t.Fatalf("enable people: %v", err)
	}
	if !mustEnabled(t, store, testutil.OrgID, entitlements.ModulePeople) {
		t.Fatal("people is not enabled after Enable")
	}
	if err := store.Disable(ctx, testutil.OrgID, entitlements.ModulePeople, "test"); err != nil {
		t.Fatalf("disable people: %v", err)
	}
	if mustEnabled(t, store, testutil.OrgID, entitlements.ModulePeople) {
		t.Fatal("people is still enabled after Disable")
	}
}

func TestEnableAndDisableAreIdempotent(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := testutil.OrgID

	if err := store.Disable(ctx, orgID, entitlements.ModuleInventory, "test"); err != nil {
		t.Fatal(err)
	}
	if enabled := mustEnabled(t, store, orgID, entitlements.ModuleInventory); enabled {
		t.Fatal("inventory is still enabled after Disable")
	}
	if enabled := mustEnabled(t, store, orgID, entitlements.ModuleFinance); !enabled {
		t.Fatal("Disable(inventory) also disabled finance")
	}

	if err := store.Enable(ctx, orgID, entitlements.ModuleInventory, "test"); err != nil {
		t.Fatal(err)
	}
	if err := store.Enable(ctx, orgID, entitlements.ModuleInventory, "test"); err != nil {
		t.Fatal(err)
	}
	if enabled := mustEnabled(t, store, orgID, entitlements.ModuleInventory); !enabled {
		t.Fatal("inventory is not enabled after Enable")
	}

	records, err := store.List(ctx, &orgID, nil)
	if err != nil {
		t.Fatal(err)
	}
	// One row per module the organization has ever had: the two seeded ones.
	if len(records) != 2 {
		t.Fatalf("list rows = %d, want the 2 seeded modules", len(records))
	}
}

func TestExpiredValidUntilIsDisabled(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := testutil.OrgID

	expired := time.Now().Add(-time.Hour)
	if _, err := db.ExecContext(ctx, `UPDATE entitlements.org_modules SET valid_until=$1 WHERE org_id=$2 AND module='inventory'`, expired, orgID); err != nil {
		t.Fatal(err)
	}
	if enabled := mustEnabled(t, store, orgID, entitlements.ModuleInventory); enabled {
		t.Fatal("inventory with a past valid_until is enabled")
	}

	future := time.Now().Add(time.Hour)
	if _, err := db.ExecContext(ctx, `UPDATE entitlements.org_modules SET valid_until=$1 WHERE org_id=$2 AND module='inventory'`, future, orgID); err != nil {
		t.Fatal(err)
	}
	if enabled := mustEnabled(t, store, orgID, entitlements.ModuleInventory); !enabled {
		t.Fatal("inventory with a future valid_until is disabled")
	}

	records, err := store.List(ctx, &orgID, nil)
	if err != nil {
		t.Fatal(err)
	}
	var seen bool
	for _, record := range records {
		if record.Module == entitlements.ModuleInventory {
			seen = true
			if !record.ValidUntil.Valid {
				t.Fatal("list did not include valid_until")
			}
		}
	}
	if !seen {
		t.Fatal("list did not include inventory")
	}
}

func TestMissingRowIsDisabled(t *testing.T) {
	_, store := openEntitlementStore(t)
	enabled, err := store.Enabled(context.Background(), uuid.New(), entitlements.ModuleInventory)
	if err != nil {
		t.Fatal(err)
	}
	if enabled {
		t.Fatal("an organization with no entitlement row is enabled")
	}
}

func mustEnabled(t *testing.T, store *entitlements.PostgresStore, orgID uuid.UUID, module entitlements.Module) bool {
	t.Helper()
	enabled, err := store.Enabled(context.Background(), orgID, module)
	if err != nil {
		t.Fatal(err)
	}
	return enabled
}

func openEntitlementStore(t *testing.T) (*sql.DB, *entitlements.PostgresStore) {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	return db, entitlements.NewPostgresStore(db)
}
