package branding

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ErrAssetNotFound reports that the organization has no stored logo or icon.
var ErrAssetNotFound = errors.New("branding asset not found")

// Record is one organization's stored branding. Null colors mean the platform
// defaults; null keys mean the platform default image.
type Record struct {
	OrgID             uuid.UUID
	DisplayName       *string
	PrimaryColor      *string
	AccentColor       *string
	PrimaryForeground *string
	LogoKey           *string
	IconKey           *string
	UpdatedBy         string
	UpdatedAt         time.Time
}

// UpdateInput is the full metadata replacement made by PUT /branding.
type UpdateInput struct {
	DisplayName       *string
	PrimaryColor      string
	AccentColor       *string
	PrimaryForeground string
	UpdatedBy         string
}

// ObjectLifecycle reserves capacity and changes object state with branding references.
type ObjectLifecycle interface {
	Reserve(context.Context, storageobjects.Upload) (storageobjects.Ticket, error)
	Upload(context.Context, storageobjects.Ticket, io.Reader) error
	RetainTx(context.Context, *sql.Tx, storageobjects.Ticket, storageobjects.Reference) error
	RetireTx(context.Context, *sql.Tx, string) error
	Abandon(context.Context, storageobjects.Ticket) error
}

// StorageObject is a current branding reference for legacy reconciliation.
type StorageObject struct {
	Kind      AssetKind
	ObjectKey string
}

// Store is the Postgres and object-storage strategy for branding. Every
// database query filters by the organization in the request context.
type Store struct {
	db        *sql.DB
	queries   *sqlcgen.Queries
	objects   storage.ObjectStore
	lifecycle ObjectLifecycle
}

// NewStore builds the store over an already-open database and the environment's
// object store. objects may be nil in a process that serves metadata only, such
// as the identity service's session response.
func NewStore(db *sql.DB, objects storage.ObjectStore) *Store {
	return &Store{db: db, queries: sqlcgen.New(db), objects: objects}
}

// WithObjectLifecycle configures durable accounting before the store serves requests.
func (s *Store) WithObjectLifecycle(lifecycle ObjectLifecycle) *Store {
	s.lifecycle = lifecycle
	return s
}

// ListStorageObjects returns actual stored keys for the request organization.
func (s *Store) ListStorageObjects(ctx context.Context) ([]StorageObject, error) {
	record, err := s.Get(ctx)
	if err != nil {
		return nil, err
	}
	objects := make([]StorageObject, 0, 2)
	if record.LogoKey != nil {
		objects = append(objects, StorageObject{Kind: AssetLogo, ObjectKey: *record.LogoKey})
	}
	if record.IconKey != nil {
		objects = append(objects, StorageObject{Kind: AssetIcon, ObjectKey: *record.IconKey})
	}
	return objects, nil
}

// Get returns the organization's branding, or defaults when nothing is stored.
func (s *Store) Get(ctx context.Context) (Record, error) {
	orgID := tenancy.MustOrg(ctx)
	row, err := s.queries.GetOrgBranding(ctx, orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{OrgID: orgID}, nil
	}
	if err != nil {
		return Record{}, fmt.Errorf("read organization branding: %w", err)
	}
	return recordFromRow(row), nil
}

// Update replaces the metadata and leaves the stored images untouched.
func (s *Store) Update(ctx context.Context, input UpdateInput) (Record, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Record{}, fmt.Errorf("begin branding update: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	row, err := sqlcgen.New(tx).UpsertOrgBranding(ctx, sqlcgen.UpsertOrgBrandingParams{
		OrgID:             orgID,
		DisplayName:       nullString(input.DisplayName),
		PrimaryColor:      nullString(&input.PrimaryColor),
		AccentColor:       nullString(input.AccentColor),
		PrimaryForeground: nullString(&input.PrimaryForeground),
		UpdatedBy:         input.UpdatedBy,
	})
	if err != nil {
		return Record{}, fmt.Errorf("write organization branding: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Record{}, fmt.Errorf("commit organization branding: %w", err)
	}
	record := recordFromRow(row)
	slog.InfoContext(ctx, "branding metadata changed",
		"org_id", record.OrgID, "actor", record.UpdatedBy, "primary", input.PrimaryColor)
	return record, nil
}

// PutAsset validates one image and stores its reference.
// A configured lifecycle keeps replaced objects charged until deletion succeeds.
func (s *Store) PutAsset(ctx context.Context, kind AssetKind, data []byte, updatedBy string) (Record, error) {
	asset, err := ValidateAsset(kind, data)
	if err != nil {
		return Record{}, err
	}
	if s.objects == nil {
		return Record{}, errors.New("object storage is not configured")
	}
	if s.lifecycle != nil {
		return s.putLifecycleAsset(ctx, kind, asset, updatedBy)
	}
	orgID := tenancy.MustOrg(ctx)
	key := AssetKey(orgID.String(), kind)
	if err := s.objects.Put(ctx, key, bytes.NewReader(asset.Data), int64(len(asset.Data)), asset.ContentType); err != nil {
		return Record{}, fmt.Errorf("store %s image: %w", kind, err)
	}
	// The object key is stable, so a failed row write does not remove the bytes:
	// an existing logo keeps serving exactly as before.
	record, err := s.setAssetKey(ctx, kind, &key, updatedBy)
	if err != nil {
		return Record{}, err
	}
	slog.InfoContext(ctx, "branding image changed",
		"org_id", record.OrgID, "actor", updatedBy, "kind", kind, "bytes", len(data))
	return record, nil
}

func (s *Store) putLifecycleAsset(ctx context.Context, kind AssetKind, asset Asset, updatedBy string) (Record, error) {
	orgID := tenancy.MustOrg(ctx)
	digest := sha256.Sum256(asset.Data)
	fingerprint := sha256.New()
	_, _ = fingerprint.Write([]byte(string(kind) + "\x00"))
	_, _ = fingerprint.Write(asset.Data)
	ticket, err := s.lifecycle.Reserve(ctx, storageobjects.Upload{
		OperationID:      "branding:" + string(kind) + ":" + uuid.NewString(),
		InputFingerprint: hex.EncodeToString(fingerprint.Sum(nil)),
		SourceModule:     "branding", ResourceType: string(kind), ResourceID: orgID.String(),
		Filename: string(kind), MediaType: asset.ContentType, SizeBytes: int64(len(asset.Data)),
		SHA256: hex.EncodeToString(digest[:]),
	})
	if err != nil {
		return Record{}, err
	}
	committed := false
	defer func() {
		if !committed && ticket.Created {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			_ = s.lifecycle.Abandon(cleanupCtx, ticket)
		}
	}()
	if err := s.lifecycle.Upload(ctx, ticket, bytes.NewReader(asset.Data)); err != nil {
		return Record{}, err
	}
	record, err := s.changeLifecycleAsset(ctx, kind, &ticket, updatedBy)
	if err != nil {
		return Record{}, err
	}
	committed = true
	slog.InfoContext(ctx, "branding image changed", "org_id", orgID, "actor", updatedBy, "kind", kind, "bytes", len(asset.Data))
	return record, nil
}

// changeLifecycleAsset changes the reference and lifecycle state in one transaction.
func (s *Store) changeLifecycleAsset(ctx context.Context, kind AssetKind, ticket *storageobjects.Ticket, updatedBy string) (Record, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Record{}, fmt.Errorf("begin branding image update: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	queries := sqlcgen.New(tx)
	if err := queries.EnsureOrgBranding(ctx, orgID); err != nil {
		return Record{}, err
	}
	prior, err := queries.LockOrgBranding(ctx, orgID)
	if err != nil {
		return Record{}, err
	}
	oldKey := assetKey(recordFromRow(prior), kind)
	var key *string
	if ticket != nil {
		key = &ticket.ObjectKey
		if err := s.lifecycle.RetainTx(ctx, tx, *ticket, storageobjects.Reference{
			SourceModule: "branding", ResourceType: string(kind), ResourceID: orgID.String(),
		}); err != nil {
			return Record{}, err
		}
	}
	row, err := setAssetKeyTx(ctx, queries, orgID, kind, key, updatedBy)
	if err != nil {
		return Record{}, err
	}
	if oldKey != nil && (key == nil || *oldKey != *key) {
		if err := s.lifecycle.RetireTx(ctx, tx, *oldKey); err != nil {
			return Record{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Record{}, fmt.Errorf("commit branding image update: %w", err)
	}
	return recordFromRow(row), nil
}

func assetKey(record Record, kind AssetKind) *string {
	if kind == AssetLogo {
		return record.LogoKey
	}
	return record.IconKey
}

// DeleteAsset clears the stored reference and schedules durable deletion when configured.
func (s *Store) DeleteAsset(ctx context.Context, kind AssetKind, updatedBy string) (Record, error) {
	if !kind.Valid() {
		return Record{}, fmt.Errorf("invalid asset kind %q", kind)
	}
	if s.lifecycle != nil {
		record, err := s.changeLifecycleAsset(ctx, kind, nil, updatedBy)
		if err == nil {
			slog.InfoContext(ctx, "branding image reset", "org_id", record.OrgID, "actor", updatedBy, "kind", kind)
		}
		return record, err
	}
	previous, err := s.Get(ctx)
	if err != nil {
		return Record{}, err
	}
	record, err := s.setAssetKey(ctx, kind, nil, updatedBy)
	if err != nil {
		return Record{}, err
	}
	key := assetKey(previous, kind)
	if s.objects == nil || key == nil {
		return record, nil
	}
	if err := s.objects.Delete(ctx, *key); err != nil && !errors.Is(err, storage.ErrNotFound) {
		return Record{}, fmt.Errorf("delete %s image: %w", kind, err)
	}
	slog.InfoContext(ctx, "branding image reset",
		"org_id", record.OrgID, "actor", updatedBy, "kind", kind)
	return record, nil
}

func (s *Store) setAssetKey(ctx context.Context, kind AssetKind, key *string, updatedBy string) (Record, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Record{}, fmt.Errorf("begin branding image update: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	row, err := setAssetKeyTx(ctx, sqlcgen.New(tx), orgID, kind, key, updatedBy)
	if err != nil {
		return Record{}, err
	}
	if err := tx.Commit(); err != nil {
		return Record{}, fmt.Errorf("commit branding image key: %w", err)
	}
	return recordFromRow(row), nil
}

func setAssetKeyTx(ctx context.Context, queries *sqlcgen.Queries, orgID uuid.UUID, kind AssetKind, key *string, updatedBy string) (sqlcgen.BrandingOrgBranding, error) {
	switch kind {
	case AssetLogo:
		return queries.SetBrandingLogoKey(ctx, sqlcgen.SetBrandingLogoKeyParams{OrgID: orgID, LogoKey: nullString(key), UpdatedBy: updatedBy})
	case AssetIcon:
		return queries.SetBrandingIconKey(ctx, sqlcgen.SetBrandingIconKeyParams{OrgID: orgID, IconKey: nullString(key), UpdatedBy: updatedBy})
	default:
		return sqlcgen.BrandingOrgBranding{}, fmt.Errorf("invalid asset kind %q", kind)
	}
}

// OpenAsset reads one stored image and derives its content type and strong
// ETag from the bytes. The database row must still name the image, so a
// deleted icon is not resurrected by an orphaned object.
func (s *Store) OpenAsset(ctx context.Context, kind AssetKind) (Asset, error) {
	if !kind.Valid() {
		return Asset{}, fmt.Errorf("invalid asset kind %q", kind)
	}
	if s.objects == nil {
		return Asset{}, errors.New("object storage is not configured")
	}
	record, err := s.Get(ctx)
	if err != nil {
		return Asset{}, err
	}
	key := assetKey(record, kind)
	if key == nil {
		return Asset{}, ErrAssetNotFound
	}
	body, err := s.objects.Get(ctx, *key)
	if errors.Is(err, storage.ErrNotFound) {
		return Asset{}, ErrAssetNotFound
	}
	if err != nil {
		return Asset{}, fmt.Errorf("read %s image: %w", kind, err)
	}
	defer func() { _ = body.Close() }()
	data, err := io.ReadAll(io.LimitReader(body, MaxLogoBytes+1))
	if err != nil {
		return Asset{}, fmt.Errorf("read %s image: %w", kind, err)
	}
	if int64(len(data)) > MaxLogoBytes {
		return Asset{}, fmt.Errorf("%s image exceeds the stored size limit", kind)
	}
	if len(data) == 0 {
		return Asset{}, ErrAssetNotFound
	}
	contentType, ok := ContentType(data)
	if !ok {
		return Asset{}, errors.New("stored image has no supported content type")
	}
	sum := sha256.Sum256(data)
	return Asset{
		Data:        data,
		ContentType: contentType,
		ETag:        `"` + hex.EncodeToString(sum[:]) + `"`,
	}, nil
}

func recordFromRow(row sqlcgen.BrandingOrgBranding) Record {
	return Record{
		OrgID:             row.OrgID,
		DisplayName:       stringPtr(row.DisplayName),
		PrimaryColor:      stringPtr(row.PrimaryColor),
		AccentColor:       stringPtr(row.AccentColor),
		PrimaryForeground: stringPtr(row.PrimaryForeground),
		LogoKey:           stringPtr(row.LogoKey),
		IconKey:           stringPtr(row.IconKey),
		UpdatedBy:         row.UpdatedBy,
		UpdatedAt:         row.UpdatedAt,
	}
}

func stringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func nullString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}
