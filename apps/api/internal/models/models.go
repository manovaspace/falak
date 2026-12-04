package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	RoleDeveloper   = "developer"
	RoleSystemAdmin = "developer"
	RoleAdmin       = "admin"
	RoleSupervisor  = "supervisor"
	RoleStaff       = "staff"
)

type Category struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	ParentID  *uuid.UUID `json:"parent_id,omitempty" db:"parent_id"`
	Slug      string     `json:"slug" db:"slug"`
	NameFA    string     `json:"name_fa" db:"name_fa"`
	NameEN    string     `json:"name_en" db:"name_en"`
	Icon      string     `json:"icon_slug" db:"icon"`
	SortOrder int        `json:"sort_order" db:"sort_order"`
	Path      string     `json:"path" db:"path"`
	Depth     int        `json:"depth" db:"depth"`
	IsActive  bool       `json:"active" db:"is_active"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

type Location struct {
	ID                uuid.UUID  `json:"id" db:"id"`
	SiteID            uuid.UUID  `json:"site_id" db:"site_id"`
	ParentID          *uuid.UUID `json:"parent_id,omitempty" db:"parent_id"`
	Code              string     `json:"code" db:"code"`
	NameFA            string     `json:"name_fa" db:"name_fa"`
	NameEN            string     `json:"name_en" db:"name_en"`
	Type              string     `json:"type" db:"type"`
	Path              string     `json:"path" db:"path"`
	IsActive          bool       `json:"is_active" db:"is_active"`
	IsFacility        bool       `json:"is_facility" db:"is_facility"`
	ZoneSlug          string     `json:"zone_slug" db:"zone_slug"`
	ClassSlug         string     `json:"class_slug" db:"class_slug"`
	StorageCapability *string    `json:"storage_capability,omitempty" db:"storage_capability"`
	Depth             int        `json:"depth" db:"depth"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updated_at"`
	// ItemCount is the number of items with non-zero stock here. Omitted when
	// the caller may not read stock, and at locations outside its grant.
	ItemCount *int `json:"item_count,omitempty" db:"item_count"`
}

type Item struct {
	ID                 uuid.UUID      `json:"id" db:"id"`
	CategoryID         uuid.UUID      `json:"category_id" db:"category_id"`
	CategorySlug       string         `json:"category_slug" db:"category_slug"`
	SKU                string         `json:"sku" db:"sku"`
	NameFA             string         `json:"name_fa" db:"name_fa"`
	NameEN             string         `json:"name_en" db:"name_en"`
	Unit               string         `json:"unit" db:"unit"`
	MinThreshold       float64        `json:"min_threshold" db:"min_threshold"`
	WarnThreshold      *float64       `json:"warn_threshold,omitempty" db:"warn_threshold"`
	TargetStock        float64        `json:"target_stock" db:"target_stock"`
	StorageRequirement string         `json:"storage_requirement" db:"storage_requirement"`
	ImageSlug          *string        `json:"image_slug,omitempty" db:"image_slug"`
	Glyph              string         `json:"glyph" db:"glyph"`
	Color              string         `json:"color" db:"color"`
	Extras             map[string]any `json:"extras,omitempty" db:"extras"`
	IsActive           bool           `json:"is_active" db:"is_active"`
	CreatedAt          time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at" db:"updated_at"`
	// CurrentStock and StockStatus are set by the item list only. Without a
	// location filter they cover the caller's scope; with location_id they cover
	// that location. Both are omitted when the caller may not read stock.
	CurrentStock *float64 `json:"current_stock,omitempty" db:"current_stock"`
	StockStatus  *string  `json:"stock_status,omitempty" db:"stock_status"`
}

type ItemLocationSettings struct {
	ID            uuid.UUID `json:"id" db:"id"`
	ItemID        uuid.UUID `json:"item_id" db:"item_id"`
	LocationID    uuid.UUID `json:"location_id" db:"location_id"`
	MinThreshold  float64   `json:"min_threshold" db:"min_threshold"`
	WarnThreshold *float64  `json:"warn_threshold,omitempty" db:"warn_threshold"`
	TargetStock   float64   `json:"target_stock" db:"target_stock"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

const (
	MovementInbound     = "INBOUND"
	MovementOutbound    = "OUTBOUND"
	MovementConsume     = "CONSUME"
	MovementWaste       = "WASTE"
	MovementAdjustment  = "ADJUSTMENT"
	MovementTransferIn  = "TRANSFER_IN"
	MovementTransferOut = "TRANSFER_OUT"
)

type StockMovement struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	ItemID       uuid.UUID  `json:"item_id" db:"item_id"`
	LocationID   uuid.UUID  `json:"location_id" db:"location_id"`
	MovementType string     `json:"movement_type" db:"movement_type"`
	Quantity     float64    `json:"quantity" db:"quantity"`
	ReferenceID  *string    `json:"reference_id,omitempty" db:"reference_id"`
	BatchID      *uuid.UUID `json:"batch_id,omitempty" db:"batch_id"`
	OperatorID   string     `json:"operator_id" db:"operator_id"`
	OperatorName string     `json:"operator_name" db:"operator_name"`
	Notes        *string    `json:"notes,omitempty" db:"notes"`
	ReasonCode   *string    `json:"reason_code,omitempty" db:"reason_code"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
}

const (
	StockStatusNegative = "NEGATIVE_STOCK"
	StockStatusOutOf    = "OUT_OF_STOCK"
	StockStatusLow      = "LOW_STOCK"
	StockStatusNormal   = "NORMAL"
)

type InventoryBalance struct {
	ItemID         uuid.UUID  `json:"item_id" db:"item_id"`
	LocationID     uuid.UUID  `json:"location_id" db:"location_id"`
	ItemNameFA     string     `json:"item_name_fa" db:"item_name_fa"`
	ItemNameEN     string     `json:"item_name_en" db:"item_name_en"`
	Unit           string     `json:"unit" db:"unit"`
	MinThreshold   float64    `json:"min_threshold" db:"min_threshold"`
	WarnThreshold  *float64   `json:"warn_threshold,omitempty" db:"warn_threshold"`
	TargetStock    float64    `json:"target_stock" db:"target_stock"`
	CurrentStock   float64    `json:"current_stock" db:"current_stock"`
	StockStatus    string     `json:"stock_status" db:"stock_status"`
	LastMovementAt *time.Time `json:"last_movement_at,omitempty" db:"last_movement_at"`
}

const (
	InventoryActionReceive  = "receive"
	InventoryActionTransfer = "transfer"
	InventoryActionWaste    = "waste"
	InventoryActionConsume  = "consume"
	InventoryActionAdjust   = "adjust"
)

// MovementBatchRequest records one inventory workflow atomically. RequestID
// makes retries safe when the server committed but the client lost the reply.
type MovementBatchRequest struct {
	RequestID  uuid.UUID            `json:"request_id"`
	Action     string               `json:"action"`
	Entries    []MovementBatchEntry `json:"entries"`
	Notes      *string              `json:"notes,omitempty"`
	ReasonCode *string              `json:"reason_code,omitempty"`
	// SupplierPartyID and InvoiceLater apply to a receive only (ADR-082, receive
	// first). An invoice-later receive is projected by finance as unbilled.
	SupplierPartyID *uuid.UUID `json:"supplier_party_id,omitempty"`
	InvoiceLater    bool       `json:"invoice_later,omitempty"`
}

type MovementBatchEntry struct {
	ItemID         uuid.UUID  `json:"item_id"`
	LocationID     *uuid.UUID `json:"location_id,omitempty"`
	FromLocationID *uuid.UUID `json:"from_location_id,omitempty"`
	ToLocationID   *uuid.UUID `json:"to_location_id,omitempty"`
	Quantity       float64    `json:"quantity,omitempty"`
	PhysicalCount  *float64   `json:"physical_count,omitempty"`
	ReasonCode     *string    `json:"reason_code,omitempty"`
	Notes          *string    `json:"notes,omitempty"`
}

type MovementBatch struct {
	ID        uuid.UUID       `json:"id"`
	RequestID uuid.UUID       `json:"request_id"`
	Action    string          `json:"action"`
	CreatedAt time.Time       `json:"created_at"`
	Movements []StockMovement `json:"movements"`
	// Supplier carries the supplier's display name only. Party identifiers and
	// payment details are never part of a movement answer.
	Supplier     *MovementBatchSupplier `json:"supplier,omitempty"`
	InvoiceLater bool                   `json:"invoice_later,omitempty"`
}

// MovementBatchSupplier is the supplier of a receive, by name (receive first).
type MovementBatchSupplier struct {
	Name string `json:"name"`
}

type CategoryInput struct {
	ParentID  *uuid.UUID `json:"parent_id,omitempty"`
	Slug      string     `json:"slug"`
	NameFA    string     `json:"name_fa"`
	Icon      string     `json:"icon_slug"`
	SortOrder int        `json:"sort_order"`
}

type LocationInput struct {
	SiteID            uuid.UUID  `json:"site_id"`
	ParentID          *uuid.UUID `json:"parent_id,omitempty"`
	Code              string     `json:"code"`
	NameFA            string     `json:"name_fa"`
	Type              string     `json:"type"`
	ZoneSlug          string     `json:"zone_slug"`
	ClassSlug         string     `json:"class_slug"`
	StorageCapability *string    `json:"storage_capability,omitempty"`
	IsFacility        bool       `json:"is_facility"`
}

type ItemInput struct {
	CategoryID         uuid.UUID `json:"category_id"`
	SKU                string    `json:"sku"`
	NameFA             string    `json:"name_fa"`
	Unit               string    `json:"unit"`
	MinThreshold       float64   `json:"min_threshold"`
	WarnThreshold      *float64  `json:"warn_threshold,omitempty"`
	StorageRequirement string    `json:"storage_requirement"`
	ImageSlug          *string   `json:"image_slug,omitempty"`
	Glyph              string    `json:"glyph,omitempty"`
	Color              string    `json:"color,omitempty"`
	// Extras carries the organization's configured optional fields (ADR-053).
	Extras map[string]any `json:"extras,omitempty"`
}

type ItemLocationSettingsInput struct {
	MinThreshold  float64  `json:"min_threshold"`
	WarnThreshold *float64 `json:"warn_threshold,omitempty"`
}

type Reason struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Slug      *string   `json:"slug,omitempty" db:"slug"`
	NameFa    string    `json:"name_fa" db:"name_fa"`
	NameEn    string    `json:"name_en" db:"name_en"`
	Type      string    `json:"type" db:"type"`
	IsOther   bool      `json:"is_other" db:"is_other"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type ReasonInput struct {
	Slug    *string `json:"slug,omitempty"`
	NameFa  string  `json:"name_fa"`
	Type    string  `json:"type"`
	IsOther bool    `json:"is_other"`
}
