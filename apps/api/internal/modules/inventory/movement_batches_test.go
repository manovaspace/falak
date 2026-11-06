package inventory

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
)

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

