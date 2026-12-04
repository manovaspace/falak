package assets_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
)

// memBill is an in-memory assets.BillStore. It filters by the scope the handler
// passes, the same way the Postgres store does.
type memBill struct {
	drafts    map[uuid.UUID]assets.Draft
	reminders []assets.Reminder
	links     map[uuid.UUID][]assets.Link
}

func (m *memBill) ListDrafts(_ context.Context, scope assets.SiteScopeFilter) ([]assets.Draft, error) {
	out := []assets.Draft{}
	for _, d := range m.drafts {
		if d.Status == assets.DraftOpen && (!scope.Restrict || containsSite(scope.SiteIDs, d.SiteID)) {
			out = append(out, d)
		}
	}
	return out, nil
}

func (m *memBill) GetDraft(_ context.Context, id uuid.UUID) (assets.Draft, error) {
	d, ok := m.drafts[id]
	if !ok {
		return assets.Draft{}, assets.ErrNotFound
	}
	return d, nil
}

func (m *memBill) CompleteDraft(context.Context, uuid.UUID, assets.CompleteInput, string) (assets.Asset, error) {
	return assets.Asset{}, nil
}

func (m *memBill) DismissDraft(_ context.Context, id uuid.UUID, _ string) (assets.Draft, error) {
	d := m.drafts[id]
	d.Status = assets.DraftDismissed
	m.drafts[id] = d
	return d, nil
}

func (m *memBill) ListLinks(_ context.Context, assetID uuid.UUID) ([]assets.Link, error) {
	return m.links[assetID], nil
}

func (m *memBill) Reminders(_ context.Context, scope assets.SiteScopeFilter, _ time.Time, _ int) ([]assets.Reminder, error) {
	out := []assets.Reminder{}
	for _, r := range m.reminders {
		if !scope.Restrict || containsSite(scope.SiteIDs, r.SiteID) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *memBill) DisposeAsset(context.Context, uuid.UUID, assets.Mutation, assets.SaleInput) (assets.Asset, error) {
	return assets.Asset{}, nil
}

// routeFixture mounts the assets routes with the bill port on a fresh app. The
// caller holds the given grants.
func routeFixture(t *testing.T, f fixture, bill *memBill, g grants) fixture {
	t.Helper()
	org := uuid.New()
	auth := identity.Authenticator{
		Verifier:    tokenVerifier{subject: f.subject, org: org.String()},
		Repository:  identity.Repository{Roles: roleReader{}},
		Authorizer:  siteChecker{g: g},
		FallbackOrg: org,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	assets.Handler{Store: f.store, Auth: auth, Bill: bill}.RegisterRoutes(app.Group("/api/v1"))
	f.app = app
	return f
}

// TestBillRoutesSiteScopeContract: a caller with bill rights on site A cannot read
// or change drafts, links or disposals of site B, and the list and reminders show
// site A only.
func TestBillRoutesSiteScopeContract(t *testing.T) {
	f := newFixture(t, "scoped", func(a, _ uuid.UUID) grants {
		return grants{identity.PermAssetsRead: {a}, identity.PermAssetsWrite: {a}, identity.PermAssetsDispose: {a}}
	})
	draftA, draftB := uuid.New(), uuid.New()
	bill := &memBill{
		drafts: map[uuid.UUID]assets.Draft{
			draftA: {ID: draftA, SiteID: f.siteA, Status: assets.DraftOpen, Description: "A"},
			draftB: {ID: draftB, SiteID: f.siteB, Status: assets.DraftOpen, Description: "B"},
		},
		reminders: []assets.Reminder{
			{AssetID: f.assetA, SiteID: f.siteA, Kind: "warranty"},
			{AssetID: f.assetB, SiteID: f.siteB, Kind: "service"},
		},
		links: map[uuid.UUID][]assets.Link{f.assetB: {{AssetID: f.assetB, Relation: assets.RelationRepairs}}},
	}
	h := routeFixture(t, f, bill, grants{
		identity.PermAssetsRead:    {f.siteA},
		identity.PermAssetsWrite:   {f.siteA},
		identity.PermAssetsDispose: {f.siteA},
	})

	_, raw := h.do(t, http.MethodGet, "/api/v1/assets/drafts", "")
	var listed struct {
		Items []assets.Draft `json:"items"`
	}
	if err := json.Unmarshal(raw, &listed); err != nil || len(listed.Items) != 1 || listed.Items[0].ID != draftA {
		t.Fatalf("drafts list = %s err=%v; want draft A only", raw, err)
	}
	if status, _ := h.do(t, http.MethodPost, "/api/v1/assets/drafts/"+draftB.String()+"/complete", `{"class_id":"`+uuid.New().String()+`"}`); status != http.StatusForbidden {
		t.Fatalf("complete on B = %d, want 403", status)
	}
	if status, _ := h.do(t, http.MethodPost, "/api/v1/assets/drafts/"+draftB.String()+"/dismiss", ""); status != http.StatusForbidden {
		t.Fatalf("dismiss on B = %d, want 403", status)
	}
	if status, _ := h.do(t, http.MethodPost, "/api/v1/assets/drafts/"+draftA.String()+"/dismiss", ""); status != http.StatusOK {
		t.Fatalf("dismiss on A = %d, want 200", status)
	}
	if status, _ := h.do(t, http.MethodGet, "/api/v1/assets/"+f.assetB.String()+"/links", ""); status != http.StatusForbidden {
		t.Fatalf("links of B = %d, want 403", status)
	}
	if status, _ := h.do(t, http.MethodPost, "/api/v1/assets/"+f.assetB.String()+"/status", `{"to_status":"disposed","disposal_kind":"sale","sale_amount_minor_units":"100"}`); status != http.StatusForbidden {
		t.Fatalf("dispose B = %d, want 403", status)
	}
	_, rem := h.do(t, http.MethodGet, "/api/v1/assets/reminders", "")
	var reminders struct {
		Items []assets.Reminder `json:"items"`
	}
	if err := json.Unmarshal(rem, &reminders); err != nil || len(reminders.Items) != 1 || reminders.Items[0].SiteID != f.siteA {
		t.Fatalf("reminders = %s err=%v; want site A only", rem, err)
	}
	if status, _ := h.do(t, http.MethodGet, "/api/v1/assets/reminders?within_days=0", ""); status != http.StatusBadRequest {
		t.Fatalf("within_days=0 = %d, want 400", status)
	}
}

// TestSaleNeedsSaleKindAndDraftCompleteNeedsClass: a price on a non-sale disposal is
// refused, and completing a draft needs a class.
func TestSaleNeedsSaleKindAndDraftCompleteNeedsClass(t *testing.T) {
	f := newFixture(t, "manager", func(a, _ uuid.UUID) grants {
		return grants{identity.PermAssetsRead: {a}, identity.PermAssetsWrite: {a}, identity.PermAssetsDispose: {a}}
	})
	draft := uuid.New()
	bill := &memBill{drafts: map[uuid.UUID]assets.Draft{draft: {ID: draft, SiteID: f.siteA, Status: assets.DraftOpen}}}
	h := routeFixture(t, f, bill, grants{
		identity.PermAssetsRead:    {f.siteA},
		identity.PermAssetsWrite:   {f.siteA},
		identity.PermAssetsDispose: {f.siteA},
	})
	if status, _ := h.do(t, http.MethodPost, "/api/v1/assets/"+f.assetA.String()+"/status", `{"to_status":"disposed","disposal_kind":"scrap","sale_amount_minor_units":"100"}`); status != http.StatusBadRequest {
		t.Fatalf("price on scrap = %d, want 400", status)
	}
	if status, _ := h.do(t, http.MethodPost, "/api/v1/assets/drafts/"+draft.String()+"/complete", `{}`); status != http.StatusBadRequest {
		t.Fatalf("complete without class = %d, want 400", status)
	}
}
