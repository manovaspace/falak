package entitlements_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestLimitsOverridesAndEffectiveResolution(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := uuid.New()

	// 1. Create a plan with specific limits and subscribe orgID
	planKey := "metered-test"
	planSeats := int64(10)
	planItems := int64(500)
	planExpenses := int64(100)
	planStorage := int64(1024 * 1024)
	if _, err := store.UpsertPlan(ctx, entitlements.Plan{
		Key:     planKey,
		NameFa:  "طرح محدود",
		NameEn:  "Metered Plan",
		Modules: []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance},
		Limits: entitlements.Limits{
			Seats:            &planSeats,
			ActiveItems:      &planItems,
			ExpensesPerMonth: &planExpenses,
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
	// Plan value remains for untouched expenses per month and storage bytes
	if effective.ExpensesPerMonth == nil || *effective.ExpensesPerMonth != planExpenses {
		t.Fatalf("effective expenses = %v, want plan %d", effective.ExpensesPerMonth, planExpenses)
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

// fixedUsage counts a meter at a value the test sets.
func fixedUsage(value int64) planlimits.Usage {
	return func(context.Context, planlimits.Querier, uuid.UUID) (int64, error) {
		return value, nil
	}
}

// forbiddenUsage fails the test if the limit check counts a meter it should not.
func forbiddenUsage(t *testing.T) planlimits.Usage {
	return func(context.Context, planlimits.Querier, uuid.UUID) (int64, error) {
		t.Error("usage was counted for a meter the plan leaves unlimited")
		return 0, nil
	}
}

// admitInTx runs AdmitTx in its own transaction, as a module write does.
func admitInTx(t *testing.T, db *sql.DB, store *entitlements.PostgresStore, orgID uuid.UUID, meter planlimits.Meter, usage planlimits.Usage) error {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), orgID)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := store.AdmitTx(ctx, tx, orgID, meter, 1, usage); err != nil {
		return err
	}
	return tx.Commit()
}

func TestAdmitTxAdmitsAnOrganizationWithoutASubscription(t *testing.T) {
	db, store := openEntitlementStore(t)
	stranger := uuid.New()
	if err := admitInTx(t, db, store, stranger, planlimits.MeterActiveItems, forbiddenUsage(t)); err != nil {
		t.Fatalf("organization without a plan refused: %v", err)
	}
}

func TestAdmitTxAdmitsUnderTheLimitAndRefusesAtIt(t *testing.T) {
	db, store := openEntitlementStore(t)
	testutil.CapPlan(t, db, entitlements.Limits{ActiveItems: testutil.Int64(2)})

	if err := admitInTx(t, db, store, testutil.OrgID, planlimits.MeterActiveItems, fixedUsage(1)); err != nil {
		t.Fatalf("used 1 of 2 plus 1 refused: %v", err)
	}
	err := admitInTx(t, db, store, testutil.OrgID, planlimits.MeterActiveItems, fixedUsage(2))
	var limit *planlimits.LimitError
	if !errors.As(err, &limit) || limit.Meter != planlimits.MeterActiveItems || limit.Limit != 2 || limit.Used != 2 {
		t.Fatalf("used 2 of 2 plus 1 = %v, want a refusal for active_items at 2 of 2", err)
	}
}

func TestAdmitTxLeavesAnUnlimitedMeterUncounted(t *testing.T) {
	db, store := openEntitlementStore(t)
	testutil.CapPlan(t, db, entitlements.Limits{Seats: testutil.Int64(1)})

	if err := admitInTx(t, db, store, testutil.OrgID, planlimits.MeterActiveItems, forbiddenUsage(t)); err != nil {
		t.Fatalf("unlimited active_items refused: %v", err)
	}
}

func TestAdmitWithoutATransactionRefusesAtTheLimit(t *testing.T) {
	db, store := openEntitlementStore(t)
	testutil.CapPlan(t, db, entitlements.Limits{StorageBytes: testutil.Int64(100)})
	ctx := context.Background()

	if err := store.Admit(ctx, testutil.OrgID, planlimits.MeterStorageBytes, 40, fixedUsage(60)); err != nil {
		t.Fatalf("60 used plus 40 of 100 refused: %v", err)
	}
	err := store.Admit(ctx, testutil.OrgID, planlimits.MeterStorageBytes, 41, fixedUsage(60))
	var limit *planlimits.LimitError
	if !errors.As(err, &limit) || limit.Limit != 100 || limit.Used != 60 {
		t.Fatalf("60 used plus 41 of 100 = %v, want a storage refusal", err)
	}
}

func TestLimitChecksFailClosedWithoutAUsageCounter(t *testing.T) {
	db, store := openEntitlementStore(t)
	testutil.CapPlan(t, db, entitlements.Limits{ActiveItems: testutil.Int64(1)})

	if err := admitInTx(t, db, store, testutil.OrgID, planlimits.MeterActiveItems, nil); !errors.Is(err, planlimits.ErrNoUsage) {
		t.Fatalf("AdmitTx without a counter = %v, want ErrNoUsage", err)
	}
	if err := store.Admit(context.Background(), testutil.OrgID, planlimits.MeterActiveItems, 1, nil); !errors.Is(err, planlimits.ErrNoUsage) {
		t.Fatalf("Admit without a counter = %v, want ErrNoUsage", err)
	}
}

// Concurrent checked writes of one organization admit exactly the places left
// under the limit: the subscription lock serializes them, and each write counts
// the rows the earlier ones committed.
func TestConcurrentAdmitTxAdmitsExactlyTheRemainingPlaces(t *testing.T) {
	db, store := openEntitlementStore(t)
	const (
		limit      = 5
		existing   = 2
		concurrent = 12
	)
	testutil.CapPlan(t, db, entitlements.Limits{ActiveItems: testutil.Int64(limit)})
	if _, err := db.Exec(`CREATE TABLE limit_probe (org_id uuid NOT NULL, id bigserial PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO limit_probe (org_id) SELECT $1 FROM generate_series(1, $2)`, testutil.OrgID, existing); err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(concurrent + 4)

	usage := func(ctx context.Context, q planlimits.Querier, orgID uuid.UUID) (int64, error) {
		var count int64
		err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM limit_probe WHERE org_id = $1`, orgID).Scan(&count)
		return count, err
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	var (
		wg       sync.WaitGroup
		admitted atomic.Int64
		refused  atomic.Int64
		start    = make(chan struct{})
		failures = make(chan error, concurrent)
	)
	for range concurrent {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			tx, err := database.BeginTx(ctx, db, nil)
			if err != nil {
				failures <- err
				return
			}
			defer func() { _ = tx.Rollback() }()
			err = store.AdmitTx(ctx, tx, testutil.OrgID, planlimits.MeterActiveItems, 1, usage)
			var limitErr *planlimits.LimitError
			switch {
			case errors.As(err, &limitErr):
				refused.Add(1)
				return
			case err != nil:
				failures <- err
				return
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO limit_probe (org_id) VALUES ($1)`, testutil.OrgID); err != nil {
				failures <- err
				return
			}
			if err := tx.Commit(); err != nil {
				failures <- err
				return
			}
			admitted.Add(1)
		}()
	}
	close(start)
	wg.Wait()
	close(failures)
	for err := range failures {
		t.Fatalf("concurrent admit: %v", err)
	}

	want := int64(limit - existing)
	if admitted.Load() != want || refused.Load() != concurrent-want {
		t.Fatalf("admitted %d and refused %d, want %d admitted and %d refused", admitted.Load(), refused.Load(), want, concurrent-want)
	}
	var stored int64
	if err := db.QueryRow(`SELECT COUNT(*) FROM limit_probe WHERE org_id = $1`, testutil.OrgID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != limit {
		t.Fatalf("rows after the race = %d, want exactly the limit %d", stored, limit)
	}
}

func TestPlanStatusReportsUsageAboveALoweredLimit(t *testing.T) {
	db, store := openEntitlementStore(t)
	testutil.CapPlan(t, db, entitlements.Limits{ActiveItems: testutil.Int64(1)})
	ctx := context.Background()

	usages := planlimits.Usages{
		planlimits.MeterSeats:            fixedUsage(4),
		planlimits.MeterActiveItems:      fixedUsage(3),
		planlimits.MeterExpensesPerMonth: fixedUsage(0),
		planlimits.MeterStorageBytes:     fixedUsage(0),
	}
	status, err := store.PlanStatus(ctx, testutil.OrgID, usages)
	if err != nil {
		t.Fatal(err)
	}
	if status.Plan == nil || status.Plan.Key != "capped" || status.Plan.NameEn != "Capped" || status.Plan.NameFa != "محدود" {
		t.Fatalf("plan = %+v, want capped with its names", status.Plan)
	}
	want := []entitlements.MeterStatus{
		{Meter: planlimits.MeterSeats, Limit: nil, Used: 4},
		{Meter: planlimits.MeterActiveItems, Limit: testutil.Int64(1), Used: 3},
		{Meter: planlimits.MeterExpensesPerMonth, Limit: nil, Used: 0},
		{Meter: planlimits.MeterStorageBytes, Limit: nil, Used: 0},
	}
	if len(status.Meters) != len(want) {
		t.Fatalf("meters = %+v, want %d meters", status.Meters, len(want))
	}
	for index, meter := range want {
		got := status.Meters[index]
		if got.Meter != meter.Meter || got.Used != meter.Used || (got.Limit == nil) != (meter.Limit == nil) || (got.Limit != nil && *got.Limit != *meter.Limit) {
			t.Fatalf("meter %d = %+v, want %+v", index, got, meter)
		}
	}
}

func TestPlanStatusWithoutASubscriptionIsUnlimited(t *testing.T) {
	_, store := openEntitlementStore(t)
	status, err := store.PlanStatus(context.Background(), uuid.New(), planlimits.Usages{
		planlimits.MeterSeats:            fixedUsage(0),
		planlimits.MeterActiveItems:      fixedUsage(0),
		planlimits.MeterExpensesPerMonth: fixedUsage(0),
		planlimits.MeterStorageBytes:     fixedUsage(0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if status.Plan != nil {
		t.Fatalf("plan = %+v, want nil without a subscription", status.Plan)
	}
	for _, meter := range status.Meters {
		if meter.Limit != nil {
			t.Fatalf("meter %s limit = %d, want unlimited without a subscription", meter.Meter, *meter.Limit)
		}
	}
}

func TestPlanStatusRequiresACounterForEveryMeter(t *testing.T) {
	_, store := openEntitlementStore(t)
	_, err := store.PlanStatus(context.Background(), testutil.OrgID, planlimits.Usages{
		planlimits.MeterSeats: fixedUsage(0),
	})
	if !errors.Is(err, planlimits.ErrNoUsage) {
		t.Fatalf("plan status without every counter = %v, want ErrNoUsage", err)
	}
}

func TestAdmitTxHonoursARaisedOverride(t *testing.T) {
	db, store := openEntitlementStore(t)
	testutil.CapPlan(t, db, entitlements.Limits{Seats: testutil.Int64(2)})
	if _, err := store.SetLimitOverrides(context.Background(), testutil.OrgID, entitlements.Limits{Seats: testutil.Int64(5)}, "staff:test-admin", "raise seats"); err != nil {
		t.Fatalf("set limit overrides: %v", err)
	}

	if err := admitInTx(t, db, store, testutil.OrgID, planlimits.MeterSeats, fixedUsage(2)); err != nil {
		t.Fatalf("used 2 of an overridden 5 plus 1 refused: %v", err)
	}
}

func TestAdmitTxHonoursALoweredOverride(t *testing.T) {
	db, store := openEntitlementStore(t)
	testutil.CapPlan(t, db, entitlements.Limits{ActiveItems: testutil.Int64(10)})
	if _, err := store.SetLimitOverrides(context.Background(), testutil.OrgID, entitlements.Limits{ActiveItems: testutil.Int64(1)}, "staff:test-admin", "lower active items"); err != nil {
		t.Fatalf("set limit overrides: %v", err)
	}

	err := admitInTx(t, db, store, testutil.OrgID, planlimits.MeterActiveItems, fixedUsage(1))
	var limit *planlimits.LimitError
	if !errors.As(err, &limit) || limit.Meter != planlimits.MeterActiveItems || limit.Limit != 1 || limit.Used != 1 {
		t.Fatalf("used 1 of an overridden 1 plus 1 = %v, want a refusal for active_items at 1 of 1", err)
	}
}

func TestPlanStatusReportsTheOverrideAsTheLimit(t *testing.T) {
	db, store := openEntitlementStore(t)
	testutil.CapPlan(t, db, entitlements.Limits{Seats: testutil.Int64(10), ActiveItems: testutil.Int64(20)})
	ctx := context.Background()
	if _, err := store.SetLimitOverrides(ctx, testutil.OrgID, entitlements.Limits{Seats: testutil.Int64(3)}, "staff:test-admin", "lower seats"); err != nil {
		t.Fatalf("set limit overrides: %v", err)
	}

	status, err := store.PlanStatus(ctx, testutil.OrgID, planlimits.Usages{
		planlimits.MeterSeats:            fixedUsage(0),
		planlimits.MeterActiveItems:      fixedUsage(0),
		planlimits.MeterExpensesPerMonth: fixedUsage(0),
		planlimits.MeterStorageBytes:     fixedUsage(0),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []entitlements.MeterStatus{
		{Meter: planlimits.MeterSeats, Limit: testutil.Int64(3), Used: 0},
		{Meter: planlimits.MeterActiveItems, Limit: testutil.Int64(20), Used: 0},
		{Meter: planlimits.MeterExpensesPerMonth, Limit: nil, Used: 0},
		{Meter: planlimits.MeterStorageBytes, Limit: nil, Used: 0},
	}
	if len(status.Meters) != len(want) {
		t.Fatalf("meters = %+v, want %d meters", status.Meters, len(want))
	}
	for index, meter := range want {
		got := status.Meters[index]
		if got.Meter != meter.Meter || got.Used != meter.Used || (got.Limit == nil) != (meter.Limit == nil) || (got.Limit != nil && *got.Limit != *meter.Limit) {
			t.Fatalf("meter %d = %+v, want %+v", index, got, meter)
		}
	}
}
