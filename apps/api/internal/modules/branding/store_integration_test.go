package branding

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type memoryObjects struct {
	objects map[string][]byte
	types   map[string]string
}

func newMemoryObjects() *memoryObjects {
	return &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}
}

func (m *memoryObjects) Put(_ context.Context, key string, body io.Reader, _ int64, contentType string) error {
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	m.objects[key] = data
	m.types[key] = contentType
	return nil
}

func (m *memoryObjects) Get(_ context.Context, key string) (io.ReadCloser, error) {
	data, ok := m.objects[key]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (m *memoryObjects) Delete(_ context.Context, key string) error {
	delete(m.objects, key)
	return nil
}

func (m *memoryObjects) Ping(context.Context) error { return nil }

func TestStoreOrganizationIsolation(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	objects := newMemoryObjects()
	store := NewStore(db, objects)
	orgA := uuid.MustParse("6f1c2f60-34d7-4a4e-9b3d-5c4a3f2b1d10")
	orgB := uuid.MustParse("2c8c9e44-5d42-4e38-9c8f-4f7b6efc8a01")
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	nameA := "Fryto"
	if _, err := store.Update(ctxA, UpdateInput{
		DisplayName: &nameA, PrimaryColor: "#B82132", PrimaryForeground: White, UpdatedBy: "actor-a",
	}); err != nil {
		t.Fatalf("update organization A: %v", err)
	}
	recordA, err := store.Get(ctxA)
	if err != nil || recordA.DisplayName == nil || *recordA.DisplayName != "Fryto" || recordA.PrimaryColor == nil || *recordA.PrimaryColor != "#B82132" {
		t.Fatalf("organization A branding = %+v, err %v", recordA, err)
	}
	recordB, err := store.Get(ctxB)
	if err != nil || recordB.DisplayName != nil || recordB.PrimaryColor != nil || recordB.LogoKey != nil {
		t.Fatalf("organization B branding = %+v, err %v; want defaults", recordB, err)
	}

	nameB := "Other Tenant"
	if _, err := store.Update(ctxB, UpdateInput{
		DisplayName: &nameB, PrimaryColor: "#1A1A1A", PrimaryForeground: White, UpdatedBy: "actor-b",
	}); err != nil {
		t.Fatalf("update organization B: %v", err)
	}
	recordA, err = store.Get(ctxA)
	if err != nil || recordA.DisplayName == nil || *recordA.DisplayName != "Fryto" {
		t.Fatalf("organization A changed after organization B update: %+v, err %v", recordA, err)
	}

	logoA := testPNG(t, 64, 32)
	if _, err := store.PutAsset(ctxA, AssetLogo, logoA, "actor-a"); err != nil {
		t.Fatalf("put organization A logo: %v", err)
	}
	if _, ok := objects.objects[AssetKey(orgA.String(), AssetLogo)]; !ok {
		t.Fatalf("organization A logo key missing: %v", objects.objects)
	}
	if _, err := store.OpenAsset(ctxB, AssetLogo); !errors.Is(err, ErrAssetNotFound) {
		t.Fatalf("organization B read of organization A logo = %v, want ErrAssetNotFound", err)
	}

	logoB := testPNG(t, 8, 8)
	if _, err := store.PutAsset(ctxB, AssetLogo, logoB, "actor-b"); err != nil {
		t.Fatalf("put organization B logo: %v", err)
	}
	assetA, err := store.OpenAsset(ctxA, AssetLogo)
	if err != nil || !bytes.Equal(assetA.Data, logoA) || assetA.ContentType != "image/png" {
		t.Fatalf("organization A logo = %+v, err %v", assetA, err)
	}
	assetB, err := store.OpenAsset(ctxB, AssetLogo)
	if err != nil || !bytes.Equal(assetB.Data, logoB) {
		t.Fatalf("organization B logo = %+v, err %v", assetB, err)
	}
	if assetA.ETag == assetB.ETag {
		t.Fatal("different organizations returned the same ETag for different bytes")
	}

	if _, err := store.DeleteAsset(ctxA, AssetLogo, "actor-a"); err != nil {
		t.Fatalf("delete organization A logo: %v", err)
	}
	if _, err := store.OpenAsset(ctxA, AssetLogo); !errors.Is(err, ErrAssetNotFound) {
		t.Fatalf("deleted organization A logo = %v, want ErrAssetNotFound", err)
	}
	if _, err := store.OpenAsset(ctxB, AssetLogo); err != nil {
		t.Fatalf("organization B logo disappeared after organization A delete: %v", err)
	}
	if _, err := store.DeleteAsset(ctxB, AssetIcon, "actor-b"); err != nil {
		t.Fatalf("delete missing icon: %v", err)
	}
	if _, ok := objects.objects[AssetKey(orgB.String(), AssetLogo)]; !ok {
		t.Fatal("organization B logo object was deleted with organization A")
	}
}

func TestStoreUpdateKeepsStoredImages(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	objects := newMemoryObjects()
	store := NewStore(db, objects)
	org := uuid.MustParse("6f1c2f60-34d7-4a4e-9b3d-5c4a3f2b1d10")
	ctx := tenancy.WithOrg(context.Background(), org)

	logo := testPNG(t, 64, 32)
	icon := testPNG(t, 64, 64)
	if _, err := store.PutAsset(ctx, AssetLogo, logo, "actor"); err != nil {
		t.Fatalf("put logo: %v", err)
	}
	if _, err := store.PutAsset(ctx, AssetIcon, icon, "actor"); err != nil {
		t.Fatalf("put icon: %v", err)
	}
	name := "Fryto"
	record, err := store.Update(ctx, UpdateInput{
		DisplayName: &name, PrimaryColor: "#B82132", PrimaryForeground: White, UpdatedBy: "actor",
	})
	if err != nil {
		t.Fatalf("update metadata: %v", err)
	}
	if record.LogoKey == nil || record.IconKey == nil {
		t.Fatalf("metadata update cleared stored image keys: %+v", record)
	}
	if response := ResponseFor(record); response.LogoURL == nil || *response.LogoURL != LogoPath || response.IconURL == nil || *response.IconURL != IconPath {
		t.Fatalf("response URLs = %+v", response)
	}
}
