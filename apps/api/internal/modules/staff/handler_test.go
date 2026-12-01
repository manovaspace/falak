package staff_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
)

type mockStore struct {
	orgs          map[uuid.UUID]provisioning.OrgRecord
	subscriptions map[uuid.UUID]entitlements.Subscription
	limits        map[uuid.UUID]entitlements.Limits
	overrides     map[uuid.UUID]entitlements.LimitOverrides
	plans         map[string]entitlements.Plan
	modules       map[uuid.UUID]map[entitlements.Module]bool
	requests      map[uuid.UUID]entitlements.ModuleRequest
	// used holds the live counter per meter that PlanStatus reports.
	used map[planlimits.Meter]int64
	// planStatusErr, when set, is returned by PlanStatus.
	planStatusErr error
	// toggleReasons records the reason of each module toggle, in order.
	toggleReasons []string
	// orgFilters records every filter ListOrgs was asked with, in order.
	orgFilters []provisioning.OrgFilter
}

func newMockStore() *mockStore {
	return &mockStore{
		orgs:          make(map[uuid.UUID]provisioning.OrgRecord),
		subscriptions: make(map[uuid.UUID]entitlements.Subscription),
		limits:        make(map[uuid.UUID]entitlements.Limits),
		overrides:     make(map[uuid.UUID]entitlements.LimitOverrides),
		plans: map[string]entitlements.Plan{
			"free": {
				Key:     "free",
				NameFa:  "رایگان",
				NameEn:  "Free",
				Modules: []entitlements.Module{entitlements.ModuleInventory},
				Active:  true,
			},
			"pro": {
				Key:     "pro",
				NameFa:  "حرفه‌ای",
				NameEn:  "Pro",
				Modules: []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance, entitlements.ModulePeople},
				Active:  true,
			},
		},
		modules:  make(map[uuid.UUID]map[entitlements.Module]bool),
		requests: make(map[uuid.UUID]entitlements.ModuleRequest),
		used:     make(map[planlimits.Meter]int64),
	}
}

func (m *mockStore) GetOrg(ctx context.Context, orgID uuid.UUID) (provisioning.OrgRecord, error) {
	org, ok := m.orgs[orgID]
	if !ok {
		return provisioning.OrgRecord{}, fmt.Errorf("org %s not found", orgID)
	}
	return org, nil
}

// ListOrgs applies the filter the way provisioning does: search, the only-set
// when FilterOnly (an empty only-set matches nothing), the except-set, then the
// page. Organizations are ordered by id so paging is deterministic.
func (m *mockStore) ListOrgs(ctx context.Context, filter provisioning.OrgFilter, limit, offset int) ([]provisioning.OrgRecord, int64, error) {
	m.orgFilters = append(m.orgFilters, filter)
	only := make(map[uuid.UUID]bool, len(filter.OnlyIDs))
	for _, id := range filter.OnlyIDs {
		only[id] = true
	}
	except := make(map[uuid.UUID]bool, len(filter.ExceptIDs))
	for _, id := range filter.ExceptIDs {
		except[id] = true
	}
	ids := make([]uuid.UUID, 0, len(m.orgs))
	for id := range m.orgs {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })

	var matched []provisioning.OrgRecord
	for _, id := range ids {
		o := m.orgs[id]
		if filter.Search != "" && !strings.Contains(o.Name, filter.Search) && !strings.Contains(o.Slug, filter.Search) {
			continue
		}
		if filter.FilterOnly && !only[id] {
			continue
		}
		if except[id] {
			continue
		}
		matched = append(matched, o)
	}
	total := int64(len(matched))
	if offset >= len(matched) {
		return []provisioning.OrgRecord{}, total, nil
	}
	end := offset + limit
	if end > len(matched) {
		end = len(matched)
	}
	return matched[offset:end], total, nil
}

func (m *mockStore) ListSubscriptions(ctx context.Context) ([]entitlements.Subscription, error) {
	list := make([]entitlements.Subscription, 0, len(m.subscriptions))
	for _, sub := range m.subscriptions {
		list = append(list, sub)
	}
	return list, nil
}

func (m *mockStore) GetSubscription(ctx context.Context, orgID uuid.UUID) (*entitlements.Subscription, error) {
	sub, ok := m.subscriptions[orgID]
	if !ok {
		return &entitlements.Subscription{
			OrgID:   orgID,
			PlanKey: "free",
			Status:  "active",
		}, nil
	}
	return &sub, nil
}

func (m *mockStore) SetSubscription(ctx context.Context, orgID uuid.UUID, planKey, status, actor, reason string) (entitlements.Subscription, error) {
	sub := entitlements.Subscription{
		OrgID:     orgID,
		PlanKey:   planKey,
		Status:    status,
		ChangedBy: actor,
		Reason:    reason,
		UpdatedAt: time.Now(),
	}
	m.subscriptions[orgID] = sub
	return sub, nil
}

func (m *mockStore) ListPlans(ctx context.Context) ([]entitlements.Plan, error) {
	var list []entitlements.Plan
	for _, p := range m.plans {
		list = append(list, p)
	}
	return list, nil
}

func (m *mockStore) GetPlan(ctx context.Context, key string) (entitlements.Plan, error) {
	p, ok := m.plans[key]
	if !ok {
		return entitlements.Plan{}, fmt.Errorf("%w: %s", entitlements.ErrPlanNotFound, key)
	}
	return p, nil
}

func (m *mockStore) EffectiveLimits(ctx context.Context, orgID uuid.UUID) (entitlements.Limits, error) {
	if ov, ok := m.overrides[orgID]; ok {
		return ov.Limits, nil
	}
	return entitlements.Limits{}, nil
}

func (m *mockStore) GetLimitOverrides(ctx context.Context, orgID uuid.UUID) (entitlements.LimitOverrides, bool, error) {
	ov, ok := m.overrides[orgID]
	return ov, ok, nil
}

func (m *mockStore) SetLimitOverrides(ctx context.Context, orgID uuid.UUID, limits entitlements.Limits, actor, reason string) (entitlements.LimitOverrides, error) {
	if err := entitlements.ValidateLimits(limits); err != nil {
		return entitlements.LimitOverrides{}, err
	}
	ov := entitlements.LimitOverrides{
		OrgID:     orgID,
		Limits:    limits,
		ChangedBy: actor,
		Reason:    reason,
		UpdatedAt: time.Now(),
	}
	m.overrides[orgID] = ov
	return ov, nil
}

func (m *mockStore) PlanStatus(ctx context.Context, orgID uuid.UUID, usages planlimits.Usages) (entitlements.PlanStatus, error) {
	if m.planStatusErr != nil {
		return entitlements.PlanStatus{}, m.planStatusErr
	}
	var status entitlements.PlanStatus
	for _, meter := range planlimits.Meters() {
		status.Meters = append(status.Meters, entitlements.MeterStatus{
			Meter: meter,
			Used:  m.used[meter],
		})
	}
	return status, nil
}

func (m *mockStore) ModuleStatuses(ctx context.Context, orgID uuid.UUID) ([]entitlements.ModuleStatus, error) {
	sub, _ := m.GetSubscription(ctx, orgID)
	plan := m.plans[sub.PlanKey]
	mods := []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance, entitlements.ModulePeople}
	var res []entitlements.ModuleStatus
	orgMods := m.modules[orgID]
	if orgMods == nil {
		orgMods = make(map[entitlements.Module]bool)
	}
	for _, mod := range mods {
		inPlan := false
		for _, pm := range plan.Modules {
			if pm == mod {
				inPlan = true
				break
			}
		}
		state := entitlements.StateNotInPlan
		if inPlan {
			if orgMods[mod] {
				state = entitlements.StateEnabled
			} else {
				state = entitlements.StateAvailable
			}
		}
		res = append(res, entitlements.ModuleStatus{
			Key:   mod,
			State: state,
		})
	}
	return res, nil
}

func (m *mockStore) EnableByStaff(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor, reason string) error {
	m.toggleReasons = append(m.toggleReasons, reason)
	sub, _ := m.GetSubscription(ctx, orgID)
	plan := m.plans[sub.PlanKey]
	inPlan := false
	for _, pm := range plan.Modules {
		if pm == module {
			inPlan = true
			break
		}
	}
	if !inPlan {
		return entitlements.ErrModuleNotInPlan
	}
	if m.modules[orgID] == nil {
		m.modules[orgID] = make(map[entitlements.Module]bool)
	}
	m.modules[orgID][module] = true
	return nil
}

func (m *mockStore) DisableByStaff(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor, reason string) error {
	m.toggleReasons = append(m.toggleReasons, reason)
	if m.modules[orgID] != nil {
		m.modules[orgID][module] = false
	}
	return nil
}

func (m *mockStore) ListModuleRequests(ctx context.Context) ([]entitlements.ModuleRequest, error) {
	var list []entitlements.ModuleRequest
	for _, r := range m.requests {
		list = append(list, r)
	}
	return list, nil
}

func (m *mockStore) ResolveModuleRequest(ctx context.Context, orgID uuid.UUID, requestID uuid.UUID, approved bool, actor, note string) (entitlements.ModuleRequest, error) {
	req, ok := m.requests[requestID]
	if !ok {
		return entitlements.ModuleRequest{}, entitlements.ErrRequestNotFound
	}
	if req.Status != entitlements.RequestOpen {
		return entitlements.ModuleRequest{}, errors.New("request already resolved")
	}
	status := entitlements.RequestDeclined
	if approved {
		status = entitlements.RequestApproved
	}
	now := time.Now()
	req.Status = status
	req.ResolvedBy = actor
	req.ResolutionNote = note
	req.ResolvedAt = &now
	m.requests[requestID] = req
	return req, nil
}

type mockAuditReader struct {
	items []staff.AuditItemDTO
}

func (a *mockAuditReader) ListAudit(ctx context.Context, targetOrg *uuid.UUID, filterAction string, cursorBefore *time.Time, limit int) ([]staff.AuditItemDTO, error) {
	return a.items, nil
}

func setupTestApp(store staff.Store, audit staff.AuditReader) *fiber.App {
	app := fiber.New()
	// Mock auth context injector
	app.Use(func(c fiber.Ctx) error {
		ctx := staff.WithStaffSubject(c.Context(), "staff:test-admin")
		c.SetContext(ctx)
		return c.Next()
	})
	handler := staff.Handler{
		Store: store,
		Audit: audit,
	}
	v1 := app.Group("/api/v1/staff")
	handler.RegisterRoutes(v1)
	return app
}

func TestStaffHandler(t *testing.T) {
	store := newMockStore()
	audit := &mockAuditReader{
		items: []staff.AuditItemDTO{
			{
				ID:           uuid.New(),
				ActorSubject: "staff:test-admin",
				Action:       "limits.overridden",
				Reason:       "customer upgrade request",
				CreatedAt:    time.Now(),
			},
		},
	}
	app := setupTestApp(store, audit)

	testOrgID := uuid.New()
	store.orgs[testOrgID] = provisioning.OrgRecord{
		OrgID:         testOrgID,
		Name:          "Acme Corp",
		Slug:          "acme",
		ProvisionedAt: time.Now(),
	}

	t.Run("list tenants", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/tenants", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
	})

	t.Run("get tenant detail", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/staff/tenants/%s", testOrgID), nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}

		var detail staff.TenantDetailDTO
		if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
			t.Fatal(err)
		}
		if detail.Slug != "acme" {
			t.Fatalf("slug = %q, want acme", detail.Slug)
		}
	})

	t.Run("get unknown tenant returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/staff/tenants/%s", uuid.New()), nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
	})

	t.Run("subscription update requires reason >= 3 chars", func(t *testing.T) {
		payload := []byte(`{"plan_key":"pro","status":"active","reason":"no"}`)
		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/staff/tenants/%s/subscription", testOrgID), bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}

		// Valid reason
		payload = []byte(`{"plan_key":"pro","status":"active","reason":"upgraded by sales contract"}`)
		req = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/staff/tenants/%s/subscription", testOrgID), bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err = app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
	})

	t.Run("limits update requires reason >= 3 chars", func(t *testing.T) {
		payload := []byte(`{"limits":{"seats":10},"reason":"ab"}`)
		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/staff/tenants/%s/limits", testOrgID), bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}

		// Valid reason
		payload = []byte(`{"limits":{"seats":10},"reason":"temporary expansion"}`)
		req = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/staff/tenants/%s/limits", testOrgID), bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err = app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
	})

	t.Run("toggle module outside plan returns 409", func(t *testing.T) {
		// Change org plan back to free
		store.subscriptions[testOrgID] = entitlements.Subscription{
			OrgID:   testOrgID,
			PlanKey: "free",
			Status:  "active",
		}

		payload := []byte(`{"enabled":true,"reason":"force enable finance"}`)
		req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/staff/tenants/%s/modules/finance/toggle", testOrgID), bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusConflict {
			t.Fatalf("status = %d, want 409", resp.StatusCode)
		}
	})

	t.Run("module requests resolve", func(t *testing.T) {
		reqID := uuid.New()
		store.requests[reqID] = entitlements.ModuleRequest{
			ID:          reqID,
			OrgID:       testOrgID,
			Module:      entitlements.ModuleFinance,
			RequestedBy: "tenant:owner",
			Note:        "need finance module",
			Status:      entitlements.RequestOpen,
			CreatedAt:   time.Now(),
		}

		// List requests
		req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/requests", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}

		// Resolve request without reason returns 400
		payload := []byte(`{"status":"approved","reason":""}`)
		req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/staff/requests/%s/resolve", reqID), bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err = app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}

		// Resolve request with valid reason
		payload = []byte(`{"status":"approved","resolution_note":"Approved by board","reason":"signed contract"}`)
		req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/staff/requests/%s/resolve", reqID), bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err = app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}

		// Resolve again returns 409 already resolved
		req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/staff/requests/%s/resolve", reqID), bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err = app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusConflict {
			t.Fatalf("status = %d, want 409", resp.StatusCode)
		}
	})

	t.Run("list plans", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/plans", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		var body struct {
			Items []map[string]any `json:"items"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if len(body.Items) == 0 {
			t.Fatal("no plans listed")
		}
		for _, item := range body.Items {
			for _, field := range []string{"key", "name_fa", "name_en", "modules", "limits", "active"} {
				if _, ok := item[field]; !ok {
					t.Fatalf("plan %v has no %q field", item, field)
				}
			}
		}
	})

	t.Run("list audit", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/audit", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
	})
}

func TestModuleToggleCarriesTrimmedReason(t *testing.T) {
	store := newMockStore()
	orgID := uuid.New()
	store.orgs[orgID] = provisioning.OrgRecord{OrgID: orgID, Name: "Acme", Slug: "acme", ProvisionedAt: time.Now()}
	store.subscriptions[orgID] = entitlements.Subscription{OrgID: orgID, PlanKey: "pro", Status: "active"}
	app := setupTestApp(store, &mockAuditReader{})

	payload := []byte(`{"enabled":true,"reason":"  emergency finance access  "}`)
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/staff/tenants/%s/modules/finance/toggle", orgID), bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	payload = []byte(`{"enabled":false,"reason":"customer asked to pause"}`)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/staff/tenants/%s/modules/finance/toggle", orgID), bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	want := []string{"emergency finance access", "customer asked to pause"}
	if len(store.toggleReasons) != len(want) {
		t.Fatalf("toggle reasons = %q, want %q", store.toggleReasons, want)
	}
	for i := range want {
		if store.toggleReasons[i] != want[i] {
			t.Fatalf("toggle reason[%d] = %q, want %q", i, store.toggleReasons[i], want[i])
		}
	}
}

func TestTenantDetailUsageComesFromPlanStatus(t *testing.T) {
	store := newMockStore()
	orgID := uuid.New()
	store.orgs[orgID] = provisioning.OrgRecord{OrgID: orgID, Name: "Acme", Slug: "acme", ProvisionedAt: time.Now()}
	store.used[planlimits.MeterSeats] = 7
	store.used[planlimits.MeterActiveItems] = 42
	store.used[planlimits.MeterExpensesPerMonth] = 3
	store.used[planlimits.MeterStorageBytes] = 1024
	app := setupTestApp(store, &mockAuditReader{})

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/staff/tenants/%s", orgID), nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var detail staff.TenantDetailDTO
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		t.Fatal(err)
	}
	want := entitlements.Usage{Seats: 7, ActiveItems: 42, ExpensesPerMonth: 3, StorageBytes: 1024}
	if detail.Usage.Seats != want.Seats || detail.Usage.ActiveItems != want.ActiveItems ||
		detail.Usage.ExpensesPerMonth != want.ExpensesPerMonth || detail.Usage.StorageBytes != want.StorageBytes {
		t.Fatalf("usage = %+v, want %+v", detail.Usage, want)
	}

	store.planStatusErr = errors.New("counter unavailable")
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/staff/tenants/%s", orgID), nil)
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 when PlanStatus fails", resp.StatusCode)
	}
}

func TestStaffAuditRejectsMalformedFilters(t *testing.T) {
	app := setupTestApp(newMockStore(), &mockAuditReader{})
	for _, query := range []string{"org_id=not-a-uuid", "before=yesterday"} {
		t.Run(query, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/audit?"+query, nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", resp.StatusCode)
			}
		})
	}
}

type mockRateQuoteWriter struct {
	lastInput rates.ManualQuoteInput
	err       error
}

func (m *mockRateQuoteWriter) InsertManualQuote(_ context.Context, in rates.ManualQuoteInput) (rates.RateQuote, error) {
	m.lastInput = in
	if m.err != nil {
		return rates.RateQuote{}, m.err
	}
	actor := in.Actor
	reason := in.Reason
	return rates.RateQuote{
		ID:            uuid.New().String(),
		UnitCode:      in.UnitCode,
		RateInIRR:     in.RateInIRR,
		QuotedAt:      in.QuotedAt,
		FetchedAt:     time.Now().UTC(),
		Source:        "manual",
		SourceVersion: "manual-v1",
		SourceKey:     "manual",
		IsManual:      true,
		ManualActor:   &actor,
		ManualReason:  &reason,
	}, nil
}

func TestStaffCreateManualRateQuote(t *testing.T) {
	writer := &mockRateQuoteWriter{}
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.SetContext(staff.WithStaffSubject(c.Context(), "staff:ops-1"))
		return c.Next()
	})
	staff.Handler{
		Store: newMockStore(),
		Audit: &mockAuditReader{},
		Rates: writer,
	}.RegisterRoutes(app.Group("/api/v1/staff"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/staff/rate-quotes",
		strings.NewReader(`{"unit":"USD","rate_in_irr":"1050000","quoted_at":"2026-11-30T10:00:00Z","reason":"Bank holiday rate check"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", resp.StatusCode)
	}
	var created map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created["is_manual"] != true || created["manual_actor"] != "staff:ops-1" || created["manual_reason"] != "Bank holiday rate check" ||
		created["unit_code"] != "USD" || created["rate_in_irr"] != "1050000" {
		t.Fatalf("unexpected staff rate quote body: %v", created)
	}
	if writer.lastInput.Actor != "staff:ops-1" || writer.lastInput.UnitCode != "USD" || writer.lastInput.RateInIRR != "1050000" {
		t.Fatalf("unexpected captured input: %+v", writer.lastInput)
	}

	t.Run("invalid rate returns 400", func(t *testing.T) {
		writer.err = rates.ErrInvalidQuoteRate
		defer func() { writer.err = nil }()
		badReq := httptest.NewRequest(http.MethodPost, "/api/v1/staff/rate-quotes",
			strings.NewReader(`{"unit":"USD","rate_in_irr":"-5","quoted_at":"2026-11-30T10:00:00Z","reason":"Bad"}`))
		badReq.Header.Set("Content-Type", "application/json")
		badResp, err := app.Test(badReq)
		if err != nil {
			t.Fatal(err)
		}
		if badResp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", badResp.StatusCode)
		}
	})

	t.Run("unknown unit returns 404", func(t *testing.T) {
		writer.err = rates.ErrUnknownUnit
		defer func() { writer.err = nil }()
		badReq := httptest.NewRequest(http.MethodPost, "/api/v1/staff/rate-quotes",
			strings.NewReader(`{"unit":"EUR","rate_in_irr":"1100000","quoted_at":"2026-11-30T10:00:00Z","reason":"Unknown"}`))
		badReq.Header.Set("Content-Type", "application/json")
		badResp, err := app.Test(badReq)
		if err != nil {
			t.Fatal(err)
		}
		if badResp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", badResp.StatusCode)
		}
	})
}
