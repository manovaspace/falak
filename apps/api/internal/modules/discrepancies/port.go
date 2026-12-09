package discrepancies

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

// Notifier emits in-app notifications without coupling discrepancies to
// notifications SQL (ADR-052).
type Notifier interface {
	Notify(ctx context.Context, input NotificationInput) (int, error)
}

// RecipientResolver resolves active, non-expired member subjects eligible to
// receive notifications for a discrepancy (ADR-052).
type RecipientResolver interface {
	ResolveResolvers(ctx context.Context, siteID *uuid.UUID) ([]string, error)
	ResolveRoleHolders(ctx context.Context, roleKey string, siteID *uuid.UUID) ([]string, error)
	SubjectActive(ctx context.Context, subject string) (bool, error)
}

// OrgLister returns organization IDs scanned by the daily ageing sweep.
type OrgLister interface {
	ListOrgIDs(ctx context.Context) ([]uuid.UUID, error)
}

// OverdueNotifier scans overdue open discrepancies and emits idempotent daily notifications.
type OverdueNotifier interface {
	NotifyOverdue(ctx context.Context, orgs OrgLister, asOf time.Time) (int, error)
}

// Port is the cross-module Go port (ADR-052) other modules call to open,
// self-close, resolve, dismiss, or reassign discrepancy records.
type Port interface {
	Open(ctx context.Context, input OpenInput) (Discrepancy, error)
	OpenTx(ctx context.Context, tx *sql.Tx, input OpenInput) (Discrepancy, error)
	CloseBySource(ctx context.Context, source refs.Ref, closingRef refs.Ref, actor, note string) (int, error)
	CloseBySourceTx(ctx context.Context, tx *sql.Tx, source refs.Ref, closingRef refs.Ref, actor, note string) (int, error)
	Resolve(ctx context.Context, id uuid.UUID, input ResolveInput) (Discrepancy, error)
	Dismiss(ctx context.Context, id uuid.UUID, input DismissInput) (Discrepancy, error)
	Reassign(ctx context.Context, id uuid.UUID, input ReassignInput) (Discrepancy, error)
	StatusesByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]DiscrepancyStatusSummary, error)
	DiscrepanciesBySourceRecords(ctx context.Context, module, recordType string, recordIDs []uuid.UUID) ([]SourceRecordDiscrepancy, error)
}

// NewPort exposes store as a cross-module discrepancies.Port (ADR-052).
func NewPort(store Store) Port {
	return store
}

// Store is the persistence contract used by the HTTP handler and tests.
type Store interface {
	Port
	Get(ctx context.Context, id uuid.UUID) (Discrepancy, error)
	List(ctx context.Context, filter ListFilter) ([]Discrepancy, int, error)
	ListHistory(ctx context.Context, discrepancyID uuid.UUID) ([]HistoryEntry, error)
	Summary(ctx context.Context, siteID *uuid.UUID, scope SiteScopeFilter) (Summary, error)
	UpsertTolerance(ctx context.Context, tol Tolerance) (Tolerance, error)
	GetTolerance(ctx context.Context, targetType string, targetID uuid.UUID) (Tolerance, error)
	UpsertUnitConversion(ctx context.Context, in UpsertUnitConversionInput) (SupplierUnitConversion, error)
	GetUnitConversion(ctx context.Context, supplierPartyID, itemID uuid.UUID, supplierUnit string) (SupplierUnitConversion, error)
	ListUnitConversions(ctx context.Context, filter UnitConversionFilter) ([]SupplierUnitConversion, error)
	DeleteUnitConversion(ctx context.Context, id uuid.UUID) error
}

// ErrResolutionRefused is wrapped by an applier that refuses the source
// module's change (for example an invalid asset transition). The whole
// resolve or dismiss rolls back.
var ErrResolutionRefused = errors.New("discrepancy resolution refused")

// ErrResolutionForbidden is wrapped by an applier when the caller may not
// change the source module's records for this discrepancy.
var ErrResolutionForbidden = errors.New("discrepancy resolution forbidden")

// ResolutionEffect is handed to a ResolutionApplier inside the resolve or
// dismiss transaction. Discrepancy carries the source refs.
type ResolutionEffect struct {
	Discrepancy    Discrepancy
	ResolutionKind string
	Note           *string
	Actor          string
}

// ResolutionApplier lets the module that owns a discrepancy's source record
// apply its change in the same transaction as the resolution (ADR-052). The
// discrepancies module never writes the source module's tables itself. A nil
// applier means resolution changes nothing else.
type ResolutionApplier interface {
	ApplyResolutionTx(ctx context.Context, tx *sql.Tx, effect ResolutionEffect) error
}
