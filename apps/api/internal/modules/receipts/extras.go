package receipts

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/fieldconfig"
)

// FieldDefinition and OrgFieldConfig are the receipts module's view of the
// shared tenant field configuration (ADR-053).
type FieldDefinition = fieldconfig.FieldDefinition

type OrgFieldConfig = fieldconfig.OrgFieldConfig

// ValidateExtras rejects any key outside the organization's receipts
// allowlist.
func ValidateExtras(extras map[string]any, allowlist []FieldDefinition) error {
	return fieldconfig.ValidateExtras(extras, allowlist)
}

var (
	// errReceiptLinesDisabled is returned when lines are submitted for an
	// organization that has not enabled the capability.
	errReceiptLinesDisabled = errors.New("receipt lines are not enabled for this organization")
	// errReceiptFieldConfig distinguishes a store failure from caller input.
	errReceiptFieldConfig = errors.New("unable to load receipt field configuration")
	// errReceiptLineInvalid names a malformed line supplied by the caller.
	errReceiptLineInvalid = errors.New("receipt line is invalid")
	// errReceiptLineItem reports a line that references an item the caller may
	// not see through the inventory port.
	errReceiptLineItem = errors.New("receipt line item is unavailable")
)

// validateReceiptFields validates extras against the organization allowlist
// and, when lines are supplied, enforces the receipt_lines_enabled capability
// and every referenced item through ItemPort (ADR-052, ADR-053).
func validateReceiptFields(ctx context.Context, store Store, items ItemPort, extras map[string]any, lines []ReceiptLine) error {
	config, err := store.GetFieldConfig(ctx)
	if err != nil {
		return fmt.Errorf("%w: %v", errReceiptFieldConfig, err)
	}
	if err := ValidateExtras(extras, config.Fields); err != nil {
		return err
	}
	if len(lines) == 0 {
		return nil
	}
	if !config.ReceiptLinesEnabled {
		return errReceiptLinesDisabled
	}
	for _, line := range lines {
		if line.Quantity <= 0 || line.UnitPrice < 0 || line.TotalPrice < 0 {
			return fmt.Errorf("%w: quantity must be positive and prices must not be negative", errReceiptLineInvalid)
		}
		if line.ItemID == nil || *line.ItemID == "" {
			continue
		}
		itemID, err := uuid.Parse(*line.ItemID)
		if err != nil {
			return fmt.Errorf("%w: item_id must be a UUID", errReceiptLineInvalid)
		}
		if items == nil {
			return fmt.Errorf("%w: item lookup is unavailable", errReceiptLineItem)
		}
		if _, err := items.GetItem(ctx, itemID); err != nil {
			return fmt.Errorf("%w: %v", errReceiptLineItem, err)
		}
	}
	return nil
}
