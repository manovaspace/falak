package itemlogos

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var (
	logoOrgA = uuid.MustParse("6f1c2f60-34d7-4a4e-9b3d-5c4a3f2b1d10")
	logoOrgB = uuid.MustParse("2c8c9e44-5d42-4e38-9c8f-4f7b6efc8a01")
)

func logoContext(org uuid.UUID) context.Context {
	return tenancy.WithOrg(context.Background(), org)
}

func readLogo(t *testing.T, store Store, ctx context.Context, slug string) ([]byte, error) {
	t.Helper()
	body, err := store.Open(ctx, slug)
	if err != nil {
		return nil, err
	}
	defer func() { _ = body.Close() }()
	return io.ReadAll(body)
}

func TestOrganizationScopedLogoKeys(t *testing.T) {
	objects := &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}
	store := Store{Objects: objects}
	logoA := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 36" id="a"><path d="M0 0"/></svg>`)
	logoB := bytes.ReplaceAll(logoA, []byte(`id="a"`), []byte(`id="b"`))

	if err := store.Put(logoContext(logoOrgA), "shared", logoA); err != nil {
		t.Fatalf("put organization A logo: %v", err)
	}
	if err := store.Put(logoContext(logoOrgB), "shared", logoB); err != nil {
		t.Fatalf("put organization B logo: %v", err)
	}
	if _, ok := objects.objects[OrgKey(logoOrgA, "shared")]; !ok {
		t.Fatalf("organization A logo is not stored under its organization key: %v", objects.objects)
	}
	if _, ok := objects.objects[Key("shared")]; ok {
		t.Fatal("new uploads must not write the legacy shared key")
	}

	gotA, err := readLogo(t, store, logoContext(logoOrgA), "shared")
	if err != nil || !bytes.Equal(gotA, logoA) {
		t.Fatalf("organization A logo = %q, err %v", gotA, err)
	}
	gotB, err := readLogo(t, store, logoContext(logoOrgB), "shared")
	if err != nil || !bytes.Equal(gotB, logoB) {
		t.Fatalf("organization B logo = %q, err %v", gotB, err)
	}

	if err := store.Put(logoContext(logoOrgA), "only-a", logoA); err != nil {
		t.Fatalf("put organization A only logo: %v", err)
	}
	if _, err := readLogo(t, store, logoContext(logoOrgB), "only-a"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("organization B read of organization A logo = %v, want storage.ErrNotFound", err)
	}
}

func TestLegacyLogoKeyRequiresTheOwningRow(t *testing.T) {
	objects := &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}
	legacy := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 36"><path d="M0 0"/></svg>`)
	objects.objects[Key("legacy")] = legacy
	owners := mapLogoOwners{"legacy": logoOrgA}
	store := Store{Objects: objects, Owners: owners}

	got, err := readLogo(t, store, logoContext(logoOrgA), "legacy")
	if err != nil || !bytes.Equal(got, legacy) {
		t.Fatalf("legacy logo for its owning organization = %q, err %v", got, err)
	}
	if _, err := readLogo(t, store, logoContext(logoOrgB), "legacy"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("legacy logo for another organization = %v, want storage.ErrNotFound", err)
	}
	// The public route has no organization. The row lookup names the owner so
	// the legacy object still serves.
	got, err = readLogo(t, store, context.Background(), "legacy")
	if err != nil || !bytes.Equal(got, legacy) {
		t.Fatalf("public legacy logo = %q, err %v", got, err)
	}
}

type mapLogoOwners map[string]uuid.UUID

func (m mapLogoOwners) ItemLogoOrg(_ context.Context, slug string) (uuid.UUID, bool, error) {
	org, ok := m[slug]
	return org, ok, nil
}
