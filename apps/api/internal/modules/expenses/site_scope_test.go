package expenses

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity/identitytest"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type fakeTokenVerifier struct {
	subject string
	orgID   string
}

func (v fakeTokenVerifier) ParseAccessToken(string) (*orbittoken.AccessClaims, error) {
	return &orbittoken.AccessClaims{Subject: v.subject, OrgID: v.orgID}, nil
}

type fakeRoleReader struct {
	roles []authorization.Role
}

func (r fakeRoleReader) Roles(context.Context, string) ([]authorization.Role, error) {
	return r.roles, nil
}

func testScopedAuthenticator(orgID uuid.UUID, checker authorization.Authorizer) identity.Authenticator {
	return identity.Authenticator{
		Verifier:    fakeTokenVerifier{subject: "u1", orgID: orgID.String()},
		Repository:  identity.Repository{Roles: fakeRoleReader{roles: []authorization.Role{identity.RoleAdmin}}},
		Authorizer:  checker,
		FallbackOrg: orgID,
	}
}

type fakeSiteScopeChecker struct {
	checkFn         func(ctx context.Context, principal authorization.Principal, perm authorization.Permission, resource authorization.Resource) (authorization.Decision, error)
	allowedScopesFn func(ctx context.Context, principal authorization.Principal, perm authorization.Permission, scopeType string) (bool, []string, error)
}

func (f fakeSiteScopeChecker) Check(ctx context.Context, principal authorization.Principal, perm authorization.Permission, resource authorization.Resource) (authorization.Decision, error) {
	if f.checkFn != nil {
		return f.checkFn(ctx, principal, perm, resource)
	}
	return authorization.Decision{Allowed: false}, nil
}

func (f fakeSiteScopeChecker) AllowedScopes(ctx context.Context, principal authorization.Principal, perm authorization.Permission, scopeType string) (bool, []string, error) {
	if f.allowedScopesFn != nil {
		return f.allowedScopesFn(ctx, principal, perm, scopeType)
	}
	return false, nil, nil
}

type fakeSiteReader struct {
	exists map[uuid.UUID]bool
	names  map[uuid.UUID]string
	err    error
}

func (r fakeSiteReader) StructureSiteExists(_ context.Context, id uuid.UUID) (bool, error) {
	if r.err != nil {
		return false, r.err
	}
	return r.exists[id], nil
}

func (r fakeSiteReader) SiteNames(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	if r.err != nil {
		return nil, r.err
	}
	out := make(map[uuid.UUID]string, len(ids))
	for _, id := range ids {
		if name, ok := r.names[id]; ok {
			out[id] = name
		}
	}
	return out, nil
}

type siteScopeUnitStore struct {
	Store
	expense Expense
	updated *ExpenseUpdate
}

// Entry reports no payroll entry, so the payroll guard lets the request through.
func (s *siteScopeUnitStore) Entry(context.Context, string) (Entry, error) { return Entry{}, nil }

func (s *siteScopeUnitStore) Category(_ context.Context, id uuid.UUID) (ExpenseCategory, error) {
	return ExpenseCategory{
		ID: id.String(), NameFA: "تست", NameEN: "Test",
		Nature: NatureOperating, Depth: 1, FieldToggles: DefaultCoreFieldToggles(), IsActive: true,
	}, nil
}

func (s *siteScopeUnitStore) CategoryActive(context.Context, uuid.UUID) (bool, error) {
	return true, nil
}

func (s *siteScopeUnitStore) CategoryNames(context.Context, uuid.UUID) (string, string, error) {
	return "تست", "Test", nil
}

func (s *siteScopeUnitStore) GetFieldConfig(context.Context) (OrgFieldConfig, error) {
	return OrgFieldConfig{}, nil
}

func (s *siteScopeUnitStore) Expense(context.Context, string) (Expense, *string, error) {
	return s.expense, nil, nil
}

func (s *siteScopeUnitStore) UpdateExpense(_ context.Context, update ExpenseUpdate) error {
	s.updated = &update
	if update.SetSiteID {
		s.expense.SiteID = uuidText(update.SiteID)
	}
	return nil
}

func (s *siteScopeUnitStore) InsertExpense(context.Context, ExpenseInsert) error {
	return nil
}

func TestApplyExpenseSiteScope(t *testing.T) {
	siteA := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	siteB := uuid.MustParse("22222222-2222-4222-8222-222222222222")

	t.Run("unrestricted preserves where and args", func(t *testing.T) {
		where, args := applyExpenseSiteScope(" WHERE r.title=$1", []any{"milk"}, SiteScopeFilter{Restrict: false})
		if where != " WHERE r.title=$1" || len(args) != 1 || args[0] != "milk" {
			t.Fatalf("got (%q, %v), want unchanged", where, args)
		}
	})

	t.Run("restricted empty site list binds non-nil empty uuid slice", func(t *testing.T) {
		where, args := applyExpenseSiteScope("", nil, SiteScopeFilter{Restrict: true})
		if where != " WHERE r.site_id = ANY($1::uuid[])" {
			t.Fatalf("where = %q, want WHERE predicate", where)
		}
		if len(args) != 1 {
			t.Fatalf("args len = %d, want 1", len(args))
		}
		ids, ok := args[0].([]uuid.UUID)
		if !ok || ids == nil || len(ids) != 0 {
			t.Fatalf("args[0] = %#v, want non-nil empty []uuid.UUID", args[0])
		}
	})

	t.Run("restricted with existing where appends AND predicate", func(t *testing.T) {
		where, args := applyExpenseSiteScope(" WHERE r.category_id=$1", []any{"cat"}, SiteScopeFilter{
			Restrict: true,
			SiteIDs:  []uuid.UUID{siteA, siteB},
		})
		if where != " WHERE r.category_id=$1 AND r.site_id = ANY($2::uuid[])" {
			t.Fatalf("where = %q", where)
		}
		if len(args) != 2 {
			t.Fatalf("args len = %d, want 2", len(args))
		}
		ids := args[1].([]uuid.UUID)
		if len(ids) != 2 || ids[0] != siteA || ids[1] != siteB {
			t.Fatalf("ids = %v, want [%s %s]", ids, siteA, siteB)
		}
	})
}

func TestSiteScopeFor(t *testing.T) {
	siteA := uuid.MustParse("11111111-1111-4111-8111-111111111111")

	t.Run("without authorization fails closed", func(t *testing.T) {
		app := newTestApp()
		app.Get("/test", func(c fiber.Ctx) error {
			scope, err := siteScopeFor(c.Context(), identity.PermFinanceEntriesRead)
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if !scope.Restrict || len(scope.SiteIDs) != 0 {
				t.Fatalf("scope = %+v, want Restrict=true SiteIDs=[]", scope)
			}
			return c.SendStatus(http.StatusOK)
		})
		res, err := app.Test(httptest.NewRequest(http.MethodGet, "/test", nil), fiber.TestConfig{Timeout: 0})
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("status=%v err=%v", res, err)
		}
		_ = res.Body.Close()
	})

	t.Run("org-wide checker returns unrestricted", func(t *testing.T) {
		checker := fakeSiteScopeChecker{
			checkFn: func(context.Context, authorization.Principal, authorization.Permission, authorization.Resource) (authorization.Decision, error) {
				return authorization.Decision{Allowed: true}, nil
			},
			allowedScopesFn: func(context.Context, authorization.Principal, authorization.Permission, string) (bool, []string, error) {
				return true, nil, nil
			},
		}
		auth := testScopedAuthenticator(uuid.New(), checker)
		app := newTestApp()
		app.Get("/test", auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceEntriesRead), func(c fiber.Ctx) error {
			scope, err := siteScopeFor(c.Context(), identity.PermFinanceEntriesRead)
			if err != nil || scope.Restrict {
				t.Fatalf("scope=%+v err=%v, want unrestricted", scope, err)
			}
			return c.SendStatus(http.StatusOK)
		})
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer tok")
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("status=%v err=%v", res, err)
		}
		_ = res.Body.Close()
	})

	t.Run("site-scoped checker deduplicates valid UUIDs", func(t *testing.T) {
		checker := fakeSiteScopeChecker{
			allowedScopesFn: func(_ context.Context, _ authorization.Principal, _ authorization.Permission, scopeType string) (bool, []string, error) {
				if scopeType != string(identity.ScopeSite) {
					t.Fatalf("scopeType = %q, want site", scopeType)
				}
				return false, []string{siteA.String(), "not-a-uuid", uuid.Nil.String(), siteA.String()}, nil
			},
		}
		auth := testScopedAuthenticator(uuid.New(), checker)
		app := newTestApp()
		app.Get("/test", auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceEntriesRead), func(c fiber.Ctx) error {
			scope, err := siteScopeFor(c.Context(), identity.PermFinanceEntriesRead)
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if !scope.Restrict || len(scope.SiteIDs) != 1 || scope.SiteIDs[0] != siteA {
				t.Fatalf("scope = %+v, want Restrict=true SiteIDs=[%s]", scope, siteA)
			}
			return c.SendStatus(http.StatusOK)
		})
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer tok")
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("status=%v err=%v", res, err)
		}
		_ = res.Body.Close()
	})

	t.Run("checker error maps to 500 internal_error", func(t *testing.T) {
		calls := 0
		checker := fakeSiteScopeChecker{
			checkFn: func(context.Context, authorization.Principal, authorization.Permission, authorization.Resource) (authorization.Decision, error) {
				return authorization.Decision{Allowed: true}, nil
			},
			allowedScopesFn: func(context.Context, authorization.Principal, authorization.Permission, string) (bool, []string, error) {
				calls++
				return false, nil, errors.New("boom")
			},
		}
		auth := testScopedAuthenticator(uuid.New(), checker)
		app := newTestApp()
		app.Get("/test", auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceEntriesRead), func(c fiber.Ctx) error {
			_, err := siteScopeFor(c.Context(), identity.PermFinanceEntriesRead)
			return err
		})
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer tok")
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusInternalServerError || calls == 0 {
			t.Fatalf("status = %d calls = %d, want 500 with AllowedScopes call", res.StatusCode, calls)
		}
	})
}

func TestHasSitePermissionAndSiteMoves(t *testing.T) {
	siteA := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	siteB := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	unknownSite := uuid.MustParse("33333333-3333-4333-8333-333333333333")
	expenseID := uuid.MustParse("44444444-4444-4444-8444-444444444444")
	catID := "c1111111-1111-1111-1111-111111111111"

	onlySiteAChecker := fakeSiteScopeChecker{
		checkFn: func(_ context.Context, _ authorization.Principal, perm authorization.Permission, res authorization.Resource) (authorization.Decision, error) {
			if perm != identity.PermFinanceEntriesWrite {
				return authorization.Decision{Allowed: false}, nil
			}
			if len(res.Scopes) == 1 && res.Scopes[0] == identity.SiteScope(siteA.String()) {
				return authorization.Decision{Allowed: true}, nil
			}
			return authorization.Decision{Allowed: false}, nil
		},
	}
	bothSitesChecker := fakeSiteScopeChecker{
		checkFn: func(_ context.Context, _ authorization.Principal, perm authorization.Permission, res authorization.Resource) (authorization.Decision, error) {
			if perm != identity.PermFinanceEntriesWrite || len(res.Scopes) != 1 {
				return authorization.Decision{Allowed: false}, nil
			}
			ok := res.Scopes[0] == identity.SiteScope(siteA.String()) || res.Scopes[0] == identity.SiteScope(siteB.String())
			return authorization.Decision{Allowed: ok}, nil
		},
	}

	t.Run("hasSitePermission distinguishes site vs org-wide grants", func(t *testing.T) {
		app := newTestApp()
		app.Get("/perm", func(c fiber.Ctx) error {
			identitytest.Attach(c, identity.Principal{Subject: "u1", OrgID: uuid.New()}, onlySiteAChecker)
			a := siteA.String()
			b := siteB.String()
			if !hasSitePermission(c.Context(), &a, identity.PermFinanceEntriesWrite) {
				t.Fatal("expected true for siteA")
			}
			if hasSitePermission(c.Context(), &b, identity.PermFinanceEntriesWrite) {
				t.Fatal("expected false for siteB")
			}
			if hasSitePermission(c.Context(), nil, identity.PermFinanceEntriesWrite) {
				t.Fatal("expected false for nil (org-wide)")
			}
			return c.SendStatus(http.StatusOK)
		})
		res, err := app.Test(httptest.NewRequest(http.MethodGet, "/perm", nil), fiber.TestConfig{Timeout: 0})
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("status=%v err=%v", res, err)
		}
		_ = res.Body.Close()
	})

	t.Run("moving site requires permission on both source and target", func(t *testing.T) {
		runUpdate := func(checker identity.Checker, fromSite *string, body string) (int, string) {
			store := &siteScopeUnitStore{
				expense: Expense{
					ID:            expenseID.String(),
					Version:       1,
					CategoryID:    catID,
					EnteredAmount: "100",
					PurchaseAt:    time.Now().UTC(),
					SiteID:        fromSite,
				},
			}
			handler := Handler{
				Store: store,
				Sites: fakeSiteReader{exists: map[uuid.UUID]bool{siteA: true, siteB: true}},
			}
			app := newTestApp()
			app.Put("/expenses/:id", func(c fiber.Ctx) error {
				identitytest.Attach(c, identity.Principal{Subject: "u1", OrgID: uuid.New()}, checker.(authorization.Authorizer))
				return handler.update(c)
			})
			req := httptest.NewRequest(http.MethodPut, "/expenses/"+expenseID.String(), strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = res.Body.Close() }()
			var env middleware.ErrorResponse
			_ = json.NewDecoder(res.Body).Decode(&env)
			return res.StatusCode, env.Error
		}

		a := siteA.String()
		b := siteB.String()

		// Site A caller moving A -> B: 403
		if code, _ := runUpdate(onlySiteAChecker, &a, `{"site_id":"`+b+`"}`); code != http.StatusForbidden {
			t.Fatalf("move A->B as A-only status = %d, want 403", code)
		}
		// Site A caller moving A -> null (whole org): 403
		if code, _ := runUpdate(onlySiteAChecker, &a, `{"site_id":null}`); code != http.StatusForbidden {
			t.Fatalf("move A->null as A-only status = %d, want 403", code)
		}
		// Site A caller editing title while keeping A: 200
		if code, _ := runUpdate(onlySiteAChecker, &a, `{"title":"updated"}`); code != http.StatusOK {
			t.Fatalf("edit A without move as A-only status = %d, want 200", code)
		}
		// Caller with both A and B moving A -> B: 200
		if code, _ := runUpdate(bothSitesChecker, &a, `{"site_id":"`+b+`"}`); code != http.StatusOK {
			t.Fatalf("move A->B with both sites status = %d, want 200", code)
		}
		// Caller with both A and B moving A -> null: 403 (still lacks org-wide)
		if code, _ := runUpdate(bothSitesChecker, &a, `{"site_id":null}`); code != http.StatusForbidden {
			t.Fatalf("move A->null without org grant status = %d, want 403", code)
		}
	})

	t.Run("validateSiteExists returns 404 site_not_found on unknown site", func(t *testing.T) {
		orgChecker := fakeSiteScopeChecker{
			checkFn: func(context.Context, authorization.Principal, authorization.Permission, authorization.Resource) (authorization.Decision, error) {
				return authorization.Decision{Allowed: true}, nil
			},
		}
		handler := Handler{
			Store: &siteScopeUnitStore{},
			Sites: fakeSiteReader{exists: map[uuid.UUID]bool{siteA: true}},
		}
		app := newTestApp()
		app.Post("/expenses", func(c fiber.Ctx) error {
			identitytest.Attach(c, identity.Principal{Subject: "u1", OrgID: uuid.New()}, orgChecker)
			return handler.create(c)
		})
		req := httptest.NewRequest(http.MethodPost, "/expenses", strings.NewReader("category_id="+catID+"&amount=100&site_id="+unknownSite.String()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", res.StatusCode)
		}
		var env middleware.ErrorResponse
		if err := json.NewDecoder(res.Body).Decode(&env); err != nil {
			t.Fatal(err)
		}
		if env.Error != string(apierr.SiteNotFound) {
			t.Fatalf("error = %q, want %q", env.Error, apierr.SiteNotFound)
		}
	})
}
