package discrepancies

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
)

type fakeToleranceStore struct {
	Store
	getFunc    func(ctx context.Context, targetType string, targetID uuid.UUID) (Tolerance, error)
	upsertFunc func(ctx context.Context, tol Tolerance) (Tolerance, error)
}

func (f *fakeToleranceStore) GetTolerance(ctx context.Context, targetType string, targetID uuid.UUID) (Tolerance, error) {
	return f.getFunc(ctx, targetType, targetID)
}

func (f *fakeToleranceStore) UpsertTolerance(ctx context.Context, tol Tolerance) (Tolerance, error) {
	return f.upsertFunc(ctx, tol)
}

func newToleranceTestApp(store Store) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	h := Handler{Store: store}
	app.Get("/api/v1/discrepancies/tolerances", h.getTolerance)
	app.Put("/api/v1/discrepancies/tolerances", h.upsertTolerance)
	return app
}

func TestGetToleranceHandler(t *testing.T) {
	itemID := uuid.New()
	pct := "2.5"
	want := Tolerance{ID: uuid.New(), TargetType: ItemTargetType, TargetID: itemID, Percent: &pct}

	store := &fakeToleranceStore{
		getFunc: func(_ context.Context, targetType string, targetID uuid.UUID) (Tolerance, error) {
			if targetType == ItemTargetType && targetID == itemID {
				return want, nil
			}
			return Tolerance{}, ErrNotFound
		},
	}
	app := newToleranceTestApp(store)

	// Found
	req := httptest.NewRequest(http.MethodGet, "/api/v1/discrepancies/tolerances?target_type=item&target_id="+itemID.String(), nil)
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET found status = %d, want 200", res.StatusCode)
	}
	var got struct {
		Tolerance *Tolerance `json:"tolerance"`
	}
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Tolerance == nil || got.Tolerance.ID != want.ID || got.Tolerance.Percent == nil || *got.Tolerance.Percent != "2.5" {
		t.Fatalf("GET found body = %+v", got.Tolerance)
	}

	// Not found returns {tolerance: null}
	req = httptest.NewRequest(http.MethodGet, "/api/v1/discrepancies/tolerances?target_type=category&target_id="+uuid.NewString(), nil)
	res, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET missing status = %d, want 200", res.StatusCode)
	}
	got.Tolerance = &want
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Tolerance != nil {
		t.Fatalf("GET missing tolerance = %+v, want nil", got.Tolerance)
	}

	// Invalid target_type
	req = httptest.NewRequest(http.MethodGet, "/api/v1/discrepancies/tolerances?target_type=bad&target_id="+itemID.String(), nil)
	res, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("GET bad target_type status = %d, want 400", res.StatusCode)
	}

	// Invalid target_id
	req = httptest.NewRequest(http.MethodGet, "/api/v1/discrepancies/tolerances?target_type=item&target_id=not-a-uuid", nil)
	res, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("GET bad target_id status = %d, want 400", res.StatusCode)
	}
}

func TestUpsertToleranceHandler(t *testing.T) {
	itemID := uuid.New()
	savedID := uuid.New()
	var captured Tolerance

	store := &fakeToleranceStore{
		upsertFunc: func(_ context.Context, tol Tolerance) (Tolerance, error) {
			captured = tol
			tol.ID = savedID
			return tol, nil
		},
	}
	app := newToleranceTestApp(store)

	body := `{"target_type":"item","target_id":"` + itemID.String() + `","percent":"1.5"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/discrepancies/tolerances", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200", res.StatusCode)
	}
	if captured.TargetType != ItemTargetType || captured.TargetID != itemID || captured.Percent == nil || *captured.Percent != "1.5" {
		t.Fatalf("captured = %+v", captured)
	}
	var got Tolerance
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.ID != savedID {
		t.Fatalf("response ID = %s, want %s", got.ID, savedID)
	}

	// Invalid JSON body
	req = httptest.NewRequest(http.MethodPut, "/api/v1/discrepancies/tolerances", bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	res, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("PUT invalid json status = %d, want 400", res.StatusCode)
	}
}
