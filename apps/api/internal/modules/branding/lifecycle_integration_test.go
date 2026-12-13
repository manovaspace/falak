package branding

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type brandingLimit int64

func (limit brandingLimit) AdmitTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, meter planlimits.Meter, delta int64, usage planlimits.Usage) error {
	current, err := usage(ctx, tx, orgID)
	if err != nil {
		return err
	}
	maximum := int64(limit)
	return planlimits.Decide(meter, &maximum, current, delta)
}

func (brandingLimit) Admit(context.Context, uuid.UUID, planlimits.Meter, int64, planlimits.Usage) error {
	return errors.New("unexpected unlocked admission")
}

type failingBrandingLifecycle struct {
	ObjectLifecycle
	retirementError error
}

func (l *failingBrandingLifecycle) RetireTx(ctx context.Context, tx *sql.Tx, key string) error {
	if l.retirementError != nil {
		return l.retirementError
	}
	return l.ObjectLifecycle.RetireTx(ctx, tx, key)
}

func brandingLifecycleFixture(t *testing.T, limits planlimits.Limits) (context.Context, *sql.DB, *memoryObjects, *storageobjects.Service, *Store) {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	objects := newMemoryObjects()
	service := storageobjects.New(db, objects, limits)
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
	return ctx, db, objects, service, NewStore(db, objects).WithObjectLifecycle(service)
}

func assertBrandingUsage(t *testing.T, ctx context.Context, db *sql.DB, expected int64) {
	t.Helper()
	used, err := storageobjects.Usage(ctx, db, tenancy.MustOrg(ctx))
	if err != nil || used != expected {
		t.Fatalf("storage usage = %d, %v, want %d", used, err, expected)
	}
}

func TestLifecycleBrandingReplacementDeletionAndIsolation(t *testing.T) {
	ctx, db, objects, service, store := brandingLifecycleFixture(t, nil)
	first := testPNG(t, 8, 8)
	second := testPNG(t, 16, 8)
	initial, err := store.PutAsset(ctx, AssetLogo, first, "actor")
	if err != nil {
		t.Fatal(err)
	}
	replacement, err := store.PutAsset(ctx, AssetLogo, second, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if initial.LogoKey == nil || replacement.LogoKey == nil || *initial.LogoKey == *replacement.LogoKey {
		t.Fatalf("replacement did not use an immutable key: %v, %v", initial.LogoKey, replacement.LogoKey)
	}
	if !bytes.Equal(objects.objects[*initial.LogoKey], first) {
		t.Fatal("replacement changed the old object")
	}
	asset, err := store.OpenAsset(ctx, AssetLogo)
	if err != nil || !bytes.Equal(asset.Data, second) {
		t.Fatalf("read current immutable key = %v", err)
	}
	otherCtx := tenancy.WithOrg(ctx, uuid.New())
	if _, err := store.OpenAsset(otherCtx, AssetLogo); !errors.Is(err, ErrAssetNotFound) {
		t.Fatalf("cross-tenant read = %v", err)
	}
	assertBrandingUsage(t, ctx, db, int64(len(first)+len(second)))
	if n, err := service.ProcessDeletes(ctx, 10); n != 1 || err != nil {
		t.Fatalf("replacement cleanup = %d, %v", n, err)
	}
	assertBrandingUsage(t, ctx, db, int64(len(second)))
	if _, err := store.DeleteAsset(ctx, AssetLogo, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.OpenAsset(ctx, AssetLogo); !errors.Is(err, ErrAssetNotFound) {
		t.Fatalf("deleted reference = %v", err)
	}
	assertBrandingUsage(t, ctx, db, int64(len(second)))
	if n, err := service.ProcessDeletes(ctx, 10); n != 1 || err != nil {
		t.Fatalf("deletion cleanup = %d, %v", n, err)
	}
	assertBrandingUsage(t, ctx, db, 0)
}

func TestLifecycleBrandingQuotaRefusesReplacementBeforeUpload(t *testing.T) {
	data := testPNG(t, 8, 8)
	ctx, db, objects, _, store := brandingLifecycleFixture(t, brandingLimit(len(data)))
	if _, err := store.PutAsset(ctx, AssetLogo, data, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.PutAsset(ctx, AssetLogo, data, "actor"); !errors.Is(err, planlimits.ErrLimitReached) {
		t.Fatalf("replacement quota = %v", err)
	}
	if len(objects.objects) != 1 {
		t.Fatalf("provider objects after refusal = %d", len(objects.objects))
	}
	assertBrandingUsage(t, ctx, db, int64(len(data)))
}

func TestLifecycleBrandingHTTPQuotaUsesPlanLimitContract(t *testing.T) {
	data := testPNG(t, 8, 8)
	ctx, _, _, _, store := brandingLifecycleFixture(t, brandingLimit(len(data)-1))
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Use(func(c fiber.Ctx) error {
		c.SetContext(ctx)
		return c.Next()
	})
	app.Put("/branding/logo", (Handler{Store: store}).putAsset(AssetLogo))
	request := httptest.NewRequest(http.MethodPut, "/branding/logo", bytes.NewReader(data))
	request.Header.Set("Content-Type", "image/png")
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	var body planlimits.ResponseBody
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusForbidden || body.Error != planlimits.ErrorCode || body.Meter != string(planlimits.MeterStorageBytes) {
		t.Fatalf("quota refusal = %d %+v", response.StatusCode, body)
	}
}

func TestLifecycleBrandingRetirementFailureRollsBackReplacementAndDelete(t *testing.T) {
	ctx, db, objects, service, store := brandingLifecycleFixture(t, nil)
	data := testPNG(t, 8, 8)
	original, err := store.PutAsset(ctx, AssetLogo, data, "actor")
	if err != nil {
		t.Fatal(err)
	}
	store.WithObjectLifecycle(&failingBrandingLifecycle{ObjectLifecycle: service, retirementError: storageobjects.ErrNotFound})
	if _, err := store.PutAsset(ctx, AssetLogo, testPNG(t, 16, 8), "actor"); !errors.Is(err, storageobjects.ErrNotFound) {
		t.Fatalf("replacement missing lifecycle = %v", err)
	}
	if _, err := store.DeleteAsset(ctx, AssetLogo, "actor"); !errors.Is(err, storageobjects.ErrNotFound) {
		t.Fatalf("delete missing lifecycle = %v", err)
	}
	current, err := store.Get(ctx)
	if err != nil || current.LogoKey == nil || *current.LogoKey != *original.LogoKey {
		t.Fatalf("reference changed after rollback: %+v, %v", current, err)
	}
	assertBrandingUsage(t, ctx, db, int64(len(data)))
	if n, err := service.ProcessDeletes(ctx, 10); n != 1 || err != nil {
		t.Fatalf("abandoned replacement cleanup = %d, %v", n, err)
	}
	if len(objects.objects) != 1 {
		t.Fatalf("provider objects after rollback cleanup = %d", len(objects.objects))
	}
}
