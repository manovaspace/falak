package assets

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
)

// Revision is one entry of an asset's revision history (shared Recorder).
type Revision struct {
	ID             uuid.UUID          `json:"id"`
	AssetID        uuid.UUID          `json:"asset_id"`
	Revision       int                `json:"revision"`
	ParentRevision *int               `json:"parent_revision"`
	RestoredFrom   *int               `json:"restored_from"`
	Action         string             `json:"action"`
	ActorSubject   string             `json:"actor_subject"`
	CreatedAt      time.Time          `json:"created_at"`
	Snapshot       map[string]any     `json:"snapshot"`
	Changes        []revisions.Change `json:"changes"`
}

// Mutation changes one asset inside a transaction. Apply edits the locked row
// in place and returns an error to refuse the change; the transaction is then
// rolled back. Note and Actor are recorded on the revision and the events.
type Mutation struct {
	Actor           string
	Note            *string
	ExpectedVersion *int
	Apply           func(a *Asset) error
}

// Store persists asset classes and assets. Every method runs in the caller's
// organization (tenancy.MustOrg on the context).
type Store interface {
	ListClasses(ctx context.Context, includeInactive bool) ([]Class, error)
	GetClass(ctx context.Context, id uuid.UUID) (Class, error)
	CreateClass(ctx context.Context, c Class) (Class, error)
	UpdateClass(ctx context.Context, id uuid.UUID, apply func(c *Class) error) (Class, error)

	ListAssets(ctx context.Context, filter ListFilter) ([]Asset, int, error)
	GetAsset(ctx context.Context, id uuid.UUID) (Asset, error)
	// GetAssetByCode returns the asset with this tag code in the caller's
	// organization, or ErrNotFound. Site scope is applied by the handler.
	GetAssetByCode(ctx context.Context, code string) (Asset, error)
	CreateAsset(ctx context.Context, a Asset, actor string, note *string) (Asset, error)
	UpdateAsset(ctx context.Context, id uuid.UUID, m Mutation) (Asset, error)

	ListEvents(ctx context.Context, assetID uuid.UUID) ([]Event, error)
	ListRevisions(ctx context.Context, assetID uuid.UUID) ([]Revision, error)

	ListCounts(ctx context.Context, scope SiteScopeFilter, siteID *uuid.UUID) ([]AssetCount, error)
	GetCount(ctx context.Context, id uuid.UUID) (AssetCount, error)
	OpenCount(ctx context.Context, siteID uuid.UUID, actor string) (AssetCount, error)
	ListCountLines(ctx context.Context, countID uuid.UUID) ([]AssetCountLine, error)
	RecordCountLine(ctx context.Context, countID uuid.UUID, actor string, in LineInput) (AssetCountLine, error)
	CloseCount(ctx context.Context, countID uuid.UUID, actor string, disc CountDiscrepancies) (AssetCount, int, error)
	ApplyCountResolutionTx(ctx context.Context, tx *sql.Tx, r CountResolution) error
}
