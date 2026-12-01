package discrepancies

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

// Port is the cross-module Go port (ADR-052) other modules call to open,
// self-close, resolve, or dismiss discrepancy records.
type Port interface {
	Open(ctx context.Context, input OpenInput) (Discrepancy, error)
	OpenTx(ctx context.Context, tx *sql.Tx, input OpenInput) (Discrepancy, error)
	CloseBySource(ctx context.Context, source refs.Ref, closingRef refs.Ref, actor, note string) (int, error)
	CloseBySourceTx(ctx context.Context, tx *sql.Tx, source refs.Ref, closingRef refs.Ref, actor, note string) (int, error)
	Resolve(ctx context.Context, id uuid.UUID, input ResolveInput) (Discrepancy, error)
	Dismiss(ctx context.Context, id uuid.UUID, input DismissInput) (Discrepancy, error)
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
	Summary(ctx context.Context, siteID *uuid.UUID, scope SiteScopeFilter) (Summary, error)
	UpsertTolerance(ctx context.Context, tol Tolerance) (Tolerance, error)
	GetTolerance(ctx context.Context, targetType string, targetID uuid.UUID) (Tolerance, error)
}
