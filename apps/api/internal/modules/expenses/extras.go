package expenses

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/fieldconfig"
)

// FieldDefinition and OrgFieldConfig are the expenses module's view of the
// shared tenant field configuration (ADR-053).
type FieldDefinition = fieldconfig.FieldDefinition

type OrgFieldConfig = fieldconfig.OrgFieldConfig

// MaxCustomFieldsPerOrg caps custom extras fields per organization (ADR-079).
const MaxCustomFieldsPerOrg = fieldconfig.MaxCustomFieldsPerOrg

// ValidateExtras rejects any key outside the organization's expenses
// allowlist.
func ValidateExtras(extras map[string]any, allowlist []FieldDefinition) error {
	return fieldconfig.ValidateExtras(extras, allowlist)
}

// ValidateFieldDefinitions validates and normalizes custom field definitions
// against the per-organization 10-field cap.
func ValidateFieldDefinitions(fields []FieldDefinition) ([]FieldDefinition, error) {
	return fieldconfig.NormalizeFieldDefinitions(fields, MaxCustomFieldsPerOrg)
}

var (
	// errExpenseLinesDisabled is returned when lines are submitted for an
	// organization that has not enabled the capability.
	errExpenseLinesDisabled = errors.New("expense lines are not enabled for this organization")
	// errExpenseFieldConfig distinguishes a store failure from caller input.
	errExpenseFieldConfig = errors.New("unable to load expense field configuration")
	// errExpenseLineInvalid names a malformed line supplied by the caller.
	errExpenseLineInvalid = errors.New("expense line is invalid")
	// errExpenseLineItem reports a line that references an item the caller may
	// not see through the inventory port.
	errExpenseLineItem = errors.New("expense line item is unavailable")
)

// validateExpenseFields validates extras against the organization allowlist
// and, when lines are supplied, enforces the expense_lines_enabled capability
// and every referenced item through ItemPort (ADR-052, ADR-053).
func validateExpenseFields(ctx context.Context, store Store, items ItemPort, extras map[string]any, lines []ExpenseLine) error {
	config, err := store.GetFieldConfig(ctx)
	if err != nil {
		return fmt.Errorf("%w: %v", errExpenseFieldConfig, err)
	}
	if err := ValidateExtras(extras, config.Fields); err != nil {
		return err
	}
	if len(lines) == 0 {
		return nil
	}
	if !config.ExpenseLinesEnabled {
		return errExpenseLinesDisabled
	}
	for _, line := range lines {
		if line.Quantity <= 0 || line.UnitPrice < 0 || line.TotalPrice < 0 {
			return fmt.Errorf("%w: quantity must be positive and prices must not be negative", errExpenseLineInvalid)
		}
		if line.ItemID == nil || *line.ItemID == "" {
			continue
		}
		itemID, err := uuid.Parse(*line.ItemID)
		if err != nil {
			return fmt.Errorf("%w: item_id must be a UUID", errExpenseLineInvalid)
		}
		if items == nil {
			return fmt.Errorf("%w: item lookup is unavailable", errExpenseLineItem)
		}
		if _, err := items.GetItem(ctx, itemID); err != nil {
			return fmt.Errorf("%w: %v", errExpenseLineItem, err)
		}
	}
	return nil
}
