package expenses

import (
	"context"
	"database/sql"
	"time"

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

// PeriodChecker reports whether an instant falls in a closed fiscal period for
// the organization (ADR-088). Until M8 adds fiscal periods, a nil checker
// treats every period as open.
type PeriodChecker interface {
	IsPeriodClosed(ctx context.Context, orgID uuid.UUID, at time.Time) (bool, error)
}

// LedgerRepostEvent carries the facts M8 (#460) needs to reverse the previous
// journal entry and post the new one (or reverse on void) inside the same
// database transaction as the revision.
type LedgerRepostEvent struct {
	OrgID     uuid.UUID
	ExpenseID uuid.UUID
	Action    string
	Revision  int
	Actor     string
	Before    map[string]any
	After     map[string]any
}

// LedgerReposter is the M8 (#460) seam invoked inside the write transaction
// when a posted expense is edited, restored, or voided. A nil reposter is a
// no-op until the ledger exists.
type LedgerReposter interface {
	RepostExpenseTx(ctx context.Context, tx *sql.Tx, event LedgerRepostEvent) error
}

// PartyRole is the closed set of party relationship roles from parties (ADR-081).
type PartyRole string

const (
	PartyRoleStaff     PartyRole = "staff"
	PartyRoleSupplier  PartyRole = "supplier"
	PartyRoleCustomer  PartyRole = "customer"
	PartyRoleLandlord  PartyRole = "landlord"
	PartyRoleOwner     PartyRole = "owner"
	PartyRoleCourier   PartyRole = "courier"
	PartyRoleAuthority PartyRole = "authority"
)

// PartyReader resolves core organization parties through parties ports without
// reading parties tables directly (ADR-052, ADR-081).
type PartyReader interface {
	PartyExists(ctx context.Context, id uuid.UUID) (bool, error)
	PartyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
	PartyRoles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]PartyRole, error)
	PartyPaymentDetailBelongsToParty(ctx context.Context, partyID, detailID uuid.UUID) (bool, error)
}

// AccountMovementReader supplies a money account's opening balance and posted,
// non-void movements for dynamic balance derivation. Entries (#493) and
// payments (#494) will implement this port; until then, a nil reader treats
// accounts as having no movements yet.
type AccountMovementReader interface {
	ListAccountMovements(ctx context.Context, accountID uuid.UUID) (openingMinor int64, movements []AccountMovement, err error)
}

// PartySyncPort mirrors one-release /providers and /accounts writes into the
// core parties directory inside the same SQL transaction without cross-module
// SQL (ADR-052).
type PartySyncPort interface {
	SyncProviderPartyTx(ctx context.Context, tx *sql.Tx, id uuid.UUID, name string, description, phone *string, isActive bool, actor string) error
	EnsureAccountHolderPartyTx(ctx context.Context, tx *sql.Tx, holderName, actor string) (uuid.UUID, error)
}
