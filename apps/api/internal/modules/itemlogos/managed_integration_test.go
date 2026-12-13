package itemlogos

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

type logoLimits struct{ bytes int64 }

func (l logoLimits) AdmitTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, meter planlimits.Meter, delta int64, usage planlimits.Usage) error {
	used, err := usage(ctx, tx, org)
	if err != nil {
		return err
	}
	return planlimits.Decide(meter, &l.bytes, used, delta)
}
func (l logoLimits) Admit(context.Context, uuid.UUID, planlimits.Meter, int64, planlimits.Usage) error {
	return errors.New("unexpected unlocked admission")
}

type deletionObjects struct {
	*memoryObjects
	failDelete bool
}

func (o *deletionObjects) Delete(ctx context.Context, key string) error {
	if o.failDelete {
		return errors.New("test deletion failure")
	}
	return o.memoryObjects.Delete(ctx, key)
}

func initializedLogoLifecycle(t *testing.T, db *sql.DB, objects storage.ObjectStore, org uuid.UUID, limits planlimits.Limits) *storageobjects.Service {
	t.Helper()
	service := storageobjects.New(db, objects, limits)
	ctx := logoContext(org)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := service.InitializeTx(ctx, tx, 1); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return service
}

func logoUsage(t *testing.T, db *sql.DB, ctx context.Context, org uuid.UUID) int64 {
	t.Helper()
	used, err := storageobjects.Usage(ctx, db, org)
	if err != nil {
		t.Fatal(err)
	}
	return used
}

func TestManagedLogoReplacementAndPublicRead(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	objects := &deletionObjects{memoryObjects: &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}}
	service := initializedLogoLifecycle(t, db, objects, logoOrgA, nil)
	store := NewStore(db, objects, mapLogoOwners{"chicken": logoOrgA}, service)
	ctx := logoContext(logoOrgA)
	first := []byte(validLogo)
	second := bytes.ReplaceAll(first, []byte("#DD2E44"), []byte("#112233"))
	if err := store.Put(ctx, "chicken", first); err != nil {
		t.Fatal(err)
	}
	initial, err := store.ListStorageObjects(ctx)
	if err != nil || len(initial) != 1 {
		t.Fatalf("initial mappings=%v err=%v", initial, err)
	}
	if err := store.Put(ctx, "chicken", second); err != nil {
		t.Fatal(err)
	}
	current, err := store.ListStorageObjects(ctx)
	if err != nil || len(current) != 1 || current[0].ObjectKey == initial[0].ObjectKey {
		t.Fatalf("replacement mappings=%v err=%v", current, err)
	}
	if used := logoUsage(t, db, ctx, logoOrgA); used != int64(len(first)+len(second)) {
		t.Fatalf("replacement usage=%d", used)
	}
	got, err := readLogo(t, store, context.Background(), "chicken")
	if err != nil || !bytes.Equal(got, second) {
		t.Fatalf("public mapped read=%q err=%v", got, err)
	}
	if _, err := store.Open(logoContext(logoOrgB), "chicken"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("other tenant read=%v", err)
	}
	objects.failDelete = true
	if n, err := service.ProcessDeletes(ctx, 10); err == nil || n != 0 {
		t.Fatalf("failed cleanup=%d err=%v", n, err)
	}
	if used := logoUsage(t, db, ctx, logoOrgA); used != int64(len(first)+len(second)) {
		t.Fatalf("failed cleanup usage=%d", used)
	}
	// A separate deletion succeeds. The failed replacement remains charged for its scheduled retry.
	objects.failDelete = false
	if err := store.Delete(ctx, "chicken"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Open(ctx, "chicken"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("deleted mapped read=%v", err)
	}
	if _, err := store.Open(context.Background(), "chicken"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("deleted public read=%v", err)
	}
	if n, err := service.ProcessDeletes(ctx, 10); err != nil || n != 1 {
		t.Fatalf("delete cleanup=%d err=%v", n, err)
	}
	if used := logoUsage(t, db, ctx, logoOrgA); used != int64(len(first)) {
		t.Fatalf("usage after current deletion=%d", used)
	}
}

func TestManagedLogoQuotaRefusesBeforeUpload(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	objects := &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}
	data := []byte(validLogo)
	service := initializedLogoLifecycle(t, db, objects, logoOrgA, logoLimits{bytes: int64(len(data))})
	store := NewStore(db, objects, nil, service)
	ctx := logoContext(logoOrgA)
	if err := store.Put(ctx, "chicken", data); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ctx, "chicken", data); !errors.Is(err, planlimits.ErrLimitReached) {
		t.Fatalf("replacement at limit=%v", err)
	}
	if len(objects.objects) != 1 {
		t.Fatalf("objects after refusal=%d", len(objects.objects))
	}
	got, err := readLogo(t, store, ctx, "chicken")
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("current logo after refusal=%q err=%v", got, err)
	}
}

type failingLogoLifecycle struct {
	ObjectLifecycle
	failRetire      bool
	retirementError error
}

func (l *failingLogoLifecycle) RetireTx(ctx context.Context, tx *sql.Tx, key string) error {
	if l.retirementError != nil {
		return l.retirementError
	}
	if l.failRetire {
		return errors.New("test metadata transaction failure")
	}
	return l.ObjectLifecycle.RetireTx(ctx, tx, key)
}

func TestManagedLogoMetadataRollbackPreservesCurrent(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	objects := &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}
	service := initializedLogoLifecycle(t, db, objects, logoOrgA, nil)
	lifecycle := &failingLogoLifecycle{ObjectLifecycle: service}
	store := NewStore(db, objects, nil, lifecycle)
	ctx := logoContext(logoOrgA)
	data := []byte(validLogo)
	if err := store.Put(ctx, "chicken", data); err != nil {
		t.Fatal(err)
	}
	lifecycle.failRetire = true
	changed := bytes.ReplaceAll(data, []byte("#DD2E44"), []byte("#112233"))
	if err := store.Put(ctx, "chicken", changed); err == nil {
		t.Fatal("replacement accepted a metadata failure")
	}
	got, err := readLogo(t, store, ctx, "chicken")
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("logo after rollback=%q err=%v", got, err)
	}
	if used := logoUsage(t, db, ctx, logoOrgA); used != int64(len(data)) {
		t.Fatalf("retained usage after rollback=%d", used)
	}
	if n, err := service.ProcessDeletes(ctx, 10); err != nil || n != 1 {
		t.Fatalf("abandoned upload cleanup=%d err=%v", n, err)
	}
	if len(objects.objects) != 1 {
		t.Fatalf("objects after rollback cleanup=%d", len(objects.objects))
	}
}

func TestManagedLogoMissingLifecycleBlocksReplacementAndDelete(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	objects := &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}
	service := initializedLogoLifecycle(t, db, objects, logoOrgA, nil)
	lifecycle := &failingLogoLifecycle{ObjectLifecycle: service}
	store := NewStore(db, objects, nil, lifecycle)
	ctx := logoContext(logoOrgA)
	data := []byte(validLogo)
	if err := store.Put(ctx, "chicken", data); err != nil {
		t.Fatal(err)
	}
	lifecycle.retirementError = storageobjects.ErrNotFound
	if err := store.Put(ctx, "chicken", data); !errors.Is(err, storageobjects.ErrNotFound) {
		t.Fatalf("replacement ignored missing lifecycle record: %v", err)
	}
	if err := store.Delete(ctx, "chicken"); !errors.Is(err, storageobjects.ErrNotFound) {
		t.Fatalf("deletion ignored missing lifecycle record: %v", err)
	}
	got, err := readLogo(t, store, ctx, "chicken")
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("current object after rejected mutation = %q, %v", got, err)
	}
	if used := logoUsage(t, db, ctx, logoOrgA); used != int64(len(data)) {
		t.Fatalf("usage after rejected mutation = %d", used)
	}
}

func TestManagedLogoUnregisteredLegacyObjectBlocksReplacement(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	objects := &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}
	service := initializedLogoLifecycle(t, db, objects, logoOrgA, nil)
	ctx := logoContext(logoOrgA)
	key := OrgKey(logoOrgA, "chicken")
	objects.objects[key] = []byte(validLogo)
	store := NewStore(db, objects, nil, service)
	if err := store.Put(ctx, "chicken", []byte(validLogo)); !errors.Is(err, storageobjects.ErrNotFound) {
		t.Fatalf("unregistered legacy replacement = %v", err)
	}
	if err := store.Delete(ctx, "chicken"); !errors.Is(err, storageobjects.ErrNotFound) {
		t.Fatalf("unregistered legacy deletion = %v", err)
	}
	got, err := readLogo(t, store, ctx, "chicken")
	if err != nil || !bytes.Equal(got, []byte(validLogo)) {
		t.Fatalf("legacy object after rejected mutation = %q, %v", got, err)
	}
}

func TestManagedLogoImportedLegacyObjectRemainsChargedUntilDeletion(t *testing.T) {
	for _, shared := range []bool{false, true} {
		t.Run(map[bool]string{false: "organization key", true: "shared legacy key"}[shared], func(t *testing.T) {
			db := testutil.OpenPostgres(t)
			if err := migrations.Up(db); err != nil {
				t.Fatal(err)
			}
			ctx := logoContext(logoOrgA)
			data := []byte(validLogo)
			objects := &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}
			key := OrgKey(logoOrgA, "chicken")
			if shared {
				key = Key("chicken")
			}
			objects.objects[key] = data
			service := storageobjects.New(db, objects, nil)
			tx, err := database.BeginTx(ctx, db, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback() }()
			digest := sha256.Sum256(data)
			checksum := hex.EncodeToString(digest[:])
			if _, err := service.ImportTx(ctx, tx, key, storageobjects.Upload{
				OperationID: "import:chicken", InputFingerprint: checksum,
				SourceModule: "itemlogos", ResourceType: "logo", ResourceID: "chicken",
				Filename: "chicken.svg", MediaType: "image/svg+xml", SHA256: checksum, SizeBytes: int64(len(data)),
			}); err != nil {
				t.Fatal(err)
			}
			if err := service.InitializeTx(ctx, tx, 1); err != nil {
				t.Fatal(err)
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			store := NewStore(db, objects, mapLogoOwners{"chicken": logoOrgA}, service)
			changed := bytes.ReplaceAll(data, []byte("#DD2E44"), []byte("#112233"))
			if err := store.Put(ctx, "chicken", changed); err != nil {
				t.Fatal(err)
			}
			if used := logoUsage(t, db, ctx, logoOrgA); used != int64(len(data)+len(changed)) {
				t.Fatalf("replacement usage = %d", used)
			}
			if n, err := service.ProcessDeletes(ctx, 10); n != 1 || err != nil {
				t.Fatalf("legacy cleanup = %d, %v", n, err)
			}
			if _, ok := objects.objects[key]; ok {
				t.Fatal("retired legacy object remains after cleanup")
			}
			if used := logoUsage(t, db, ctx, logoOrgA); used != int64(len(changed)) {
				t.Fatalf("usage after legacy cleanup = %d", used)
			}
		})
	}
}

func TestManagedLogoUninitializedAndMappingIsolation(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	objects := &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}
	service := storageobjects.New(db, objects, nil)
	store := NewStore(db, objects, nil, service)
	if err := store.Put(logoContext(logoOrgA), "chicken", []byte(validLogo)); !errors.Is(err, storageobjects.ErrUninitialized) {
		t.Fatalf("uninitialized upload=%v", err)
	}
	initializedLogoLifecycle(t, db, objects, logoOrgA, nil)
	initializedLogoLifecycle(t, db, objects, logoOrgB, nil)
	for _, org := range []uuid.UUID{logoOrgA, logoOrgB} {
		if err := store.Put(logoContext(org), "chicken", []byte(validLogo)); err != nil {
			t.Fatal(err)
		}
	}
	first, err := store.ListStorageObjects(logoContext(logoOrgA))
	if err != nil || len(first) != 1 {
		t.Fatalf("organization A mappings=%v err=%v", first, err)
	}
	second, err := store.ListStorageObjects(logoContext(logoOrgB))
	if err != nil || len(second) != 1 || first[0].ObjectKey == second[0].ObjectKey {
		t.Fatalf("organization B mappings=%v err=%v", second, err)
	}
}
