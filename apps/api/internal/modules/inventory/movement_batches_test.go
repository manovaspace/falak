package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/quantity"
)

// fakeMovementTx serves the locked reads a batch needs from memory. Balances
// are keyed by item and location; an absent key reads as zero stock.
type fakeMovementTx struct {
	balances map[string]quantity.Milli
}

func (t fakeMovementTx) lockItems(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	items := make(map[uuid.UUID]string, len(ids))
	for _, id := range ids {
		items[id] = ""
	}
	return items, nil
}

func (fakeMovementTx) lockLocations(context.Context, []uuid.UUID) error { return nil }

func (fakeMovementTx) location(context.Context, uuid.UUID) (movementLocation, error) {
	return movementLocation{active: true}, nil
}

func (t fakeMovementTx) balance(_ context.Context, itemID, locationID uuid.UUID) (quantity.Milli, error) {
	return t.balances[balanceKey(itemID, locationID)], nil
}

func balanceKey(itemID, locationID uuid.UUID) string {
	return itemID.String() + ":" + locationID.String()
}

// fakeMovementStore runs the application's prepare step against fakeMovementTx
// and maps the rows the way the store does, without a database.
type fakeMovementStore struct {
	Store
	tx fakeMovementTx
}

func (s fakeMovementStore) recordMovementBatch(_ context.Context, request models.MovementBatchRequest, _, _ string, prepare func(movementBatchTx) ([]movementRow, error)) (models.MovementBatch, error) {
	rows, err := prepare(s.tx)
	if err != nil {
		return models.MovementBatch{}, err
	}
	result := models.MovementBatch{RequestID: request.RequestID, Action: request.Action}
	for _, row := range rows {
		result.Movements = append(result.Movements, models.StockMovement{ItemID: row.itemID, LocationID: row.locationID, MovementType: row.typeName, Quantity: row.quantity.Float64()})
	}
	return result, nil
}

func TestAdjustmentQuantityIsExact(t *testing.T) {
	item, location := uuid.New(), uuid.New()
	physical := 0.07
	app := NewMovementBatchApplication(fakeMovementStore{tx: fakeMovementTx{balances: map[string]quantity.Milli{
		balanceKey(item, location): 14,
	}}})
	batch, err := app.Create(context.Background(), models.MovementBatchRequest{
		RequestID: uuid.New(),
		Action:    models.InventoryActionAdjust,
		Entries:   []models.MovementBatchEntry{{ItemID: item, LocationID: &location, PhysicalCount: &physical}},
	}, "subject", true)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if len(batch.Movements) != 1 {
		t.Fatalf("movements = %d, want 1", len(batch.Movements))
	}
	if got := batch.Movements[0].Quantity; got != 0.056 {
		t.Fatalf("adjustment quantity = %v, want exactly 0.056", got)
	}
	body, err := json.Marshal(batch)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if !strings.Contains(string(body), `"quantity":0.056`) || strings.Contains(string(body), "0.05600000000000001") {
		t.Fatalf("response JSON = %s, want quantity 0.056 and no float noise", body)
	}
}

func TestConsumptionUsesExactWorkingBalance(t *testing.T) {
	item, location := uuid.New(), uuid.New()
	tenth := 0.1
	consumes := func(count int) models.MovementBatchRequest {
		entries := make([]models.MovementBatchEntry, 0, count)
		for range count {
			entries = append(entries, models.MovementBatchEntry{ItemID: item, LocationID: &location, Quantity: tenth})
		}
		return models.MovementBatchRequest{RequestID: uuid.New(), Action: models.InventoryActionConsume, Entries: entries}
	}
	app := NewMovementBatchApplication(fakeMovementStore{tx: fakeMovementTx{balances: map[string]quantity.Milli{
		balanceKey(item, location): 1000,
	}}})

	if _, err := app.Create(context.Background(), consumes(10), "subject", false); err != nil {
		t.Fatalf("ten consumptions of 0.1 from 1.000 = %v, want nil", err)
	}
	if _, err := app.Create(context.Background(), consumes(11), "subject", false); !errors.Is(err, ErrConflict) {
		t.Fatalf("eleven consumptions of 0.1 from 1.000 = %v, want ErrConflict", err)
	}
}

func TestQuantityRangeBoundaries(t *testing.T) {
	location := uuid.New()
	receive := func(amount float64) models.MovementBatchRequest {
		return models.MovementBatchRequest{
			RequestID: uuid.New(),
			Action:    models.InventoryActionReceive,
			Entries:   []models.MovementBatchEntry{{ItemID: uuid.New(), LocationID: &location, Quantity: amount}},
		}
	}
	if err := validateBatch(receive(999999999.999), false); err != nil {
		t.Fatalf("validateBatch(999999999.999) = %v, want nil", err)
	}
	for _, amount := range []float64{1000000000, 0.0005} {
		if err := validateBatch(receive(amount), false); !errors.Is(err, ErrInvalid) {
			t.Fatalf("validateBatch(%v) = %v, want ErrInvalid", amount, err)
		}
	}
}

func TestValidateBatchAcceptsMultipleItemsForTransferWasteAndConsume(t *testing.T) {
	source, destination := uuid.New(), uuid.New()
	spoiled, damaged := "spoiled", "damaged"
	cases := map[string]models.MovementBatchRequest{
		"transfer": {
			RequestID: uuid.New(),
			Action:    models.InventoryActionTransfer,
			Entries: []models.MovementBatchEntry{
				{ItemID: uuid.New(), FromLocationID: &source, ToLocationID: &destination, Quantity: 2},
				{ItemID: uuid.New(), FromLocationID: &source, ToLocationID: &destination, Quantity: 1},
			},
		},
		"consume": {
			RequestID: uuid.New(),
			Action:    models.InventoryActionConsume,
			Entries: []models.MovementBatchEntry{
				{ItemID: uuid.New(), LocationID: &source, Quantity: 2},
				{ItemID: uuid.New(), LocationID: &source, Quantity: 3},
			},
		},
		"waste with a reason per item": {
			RequestID: uuid.New(),
			Action:    models.InventoryActionWaste,
			Entries: []models.MovementBatchEntry{
				{ItemID: uuid.New(), LocationID: &source, Quantity: 2, ReasonCode: &spoiled},
				{ItemID: uuid.New(), LocationID: &source, Quantity: 1, ReasonCode: &damaged},
			},
		},
	}
	for name, request := range cases {
		t.Run(name, func(t *testing.T) {
			if err := validateBatch(request, false); err != nil {
				t.Fatalf("validateBatch() = %v, want nil", err)
			}
		})
	}
}

func TestValidateBatchRejectsInvalidMultiItemRequests(t *testing.T) {
	source, destination := uuid.New(), uuid.New()
	spoiled, bogus := "spoiled", "bogus"
	cases := map[string]models.MovementBatchRequest{
		"adjust with several items": {
			RequestID: uuid.New(),
			Action:    models.InventoryActionAdjust,
			Entries: []models.MovementBatchEntry{
				{ItemID: uuid.New(), LocationID: &source, PhysicalCount: new(float64)},
				{ItemID: uuid.New(), LocationID: &source, PhysicalCount: new(float64)},
			},
		},
		"waste item without a reason": {
			RequestID: uuid.New(),
			Action:    models.InventoryActionWaste,
			Entries: []models.MovementBatchEntry{
				{ItemID: uuid.New(), LocationID: &source, Quantity: 2, ReasonCode: &spoiled},
				{ItemID: uuid.New(), LocationID: &source, Quantity: 1},
			},
		},
		"waste with an unknown reason": {
			RequestID: uuid.New(),
			Action:    models.InventoryActionWaste,
			Entries: []models.MovementBatchEntry{
				{ItemID: uuid.New(), LocationID: &source, Quantity: 2, ReasonCode: &bogus},
			},
		},
		"reason on a consume item": {
			RequestID: uuid.New(),
			Action:    models.InventoryActionConsume,
			Entries: []models.MovementBatchEntry{
				{ItemID: uuid.New(), LocationID: &source, Quantity: 2, ReasonCode: &spoiled},
			},
		},
		"transfer to the same location": {
			RequestID: uuid.New(),
			Action:    models.InventoryActionTransfer,
			Entries: []models.MovementBatchEntry{
				{ItemID: uuid.New(), FromLocationID: &source, ToLocationID: &source, Quantity: 2},
				{ItemID: uuid.New(), FromLocationID: &source, ToLocationID: &destination, Quantity: 1},
			},
		},
	}
	for name, request := range cases {
		t.Run(name, func(t *testing.T) {
			err := validateBatch(request, true)
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("validateBatch() = %v, want ErrInvalid", err)
			}
		})
	}
}

func TestEntryReasonPrefersEntryReasonOverBatchDefault(t *testing.T) {
	batchReason, entryReasonCode := "damaged", "spoiled"
	request := models.MovementBatchRequest{ReasonCode: &batchReason}

	if got := entryReason(request, models.MovementBatchEntry{}); got == nil || *got != batchReason {
		t.Fatalf("entryReason() without entry reason = %v, want %q", got, batchReason)
	}
	if got := entryReason(request, models.MovementBatchEntry{ReasonCode: &entryReasonCode}); got == nil || *got != entryReasonCode {
		t.Fatalf("entryReason() with entry reason = %v, want %q", got, entryReasonCode)
	}
}

func TestValidateBatchCustomReasonValidator(t *testing.T) {
	source := uuid.New()
	customReason := "expired-chicken"
	deactivatedReason := "damaged"

	requestCustom := models.MovementBatchRequest{
		RequestID: uuid.New(),
		Action:    models.InventoryActionWaste,
		Entries: []models.MovementBatchEntry{
			{ItemID: uuid.New(), LocationID: &source, Quantity: 2, ReasonCode: &customReason},
		},
	}

	requestDeactivated := models.MovementBatchRequest{
		RequestID: uuid.New(),
		Action:    models.InventoryActionWaste,
		Entries: []models.MovementBatchEntry{
			{ItemID: uuid.New(), LocationID: &source, Quantity: 2, ReasonCode: &deactivatedReason},
		},
	}

	// Without custom validator, customReason fails and default "damaged" passes
	if err := validateBatch(requestCustom, false); !errors.Is(err, ErrInvalid) {
		t.Fatalf("validateBatch(requestCustom) without validator = %v, want ErrInvalid", err)
	}
	if err := validateBatch(requestDeactivated, false); err != nil {
		t.Fatalf("validateBatch(requestDeactivated) without validator = %v, want nil", err)
	}

	// With database-backed validator that accepts customReason but rejects deactivatedReason:
	validator := func(code string) bool {
		return code == customReason
	}
	if err := validateBatch(requestCustom, false, validator); err != nil {
		t.Fatalf("validateBatch(requestCustom) with validator = %v, want nil", err)
	}
	if err := validateBatch(requestDeactivated, false, validator); !errors.Is(err, ErrInvalid) {
		t.Fatalf("validateBatch(requestDeactivated) with validator = %v, want ErrInvalid", err)
	}
}
