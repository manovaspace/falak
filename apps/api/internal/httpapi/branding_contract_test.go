package httpapi_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/testutil"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

func TestContractBrandingPermissionsAndSession(t *testing.T) {
	h := newContractHarness(t)

	defaults := h.request(t, http.MethodGet, "/api/v1/branding", contractStaff, nil)
	requireStatus(t, defaults, http.StatusOK)
	if body := decodeBody[branding.Response](t, defaults); body.Primary != nil || body.Accent != nil || body.PrimaryForeground != nil || body.LogoURL != nil || body.IconURL != nil {
		t.Fatalf("default branding = %+v, want nulls", body)
	}

	staffWrite := h.request(t, http.MethodPut, "/api/v1/branding", contractStaff, []byte(`{"display_name":"Staff","primary":"#B82132"}`))
	requireError(t, staffWrite, http.StatusForbidden, apierr.Forbidden, "insufficient permission")

	adminWrite := h.request(t, http.MethodPut, "/api/v1/branding", contractAdmin, []byte(`{"display_name":"  Fryto   Ops  ","primary":"#b82132","accent":"#8d1523"}`))
	requireStatus(t, adminWrite, http.StatusOK)
	updated := decodeBody[branding.Response](t, adminWrite)
	if updated.DisplayName == nil || *updated.DisplayName != "Fryto Ops" ||
		updated.Primary == nil || *updated.Primary != "#B82132" ||
		updated.Accent == nil || *updated.Accent != "#8D1523" ||
		updated.PrimaryForeground == nil || *updated.PrimaryForeground != "#FFFFFF" {
		t.Fatalf("updated branding = %+v", updated)
	}

	lowContrast := h.request(t, http.MethodPut, "/api/v1/branding", contractAdmin, []byte(`{"primary":"#777777"}`))
	requireErrorCode(t, lowContrast, http.StatusBadRequest, "color_low_contrast")
	badColor := h.request(t, http.MethodPut, "/api/v1/branding", contractAdmin, []byte(`{"primary":"red"}`))
	requireErrorCode(t, badColor, http.StatusBadRequest, "invalid_color")

	session := h.request(t, http.MethodGet, "/api/v1/auth/session", contractStaff, nil)
	requireStatus(t, session, http.StatusOK)
	sessionBody := decodeBody[struct {
		Branding branding.Response `json:"branding"`
	}](t, session)
	if sessionBody.Branding.Primary == nil || *sessionBody.Branding.Primary != "#B82132" || sessionBody.Branding.DisplayName == nil || *sessionBody.Branding.DisplayName != "Fryto Ops" {
		t.Fatalf("session branding = %+v", sessionBody.Branding)
	}

	logo := pngFixture()
	uploaded := h.uploadBrandingAsset(t, http.MethodPut, "/api/v1/branding/logo", contractAdmin, "logo.png", logo)
	requireStatus(t, uploaded, http.StatusOK)
	uploadedBody := decodeBody[branding.Response](t, uploaded)
	if uploadedBody.LogoURL == nil || *uploadedBody.LogoURL != branding.LogoPath {
		t.Fatalf("logo URL = %v", uploadedBody.LogoURL)
	}
	key := testutil.OrgID.String() + "/branding/logo"
	if _, ok := h.objects.objects[key]; !ok {
		t.Fatalf("logo is not stored under the organization prefix %q: %v", key, h.objects.objects)
	}

	served := h.request(t, http.MethodGet, "/api/v1/branding/logo", contractStaff, nil)
	requireStatus(t, served, http.StatusOK)
	servedBody, _ := io.ReadAll(served.Body)
	_ = served.Body.Close()
	if !bytes.Equal(servedBody, logo) {
		t.Fatalf("served logo = %x, want %x", servedBody, logo)
	}
	for header, want := range map[string]string{
		"Content-Type":           "image/png",
		"Cache-Control":          "private, max-age=300",
		"X-Content-Type-Options": "nosniff",
	} {
		if got := served.Header.Get(header); got != want {
			t.Fatalf("%s = %q, want %q", header, got, want)
		}
	}
	etag := served.Header.Get("ETag")
	if !strings.HasPrefix(etag, `"`) || !strings.HasSuffix(etag, `"`) {
		t.Fatalf("ETag = %q, want a strong quoted tag", etag)
	}

	notModified := httptest.NewRequest(http.MethodGet, "/api/v1/branding/logo", nil)
	notModified.Header.Set("Authorization", "Bearer "+h.tokens[contractStaff])
	notModified.Header.Set("If-None-Match", etag)
	cached, err := h.app.Test(notModified, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	if cached.StatusCode != http.StatusNotModified {
		t.Fatalf("conditional GET status = %d, want 304", cached.StatusCode)
	}
	_ = cached.Body.Close()

	icon := contractPNG(t, 64, 64)
	iconUpload := h.uploadBrandingAsset(t, http.MethodPut, "/api/v1/branding/icon", contractAdmin, "icon.png", icon)
	requireStatus(t, iconUpload, http.StatusOK)
	iconBody := decodeBody[branding.Response](t, iconUpload)
	if iconBody.IconURL == nil || *iconBody.IconURL != branding.IconPath {
		t.Fatalf("icon URL = %v", iconBody.IconURL)
	}

	nonSquare := h.uploadBrandingAsset(t, http.MethodPut, "/api/v1/branding/icon", contractAdmin, "wide.png", contractPNG(t, 64, 32))
	requireErrorCode(t, nonSquare, http.StatusBadRequest, "icon_not_square")

	oversize := h.uploadBrandingAsset(t, http.MethodPut, "/api/v1/branding/logo", contractAdmin, "large.png", append(logo, make([]byte, 512<<10)...))
	requireErrorCode(t, oversize, http.StatusRequestEntityTooLarge, "asset_too_large")

	hostile := h.request(t, http.MethodPut, "/api/v1/branding/logo", contractAdmin, []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	requireErrorCode(t, hostile, http.StatusBadRequest, "invalid_svg")

	wrongMagic := h.request(t, http.MethodPut, "/api/v1/branding/logo", contractAdmin, []byte("not an image"))
	requireErrorCode(t, wrongMagic, http.StatusUnsupportedMediaType, "unsupported_asset_type")

	reset := h.request(t, http.MethodDelete, "/api/v1/branding/logo", contractAdmin, nil)
	requireStatus(t, reset, http.StatusOK)
	if body := decodeBody[branding.Response](t, reset); body.LogoURL != nil {
		t.Fatalf("logo URL after reset = %v", body.LogoURL)
	}
	missing := h.request(t, http.MethodGet, "/api/v1/branding/logo", contractStaff, nil)
	requireErrorCode(t, missing, http.StatusNotFound, "branding_asset_not_found")
}

func TestContractBrandingSVGHeaders(t *testing.T) {
	h := newContractHarness(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 161 186"><path fill="#8E2C2B" d="M0 0H161V65H118V124H70V186H0Z"/></svg>`)
	upload := h.uploadBrandingAsset(t, http.MethodPut, "/api/v1/branding/logo", contractAdmin, "logo.svg", svg)
	requireStatus(t, upload, http.StatusOK)
	_ = decodeBody[branding.Response](t, upload)

	served := h.request(t, http.MethodGet, "/api/v1/branding/logo", contractStaff, nil)
	requireStatus(t, served, http.StatusOK)
	body, _ := io.ReadAll(served.Body)
	_ = served.Body.Close()
	if !bytes.Equal(body, svg) {
		t.Fatalf("served SVG = %q", body)
	}
	for header, want := range map[string]string{
		"Content-Type":            "image/svg+xml",
		"Cache-Control":           "private, max-age=300",
		"X-Content-Type-Options":  "nosniff",
		"Content-Security-Policy": "default-src 'none'; style-src 'unsafe-inline'",
	} {
		if got := served.Header.Get(header); got != want {
			t.Fatalf("%s = %q, want %q", header, got, want)
		}
	}
}

func (h contractHarness) uploadBrandingAsset(t *testing.T, method, path, subject, filename string, contents []byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	file, err := form.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(contents); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(method, path, &body)
	request.Header.Set("Origin", contractOrigin)
	request.Header.Set("Content-Type", form.FormDataContentType())
	request.Header.Set("Authorization", "Bearer "+h.tokens[subject])
	response, err := h.app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func contractPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	source := image.NewRGBA(image.Rect(0, 0, width, height))
	source.Set(0, 0, color.RGBA{R: 0xB8, G: 0x21, B: 0x32, A: 0xFF})
	var output bytes.Buffer
	if err := png.Encode(&output, source); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}
