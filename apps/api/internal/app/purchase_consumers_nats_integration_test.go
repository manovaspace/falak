package app

import (
	"context"
	"database/sql"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// natsBillFixture is one ambient item, one shelf and the finance store that saves
// bills on the same database. The split processes run these stores on separate
// connections; here both use the test pool.
type natsBillFixture struct {
	t        *testing.T
	db       *sql.DB
	ctx      context.Context
	inv      *inventory.PostgresStore
	fin      *expenses.PostgresStore
	category string
	item     uuid.UUID
	shelf    uuid.UUID
}

func newNATSBillFixture(t *testing.T) natsBillFixture {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	identityClient := identity.NewClient(identity.NewPostgresAccessStore(db))
	sites := structure.NewPostgresStore(db)
	site, err := sites.CreateSite(ctx, structure.CreateSiteInput{Name: "NATS site", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("site: %v", err)
	}
	inv := inventory.NewPostgresStore(db, identityClient)
	inv = inv.WithSites(structureSiteReader{port: structure.NewPort(sites, inv)})
	fin := expenses.NewPostgresStore(db, identityClient)

	slug := "nats-" + uuid.NewString()[:8]
	category, err := inv.SaveCategory(ctx, uuid.Nil, models.CategoryInput{Slug: slug, NameFA: "دریافت"})
	if err != nil {
		t.Fatalf("inventory category: %v", err)
	}
	item, err := inv.SaveItem(ctx, uuid.Nil, models.ItemInput{CategoryID: category.ID, SKU: "N-" + slug, NameFA: "ambient", Unit: "kg", StorageRequirement: "ambient"})
	if err != nil {
		t.Fatalf("item: %v", err)
	}
	shelf, err := inv.SaveLocation(ctx, uuid.Nil, models.LocationInput{SiteID: site.ID, Code: "SHELF-" + slug, NameFA: "قفسه", Type: "STORAGE"})
	if err != nil {
		t.Fatalf("shelf: %v", err)
	}
	nature := expenses.NatureOperating
	expenseCategory, err := fin.InsertExpenseCategory(ctx, expenses.ExpenseCategoryInsert{
		Slug: slug, NameFA: "خرید", NameEN: "Purchases", Nature: &nature, SortOrder: 1, Actor: "setup",
	})
	if err != nil {
		t.Fatalf("finance category: %v", err)
	}
	return natsBillFixture{t: t, db: db, ctx: ctx, inv: inv, fin: fin, category: expenseCategory.ID, item: item.ID, shelf: shelf.ID}
}

// saveBill saves one posted out bill with a single receive allocation of the
// shelf, through the finance store, as the handler does.
func (f natsBillFixture) saveBill() (expenseID uuid.UUID, status func() string) {
	f.t.Helper()
	expenseID = uuid.New()
	lineID := uuid.New()
	itemID := f.item.String()
	if err := f.fin.InsertEntry(f.ctx, expenses.EntryInsert{
		ID: expenseID, Type: expenses.EntryTypeOut, CategoryID: uuid.MustParse(f.category),
		EnteredAmount: "12000", AmountMinorUnits: "12000", OccurredAt: time.Now().UTC(), UploaderSubject: "u-manager",
		Lines: []expenses.ExpenseLine{{
			ID: lineID.String(), ItemID: &itemID, Description: "chicken", Quantity: 50, UnitPrice: 240, TotalPrice: 12000,
			ReceiveAllocations: []expenses.ReceiveAllocation{{LocationID: f.shelf.String(), Quantity: 30}},
		}},
	}); err != nil {
		f.t.Fatalf("save bill: %v", err)
	}
	status = func() string {
		var s string
		if err := f.db.QueryRowContext(f.ctx, `SELECT status FROM expenses.receive_allocations WHERE org_id=$1 AND expense_id=$2`,
			testutil.OrgID, expenseID).Scan(&s); err != nil {
			f.t.Fatalf("read allocation status: %v", err)
		}
		return s
	}
	return expenseID, status
}

// batches counts the receive batches of one bill's allocation through the request id.
func (f natsBillFixture) batches(expenseID uuid.UUID) int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM inventory.inventory_movement_batches
		WHERE org_id=$1 AND request_id=$2`, testutil.OrgID, refs.ReceiveRequestID(testutil.OrgID, expenseID, f.lineOf(expenseID), 0)).Scan(&n); err != nil {
		f.t.Fatalf("count batches: %v", err)
	}
	return n
}

func (f natsBillFixture) lineOf(expenseID uuid.UUID) uuid.UUID {
	f.t.Helper()
	var line uuid.UUID
	if err := f.db.QueryRowContext(f.ctx, `SELECT line_id FROM expenses.receive_allocations WHERE org_id=$1 AND expense_id=$2`,
		testutil.OrgID, expenseID).Scan(&line); err != nil {
		f.t.Fatalf("read line: %v", err)
	}
	return line
}

// waitStatus drains the outbox through the relay until the allocation reports
// want, or the deadline passes.
func waitStatus(t *testing.T, relay *outbox.Relay, status func() string, want string) {
	t.Helper()
	ctx := context.Background()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if _, err := relay.Drain(ctx); err != nil {
			t.Fatalf("drain outbox: %v", err)
		}
		if got := status(); got == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("allocation status = %q, want %q after 30s", status(), want)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// TestPurchaseConsumersRecordOneBillOverNATS runs the split-process wiring over a
// real JetStream server: the inventory process subscribes on one bus, the finance
// process on another, the outbox relay publishes, and one bill reaches recorded.
// It then restarts both buses (subscribing again on the same durables) and checks
// that a second bill still reaches recorded. It is skipped without
// FALAK_TEST_NATS_URL.
func TestPurchaseConsumersRecordOneBillOverNATS(t *testing.T) {
	natsURL := os.Getenv("FALAK_TEST_NATS_URL")
	if natsURL == "" {
		t.Skip("FALAK_TEST_NATS_URL is unset; point it at a JetStream server to run this test")
	}
	f := newNATSBillFixture(t)
	logger := slog.Default()

	openBus := func() messagebus.Bus {
		t.Helper()
		bus, err := messagebus.New(messagebus.Config{URL: natsURL, Source: "falak", Version: "1"})
		if err != nil {
			t.Fatalf("open bus: %v", err)
		}
		return bus
	}
	// start runs the two processes' subscriptions on fresh buses and returns a
	// stop function that cancels the subscriptions and closes both buses.
	start := func() (*outbox.Relay, func()) {
		t.Helper()
		ctx, cancel := context.WithCancel(context.Background())
		invBus, finBus := openBus(), openBus()
		if err := subscribePurchaseConsumers(ctx, invBus, ModeInventory, f.inv, nil, logger); err != nil {
			t.Fatalf("inventory subscriptions: %v", err)
		}
		if err := subscribePurchaseConsumers(ctx, finBus, ModeExpenses, nil, f.fin, logger); err != nil {
			t.Fatalf("finance subscriptions: %v", err)
		}
		// The metering events that item writes emit have no consumer in these
		// processes, so no stream exists for the meter subjects and the relay
		// cannot publish them. A no-op subscriber stands in for the metering
		// consumer so the purchase events can flow; see the report for the gap.
		for _, subject := range []string{"meter.items.active", "meter.expenses.created", "meter.seats.changed", "meter.storage.bytes"} {
			if err := finBus.Subscribe(ctx, subject, func(context.Context, messagebus.Envelope) error { return nil }); err != nil {
				t.Fatalf("meter stand-in subscription %s: %v", subject, err)
			}
		}
		relay := &outbox.Relay{DB: f.db, Bus: finBus, Logger: logger}
		return relay, func() {
			cancel()
			_ = invBus.Close()
			_ = finBus.Close()
		}
	}

	relay, stop := start()
	expenseID, status := f.saveBill()
	waitStatus(t, relay, status, "recorded")
	if got := f.batches(expenseID); got != 1 {
		t.Fatalf("receive batches for the bill = %d, want 1", got)
	}
	stop()

	// Process restart: the same durables are subscribed again on new connections.
	relay, stop = start()
	defer stop()
	second, secondStatus := f.saveBill()
	waitStatus(t, relay, secondStatus, "recorded")
	if got := f.batches(second); got != 1 {
		t.Fatalf("receive batches after restart = %d, want 1", got)
	}
	if got := f.batches(expenseID); got != 1 {
		t.Fatalf("first bill batches after restart = %d, want still 1", got)
	}
}
