package entitlements_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// createLitePlan stores a plan that allows inventory only, so a downgrade from
// pilot removes finance and people.
func createLitePlan(t *testing.T, store *entitlements.PostgresStore) {
	t.Helper()
	if _, err := store.UpsertPlan(context.Background(), entitlements.Plan{
		Key:     "lite",
		NameFa:  "سبک",
		NameEn:  "Lite",
		Modules: []entitlements.Module{entitlements.ModuleInventory},
		Active:  true,
	}); err != nil {
		t.Fatalf("upsert lite plan: %v", err)
	}
}

func TestMigrationSeedsPilotPlanAndSubscribesExistingOrganizations(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()

	plan, err := store.GetPlan(ctx, "pilot")
	if err != nil {
		t.Fatalf("get pilot: %v", err)
	}
	wantModules := map[entitlements.Module]bool{
		entitlements.ModuleInventory: true,
		entitlements.ModuleFinance:   true,
		entitlements.ModulePeople:    true,
		entitlements.ModuleSales:     true,
		entitlements.ModuleAssets:    true,
	}
	gotModules := make(map[entitlements.Module]bool, len(plan.Modules))
	for _, module := range plan.Modules {
		gotModules[module] = true
	}
	if len(gotModules) != len(wantModules) || !plan.Active {
		t.Fatalf("pilot = %+v, want modules inventory, finance, people, sales, assets and active", plan)
	}
	for module := range wantModules {
		if !gotModules[module] {
			t.Fatalf("pilot modules = %v, missing %q", plan.Modules, module)
		}
	}
	if plan.Limits.Seats != nil || plan.Limits.ActiveItems != nil || plan.Limits.ExpensesPerMonth != nil || plan.Limits.StorageBytes != nil {
		t.Fatalf("pilot limits = %+v, want all unlimited", plan.Limits)
	}

	subscription, err := store.GetSubscription(ctx, testutil.OrgID)
	if err != nil {
		t.Fatal(err)
	}
	if subscription == nil {
		t.Fatal("organization with entitlement rows has no subscription after migration 00039")
	}
	if subscription.PlanKey != "pilot" || subscription.Status != entitlements.SubscriptionActive || subscription.ChangedBy != "migration:00039" {
		t.Fatalf("subscription = %+v, want pilot/active/migration:00039", subscription)
	}

	stranger, err := store.GetSubscription(ctx, uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if stranger != nil {
		t.Fatalf("organization without entitlement rows has subscription %+v", stranger)
	}
}

func TestSetSubscriptionDowngradeDisablesOutOfPlanModules(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := testutil.OrgID
	const actor = "operator:tester"

	if err := store.Enable(ctx, orgID, entitlements.ModulePeople, actor); err != nil {
		t.Fatalf("enable people: %v", err)
	}
	createLitePlan(t, store)

	subscription, err := store.SetSubscription(ctx, orgID, "lite", entitlements.SubscriptionActive, actor, "downgrade")
	if err != nil {
		t.Fatalf("set subscription: %v", err)
	}
	if subscription.PlanKey != "lite" || subscription.ChangedBy != actor || subscription.Reason != "downgrade" {
		t.Fatalf("returned subscription = %+v", subscription)
	}

	if !mustEnabled(t, store, orgID, entitlements.ModuleInventory) {
		t.Fatal("inventory was disabled although lite allows it")
	}
	for _, module := range []entitlements.Module{entitlements.ModuleFinance, entitlements.ModulePeople} {
		if mustEnabled(t, store, orgID, module) {
			t.Fatalf("%s is still enabled after downgrade to lite", module)
		}
	}

	rows, err := db.QueryContext(ctx, `SELECT target_id FROM identity.iam_audit
		WHERE org_id=$1 AND action='module.disabled' AND actor_subject=$2 ORDER BY target_id`, orgID, actor)
	if err != nil {
		t.Fatal(err)
	}
	var disabled []string
	for rows.Next() {
		var target string
		if err := rows.Scan(&target); err != nil {
			t.Fatal(err)
		}
		disabled = append(disabled, target)
	}
	_ = rows.Close()
	if strings.Join(disabled, ",") != "finance,people" {
		t.Fatalf("module.disabled audit targets = %v, want [finance people]", disabled)
	}

	var changedBefore, changedAfter []byte
	var changedActor string
	if err := db.QueryRowContext(ctx, `SELECT actor_subject, before, after FROM identity.iam_audit
		WHERE org_id=$1 AND action='subscription.changed' ORDER BY created_at DESC, id DESC LIMIT 1`, orgID).
		Scan(&changedActor, &changedBefore, &changedAfter); err != nil {
		t.Fatalf("read subscription.changed audit: %v", err)
	}
	if changedActor != actor {
		t.Fatalf("subscription.changed actor = %q, want %q", changedActor, actor)
	}
	var before, after struct {
		PlanKey string `json:"plan_key"`
		Status  string `json:"status"`
	}
	if err := json.Unmarshal(changedBefore, &before); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(changedAfter, &after); err != nil {
		t.Fatal(err)
	}
	if before.PlanKey != "pilot" || after.PlanKey != "lite" || after.Status != entitlements.SubscriptionActive {
		t.Fatalf("subscription.changed before/after = %+v / %+v", before, after)
	}

	envelope := latestSubscriptionEvent(t, db)
	var payload struct {
		OrgID     string `json:"org_id"`
		PlanKey   string `json:"plan_key"`
		Status    string `json:"status"`
		ChangedBy string `json:"changed_by"`
	}
	if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.OrgID != orgID.String() || payload.PlanKey != "lite" || payload.Status != entitlements.SubscriptionActive || payload.ChangedBy != actor {
		t.Fatalf("falak.subscription.changed payload = %+v", payload)
	}
}

func TestEnableRefusesModuleOutsidePlan(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := testutil.OrgID
	createLitePlan(t, store)
	if _, err := store.SetSubscription(ctx, orgID, "lite", entitlements.SubscriptionActive, "operator:tester", ""); err != nil {
		t.Fatal(err)
	}

	err := store.Enable(ctx, orgID, entitlements.ModuleFinance, "operator:tester")
	if !errors.Is(err, entitlements.ErrModuleNotInPlan) {
		t.Fatalf("enable finance on lite error = %v, want ErrModuleNotInPlan", err)
	}
	if mustEnabled(t, store, orgID, entitlements.ModuleFinance) {
		t.Fatal("finance was enabled despite ErrModuleNotInPlan")
	}
	var audits int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity.iam_audit
		WHERE org_id=$1 AND action='module.enabled' AND target_id='finance'`, orgID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 0 {
		t.Fatalf("module.enabled audit rows for refused finance = %d, want 0", audits)
	}

	if err := store.Enable(ctx, orgID, entitlements.ModuleInventory, "operator:tester"); err != nil {
		t.Fatalf("enable inventory on lite: %v", err)
	}
}

func TestUpgradeDoesNotEnableModules(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := testutil.OrgID
	createLitePlan(t, store)
	if _, err := store.SetSubscription(ctx, orgID, "lite", entitlements.SubscriptionActive, "operator:tester", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetSubscription(ctx, orgID, "pilot", entitlements.SubscriptionActive, "operator:tester", "upgrade"); err != nil {
		t.Fatal(err)
	}
	for _, module := range []entitlements.Module{entitlements.ModuleFinance, entitlements.ModulePeople} {
		if mustEnabled(t, store, orgID, module) {
			t.Fatalf("%s was enabled by an upgrade; upgrades must not enable modules", module)
		}
	}
}

func TestSetSubscriptionRejectsInactiveOrUnknownPlans(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := testutil.OrgID

	if _, err := store.SetSubscription(ctx, orgID, "no-such-plan", entitlements.SubscriptionActive, "operator:tester", ""); !errors.Is(err, entitlements.ErrPlanNotFound) {
		t.Fatalf("unknown plan error = %v, want ErrPlanNotFound", err)
	}

	if _, err := store.UpsertPlan(ctx, entitlements.Plan{
		Key: "retired", NameFa: "بازنشسته", NameEn: "Retired",
		Modules: []entitlements.Module{entitlements.ModuleInventory}, Active: false,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetSubscription(ctx, orgID, "retired", entitlements.SubscriptionActive, "operator:tester", ""); !errors.Is(err, entitlements.ErrInvalidPlan) {
		t.Fatalf("inactive plan error = %v, want ErrInvalidPlan", err)
	}
	if _, err := store.SetSubscription(ctx, orgID, "pilot", "cancelled", "operator:tester", ""); !errors.Is(err, entitlements.ErrInvalidSubscription) {
		t.Fatalf("bad status error = %v, want ErrInvalidSubscription", err)
	}

	subscription, err := store.GetSubscription(ctx, orgID)
	if err != nil || subscription == nil || subscription.PlanKey != "pilot" {
		t.Fatalf("subscription after rejected changes = %+v, %v; want still pilot", subscription, err)
	}
}

func TestPlanCatalogRoundTripsLimitsAndModules(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()
	seats := int64(7)
	storage := int64(1) << 40
	stored, err := store.UpsertPlan(ctx, entitlements.Plan{
		Key:     "growth",
		NameFa:  "رشد",
		NameEn:  "Growth",
		Modules: []entitlements.Module{entitlements.ModuleInventory, entitlements.ModulePeople},
		Limits:  entitlements.Limits{Seats: &seats, StorageBytes: &storage},
		Active:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.GetPlan(ctx, "growth")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got.Modules) != "[inventory people]" || got.Limits.Seats == nil || *got.Limits.Seats != 7 {
		t.Fatalf("plan round trip = %+v", got)
	}
	if got.Limits.ActiveItems != nil || got.Limits.ExpensesPerMonth != nil || got.Limits.StorageBytes == nil || *got.Limits.StorageBytes != storage {
		t.Fatalf("plan limits round trip = %+v", got.Limits)
	}
	if stored.Key != got.Key {
		t.Fatalf("upsert returned %q, get returned %q", stored.Key, got.Key)
	}

	plans, err := store.ListPlans(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 {
		t.Fatalf("ListPlans = %d plans, want pilot and growth", len(plans))
	}

	if _, err := store.GetPlan(ctx, "missing"); !errors.Is(err, entitlements.ErrPlanNotFound) {
		t.Fatalf("GetPlan(missing) error = %v, want ErrPlanNotFound", err)
	}
}

// TestSubscriptionIsInvisibleAcrossOrganizations runs the policy as a non-owner
// role. The test connection may be a superuser, which bypasses row-level
// security, so the check switches to a role the policy applies to. The role is
// created, granted and used inside one transaction on one connection; the
// rollback removes it, so nothing persists and no cleanup is needed.
func TestSubscriptionIsInvisibleAcrossOrganizations(t *testing.T) {
	db, _ := openEntitlementStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()

	role := "falak_plan_it_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	for _, statement := range []string{
		fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA entitlements TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT ON entitlements.org_subscriptions TO "%s"`, role),
		fmt.Sprintf(`SET LOCAL ROLE "%s"`, role),
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}

	orgA := testutil.OrgID
	orgB := uuid.New()
	for _, tc := range []struct {
		name string
		org  uuid.UUID
		want int
	}{{"organization A sees its subscription", orgA, 1}, {"organization B sees no subscription of A", orgB, 0}} {
		if _, err := tx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, tc.org.String()); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM entitlements.org_subscriptions`).Scan(&count); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if count != tc.want {
			t.Fatalf("%s: rows = %d, want %d", tc.name, count, tc.want)
		}
	}
}

// latestSubscriptionEvent returns the newest falak.subscription.changed outbox
// envelope.
func latestSubscriptionEvent(t *testing.T, db *sql.DB) messagebus.Envelope {
	t.Helper()
	var raw string
	if err := db.QueryRow(`SELECT envelope::text FROM public.outbox_events
		WHERE subject = $1 ORDER BY id DESC LIMIT 1`, entitlements.SubjectSubscriptionChanged).Scan(&raw); err != nil {
		t.Fatalf("read subscription outbox event: %v", err)
	}
	env, err := messagebus.UnmarshalEnvelope([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return env
}

// An organization with no subscription has no plan, so no module can be enabled
// for it. Provisioning is the step that assigns the first subscription.
func TestEnableWithoutSubscriptionIsRefused(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := uuid.New()

	err := store.Enable(ctx, orgID, entitlements.ModuleInventory, "operator:tester")
	if !errors.Is(err, entitlements.ErrNoSubscription) {
		t.Fatalf("enable for an organization without a subscription error = %v, want ErrNoSubscription", err)
	}
	if enabled := mustEnabled(t, store, orgID, entitlements.ModuleInventory); enabled {
		t.Fatal("inventory was enabled without a subscription")
	}
	var rows int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM entitlements.org_modules WHERE org_id=$1`, orgID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 0 {
		t.Fatalf("org_modules rows = %d after a refused enable, want 0", rows)
	}
}

func TestSessionPlanNamesTheSubscribedPlan(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()

	plan, err := store.SessionPlan(ctx, testutil.OrgID)
	if err != nil {
		t.Fatal(err)
	}
	if plan == nil || plan.Key != "pilot" || plan.NameEn != "Pilot" || plan.NameFa != "آزمایشی" {
		t.Fatalf("session plan = %+v, want pilot with its Persian and English names", plan)
	}

	stranger, err := store.SessionPlan(ctx, uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if stranger != nil {
		t.Fatalf("session plan for an organization without a subscription = %+v, want nil", stranger)
	}
}

func TestListSubscriptionsReturnsEveryOrganization(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()
	createLitePlan(t, store)
	other := uuid.New()
	if _, err := store.SetSubscription(ctx, other, "lite", entitlements.SubscriptionTrial, "operator:tester", "trial"); err != nil {
		t.Fatal(err)
	}

	subscriptions, err := store.ListSubscriptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := map[uuid.UUID]string{}
	for _, subscription := range subscriptions {
		found[subscription.OrgID] = subscription.PlanKey + "/" + subscription.Status
	}
	if found[testutil.OrgID] != "pilot/active" {
		t.Fatalf("default organization subscription = %q, want pilot/active in %v", found[testutil.OrgID], subscriptions)
	}
	if found[other] != "lite/trial" {
		t.Fatalf("new organization subscription = %q, want lite/trial", found[other])
	}
}
