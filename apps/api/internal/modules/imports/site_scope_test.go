package imports

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// Site-scope contract for the imports module: a caller holding imports.* on some
// sites sees and writes only those sites. Account-scoped batches are org-wide and
// stay hidden from a site-restricted caller.

type scopeVerifier struct{ orgID string }

func (v scopeVerifier) ParseAccessToken(string) (*orbittoken.AccessClaims, error) {
	return &orbittoken.AccessClaims{Subject: "reviewer-1", OrgID: v.orgID}, nil
}

type scopeRoles struct{}

func (scopeRoles) Roles(context.Context, string) ([]authorization.Role, error) {
	return []authorization.Role{identity.RoleAdmin}, nil
}

// siteChecker grants the permission on the listed sites only. It grants nothing
// organization-wide.
type siteChecker struct{ sites []string }

func (f siteChecker) allowed(id string) bool {
	for _, s := range f.sites {
		if s == id {
			return true
		}
	}
	return false
}

func (f siteChecker) Check(_ context.Context, _ authorization.Principal, _ authorization.Permission, r authorization.Resource) (authorization.Decision, error) {
	for _, scope := range r.Scopes {
		if f.allowed(scope.ID) {
			return authorization.Decision{Allowed: true, Reason: "granted"}, nil
		}
	}
	return authorization.Decision{Allowed: false, Reason: "no_grant"}, nil
}

func (f siteChecker) AllowedScopes(context.Context, authorization.Principal, authorization.Permission, string) (bool, []string, error) {
	ids := append([]string(nil), f.sites...)
	sort.Strings(ids)
	return false, ids, nil
}

// memStore is an in-memory Store. ListBatches honors the site filter the way the
// SQL does: a restricted list keeps only batches whose site is in the list.
type memStore struct {
	batches     map[uuid.UUID]Batch
	created     int
	reviewed    int
	lastFilter  ListFilter
	listCalls   int
	lastReviews []ReviewInput
}

func (m *memStore) CreateBatch(_ context.Context, in CreateInput) (CreateResult, error) {
	m.created++
	b := Batch{ID: uuid.New(), ScopeKind: in.ScopeKind, SiteID: in.SiteID, AccountID: in.AccountID, SourceKey: in.SourceKey,
		PeriodStart: in.PeriodStart, PeriodEnd: in.PeriodEnd, IdempotencyKey: in.IdempotencyKey, Status: BatchStaged, CreatedBy: in.CreatedBy, CreatedAt: time.Now()}
	m.batches[b.ID] = b
	return CreateResult{Batch: b, Created: len(in.Lines)}, nil
}

func (m *memStore) ListBatches(_ context.Context, filter ListFilter) ([]Batch, int, error) {
	m.listCalls++
	m.lastFilter = filter
	out := []Batch{}
	for _, b := range m.batches {
		if filter.Scope.Restrict {
			if b.SiteID == nil || !containsUUID(filter.Scope.SiteIDs, *b.SiteID) {
				continue
			}
		}
		out = append(out, b)
	}
	return out, len(out), nil
}

func (m *memStore) BatchHeader(_ context.Context, id uuid.UUID) (Batch, error) {
	b, ok := m.batches[id]
	if !ok {
		return Batch{}, ErrNotFound
	}
	return b, nil
}

func (m *memStore) GetBatch(ctx context.Context, id uuid.UUID) (Batch, error) {
	return m.BatchHeader(ctx, id)
}

func (m *memStore) ReviewLine(_ context.Context, _, _ uuid.UUID, in ReviewInput) (Line, error) {
	m.reviewed++
	m.lastReviews = append(m.lastReviews, in)
	return Line{ReviewState: ReviewSkipped}, nil
}

func containsUUID(ids []uuid.UUID, id uuid.UUID) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

func newScopeApp(t *testing.T, store Store, sites ...string) *fiber.App {
	t.Helper()
	orgID := uuid.New()
	auth := identity.Authenticator{
		Verifier:    scopeVerifier{orgID: orgID.String()},
		Repository:  identity.Repository{Roles: scopeRoles{}},
		Authorizer:  siteChecker{sites: sites},
		FallbackOrg: orgID,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{Store: store, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
	return app
}

func doScoped(t *testing.T, app *fiber.App, method, path, body string) int {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	_ = res.Body.Close()
	return res.StatusCode
}

func TestImportsSiteScopeContract(t *testing.T) {
	siteA := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	siteB := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	batchA := Batch{ID: uuid.New(), ScopeKind: ScopeSite, SiteID: &siteA, SourceKey: "csv", PeriodStart: "2026-12-01", PeriodEnd: "2026-12-31", Status: BatchStaged}
	batchB := Batch{ID: uuid.New(), ScopeKind: ScopeSite, SiteID: &siteB, SourceKey: "csv", PeriodStart: "2026-12-01", PeriodEnd: "2026-12-31", Status: BatchStaged}
	accountID := uuid.New()
	batchAcct := Batch{ID: uuid.New(), ScopeKind: ScopeAccount, AccountID: &accountID, SourceKey: "csv", PeriodStart: "2026-12-01", PeriodEnd: "2026-12-31", Status: BatchStaged}

	newStore := func() *memStore {
		m := &memStore{batches: map[uuid.UUID]Batch{}}
		for _, b := range []Batch{batchA, batchB, batchAcct} {
			m.batches[b.ID] = b
		}
		return m
	}

	t.Run("list is restricted to the caller's sites and hides account batches", func(t *testing.T) {
		store := newStore()
		app := newScopeApp(t, store, siteA.String())
		if code := doScoped(t, app, http.MethodGet, "/api/v1/imports/batches", ""); code != http.StatusOK {
			t.Fatalf("status = %d, want 200", code)
		}
		if !store.lastFilter.Scope.Restrict || len(store.lastFilter.Scope.SiteIDs) != 1 || store.lastFilter.Scope.SiteIDs[0] != siteA {
			t.Fatalf("filter = %+v, want restricted to site A", store.lastFilter.Scope)
		}
	})

	t.Run("get refuses a batch on another site", func(t *testing.T) {
		store := newStore()
		app := newScopeApp(t, store, siteA.String())
		if code := doScoped(t, app, http.MethodGet, "/api/v1/imports/batches/"+batchB.ID.String(), ""); code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", code)
		}
	})

	t.Run("get allows a batch on a permitted site", func(t *testing.T) {
		store := newStore()
		app := newScopeApp(t, store, siteA.String())
		if code := doScoped(t, app, http.MethodGet, "/api/v1/imports/batches/"+batchA.ID.String(), ""); code != http.StatusOK {
			t.Fatalf("status = %d, want 200", code)
		}
	})

	t.Run("create on another site is refused and writes nothing", func(t *testing.T) {
		store := newStore()
		app := newScopeApp(t, store, siteA.String())
		body, _ := json.Marshal(map[string]any{
			"idempotency_key": "k-1", "scope_kind": "site", "site_id": siteB.String(), "source_key": "csv",
			"period_start": "2026-12-01", "period_end": "2026-12-31",
			"lines": []map[string]any{{"external_id": "x-1", "raw_values": map[string]any{"a": 1}}},
		})
		if code := doScoped(t, app, http.MethodPost, "/api/v1/imports/batches", string(body)); code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", code)
		}
		if store.created != 0 {
			t.Fatalf("store created %d batches, want 0", store.created)
		}
	})

	t.Run("review on another site is refused and writes nothing", func(t *testing.T) {
		store := newStore()
		app := newScopeApp(t, store, siteA.String())
		path := "/api/v1/imports/batches/" + batchB.ID.String() + "/lines/" + uuid.New().String() + "/review"
		if code := doScoped(t, app, http.MethodPost, path, `{"action":"skip"}`); code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", code)
		}
		if store.reviewed != 0 {
			t.Fatalf("store reviewed %d lines, want 0", store.reviewed)
		}
	})
}
