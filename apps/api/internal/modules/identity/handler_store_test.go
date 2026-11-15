package identity

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

// fakeAccessStore implements only ListAssignments. The embedded interface
// keeps the fake small: an unexpected call panics instead of silently
// succeeding.
type fakeAccessStore struct {
	AccessStore

	items []RoleAssignment
	total int
	err   error
}

func (s fakeAccessStore) ListAssignments(context.Context, AssignmentQuery) ([]RoleAssignment, int, error) {
	return s.items, s.total, s.err
}

func TestListAssignmentsReturnsStoreRows(t *testing.T) {
	seen := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	repository := Repository{Store: fakeAccessStore{
		items: []RoleAssignment{{Subject: "orbit-subject", DisplayName: "Sara", Roles: []string{"staff"}, FirstSeen: seen, LastSeen: seen}},
		total: 1,
	}}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Get("/users/roles", repository.ListAssignments)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/users/roles", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var result pagination.Result[RoleAssignment]
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.Total != 1 || len(result.Items) != 1 || result.Items[0].Subject != "orbit-subject" || result.Items[0].Roles[0] != "staff" {
		t.Fatalf("result = %+v, want the store row", result)
	}
}

func TestListAssignmentsStoreFailureIs500(t *testing.T) {
	repository := Repository{Store: fakeAccessStore{err: errors.New("connection reset")}}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Get("/users/roles", repository.ListAssignments)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/users/roles", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", response.StatusCode)
	}
}
