package provisioning

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
)

// storePlan writes a plan into the catalog the way the operator command does.
func storePlan(t *testing.T, db *sql.DB, key string, modules []entitlements.Module, active bool) {
	t.Helper()
	if _, err := entitlements.NewPostgresStore(db).UpsertPlan(context.Background(), entitlements.Plan{
		Key:     key,
		NameFa:  "آزمون",
		NameEn:  "Test " + key,
		Modules: modules,
		Active:  active,
	}); err != nil {
		t.Fatalf("upsert plan %s: %v", key, err)
	}
}

type subscriptionState struct {
	planKey, status, changedBy, reason string
	rows                               int
}

func subscriptionStateOf(t *testing.T, db *sql.DB, orgID uuid.UUID) subscriptionState {
	t.Helper()
	var state subscriptionState
	if err := db.QueryRow(`SELECT COUNT(*) FROM entitlements.org_subscriptions WHERE org_id=$1`, orgID).Scan(&state.rows); err != nil {
		t.Fatal(err)
	}
	if state.rows == 0 {
		return state
	}
	if err := db.QueryRow(`SELECT plan_key, status, changed_by, reason FROM entitlements.org_subscriptions WHERE org_id=$1`, orgID).
		Scan(&state.planKey, &state.status, &state.changedBy, &state.reason); err != nil {
		t.Fatal(err)
	}
	return state
}

// moduleRows maps each module row of one organization to its enabled flag.
func moduleRows(t *testing.T, db *sql.DB, orgID uuid.UUID) map[string]bool {
	t.Helper()
	rows, err := db.Query(`SELECT module, enabled FROM entitlements.org_modules WHERE org_id=$1`, orgID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	modules := map[string]bool{}
	for rows.Next() {
		var (
			module  string
			enabled bool
		)
		if err := rows.Scan(&module, &enabled); err != nil {
			t.Fatal(err)
		}
		modules[module] = enabled
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return modules
}

// A new organization gets the default plan, and only the default modules that
// plan allows. The lite plan here allows inventory but not finance.
func TestProvisionOrgSubscribesToDefaultPlanAndAllowedModules(t *testing.T) {
	db, _ := openProvisioningStore(t)
	ctx := context.Background()
	storePlan(t, db, "lite", []entitlements.Module{entitlements.ModuleInventory}, true)
	store := NewStore(db, []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance}, "lite")
	orgID := uuid.New()

	if err := store.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("ProvisionOrg: %v", err)
	}

	subscription := subscriptionStateOf(t, db, orgID)
	if subscription.rows != 1 || subscription.planKey != "lite" || subscription.status != entitlements.SubscriptionActive ||
		subscription.changedBy != "provisioning" || subscription.reason != "auth.org.created" {
		t.Fatalf("subscription = %+v, want one lite/active row written by provisioning", subscription)
	}
	modules := moduleRows(t, db, orgID)
	if len(modules) != 1 || !modules["inventory"] {
		t.Fatalf("module rows = %v, want only inventory enabled", modules)
	}
}

// A replay keeps one subscription and never overwrites the plan an operator
// chose. The default plan here is pilot, but the organization was moved to lite,
// so finance stays off and the replay changes nothing.
func TestProvisionOrgReplayKeepsOperatorPlanAndModules(t *testing.T) {
	db, store := openProvisioningStore(t)
	ctx := context.Background()
	orgID := uuid.New()

	if err := store.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("first ProvisionOrg: %v", err)
	}
	if got := subscriptionStateOf(t, db, orgID); got.planKey != "pilot" || got.rows != 1 {
		t.Fatalf("first provisioning subscription = %+v, want one pilot row", got)
	}
	if err := store.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("replayed ProvisionOrg: %v", err)
	}
	if got := subscriptionStateOf(t, db, orgID); got.rows != 1 || got.planKey != "pilot" || got.changedBy != "provisioning" {
		t.Fatalf("subscription after a replay = %+v, want the same single pilot row", got)
	}

	storePlan(t, db, "lite", []entitlements.Module{entitlements.ModuleInventory}, true)
	if _, err := entitlements.NewPostgresStore(db).SetSubscription(ctx, orgID, "lite", entitlements.SubscriptionActive, "operator:tester", "downgrade"); err != nil {
		t.Fatalf("move to lite: %v", err)
	}
	if err := store.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("replay after the plan change: %v", err)
	}
	got := subscriptionStateOf(t, db, orgID)
	if got.rows != 1 || got.planKey != "lite" || got.changedBy != "operator:tester" || got.reason != "downgrade" {
		t.Fatalf("subscription after a replay = %+v, want the operator's lite subscription", got)
	}
	if modules := moduleRows(t, db, orgID); modules["finance"] {
		t.Fatalf("finance enabled by a replay after the move to lite: %v", modules)
	}
}

func TestProvisionOrgFailsForUnknownDefaultPlan(t *testing.T) {
	db, _ := openProvisioningStore(t)
	ctx := context.Background()
	store := NewStore(db, []entitlements.Module{entitlements.ModuleInventory}, "nope")
	orgID := uuid.New()

	err := store.ProvisionOrg(ctx, orgID)
	if !errors.Is(err, entitlements.ErrPlanNotFound) {
		t.Fatalf("ProvisionOrg with an unknown default plan error = %v, want ErrPlanNotFound", err)
	}
	assertNotProvisioned(t, db, orgID)
}

func TestProvisionOrgFailsForInactiveDefaultPlan(t *testing.T) {
	db, _ := openProvisioningStore(t)
	ctx := context.Background()
	storePlan(t, db, "retired", []entitlements.Module{entitlements.ModuleInventory}, false)
	store := NewStore(db, []entitlements.Module{entitlements.ModuleInventory}, "retired")
	orgID := uuid.New()

	err := store.ProvisionOrg(ctx, orgID)
	if !errors.Is(err, entitlements.ErrInvalidPlan) {
		t.Fatalf("ProvisionOrg with an inactive default plan error = %v, want ErrInvalidPlan", err)
	}
	assertNotProvisioned(t, db, orgID)
}

// assertNotProvisioned checks that a failed provisioning left no row behind, so
// the event is retried as a whole.
func assertNotProvisioned(t *testing.T, db *sql.DB, orgID uuid.UUID) {
	t.Helper()
	counts := provisioningCounts(t, db, orgID)
	if counts.orgs != 0 || counts.roles != 0 || counts.entitlements != 0 || subscriptionStateOf(t, db, orgID).rows != 0 {
		t.Fatalf("failed provisioning left state behind: %+v", counts)
	}
}
