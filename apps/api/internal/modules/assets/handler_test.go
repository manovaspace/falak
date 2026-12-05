package assets_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type tokenVerifier struct{ subject, org string }

func (v tokenVerifier) ParseAccessToken(string) (*orbittoken.AccessClaims, error) {
	return &orbittoken.AccessClaims{Subject: v.subject, OrgID: v.org}, nil
}

type roleReader struct{}

func (roleReader) Roles(context.Context, string) ([]authorization.Role, error) {
	return []authorization.Role{identity.RoleAdmin}, nil
}

// grants maps a permission to the sites it is granted on.
type grants map[authorization.Permission][]uuid.UUID

type siteChecker struct{ g grants }

func (c siteChecker) allowedSite(perm authorization.Permission, site uuid.UUID) bool {
	for _, s := range c.g[perm] {
		if s == site {
			return true
		}
	}
	return false
}

func (c siteChecker) Check(_ context.Context, _ authorization.Principal, perm authorization.Permission, res authorization.Resource) (authorization.Decision, error) {
	if len(res.Scopes) == 0 {
		return authorization.Decision{Allowed: len(c.g[perm]) > 0}, nil
	}
	for _, sc := range res.Scopes {
		id, err := uuid.Parse(sc.ID)
		if err != nil || !c.allowedSite(perm, id) {
			return authorization.Decision{Allowed: false}, nil
		}
	}
	return authorization.Decision{Allowed: true}, nil
}

func (c siteChecker) AllowedScopes(_ context.Context, _ authorization.Principal, perm authorization.Permission, _ string) (bool, []string, error) {
	out := make([]string, 0, len(c.g[perm]))
	for _, s := range c.g[perm] {
		out = append(out, s.String())
	}
	return false, out, nil
}

// memStore is an in-memory assets.Store. UpdateAsset runs the handler's Apply
// on a copy, as the Postgres store does on the locked row.
type memStore struct {
	mu     sync.Mutex
	assets map[uuid.UUID]assets.Asset
	counts map[uuid.UUID]assets.AssetCount
	lines  map[uuid.UUID]assets.AssetCountLine
}

func (m *memStore) ListClasses(context.Context, bool) ([]assets.Class, error) { return nil, nil }
func (m *memStore) GetClass(context.Context, uuid.UUID) (assets.Class, error) {
	return assets.Class{}, assets.ErrClassNotFound
}
func (m *memStore) CreateClass(_ context.Context, c assets.Class) (assets.Class, error) {
	return c, nil
}
func (m *memStore) UpdateClass(context.Context, uuid.UUID, func(*assets.Class) error) (assets.Class, error) {
	return assets.Class{}, assets.ErrClassNotFound
}

func (m *memStore) ListAssets(_ context.Context, f assets.ListFilter) ([]assets.Asset, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []assets.Asset
	for _, a := range m.assets {
		if f.Scope.Restrict {
			ok := false
			for _, s := range f.Scope.SiteIDs {
				if s == a.SiteID {
					ok = true
				}
			}
			if !ok {
				continue
			}
		}
		out = append(out, a)
	}
	return out, len(out), nil
}

func (m *memStore) GetAsset(_ context.Context, id uuid.UUID) (assets.Asset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.assets[id]
	if !ok {
		return assets.Asset{}, assets.ErrNotFound
	}
	return a, nil
}

func (m *memStore) GetAssetByCode(_ context.Context, code string) (assets.Asset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.assets {
		if a.Code == code {
			return a, nil
		}
	}
	return assets.Asset{}, assets.ErrNotFound
}

func (m *memStore) CreateAsset(_ context.Context, a assets.Asset, _ string, _ *string) (assets.Asset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.assets[a.ID] = a
	return a, nil
}

func (m *memStore) UpdateAsset(_ context.Context, id uuid.UUID, mut assets.Mutation) (assets.Asset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.assets[id]
	if !ok {
		return assets.Asset{}, assets.ErrNotFound
	}
	if err := mut.Apply(&a); err != nil {
		return assets.Asset{}, err
	}
	m.assets[id] = a
	return a, nil
}

func (m *memStore) ListEvents(context.Context, uuid.UUID) ([]assets.Event, error) { return nil, nil }
func (m *memStore) ListRevisions(context.Context, uuid.UUID) ([]assets.Revision, error) {
	return nil, nil
}

type fixture struct {
	app     *fiber.App
	store   *memStore
	siteA   uuid.UUID
	siteB   uuid.UUID
	assetA  uuid.UUID
	assetB  uuid.UUID
	subject string
}

// newFixture builds two sites with one asset each. grantsFor receives the two
// site ids so a test can grant permissions on them.
func newFixture(t *testing.T, subject string, grantsFor func(siteA, siteB uuid.UUID) grants) fixture {
	t.Helper()
	org := uuid.New()
	f := fixture{
		store:   &memStore{assets: map[uuid.UUID]assets.Asset{}},
		siteA:   uuid.New(),
		siteB:   uuid.New(),
		assetA:  uuid.New(),
		assetB:  uuid.New(),
		subject: subject,
	}
	auth := identity.Authenticator{
		Verifier:    tokenVerifier{subject: subject, org: org.String()},
		Repository:  identity.Repository{Roles: roleReader{}},
		Authorizer:  siteChecker{g: grantsFor(f.siteA, f.siteB)},
		FallbackOrg: org,
	}
	f.store.assets[f.assetA] = sampleAsset(f.assetA, f.siteA, "A-1", 9000)
	f.store.assets[f.assetB] = sampleAsset(f.assetB, f.siteB, "B-1", 7000)
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	assets.Handler{Store: f.store, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
	f.app = app
	return f
}

func sampleAsset(id, site uuid.UUID, code string, cost int64) assets.Asset {
	return assets.Asset{
		ID: id, ClassID: uuid.New(), Code: code, Name: "Fridge " + code, SiteID: site,
		Ownership: assets.OwnershipOwned, AcquiredOn: "2026-01-02", Acquisition: assets.AcquisitionPurchase,
		CostMinorUnits: &cost, Quantity: 1, Status: assets.StatusInService, StatusAt: time.Now(), Version: 1,
	}
}

func (f fixture) do(t *testing.T, method, path, body string) (int, []byte) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer tok")
	req.Header.Set("Content-Type", "application/json")
	res, err := f.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	return res.StatusCode, raw
}

// TestAssetsSiteScopeContract: a caller limited to site A sees and touches only
// site A; site B is refused on read, move and list, and is absent from lists.
func TestAssetsSiteScopeContract(t *testing.T) {
	f := newFixture(t, "scoped", func(a, _ uuid.UUID) grants {
		return grants{
			identity.PermAssetsRead:  {a},
			identity.PermAssetsMove:  {a},
			identity.PermAssetsWrite: {a},
		}
	})

	status, raw := f.do(t, http.MethodGet, "/api/v1/assets", "")
	if status != http.StatusOK {
		t.Fatalf("list status = %d body=%s", status, raw)
	}
	var page struct {
		Items []assets.Asset `json:"items"`
		Total int            `json:"total"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != f.assetA {
		t.Fatalf("list = %+v, want only site A asset", page.Items)
	}

	if status, _ := f.do(t, http.MethodGet, "/api/v1/assets/"+f.assetB.String(), ""); status != http.StatusForbidden {
		t.Fatalf("get site B status = %d, want 403", status)
	}
	if status, _ := f.do(t, http.MethodGet, "/api/v1/assets/"+f.assetA.String(), ""); status != http.StatusOK {
		t.Fatalf("get site A status = %d, want 200", status)
	}
	move := `{"to_site_id":"` + f.siteB.String() + `"}`
	if status, _ := f.do(t, http.MethodPost, "/api/v1/assets/"+f.assetA.String()+"/move", move); status != http.StatusForbidden {
		t.Fatalf("move into site B status = %d, want 403 (no move on B)", status)
	}
	if status, _ := f.do(t, http.MethodPost, "/api/v1/assets/"+f.assetB.String()+"/move", `{"location_label":"x"}`); status != http.StatusForbidden {
		t.Fatalf("move of site B asset status = %d, want 403", status)
	}
	if status, _ := f.do(t, http.MethodPost, "/api/v1/assets/"+f.assetA.String()+"/status", `{"to_status":"lost"}`); status != http.StatusOK {
		t.Fatalf("status on site A = %d, want 200", status)
	}
}

// TestAssetsCostMasking: without assets.cost.read cost is null and flagged
// masked on reads, and cannot be written on create or patch.
func TestAssetsCostMasking(t *testing.T) {
	site := uuid.New()
	f := newFixture(t, "no-cost", func(_, _ uuid.UUID) grants {
		return grants{identity.PermAssetsRead: {site}, identity.PermAssetsWrite: {site}}
	})
	// Move the fixture asset onto the granted site.
	a := f.store.assets[f.assetA]
	a.SiteID = site
	f.store.assets[f.assetA] = a

	status, raw := f.do(t, http.MethodGet, "/api/v1/assets/"+f.assetA.String(), "")
	if status != http.StatusOK {
		t.Fatalf("get status = %d body=%s", status, raw)
	}
	var got assets.Asset
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.CostMinorUnits != nil || !got.CostMasked {
		t.Fatalf("cost = %v masked=%t, want hidden and masked", got.CostMinorUnits, got.CostMasked)
	}
	if strings.Contains(string(raw), "9000") {
		t.Fatalf("response leaks cost: %s", raw)
	}

	body := `{"class_id":"` + uuid.New().String() + `","code":"N-1","name":"New","site_id":"` + site.String() +
		`","ownership":"owned","acquired_on":"2026-02-01","acquisition":"purchase","cost_minor_units":500}`
	if status, _ := f.do(t, http.MethodPost, "/api/v1/assets", body); status != http.StatusForbidden {
		t.Fatalf("create with cost status = %d, want 403", status)
	}
	if status, _ := f.do(t, http.MethodPatch, "/api/v1/assets/"+f.assetA.String(), `{"cost_minor_units":1}`); status != http.StatusForbidden {
		t.Fatalf("patch cost status = %d, want 403", status)
	}
	if status, _ := f.do(t, http.MethodPatch, "/api/v1/assets/"+f.assetA.String(), `{"name":"Renamed"}`); status != http.StatusOK {
		t.Fatalf("patch name status = %d, want 200", status)
	}
}

// TestAssetScanResolvesWithinScopeOnly: a scanned in-scope tag resolves to its
// asset with cost masked and qr_payload set. A tag on a site the caller cannot
// read and an unknown tag get the same 404 response.
func TestAssetScanResolvesWithinScopeOnly(t *testing.T) {
	f := newFixture(t, "scanner", func(a, _ uuid.UUID) grants {
		return grants{identity.PermAssetsRead: {a}}
	})

	status, raw := f.do(t, http.MethodGet, "/api/v1/assets/scan?code=A-1", "")
	if status != http.StatusOK {
		t.Fatalf("scan in-scope status = %d body=%s", status, raw)
	}
	var got assets.Asset
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != f.assetA || got.CostMinorUnits != nil || !got.CostMasked {
		t.Fatalf("scan = %+v, want site A asset with cost masked", got)
	}
	if !strings.Contains(got.QRPayload, `"path":"/assets/`+f.assetA.String()+`"`) {
		t.Fatalf("qr_payload = %q, want asset path", got.QRPayload)
	}

	outStatus, outBody := f.do(t, http.MethodGet, "/api/v1/assets/scan?code=B-1", "")
	unknownStatus, unknownBody := f.do(t, http.MethodGet, "/api/v1/assets/scan?code=NOPE-9", "")
	if outStatus != http.StatusNotFound || unknownStatus != http.StatusNotFound {
		t.Fatalf("out-of-scope status = %d, unknown status = %d, want both 404", outStatus, unknownStatus)
	}
	// requestId and timestamp differ per response, so compare the stable fields.
	type errFields struct {
		StatusCode int    `json:"statusCode"`
		Error      string `json:"error"`
		Message    string `json:"message"`
	}
	var outErr, unknownErr errFields
	if err := json.Unmarshal(outBody, &outErr); err != nil {
		t.Fatalf("out-of-scope body %s: %v", outBody, err)
	}
	if err := json.Unmarshal(unknownBody, &unknownErr); err != nil {
		t.Fatalf("unknown body %s: %v", unknownBody, err)
	}
	if outErr.StatusCode == 0 || outErr.Error == "" || outErr.Message == "" {
		t.Fatalf("out-of-scope body %s lacks statusCode, error or message", outBody)
	}
	if outErr != unknownErr {
		t.Fatalf("out-of-scope error %+v differs from unknown error %+v", outErr, unknownErr)
	}
	if status, _ := f.do(t, http.MethodGet, "/api/v1/assets/scan", ""); status != http.StatusBadRequest {
		t.Fatalf("scan without code status = %d, want 400", status)
	}
}

// TestAssetsCostVisibleWithPermission: a caller holding cost.read sees the cost.
func TestAssetsCostVisibleWithPermission(t *testing.T) {
	site := uuid.New()
	f := newFixture(t, "cost", func(_, _ uuid.UUID) grants {
		return grants{identity.PermAssetsRead: {site}, identity.PermAssetsCostRead: {site}}
	})
	a := f.store.assets[f.assetA]
	a.SiteID = site
	f.store.assets[f.assetA] = a
	_, raw := f.do(t, http.MethodGet, "/api/v1/assets/"+f.assetA.String(), "")
	var got assets.Asset
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.CostMinorUnits == nil || *got.CostMinorUnits != 9000 || got.CostMasked {
		t.Fatalf("cost = %v masked=%t, want 9000 visible", got.CostMinorUnits, got.CostMasked)
	}
}

// TestAssetsStatusRequiresDisposePermission: disposing needs assets.dispose,
// and a refused transition is a 409 with the transition code.
func TestAssetsStatusRules(t *testing.T) {
	site := uuid.New()
	f := newFixture(t, "writer", func(_, _ uuid.UUID) grants {
		return grants{identity.PermAssetsRead: {site}, identity.PermAssetsWrite: {site}}
	})
	a := f.store.assets[f.assetA]
	a.SiteID = site
	f.store.assets[f.assetA] = a

	path := "/api/v1/assets/" + f.assetA.String() + "/status"
	if status, _ := f.do(t, http.MethodPost, path, `{"to_status":"disposed","disposal_kind":"scrap"}`); status != http.StatusForbidden {
		t.Fatalf("dispose without assets.dispose = %d, want 403", status)
	}
	if status, _ := f.do(t, http.MethodPost, path, `{"to_status":"in_repair"}`); status != http.StatusOK {
		t.Fatalf("in_service -> in_repair = %d, want 200", status)
	}
	if status, raw := f.do(t, http.MethodPost, path, `{"to_status":"idle"}`); status != http.StatusConflict || !strings.Contains(string(raw), "asset_invalid_transition") {
		t.Fatalf("in_repair -> idle = %d %s, want 409 asset_invalid_transition", status, raw)
	}
	if status, _ := f.do(t, http.MethodPost, path, `{"to_status":"nope"}`); status != http.StatusBadRequest {
		t.Fatalf("unknown status = %d, want 400", status)
	}
}
