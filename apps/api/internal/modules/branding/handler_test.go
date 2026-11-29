package branding

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
)

// Each refusal below is returned before the store is written, so an empty
// Store exercises the validation paths without a database.
func TestBrandingRefusalsCarryCodes(t *testing.T) {
	handler := Handler{Store: &Store{}}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Put("/branding", handler.update)
	app.Put("/branding/logo", handler.putAsset(AssetLogo))

	const jsonType, imageType = "application/json", "image/png"
	tooLong := strings.Repeat("a", 61)
	tests := []struct {
		name, path, contentType, body string
		status                        int
		code                          string
	}{
		{"low contrast primary", "/branding", jsonType, `{"primary":"#777777"}`, fiber.StatusBadRequest, "color_low_contrast"},
		{"low contrast seed.primary", "/branding", jsonType, `{"seed":{"primary":"#777777"}}`, fiber.StatusBadRequest, "color_low_contrast"},
		{"invalid primary color", "/branding", jsonType, `{"primary":"red"}`, fiber.StatusBadRequest, "invalid_color"},
		{"invalid seed.primary color", "/branding", jsonType, `{"seed":{"primary":"red"}}`, fiber.StatusBadRequest, "invalid_color"},
		{"primary missing", "/branding", jsonType, `{"primary":"  "}`, fiber.StatusBadRequest, "primary_required"},
		{"display name too long", "/branding", jsonType, `{"display_name":"` + tooLong + `","primary":"#B82132"}`, fiber.StatusBadRequest, "invalid_display_name"},
		{"empty logo body", "/branding/logo", imageType, ``, fiber.StatusBadRequest, "asset_required"},
		{"oversize logo", "/branding/logo", imageType, strings.Repeat("a", int(AssetLogo.MaxBytes())+1), fiber.StatusRequestEntityTooLarge, "asset_too_large"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPut, tt.path, strings.NewReader(tt.body))
			request.Header.Set("Content-Type", tt.contentType)
			response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = response.Body.Close() }()
			var envelope middleware.ErrorResponse
			if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != tt.status || envelope.Error != tt.code || envelope.Message == "" || envelope.Message == tt.code {
				t.Fatalf("status = %d, envelope = %+v; want %d code %q with a prose message", response.StatusCode, envelope, tt.status, tt.code)
			}
		})
	}
}
