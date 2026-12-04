package inventory

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
)

// fakeSuppliers is the supplier directory a test wires in. It knows the suppliers
// it is given and answers names only, as the parties adapter does.
type fakeSuppliers struct {
	suppliers map[uuid.UUID]string
	others    map[uuid.UUID]string
}

func (f fakeSuppliers) SupplierExists(_ context.Context, id uuid.UUID) (bool, error) {
	_, ok := f.suppliers[id]
	return ok, nil
}

func (f fakeSuppliers) SupplierNames(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string)
	for _, id := range ids {
		if name, ok := f.suppliers[id]; ok {
			out[id] = name
		}
	}
	return out, nil
}

func (f fakeSuppliers) SupplierOptions(_ context.Context, _ string, _ int) ([]SupplierOption, error) {
	out := make([]SupplierOption, 0, len(f.suppliers))
	for id, name := range f.suppliers {
		out = append(out, SupplierOption{ID: id, Name: name})
	}
	return out, nil
}

// receiveFirstFixture is the receive fixture with a supplier directory wired in and
// a second site for the split-site refusal.
type receiveFirstFixture struct {
	receiveFixture
	supplier uuid.UUID
	other    uuid.UUID
	site2Loc uuid.UUID
	app      *MovementBatchApplication
}

func newReceiveFirstFixture(t *testing.T) receiveFirstFixture {
	t.Helper()
	base := newReceiveFixture(t)
	supplier := uuid.New()
	other := uuid.New()
	base.store.WithSuppliers(fakeSuppliers{
		suppliers: map[uuid.UUID]string{supplier: "مرغ‌فروشی امین"},
		others:    map[uuid.UUID]string{other: "Customer only"},
	})
	ctx := base.ctx
	site2, err := structure.NewPostgresStore(base.db).CreateSite(ctx, structure.CreateSiteInput{Name: "Site Two", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("second site: %v", err)
	}
	shelf2, err := base.store.SaveLocation(ctx, uuid.Nil, models.LocationInput{SiteID: site2.ID, Code: "S2-" + uuid.NewString()[:8], NameFA: "قفسه دو", Type: "STORAGE"})
	if err != nil {
		t.Fatalf("second site location: %v", err)
	}
	return receiveFirstFixture{receiveFixture: base, supplier: supplier, other: other, site2Loc: shelf2.ID, app: NewMovementBatchApplication(base.store)}
}

func (f receiveFirstFixture) receiveRequest(invoiceLater bool, supplier *uuid.UUID, entries ...models.MovementBatchEntry) models.MovementBatchRequest {
	return models.MovementBatchRequest{
		RequestID: uuid.New(), Action: models.InventoryActionReceive, Entries: entries,
		SupplierPartyID: supplier, InvoiceLater: invoiceLater,
	}
}

func receiveEntry(item, location uuid.UUID, qty float64) models.MovementBatchEntry {
	loc := location
	return models.MovementBatchEntry{ItemID: item, LocationID: &loc, Quantity: qty}
}

// recordedEvents counts inventory.receive.recorded envelopes that name this batch.
func (f receiveFirstFixture) recordedEvents(batch uuid.UUID) int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM public.outbox_events
		WHERE subject=$1 AND envelope->'payload'->>'batch_id'=$2`, SubjectReceiveRecorded, batch.String()).Scan(&n); err != nil {
		f.t.Fatalf("count recorded events: %v", err)
	}
	return n
}

func (f receiveFirstFixture) batchFlags(batch uuid.UUID) (bool, *uuid.UUID) {
	f.t.Helper()
	var later bool
	var supplier uuid.NullUUID
	if err := f.db.QueryRowContext(f.ctx, `SELECT invoice_later, supplier_party_id FROM inventory.inventory_movement_batches WHERE org_id=$1 AND id=$2`,
		testOrg, batch).Scan(&later, &supplier); err != nil {
		f.t.Fatalf("batch flags: %v", err)
	}
	if !supplier.Valid {
		return later, nil
	}
	id := supplier.UUID
	return later, &id
}

// TestReceiveFirstEmitsOneRecordedEventAndReplayWritesNothing: an invoice-later
// receive with a supplier emits one inventory.receive.recorded for its batch; a
// replay of the same request answers the same batch and emits nothing more.
func TestReceiveFirstEmitsOneRecordedEventAndReplayWritesNothing(t *testing.T) {
	f := newReceiveFirstFixture(t)
	supplier := f.supplier
	req := f.receiveRequest(true, &supplier, receiveEntry(f.item, f.shelf, 5))

	first, err := f.app.Create(f.ctx, req, "u-staff", false)
	if err != nil {
		t.Fatalf("receive first: %v", err)
	}
	if !first.InvoiceLater || first.Supplier == nil || first.Supplier.Name != "مرغ‌فروشی امین" {
		t.Fatalf("response = %+v, want invoice_later with the supplier name", first)
	}
	if got := f.recordedEvents(first.ID); got != 1 {
		t.Fatalf("recorded events = %d, want 1", got)
	}
	replay, err := f.app.Create(f.ctx, req, "u-staff", false)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if replay.ID != first.ID {
		t.Fatalf("replay batch = %s, want %s", replay.ID, first.ID)
	}
	if got := f.recordedEvents(first.ID); got != 1 {
		t.Fatalf("recorded events after replay = %d, want 1", got)
	}
	later, sup := f.batchFlags(first.ID)
	if !later || sup == nil || *sup != supplier {
		t.Fatalf("stored flags = (%t, %v), want (true, %s)", later, sup, supplier)
	}
}

// TestReceiveWithoutInvoiceLaterEmitsNothing: a plain receive is not announced to
// finance, so no unbilled receipt can come from it.
func TestReceiveWithoutInvoiceLaterEmitsNothing(t *testing.T) {
	f := newReceiveFirstFixture(t)
	res, err := f.app.Create(f.ctx, f.receiveRequest(false, nil, receiveEntry(f.item, f.shelf, 2)), "u-staff", false)
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	if got := f.recordedEvents(res.ID); got != 0 {
		t.Fatalf("recorded events = %d, want 0", got)
	}
}

// TestReceiveFirstRefusesBadSupplierAndSplitSite: a party that is not a supplier,
// a supplier on a non-receive action, and an invoice-later receive across two
// sites are refused before any stock moves.
func TestReceiveFirstRefusesBadSupplierAndSplitSite(t *testing.T) {
	f := newReceiveFirstFixture(t)
	unknown := uuid.New()
	if _, err := f.app.Create(f.ctx, f.receiveRequest(true, &unknown, receiveEntry(f.item, f.shelf, 1)), "u-staff", false); err == nil {
		t.Fatal("a party that is not an active supplier was accepted")
	}
	transfer := models.MovementBatchRequest{
		RequestID: uuid.New(), Action: models.InventoryActionTransfer, SupplierPartyID: &f.supplier,
		Entries: []models.MovementBatchEntry{{ItemID: f.item, FromLocationID: &f.cold, ToLocationID: &f.shelf, Quantity: 1}},
	}
	if _, err := f.app.Create(f.ctx, transfer, "u-staff", false); err == nil {
		t.Fatal("a supplier on a transfer was accepted")
	}
	before := f.stockRows()
	split := f.receiveRequest(true, &f.supplier, receiveEntry(f.item, f.shelf, 1), receiveEntry(f.item, f.site2Loc, 1))
	if _, err := f.app.Create(f.ctx, split, "u-staff", false); err == nil {
		t.Fatal("an invoice-later receive across two sites was accepted")
	}
	if f.stockRows() != before {
		t.Fatal("a refused receive wrote stock")
	}
}

// TestReceiveFirstResponseRawJSONHasNameOnly: the receive answer of a receive-only
// caller carries the supplier name and no identifier, payment detail or price.
func TestReceiveFirstResponseRawJSONHasNameOnly(t *testing.T) {
	f := newReceiveFirstFixture(t)
	res, err := f.app.Create(f.ctx, f.receiveRequest(true, &f.supplier, receiveEntry(f.item, f.shelf, 3)), "u-staff", false)
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if !strings.Contains(body, `"supplier":{"name":"مرغ‌فروشی امین"}`) {
		t.Fatalf("raw JSON lacks the supplier name: %s", body)
	}
	for _, forbidden := range []string{f.supplier.String(), "national_code", "iban", "card", "tax", "phone", "price", "cost", "unit_price"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("raw JSON leaks %q: %s", forbidden, body)
		}
	}
}

// TestSupplierDirectoryMissingRefusesSupplier: without a directory a receive cannot
// name a supplier, and the picker is empty.
func TestSupplierDirectoryMissingRefusesSupplier(t *testing.T) {
	f := newReceiveFixture(t)
	store := newTestStore(f.db)
	supplier := uuid.New()
	app := NewMovementBatchApplication(store)
	if _, err := app.Create(f.ctx, models.MovementBatchRequest{
		RequestID: uuid.New(), Action: models.InventoryActionReceive, SupplierPartyID: &supplier, InvoiceLater: true,
		Entries: []models.MovementBatchEntry{receiveEntry(f.item, f.shelf, 1)},
	}, "u-staff", false); err == nil {
		t.Fatal("a supplier without a directory was accepted")
	}
	options, err := store.SupplierOptions(f.ctx, "", 10)
	if err != nil || len(options) != 0 {
		t.Fatalf("picker = %v, %v; want empty", options, err)
	}
}

// TestInvoiceLaterRequiresReceiveAction: the flag is refused on every action that
// is not a receive, and a nil-supplier receive is still a valid invoice-later.
func TestInvoiceLaterRequiresReceiveAction(t *testing.T) {
	req := models.MovementBatchRequest{
		RequestID: uuid.New(), Action: models.InventoryActionConsume, InvoiceLater: true,
		Entries: []models.MovementBatchEntry{{ItemID: uuid.New(), LocationID: ptrUUID(uuid.New()), Quantity: 1}},
	}
	if err := validateBatch(req, false); err == nil || !strings.Contains(err.Error(), "only valid for receive") {
		t.Fatalf("validateBatch = %v, want the receive-only refusal", err)
	}
	ok := models.MovementBatchRequest{
		RequestID: uuid.New(), Action: models.InventoryActionReceive, InvoiceLater: true,
		Entries: []models.MovementBatchEntry{{ItemID: uuid.New(), LocationID: ptrUUID(uuid.New()), Quantity: 1}},
	}
	if err := validateBatch(ok, false); err != nil {
		t.Fatalf("invoice-later receive without supplier refused: %v", err)
	}
}

func ptrUUID(id uuid.UUID) *uuid.UUID { return &id }

// TestReceiveReplayAfterSupplierDeactivatedReturnsOriginalBatch: a replay of a
// receive whose supplier was deactivated after the first call answers the original
// batch and writes nothing, instead of refusing the supplier (finding 6).
func TestReceiveReplayAfterSupplierDeactivatedReturnsOriginalBatch(t *testing.T) {
	f := newReceiveFirstFixture(t)
	directory := fakeSuppliers{suppliers: map[uuid.UUID]string{f.supplier: "مرغ‌فروشی امین"}}
	f.store.WithSuppliers(directory)
	supplier := f.supplier
	req := f.receiveRequest(true, &supplier, receiveEntry(f.item, f.shelf, 5))

	first, err := f.app.Create(f.ctx, req, "u-staff", false)
	if err != nil {
		t.Fatalf("receive first: %v", err)
	}
	delete(directory.suppliers, f.supplier)
	replay, err := f.app.Create(f.ctx, req, "u-staff", false)
	if err != nil {
		t.Fatalf("replay after supplier deactivation = %v, want the original batch", err)
	}
	if replay.ID != first.ID {
		t.Fatalf("replay batch = %s, want %s", replay.ID, first.ID)
	}
	if got := f.recordedEvents(first.ID); got != 1 {
		t.Fatalf("recorded events after replay = %d, want 1", got)
	}
}
