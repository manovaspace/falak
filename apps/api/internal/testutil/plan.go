package testutil

import (
	"context"
	"database/sql"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
)

// CapPlan subscribes the test organization to a plan whose limits the caller
// sets, so a limit test runs against a known cap. Every module stays in the
// plan, so the change switches no module off. Each test has its own database,
// so the plan key is never shared between tests.
func CapPlan(t testing.TB, db *sql.DB, limits entitlements.Limits) {
	t.Helper()
	store := entitlements.NewPostgresStore(db)
	ctx := context.Background()
	if _, err := store.UpsertPlan(ctx, entitlements.Plan{
		Key:    "capped",
		NameFa: "محدود",
		NameEn: "Capped",
		Modules: []entitlements.Module{
			entitlements.ModuleInventory, entitlements.ModuleFinance, entitlements.ModulePeople, entitlements.ModuleSales,
		},
		Limits: limits,
		Active: true,
	}); err != nil {
		t.Fatalf("upsert capped plan: %v", err)
	}
	if _, err := store.SetSubscription(ctx, OrgID, "capped", entitlements.SubscriptionActive, "operator:test", "limits test"); err != nil {
		t.Fatalf("subscribe organization to capped plan: %v", err)
	}
}

// Int64 returns a pointer to value, for the optional plan limits.
func Int64(value int64) *int64 { return &value }
