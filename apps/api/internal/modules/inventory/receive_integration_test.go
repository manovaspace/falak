package inventory

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// receiveFixture is one item and two locations on one site: a cold room that
// accepts cold items and a shelf that accepts ambient items.
type receiveFixture struct {
	t        *testing.T
	db       *sql.DB
	ctx      context.Context
	store    *PostgresStore
	item     uuid.UUID
	coldItem uuid.UUID
	cold     uuid.UUID
	shelf    uuid.UUID
	site     uuid.UUID
}

func newReceiveFixture(t *testing.T) receiveFixture {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := testContext()
	store := newTestStore(db)
	site := ensureDefaultSite(t, ctx, db)
	slug := "recv-" + uuid.NewString()[:8]
	category, err := store.SaveCategory(ctx, uuid.Nil, models.CategoryInput{Slug: slug, NameFA: "دریافت"})
	if err != nil {
		t.Fatalf("category: %v", err)
	}
	ambient, err := store.SaveItem(ctx, uuid.Nil, models.ItemInput{CategoryID: category.ID, SKU: "A-" + slug, NameFA: "ambient", Unit: "kg", StorageRequirement: "ambient"})
	if err != nil {
		t.Fatalf("ambient item: %v", err)
	}
	cold, err := store.SaveItem(ctx, uuid.Nil, models.ItemInput{CategoryID: category.ID, SKU: "C-" + slug, NameFA: "cold", Unit: "kg", StorageRequirement: "icebox"})
	if err != nil {
		t.Fatalf("cold item: %v", err)
	}
	coldCap, shelfCap := "icebox", "ambient"
	coldRoom, err := store.SaveLocation(ctx, uuid.Nil, models.LocationInput{SiteID: site, Code: "COLD-" + slug, NameFA: "سردخانه", Type: "STORAGE", StorageCapability: &coldCap})
	if err != nil {
		t.Fatalf("cold room: %v", err)
	}
	shelf, err := store.SaveLocation(ctx, uuid.Nil, models.LocationInput{SiteID: site, Code: "SHELF-" + slug, NameFA: "قفسه", Type: "STORAGE", StorageCapability: &shelfCap})
	if err != nil {
		t.Fatalf("shelf: %v", err)
	}
	return receiveFixture{t: t, db: db, ctx: ctx, store: store, item: ambient.ID, coldItem: cold.ID, cold: coldRoom.ID, shelf: shelf.ID, site: site}
}

// purchaseEnvelope builds the finance.purchase.posted envelope for one bill line
// with the given allocations, exactly as the expenses module emits it.
func (f receiveFixture) purchaseEnvelope(expenseID, lineID uuid.UUID, allocations ...PurchaseAllocation) messagebus.Envelope {
	f.t.Helper()
	env, err := outbox.NewCrossModuleEnvelope(SubjectPurchasePosted, expenseID, testOrg, "u-manager", PurchasePostedPayload{
		ExpenseID: expenseID.String(), ExpenseVersion: 1,
		Lines: []PurchaseLine{{LineID: lineID.String(), Allocations: allocations}},
	})
	if err != nil {
		f.t.Fatalf("envelope: %v", err)
	}
	return env
}

func alloc(index int, item, location uuid.UUID, qty string) PurchaseAllocation {
	return PurchaseAllocation{Index: index, ItemID: item.String(), LocationID: location.String(), Quantity: qty}
}

// subjectRows counts the outcome events written for one bill, so the rows a
// consumer adds can be compared before and after a replay.
func (f receiveFixture) subjectRows(subject string, expenseID uuid.UUID) int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM public.outbox_events
		WHERE subject=$1 AND envelope->'payload'->>'expense_id'=$2`, subject, expenseID.String()).Scan(&n); err != nil {
		f.t.Fatalf("count outbox: %v", err)
	}
	return n
}

func (f receiveFixture) batchCount(requestIDs ...uuid.UUID) int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM inventory.inventory_movement_batches
		WHERE org_id=$1 AND request_id = ANY($2)`, testOrg, requestIDs).Scan(&n); err != nil {
		f.t.Fatalf("count batches: %v", err)
	}
	return n
}

func (f receiveFixture) linkCount(lineID uuid.UUID, active bool) int {
	f.t.Helper()
	q := `SELECT count(*) FROM inventory.links WHERE org_id=$1 AND remote_id=$2 AND unlinked_at IS NULL`
	if !active {
		q = `SELECT count(*) FROM inventory.links WHERE org_id=$1 AND remote_id=$2 AND unlinked_at IS NOT NULL`
	}
	var n int
	if err := f.db.QueryRowContext(f.ctx, q, testOrg, lineID).Scan(&n); err != nil {
		f.t.Fatalf("count links: %v", err)
	}
	return n
}

func (f receiveFixture) stockRows() int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM inventory.stock_movements WHERE org_id=$1`, testOrg).Scan(&n); err != nil {
		f.t.Fatalf("count stock: %v", err)
	}
	return n
}

func (f receiveFixture) setLocationInactive(id uuid.UUID) {
	f.t.Helper()
	tx, err := database.BeginTx(f.ctx, f.db, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(f.ctx, `UPDATE inventory.locations SET is_active=false WHERE id=$1 AND org_id=$2`, id, testOrg); err != nil {
		f.t.Fatalf("deactivate location: %v", err)
	}
	if err := tx.Commit(); err != nil {
		f.t.Fatal(err)
	}
}

func TestValidateReceiveAnswersStorageAndLocationRules(t *testing.T) {
	f := newReceiveFixture(t)
	verdicts, err := f.store.ValidateReceive(f.ctx, []ReceiveCheck{
		{ItemID: f.item, LocationID: f.shelf},
		{ItemID: f.item, LocationID: f.cold},
		{ItemID: f.coldItem, LocationID: f.cold},
		{ItemID: uuid.New(), LocationID: f.shelf},
	})
	if err != nil {
		t.Fatalf("ValidateReceive: %v", err)
	}
	if verdicts[0].Refusal != "" || verdicts[0].SiteID == nil || *verdicts[0].SiteID != f.site {
		t.Fatalf("ambient item on shelf = %+v, want accepted at the site", verdicts[0])
	}
	if verdicts[1].Refusal != apierr.StorageMismatch {
		t.Fatalf("ambient item in cold room = %q, want storage_mismatch", verdicts[1].Refusal)
	}
	if verdicts[2].Refusal != "" {
		t.Fatalf("cold item in cold room = %q, want accepted", verdicts[2].Refusal)
	}
	if verdicts[3].Refusal != apierr.ItemNotFound {
		t.Fatalf("unknown item = %q, want item_not_found", verdicts[3].Refusal)
	}

	f.setLocationInactive(f.shelf)
	verdicts, err = f.store.ValidateReceive(f.ctx, []ReceiveCheck{{ItemID: f.item, LocationID: f.shelf}})
	if err != nil {
		t.Fatalf("ValidateReceive after deactivation: %v", err)
	}
	if verdicts[0].Refusal != apierr.LocationNotFound {
		t.Fatalf("inactive location = %q, want location_not_found", verdicts[0].Refusal)
	}
}

func TestPurchaseEventRecordsOneReceivePerAllocationAndReplayIsNoOp(t *testing.T) {
	f := newReceiveFixture(t)
	expenseID, lineID := uuid.New(), uuid.New()
	env := f.purchaseEnvelope(expenseID, lineID,
		alloc(0, f.item, f.shelf, "30"),
		alloc(1, f.item, f.shelf, "20"),
	)
	if err := f.store.ApplyPurchaseEvent(f.ctx, env); err != nil {
		t.Fatalf("apply purchase: %v", err)
	}
	r0 := refs.ReceiveRequestID(testOrg, expenseID, lineID, 0)
	r1 := refs.ReceiveRequestID(testOrg, expenseID, lineID, 1)
	if got := f.batchCount(r0, r1); got != 2 {
		t.Fatalf("batches after first delivery = %d, want 2", got)
	}
	if got := f.linkCount(lineID, true); got != 2 {
		t.Fatalf("active links = %d, want 2", got)
	}
	if got := f.subjectRows(SubjectReceiveRecorded, expenseID); got != 2 {
		t.Fatalf("recorded outcome events = %d, want 2", got)
	}
	stock := f.stockRows()

	// Replaying the same envelope, and the same allocations under a new
	// envelope id, change nothing.
	if err := f.store.ApplyPurchaseEvent(f.ctx, env); err != nil {
		t.Fatalf("replay envelope: %v", err)
	}
	again := f.purchaseEnvelope(expenseID, lineID, alloc(0, f.item, f.shelf, "30"), alloc(1, f.item, f.shelf, "20"))
	if err := f.store.ApplyPurchaseEvent(f.ctx, again); err != nil {
		t.Fatalf("replay with new envelope id: %v", err)
	}
	if got := f.batchCount(r0, r1); got != 2 {
		t.Fatalf("batches after replay = %d, want 2", got)
	}
	if got := f.stockRows(); got != stock {
		t.Fatalf("stock rows after replay = %d, want %d", got, stock)
	}
	if got := f.subjectRows(SubjectReceiveRecorded, expenseID); got != 2 {
		t.Fatalf("recorded outcome events after replay = %d, want 2", got)
	}
}

func TestPurchaseEventReplayRacesRecordOnce(t *testing.T) {
	f := newReceiveFixture(t)
	f.db.SetMaxOpenConns(4)
	expenseID, lineID := uuid.New(), uuid.New()
	env := f.purchaseEnvelope(expenseID, lineID, alloc(0, f.item, f.shelf, "5"))
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- f.store.ApplyPurchaseEvent(f.ctx, env)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent apply: %v", err)
		}
	}
	if got := f.batchCount(refs.ReceiveRequestID(testOrg, expenseID, lineID, 0)); got != 1 {
		t.Fatalf("batches after racing consumers = %d, want 1", got)
	}
	if got := f.subjectRows(SubjectReceiveRecorded, expenseID); got != 1 {
		t.Fatalf("recorded outcome events after race = %d, want 1", got)
	}
}

func TestRefusedAllocationMarksOnlyThatAllocation(t *testing.T) {
	f := newReceiveFixture(t)
	expenseID, lineID := uuid.New(), uuid.New()
	env := f.purchaseEnvelope(expenseID, lineID,
		alloc(0, f.item, f.shelf, "4"),
		alloc(1, f.item, f.cold, "6"), // ambient item in the cold room: storage mismatch
	)
	if err := f.store.ApplyPurchaseEvent(f.ctx, env); err != nil {
		t.Fatalf("apply purchase: %v", err)
	}
	if got := f.batchCount(refs.ReceiveRequestID(testOrg, expenseID, lineID, 0)); got != 1 {
		t.Fatalf("accepted allocation batches = %d, want 1", got)
	}
	if got := f.batchCount(refs.ReceiveRequestID(testOrg, expenseID, lineID, 1)); got != 0 {
		t.Fatalf("refused allocation batches = %d, want 0", got)
	}
	if got := f.subjectRows(SubjectReceiveRefused, expenseID); got != 1 {
		t.Fatalf("refused outcome events = %d, want 1", got)
	}
	if got := f.subjectRows(SubjectReceiveRecorded, expenseID); got != 1 {
		t.Fatalf("recorded outcome events = %d, want 1", got)
	}

	// A correction for the line re-emits under a new envelope id. The accepted
	// allocation is already recorded and is not received again.
	correction := f.purchaseEnvelope(expenseID, lineID,
		alloc(0, f.item, f.shelf, "4"),
		alloc(1, f.item, f.shelf, "6"),
	)
	if err := f.store.ApplyPurchaseEvent(f.ctx, correction); err != nil {
		t.Fatalf("apply correction: %v", err)
	}
	if got := f.batchCount(refs.ReceiveRequestID(testOrg, expenseID, lineID, 0), refs.ReceiveRequestID(testOrg, expenseID, lineID, 1)); got != 2 {
		t.Fatalf("batches after correction = %d, want 2", got)
	}
	if got := f.linkCount(lineID, true); got != 2 {
		t.Fatalf("active links after correction = %d, want 2", got)
	}
}

func TestVoidReleasesLinksAndNeverReversesStock(t *testing.T) {
	f := newReceiveFixture(t)
	expenseID, lineID := uuid.New(), uuid.New()
	if err := f.store.ApplyPurchaseEvent(f.ctx, f.purchaseEnvelope(expenseID, lineID, alloc(0, f.item, f.shelf, "12"))); err != nil {
		t.Fatalf("apply purchase: %v", err)
	}
	stock := f.stockRows()
	balanceBefore := f.balance(f.item, f.shelf)

	voidEnv, err := outbox.NewCrossModuleEnvelope(SubjectPurchaseVoided, expenseID, testOrg, "u-manager",
		PurchaseVoidedPayload{ExpenseID: expenseID.String(), LineIDs: []string{lineID.String()}})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.ApplyPurchaseEvent(f.ctx, voidEnv); err != nil {
		t.Fatalf("apply void: %v", err)
	}
	if got := f.linkCount(lineID, true); got != 0 {
		t.Fatalf("active links after void = %d, want 0", got)
	}
	if got := f.linkCount(lineID, false); got != 1 {
		t.Fatalf("released links after void = %d, want 1", got)
	}
	if got := f.stockRows(); got != stock {
		t.Fatalf("stock rows after void = %d, want %d", got, stock)
	}
	if got := f.balance(f.item, f.shelf); got != balanceBefore {
		t.Fatalf("balance after void = %v, want %v", got, balanceBefore)
	}
}

func TestMalformedPurchaseEventIsRefused(t *testing.T) {
	f := newReceiveFixture(t)
	env := f.purchaseEnvelope(uuid.New(), uuid.New(), alloc(0, f.item, f.shelf, "-1"))
	if err := f.store.ApplyPurchaseEvent(f.ctx, env); err == nil {
		t.Fatal("a negative quantity must be refused as malformed")
	}
}

// balance sums the posted movements of one item at one location.
func (f receiveFixture) balance(item, location uuid.UUID) float64 {
	f.t.Helper()
	var total float64
	if err := f.db.QueryRowContext(f.ctx, `SELECT COALESCE(SUM(quantity),0)::float8 FROM inventory.stock_movements
		WHERE org_id=$1 AND item_id=$2 AND location_id=$3`, testOrg, item, location).Scan(&total); err != nil {
		f.t.Fatalf("balance: %v", err)
	}
	return total
}

// voidEnvelope builds the finance.purchase.voided envelope for one bill.
func (f receiveFixture) voidEnvelope(expenseID uuid.UUID, lineIDs ...uuid.UUID) messagebus.Envelope {
	f.t.Helper()
	ids := make([]string, 0, len(lineIDs))
	for _, id := range lineIDs {
		ids = append(ids, id.String())
	}
	env, err := outbox.NewCrossModuleEnvelope(SubjectPurchaseVoided, expenseID, testOrg, "u-manager",
		PurchaseVoidedPayload{ExpenseID: expenseID.String(), LineIDs: ids})
	if err != nil {
		f.t.Fatal(err)
	}
	return env
}

// TestVoidBeforePostedRecordsNothing covers finding 1: when the void reaches
// inventory before the posted event of the same bill (redelivery or reordering),
// the later posted event records no stock and creates no active link.
func TestVoidBeforePostedRecordsNothing(t *testing.T) {
	f := newReceiveFixture(t)
	expenseID, lineID := uuid.New(), uuid.New()
	if err := f.store.ApplyPurchaseEvent(f.ctx, f.voidEnvelope(expenseID, lineID)); err != nil {
		t.Fatalf("apply void first: %v", err)
	}
	stock := f.stockRows()
	if err := f.store.ApplyPurchaseEvent(f.ctx, f.purchaseEnvelope(expenseID, lineID, alloc(0, f.item, f.shelf, "7"), alloc(1, f.item, f.shelf, "3"))); err != nil {
		t.Fatalf("apply posted after void: %v", err)
	}
	if got := f.batchCount(refs.ReceiveRequestID(testOrg, expenseID, lineID, 0), refs.ReceiveRequestID(testOrg, expenseID, lineID, 1)); got != 0 {
		t.Fatalf("batches for a voided line = %d, want 0", got)
	}
	if got := f.linkCount(lineID, true); got != 0 {
		t.Fatalf("active links for a voided line = %d, want 0", got)
	}
	if got := f.stockRows(); got != stock {
		t.Fatalf("stock rows after posted-after-void = %d, want %d", got, stock)
	}
	if got := f.subjectRows(SubjectReceiveRecorded, expenseID); got != 0 {
		t.Fatalf("recorded outcome events for a voided line = %d, want 0", got)
	}
}

// TestPostedAfterVoidStaysUnlinked: a receive recorded before the void stays
// recorded and keeps its stock; a correction that arrives after the void records
// nothing for the voided line.
func TestPostedAfterVoidStaysUnlinked(t *testing.T) {
	f := newReceiveFixture(t)
	expenseID, lineID := uuid.New(), uuid.New()
	if err := f.store.ApplyPurchaseEvent(f.ctx, f.purchaseEnvelope(expenseID, lineID, alloc(0, f.item, f.shelf, "12"))); err != nil {
		t.Fatalf("apply purchase: %v", err)
	}
	if err := f.store.ApplyPurchaseEvent(f.ctx, f.voidEnvelope(expenseID, lineID)); err != nil {
		t.Fatalf("apply void: %v", err)
	}
	stock := f.stockRows()
	balance := f.balance(f.item, f.shelf)
	correction := f.purchaseEnvelope(expenseID, lineID, alloc(0, f.item, f.shelf, "12"), alloc(1, f.item, f.shelf, "5"))
	if err := f.store.ApplyPurchaseEvent(f.ctx, correction); err != nil {
		t.Fatalf("apply correction after void: %v", err)
	}
	if got := f.batchCount(refs.ReceiveRequestID(testOrg, expenseID, lineID, 0)); got != 1 {
		t.Fatalf("receive recorded before the void = %d batches, want 1 kept", got)
	}
	if got := f.batchCount(refs.ReceiveRequestID(testOrg, expenseID, lineID, 1)); got != 0 {
		t.Fatalf("correction after void recorded %d batches, want 0", got)
	}
	if got := f.linkCount(lineID, true); got != 0 {
		t.Fatalf("active links after void and correction = %d, want 0", got)
	}
	if got := f.stockRows(); got != stock || f.balance(f.item, f.shelf) != balance {
		t.Fatalf("stock changed after void: rows %d want %d", got, stock)
	}
}

// TestPurchaseConsumersSerializePerBill covers the per-bill advisory lock: while
// another transaction holds the bill's lock, the posted and the void consumer both
// wait for it instead of reading the tombstones and links concurrently.
func TestPurchaseConsumersSerializePerBill(t *testing.T) {
	f := newReceiveFixture(t)
	// The fixture pool holds one connection. The lock holder and the consumer must
	// run on two connections for the wait to be the lock's and not the pool's.
	f.db.SetMaxOpenConns(4)
	expenseID, lineID := uuid.New(), uuid.New()
	envs := map[string]messagebus.Envelope{
		"posted": f.purchaseEnvelope(expenseID, lineID, alloc(0, f.item, f.shelf, "2")),
		"void":   f.voidEnvelope(expenseID, lineID),
	}
	for name, env := range envs {
		holder, err := database.BeginTx(f.ctx, f.db, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := holder.ExecContext(f.ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, purchaseLockKey(testOrg, expenseID)); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func(env messagebus.Envelope) { done <- f.store.ApplyPurchaseEvent(f.ctx, env) }(env)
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

// TestConcurrentVoidAndPostedNeverLeaveActiveLink races the void and the posted
// event of one bill many times. Whichever order wins, no active link remains.
func TestConcurrentVoidAndPostedNeverLeaveActiveLink(t *testing.T) {
	f := newReceiveFixture(t)
	f.db.SetMaxOpenConns(4)
	for round := 0; round < 10; round++ {
		expenseID, lineID := uuid.New(), uuid.New()
		posted := f.purchaseEnvelope(expenseID, lineID, alloc(0, f.item, f.shelf, "1"))
		void := f.voidEnvelope(expenseID, lineID)
		var wg sync.WaitGroup
		errs := make(chan error, 2)
		for _, env := range []messagebus.Envelope{posted, void} {
			wg.Add(1)
			go func(env messagebus.Envelope) {
				defer wg.Done()
				errs <- f.store.ApplyPurchaseEvent(f.ctx, env)
			}(env)
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatalf("round %d: %v", round, err)
			}
		}
		if got := f.linkCount(lineID, true); got != 0 {
			t.Fatalf("round %d: active links after void and posted = %d, want 0", round, got)
		}
	}
}

// TestPurchaseEventIgnoresClientAllocationIndex: the allocation index is the
// position in the list. Client values such as a duplicate or a negative index
// neither fail the event nor change the request ids.
func TestPurchaseEventIgnoresClientAllocationIndex(t *testing.T) {
	f := newReceiveFixture(t)
	expenseID, lineID := uuid.New(), uuid.New()
	env := f.purchaseEnvelope(expenseID, lineID, alloc(7, f.item, f.shelf, "2"), alloc(-3, f.item, f.shelf, "4"))
	if err := f.store.ApplyPurchaseEvent(f.ctx, env); err != nil {
		t.Fatalf("apply purchase with client indices: %v", err)
	}
	if got := f.batchCount(refs.ReceiveRequestID(testOrg, expenseID, lineID, 0), refs.ReceiveRequestID(testOrg, expenseID, lineID, 1)); got != 2 {
		t.Fatalf("batches for positions 0 and 1 = %d, want 2", got)
	}
}

// TestPurchaseEventRefusesMissingLocation: a destination that does not exist is a
// refusal the verdict reports (location_not_found), not an error that the transport
// would retry and dead-letter, which would leave the allocation pending forever.
func TestPurchaseEventRefusesMissingLocation(t *testing.T) {
	f := newReceiveFixture(t)
	expenseID, lineID := uuid.New(), uuid.New()
	missing := uuid.New()
	env := f.purchaseEnvelope(expenseID, lineID, alloc(0, f.item, missing, "3"))
	if err := f.store.ApplyPurchaseEvent(f.ctx, env); err != nil {
		t.Fatalf("a missing location must be refused, not failed: %v", err)
	}
	if got := f.batchCount(refs.ReceiveRequestID(testOrg, expenseID, lineID, 0)); got != 0 {
		t.Fatalf("batches for a missing location = %d, want 0", got)
	}
	if got := f.subjectRows(SubjectReceiveRefused, expenseID); got != 1 {
		t.Fatalf("refused outcome events = %d, want 1", got)
	}
	var code string
	if err := f.db.QueryRowContext(f.ctx, `SELECT envelope->'payload'->>'error_code' FROM public.outbox_events
		WHERE subject=$1 AND envelope->'payload'->>'expense_id'=$2`, SubjectReceiveRefused, expenseID.String()).Scan(&code); err != nil {
		t.Fatal(err)
	}
	if code != "location_not_found" {
		t.Fatalf("refusal code = %q, want location_not_found", code)
	}
}
