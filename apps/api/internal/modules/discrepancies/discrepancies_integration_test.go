package discrepancies_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type discrepancyHarness struct {
	db             *sql.DB
	store          *discrepancies.PostgresStore
	structureStore *structure.PostgresStore
	app            *fiber.App
	access         *identity.PostgresAccessStore
	key            *rsa.PrivateKey
}

func newDiscrepancyHarness(t *testing.T) *discrepancyHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("sync system roles: %v", err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"disc-test-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	access := identity.NewPostgresAccessStore(db)
	authorizer, err := identity.NewAuthorizerWithScopes(identity.NewPostgresAuthorizationStore(db), nil)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	auth := identity.Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  identity.Repository{Store: access, Roles: identity.NewClient(access)},
		Authorizer:  authorizer,
		Evaluator:   evaluator,
	}
	store := discrepancies.NewPostgresStore(db)
	structureStore := structure.NewPostgresStore(db)
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	api := app.Group("/api/v1")
	discrepancies.Handler{Store: store, Auth: auth}.RegisterRoutes(api)
	return &discrepancyHarness{
		db:             db,
		store:          store,
		structureStore: structureStore,
		app:            app,
		access:         access,
		key:            key,
	}
}

func (h *discrepancyHarness) grantRole(t *testing.T, orgID uuid.UUID, subject, roleKey string, scope *identity.AssignmentScope, perms ...authorization.Permission) {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), orgID)
	if err := h.access.TouchSubject(ctx, subject); err != nil {
		t.Fatal(err)
	}
	if err := h.access.CreateRoleDefinition(ctx, identity.RoleDefinition{
		Key:         roleKey,
		Name:        roleKey,
		Permissions: perms,
	}, "test-setup"); err != nil {
		t.Fatal(err)
	}
	var scopeType, scopeID string
	if scope != nil {
		scopeType = scope.Type
		scopeID = scope.ID
	}
	if _, err := h.access.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject:      subject,
		Role:         roleKey,
		ScopeType:    scopeType,
		ScopeID:      scopeID,
		ActorSubject: "test-setup",
	}); err != nil {
		t.Fatal(err)
	}
}

func (h *discrepancyHarness) token(t *testing.T, orgID uuid.UUID, subject string) string {
	t.Helper()
	tok, err := orbittoken.SignAccessTokenWithOrg(h.key, "disc-test-key", subject, orgID.String(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func (h *discrepancyHarness) do(t *testing.T, method, path, tok string, body any) *http.Response {
	t.Helper()
	var buf io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		buf = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, buf)
	if body != nil {
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}
	if tok != "" {
		req.Header.Set(fiber.HeaderAuthorization, "Bearer "+tok)
	}
	resp, err := h.app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func decodeJSON[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	var out T
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestDiscrepancyStatusFlow(t *testing.T) {
	h := newDiscrepancyHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	h.grantRole(t, testutil.OrgID, "org-mgr", "disc_mgr", nil,
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	tok := h.token(t, testutil.OrgID, "org-mgr")

	defaultSite, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}

	openOne := func() discrepancies.Discrepancy {
		t.Helper()
		d, err := h.store.Open(ctx, discrepancies.OpenInput{
			SiteID:     &defaultSite.ID,
			Kind:       discrepancies.KindQuantityShort,
			SourceRefs: []refs.Ref{{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 0}},
			Expected:   "50",
			Actual:     "48",
			Unit:       "kg",
		})
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		if d.Status != discrepancies.StatusOpen || d.AssignedRole != "supervisor" {
			t.Fatalf("opened discrepancy = %+v, want open + supervisor", d)
		}
		return d
	}

	type step struct {
		method   string
		action   string
		body     map[string]any
		wantCode int
		wantErr  apierr.Code
		wantStat discrepancies.Status
	}

	tests := []struct {
		name  string
		steps []step
	}{
		{
			name: "open -> resolve requires resolution_kind, then final (409 on resolve/dismiss)",
			steps: []step{
				{
					method:   http.MethodPost,
					action:   "resolve",
					body:     map[string]any{"resolution_kind": ""},
					wantCode: http.StatusBadRequest,
					wantErr:  apierr.DiscrepancyResolutionKindRequired,
				},
				{
					method:   http.MethodPost,
					action:   "resolve",
					body:     map[string]any{"resolution_kind": "written_off", "resolution_note": "shrinkage"},
					wantCode: http.StatusOK,
					wantStat: discrepancies.StatusResolved,
				},
				{
					method:   http.MethodPost,
					action:   "resolve",
					body:     map[string]any{"resolution_kind": "explained"},
					wantCode: http.StatusConflict,
					wantErr:  apierr.DiscrepancyAlreadyClosed,
				},
				{
					method:   http.MethodPost,
					action:   "dismiss",
					body:     map[string]any{"reason": "too late"},
					wantCode: http.StatusConflict,
					wantErr:  apierr.DiscrepancyAlreadyClosed,
				},
			},
		},
		{
			name: "open -> dismiss requires reason, then final (409 on dismiss/resolve)",
			steps: []step{
				{
					method:   http.MethodPost,
					action:   "dismiss",
					body:     map[string]any{"reason": "   "},
					wantCode: http.StatusBadRequest,
					wantErr:  apierr.ReasonRequired,
				},
				{
					method:   http.MethodPost,
					action:   "dismiss",
					body:     map[string]any{"reason": "duplicate entry"},
					wantCode: http.StatusOK,
					wantStat: discrepancies.StatusDismissed,
				},
				{
					method:   http.MethodPost,
					action:   "dismiss",
					body:     map[string]any{"reason": "again"},
					wantCode: http.StatusConflict,
					wantErr:  apierr.DiscrepancyAlreadyClosed,
				},
				{
					method:   http.MethodPost,
					action:   "resolve",
					body:     map[string]any{"resolution_kind": "explained"},
					wantCode: http.StatusConflict,
					wantErr:  apierr.DiscrepancyAlreadyClosed,
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := openOne()
			for i, st := range tc.steps {
				resp := h.do(t, st.method, fmt.Sprintf("/api/v1/discrepancies/%s/%s", d.ID, st.action), tok, st.body)
				if resp.StatusCode != st.wantCode {
					raw, _ := io.ReadAll(resp.Body)
					_ = resp.Body.Close()
					t.Fatalf("step %d (%s): status = %d, want %d; body = %s", i, st.action, resp.StatusCode, st.wantCode, raw)
				}
				if st.wantErr != "" {
					errResp := decodeJSON[middleware.ErrorResponse](t, resp)
					if errResp.Error != string(st.wantErr) {
						t.Fatalf("step %d error code = %q, want %q", i, errResp.Error, st.wantErr)
					}
					continue
				}
				got := decodeJSON[discrepancies.Discrepancy](t, resp)
				if got.Status != st.wantStat || got.ResolvedAt == nil || got.ResolvedBySubject == nil || *got.ResolvedBySubject != "org-mgr" {
					t.Fatalf("step %d got = %+v, want status %q resolved by org-mgr", i, got, st.wantStat)
				}
			}
		})
	}
}

func TestCloseBySourceIsOpenOnlyAndIdempotent(t *testing.T) {
	h := newDiscrepancyHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	defaultSite, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}

	sourceA := refs.Ref{Module: "finance", Type: "document", ID: uuid.New(), Version: 1}
	sourceB := refs.Ref{Module: "finance", Type: "document", ID: uuid.New(), Version: 1}
	closingRef := refs.Ref{Module: "finance", Type: "document", ID: uuid.New(), Version: 1}

	openA1, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &defaultSite.ID,
		Kind:       discrepancies.KindPriceVariance,
		SourceRefs: []refs.Ref{sourceA},
		Expected:   "1000",
		Actual:     "1200",
		Unit:       "IRR",
	})
	if err != nil {
		t.Fatal(err)
	}
	dismissedA2, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &defaultSite.ID,
		Kind:       discrepancies.KindQuantityShort,
		SourceRefs: []refs.Ref{sourceA},
		Expected:   "20",
		Actual:     "18",
		Unit:       "kg",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.Dismiss(ctx, dismissedA2.ID, discrepancies.DismissInput{
		Reason:       "already dismissed",
		ActorSubject: "mgr-1",
	}); err != nil {
		t.Fatal(err)
	}
	openB, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &defaultSite.ID,
		Kind:       discrepancies.KindSettlementMismatch,
		SourceRefs: []refs.Ref{sourceB},
		Expected:   "500",
		Actual:     "450",
		Unit:       "IRR",
	})
	if err != nil {
		t.Fatal(err)
	}

	closed, err := h.store.CloseBySource(ctx, sourceA, closingRef, "system-void", "source document voided")
	if err != nil {
		t.Fatalf("first CloseBySource() error = %v", err)
	}
	if closed != 1 {
		t.Fatalf("first CloseBySource() closed = %d, want 1", closed)
	}

	// Second call must be idempotent: closes 0, does not duplicate resulting refs.
	closedAgain, err := h.store.CloseBySource(ctx, sourceA, closingRef, "system-void", "source document voided")
	if err != nil {
		t.Fatalf("second CloseBySource() error = %v", err)
	}
	if closedAgain != 0 {
		t.Fatalf("second CloseBySource() closed = %d, want 0", closedAgain)
	}

	gotA1, err := h.store.Get(ctx, openA1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotA1.Status != discrepancies.StatusResolved || len(gotA1.ResultingRefs) != 1 || gotA1.ResultingRefs[0] != closingRef {
		t.Fatalf("openA1 after CloseBySource = %+v, want resolved with single closingRef", gotA1)
	}
	if gotA1.ResolvedBySubject == nil || *gotA1.ResolvedBySubject != "system-void" {
		t.Fatalf("openA1 resolved_by_subject = %v, want system-void", gotA1.ResolvedBySubject)
	}

	gotA2, err := h.store.Get(ctx, dismissedA2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotA2.Status != discrepancies.StatusDismissed || len(gotA2.ResultingRefs) != 0 {
		t.Fatalf("dismissedA2 was modified by CloseBySource: %+v", gotA2)
	}

	gotB, err := h.store.Get(ctx, openB.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotB.Status != discrepancies.StatusOpen {
		t.Fatalf("openB status = %q, want open", gotB.Status)
	}
}

func TestDiscrepancySiteScopeContract(t *testing.T) {
	h := newDiscrepancyHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	siteA, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	siteB, err := h.structureStore.CreateSite(ctx, structure.CreateSiteInput{
		Name: "Salman Branch",
		Type: structure.SiteBranch,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Site-scoped member only has read + resolve on siteA.
	h.grantRole(t, testutil.OrgID, "site-a-user", "site_a_lead",
		&identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()},
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	h.grantRole(t, testutil.OrgID, "org-user", "org_lead", nil,
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	siteATok := h.token(t, testutil.OrgID, "site-a-user")
	orgTok := h.token(t, testutil.OrgID, "org-user")

	duePast := time.Now().UTC().Add(-48 * time.Hour)
	discA, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindCashOverShort,
		SourceRefs: []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:   "100000",
		Actual:     "95000",
		Unit:       "IRR",
		DueOn:      &duePast,
	})
	if err != nil {
		t.Fatal(err)
	}
	discB, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &siteB.ID,
		Kind:       discrepancies.KindQuantityShort,
		SourceRefs: []refs.Ref{{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 0}},
		Expected:   "50",
		Actual:     "45",
		Unit:       "kg",
	})
	if err != nil {
		t.Fatal(err)
	}
	discOrg, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     nil, // org-level bank account reconciliation
		Kind:       discrepancies.KindReconciliationDifference,
		SourceRefs: []refs.Ref{{Module: "finance", Type: "money_account", ID: uuid.New(), Version: 1}},
		Expected:   "500000",
		Actual:     "490000",
		Unit:       "IRR",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. List as site-A-only member sees only discA.
	listResp := h.do(t, http.MethodGet, "/api/v1/discrepancies", siteATok, nil)
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("siteA list status = %d", listResp.StatusCode)
	}
	pageA := decodeJSON[pagination.Result[discrepancies.Discrepancy]](t, listResp)
	if pageA.Total != 1 || len(pageA.Items) != 1 || pageA.Items[0].ID != discA.ID {
		t.Fatalf("siteA list = %+v, want only discA", pageA)
	}

	// Filtering explicitly by siteB is refused with 403 at middleware gate.
	listBResp := h.do(t, http.MethodGet, "/api/v1/discrepancies?site_id="+siteB.ID.String(), siteATok, nil)
	_ = listBResp.Body.Close()
	if listBResp.StatusCode != http.StatusForbidden {
		t.Fatalf("siteA list filtered to siteB status = %d, want 403", listBResp.StatusCode)
	}

	// 2. Summary as site-A-only member counts only siteA.
	sumResp := h.do(t, http.MethodGet, "/api/v1/discrepancies/summary", siteATok, nil)
	if sumResp.StatusCode != http.StatusOK {
		t.Fatalf("siteA summary status = %d", sumResp.StatusCode)
	}
	sumA := decodeJSON[discrepancies.Summary](t, sumResp)
	if sumA.TotalOpen != 1 || len(sumA.BySite) != 1 || sumA.BySite[0].SiteID == nil || *sumA.BySite[0].SiteID != siteA.ID {
		t.Fatalf("siteA summary = %+v, want total_open=1 for siteA only", sumA)
	}
	sumBResp := h.do(t, http.MethodGet, "/api/v1/discrepancies/summary?site_id="+siteB.ID.String(), siteATok, nil)
	_ = sumBResp.Body.Close()
	if sumBResp.StatusCode != http.StatusForbidden {
		t.Fatalf("siteA summary filtered to siteB status = %d, want 403", sumBResp.StatusCode)
	}

	// Org-wide user sees all 3 in list and summary.
	orgListResp := h.do(t, http.MethodGet, "/api/v1/discrepancies", orgTok, nil)
	if orgListResp.StatusCode != http.StatusOK {
		t.Fatalf("org list status = %d", orgListResp.StatusCode)
	}
	orgPage := decodeJSON[pagination.Result[discrepancies.Discrepancy]](t, orgListResp)
	if orgPage.Total != 3 {
		t.Fatalf("org list total = %d, want 3", orgPage.Total)
	}

	// 3. Get / Resolve / Dismiss on siteB and org-level discrepancy return 403 for site-A-only member.
	for _, targetID := range []uuid.UUID{discB.ID, discOrg.ID} {
		getResp := h.do(t, http.MethodGet, "/api/v1/discrepancies/"+targetID.String(), siteATok, nil)
		_ = getResp.Body.Close()
		if getResp.StatusCode != http.StatusForbidden && getResp.StatusCode != http.StatusNotFound {
			t.Fatalf("siteA get(%s) status = %d, want 403 or 404", targetID, getResp.StatusCode)
		}

		resResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", targetID), siteATok, map[string]any{
			"resolution_kind": "explained",
		})
		_ = resResp.Body.Close()
		if resResp.StatusCode != http.StatusForbidden && resResp.StatusCode != http.StatusNotFound {
			t.Fatalf("siteA resolve(%s) status = %d, want 403 or 404", targetID, resResp.StatusCode)
		}

		disResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/dismiss", targetID), siteATok, map[string]any{
			"reason": "nope",
		})
		_ = disResp.Body.Close()
		if disResp.StatusCode != http.StatusForbidden && disResp.StatusCode != http.StatusNotFound {
			t.Fatalf("siteA dismiss(%s) status = %d, want 403 or 404", targetID, disResp.StatusCode)
		}
	}

	// 4. Get and Resolve on siteA succeed for site-A-only member.
	getAResp := h.do(t, http.MethodGet, "/api/v1/discrepancies/"+discA.ID.String(), siteATok, nil)
	if getAResp.StatusCode != http.StatusOK {
		t.Fatalf("siteA get(discA) status = %d, want 200", getAResp.StatusCode)
	}
	_ = getAResp.Body.Close()

	resAResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", discA.ID), siteATok, map[string]any{
		"resolution_kind": "explained",
		"resolution_note": "shift cashier accounted",
	})
	if resAResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resAResp.Body)
		_ = resAResp.Body.Close()
		t.Fatalf("siteA resolve(discA) status = %d, body = %s", resAResp.StatusCode, raw)
	}
	_ = resAResp.Body.Close()
}

func TestDiscrepancySystemRoleReadOnlyAccess(t *testing.T) {
	h := newDiscrepancyHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	siteA, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	siteB, err := h.structureStore.CreateSite(ctx, structure.CreateSiteInput{
		Name: "Salman Branch",
		Type: structure.SiteBranch,
	})
	if err != nil {
		t.Fatal(err)
	}

	assignSystem := func(subject string, role identity.ScopeType, roleKey string, scopeID string) string {
		if err := h.access.TouchSubject(ctx, subject); err != nil {
			t.Fatal(err)
		}
		var scopeType string
		if scopeID != "" {
			scopeType = string(role)
		}
		if _, err := h.access.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
			Subject:      subject,
			Role:         roleKey,
			ScopeType:    scopeType,
			ScopeID:      scopeID,
			ActorSubject: "test-setup",
		}); err != nil {
			t.Fatal(err)
		}
		return h.token(t, testutil.OrgID, subject)
	}

	acctTok := assignSystem("disc-accountant", identity.ScopeOrg, string(identity.RoleAccountant), "")
	supATok := assignSystem("disc-supervisor-a", identity.ScopeSite, string(identity.RoleSupervisor), siteA.ID.String())

	discA, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindQuantityShort,
		SourceRefs: []refs.Ref{{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 0}},
		Expected:   "10",
		Actual:     "8",
		Unit:       "kg",
	})
	if err != nil {
		t.Fatal(err)
	}
	discB, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &siteB.ID,
		Kind:       discrepancies.KindCashOverShort,
		SourceRefs: []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:   "1000",
		Actual:     "900",
		Unit:       "IRR",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Accountant reads org-wide discrepancies (200), cannot resolve/dismiss (403).
	if resp := h.do(t, http.MethodGet, "/api/v1/discrepancies", acctTok, nil); resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		t.Fatalf("accountant GET /discrepancies = %d, want 200", resp.StatusCode)
	} else {
		_ = resp.Body.Close()
	}
	if resp := h.do(t, http.MethodGet, "/api/v1/discrepancies/"+discB.ID.String(), acctTok, nil); resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		t.Fatalf("accountant GET /discrepancies/:id = %d, want 200", resp.StatusCode)
	} else {
		_ = resp.Body.Close()
	}
	if resp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", discA.ID), acctTok, map[string]any{"resolution_kind": "explained"}); resp.StatusCode != http.StatusForbidden {
		_ = resp.Body.Close()
		t.Fatalf("accountant resolve = %d, want 403", resp.StatusCode)
	} else {
		_ = resp.Body.Close()
	}

	// Supervisor reads siteA discrepancies (200), cannot read siteB (403) or resolve/dismiss (403).
	if resp := h.do(t, http.MethodGet, "/api/v1/discrepancies/"+discA.ID.String(), supATok, nil); resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		t.Fatalf("supervisor GET siteA discrepancy = %d, want 200", resp.StatusCode)
	} else {
		_ = resp.Body.Close()
	}
	if resp := h.do(t, http.MethodGet, "/api/v1/discrepancies/"+discB.ID.String(), supATok, nil); resp.StatusCode != http.StatusForbidden {
		_ = resp.Body.Close()
		t.Fatalf("supervisor GET siteB discrepancy = %d, want 403", resp.StatusCode)
	} else {
		_ = resp.Body.Close()
	}
	if resp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", discA.ID), supATok, map[string]any{"resolution_kind": "explained"}); resp.StatusCode != http.StatusForbidden {
		_ = resp.Body.Close()
		t.Fatalf("supervisor resolve = %d, want 403", resp.StatusCode)
	} else {
		_ = resp.Body.Close()
	}
}

func TestDiscrepancyTenancyIsolation(t *testing.T) {
	h := newDiscrepancyHarness(t)
	ctx := context.Background()
	orgA := testutil.OrgID
	orgB := uuid.New()
	if err := identity.SyncSystemRoles(ctx, h.db, orgB); err != nil {
		t.Fatal(err)
	}
	ctxA := tenancy.WithOrg(ctx, orgA)
	ctxB := tenancy.WithOrg(ctx, orgB)

	siteA, err := h.structureStore.DefaultSite(ctxA)
	if err != nil {
		t.Fatal(err)
	}
	discA, err := h.store.Open(ctxA, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindQuantityOver,
		SourceRefs: []refs.Ref{{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 0}},
		Expected:   "10",
		Actual:     "12",
		Unit:       "kg",
	})
	if err != nil {
		t.Fatalf("open discA: %v", err)
	}
	tolA, err := h.store.UpsertTolerance(ctxA, discrepancies.Tolerance{
		TargetType:     "item",
		TargetID:       uuid.New(),
		AbsoluteAmount: strPtr("0.2"),
		Unit:           strPtr("kg"),
	})
	if err != nil {
		t.Fatalf("upsert tolA: %v", err)
	}

	discB, err := h.store.Open(ctxB, discrepancies.OpenInput{
		Kind:       discrepancies.KindReconciliationDifference,
		SourceRefs: []refs.Ref{{Module: "finance", Type: "money_account", ID: uuid.New(), Version: 1}},
		Expected:   "1000",
		Actual:     "900",
		Unit:       "IRR",
	})
	if err != nil {
		t.Fatalf("open discB: %v", err)
	}

	// Pin connection to a non-owner role so FORCE ROW LEVEL SECURITY applies.
	role := "falak_disc_rls_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	for _, stmt := range []string{
		fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA discrepancies TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON discrepancies.discrepancies, discrepancies.discrepancy_refs, discrepancies.tolerances TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, INSERT ON discrepancies.discrepancy_history TO "%s"`, role),
	} {
		if _, err := h.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	t.Cleanup(func() {
		_, _ = h.db.ExecContext(context.Background(), fmt.Sprintf(`DROP OWNED BY "%s"`, role))
		_, _ = h.db.ExecContext(context.Background(), fmt.Sprintf(`DROP ROLE IF EXISTS "%s"`, role))
	})

	h.db.SetMaxOpenConns(1)
	conn, err := h.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`SET ROLE "%s"`, role)); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	t.Cleanup(func() {
		reset, err := h.db.Conn(context.Background())
		if err == nil {
			_, _ = reset.ExecContext(context.Background(), `RESET ROLE`)
			_ = reset.Close()
		}
	})

	// Store reads under orgB must not see orgA's discrepancy or tolerance.
	if _, err := h.store.Get(ctxB, discA.ID); !errors.Is(err, discrepancies.ErrNotFound) {
		t.Fatalf("org B Get(discA) = %v, want ErrNotFound", err)
	}
	if _, err := h.store.GetTolerance(ctxB, tolA.TargetType, tolA.TargetID); !errors.Is(err, discrepancies.ErrNotFound) {
		t.Fatalf("org B GetTolerance(tolA) = %v, want ErrNotFound", err)
	}
	itemsB, totalB, err := h.store.List(ctxB, discrepancies.ListFilter{Page: 1, PageSize: 50})
	if err != nil || totalB != 1 || len(itemsB) != 1 || itemsB[0].ID != discB.ID {
		t.Fatalf("org B List = (%+v, %d, %v), want only discB", itemsB, totalB, err)
	}

	// Direct SQL queries under orgB RLS on all 3 tables must see 0 orgA rows.
	tx, err := database.BeginTx(ctxB, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, q := range []struct {
		name  string
		query string
		arg   uuid.UUID
	}{
		{"discrepancies", `SELECT COUNT(*) FROM discrepancies.discrepancies WHERE id = $1`, discA.ID},
		{"discrepancy_refs", `SELECT COUNT(*) FROM discrepancies.discrepancy_refs WHERE discrepancy_id = $1`, discA.ID},
		{"discrepancy_history", `SELECT COUNT(*) FROM discrepancies.discrepancy_history WHERE discrepancy_id = $1`, discA.ID},
		{"tolerances", `SELECT COUNT(*) FROM discrepancies.tolerances WHERE id = $1`, tolA.ID},
	} {
		var count int
		if err := tx.QueryRowContext(ctxB, q.query, q.arg).Scan(&count); err != nil {
			t.Fatalf("query %s under orgB RLS: %v", q.name, err)
		}
		if count != 0 {
			t.Fatalf("table %s leaked %d orgA rows to orgB under RLS", q.name, count)
		}
	}

	// Cross-tenant INSERT under orgB RLS must be rejected.
	if _, err := tx.ExecContext(ctxB, `
		INSERT INTO discrepancies.discrepancies (org_id, kind, expected, actual, difference, unit, assigned_role)
		VALUES ($1, 'cash_over_short', 10, 8, -2, 'IRR', 'site_manager')`, orgA); err == nil {
		t.Fatal("cross-tenant INSERT into discrepancies.discrepancies succeeded under RLS")
	}
	_ = tx.Rollback()

	// Handler tenancy check: orgA token cannot read/resolve/dismiss orgB's discrepancy.
	// Reset role first so identity store queries work cleanly, or grant orgA role.
	resetConn, err := h.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resetConn.ExecContext(ctx, `RESET ROLE`); err != nil {
		t.Fatal(err)
	}
	_ = resetConn.Close()

	h.grantRole(t, orgA, "org-a-reader", "org_a_disc", nil,
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	tokA := h.token(t, orgA, "org-a-reader")

	getCross := h.do(t, http.MethodGet, "/api/v1/discrepancies/"+discB.ID.String(), tokA, nil)
	_ = getCross.Body.Close()
	if getCross.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant HTTP GET status = %d, want 404", getCross.StatusCode)
	}
	resolveCross := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", discB.ID), tokA, map[string]any{
		"resolution_kind": "explained",
	})
	_ = resolveCross.Body.Close()
	if resolveCross.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant HTTP resolve status = %d, want 404", resolveCross.StatusCode)
	}
}

func TestDiscrepancyInboxFilters(t *testing.T) {
	h := newDiscrepancyHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	h.grantRole(t, testutil.OrgID, "inbox-mgr", "inbox_mgr", nil,
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	tok := h.token(t, testutil.OrgID, "inbox-mgr")
	site, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}

	duePast := time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC)
	dueFuture := time.Date(2030, 6, 15, 0, 0, 0, 0, time.UTC)
	assignee := "cashier-1"

	d1, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:          &site.ID,
		Kind:            discrepancies.KindCashOverShort,
		SourceRefs:      []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:        "1000",
		Actual:          "900",
		Unit:            "IRR",
		AssigneeSubject: &assignee,
		DueOn:           &duePast,
	})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &site.ID,
		Kind:       discrepancies.KindPriceVariance,
		SourceRefs: []refs.Ref{{Module: "finance", Type: "document", ID: uuid.New(), Version: 1}},
		Expected:   "500",
		Actual:     "550",
		Unit:       "IRR",
		DueOn:      &dueFuture,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.Resolve(ctx, d2.ID, discrepancies.ResolveInput{
		ResolutionKind: "explained",
		ResolutionNote: strPtr("accepted price difference"),
		ActorSubject:   "inbox-mgr",
	}); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		query string
		want  []uuid.UUID
	}{
		{"?status=open", []uuid.UUID{d1.ID}},
		{"?status=resolved", []uuid.UUID{d2.ID}},
		{"?kind=cash_over_short", []uuid.UUID{d1.ID}},
		{"?status=all&module=finance", []uuid.UUID{d2.ID}},
		{"?assignee=cashier-1", []uuid.UUID{d1.ID}},
		{"?due=2025-01-10", []uuid.UUID{d1.ID}},
		{"?due_before=2025-01-10", []uuid.UUID{d1.ID}},
		{"?overdue=true", []uuid.UUID{d1.ID}},
		{"?status=all&page=1&page_size=1", []uuid.UUID{d1.ID}},
	} {
		resp := h.do(t, http.MethodGet, "/api/v1/discrepancies"+tc.query, tok, nil)
		if resp.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			t.Fatalf("GET %s status = %d, body = %s", tc.query, resp.StatusCode, raw)
		}
		page := decodeJSON[pagination.Result[discrepancies.Discrepancy]](t, resp)
		if len(page.Items) != len(tc.want) {
			t.Fatalf("GET %s len = %d, want %d", tc.query, len(page.Items), len(tc.want))
		}
		for i, id := range tc.want {
			if page.Items[i].ID != id {
				t.Fatalf("GET %s item[%d] = %s, want %s", tc.query, i, page.Items[i].ID, id)
			}
		}
	}
}

func TestStatusesByIDsCrossOrgAndStates(t *testing.T) {
	h := newDiscrepancyHarness(t)
	ctxA := tenancy.WithOrg(context.Background(), testutil.OrgID)
	ctxB := tenancy.WithOrg(context.Background(), uuid.New())
	siteA, err := h.structureStore.DefaultSite(ctxA)
	if err != nil {
		t.Fatal(err)
	}

	openDisc, err := h.store.Open(ctxA, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindReconciliationDifference,
		SourceRefs: []refs.Ref{{Module: "finance", Type: "reconciliation", ID: uuid.New(), Version: 1}},
		Expected:   "1000",
		Actual:     "900",
		Difference: "-100",
		Unit:       "IRR",
	})
	if err != nil {
		t.Fatal(err)
	}

	autoSource := refs.Ref{Module: "finance", Type: "reconciliation", ID: uuid.New(), Version: 1}
	autoDisc, err := h.store.Open(ctxA, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindReconciliationDifference,
		SourceRefs: []refs.Ref{autoSource},
		Expected:   "1000",
		Actual:     "950",
		Difference: "-50",
		Unit:       "IRR",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CloseBySource(ctxA, autoSource, refs.Ref{Module: "finance", Type: "entry", ID: uuid.New(), Version: 1}, "system", "auto"); err != nil {
		t.Fatal(err)
	}

	statusesA, err := h.store.StatusesByIDs(ctxA, []uuid.UUID{openDisc.ID, autoDisc.ID})
	if err != nil {
		t.Fatalf("StatusesByIDs(orgA): %v", err)
	}
	if statusesA[openDisc.ID].Status != discrepancies.StatusOpen || statusesA[openDisc.ID].ResolutionKind != nil {
		t.Fatalf("open status = %+v, want open/nil", statusesA[openDisc.ID])
	}
	if statusesA[autoDisc.ID].Status != discrepancies.StatusResolved || statusesA[autoDisc.ID].ResolutionKind == nil || *statusesA[autoDisc.ID].ResolutionKind != "auto_closed" {
		t.Fatalf("auto-closed status = %+v, want resolved/auto_closed", statusesA[autoDisc.ID])
	}

	// Cross-org isolation: orgB must see nothing for orgA IDs.
	statusesB, err := h.store.StatusesByIDs(ctxB, []uuid.UUID{openDisc.ID, autoDisc.ID})
	if err != nil {
		t.Fatalf("StatusesByIDs(orgB): %v", err)
	}
	if len(statusesB) != 0 {
		t.Fatalf("StatusesByIDs(orgB) leaked %+v, want empty", statusesB)
	}
}

func strPtr(s string) *string { return &s }
