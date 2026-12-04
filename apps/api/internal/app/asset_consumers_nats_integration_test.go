package app

import (
	"context"
	"database/sql"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// assetBillNATSFixture is one site, one class and the stores of both sides of the
// asset flow on the test database. The bill is published as the finance process
// would publish it: an outbox row, then the relay.
type assetBillNATSFixture struct {
	t     *testing.T
	db    *sql.DB
	ctx   context.Context
	store *assets.PostgresStore
	fin   *expenses.PostgresStore
	site  uuid.UUID
	class uuid.UUID
}

func newAssetBillNATSFixture(t *testing.T) assetBillNATSFixture {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	site, err := structure.NewPostgresStore(db).CreateSite(ctx, structure.CreateSiteInput{Name: "asset NATS site", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("site: %v", err)
	}
	store := assets.NewPostgresStore(db)
	interval := int32(90)
	class, err := store.CreateClass(ctx, assets.Class{Name: "NATS " + uuid.NewString()[:8], DepreciationMethod: "none", IsActive: true, ServiceIntervalDays: &interval})
	if err != nil {
		t.Fatalf("class: %v", err)
	}
	identityClient := identity.NewClient(identity.NewPostgresAccessStore(db))
	return assetBillNATSFixture{t: t, db: db, ctx: ctx, store: store, fin: expenses.NewPostgresStore(db, identityClient), site: site.ID, class: class.ID}
}

// publish writes one envelope to the outbox in its own transaction, as the
// producer does at commit.
func (f assetBillNATSFixture) publish(subject string, env messagebus.Envelope) {
	f.t.Helper()
	tx, err := f.db.BeginTx(f.ctx, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := outbox.Insert(f.ctx, tx, subject, env); err != nil {
		f.t.Fatalf("outbox insert %s: %v", subject, err)
	}
	if err := tx.Commit(); err != nil {
		f.t.Fatal(err)
	}
}

// postedBill publishes finance.asset_line.posted for one per-unit register line of
// two units. Each call is a new envelope, as a re-emission is.
func (f assetBillNATSFixture) postedBill(expense, line uuid.UUID) {
	f.t.Helper()
	payload := map[string]any{
		"expense_id": expense.String(), "occurred_on": "2026-11-01", "currency_code": "IRR",
		"lines": []any{map[string]any{
			"line_id": line.String(), "kind": "register", "description": "فریزر",
			"quantity": 2, "split": "per_unit", "site_id": f.site.String(), "amount_minor_units": "600",
		}},
	}
	env, err := outbox.NewCrossModuleEnvelope(assets.SubjectAssetLinePosted, expense, testutil.OrgID, "u-manager", payload)
	if err != nil {
		f.t.Fatal(err)
	}
	f.publish(assets.SubjectAssetLinePosted, env)
}

func (f assetBillNATSFixture) openDrafts(expense uuid.UUID) int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM assets.asset_drafts
		WHERE org_id=$1 AND source_expense_id=$2 AND status='open'`, testutil.OrgID, expense).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

func (f assetBillNATSFixture) processed() int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM assets.processed_events WHERE org_id=$1`, testutil.OrgID).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

func (f assetBillNATSFixture) disposalDrafts(asset uuid.UUID) int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM expenses.expenses
		WHERE org_id=$1 AND source_type='asset_disposal' AND source_id=$2 AND type='in' AND record_status='draft'`,
		testutil.OrgID, asset).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

// waitUntil drains the outbox through the relay until cond holds or 30 seconds pass.
func waitUntil(t *testing.T, relay *outbox.Relay, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if _, err := relay.Drain(context.Background()); err != nil {
			t.Fatalf("drain outbox: %v", err)
		}
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s not reached within 30s", what)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// TestAssetBillConsumersOverNATS runs the assets consumers over a real JetStream
// server: the relay publishes a posted bill, the drafts appear once, a re-emitted
// bill adds no draft, a completed asset's disposal reaches finance as one draft
// in entry, and a restart on the same durables changes nothing. It is skipped
// without FALAK_TEST_NATS_URL.
func TestAssetBillConsumersOverNATS(t *testing.T) {
	natsURL := os.Getenv("FALAK_TEST_NATS_URL")
	if natsURL == "" {
		t.Skip("FALAK_TEST_NATS_URL is unset; point it at a JetStream server to run this test")
	}
	f := newAssetBillNATSFixture(t)
	start := func() (*outbox.Relay, func()) {
		t.Helper()
		return startAssetBillBus(t, natsURL, f, ModeAll)
	}

	expense, line := uuid.New(), uuid.New()
	relay, stop := start()
	f.postedBill(expense, line)
	waitUntil(t, relay, "two open drafts", func() bool { return f.openDrafts(expense) == 2 })
	stop()

	// Re-emission on the same durables: a new envelope for the same line.
	relay, stop = start()
	f.postedBill(expense, line)
	waitUntil(t, relay, "re-emitted bill claimed", func() bool { return f.processed() >= 2 })
	if got := f.openDrafts(expense); got != 2 {
		t.Fatalf("open drafts after re-emission = %d, want 2", got)
	}

	var draft uuid.UUID
	drafts, err := f.store.ListDrafts(f.ctx, assets.SiteScopeFilter{})
	if err != nil {
		t.Fatalf("list drafts: %v", err)
	}
	for _, d := range drafts {
		if d.SourceExpenseID == expense {
			draft = d.ID
			break
		}
	}
	if draft == uuid.Nil {
		t.Fatal("no draft for the bill")
	}
	asset, err := f.store.CompleteDraft(f.ctx, draft, assets.CompleteInput{ClassID: f.class}, "u-manager")
	if err != nil {
		t.Fatalf("complete draft: %v", err)
	}

	kind := assets.DisposalSale
	amount := int64(900)
	if _, err := f.store.DisposeAsset(f.ctx, asset.ID, assets.Mutation{Actor: "u-manager", Apply: func(a *assets.Asset) error {
		if err := assets.CheckTransition(a.Status, assets.StatusDisposed); err != nil {
			return err
		}
		a.Status = assets.StatusDisposed
		a.DisposalKind = &kind
		return nil
	}}, assets.SaleInput{AmountMinorUnits: &amount}); err != nil {
		t.Fatalf("dispose asset: %v", err)
	}
	waitUntil(t, relay, "one disposal draft in finance", func() bool { return f.disposalDrafts(asset.ID) == 1 })
	stop()

	// Restart: the disposal is not applied twice and the bill drafts stay at two.
	relay, stop = start()
	defer stop()
	_, _ = relay.Drain(context.Background())
	if got := f.disposalDrafts(asset.ID); got != 1 {
		t.Fatalf("disposal drafts after restart = %d, want 1", got)
	}
	if got := f.openDrafts(expense); got != 1 {
		t.Fatalf("open drafts after completing one = %d, want 1", got)
	}
}

// startAssetBillBus opens a fresh bus on natsURL, subscribes the asset consumers
// for mode and returns a relay over the same bus and a stop function. The stop
// function cancels the subscriptions and closes the bus before the next start, so
// two buses never bind the same durables at once.
func startAssetBillBus(t *testing.T, natsURL string, f assetBillNATSFixture, mode Mode) (*outbox.Relay, func()) {
	t.Helper()
	logger := slog.Default()
	ctx, cancel := context.WithCancel(context.Background())
	bus, err := messagebus.New(messagebus.Config{URL: natsURL, Source: "falak", Version: "1"})
	if err != nil {
		t.Fatalf("open bus: %v", err)
	}
	if err := subscribeAssetConsumers(ctx, bus, mode, f.store, f.fin, logger); err != nil {
		t.Fatalf("asset subscriptions: %v", err)
	}
	// Meter events from other writes in the shared test database have no
	// consumer here; a no-op subscriber gives them a stream, as the purchase test does.
	// The finance stream is created by any finance.* subscription, so a no-op on the
	// purchase subject gives the posted bill a stream in expenses mode. Only the
	// missing asset-line consumer can then fail the test.
	standIns := []string{"meter.items.active", "meter.expenses.created", "meter.seats.changed", "meter.storage.bytes"}
	if mode == ModeExpenses {
		standIns = append(standIns, "finance.purchase.posted")
	}
	for _, subject := range standIns {
		if err := bus.Subscribe(ctx, subject, func(context.Context, messagebus.Envelope) error { return nil }); err != nil {
			t.Fatalf("meter stand-in subscription %s: %v", subject, err)
		}
	}
	return &outbox.Relay{DB: f.db, Bus: bus, Logger: logger}, func() {
		cancel()
		_ = bus.Close()
	}
}

// TestAssetBillConsumersOverNATSInExpensesMode runs the same bill path with only
// the expenses process's subscriptions. The demo's cmd/all runs inproc and opens
// no bus, so the NATS-connected expenses process must consume the posted bill
// itself. It is skipped without FALAK_TEST_NATS_URL.
func TestAssetBillConsumersOverNATSInExpensesMode(t *testing.T) {
	natsURL := os.Getenv("FALAK_TEST_NATS_URL")
	if natsURL == "" {
		t.Skip("FALAK_TEST_NATS_URL is unset; point it at a JetStream server to run this test")
	}
	f := newAssetBillNATSFixture(t)

	expense, line := uuid.New(), uuid.New()
	relay, stop := startAssetBillBus(t, natsURL, f, ModeExpenses)
	f.postedBill(expense, line)
	waitUntil(t, relay, "two open drafts in expenses mode", func() bool { return f.openDrafts(expense) == 2 })
	stop()

	// Re-emission on the same durables in expenses mode adds no draft.
	relay, stop = startAssetBillBus(t, natsURL, f, ModeExpenses)
	defer stop()
	f.postedBill(expense, line)
	waitUntil(t, relay, "re-emitted bill claimed in expenses mode", func() bool { return f.processed() >= 2 })
	if got := f.openDrafts(expense); got != 2 {
		t.Fatalf("open drafts after re-emission in expenses mode = %d, want 2", got)
	}
}
