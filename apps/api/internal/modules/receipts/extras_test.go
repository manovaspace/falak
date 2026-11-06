package receipts

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type receiptFieldConfigStore struct {
	Store
	config OrgFieldConfig
}

func (s receiptFieldConfigStore) GetFieldConfig(context.Context) (OrgFieldConfig, error) {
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

// TestExtrasValidationRejectsUnknownFields pins ADR-053 for a receipt: an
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

// TestReceiptLinesRequireOrganizationCapability pins the receipt_lines_enabled
// rule: the table exists for every tenant, but writes accept lines only when
// the organization has enabled the capability.
func TestReceiptLinesRequireOrganizationCapability(t *testing.T) {
	ctx := context.Background()
	line := ReceiptLine{Description: "Sugar", Quantity: 2, UnitPrice: 10, TotalPrice: 20}

	disabled := receiptFieldConfigStore{config: OrgFieldConfig{ReceiptLinesEnabled: false}}
	if err := validateReceiptFields(ctx, disabled, nil, nil, []ReceiptLine{line}); !errors.Is(err, errReceiptLinesDisabled) {
		t.Fatalf("error = %v, want errReceiptLinesDisabled", err)
	} else if err.Error() != "receipt lines are not enabled for this organization" {
		t.Fatalf("error = %q, want the capability message", err)
	}

	enabled := receiptFieldConfigStore{config: OrgFieldConfig{ReceiptLinesEnabled: true}}
	if err := validateReceiptFields(ctx, enabled, nil, nil, []ReceiptLine{line}); err != nil {
		t.Fatalf("enabled capability rejected a line without an item: %v", err)
	}

	itemID := uuid.New()
	withItem := line
	withItem.ItemID = pointerString(itemID.String())
	port := fakeItemPort{items: map[uuid.UUID]InventoryItem{
		itemID: {ID: itemID, SKU: "SUGAR", NameFA: "شکر", Unit: "kg"},
	}}
	if err := validateReceiptFields(ctx, enabled, port, nil, []ReceiptLine{withItem}); err != nil {
		t.Fatalf("enabled capability rejected a known item: %v", err)
	}

	unknown := withItem
	unknown.ItemID = pointerString(uuid.NewString())
	if err := validateReceiptFields(ctx, enabled, port, nil, []ReceiptLine{unknown}); !errors.Is(err, errReceiptLineItem) {
		t.Fatalf("error = %v, want errReceiptLineItem", err)
	}
}

func pointerString(value string) *string { return &value }
