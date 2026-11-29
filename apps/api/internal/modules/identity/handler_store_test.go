package identity

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
)

// fakeAccessStore implements only ListRoleAssignmentEntries. The embedded
// interface keeps the fake small: an unexpected call panics instead of
// silently succeeding.
type fakeAccessStore struct {
	AccessStore

	items []AssignmentEntry
	err   error
}

func (s fakeAccessStore) ListRoleAssignmentEntries(context.Context, string) ([]AssignmentEntry, error) {
	return s.items, s.err
}

func TestListRoleAssignmentsReturnsStoreRows(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	repository := Repository{Store: fakeAccessStore{
		items: []AssignmentEntry{{ID: id, Subject: "orbit-subject", Role: "staff"}},
	}}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Get("/iam/assignments", repository.ListRoleAssignments)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/iam/assignments?subject=orbit-subject", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var result []IAMAssignment
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].ID != id.String() || result[0].Subject != "orbit-subject" || result[0].Role != "staff" {
		t.Fatalf("result = %+v, want the store row", result)
	}
}

func TestListRoleAssignmentsStoreFailureIs500(t *testing.T) {
	repository := Repository{Store: fakeAccessStore{err: errors.New("connection reset")}}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Get("/iam/assignments", repository.ListRoleAssignments)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/iam/assignments?subject=orbit-subject", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", response.StatusCode)
	}
}
