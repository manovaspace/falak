package inventory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/quantity"
)

type movementRow struct {
	itemID     uuid.UUID
	locationID uuid.UUID
	typeName   string
	quantity   quantity.Milli
	notes      *string
	reasonCode *string
}

// MovementBatchApplication coordinates the multi-step inventory workflows.
// The store owns their transaction and persistence; catalog CRUD stays direct.
type MovementBatchApplication struct{ store Store }

func NewMovementBatchApplication(store Store) *MovementBatchApplication {
	return &MovementBatchApplication{store: store}
}

// movementBatchTx exposes only the locked catalog and ledger reads needed by
// the application. The store reserves the request before invoking the workflow.
type movementBatchTx interface {
	lockItems(context.Context, []uuid.UUID) (map[uuid.UUID]string, error)
	lockLocations(context.Context, []uuid.UUID) error
	location(context.Context, uuid.UUID) (movementLocation, error)
	balance(context.Context, uuid.UUID, uuid.UUID) (quantity.Milli, error)
}

type movementLocation struct {
	active     bool
	capability string
}

// Create validates the command and prepares its complete ledger write using
// the caller's context and verified Orbit subject.
func (a *MovementBatchApplication) Create(ctx context.Context, request models.MovementBatchRequest, subject string, canAdjust bool) (models.MovementBatch, error) {
	var reasonValidator func(string) bool
	if request.Action == models.InventoryActionWaste {
		reasonsToCheck := make(map[string]struct{})
		if request.ReasonCode != nil && strings.TrimSpace(*request.ReasonCode) != "" {
			reasonsToCheck[strings.TrimSpace(*request.ReasonCode)] = struct{}{}
		}
		for _, entry := range request.Entries {
			reason := entryReason(request, entry)
			if reason != nil && strings.TrimSpace(*reason) != "" {
				reasonsToCheck[strings.TrimSpace(*reason)] = struct{}{}
			}
		}
		validMap := make(map[string]bool, len(reasonsToCheck))
		for code := range reasonsToCheck {
			active, err := a.store.ActiveReasonExists(ctx, code, "waste")
			if err != nil {
				return models.MovementBatch{}, err
			}
			validMap[code] = active
		}
		reasonValidator = func(code string) bool {
			return validMap[strings.TrimSpace(code)]
		}
	}

	if err := validateBatch(request, canAdjust, reasonValidator); err != nil {
		return models.MovementBatch{}, err
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return models.MovementBatch{}, fmt.Errorf("%w: verified subject is required", ErrInvalid)
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return models.MovementBatch{}, err
	}
	digest := sha256.Sum256(payload)
	requestHash := hex.EncodeToString(digest[:])
	return a.store.recordMovementBatch(ctx, request, requestHash, subject, func(tx movementBatchTx) ([]movementRow, error) {
		items, err := tx.lockItems(ctx, uniqueItemIDs(request.Entries))
		if err != nil {
			return nil, err
		}
		if err := tx.lockLocations(ctx, uniqueLocationIDs(request)); err != nil {
			return nil, err
		}
		rows, err := normalizeMovementRows(ctx, tx, request, items)
		if err != nil {
			return nil, err
		}
		workingBalance := make(map[string]quantity.Milli)
		for _, row := range rows {
			key := row.itemID.String() + ":" + row.locationID.String()
			balance, found := workingBalance[key]
			if !found {
				balance, err = tx.balance(ctx, row.itemID, row.locationID)
				if err != nil {
					return nil, err
				}
			}
			if row.quantity < 0 && balance+row.quantity < 0 {
				return nil, conflictError(apierr.InsufficientStock, "insufficient stock")
			}
			workingBalance[key] = balance + row.quantity
		}
		return rows, nil
	})
}

func validateBatch(request models.MovementBatchRequest, canAdjust bool, validator ...func(string) bool) error {
	var reasonCheck func(string) bool
	if len(validator) > 0 {
		reasonCheck = validator[0]
	}
	if request.RequestID == uuid.Nil {
		return fmt.Errorf("%w: request_id is required", ErrInvalid)
	}
	if len(request.Entries) == 0 || len(request.Entries) > 100 {
		return fmt.Errorf("%w: entries must contain between 1 and 100 rows", ErrInvalid)
	}
	switch request.Action {
	case models.InventoryActionReceive, models.InventoryActionTransfer, models.InventoryActionWaste, models.InventoryActionConsume:
	case models.InventoryActionAdjust:
		if len(request.Entries) != 1 {
			return fmt.Errorf("%w: adjustment accepts one item", ErrInvalid)
		}
	default:
		return fmt.Errorf("%w: unsupported inventory action", ErrInvalid)
	}
	if request.Action != models.InventoryActionReceive && (request.SupplierPartyID != nil || request.InvoiceLater) {
		return fmt.Errorf("%w: supplier and invoice_later are only valid for receive", ErrInvalid)
	}
	if request.SupplierPartyID != nil && *request.SupplierPartyID == uuid.Nil {
		return fmt.Errorf("%w: supplier_party_id must not be empty", ErrInvalid)
	}
	if (request.Action == models.InventoryActionAdjust || request.Action == "adjust") && !canAdjust {
		return forbiddenError(apierr.PermissionRequired, "adjustment requires inventory.adjust permission", "inventory.adjust")
	}
	if request.Action == models.InventoryActionWaste {
		if request.ReasonCode != nil {
			if err := validWasteReason(*request.ReasonCode, reasonCheck); err != nil {
				return err
			}
		}
	} else if request.ReasonCode != nil && strings.TrimSpace(*request.ReasonCode) != "" {
		return fmt.Errorf("%w: reason_code is only valid for waste", ErrInvalid)
	}
	for _, entry := range request.Entries {
		if entry.ItemID == uuid.Nil {
			return fmt.Errorf("%w: item_id is required", ErrInvalid)
		}
		if request.Action == models.InventoryActionWaste {
			reason := entryReason(request, entry)
			if reason == nil {
				return fmt.Errorf("%w: waste reason is required", ErrInvalid)
			}
			if err := validWasteReason(*reason, reasonCheck); err != nil {
				return err
			}
		} else if entry.ReasonCode != nil && strings.TrimSpace(*entry.ReasonCode) != "" {
			return fmt.Errorf("%w: reason_code is only valid for waste", ErrInvalid)
		}
		switch request.Action {
		case models.InventoryActionReceive:
			if entry.LocationID == nil || *entry.LocationID == uuid.Nil || !validPositiveQuantity(entry.Quantity) {
				return fmt.Errorf("%w: receive requires a destination and positive quantity", ErrInvalid)
			}
		case models.InventoryActionTransfer:
			if entry.FromLocationID == nil || entry.ToLocationID == nil || *entry.FromLocationID == uuid.Nil || *entry.ToLocationID == uuid.Nil || *entry.FromLocationID == *entry.ToLocationID || !validPositiveQuantity(entry.Quantity) {
				return fmt.Errorf("%w: transfer requires different locations and a positive quantity", ErrInvalid)
			}
		case models.InventoryActionWaste, models.InventoryActionConsume:
			if entry.LocationID == nil || *entry.LocationID == uuid.Nil || !validPositiveQuantity(entry.Quantity) {
				return fmt.Errorf("%w: workflow requires a location and positive quantity", ErrInvalid)
			}
		case models.InventoryActionAdjust:
			if entry.LocationID == nil || *entry.LocationID == uuid.Nil || entry.PhysicalCount == nil || !validPhysicalCount(*entry.PhysicalCount) {
				return fmt.Errorf("%w: adjustment requires a location and non-negative physical count", ErrInvalid)
			}
		}
	}
	return nil
}

func normalizeMovementRows(ctx context.Context, tx movementBatchTx, request models.MovementBatchRequest, items map[uuid.UUID]string) ([]movementRow, error) {
	rows := make([]movementRow, 0, len(request.Entries)+1)
	for _, entry := range request.Entries {
		notes := entry.Notes
		if notes == nil {
			notes = request.Notes
		}
		add := func(location uuid.UUID, kind string, amount quantity.Milli) error {
			if err := validateActiveLocation(ctx, tx, location, items[entry.ItemID]); err != nil {
				return err
			}
			rows = append(rows, movementRow{itemID: entry.ItemID, locationID: location, typeName: kind, quantity: amount, notes: notes, reasonCode: entryReason(request, entry)})
			return nil
		}
		// Adjustments take their amount from the physical count, so the request
		// quantity is converted only for the workflows that use it.
		var amount quantity.Milli
		if request.Action != models.InventoryActionAdjust {
			converted, err := exactQuantity(entry.Quantity)
			if err != nil {
				return nil, err
			}
			amount = converted
		}
		switch request.Action {
		case models.InventoryActionReceive:
			if err := add(*entry.LocationID, models.MovementInbound, amount); err != nil {
				return nil, err
			}
		case models.InventoryActionTransfer:
			if err := add(*entry.FromLocationID, models.MovementTransferOut, -amount); err != nil {
				return nil, err
			}
			if err := add(*entry.ToLocationID, models.MovementTransferIn, amount); err != nil {
				return nil, err
			}
		case models.InventoryActionWaste:
			if err := add(*entry.LocationID, models.MovementWaste, -amount); err != nil {
				return nil, err
			}
		case models.InventoryActionConsume:
			if err := add(*entry.LocationID, models.MovementConsume, -amount); err != nil {
				return nil, err
			}
		case models.InventoryActionAdjust:
			physical, err := exactQuantity(*entry.PhysicalCount)
			if err != nil {
				return nil, err
			}
			balance, err := tx.balance(ctx, entry.ItemID, *entry.LocationID)
			if err != nil {
				return nil, err
			}
			delta := physical - balance
			if !delta.InRange() {
				return nil, fmt.Errorf("%w: adjustment exceeds supported precision", ErrInvalid)
			}
			if err := add(*entry.LocationID, models.MovementAdjustment, delta); err != nil {
				return nil, err
			}
		}
	}
	return rows, nil
}

func validateActiveLocation(ctx context.Context, tx movementBatchTx, locationID uuid.UUID, storageRequirement string) error {
	location, err := tx.location(ctx, locationID)
	if err != nil {
		return err
	}
	if !location.active {
		return ErrConflict
	}
	if !storageFits(location.capability, storageRequirement) {
		return conflictError(apierr.StorageMismatch, "item cannot be stored at this location")
	}
	return nil
}

// storageFits is the one storage compatibility rule (CLAUDE.md, storage
// compatibility): a location with no capability takes any item; otherwise the
// item's storage requirement must equal the location's capability. The movement
// path and the receive ValidateReceive port both use it.
func storageFits(capability, storageRequirement string) bool {
	return capability == "" || capability == storageRequirement
}

func uniqueItemIDs(entries []models.MovementBatchEntry) []uuid.UUID {
	seen := map[uuid.UUID]struct{}{}
	result := make([]uuid.UUID, 0, len(entries))
	for _, entry := range entries {
		if _, ok := seen[entry.ItemID]; !ok {
			seen[entry.ItemID] = struct{}{}
			result = append(result, entry.ItemID)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].String() < result[j].String() })
	return result
}

func uniqueLocationIDs(request models.MovementBatchRequest) []uuid.UUID {
	seen := map[uuid.UUID]struct{}{}
	result := make([]uuid.UUID, 0, len(request.Entries)*2)
	for _, entry := range request.Entries {
		for _, id := range []*uuid.UUID{entry.LocationID, entry.FromLocationID, entry.ToLocationID} {
			if id == nil {
				continue
			}
			if _, ok := seen[*id]; !ok {
				seen[*id] = struct{}{}
				result = append(result, *id)
			}
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].String() < result[j].String() })
	return result
}

// entryReason is the reason an entry is recorded under: its own reason when
// set, otherwise the batch-level default kept for single-reason callers.
func entryReason(request models.MovementBatchRequest, entry models.MovementBatchEntry) *string {
	if entry.ReasonCode != nil {
		return entry.ReasonCode
	}
	return request.ReasonCode
}

func validWasteReason(reason string, customValidator func(string) bool) error {
	trimmed := strings.TrimSpace(reason)
	if trimmed == "" {
		return fmt.Errorf("%w: waste reason is required", ErrInvalid)
	}
	if customValidator != nil {
		if customValidator(trimmed) {
			return nil
		}
		return fmt.Errorf("%w: unsupported waste reason", ErrInvalid)
	}
	switch trimmed {
	case "spoiled", "damaged", "prep_error", "other":
		return nil
	}
	return fmt.Errorf("%w: unsupported waste reason", ErrInvalid)
}

// exactQuantity converts a validated request amount to thousandths. It fails
// on NaN, Inf, more than three decimals or values outside NUMERIC(12,3).
func exactQuantity(value float64) (quantity.Milli, error) {
	m, err := quantity.FromFloat(value)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return m, nil
}

func validPositiveQuantity(value float64) bool {
	m, err := quantity.FromFloat(value)
	return err == nil && m > 0 && m.InRange()
}

func validPhysicalCount(value float64) bool {
	m, err := quantity.FromFloat(value)
	return err == nil && m >= 0 && m.InRange()
}

// validScale is used for catalog thresholds in store_items.go, which stay float.
func validScale(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && math.Abs(value) <= 999999999.999 && math.Abs(value*1000-math.Round(value*1000)) < 0.000001
}
