package expenses

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type expenseFieldConfigStore struct {
	Store
	config OrgFieldConfig
}

func (s expenseFieldConfigStore) GetFieldConfig(context.Context) (OrgFieldConfig, error) {
	return s.config, nil
}

type fakeItemPort struct {
	items map[uuid.UUID]InventoryItem
}

func (p fakeItemPort) GetItem(_ context.Context, id uuid.UUID) (*InventoryItem, error) {
	item, ok := p.items[id]
	if !ok {
		return nil, errors.New("inventory entity not found")
	}
	return &item, nil
}

// TestExtrasValidationRejectsUnknownFields pins ADR-053 for an expense: an
// extras key outside the organization allowlist is rejected by name.
func TestExtrasValidationRejectsUnknownFields(t *testing.T) {
	allowlist := []FieldDefinition{
		{Key: "supplier", Label: "Supplier", Type: "string", Required: true},
	}

	if err := ValidateExtras(map[string]any{"supplier": "A", "lot": "L1"}, allowlist); err == nil {
		t.Fatal("ValidateExtras accepted an unknown optional field")
	} else if !strings.Contains(err.Error(), `unknown optional field "lot"`) {
		t.Fatalf("error = %q, want it to name the unknown field", err)
	}

	if err := ValidateExtras(map[string]any{"supplier": "A"}, allowlist); err != nil {
		t.Fatalf("ValidateExtras rejected a configured field: %v", err)
	}
}

// TestExpenseLinesRequireOrganizationCapability pins the expense_lines_enabled
// rule: the table exists for every tenant, but writes accept lines only when
// the organization has enabled the capability.
func TestExpenseLinesRequireOrganizationCapability(t *testing.T) {
	ctx := context.Background()
	line := ExpenseLine{Description: "Sugar", Quantity: 2, UnitPrice: 10, TotalPrice: 20}

	disabled := expenseFieldConfigStore{config: OrgFieldConfig{ExpenseLinesEnabled: false}}
	if err := validateExpenseFields(ctx, disabled, nil, nil, []ExpenseLine{line}); !errors.Is(err, errExpenseLinesDisabled) {
		t.Fatalf("error = %v, want errExpenseLinesDisabled", err)
	} else if err.Error() != "expense lines are not enabled for this organization" {
		t.Fatalf("error = %q, want the capability message", err)
	}

	enabled := expenseFieldConfigStore{config: OrgFieldConfig{ExpenseLinesEnabled: true}}
	if err := validateExpenseFields(ctx, enabled, nil, nil, []ExpenseLine{line}); err != nil {
		t.Fatalf("enabled capability rejected a line without an item: %v", err)
	}

	itemID := uuid.New()
	withItem := line
	withItem.ItemID = pointerString(itemID.String())
	port := fakeItemPort{items: map[uuid.UUID]InventoryItem{
		itemID: {ID: itemID, SKU: "SUGAR", NameFA: "شکر", Unit: "kg"},
	}}
	if err := validateExpenseFields(ctx, enabled, port, nil, []ExpenseLine{withItem}); err != nil {
		t.Fatalf("enabled capability rejected a known item: %v", err)
	}

	unknown := withItem
	unknown.ItemID = pointerString(uuid.NewString())
	if err := validateExpenseFields(ctx, enabled, port, nil, []ExpenseLine{unknown}); !errors.Is(err, errExpenseLineItem) {
		t.Fatalf("error = %v, want errExpenseLineItem", err)
	}
}

func pointerString(value string) *string { return &value }
