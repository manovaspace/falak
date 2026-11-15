package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// codedStore returns the refusal it is given from the category and item writes.
// Item writes read an empty field configuration, so the refusal comes from the
// write itself.
type codedStore struct {
	Store
	err error
}

func (s codedStore) SaveCategory(context.Context, uuid.UUID, models.CategoryInput) (models.Category, error) {
	return models.Category{}, s.err
}

func (s codedStore) SaveItem(context.Context, uuid.UUID, models.ItemInput) (models.Item, error) {
	return models.Item{}, s.err
}

func (s codedStore) GetFieldConfig(context.Context) (OrgFieldConfig, error) {
	return OrgFieldConfig{}, nil
}

// failureOf maps err through the handler and returns the failure it renders.
func failureOf(t *testing.T, err error) *apierr.Failure {
	t.Helper()
	var failure *apierr.Failure
	if !errors.As(inventoryError(err), &failure) {
		t.Fatalf("inventoryError(%v) is not an apierr.Failure", err)
	}
	return failure
}

func TestCodedErrorsKeepTheirSentinels(t *testing.T) {
	if !errors.Is(conflictError(apierr.InsufficientStock, "insufficient stock"), ErrConflict) {
		t.Fatal("conflictError does not unwrap to ErrConflict")
	}
	if !errors.Is(forbiddenError(apierr.PermissionRequired, "x"), ErrForbidden) {
		t.Fatal("forbiddenError does not unwrap to ErrForbidden")
	}
}

func TestCodedConflictsReachTheClientThroughTheHandler(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		err     error
		code    apierr.Code
		message string
	}{
		{
			name:    "duplicate code",
			path:    "/categories",
			err:     classifyDBError(errors.New(`pq: duplicate key value violates unique constraint "categories_slug_key"`)),
			code:    apierr.DuplicateCode,
			message: "duplicate code or slug",
		},
		{
			name:    "referenced entity in use",
			path:    "/categories",
			err:     classifyDBError(errors.New("pq: update or delete violates foreign key constraint")),
			code:    apierr.ReferenceConflict,
			message: "referenced entity is missing or in use",
		},
		{
			name:    "category inactive",
			path:    "/items",
			err:     conflictError(apierr.CategoryInactive, "category is inactive"),
			code:    apierr.CategoryInactive,
			message: "category is inactive",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewHandler(codedStore{err: test.err})
			app := newErrorEnvelopeApp()
			app.Post("/categories", handler.SaveCategory)
			app.Post("/items", handler.SaveItem)

			request := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(`{}`))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = response.Body.Close() }()
			if response.StatusCode != http.StatusConflict {
				t.Fatalf("status = %d, want 409", response.StatusCode)
			}
			var envelope middleware.ErrorResponse
			if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
				t.Fatal(err)
			}
			if envelope.Error != string(test.code) || envelope.Message != test.message {
				t.Fatalf("envelope = %+v, want code %q message %q", envelope, test.code, test.message)
			}
		})
	}
}

func TestStorageMismatchCodeFromLocationCheck(t *testing.T) {
	tx := locationTx{found: movementLocation{active: true, capability: "fridge"}}
	err := validateActiveLocation(context.Background(), tx, uuid.New(), "ambient")
	failure := failureOf(t, err)
	if failure.Status != http.StatusConflict || failure.Code != apierr.StorageMismatch || failure.Message != "item cannot be stored at this location" {
		t.Fatalf("failure = %+v, want 409 storage_mismatch", failure)
	}
	if !errors.Is(err, ErrConflict) {
		t.Fatal("storage mismatch no longer unwraps to ErrConflict")
	}
}

func TestAdjustWithoutPermissionIsPermissionRequired(t *testing.T) {
	location := uuid.New()
	count := 1.0
	request := models.MovementBatchRequest{
		RequestID: uuid.New(),
		Action:    models.InventoryActionAdjust,
		Entries:   []models.MovementBatchEntry{{ItemID: uuid.New(), LocationID: &location, PhysicalCount: &count}},
	}
	failure := failureOf(t, validateBatch(request, false))
	if failure.Status != http.StatusForbidden || failure.Code != apierr.PermissionRequired {
		t.Fatalf("failure = %+v, want 403 permission_required", failure)
	}
}

// locationTx serves one location to validateActiveLocation.
type locationTx struct {
	movementBatchTx
	found movementLocation
}

func (tx locationTx) location(context.Context, uuid.UUID) (movementLocation, error) {
	return tx.found, nil
}
