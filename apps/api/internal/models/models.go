package models

import (
	"time"

	"github.com/google/uuid"
)

// Category represents an item category in the inventory system.
type Category struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Slug      string    `json:"slug" db:"slug"`
	NameFA    string    `json:"name_fa" db:"name_fa"`
	NameEN    string    `json:"name_en" db:"name_en"`
	Icon      string    `json:"icon" db:"icon"`
	SortOrder int       `json:"sort_order" db:"sort_order"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Location represents a hierarchical storage location with ltree path and parent_id.
type Location struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	ParentID  *uuid.UUID `json:"parent_id,omitempty" db:"parent_id"`
	Code      string     `json:"code" db:"code"`
	NameFA    string     `json:"name_fa" db:"name_fa"`
	NameEN    string     `json:"name_en" db:"name_en"`
	Type      string     `json:"type" db:"type"` // STORAGE, KITCHEN, BAR
	Path      string     `json:"path" db:"path"` // ltree path, e.g. rest.cold_room.freezer_1.shelf_b
	IsActive  bool       `json:"is_active" db:"is_active"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

// Item represents an inventory SKU item.
type Item struct {
	ID           uuid.UUID `json:"id" db:"id"`
	CategoryID   uuid.UUID `json:"category_id" db:"category_id"`
	SKU          string    `json:"sku" db:"sku"`
	NameFA       string    `json:"name_fa" db:"name_fa"`
	NameEN       string    `json:"name_en" db:"name_en"`
	Unit         string    `json:"unit" db:"unit"` // kg, g, l, pcs, box, pack
	MinThreshold float64   `json:"min_threshold" db:"min_threshold"`
	TargetStock  float64   `json:"target_stock" db:"target_stock"`
	CostPerUnit  float64   `json:"cost_per_unit" db:"cost_per_unit"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// ItemLocationSettings represents per-location threshold limits for an item.
type ItemLocationSettings struct {
	ID           uuid.UUID `json:"id" db:"id"`
	ItemID       uuid.UUID `json:"item_id" db:"item_id"`
	LocationID   uuid.UUID `json:"location_id" db:"location_id"`
	MinThreshold float64   `json:"min_threshold" db:"min_threshold"`
	TargetStock  float64   `json:"target_stock" db:"target_stock"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// MovementType constants
const (
	MovementInbound     = "INBOUND"
	MovementOutbound    = "OUTBOUND"
	MovementWaste       = "WASTE"
	MovementAdjustment  = "ADJUSTMENT"
	MovementTransferIn  = "TRANSFER_IN"
	MovementTransferOut = "TRANSFER_OUT"
)

// StockMovement represents an immutable append-only audit ledger entry.
type StockMovement struct {
	ID           uuid.UUID `json:"id" db:"id"`
	ItemID       uuid.UUID `json:"item_id" db:"item_id"`
	LocationID   uuid.UUID `json:"location_id" db:"location_id"`
	MovementType string    `json:"movement_type" db:"movement_type"`
	Quantity     float64   `json:"quantity" db:"quantity"`
	ReferenceID  *string   `json:"reference_id,omitempty" db:"reference_id"`
	OperatorID   string    `json:"operator_id" db:"operator_id"`
	OperatorName string    `json:"operator_name" db:"operator_name"`
	Notes        *string   `json:"notes,omitempty" db:"notes"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// StockStatus constants
const (
	StockStatusNegative = "NEGATIVE_STOCK"
	StockStatusOutOf    = "OUT_OF_STOCK"
	StockStatusLow      = "LOW_STOCK"
	StockStatusNormal   = "NORMAL"
)

// InventoryBalance represents real-time aggregated balance per item and location.
type InventoryBalance struct {
	ItemID         uuid.UUID  `json:"item_id" db:"item_id"`
	LocationID     uuid.UUID  `json:"location_id" db:"location_id"`
	ItemNameFA     string     `json:"item_name_fa" db:"item_name_fa"`
	ItemNameEN     string     `json:"item_name_en" db:"item_name_en"`
	Unit           string     `json:"unit" db:"unit"`
	MinThreshold   float64    `json:"min_threshold" db:"min_threshold"`
	TargetStock    float64    `json:"target_stock" db:"target_stock"`
	CurrentStock   float64    `json:"current_stock" db:"current_stock"`
	StockStatus    string     `json:"stock_status" db:"stock_status"`
	LastMovementAt *time.Time `json:"last_movement_at,omitempty" db:"last_movement_at"`
}

// CreateMovementRequest represents payload for creating a new stock movement.
type CreateMovementRequest struct {
	ItemID       uuid.UUID `json:"item_id"`
	LocationID   uuid.UUID `json:"location_id"`
	MovementType string    `json:"movement_type"`
	Quantity     float64   `json:"quantity"`
	ReferenceID  *string   `json:"reference_id,omitempty"`
	OperatorID   string    `json:"operator_id"`
	OperatorName string    `json:"operator_name"`
	Notes        *string   `json:"notes,omitempty"`
}
