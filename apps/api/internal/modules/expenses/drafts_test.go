package expenses

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity/identitytest"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/orbit-auth/authorization"
)

type fakeDraftStore struct {
	Store

	listDraftsFn   func(context.Context, DraftListFilter) ([]ExpenseDraft, int, error)
	draftFn        func(context.Context, string) (ExpenseDraft, *string, error)
	updateFn       func(context.Context, DraftUpdate) (*string, error)
	deleteFn       func(context.Context, uuid.UUID, string) ([]string, error)
	expenseByKeyFn func(context.Context, string) (string, string, bool, error)
	expenseFn      func(context.Context, string) (Expense, *string, error)
	catActive      bool
	account        Account
}

func (s fakeDraftStore) ExpenseByCreationKey(ctx context.Context, key string) (string, string, bool, error) {
	if s.expenseByKeyFn != nil {
		return s.expenseByKeyFn(ctx, key)
	}
	return "", "", false, nil
}
func (s fakeDraftStore) Expense(ctx context.Context, id string) (Expense, *string, error) {
	if s.expenseFn != nil {
		return s.expenseFn(ctx, id)
	}
	return Expense{}, nil, ErrExpenseNotFound
}

func (s fakeDraftStore) ListDrafts(ctx context.Context, f DraftListFilter) ([]ExpenseDraft, int, error) {
	return s.listDraftsFn(ctx, f)
}
func (s fakeDraftStore) Draft(ctx context.Context, id string) (ExpenseDraft, *string, error) {
	return s.draftFn(ctx, id)
}

// DraftOrAssetSale answers the decision-route lookup with the same draft, so
// get, post and delete reach the same authorization checks as before.
func (s fakeDraftStore) DraftOrAssetSale(ctx context.Context, id string) (ExpenseDraft, *string, error) {
	return s.draftFn(ctx, id)
}
func (s fakeDraftStore) UpdateDraft(ctx context.Context, u DraftUpdate) (*string, error) {
	return s.updateFn(ctx, u)
}
func (s fakeDraftStore) DeleteDraft(ctx context.Context, id uuid.UUID, actor string) ([]string, error) {
	return s.deleteFn(ctx, id, actor)
}
func (s fakeDraftStore) Category(_ context.Context, id uuid.UUID) (ExpenseCategory, error) {
	return ExpenseCategory{
		ID: id.String(), NameFA: "تست", NameEN: "Test",
		Nature: NatureOperating, Depth: 1, FieldToggles: DefaultCoreFieldToggles(), IsActive: s.catActive,
	}, nil
}
func (s fakeDraftStore) CategoryActive(context.Context, uuid.UUID) (bool, error) {
	return s.catActive, nil
}
func (s fakeDraftStore) Account(context.Context, uuid.UUID) (Account, error) {
	return s.account, nil
}

// MoneyAccount answers the account_id lookup with the same organization-wide
// bank account that Account reports.
func (s fakeDraftStore) MoneyAccount(context.Context, uuid.UUID) (MoneyAccount, error) {
	return MoneyAccount{ID: s.account.ID, Kind: KindBankAccount, IsActive: s.account.IsActive}, nil
}
func (s fakeDraftStore) GetFieldConfig(context.Context) (OrgFieldConfig, error) {
	return OrgFieldConfig{}, nil
}

func TestDraftStaleFlagAfter30Days(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	if isDraftStale(now.Add(-29*24*time.Hour), now) {
		t.Fatal("29-day draft must not be stale")
	}
	if isDraftStale(now.Add(-30*24*time.Hour), now) {
		t.Fatal("exact 30-day draft must not be stale")
	}
	if !isDraftStale(now.Add(-30*24*time.Hour-time.Second), now) {
		t.Fatal("draft older than 30 days must be stale")
	}
}

func TestDraftAuthorizationIsolation(t *testing.T) {
	draftID := uuid.NewString()
	authorDraft := ExpenseDraft{
		ID:              draftID,
		RecordStatus:    "draft",
		UploaderSubject: "author-1",
	}

	t.Run("list narrows to author without PermFinanceEntriesRead", func(t *testing.T) {
		var captured DraftListFilter
		handler := Handler{Store: fakeDraftStore{
			listDraftsFn: func(_ context.Context, f DraftListFilter) ([]ExpenseDraft, int, error) {
				captured = f
				return []ExpenseDraft{authorDraft}, 1, nil
			},
		}}
		app := newTestApp()
		app.Get("/expenses/drafts", func(c fiber.Ctx) error {
			identitytest.Attach(
				c,
				identity.Principal{Subject: "author-1", OrgID: uuid.New()},
				identitytest.Stub{Grants: []identitytest.Grant{{Permission: identity.PermFinanceEntriesReadOwn}}},
			)
			return handler.listDrafts(c)
		})
		res, err := app.Test(httptest.NewRequest(http.MethodGet, "/expenses/drafts", nil), fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", res.StatusCode)
		}
		if !captured.AuthorOnly || captured.Author != "author-1" {
			t.Fatalf("filter = %+v, want AuthorOnly=true for author-1", captured)
		}
	})

	t.Run("list allows all org drafts with PermFinanceEntriesRead unless mine=true", func(t *testing.T) {
		var captured DraftListFilter
		handler := Handler{Store: fakeDraftStore{
			listDraftsFn: func(_ context.Context, f DraftListFilter) ([]ExpenseDraft, int, error) {
				captured = f
				return []ExpenseDraft{authorDraft}, 1, nil
			},
		}}
		app := newTestApp()
		app.Get("/expenses/drafts", func(c fiber.Ctx) error {
			identitytest.Attach(
				c,
				identity.Principal{
					Subject: "manager-1",
					OrgID:   uuid.New(),
					Roles:   []authorization.Role{identity.RoleAdmin},
				},
				identitytest.Stub{Grants: []identitytest.Grant{{Permission: identity.PermFinanceEntriesRead}}},
			)
			return handler.listDrafts(c)
		})

		res, err := app.Test(httptest.NewRequest(http.MethodGet, "/expenses/drafts", nil), fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if captured.AuthorOnly {
			t.Fatalf("manager filter = %+v, want AuthorOnly=false", captured)
		}

		resMine, err := app.Test(httptest.NewRequest(http.MethodGet, "/expenses/drafts?mine=true", nil), fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resMine.Body.Close() }()
		var page pagination.Result[ExpenseDraft]
		if err := json.NewDecoder(resMine.Body).Decode(&page); err != nil {
			t.Fatal(err)
		}
		if !captured.AuthorOnly || captured.Author != "manager-1" {
			t.Fatalf("mine=true filter = %+v, want AuthorOnly=true for manager-1", captured)
		}
	})

	t.Run("get/update/delete enforce author or role permission", func(t *testing.T) {
		handler := Handler{Store: fakeDraftStore{
			draftFn: func(context.Context, string) (ExpenseDraft, *string, error) {
				return authorDraft, nil, nil
			},
			updateFn: func(context.Context, DraftUpdate) (*string, error) { return nil, nil },
			deleteFn: func(context.Context, uuid.UUID, string) ([]string, error) { return nil, nil },
		}}
		runAs := func(subject string, roles []authorization.Role, method, path, body string) int {
			app := newTestApp()
			app.Use(func(c fiber.Ctx) error {
				var grants []identitytest.Grant
				if subject == "author-1" {
					grants = append(grants,
						identitytest.Grant{Permission: identity.PermFinanceEntriesReadOwn},
						identitytest.Grant{Permission: identity.PermFinanceEntriesWriteOwn},
					)
				}
				if len(roles) > 0 {
					grants = append(grants,
						identitytest.Grant{Permission: identity.PermFinanceEntriesRead},
						identitytest.Grant{Permission: identity.PermFinanceEntriesWrite},
					)
				}
				identitytest.Attach(c, identity.Principal{Subject: subject, OrgID: uuid.New(), Roles: roles}, identitytest.Stub{Grants: grants})
				return c.Next()
			})
			app.Get("/expenses/drafts/:id", handler.getDraft)
			app.Put("/expenses/drafts/:id", handler.updateDraft)
			app.Delete("/expenses/drafts/:id", handler.deleteDraft)
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			if body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			_ = res.Body.Close()
			return res.StatusCode
		}

		// Non-author without PermFinanceEntriesRead cannot get draft.
		if got := runAs("other-user", nil, http.MethodGet, "/expenses/drafts/"+draftID, ""); got != http.StatusForbidden {
			t.Fatalf("non-author GET status = %d, want 403", got)
		}
		// Author without PermFinanceEntriesRead can get own draft.
		if got := runAs("author-1", nil, http.MethodGet, "/expenses/drafts/"+draftID, ""); got != http.StatusOK {
			t.Fatalf("author GET status = %d, want 200", got)
		}
		// Non-author without PermFinanceEntriesWrite cannot update or delete.
		if got := runAs("other-user", nil, http.MethodPut, "/expenses/drafts/"+draftID, `{"title":"x"}`); got != http.StatusForbidden {
			t.Fatalf("non-author PUT status = %d, want 403", got)
		}
		if got := runAs("other-user", nil, http.MethodDelete, "/expenses/drafts/"+draftID, ""); got != http.StatusForbidden {
			t.Fatalf("non-author DELETE status = %d, want 403", got)
		}
		// Author can update and delete own draft.
		if got := runAs("author-1", nil, http.MethodPut, "/expenses/drafts/"+draftID, `{"title":"x"}`); got != http.StatusOK {
			t.Fatalf("author PUT status = %d, want 200", got)
		}
		if got := runAs("author-1", nil, http.MethodDelete, "/expenses/drafts/"+draftID, ""); got != http.StatusNoContent {
			t.Fatalf("author DELETE status = %d, want 204", got)
		}
		// Manager (Admin -> PermFinanceEntriesWrite) can get, update, delete another user's draft.
		if got := runAs("manager-1", []authorization.Role{identity.RoleAdmin}, http.MethodGet, "/expenses/drafts/"+draftID, ""); got != http.StatusOK {
			t.Fatalf("manager GET status = %d, want 200", got)
		}
		if got := runAs("manager-1", []authorization.Role{identity.RoleAdmin}, http.MethodPut, "/expenses/drafts/"+draftID, `{"title":"x"}`); got != http.StatusOK {
			t.Fatalf("manager PUT status = %d, want 200", got)
		}
		if got := runAs("manager-1", []authorization.Role{identity.RoleAdmin}, http.MethodDelete, "/expenses/drafts/"+draftID, ""); got != http.StatusNoContent {
			t.Fatalf("manager DELETE status = %d, want 204", got)
		}
	})
}

func TestPostDraftValidationParity(t *testing.T) {
	draftID := uuid.NewString()
	catID := "c1111111-1111-1111-1111-111111111111"
	amount := "100"
	paid := "50"
	paidTooMuch := "150"
	accountID := uuid.NewString()

	cases := []struct {
		name     string
		draft    ExpenseDraft
		wantCode string
	}{
		{
			name:     "missing category",
			draft:    ExpenseDraft{ID: draftID, RecordStatus: "draft", EnteredAmount: &amount},
			wantCode: "expense_category_id_required",
		},
		{
			name:     "missing amount",
			draft:    ExpenseDraft{ID: draftID, RecordStatus: "draft", CategoryID: &catID},
			wantCode: "invalid_amount",
		},
		{
			name:     "paid without account",
			draft:    ExpenseDraft{ID: draftID, RecordStatus: "draft", CategoryID: &catID, EnteredAmount: &amount, PaidAmount: &paid},
			wantCode: "payment_account_required",
		},
		{
			name:     "paid exceeds total",
			draft:    ExpenseDraft{ID: draftID, RecordStatus: "draft", CategoryID: &catID, EnteredAmount: &amount, PaidAmount: &paidTooMuch, AccountID: &accountID},
			wantCode: "payment_exceeds_expense_total",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler := Handler{Store: fakeDraftStore{
				draftFn:   func(context.Context, string) (ExpenseDraft, *string, error) { return tc.draft, nil, nil },
				catActive: true,
				account:   Account{ID: accountID, IsActive: true},
			}}
			app := newTestApp()
			app.Post("/expenses/drafts/:id/post", withTestPrincipal(handler.postDraft))
			res, err := app.Test(httptest.NewRequest(http.MethodPost, "/expenses/drafts/"+draftID+"/post", nil), fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			code := revisionErrorCode(t, res)
			if res.StatusCode != http.StatusBadRequest || code != tc.wantCode {
				t.Fatalf("status=%d code=%q, want 400 %q", res.StatusCode, code, tc.wantCode)
			}
		})
	}
}

func TestPostDraftIdempotencyHashConflict(t *testing.T) {
	draftID := uuid.NewString()
	const idemKey = "draft-post-key-1"
	originalPatch := parsedDraftPatch{
		hasTitle: true,
		title:    ptrString("Coffee Beans"),
	}
	storedHash := draftPostRequestHash(draftID, idemKey, originalPatch)

	handler := Handler{Store: fakeDraftStore{
		draftFn: func(context.Context, string) (ExpenseDraft, *string, error) {
			return ExpenseDraft{}, nil, ErrExpenseNotFound
		},
		expenseByKeyFn: func(_ context.Context, key string) (string, string, bool, error) {
			if key == idemKey {
				return draftID, storedHash, true, nil
			}
			return "", "", false, nil
		},
		expenseFn: func(_ context.Context, id string) (Expense, *string, error) {
			return Expense{ID: id, Title: ptrString("Coffee Beans")}, nil, nil
		},
	}}
	app := newTestApp()
	app.Post("/expenses/drafts/:id/post", withTestPrincipal(handler.postDraft))

	// Matching replay returns 200.
	reqSame := httptest.NewRequest(http.MethodPost, "/expenses/drafts/"+draftID+"/post", strings.NewReader(`{"title":"Coffee Beans","idempotency_key":"`+idemKey+`"}`))
	reqSame.Header.Set("Content-Type", "application/json")
	resSame, err := app.Test(reqSame, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = resSame.Body.Close()
	if resSame.StatusCode != http.StatusOK {
		t.Fatalf("matching replay status = %d, want 200", resSame.StatusCode)
	}

	// Conflicting override with same key returns 409 idempotency_key_conflict.
	reqDiff := httptest.NewRequest(http.MethodPost, "/expenses/drafts/"+draftID+"/post", strings.NewReader(`{"title":"Different Item","idempotency_key":"`+idemKey+`"}`))
	reqDiff.Header.Set("Content-Type", "application/json")
	resDiff, err := app.Test(reqDiff, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	code := revisionErrorCode(t, resDiff)
	if resDiff.StatusCode != http.StatusConflict || code != string(apierr.PaymentIdempotencyKeyConflict) {
		t.Fatalf("conflicting replay = (%d, %q), want (409, %q)", resDiff.StatusCode, code, apierr.PaymentIdempotencyKeyConflict)
	}
}
