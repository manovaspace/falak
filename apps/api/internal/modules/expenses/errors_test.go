package expenses

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity/identitytest"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// newTestApp returns a Fiber app that renders refusals through the production
// error envelope, so the tests read the same status and code clients see.
func newTestApp() *fiber.App {
	return fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
}

type allowAllAuthorizer struct{}

func (allowAllAuthorizer) Check(context.Context, authorization.Principal, authorization.Permission, authorization.Resource) (authorization.Decision, error) {
	return authorization.Decision{Allowed: true, Reason: "granted"}, nil
}

func (allowAllAuthorizer) AllowedScopes(context.Context, authorization.Principal, authorization.Permission, string) (bool, []string, error) {
	return true, nil, nil
}

// withTestPrincipal attaches a caller, as the authentication middleware does.
func withTestPrincipal(handler fiber.Handler) fiber.Handler {
	orgID := uuid.MustParse("00000000-0000-4000-8000-000000000001")
	return func(c fiber.Ctx) error {
		identitytest.Attach(c, identity.Principal{Subject: "test-subject", OrgID: orgID}, allowAllAuthorizer{})
		return handler(c)
	}
}

// Entry reports no payroll entry, so the payroll guard lets the request through.
func (paymentStore) Entry(context.Context, string) (Entry, error) { return Entry{}, nil }

// paymentStore answers RecordPayment with a fixed refusal and nothing else.
type paymentStore struct {
	Store

	err error
}

func (s paymentStore) Expense(_ context.Context, id string) (Expense, *string, error) {
	return Expense{ID: id}, nil, nil
}

func (s paymentStore) RecordPayment(context.Context, PaymentRecord) (Payment, error) {
	return Payment{}, s.err
}

// multipartUpload builds a multipart body with the text fields and one file.
func multipartUpload(t *testing.T, fields map[string]string, filename string, contents []byte) (string, []byte) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(contents); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return writer.FormDataContentType(), body.Bytes()
}

func TestRefusalsRenderStatusAndCode(t *testing.T) {
	const (
		categoryPath = "/expense-categories/6f2f0f0e-0000-4000-8000-000000000001"
		expensePath  = "/expenses/6f2f0f0e-0000-4000-8000-000000000002/payments"
	)
	// jsonBody is a request body with its content type.
	jsonBody := func(body string) func(*testing.T) (string, []byte) {
		return func(*testing.T) (string, []byte) { return "application/json", []byte(body) }
	}

	tests := []struct {
		name       string
		method     string
		route      string
		path       string
		handler    fiber.Handler
		body       func(t *testing.T) (contentType string, body []byte)
		wantStatus int
		wantCode   apierr.Code
	}{
		{
			name:       "invalid category body",
			method:     http.MethodPost,
			route:      "/expense-categories",
			path:       "/expense-categories",
			handler:    Handler{Store: fakeExpenseStore{}}.createCategory,
			body:       jsonBody(`{"name_fa":`),
			wantStatus: http.StatusBadRequest,
			wantCode:   apierr.InvalidBody,
		},
		{
			name:       "category already exists",
			method:     http.MethodPost,
			route:      "/expense-categories",
			path:       "/expense-categories",
			handler:    Handler{Store: fakeExpenseStore{insertCategoryErr: ErrExpenseCategoryConflict}}.createCategory,
			body:       jsonBody(`{"name_fa":"الف","name_en":"Alpha"}`),
			wantStatus: http.StatusConflict,
			wantCode:   apierr.ExpenseCategoryExists,
		},
		{
			name:       "category get not found",
			method:     http.MethodGet,
			route:      "/expense-categories/:id",
			path:       categoryPath,
			handler:    Handler{Store: fakeExpenseStore{categoryErr: ErrExpenseCategoryNotFound}}.getCategory,
			body:       func(*testing.T) (string, []byte) { return "", nil },
			wantStatus: http.StatusNotFound,
			wantCode:   apierr.ExpenseCategoryNotFound,
		},
		{
			name:       "category not found",
			method:     http.MethodPatch,
			route:      "/expense-categories/:id",
			path:       categoryPath,
			handler:    Handler{Store: fakeExpenseStore{updateCategoryErr: ErrExpenseCategoryNotFound}}.updateCategory,
			body:       jsonBody(`{"name_fa":"الف"}`),
			wantStatus: http.StatusNotFound,
			wantCode:   apierr.ExpenseCategoryNotFound,
		},
		{
			name:    "expense file too large",
			method:  http.MethodPost,
			route:   "/expenses",
			path:    "/expenses",
			handler: Handler{Store: fakeExpenseStore{}, MaxUpload: 8}.create,
			body: func(t *testing.T) (string, []byte) {
				return multipartUpload(t, map[string]string{"category_id": "6f2f0f0e-0000-4000-8000-000000000003", "amount": "25000"}, "note.png", bytes.Repeat([]byte("a"), 64))
			},
			wantStatus: http.StatusRequestEntityTooLarge,
			wantCode:   apierr.FileTooLarge,
		},
		{
			name:       "payment exceeds remaining balance",
			method:     http.MethodPost,
			route:      "/expenses/:id/payments",
			path:       expensePath,
			handler:    withTestPrincipal(Handler{Store: paymentStore{err: &OverpaymentError{RemainingMinorUnits: "100"}}}.recordPayment),
			body:       jsonBody(`{"amount":"1000","method":"cash"}`),
			wantStatus: http.StatusConflict,
			wantCode:   apierr.PaymentExceedsRemaining,
		},
		{
			name:       "payment for missing expense",
			method:     http.MethodPost,
			route:      "/expenses/:id/payments",
			path:       expensePath,
			handler:    withTestPrincipal(Handler{Store: paymentStore{err: ErrExpenseNotFound}}.recordPayment),
			body:       jsonBody(`{"amount":"1000","method":"cash"}`),
			wantStatus: http.StatusNotFound,
			wantCode:   apierr.ExpenseNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp()
			switch tt.method {
			case http.MethodGet:
				app.Get(tt.route, tt.handler)
			case http.MethodPost:
				app.Post(tt.route, tt.handler)
			case http.MethodPatch:
				app.Patch(tt.route, tt.handler)
			default:
				t.Fatalf("unsupported method %s", tt.method)
			}
			contentType, body := tt.body(t)
			request := httptest.NewRequest(tt.method, tt.path, bytes.NewReader(body))
			request.Header.Set("Content-Type", contentType)
			response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = response.Body.Close() }()
			raw, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", response.StatusCode, tt.wantStatus, raw)
			}
			var envelope middleware.ErrorResponse
			if err := json.Unmarshal(raw, &envelope); err != nil {
				t.Fatalf("body is not an error envelope: %v, body = %s", err, raw)
			}
			if envelope.Error != string(tt.wantCode) || envelope.StatusCode != tt.wantStatus || envelope.Message == "" {
				t.Fatalf("envelope = %+v, want status %d code %q", envelope, tt.wantStatus, tt.wantCode)
			}
		})
	}
}
