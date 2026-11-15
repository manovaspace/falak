package itemlogos

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const validLogo = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 36"><path fill="#DD2E44" d="M4 4h28v28H4z"/></svg>`

var logoTestOrg = uuid.MustParse("6f1c2f60-34d7-4a4e-9b3d-5c4a3f2b1d10")

func logoTestContext(org uuid.UUID) context.Context {
	return tenancy.WithOrg(context.Background(), org)
}

func TestValidateSVGAcceptsFlatLogo(t *testing.T) {
	if err := ValidateSVG([]byte(validLogo)); err != nil {
		t.Fatalf("ValidateSVG(valid) = %v", err)
	}
}

func TestValidateSVGRejectsStyleViolations(t *testing.T) {
	cases := map[string]string{
		"empty":        "",
		"wrong grid":   `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 128 128"><path d="M0 0"/></svg>`,
		"fixed size":   `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 36" width="36"><path d="M0 0"/></svg>`,
		"text label":   `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 36"><text x="1" y="5">Cola</text></svg>`,
		"embedded img": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 36"><image href="x.png"/></svg>`,
		"script":       `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 36"><script>alert(1)</script></svg>`,
		"event":        `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 36" onload="x()"><path d="M0 0"/></svg>`,
		"external use": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 36"><path d="M0 0"/><a href="https://example.com"><path d="M1 1"/></a></svg>`,
		"not xml":      `<svg viewBox="0 0 36 36"><path></svg>`,
		"not svg":      `<html viewBox="0 0 36 36"></html>`,
		"too large":    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 36">` + strings.Repeat(`<path d="M0 0"/>`, 600) + `</svg>`,
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if err := ValidateSVG([]byte(input)); err == nil {
				t.Fatal("ValidateSVG() accepted a logo that breaks the style rules")
			}
		})
	}
}

func TestValidSlugAndKey(t *testing.T) {
	for _, slug := range []string{"chicken", "fry-box", "bell-pepper", "h2o"} {
		if !ValidSlug(slug) {
			t.Errorf("ValidSlug(%q) = false", slug)
		}
	}
	for _, slug := range []string{"", "Chicken", "fry_box", "../secret", "-x", "x-", "a--b"} {
		if ValidSlug(slug) {
			t.Errorf("ValidSlug(%q) = true", slug)
		}
	}
	if got := Key("fry-box"); got != "item-logos/fry-box.svg" {
		t.Fatalf("Key() = %q", got)
	}
	if got := OrgKey(logoTestOrg, "fry-box"); got != logoTestOrg.String()+"/item-logos/fry-box.svg" {
		t.Fatalf("OrgKey() = %q", got)
	}
}

type fixedLogoOwners struct{ org uuid.UUID }

func (o fixedLogoOwners) ItemLogoOrg(context.Context, string) (uuid.UUID, bool, error) {
	return o.org, true, nil
}

type memoryObjects struct {
	objects map[string][]byte
	types   map[string]string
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

func TestStorePutRejectsInvalidLogos(t *testing.T) {
	objects := &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}
	store := Store{Objects: objects}
	if err := store.Put(logoTestContext(logoTestOrg), "Bad Slug", []byte(validLogo)); err == nil {
		t.Fatal("Put() accepted an invalid slug")
	}
	if err := store.Put(logoTestContext(logoTestOrg), "text", []byte("<svg/>")); err == nil {
		t.Fatal("Put() accepted an invalid logo")
	}
	if len(objects.objects) != 0 {
		t.Fatalf("rejected logos were stored: %v", objects.objects)
	}
}

func TestRouteServesStoredLogoWithSafeHeaders(t *testing.T) {
	objects := &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}
	store := Store{Objects: objects, Owners: fixedLogoOwners{org: logoTestOrg}}
	if err := store.Put(logoTestContext(logoTestOrg), "chicken", []byte(validLogo)); err != nil {
		t.Fatal(err)
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{Store: store}.RegisterRoutes(app.Group("/api/v1"))

	response, err := app.Test(httptest.NewRequest("GET", "/api/v1/item-logos/chicken", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	if response.StatusCode != fiber.StatusOK || string(body) != validLogo {
		t.Fatalf("GET chicken = %d %q", response.StatusCode, body)
	}
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "image/svg+xml") {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := response.Header.Get("Content-Security-Policy"); !strings.Contains(got, "default-src 'none'") {
		t.Fatalf("Content-Security-Policy = %q", got)
	}

	for _, path := range []string{"/api/v1/item-logos/missing", "/api/v1/item-logos/..%2Fsecret"} {
		response, err := app.Test(httptest.NewRequest("GET", path, nil))
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != fiber.StatusNotFound {
			t.Fatalf("GET %s = %d, want 404", path, response.StatusCode)
		}
	}
}

func TestStoreOpenReportsMissingLogo(t *testing.T) {
	store := Store{Objects: &memoryObjects{objects: map[string][]byte{}, types: map[string]string{}}}
	if _, err := store.Open(context.Background(), "missing"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Open(missing) = %v, want storage.ErrNotFound", err)
	}
}
