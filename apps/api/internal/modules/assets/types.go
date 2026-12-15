package assets

import (
	"time"

	"github.com/google/uuid"
)

// Ownership says who owns an asset (design section 3).
const (
	OwnershipOwned     = "owned"
	OwnershipLeased    = "leased"
	OwnershipLandlord  = "landlord"
	OwnershipOwnerLent = "owner_lent"
)

// Acquisition says how an asset entered the organization.
const (
	AcquisitionPurchase          = "purchase"
	AcquisitionOpening           = "opening"
	AcquisitionOwnerContribution = "owner_contribution"
	AcquisitionDonation          = "donation"
	AcquisitionFound             = "found"
)

// Event kinds written to asset_events.
const (
	EventAcquired      = "acquired"
	EventEdited        = "edited"
	EventMoved         = "moved"
	EventAssigned      = "assigned"
	EventStatusChanged = "status_changed"
	EventDisposed      = "disposed"
)

// Class is one asset group («گروه اموال»), such as fridges or ovens.
type Class struct {
	ID                  uuid.UUID `json:"id"`
	Name                string    `json:"name"`
	UsefulLifeMonths    *int32    `json:"useful_life_months"`
	DepreciationMethod  string    `json:"depreciation_method"`
	ResidualPercent     *int32    `json:"residual_percent"`
	ServiceIntervalDays *int32    `json:"service_interval_days"`
	IsActive            bool      `json:"is_active"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// Asset is one identified asset, or a group of identical units when Quantity > 1.
// CostMinorUnits is nil when the caller may not see cost; CostMasked says so.
type Asset struct {
	ID               uuid.UUID     `json:"id"`
	ClassID          uuid.UUID     `json:"class_id"`
	Code             string        `json:"code"`
	Name             string        `json:"name"`
	Brand            *string       `json:"brand"`
	Model            *string       `json:"model"`
	Serial           *string       `json:"serial"`
	SiteID           uuid.UUID     `json:"site_id"`
	LocationLabel    *string       `json:"location_label"`
	CustodianPartyID *uuid.UUID    `json:"custodian_party_id"`
	Ownership        string        `json:"ownership"`
	AcquiredOn       string        `json:"acquired_on"`
	Acquisition      string        `json:"acquisition"`
	CostMinorUnits   *int64        `json:"cost_minor_units"`
	CostMasked       bool          `json:"cost_masked"`
	Quantity         int32         `json:"quantity"`
	WarrantyUntil    *string       `json:"warranty_until"`
	InsuredUntil     *string       `json:"insured_until"`
	InsuranceRef     *string       `json:"insurance_ref"`
	Status           Status        `json:"status"`
	StatusAt         time.Time     `json:"status_at"`
	DisposalKind     *DisposalKind `json:"disposal_kind"`
	Notes            *string       `json:"notes"`
	// QRPayload is the text printed in the tag QR label. Set by the read
	// handlers (see qrPayloadFor); empty and omitted on write responses.
	QRPayload string    `json:"qr_payload,omitempty"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Event is one append-only history row for an asset.
type Event struct {
	ID                uuid.UUID  `json:"id"`
	AssetID           uuid.UUID  `json:"asset_id"`
	Kind              string     `json:"kind"`
	OccurredAt        time.Time  `json:"occurred_at"`
	ActorSubject      string     `json:"actor_subject"`
	FromSiteID        *uuid.UUID `json:"from_site_id"`
	ToSiteID          *uuid.UUID `json:"to_site_id"`
	FromLocationLabel *string    `json:"from_location_label"`
	ToLocationLabel   *string    `json:"to_location_label"`
	FromCustodianID   *uuid.UUID `json:"from_custodian_party_id"`
	ToCustodianID     *uuid.UUID `json:"to_custodian_party_id"`
	FromStatus        *string    `json:"from_status"`
	ToStatus          *string    `json:"to_status"`
	DisposalKind      *string    `json:"disposal_kind"`
	Note              *string    `json:"note"`
}

// SiteScopeFilter limits list reads to the sites the caller may see. Restrict
// false means every site.
type SiteScopeFilter struct {
	Restrict bool
	SiteIDs  []uuid.UUID
}

// ListFilter is the asset list query after parsing.
type ListFilter struct {
	Scope    SiteScopeFilter
	SiteID   *uuid.UUID
	ClassID  *uuid.UUID
	Status   string
	Search   string
	From     *time.Time
	To       *time.Time
	Page     int
	PageSize int
}
