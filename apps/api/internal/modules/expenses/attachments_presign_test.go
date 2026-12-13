package expenses

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
)

func TestPresignAttachmentValidation(t *testing.T) {
	handler := Handler{
		Storage:         &memoryObjectStore{objects: make(map[string][]byte)},
		ObjectLifecycle: &storageobjects.Service{},
		MaxUpload:       10 << 20,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Post("/entries/:id/attachments/upload-url", withTestPrincipal(func(c fiber.Ctx) error {
		return handler.handlePresignAttachmentUpload(c, attachmentTarget{
			ownerType: AttachmentOwnerEntry,
		})
	}))

	cases := []struct {
		name   string
		body   string
		status int
	}{
		{
			name:   "unsupported media type",
			body:   `{"filename":"x.webp","media_type":"image/webp","size_bytes":100,"sha256":"` + strings.Repeat("a", 64) + `"}`,
			status: http.StatusUnsupportedMediaType,
		},
		{
			name:   "file too large",
			body:   `{"filename":"x.pdf","media_type":"application/pdf","size_bytes":20000000,"sha256":"` + strings.Repeat("a", 64) + `"}`,
			status: http.StatusRequestEntityTooLarge,
		},
		{
			name:   "invalid sha256",
			body:   `{"filename":"x.pdf","media_type":"application/pdf","size_bytes":100,"sha256":"bad"}`,
			status: http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/entries/00000000-0000-4000-8000-000000000001/attachments/upload-url", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			res, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", res.StatusCode, tc.status)
			}
		})
	}
}
