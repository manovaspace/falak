package assets_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
)

// In-memory count methods for memStore. The site-scope contract needs the
// handler's checks, not the SQL, so the store here is deliberately small.

func (m *memStore) ensureCounts() {
	if m.counts == nil {
		m.counts = map[uuid.UUID]assets.AssetCount{}
		m.lines = map[uuid.UUID]assets.AssetCountLine{}
	}
}

func (m *memStore) ListCounts(_ context.Context, scope assets.SiteScopeFilter, siteID *uuid.UUID) ([]assets.AssetCount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureCounts()
	out := []assets.AssetCount{}
	for _, c := range m.counts {
		if siteID != nil && c.SiteID != *siteID {
			continue
		}
		if scope.Restrict && !containsSite(scope.SiteIDs, c.SiteID) {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func containsSite(ids []uuid.UUID, id uuid.UUID) bool {
	for _, s := range ids {
		if s == id {
			return true
		}
	}
	return false
}

func (m *memStore) GetCount(_ context.Context, id uuid.UUID) (assets.AssetCount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureCounts()
	c, ok := m.counts[id]
	if !ok {
		return assets.AssetCount{}, assets.ErrCountNotFound
	}
	return c, nil
}

func (m *memStore) OpenCount(_ context.Context, siteID uuid.UUID, actor string) (assets.AssetCount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureCounts()
	for _, c := range m.counts {
		if c.SiteID == siteID && c.Status == assets.CountOpen {
			return assets.AssetCount{}, assets.ErrCountAlreadyOpen
		}
	}
	c := assets.AssetCount{ID: uuid.New(), SiteID: siteID, Status: assets.CountOpen, OpenedBy: actor, OpenedAt: time.Now()}
	m.counts[c.ID] = c
	return c, nil
}

func (m *memStore) ListCountLines(_ context.Context, countID uuid.UUID) ([]assets.AssetCountLine, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureCounts()
	out := []assets.AssetCountLine{}
	for _, l := range m.lines {
		if l.CountID == countID {
			out = append(out, l)
		}
	}
	return out, nil
}

func (m *memStore) RecordCountLine(_ context.Context, countID uuid.UUID, actor string, in assets.LineInput) (assets.AssetCountLine, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureCounts()
	c, ok := m.counts[countID]
	if !ok {
		return assets.AssetCountLine{}, assets.ErrCountNotFound
	}
	if c.Status != assets.CountOpen {
		return assets.AssetCountLine{}, assets.ErrCountNotOpen
	}
	l := assets.AssetCountLine{ID: uuid.New(), CountID: countID, AssetID: in.AssetID, Result: in.Result, RecordedBy: actor, RecordedAt: time.Now()}
	m.lines[l.ID] = l
	return l, nil
}

func (m *memStore) CloseCount(_ context.Context, countID uuid.UUID, actor string, disc assets.CountDiscrepancies) (assets.AssetCount, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureCounts()
	c, ok := m.counts[countID]
	if !ok {
		return assets.AssetCount{}, 0, assets.ErrCountNotFound
	}
	if c.Status == assets.CountClosed {
		return c, 0, nil
	}
	opened := 0
	for _, l := range m.lines {
		if l.CountID != countID || l.Result == assets.ResultFound {
			continue
		}
		if _, err := disc.OpenCountDiscrepancyTx(context.Background(), (*sql.Tx)(nil), assets.CountDiscrepancy{LineID: l.ID, SiteID: c.SiteID, Result: l.Result}); err != nil {
			return assets.AssetCount{}, 0, err
		}
		opened++
	}
	now := time.Now()
	c.Status = assets.CountClosed
	c.ClosedAt = &now
	c.ClosedBy = &actor
	m.counts[countID] = c
	return c, opened, nil
}

func (m *memStore) ApplyCountResolutionTx(context.Context, *sql.Tx, assets.CountResolution) error {
	return nil
}

// recordingDisc counts the discrepancies a close asks for.
type recordingDisc struct {
	mu    sync.Mutex
	calls int
}

func (d *recordingDisc) OpenCountDiscrepancyTx(context.Context, *sql.Tx, assets.CountDiscrepancy) (uuid.UUID, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.calls++
	return uuid.New(), nil
}

func (d *recordingDisc) LineDiscrepancies(context.Context, []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	return map[uuid.UUID]uuid.UUID{}, nil
}

// TestAssetCountsSiteScopeContract: a caller who manages counts on site A
// cannot open, record, close or read a count on site B, and sees only site A
// counts in the list.
func TestAssetCountsSiteScopeContract(t *testing.T) {
	grantsFor := func(a, _ uuid.UUID) grants {
		return grants{
			identity.PermAssetsRead:         {a},
			identity.PermAssetsCountsManage: {a},
		}
	}
	org := uuid.New()
	siteA, siteB := uuid.New(), uuid.New()
	store := &memStore{assets: map[uuid.UUID]assets.Asset{}}
	auth := identity.Authenticator{
		Verifier:    tokenVerifier{subject: "scoped", org: org.String()},
		Repository:  identity.Repository{Roles: roleReader{}},
		Authorizer:  siteChecker{g: grantsFor(siteA, siteB)},
		FallbackOrg: org,
	}
	disc := &recordingDisc{}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	assets.Handler{Store: store, Auth: auth, Counts: disc}.RegisterRoutes(app.Group("/api/v1"))
	f := fixture{store: store, app: app}

	if status, raw := f.do(t, http.MethodPost, "/api/v1/assets/counts", `{"site_id":"`+siteA.String()+`"}`); status != http.StatusCreated {
		t.Fatalf("open on A = %d body=%s", status, raw)
	}
	_, rawA := f.do(t, http.MethodGet, "/api/v1/assets/counts", "")
	var listed []assets.AssetCount
	if err := json.Unmarshal(rawA, &listed); err != nil || len(listed) != 1 {
		t.Fatalf("list = %s err=%v", rawA, err)
	}
	openedA := listed[0]

	if status, _ := f.do(t, http.MethodPost, "/api/v1/assets/counts", `{"site_id":"`+siteB.String()+`"}`); status != http.StatusForbidden {
		t.Fatalf("open on B = %d, want 403", status)
	}
	// Count on site B: create it directly in the store, as another caller would.
	countB, err := store.OpenCount(context.Background(), siteB, "other")
	if err != nil {
		t.Fatal(err)
	}
	if status, _ := f.do(t, http.MethodGet, "/api/v1/assets/counts/"+countB.ID.String(), ""); status != http.StatusForbidden {
		t.Fatalf("get B = %d, want 403", status)
	}
	line := `{"asset_id":"` + uuid.New().String() + `","result":"found"}`
	if status, _ := f.do(t, http.MethodPost, "/api/v1/assets/counts/"+countB.ID.String()+"/lines", line); status != http.StatusForbidden {
		t.Fatalf("record on B = %d, want 403", status)
	}
	if status, _ := f.do(t, http.MethodPost, "/api/v1/assets/counts/"+countB.ID.String()+"/close", ""); status != http.StatusForbidden {
		t.Fatalf("close B = %d, want 403", status)
	}
	if status, _ := f.do(t, http.MethodGet, "/api/v1/assets/counts/"+openedA.ID.String(), ""); status != http.StatusOK {
		t.Fatalf("get A = %d, want 200", status)
	}

	// Closing site A twice: the second close creates nothing.
	if status, raw := f.do(t, http.MethodPost, "/api/v1/assets/counts/"+openedA.ID.String()+"/close", ""); status != http.StatusOK {
		t.Fatalf("close A = %d body=%s", status, raw)
	}
	status, raw := f.do(t, http.MethodPost, "/api/v1/assets/counts/"+openedA.ID.String()+"/close", "")
	if status != http.StatusOK {
		t.Fatalf("second close A = %d body=%s", status, raw)
	}
	var view struct {
		OpenedDiscrepancies int `json:"opened_discrepancies"`
	}
	if err := json.Unmarshal(raw, &view); err != nil || view.OpenedDiscrepancies != 0 {
		t.Fatalf("second close opened %d (err %v), want 0", view.OpenedDiscrepancies, err)
	}
	if disc.calls != 0 {
		t.Fatalf("discrepancies opened = %d, want 0 (no lines to report)", disc.calls)
	}
}
