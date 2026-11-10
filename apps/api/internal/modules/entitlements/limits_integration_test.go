package entitlements_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
)

func TestLimitsOverridesAndEffectiveResolution(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := uuid.New()

	// 1. Create a plan with specific limits and subscribe orgID
	planKey := "metered-test"
	planSeats := int64(10)
	planItems := int64(500)
	planReceipts := int64(100)
	planStorage := int64(1024 * 1024)
	if _, err := store.UpsertPlan(ctx, entitlements.Plan{
		Key:     planKey,
		NameFa:  "طرح محدود",
		NameEn:  "Metered Plan",
		Modules: []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance},
		Limits: entitlements.Limits{
			Seats:            &planSeats,
			ActiveItems:      &planItems,
			ReceiptsPerMonth: &planReceipts,
			StorageBytes:     &planStorage,
		},
		Active: true,
	}); err != nil {
		t.Fatalf("upsert test plan: %v", err)
	}

	if _, err := store.SetSubscription(ctx, orgID, planKey, "active", "test", "initial setup"); err != nil {
		t.Fatalf("set subscription: %v", err)
	}

	// 2. Initial EffectiveLimits matches plan
	effective, err := store.EffectiveLimits(ctx, orgID)
	if err != nil {
		t.Fatalf("effective limits before override: %v", err)
	}
	if effective.Seats == nil || *effective.Seats != planSeats {
		t.Fatalf("effective seats = %v, want %d", effective.Seats, planSeats)
	}

	// 3. Set limit overrides: override beats plan
	overrideSeats := int64(25)
	overrideItems := int64(1000)
	overrides, err := store.SetLimitOverrides(ctx, orgID, entitlements.Limits{
		Seats:       &overrideSeats,
		ActiveItems: &overrideItems,
	}, "staff:test-admin", "customer requested more seats")
	if err != nil {
		t.Fatalf("set limit overrides: %v", err)
	}
	if overrides.Limits.Seats == nil || *overrides.Limits.Seats != overrideSeats {
		t.Fatalf("overrides seats = %v, want %d", overrides.Limits.Seats, overrideSeats)
	}

	effective, err = store.EffectiveLimits(ctx, orgID)
	if err != nil {
		t.Fatalf("effective limits after override: %v", err)
	}
	// Override beats plan for seats and active items
	if effective.Seats == nil || *effective.Seats != overrideSeats {
		t.Fatalf("effective seats = %v, want override %d", effective.Seats, overrideSeats)
	}
	if effective.ActiveItems == nil || *effective.ActiveItems != overrideItems {
		t.Fatalf("effective active items = %v, want override %d", effective.ActiveItems, overrideItems)
	}
	// Plan value remains for untouched receipts per month and storage bytes
	if effective.ReceiptsPerMonth == nil || *effective.ReceiptsPerMonth != planReceipts {
		t.Fatalf("effective receipts = %v, want plan %d", effective.ReceiptsPerMonth, planReceipts)
	}

	// 4. Verify audit row has actor, reason, before, after
	var (
		actorSubject string
		action       string
		targetType   string
		targetID     string
		beforeJSON   []byte
		afterJSON    []byte
		reason       string
	)
	if err := db.QueryRowContext(ctx, `
		SELECT actor_subject, action, target_type, target_id, before, after, reason
		FROM identity.iam_audit
		WHERE org_id = $1 AND action = 'limits.overridden'
		ORDER BY created_at DESC LIMIT 1`, orgID).Scan(
		&actorSubject, &action, &targetType, &targetID, &beforeJSON, &afterJSON, &reason,
	); err != nil {
		t.Fatalf("query audit row: %v", err)
	}
	if actorSubject != "staff:test-admin" {
		t.Fatalf("audit actor = %q, want 'staff:test-admin'", actorSubject)
	}
	if reason != "customer requested more seats" {
		t.Fatalf("audit reason = %q, want 'customer requested more seats'", reason)
	}
	var afterMap map[string]any
	if err := json.Unmarshal(afterJSON, &afterMap); err != nil {
		t.Fatalf("unmarshal audit after: %v", err)
	}
	if afterSeats, ok := afterMap["seats"].(float64); !ok || int64(afterSeats) != overrideSeats {
		t.Fatalf("audit after seats = %v, want %d", afterMap["seats"], overrideSeats)
	}

	// 5. Setting all null clears the override
	cleared, err := store.SetLimitOverrides(ctx, orgID, entitlements.Limits{}, "staff:test-admin", "resetting to plan limits")
	if err != nil {
		t.Fatalf("clear limit overrides: %v", err)
	}
	if cleared.Limits.Seats != nil || cleared.Limits.ActiveItems != nil {
		t.Fatalf("cleared limits not nil: %+v", cleared.Limits)
	}

	effective, err = store.EffectiveLimits(ctx, orgID)
	if err != nil {
		t.Fatalf("effective limits after clear: %v", err)
	}
	if effective.Seats == nil || *effective.Seats != planSeats {
		t.Fatalf("effective seats = %v, want plan %d after clear", effective.Seats, planSeats)
	}
}
