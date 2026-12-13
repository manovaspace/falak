package itemlogos

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ObjectLifecycle reserves bytes and commits ownership with the logo reference.
type ObjectLifecycle interface {
	Reserve(context.Context, storageobjects.Upload) (storageobjects.Ticket, error)
	Upload(context.Context, storageobjects.Ticket, io.Reader) error
	RetainTx(context.Context, *sql.Tx, storageobjects.Ticket, storageobjects.Reference) error
	RetireTx(context.Context, *sql.Tx, string) error
	Abandon(context.Context, storageobjects.Ticket) error
}

// NewStore creates a logo store with durable object ownership.
func NewStore(db *sql.DB, objects storage.ObjectStore, owners OwnerLookup, lifecycle ObjectLifecycle) Store {
	return Store{Objects: objects, Owners: owners, db: db, lifecycle: lifecycle}
}

func (s Store) putManaged(ctx context.Context, slug string, data []byte) error {
	if s.db == nil || s.Objects == nil {
		return errors.New("item logo storage is not configured")
	}
	sum := sha256.Sum256(data)
	fingerprint := sha256.Sum256(append([]byte(slug+"\x00"), data...))
	ref := storageobjects.Reference{SourceModule: "itemlogos", ResourceType: "logo", ResourceID: slug}
	ticket, err := s.lifecycle.Reserve(ctx, storageobjects.Upload{
		OperationID: "itemlogo:" + uuid.NewString(), InputFingerprint: hex.EncodeToString(fingerprint[:]),
		SourceModule: ref.SourceModule, ResourceType: ref.ResourceType, ResourceID: ref.ResourceID,
		Filename: slug + ".svg", MediaType: "image/svg+xml", SizeBytes: int64(len(data)), SHA256: hex.EncodeToString(sum[:]),
	})
	if err != nil {
		return err
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = s.lifecycle.Abandon(cleanupCtx, ticket)
	}()
	if err := s.lifecycle.Upload(ctx, ticket, bytes.NewReader(data)); err != nil {
		return err
	}
	legacyKey, err := s.legacyRetirementKey(ctx, slug)
	if err != nil {
		return err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	queries := sqlcgen.New(tx)
	orgID := tenancy.MustOrg(ctx)
	if err := queries.EnsureItemLogoObject(ctx, sqlcgen.EnsureItemLogoObjectParams{OrgID: orgID, Slug: slug}); err != nil {
		return err
	}
	prior, err := queries.LockItemLogoObject(ctx, sqlcgen.LockItemLogoObjectParams{OrgID: orgID, Slug: slug})
	if err != nil {
		return err
	}
	if err := s.lifecycle.RetainTx(ctx, tx, ticket, ref); err != nil {
		return err
	}
	if err := queries.SetItemLogoObject(ctx, sqlcgen.SetItemLogoObjectParams{OrgID: orgID, Slug: slug, ObjectKey: sql.NullString{String: ticket.ObjectKey, Valid: true}}); err != nil {
		return err
	}
	oldKey := legacyKey
	if prior.Valid {
		oldKey = prior.String
	}
	if oldKey != "" && oldKey != ticket.ObjectKey {
		if err := s.lifecycle.RetireTx(ctx, tx, oldKey); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Delete clears the current reference and schedules durable object deletion.
// A tombstone prevents a legacy key from restoring a deleted logo.
func (s Store) Delete(ctx context.Context, slug string) error {
	if !ValidSlug(slug) {
		return fmt.Errorf("invalid logo slug %q", slug)
	}
	if s.db == nil || s.lifecycle == nil || s.Objects == nil {
		return errors.New("item logo lifecycle is not configured")
	}
	orgID := tenancy.MustOrg(ctx)
	legacyKey, err := s.legacyRetirementKey(ctx, slug)
	if err != nil {
		return err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	queries := sqlcgen.New(tx)
	if err := queries.EnsureItemLogoObject(ctx, sqlcgen.EnsureItemLogoObjectParams{OrgID: orgID, Slug: slug}); err != nil {
		return err
	}
	prior, err := queries.LockItemLogoObject(ctx, sqlcgen.LockItemLogoObjectParams{OrgID: orgID, Slug: slug})
	if err != nil {
		return err
	}
	oldKey := legacyKey
	if prior.Valid {
		oldKey = prior.String
	}
	if oldKey != "" {
		if err := s.lifecycle.RetireTx(ctx, tx, oldKey); err != nil {
			return err
		}
	}
	if err := queries.SetItemLogoObject(ctx, sqlcgen.SetItemLogoObjectParams{OrgID: orgID, Slug: slug}); err != nil {
		return err
	}
	return tx.Commit()
}

// legacyRetirementKey inspects legacy references before a metadata transaction.
// A present object must have a lifecycle record before replacement or deletion.
func (s Store) legacyRetirementKey(ctx context.Context, slug string) (string, error) {
	orgID := tenancy.MustOrg(ctx)
	_, err := sqlcgen.New(s.db).GetItemLogoObject(ctx, sqlcgen.GetItemLogoObjectParams{OrgID: orgID, Slug: slug})
	if err == nil {
		return "", nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	key := OrgKey(orgID, slug)
	body, err := s.Objects.Get(ctx, key)
	if err == nil {
		return key, body.Close()
	}
	if !errors.Is(err, storage.ErrNotFound) {
		return "", err
	}
	if s.Owners == nil {
		return "", nil
	}
	owner, found, err := s.Owners.ItemLogoOrg(ctx, slug)
	if err != nil || !found || owner != orgID {
		return "", err
	}
	key = Key(slug)
	body, err = s.Objects.Get(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return key, body.Close()
}

func (s Store) openMapped(ctx context.Context, slug string) (io.ReadCloser, bool, error) {
	if s.db == nil {
		return nil, false, nil
	}
	key, err := sqlcgen.New(s.db).GetItemLogoObject(ctx, sqlcgen.GetItemLogoObjectParams{OrgID: tenancy.MustOrg(ctx), Slug: slug})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, true, err
	}
	if !key.Valid {
		return nil, true, storage.ErrNotFound
	}
	body, err := s.Objects.Get(ctx, key.String)
	return body, true, err
}

// StoredObject describes the current immutable object for one logo slug.
type StoredObject struct {
	Slug      string
	ObjectKey string
}

// ListStorageObjects returns current mappings for tenant reconciliation.
func (s Store) ListStorageObjects(ctx context.Context) ([]StoredObject, error) {
	if s.db == nil {
		return nil, errors.New("item logo database is not configured")
	}
	rows, err := sqlcgen.New(s.db).ListItemLogoObjects(ctx, tenancy.MustOrg(ctx))
	if err != nil {
		return nil, err
	}
	objects := make([]StoredObject, 0, len(rows))
	for _, row := range rows {
		if row.ObjectKey.Valid {
			objects = append(objects, StoredObject{Slug: row.Slug, ObjectKey: row.ObjectKey.String})
		}
	}
	return objects, nil
}
