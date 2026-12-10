package parties

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
)

// PartyKind classifies a party as a natural person or an organization.
type PartyKind string

const (
	KindPerson       PartyKind = "person"
	KindOrganization PartyKind = "organization"
)

// ValidPartyKind reports whether k is in the closed set of party kinds.
func ValidPartyKind(k PartyKind) bool {
	return k == KindPerson || k == KindOrganization
}

// PartyRole is the closed set of relationship roles a party can hold.
type PartyRole string

const (
	RoleStaff     PartyRole = "staff"
	RoleSupplier  PartyRole = "supplier"
	RoleCustomer  PartyRole = "customer"
	RoleLandlord  PartyRole = "landlord"
	RoleOwner     PartyRole = "owner"
	RoleCourier   PartyRole = "courier"
	RoleAuthority PartyRole = "authority"
)

// ValidPartyRole reports whether r is in the closed set of party roles.
func ValidPartyRole(r PartyRole) bool {
	switch r {
	case RoleStaff, RoleSupplier, RoleCustomer, RoleLandlord, RoleOwner, RoleCourier, RoleAuthority:
		return true
	default:
		return false
	}
}

// PaymentDetailKind is the closed set of immutable payment destination types.
type PaymentDetailKind string

const (
	PaymentKindCard    PaymentDetailKind = "card"
	PaymentKindIBAN    PaymentDetailKind = "iban"
	PaymentKindAccount PaymentDetailKind = "account"
)

// ValidPaymentDetailKind reports whether k is in the closed set of payment detail kinds.
func ValidPaymentDetailKind(k PaymentDetailKind) bool {
	return k == PaymentKindCard || k == PaymentKindIBAN || k == PaymentKindAccount
}

// EngagementType is the closed set of collaboration types for an engagement.
type EngagementType string

const (
	EngagementFullTime   EngagementType = "full_time"
	EngagementPartTime   EngagementType = "part_time"
	EngagementHourly     EngagementType = "hourly"
	EngagementDaily      EngagementType = "daily"
	EngagementContractor EngagementType = "contractor"
	EngagementIntern     EngagementType = "intern"
	EngagementPartner    EngagementType = "partner"
)

// ValidEngagementType reports whether t is in the closed set of engagement types.
func ValidEngagementType(t EngagementType) bool {
	switch t {
	case EngagementFullTime, EngagementPartTime, EngagementHourly, EngagementDaily, EngagementContractor, EngagementIntern, EngagementPartner:
		return true
	default:
		return false
	}
}

// Party is one business contact, person or organization, in a tenant's directory.
type Party struct {
	ID             uuid.UUID         `json:"id"`
	Kind           PartyKind         `json:"kind"`
	DisplayName    string            `json:"display_name"`
	FirstName      *string           `json:"first_name,omitempty"`
	LastName       *string           `json:"last_name,omitempty"`
	NationalCode   *string           `json:"national_code,omitempty"`
	LegalName      *string           `json:"legal_name,omitempty"`
	NationalID     *string           `json:"national_id,omitempty"`
	EconomicCode   *string           `json:"economic_code,omitempty"`
	Mobile         *string           `json:"mobile,omitempty"`
	Email          *string           `json:"email,omitempty"`
	Description    *string           `json:"description,omitempty"`
	UserSubject    *string           `json:"user_subject,omitempty"`
	IsActive       bool              `json:"is_active"`
	Version        int               `json:"version"`
	Extras         map[string]any    `json:"extras,omitempty"`
	Roles          []PartyRoleRecord `json:"roles,omitempty"`
	PaymentDetails []PaymentDetail   `json:"payment_details,omitempty"`
	Engagements    []Engagement      `json:"engagements,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	AllowedActions []string          `json:"allowed_actions"`
}

// PartyRoleRecord is one relationship role held by a party.
type PartyRoleRecord struct {
	ID        uuid.UUID `json:"id"`
	PartyID   uuid.UUID `json:"party_id"`
	Role      PartyRole `json:"role"`
	Since     *string   `json:"since,omitempty"`
	Until     *string   `json:"until,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// PaymentDetail is one immutable payment destination row for a party.
type PaymentDetail struct {
	ID                   uuid.UUID         `json:"id"`
	PartyID              uuid.UUID         `json:"party_id"`
	Kind                 PaymentDetailKind `json:"kind"`
	Value                string            `json:"value"`
	BankCode             *string           `json:"bank_code,omitempty"`
	HolderName           *string           `json:"holder_name,omitempty"`
	IsDefault            bool              `json:"is_default"`
	IsActive             bool              `json:"is_active"`
	DeactivatedAt        *time.Time        `json:"deactivated_at,omitempty"`
	DeactivatedBySubject *string           `json:"deactivated_by_subject,omitempty"`
	CreatedAt            time.Time         `json:"created_at"`
}

// Engagement is a time-bounded, optionally site-scoped collaboration of a party.
type Engagement struct {
	ID              uuid.UUID      `json:"id"`
	PartyID         uuid.UUID      `json:"party_id"`
	SiteID          *uuid.UUID     `json:"site_id,omitempty"`
	Type            EngagementType `json:"type"`
	Label           *string        `json:"label,omitempty"`
	Position        *string        `json:"position,omitempty"`
	StartsOn        *string        `json:"starts_on,omitempty"`
	EndsOn          *string        `json:"ends_on,omitempty"`
	Insured         bool           `json:"insured"`
	InsuranceNumber *string        `json:"insurance_number,omitempty"`
	IsActive        bool           `json:"is_active"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

// RevisionActor identifies who recorded a party revision.
type RevisionActor struct {
	Subject string `json:"subject"`
}

// Revision is one immutable entry in parties.party_revisions.
type Revision struct {
	Revision       int                `json:"revision"`
	ParentRevision *int               `json:"parent_revision,omitempty"`
	RestoredFrom   *int               `json:"restored_from,omitempty"`
	Action         string             `json:"action"`
	Actor          RevisionActor      `json:"actor"`
	CreatedAt      time.Time          `json:"created_at"`
	Changes        []revisions.Change `json:"changes"`
	Details        map[string]any     `json:"details,omitempty"`
	Snapshot       map[string]any     `json:"snapshot,omitempty"`
}

// SiteReader validates organization sites via structure.Port without querying
// structure tables directly (ADR-052).
type SiteReader interface {
	StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error)
}

// SiteScopeFilter restricts engagement reads to the caller's allowed sites.
type SiteScopeFilter struct {
	Restrict bool
	SiteIDs  []uuid.UUID
}

// ListPartiesFilter controls party listing and CSV export.
type ListPartiesFilter struct {
	Search          string
	Role            string
	Kind            string
	SiteID          *uuid.UUID
	IncludeInactive bool
	Page            int
	PageSize        int
}

// RoleInput adds or updates a role on a party.
type RoleInput struct {
	Role  PartyRole `json:"role"`
	Since *string   `json:"since,omitempty"`
	Until *string   `json:"until,omitempty"`
}

// PaymentDetailInput creates an immutable payment detail row.
type PaymentDetailInput struct {
	ID           *uuid.UUID        `json:"-"`
	Kind         PaymentDetailKind `json:"kind"`
	Value        string            `json:"value"`
	BankCode     *string           `json:"bank_code,omitempty"`
	HolderName   *string           `json:"holder_name,omitempty"`
	IsDefault    bool              `json:"is_default"`
	ActorSubject string            `json:"-"`
}

// EngagementInput creates an engagement on a party.
type EngagementInput struct {
	SiteID          *uuid.UUID     `json:"site_id,omitempty"`
	Type            EngagementType `json:"type"`
	Label           *string        `json:"label,omitempty"`
	Position        *string        `json:"position,omitempty"`
	StartsOn        *string        `json:"starts_on,omitempty"`
	EndsOn          *string        `json:"ends_on,omitempty"`
	Insured         bool           `json:"insured"`
	InsuranceNumber *string        `json:"insurance_number,omitempty"`
	IsActive        *bool          `json:"is_active,omitempty"`
	ActorSubject    string         `json:"-"`
}

// UpdateEngagementInput partially updates an engagement.
type UpdateEngagementInput struct {
	SetSiteID       bool            `json:"-"`
	SiteID          *uuid.UUID      `json:"site_id,omitempty"`
	Type            *EngagementType `json:"type,omitempty"`
	Label           *string         `json:"label,omitempty"`
	Position        *string         `json:"position,omitempty"`
	StartsOn        *string         `json:"starts_on,omitempty"`
	EndsOn          *string         `json:"ends_on,omitempty"`
	Insured         *bool           `json:"insured,omitempty"`
	InsuranceNumber *string         `json:"insurance_number,omitempty"`
	IsActive        *bool           `json:"is_active,omitempty"`
	ActorSubject    string          `json:"-"`
}

// CreatePartyInput creates a party and optional initial roles, payment details, and engagements.
type CreatePartyInput struct {
	ID             *uuid.UUID           `json:"-"`
	Kind           PartyKind            `json:"kind"`
	DisplayName    string               `json:"display_name"`
	FirstName      *string              `json:"first_name,omitempty"`
	LastName       *string              `json:"last_name,omitempty"`
	NationalCode   *string              `json:"national_code,omitempty"`
	LegalName      *string              `json:"legal_name,omitempty"`
	NationalID     *string              `json:"national_id,omitempty"`
	EconomicCode   *string              `json:"economic_code,omitempty"`
	Mobile         *string              `json:"mobile,omitempty"`
	Email          *string              `json:"email,omitempty"`
	Description    *string              `json:"description,omitempty"`
	IsActive       *bool                `json:"is_active,omitempty"`
	Extras         map[string]any       `json:"extras,omitempty"`
	Roles          []RoleInput          `json:"roles,omitempty"`
	PaymentDetails []PaymentDetailInput `json:"payment_details,omitempty"`
	Engagements    []EngagementInput    `json:"engagements,omitempty"`
	ActorSubject   string               `json:"-"`
}

// UpdatePartyInput updates mutable party fields under expected_version concurrency.
type UpdatePartyInput struct {
	ExpectedVersion int            `json:"expected_version"`
	Kind            *PartyKind     `json:"kind,omitempty"`
	DisplayName     *string        `json:"display_name,omitempty"`
	FirstName       *string        `json:"first_name,omitempty"`
	LastName        *string        `json:"last_name,omitempty"`
	NationalCode    *string        `json:"national_code,omitempty"`
	LegalName       *string        `json:"legal_name,omitempty"`
	NationalID      *string        `json:"national_id,omitempty"`
	EconomicCode    *string        `json:"economic_code,omitempty"`
	Mobile          *string        `json:"mobile,omitempty"`
	Email           *string        `json:"email,omitempty"`
	Description     *string        `json:"description,omitempty"`
	IsActive        *bool          `json:"is_active,omitempty"`
	Extras          map[string]any `json:"extras,omitempty"`
	SetExtras       bool           `json:"-"`
	ActorSubject    string         `json:"-"`
}

// MergePartyInput merges source_party_id into the target party.
type MergePartyInput struct {
	SourcePartyID uuid.UUID `json:"source_party_id"`
	ActorSubject  string    `json:"-"`
}

// Store persists and queries the core party directory.
type Store interface {
	refs.Describer

	ListParties(ctx context.Context, filter ListPartiesFilter) ([]Party, int, error)
	GetParty(ctx context.Context, id uuid.UUID) (Party, error)
	CreateParty(ctx context.Context, input CreatePartyInput) (Party, error)
	UpdateParty(ctx context.Context, id uuid.UUID, input UpdatePartyInput) (Party, error)
	LinkMember(ctx context.Context, partyID uuid.UUID, subject, actor string) (Party, error)
	MergeParties(ctx context.Context, targetID uuid.UUID, input MergePartyInput) (Party, error)

	AddRole(ctx context.Context, partyID uuid.UUID, input RoleInput, actor string) (PartyRoleRecord, error)
	RemoveRole(ctx context.Context, partyID uuid.UUID, role PartyRole, actor string) error

	ListPaymentDetails(ctx context.Context, partyID uuid.UUID, includeInactive bool) ([]PaymentDetail, error)
	AddPaymentDetail(ctx context.Context, partyID uuid.UUID, input PaymentDetailInput) (PaymentDetail, error)
	ReplacePaymentDetail(ctx context.Context, partyID, detailID uuid.UUID, input PaymentDetailInput) (PaymentDetail, error)
	DeactivatePaymentDetail(ctx context.Context, partyID, detailID uuid.UUID, actor string) error

	ListEngagements(ctx context.Context, partyID uuid.UUID, scope SiteScopeFilter, includeInactive bool) ([]Engagement, error)
	GetEngagement(ctx context.Context, partyID, engagementID uuid.UUID) (Engagement, error)
	AddEngagement(ctx context.Context, partyID uuid.UUID, input EngagementInput) (Engagement, error)
	UpdateEngagement(ctx context.Context, partyID, engagementID uuid.UUID, input UpdateEngagementInput) (Engagement, error)

	ListRevisions(ctx context.Context, partyID uuid.UUID) ([]Revision, error)
	GetRevision(ctx context.Context, partyID uuid.UUID, revision int) (Revision, error)

	ExportParties(ctx context.Context, filter ListPartiesFilter) ([]Party, error)
	LookupPartyNames(ctx context.Context, filter PartyLookupFilter) ([]PartyLookupRecord, error)

	// Invitation and member linking ports (used by identity).
	ValidateInviteParty(ctx context.Context, partyID uuid.UUID) error
	LinkAcceptedInviteParty(ctx context.Context, partyID uuid.UUID, subject, displayName, phone, email string) error
	EnsureMemberParty(ctx context.Context, subject, displayName, phone, email string) (uuid.UUID, error)
	PartyIDsBySubjects(ctx context.Context, subjects []string) (map[string]uuid.UUID, error)

	PartyExists(ctx context.Context, id uuid.UUID) (bool, error)
	PartyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
	SearchPartyIDs(ctx context.Context, query string) ([]uuid.UUID, error)
	PartyRoles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]PartyRole, error)
	PartyPaymentDetailBelongsToParty(ctx context.Context, partyID, detailID uuid.UUID) (bool, error)

	// One-release /api/v1/providers and /api/v1/accounts sync ports (used by expenses).
	SyncProviderPartyTx(ctx context.Context, tx *sql.Tx, id uuid.UUID, name string, description, phone *string, isActive bool, actor string) error
	EnsureAccountHolderPartyTx(ctx context.Context, tx *sql.Tx, holderName, actor string) (uuid.UUID, error)
}
