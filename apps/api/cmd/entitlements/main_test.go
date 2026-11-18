package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

func TestCommandRoundTrip(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	store := entitlements.NewPostgresStore(db)
	orgID := testutil.OrgID.String()
	ctx := context.Background()

	var out bytes.Buffer
	if err := runCommand(ctx, store, "disable", orgID, "inventory", &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := runCommand(ctx, store, "list", orgID, "inventory", &out); err != nil {
		t.Fatal(err)
	}
	if line := out.String(); !strings.Contains(line, "\tinventory\tfalse") {
		t.Fatalf("list after disable = %q, want one disabled inventory row", line)
	}

	out.Reset()
	if err := runCommand(ctx, store, "enable", orgID, "inventory", &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := runCommand(ctx, store, "enable", orgID, "inventory", &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := runCommand(ctx, store, "list", orgID, "inventory", &out); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(out.String()), "\n"); len(lines) != 1 || !strings.Contains(lines[0], "\tinventory\ttrue") {
		t.Fatalf("list after enable = %q, want one enabled inventory row", out.String())
	}

	out.Reset()
	if err := runCommand(ctx, store, "list", orgID, "", &out); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(out.String()), "\n"); len(lines) != 2 {
		t.Fatalf("list rows = %d, want one per module: %q", len(lines), out.String())
	}
}

// TestCommandRecordsOperatorActor proves the command names the unix operator in
// the audit row, because the command is not an HTTP request with a subject.
func TestCommandRecordsOperatorActor(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	store := entitlements.NewPostgresStore(db)
	ctx := context.Background()
	orgID := testutil.OrgID

	var out bytes.Buffer
	if err := runCommand(ctx, store, "disable", orgID.String(), "finance", &out); err != nil {
		t.Fatal(err)
	}
	var actor string
	if err := db.QueryRow(`SELECT actor_subject FROM identity.iam_audit WHERE org_id=$1 AND action='module.disabled' AND target_id='finance'`, orgID).Scan(&actor); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(actor, "operator:") || actor == "operator:" {
		t.Fatalf("module audit actor = %q, want operator:<unix user>", actor)
	}
}

func TestCommandUnknownModuleListsValidModules(t *testing.T) {
	err := runCommand(context.Background(), nil, "enable", testutil.OrgID.String(), "reports", &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "valid modules: inventory, finance") {
		t.Fatalf("error = %v, want the valid module list", err)
	}
}

func TestCommandRequiresOrganizationAndModule(t *testing.T) {
	if err := runCommand(context.Background(), nil, "enable", "", "inventory", &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "--org") {
		t.Fatalf("missing org error = %v", err)
	}
	if err := runCommand(context.Background(), nil, "disable", testutil.OrgID.String(), "", &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "--module") {
		t.Fatalf("missing module error = %v", err)
	}
}

// fakeStore records the plan and subscription calls the command makes.
type fakeStore struct {
	enableErr     error
	plans         []entitlements.Plan
	upserted      []entitlements.Plan
	subscriptions []entitlements.Subscription
	setCalls      []setCall
	setErr        error
}

type setCall struct {
	orgID                  uuid.UUID
	planKey, status, actor string
	reason                 string
}

func (f *fakeStore) Enable(_ context.Context, _ uuid.UUID, _ entitlements.Module, _ string) error {
	return f.enableErr
}

func (f *fakeStore) Disable(context.Context, uuid.UUID, entitlements.Module, string) error {
	return nil
}

func (f *fakeStore) List(context.Context, *uuid.UUID, *entitlements.Module) ([]entitlements.Record, error) {
	return nil, nil
}

func (f *fakeStore) ListPlans(context.Context) ([]entitlements.Plan, error) {
	return f.plans, nil
}

func (f *fakeStore) UpsertPlan(_ context.Context, plan entitlements.Plan) (entitlements.Plan, error) {
	f.upserted = append(f.upserted, plan)
	return plan, nil
}

func (f *fakeStore) ListSubscriptions(context.Context) ([]entitlements.Subscription, error) {
	return f.subscriptions, nil
}

func (f *fakeStore) SetSubscription(_ context.Context, orgID uuid.UUID, planKey, status, actor, reason string) (entitlements.Subscription, error) {
	f.setCalls = append(f.setCalls, setCall{orgID: orgID, planKey: planKey, status: status, actor: actor, reason: reason})
	if f.setErr != nil {
		return entitlements.Subscription{}, f.setErr
	}
	return entitlements.Subscription{OrgID: orgID, PlanKey: planKey, Status: status, Reason: reason}, nil
}

// runArgs parses and dispatches one command line against the fake store, the
// way run does after the database is open.
func runArgs(t *testing.T, store operatorStore, args ...string) (string, error) {
	t.Helper()
	name, opts, err := parseArgs(args)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	err = dispatch(context.Background(), store, name, opts, &out)
	return out.String(), err
}

func TestParseArgsRejectsFlagsOfAnotherCommand(t *testing.T) {
	_, _, err := parseArgs([]string{"enable", "--org", testutil.OrgID.String(), "--module", "inventory", "--reason", "x"})
	if err == nil || !strings.Contains(err.Error(), "does not take --reason") {
		t.Fatalf("error = %v, want enable to refuse --reason", err)
	}
	if _, _, err := parseArgs([]string{"plan", "list", "--key", "lite"}); err == nil || !strings.Contains(err.Error(), "does not take --key") {
		t.Fatalf("plan list error = %v, want it to refuse --key", err)
	}
}

func TestParseArgsNamesTheGroupSubcommands(t *testing.T) {
	if _, _, err := parseArgs([]string{"plan"}); err == nil || !strings.Contains(err.Error(), "needs a subcommand") {
		t.Fatalf("bare plan error = %v, want a subcommand error", err)
	}
	if _, _, err := parseArgs([]string{"subscription", "drop"}); err == nil || !strings.Contains(err.Error(), `unknown command "subscription drop"`) {
		t.Fatalf("subscription drop error = %v, want an unknown command error", err)
	}
	if _, _, err := parseArgs([]string{"plan", "list", "extra"}); err == nil || !strings.Contains(err.Error(), `unexpected argument "extra"`) {
		t.Fatalf("stray argument error = %v", err)
	}
	name, _, err := parseArgs([]string{"subscription", "list", "--org", testutil.OrgID.String()})
	if err != nil || name != "subscription list" {
		t.Fatalf("parseArgs(subscription list) = %q, %v", name, err)
	}
}

func TestPlanListPrintsEveryLimitWithADashForUnlimited(t *testing.T) {
	seats := int64(5)
	store := &fakeStore{plans: []entitlements.Plan{
		{Key: "pilot", NameEn: "Pilot", Modules: []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance, entitlements.ModulePeople}, Active: true},
		{Key: "lite", NameEn: "Lite", Modules: []entitlements.Module{entitlements.ModuleInventory}, Limits: entitlements.Limits{Seats: &seats}, Active: true},
	}}
	out, err := runArgs(t, store, "plan", "list")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Fatalf("plan list lines = %d, want header and two plans: %q", len(lines), out)
	}
	wantHeader := []string{"key", "name_en", "modules", "limit_seats", "limit_active_items", "limit_expenses_per_month", "limit_storage_bytes", "active"}
	if got := strings.Fields(lines[0]); strings.Join(got, ",") != strings.Join(wantHeader, ",") {
		t.Fatalf("header = %v, want %v", got, wantHeader)
	}
	if got := strings.Fields(lines[1]); strings.Join(got, " ") != "pilot Pilot inventory,finance,people - - - - true" {
		t.Fatalf("pilot row = %v", got)
	}
	if got := strings.Fields(lines[2]); strings.Join(got, " ") != "lite Lite inventory 5 - - - true" {
		t.Fatalf("lite row = %v", got)
	}
}

func TestPlanSetStoresEveryFlag(t *testing.T) {
	store := &fakeStore{}
	_, err := runArgs(t, store, "plan", "set", "--key", "lite", "--name-fa", "سبک", "--name-en", "Lite",
		"--modules", "inventory,finance", "--limit-seats", "5", "--limit-active-items", "100",
		"--limit-expenses-per-month", "50", "--limit-storage-bytes", "1024", "--inactive")
	if err != nil {
		t.Fatal(err)
	}
	if len(store.upserted) != 1 {
		t.Fatalf("upserts = %d, want 1", len(store.upserted))
	}
	plan := store.upserted[0]
	if plan.Key != "lite" || plan.NameFa != "سبک" || plan.NameEn != "Lite" || plan.Active {
		t.Fatalf("plan = %+v, want lite with both names and inactive", plan)
	}
	if len(plan.Modules) != 2 || plan.Modules[0] != entitlements.ModuleInventory || plan.Modules[1] != entitlements.ModuleFinance {
		t.Fatalf("modules = %v, want [inventory finance]", plan.Modules)
	}
	if plan.Limits.Seats == nil || *plan.Limits.Seats != 5 || *plan.Limits.ActiveItems != 100 ||
		*plan.Limits.ExpensesPerMonth != 50 || *plan.Limits.StorageBytes != 1024 {
		t.Fatalf("limits = %+v, want 5/100/50/1024", plan.Limits)
	}
}

func TestPlanSetDefaultsToActiveAndUnlimited(t *testing.T) {
	store := &fakeStore{}
	out, err := runArgs(t, store, "plan", "set", "--key", "starter", "--name-fa", "پایه", "--name-en", "Starter", "--modules", "inventory")
	if err != nil {
		t.Fatal(err)
	}
	plan := store.upserted[0]
	if !plan.Active || plan.Limits.Seats != nil || plan.Limits.ActiveItems != nil || plan.Limits.ExpensesPerMonth != nil || plan.Limits.StorageBytes != nil {
		t.Fatalf("plan = %+v, want active and unlimited", plan)
	}
	if !strings.Contains(out, "starter") || !strings.Contains(out, "true") {
		t.Fatalf("plan set output = %q, want the stored row", out)
	}
}

func TestPlanSetValidatesFlagsBeforeStoring(t *testing.T) {
	valid := []string{"plan", "set", "--key", "lite", "--name-fa", "سبک", "--name-en", "Lite", "--modules", "inventory"}
	cases := []struct {
		name    string
		replace map[string]string
		drop    string
		want    string
	}{
		{name: "missing key", drop: "--key", want: "--key is required"},
		{name: "bad key", replace: map[string]string{"lite": "Lite Plan"}, want: "must match"},
		{name: "missing name-fa", drop: "--name-fa", want: "--name-fa is required"},
		{name: "missing name-en", drop: "--name-en", want: "--name-en is required"},
		{name: "missing modules", drop: "--modules", want: "--modules is required"},
		{name: "unknown module", replace: map[string]string{"inventory": "reports"}, want: "valid modules"},
		{name: "empty module entry", replace: map[string]string{"inventory": "inventory,"}, want: "empty entry"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string(nil), valid...)
			for i := range args {
				if replacement, ok := tc.replace[args[i]]; ok {
					args[i] = replacement
				}
			}
			if tc.drop != "" {
				for i := range args {
					if args[i] == tc.drop {
						args = append(args[:i], args[i+2:]...)
						break
					}
				}
			}
			store := &fakeStore{}
			_, err := runArgs(t, store, args...)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
			if len(store.upserted) != 0 {
				t.Fatalf("a rejected plan reached the store: %+v", store.upserted)
			}
		})
	}
}

func TestPlanSetRejectsBadLimits(t *testing.T) {
	for _, raw := range []string{"abc", "1.5", "-1"} {
		store := &fakeStore{}
		_, err := runArgs(t, store, "plan", "set", "--key", "lite", "--name-fa", "سبک", "--name-en", "Lite",
			"--modules", "inventory", "--limit-seats", raw)
		if err == nil || !strings.Contains(err.Error(), "--limit-seats") {
			t.Fatalf("limit %q error = %v, want a --limit-seats error", raw, err)
		}
		if len(store.upserted) != 0 {
			t.Fatalf("limit %q reached the store", raw)
		}
	}
}

func TestSubscriptionListFiltersByOrganization(t *testing.T) {
	other := uuid.New()
	store := &fakeStore{subscriptions: []entitlements.Subscription{
		{OrgID: testutil.OrgID, PlanKey: "pilot", Status: "active"},
		{OrgID: other, PlanKey: "lite", Status: "trial"},
	}}
	out, err := runArgs(t, store, "subscription", "list")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(out, "\n") != 3 {
		t.Fatalf("subscription list = %q, want a header and both organizations", out)
	}

	out, err = runArgs(t, store, "subscription", "list", "--org", other.String())
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[1], other.String()) || !strings.Contains(lines[1], "lite") {
		t.Fatalf("filtered subscription list = %q, want only the lite organization", out)
	}
}

func TestSubscriptionSetRecordsOperatorReasonAndDefaultsActive(t *testing.T) {
	store := &fakeStore{}
	if _, err := runArgs(t, store, "subscription", "set", "--org", testutil.OrgID.String(), "--plan", "lite", "--reason", "downgrade"); err != nil {
		t.Fatal(err)
	}
	if len(store.setCalls) != 1 {
		t.Fatalf("set calls = %d, want 1", len(store.setCalls))
	}
	call := store.setCalls[0]
	if call.orgID != testutil.OrgID || call.planKey != "lite" || call.status != entitlements.SubscriptionActive || call.reason != "downgrade" {
		t.Fatalf("set call = %+v", call)
	}
	if !strings.HasPrefix(call.actor, "operator:") || call.actor == "operator:" {
		t.Fatalf("actor = %q, want operator:<unix user>", call.actor)
	}

	if _, err := runArgs(t, store, "subscription", "set", "--org", testutil.OrgID.String(), "--plan", "lite", "--status", "trial", "--reason", "pilot ends"); err != nil {
		t.Fatal(err)
	}
	if got := store.setCalls[1].status; got != entitlements.SubscriptionTrial {
		t.Fatalf("status = %q, want trial", got)
	}
}

func TestSubscriptionSetRequiresReasonAndPlan(t *testing.T) {
	store := &fakeStore{}
	for _, args := range [][]string{
		{"subscription", "set", "--org", testutil.OrgID.String(), "--plan", "lite"},
		{"subscription", "set", "--org", testutil.OrgID.String(), "--plan", "lite", "--reason", "   "},
	} {
		if _, err := runArgs(t, store, args...); err == nil || !strings.Contains(err.Error(), "--reason is required") {
			t.Fatalf("args %v error = %v, want the reason error", args, err)
		}
	}
	if _, err := runArgs(t, store, "subscription", "set", "--org", testutil.OrgID.String(), "--reason", "x"); err == nil || !strings.Contains(err.Error(), "--plan is required") {
		t.Fatalf("missing plan error = %v", err)
	}
	if len(store.setCalls) != 0 {
		t.Fatalf("a rejected subscription reached the store: %+v", store.setCalls)
	}
}

func TestEnableNamesThePlanWhenModuleIsOutside(t *testing.T) {
	store := &fakeStore{enableErr: fmt.Errorf("%w: finance is not in plan lite", entitlements.ErrModuleNotInPlan)}
	var out bytes.Buffer
	err := runCommand(context.Background(), store, "enable", testutil.OrgID.String(), "finance", &out)
	if !errors.Is(err, entitlements.ErrModuleNotInPlan) {
		t.Fatalf("error = %v, want ErrModuleNotInPlan to stay wrapped", err)
	}
	if !strings.Contains(err.Error(), "cannot enable finance") || !strings.Contains(err.Error(), "plan lite") {
		t.Fatalf("error = %q, want the module and the plan named", err)
	}
}

func TestEnableExplainsAMissingSubscription(t *testing.T) {
	store := &fakeStore{enableErr: fmt.Errorf("%w: organization x", entitlements.ErrNoSubscription)}
	err := runCommand(context.Background(), store, "enable", testutil.OrgID.String(), "inventory", &bytes.Buffer{})
	if !errors.Is(err, entitlements.ErrNoSubscription) || !strings.Contains(err.Error(), "no subscription") {
		t.Fatalf("error = %v, want the no-subscription error", err)
	}
}

// TestPlanAndSubscriptionCommandsRoundTrip runs the new subcommands against the
// database: a plan is stored, an organization is moved to it, and enabling a
// module outside it is refused with the plan named.
func TestPlanAndSubscriptionCommandsRoundTrip(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	store := entitlements.NewPostgresStore(db)
	ctx := context.Background()
	orgID := testutil.OrgID.String()

	if _, err := runArgs(t, store, "plan", "set", "--key", "lite", "--name-fa", "سبک", "--name-en", "Lite", "--modules", "inventory"); err != nil {
		t.Fatal(err)
	}
	out, err := runArgs(t, store, "plan", "list")
	if err != nil || !strings.Contains(out, "lite") || !strings.Contains(out, "pilot") {
		t.Fatalf("plan list = %q, %v; want lite and pilot", out, err)
	}

	if _, err := runArgs(t, store, "subscription", "set", "--org", orgID, "--plan", "lite", "--reason", "round trip"); err != nil {
		t.Fatal(err)
	}
	out, err = runArgs(t, store, "subscription", "list", "--org", orgID)
	if err != nil || !strings.Contains(out, "lite") || !strings.Contains(out, "active") {
		t.Fatalf("subscription list = %q, %v; want the lite subscription", out, err)
	}

	var stdout bytes.Buffer
	err = runCommand(ctx, store, "enable", orgID, "finance", &stdout)
	if !errors.Is(err, entitlements.ErrModuleNotInPlan) || !strings.Contains(err.Error(), "plan lite") {
		t.Fatalf("enable finance on lite error = %v, want ErrModuleNotInPlan naming lite", err)
	}
	if err := runCommand(ctx, store, "enable", orgID, "inventory", &stdout); err != nil {
		t.Fatalf("enable inventory on lite: %v", err)
	}
}
