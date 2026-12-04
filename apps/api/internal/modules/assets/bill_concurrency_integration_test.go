package assets_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// waitForLockWaiters polls until n sessions of the test database wait on a lock.
func waitForLockWaiters(t *testing.T, f billFixture, n int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting >= n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("lock waiters = %d, want %d", waiting, n)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestBillConsumersSerializePerBill: while another transaction holds a bill's lock,
// the posted and the voided consumers of that bill wait for it. Otherwise the void
// can commit without seeing the drafts and links of a posted event still open.
func TestBillConsumersSerializePerBill(t *testing.T) {
	f := newBillFixture(t)
	f.db.SetMaxOpenConns(4)
	for _, name := range []string{"posted", "void"} {
		line := uuid.New()
		var env messagebus.Envelope
		run := func(context.Context) error { return nil }
		if name == "posted" {
			env = f.posted("register", line, 1, "per_unit", "1000", nil)
			run = func(ctx context.Context) error { return f.store.ApplyAssetLinePosted(ctx, env) }
		} else {
			env = f.voided(line)
			run = func(ctx context.Context) error { return f.store.ApplyAssetLineVoided(ctx, env) }
		}
		holder, err := database.BeginTx(f.ctx, f.db, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := holder.ExecContext(f.ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, assets.BillLockKey(f.org, f.expense)); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- run(f.ctx) }()
		select {
		case err := <-done:
			_ = holder.Rollback()
			t.Fatalf("%s consumer finished while the bill lock was held (err %v); it must wait", name, err)
		case <-time.After(300 * time.Millisecond):
		}
		_ = holder.Rollback()
		if err := <-done; err != nil {
			t.Fatalf("%s consumer after the lock was released: %v", name, err)
		}
	}
}

// TestConcurrentImprovementsOnOneAssetKeepBothAmounts: two bills add improvement
// links to one asset at the same time. Each waits for a row lock held by the test
// until both have inserted their link; the total must count both amounts.
func TestConcurrentImprovementsOnOneAssetKeepBothAmounts(t *testing.T) {
	f := newBillFixture(t)
	f.db.SetMaxOpenConns(6)
	cost := int64(1000)
	asset, err := f.store.CreateAsset(f.ctx, assets.Asset{
		ID: uuid.New(), ClassID: f.class, Code: "AST-9100", Name: "فریزر", SiteID: f.site,
		Ownership: assets.OwnershipOwned, AcquiredOn: "2026-10-01", Acquisition: assets.AcquisitionPurchase,
		CostMinorUnits: &cost, Quantity: 1, Status: assets.StatusInService, StatusAt: time.Now().UTC(),
	}, "u-manager", nil)
	if err != nil {
		t.Fatal(err)
	}
	// The holder takes a row lock that conflicts with an update of the asset but not
	// with the foreign key check of an inserted link, as a concurrent recomputation.
	holder, err := database.BeginTx(f.ctx, f.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := holder.ExecContext(f.ctx, `SELECT id FROM assets.assets WHERE id=$1 FOR NO KEY UPDATE`, asset.ID); err != nil {
		t.Fatal(err)
	}
	other := f
	other.expense = uuid.New()
	envs := []messagebus.Envelope{
		f.posted("improvement", uuid.New(), 1, "per_unit", "200", &asset.ID),
		other.posted("improvement", uuid.New(), 1, "per_unit", "300", &asset.ID),
	}
	stores := []billFixture{f, other}
	done := make(chan error, len(envs))
	for i, env := range envs {
		go func(i int, env messagebus.Envelope) {
			done <- stores[i].store.ApplyAssetLinePosted(f.ctx, env)
		}(i, env)
	}
	waitForLockWaiters(t, f, len(envs))
	if err := holder.Rollback(); err != nil {
		t.Fatal(err)
	}
	for range envs {
		if err := <-done; err != nil {
			t.Fatalf("improvement: %v", err)
		}
	}
	got, err := f.store.GetAsset(f.ctx, asset.ID)
	if err != nil {
		t.Fatal(err)
	}
	var cost64 int64
	if got.CostMinorUnits != nil {
		cost64 = *got.CostMinorUnits
	}
	if cost64 != 1500 {
		t.Fatalf("cost after two concurrent improvements = %d, want 1500 (both amounts)", cost64)
	}
}
