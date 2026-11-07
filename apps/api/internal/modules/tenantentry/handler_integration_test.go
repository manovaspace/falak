package tenantentry

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type memoryObjects struct{ objects map[string][]byte }

func (m *memoryObjects) Put(_ context.Context, key string, body io.Reader, _ int64, _ string) error {
	data, err := io.ReadAll(body)
	m.objects[key] = data
	return err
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

type fakeResolver struct {
	tenants map[string]Tenant
	err     error
	calls   []string
}

func (f *fakeResolver) Resolve(_ context.Context, slug string) (Tenant, error) {
	f.calls = append(f.calls, slug)
	if f.err != nil {
		return Tenant{}, f.err
	}
	tenant, ok := f.tenants[slug]
	if !ok {
		return Tenant{}, ErrTenantNotFound
	}
	return tenant, nil
}

const logoSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 161 186"><path fill="#8E2C2B" d="M0 0H161V65H118V124H70V186H0Z"/></svg>`

type entryFixture struct {
	app        *fiber.App
	resolver   *fakeResolver
	orgA, orgB uuid.UUID
}

func newEntryFixture(t *testing.T) *entryFixture {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := branding.NewStore(db, &memoryObjects{objects: map[string][]byte{}})
	orgA, orgB := uuid.New(), uuid.New()
	ctxA := tenancy.WithOrg(context.Background(), orgA)

	name := "Fryto"
	if _, err := store.Update(ctxA, branding.UpdateInput{
		DisplayName: &name, PrimaryColor: "#B82132", PrimaryForeground: branding.White, UpdatedBy: "actor",
	}); err != nil {
		t.Fatalf("brand organization A: %v", err)
	}
	if _, err := store.PutAsset(ctxA, branding.AssetLogo, []byte(logoSVG), "actor"); err != nil {
		t.Fatalf("logo for organization A: %v", err)
	}

	resolver := &fakeResolver{tenants: map[string]Tenant{
		"fryto":    {OrgID: orgA, Slug: "fryto", Name: "Fryto"},
		"old-name": {OrgID: orgA, Slug: "fryto", Name: "Fryto", Retired: true},
		"plain":    {OrgID: orgB, Slug: "plain", Name: "Plain Org"},
	}}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{Resolver: resolver, Branding: store}.RegisterRoutes(app.Group("/api/v1"))
	return &entryFixture{app: app, resolver: resolver, orgA: orgA, orgB: orgB}
}

func (f *entryFixture) get(t *testing.T, path string, headers ...string) (*http.Response, []byte) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	for i := 0; i+1 < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}
	response, err := f.app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	return response, body
}

func TestPublicTenantReturnsOnlyPublicFieldsAndBranding(t *testing.T) {
	f := newEntryFixture(t)

	response, body := f.get(t, "/api/v1/public/tenants/fryto")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body %s", response.StatusCode, body)
	}
	if got := response.Header.Get("Cache-Control"); got != "public, max-age=30" {
		t.Fatalf("cache-control = %q", got)
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	for key := range decoded {
		switch key {
		case "org_id", "slug", "name", "retired", "branding":
		default:
			t.Fatalf("unexpected field %q in the public answer: %s", key, body)
		}
	}
	var typed Response
	if err := json.Unmarshal(body, &typed); err != nil {
		t.Fatal(err)
	}
	if typed.OrgID != f.orgA.String() || typed.Slug != "fryto" || typed.Name != "Fryto" || typed.Retired {
		t.Fatalf("answer = %+v", typed)
	}
	if typed.Branding.Primary == nil || *typed.Branding.Primary != "#B82132" || typed.Branding.DisplayName == nil || *typed.Branding.DisplayName != "Fryto" {
		t.Fatalf("branding = %+v", typed.Branding)
	}
	if typed.Branding.LogoURL == nil || *typed.Branding.LogoURL != "/api/v1/public/tenants/fryto/logo" {
		t.Fatalf("logo url = %v, want the public route (the authenticated one needs a session)", typed.Branding.LogoURL)
	}
	if typed.Branding.IconURL != nil {
		t.Fatalf("icon url = %v, want none", typed.Branding.IconURL)
	}
}

func TestPublicTenantRetiredSlugPointsAtTheCurrentOne(t *testing.T) {
	f := newEntryFixture(t)
	_, body := f.get(t, "/api/v1/public/tenants/old-name")
	var typed Response
	if err := json.Unmarshal(body, &typed); err != nil {
		t.Fatal(err)
	}
	if !typed.Retired || typed.Slug != "fryto" {
		t.Fatalf("answer = %+v, want Retired and the current slug", typed)
	}
	if typed.Branding.LogoURL == nil || !strings.HasSuffix(*typed.Branding.LogoURL, "/fryto/logo") {
		t.Fatalf("logo url = %v, want one under the current slug", typed.Branding.LogoURL)
	}
}

func TestPublicTenantsAreIsolatedByOrganization(t *testing.T) {
	f := newEntryFixture(t)
	_, body := f.get(t, "/api/v1/public/tenants/plain")
	var typed Response
	if err := json.Unmarshal(body, &typed); err != nil {
		t.Fatal(err)
	}
	if typed.OrgID != f.orgB.String() || typed.Branding.Primary != nil || typed.Branding.LogoURL != nil {
		t.Fatalf("organization B answer leaks organization A's branding: %+v", typed)
	}
}

func TestPublicTenantUnknownAndUnavailable(t *testing.T) {
	f := newEntryFixture(t)
	if response, _ := f.get(t, "/api/v1/public/tenants/nobody"); response.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown status = %d, want 404", response.StatusCode)
	}
	if response, _ := f.get(t, "/api/v1/public/tenants/nobody/logo"); response.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown logo status = %d, want 404", response.StatusCode)
	}
	f.resolver.err = errors.New("gateway down: secret detail")
	response, body := f.get(t, "/api/v1/public/tenants/fryto")
	if response.StatusCode != http.StatusServiceUnavailable || strings.Contains(string(body), "secret") {
		t.Fatalf("outage = %d %s, want 503 with no detail", response.StatusCode, body)
	}

	empty := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{}.RegisterRoutes(empty.Group("/api/v1"))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/public/tenants/fryto", nil)
	unwired, err := empty.Test(request)
	if err != nil || unwired.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("unwired handler = %v, %v; want 503", unwired, err)
	}
}

func TestPublicLogoServesTheOrganizationsImageWithoutASession(t *testing.T) {
	f := newEntryFixture(t)

	response, body := f.get(t, "/api/v1/public/tenants/fryto/logo")
	if response.StatusCode != http.StatusOK || string(body) != logoSVG {
		t.Fatalf("logo = %d %q", response.StatusCode, body)
	}
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "image/svg+xml") {
		t.Fatalf("content-type = %q", got)
	}
	if got := response.Header.Get("Cache-Control"); got != "public, max-age=300" {
		t.Fatalf("cache-control = %q", got)
	}
	if response.Header.Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(response.Header.Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatalf("missing the SVG safety headers: %v", response.Header)
	}
	etag := response.Header.Get("ETag")
	if etag == "" {
		t.Fatal("no ETag")
	}
	if again, _ := f.get(t, "/api/v1/public/tenants/fryto/logo", "If-None-Match", etag); again.StatusCode != http.StatusNotModified {
		t.Fatalf("revalidation status = %d, want 304", again.StatusCode)
	}
	// A retired slug serves the same image, and an organization without a logo
	// or icon is a 404, never another organization's image.
	if viaOld, _ := f.get(t, "/api/v1/public/tenants/old-name/logo"); viaOld.StatusCode != http.StatusOK {
		t.Fatalf("retired slug logo status = %d, want 200", viaOld.StatusCode)
	}
	if other, _ := f.get(t, "/api/v1/public/tenants/plain/logo"); other.StatusCode != http.StatusNotFound {
		t.Fatalf("organization B logo status = %d, want 404", other.StatusCode)
	}
	if icon, _ := f.get(t, "/api/v1/public/tenants/fryto/icon"); icon.StatusCode != http.StatusNotFound {
		t.Fatalf("missing icon status = %d, want 404", icon.StatusCode)
	}
}
