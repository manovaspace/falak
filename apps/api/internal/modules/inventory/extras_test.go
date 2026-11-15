package inventory

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
)

// TestExtrasValidationRejectsUnknownFields pins ADR-053: an extras key outside
// the organization allowlist is a validation error that names the key, while a
// configured key is accepted.
func TestExtrasValidationRejectsUnknownFields(t *testing.T) {
	allowlist := []FieldDefinition{
		{Key: "supplier", Label: "Supplier", Type: "string", Required: true},
		{Key: "batch", Label: "Batch", Type: "string"},
	}

	if err := ValidateExtras(map[string]any{"supplier": "A", "lot": "L1"}, allowlist); err == nil {
		t.Fatal("ValidateExtras accepted an unknown optional field")
	} else if !strings.Contains(err.Error(), `unknown optional field "lot"`) {
		t.Fatalf("error = %q, want it to name the unknown field", err)
	}

	if err := ValidateExtras(map[string]any{"supplier": "A", "batch": "B1"}, allowlist); err != nil {
		t.Fatalf("ValidateExtras rejected configured fields: %v", err)
	}

	if err := ValidateExtras(map[string]any{"batch": "B1"}, allowlist); err == nil {
		t.Fatal("ValidateExtras accepted a missing required field")
	}
}

type extraFieldStore struct {
	Store
	config OrgFieldConfig
	saved  models.ItemInput
}

func (s *extraFieldStore) GetFieldConfig(context.Context) (OrgFieldConfig, error) {
	return s.config, nil
}

func (s *extraFieldStore) SaveItem(_ context.Context, _ uuid.UUID, input models.ItemInput) (models.Item, error) {
	s.saved = input
	return models.Item{ID: uuid.New(), Extras: input.Extras}, nil
}

func TestSaveItemRejectsUnknownExtrasBeforeTheStore(t *testing.T) {
	store := &extraFieldStore{config: OrgFieldConfig{
		Fields: []FieldDefinition{{Key: "batch", Label: "Batch", Type: "string"}},
	}}
	handler := NewHandler(store)
	app := newErrorEnvelopeApp()
	app.Post("/items", handler.SaveItem)

	request := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{"extras":{"lot":"x"}}`))
	request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.StatusCode)
	}
	if store.saved.Extras != nil {
		t.Fatal("unknown extras reached the store")
	}
}

func TestSaveItemAcceptsConfiguredExtras(t *testing.T) {
	store := &extraFieldStore{config: OrgFieldConfig{
		Fields: []FieldDefinition{{Key: "batch", Label: "Batch", Type: "string"}},
	}}
	handler := NewHandler(store)
	app := newErrorEnvelopeApp()
	app.Post("/items", handler.SaveItem)

	request := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{"extras":{"batch":"B1"}}`))
	request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", response.StatusCode)
	}
	if store.saved.Extras["batch"] != "B1" {
		t.Fatalf("saved extras = %+v, want batch B1", store.saved.Extras)
	}
}
