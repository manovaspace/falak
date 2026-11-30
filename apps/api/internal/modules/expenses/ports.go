package expenses

import (
	"context"

	"github.com/google/uuid"
)

// InventoryItem is the narrow item read model expenses needs. It carries no
// inventory table access (ADR-052).
type InventoryItem struct {
	ID     uuid.UUID `json:"id"`
	SKU    string    `json:"sku"`
	NameFA string    `json:"name_fa"`
	NameEN string    `json:"name_en"`
	Unit   string    `json:"unit"`
}

// ItemPort provides cross-module item lookup without direct SQL on inventory
// tables (ADR-052).
type ItemPort interface {
	GetItem(ctx context.Context, itemID uuid.UUID) (*InventoryItem, error)
}

// SiteReader resolves core organization sites through structure ports without
// reading structure tables directly (ADR-052, ADR-080).
type SiteReader interface {
	StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error)
}
