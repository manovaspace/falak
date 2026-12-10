package expenses

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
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
	SiteNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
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

	// journalBefore is the bill's journal row read before the change (payable reduction
	// action only, #693). Unexported: only the expenses module builds it.
	journalBefore *ledgerRow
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
	SearchPartyIDs(ctx context.Context, query string) ([]uuid.UUID, error)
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

// ValuationUnit describes a platform reference unit (USD, GOLD_18K_GRAM, ...).
type ValuationUnit struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Decimals int    `json:"decimals"`
}

// RateQuote represents a platform exchange quote at a moment in time.
// Staff-only authorship fields (manual_actor, manual_reason) are omitted at
// the tenant port boundary.
type RateQuote struct {
	ID            string    `json:"id"`
	UnitCode      string    `json:"unit_code"`
	RateInIRR     string    `json:"rate_in_irr"`
	QuotedAt      time.Time `json:"quoted_at"`
	FetchedAt     time.Time `json:"fetched_at"`
	Source        string    `json:"source"`
	SourceVersion string    `json:"source_version"`
	SourceKey     string    `json:"source_key"`
	IsManual      bool      `json:"is_manual"`
}

// RateQuoteFilter filters platform rate quotes for GET /api/v1/rate-quotes.
type RateQuoteFilter struct {
	UnitCode string
	From     *time.Time
	To       *time.Time
	Limit    int
	Offset   int
}

// ValuationRateReader provides cross-module read access to platform
// reference_units and rate_quotes without direct SQL on rates.* tables (ADR-052).
type ValuationRateReader interface {
	ListReferenceUnits(ctx context.Context) ([]ValuationUnit, error)
	ListRateQuotes(ctx context.Context, filter RateQuoteFilter) ([]RateQuote, int, error)
	ReferenceUnitsTx(ctx context.Context, tx sqlcgen.DBTX, codes []string) (map[string]ValuationUnit, error)
	LatestQuotesTx(ctx context.Context, tx sqlcgen.DBTX, codes []string, at time.Time) (map[string]RateQuote, error)
	QuoteSources(ctx context.Context, quoteIDs []uuid.UUID) (map[uuid.UUID]string, error)
}

// ReconciliationDiscrepancyInput carries the fields needed to open a
// reconciliation_difference discrepancy inside the caller's DB transaction.
type ReconciliationDiscrepancyInput struct {
	ReconciliationID uuid.UUID
	SiteID           *uuid.UUID
	ExpectedMinor    int64
	ActualMinor      int64
	DifferenceMinor  int64
	Unit             string
	DetectedAt       time.Time
}

// ReconciliationDiscrepancyStatus exposes only the lifecycle status and
// resolution kind of a linked discrepancy across module boundaries (ADR-052).
type ReconciliationDiscrepancyStatus struct {
	Status         string
	ResolutionKind *string
}

// ChequeBouncedDiscrepancyInput carries the fields needed to open a
// cheque_bounced discrepancy inside the caller's DB transaction (Money §15, §18.5).
type ChequeBouncedDiscrepancyInput struct {
	ChequeID      uuid.UUID
	ChequeVersion int64
	SiteID        *uuid.UUID
	AmountMinor   int64
	Currency      string
	DetectedAt    time.Time
	DueOn         *time.Time
}

// DiscrepancyWriter opens and self-closes cross-module discrepancy records
// inside the caller's SQL transaction without touching discrepancies.* tables
// directly (ADR-052, ADR-084).
type DiscrepancyWriter interface {
	OpenReconciliationDiscrepancyTx(ctx context.Context, tx *sql.Tx, input ReconciliationDiscrepancyInput) (uuid.UUID, error)
	OpenChequeBouncedDiscrepancyTx(ctx context.Context, tx *sql.Tx, input ChequeBouncedDiscrepancyInput) (uuid.UUID, error)
	CloseBySourceTx(ctx context.Context, tx *sql.Tx, source, closingRef refs.Ref, actor, note string) (int, error)
}

// DiscrepancyStatusReader resolves linked discrepancy statuses across the
// discrepancies port without exposing unpermitted discrepancy details (ADR-052).
type DiscrepancyStatusReader interface {
	ReconciliationDiscrepancyStatuses(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]ReconciliationDiscrepancyStatus, error)
}
