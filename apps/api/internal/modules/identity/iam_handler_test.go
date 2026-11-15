package identity

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
)

// Each refusal below is returned before the store is read, so a zero
// Repository exercises the validation paths without a database.
func TestIAMRefusalsCarryCodes(t *testing.T) {
	repository := Repository{}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Post("/iam/roles", repository.CreateRole)
	app.Patch("/iam/roles/:key", repository.UpdateRole)
	app.Delete("/iam/assignments/:id", repository.DeleteRoleAssignment)
	app.Put("/subjects/:subject/assignments", repository.ReplaceAssignment)

	tests := []struct {
		name, method, path, body string
		status                   int
		code                     string
	}{
		{"role body is not JSON", http.MethodPost, "/iam/roles", `not-json`, http.StatusBadRequest, "invalid_role"},
		{"role key is empty", http.MethodPost, "/iam/roles", `{"key":"","name":"Ops","permissions":[]}`, http.StatusBadRequest, "invalid_role"},
		{"unknown permission", http.MethodPost, "/iam/roles", `{"key":"ops","name":"Ops","permissions":["no.such.permission"]}`, http.StatusBadRequest, "unknown_permission"},
		{"patch without fields", http.MethodPatch, "/iam/roles/ops", `{}`, http.StatusBadRequest, "invalid_role"},
		{"assignment id is not a UUID", http.MethodDelete, "/iam/assignments/not-a-uuid", "", http.StatusNotFound, "assignment_not_found"},
		{"assignment body is not JSON", http.MethodPut, "/subjects/sub-1/assignments", `not-json`, http.StatusBadRequest, "invalid_assignment"},
		{"assignment role is outside the set", http.MethodPut, "/subjects/sub-1/assignments", `{"roles":["owner"]}`, http.StatusBadRequest, "invalid_role"},
		{"assignment scope type is unknown", http.MethodPut, "/subjects/sub-1/assignments", `{"roles":["staff"],"scope":{"type":"team","id":"x"}}`, http.StatusBadRequest, "invalid_scope"},
		{"location scope without a location validator", http.MethodPut, "/subjects/sub-1/assignments", `{"roles":["staff"],"scope":{"type":"location","id":"0b8e2f2c-8f5e-4a53-9a0b-1f0c1d2e3f40"}}`, http.StatusNotFound, "location_not_found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			iamCodeError(t, response, tt.status, tt.code)
		})
	}
}
