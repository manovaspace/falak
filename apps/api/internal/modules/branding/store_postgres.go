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
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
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

// Store is the Postgres and object-storage strategy for branding. Every
// database query filters by the organization in the request context.
type Store struct {
	db      *sql.DB
	queries *sqlcgen.Queries
	objects storage.ObjectStore
}

// NewStore builds the store over an already-open database and the environment's
// object store. objects may be nil in a process that serves metadata only, such
// as the identity service's session response.
func NewStore(db *sql.DB, objects storage.ObjectStore) *Store {
	return &Store{db: db, queries: sqlcgen.New(db), objects: objects}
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

// PutAsset validates and stores one image, then records its key. The object is
// written before the row so a database failure never points at missing bytes.
// The key is stable, so an overwritten object still serves if the row write
// fails.
func (s *Store) PutAsset(ctx context.Context, kind AssetKind, data []byte, updatedBy string) (Record, error) {
	asset, err := ValidateAsset(kind, data)
	if err != nil {
		return Record{}, err
	}
	if s.objects == nil {
		return Record{}, errors.New("object storage is not configured")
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

// DeleteAsset clears the stored key and removes the object. The row is cleared
// first so a storage failure cannot leave a URL pointing at a missing image.
func (s *Store) DeleteAsset(ctx context.Context, kind AssetKind, updatedBy string) (Record, error) {
	if !kind.Valid() {
		return Record{}, fmt.Errorf("invalid asset kind %q", kind)
	}
	orgID := tenancy.MustOrg(ctx)
	record, err := s.setAssetKey(ctx, kind, nil, updatedBy)
	if err != nil {
		return Record{}, err
	}
	if s.objects == nil {
		return record, nil
	}
	if err := s.objects.Delete(ctx, AssetKey(orgID.String(), kind)); err != nil && !errors.Is(err, storage.ErrNotFound) {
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
	queries := sqlcgen.New(tx)
	var row sqlcgen.BrandingOrgBranding
	switch kind {
	case AssetLogo:
		row, err = queries.SetBrandingLogoKey(ctx, sqlcgen.SetBrandingLogoKeyParams{OrgID: orgID, LogoKey: nullString(key), UpdatedBy: updatedBy})
		if err != nil {
			return Record{}, fmt.Errorf("write branding logo key: %w", err)
		}
	case AssetIcon:
		row, err = queries.SetBrandingIconKey(ctx, sqlcgen.SetBrandingIconKeyParams{OrgID: orgID, IconKey: nullString(key), UpdatedBy: updatedBy})
		if err != nil {
			return Record{}, fmt.Errorf("write branding icon key: %w", err)
		}
	default:
		return Record{}, fmt.Errorf("invalid asset kind %q", kind)
	}
	if err := tx.Commit(); err != nil {
		return Record{}, fmt.Errorf("commit branding image key: %w", err)
	}
	return recordFromRow(row), nil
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
	if (kind == AssetLogo && record.LogoKey == nil) || (kind == AssetIcon && record.IconKey == nil) {
		return Asset{}, ErrAssetNotFound
	}
	orgID := tenancy.MustOrg(ctx)
	body, err := s.objects.Get(ctx, AssetKey(orgID.String(), kind))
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
