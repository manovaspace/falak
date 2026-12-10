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
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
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
	// audits records every staff audit entry written through RecordStaffAudit.
	audits []iamaudit.Entry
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

func (m *mockStore) UpsertPlan(ctx context.Context, plan entitlements.Plan) (entitlements.Plan, error) {
	if err := entitlements.ValidatePlan(plan); err != nil {
		return entitlements.Plan{}, err
	}
	m.plans[plan.Key] = plan
	return plan, nil
}

func (m *mockStore) RecordStaffAudit(ctx context.Context, orgID uuid.UUID, entry iamaudit.Entry) error {
	m.audits = append(m.audits, entry)
	return nil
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
	eff, _ := m.EffectiveLimits(ctx, orgID)
	var status entitlements.PlanStatus
	for _, meter := range planlimits.Meters() {
		var lim *int64
		switch meter {
		case planlimits.MeterSeats:
			lim = eff.Seats
		case planlimits.MeterActiveItems:
			lim = eff.ActiveItems
		case planlimits.MeterExpensesPerMonth:
			lim = eff.ExpensesPerMonth
		case planlimits.MeterStorageBytes:
			lim = eff.StorageBytes
		}
		status.Meters = append(status.Meters, entitlements.MeterStatus{
			Meter: meter,
			Limit: lim,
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

type mockUsageReader struct {
	proj       metering.UsageProjection
	history    []metering.UsageHistoryPoint
	lastFrom   time.Time
	lastTo     time.Time
	projErr    error
	historyErr error
}

func (m *mockUsageReader) GetProjection(ctx context.Context, orgID uuid.UUID) (metering.UsageProjection, error) {
	if m.projErr != nil {
		return metering.UsageProjection{}, m.projErr
	}
	p := m.proj
	p.OrgID = orgID
	return p, nil
}

func (m *mockUsageReader) GetUsageHistory(ctx context.Context, orgID uuid.UUID, from, to time.Time) ([]metering.UsageHistoryPoint, error) {
	m.lastFrom = from
	m.lastTo = to
	if m.historyErr != nil {
		return nil, m.historyErr
	}
	return m.history, nil
}

func TestStaffPlanCRUDAndRetire(t *testing.T) {
	store := newMockStore()
	orgID := uuid.New()
	store.orgs[orgID] = provisioning.OrgRecord{OrgID: orgID, Name: "Fryto", Slug: "fryto"}
	store.subscriptions[orgID] = entitlements.Subscription{
		OrgID:   orgID,
		PlanKey: "pro",
		Status:  "active",
	}

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.SetContext(staff.WithStaffSubject(c.Context(), "staff:admin-1"))
		return c.Next()
	})
	staff.Handler{Store: store}.RegisterRoutes(app.Group("/api/v1/staff"))

	t.Run("create plan requires reason", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/staff/plans",
			strings.NewReader(`{"key":"enterprise","name_fa":"سازمانی","name_en":"Enterprise","modules":["inventory"],"limits":{},"reason":"no"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
	})

	t.Run("create plan succeeds and audits", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/staff/plans",
			strings.NewReader(`{"key":"enterprise","name_fa":"سازمانی","name_en":"Enterprise","modules":["inventory","finance"],"limits":{"seats":50},"reason":"Launch enterprise tier"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("status = %d, want 201", resp.StatusCode)
		}
		var body staff.PlanDTO
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Key != "enterprise" || !body.Active || body.Limits.Seats == nil || *body.Limits.Seats != 50 {
			t.Fatalf("unexpected created plan: %+v", body)
		}
		if len(store.audits) != 1 || store.audits[0].Action != iamaudit.ActionPlanCreated || store.audits[0].Reason != "Launch enterprise tier" {
			t.Fatalf("unexpected audit entries: %+v", store.audits)
		}
	})

	t.Run("create duplicate plan returns 409", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/staff/plans",
			strings.NewReader(`{"key":"enterprise","name_fa":"سازمانی","name_en":"Enterprise","modules":["inventory"],"limits":{},"reason":"Duplicate create"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusConflict {
			t.Fatalf("status = %d, want 409", resp.StatusCode)
		}
	})

	t.Run("update plan requires reason", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/staff/plans/enterprise",
			strings.NewReader(`{"name_fa":"سازمانی","name_en":"Enterprise Plus","modules":["inventory"],"limits":{},"reason":""}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
	})

	t.Run("update unknown plan returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/staff/plans/nonexistent",
			strings.NewReader(`{"name_fa":"X","name_en":"X","modules":["inventory"],"limits":{},"reason":"Update missing"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
	})

	t.Run("update plan succeeds and audits", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/staff/plans/enterprise",
			strings.NewReader(`{"name_fa":"سازمانی ویژه","name_en":"Enterprise Plus","modules":["inventory","finance","people"],"limits":{"seats":100},"reason":"Expand seats"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		var body staff.PlanDTO
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.NameEn != "Enterprise Plus" || len(body.Modules) != 3 || *body.Limits.Seats != 100 {
			t.Fatalf("unexpected updated plan: %+v", body)
		}
		lastAudit := store.audits[len(store.audits)-1]
		if lastAudit.Action != iamaudit.ActionPlanUpdated || lastAudit.Reason != "Expand seats" {
			t.Fatalf("unexpected audit: %+v", lastAudit)
		}
	})

	t.Run("retire plan requires reason", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/staff/plans/pro/retire",
			strings.NewReader(`{"reason":"ab"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
	})

	t.Run("retire plan keeps existing subscriptions", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/staff/plans/pro/retire",
			strings.NewReader(`{"reason":"Sunset legacy pro tier"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		var body staff.PlanDTO
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Active {
			t.Fatalf("expected retired plan active=false")
		}
		// Existing tenant subscription on "pro" remains intact and readable.
		tenantResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/staff/tenants/"+orgID.String(), nil))
		if err != nil {
			t.Fatal(err)
		}
		if tenantResp.StatusCode != http.StatusOK {
			t.Fatalf("tenant detail status = %d, want 200", tenantResp.StatusCode)
		}
		var detail staff.TenantDetailDTO
		if err := json.NewDecoder(tenantResp.Body).Decode(&detail); err != nil {
			t.Fatal(err)
		}
		if detail.Subscription.PlanKey != "pro" || detail.Subscription.Status != "active" {
			t.Fatalf("expected existing subscription preserved on retired plan, got %+v", detail.Subscription)
		}
	})

	t.Run("retire already retired plan returns 409", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/staff/plans/pro/retire",
			strings.NewReader(`{"reason":"Retire again"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusConflict {
			t.Fatalf("status = %d, want 409", resp.StatusCode)
		}
	})
}

func TestStaffTenantUsage(t *testing.T) {
	store := newMockStore()
	orgID := uuid.New()
	store.orgs[orgID] = provisioning.OrgRecord{OrgID: orgID, Name: "Fryto", Slug: "fryto"}
	usage := &mockUsageReader{
		proj: metering.UsageProjection{
			Seats:        4,
			ActiveItems:  120,
			Expenses:     35,
			StorageBytes: 2048,
			UpdatedAt:    time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC),
		},
		history: []metering.UsageHistoryPoint{
			{Date: "2026-12-01", Seats: 2, ActiveItems: 50, Expenses: 10, StorageBytes: 1024},
			{Date: "2026-12-02", Seats: 2, ActiveItems: 70, Expenses: 25, StorageBytes: 1024},
		},
	}

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.SetContext(staff.WithStaffSubject(c.Context(), "staff:ops-1"))
		return c.Next()
	})
	staff.Handler{Store: store, Usage: usage}.RegisterRoutes(app.Group("/api/v1/staff"))

	t.Run("returns current projection and daily series", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/tenants/"+orgID.String()+"/usage?from=2026-12-01&to=2026-12-07", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		var body staff.TenantUsageResponse
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.OrgID != orgID || body.Current.Seats != 4 || len(body.Series) != 2 || body.Series[1].Expenses != 25 {
			t.Fatalf("unexpected usage response: %+v", body)
		}
		if !usage.lastFrom.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("from = %v, want 2026-12-01", usage.lastFrom)
		}
		if !usage.lastTo.Equal(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("to = %v, want 2026-12-08 (exclusive end of 2026-12-07)", usage.lastTo)
		}
	})

	t.Run("invalid range returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/tenants/"+orgID.String()+"/usage?from=2026-12-07&to=2026-12-01", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
	})

	t.Run("unknown tenant returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/tenants/"+uuid.New().String()+"/usage", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
	})
}

func TestStaffPlansAndUsageAuth(t *testing.T) {
	key := generateTestRSAKey(t)
	auth := &staff.StaffAuthenticator{
		Verifier: &staff.StaticKeyVerifier{Key: &key.PublicKey},
		Issuer:   "https://auth.example.com",
		Audience: "falak-console",
	}
	store := newMockStore()
	orgID := uuid.New()
	store.orgs[orgID] = provisioning.OrgRecord{OrgID: orgID, Name: "Fryto", Slug: "fryto"}

	app := fiber.New()
	group := app.Group("/api/v1/staff", staff.StaffAuth(auth))
	staff.Handler{Store: store, Usage: &mockUsageReader{}, ReportSource: newMockReportSourceWriter()}.RegisterRoutes(group)

	nonStaffToken := signStaffToken(t, key, staff.StaffClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "tenant-user-1",
			Issuer:    "https://auth.example.com",
			Audience:  jwt.ClaimStrings{"falak-console"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
		RealmAccess: staff.RealmAccess{Roles: []string{"user"}},
	})
	tenantToken := signStaffToken(t, key, staff.StaffClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "tenant-user-2",
			Issuer:    "https://auth.example.com",
			Audience:  jwt.ClaimStrings{"falak-console"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
		RealmAccess: staff.RealmAccess{Roles: []string{"staff"}},
		Org:         orgID.String(),
	})

	cases := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/v1/staff/plans", `{"key":"x","name_fa":"x","name_en":"x","modules":[],"limits":{},"reason":"test"}`},
		{http.MethodPut, "/api/v1/staff/plans/free", `{"name_fa":"x","name_en":"x","modules":[],"limits":{},"reason":"test"}`},
		{http.MethodPost, "/api/v1/staff/plans/free/retire", `{"reason":"test"}`},
		{http.MethodGet, "/api/v1/staff/tenants/" + orgID.String() + "/usage", ""},
		{http.MethodPost, "/api/v1/staff/tenants/" + orgID.String() + "/domain", `{"reason":"test"}`},
		{http.MethodPut, "/api/v1/staff/tenants/" + orgID.String() + "/ledger/report-source", `{"report_source":"ledger"}`},
	}

	for _, tc := range cases {
		req403 := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req403.Header.Set("Authorization", "Bearer "+nonStaffToken)
		req403.Header.Set("Content-Type", "application/json")
		resp403, err := app.Test(req403)
		if err != nil {
			t.Fatal(err)
		}
		if resp403.StatusCode != http.StatusForbidden {
			t.Fatalf("%s %s non-staff status = %d, want 403", tc.method, tc.path, resp403.StatusCode)
		}

		req401 := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req401.Header.Set("Authorization", "Bearer "+tenantToken)
		req401.Header.Set("Content-Type", "application/json")
		resp401, err := app.Test(req401)
		if err != nil {
			t.Fatal(err)
		}
		if resp401.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s %s tenant-token status = %d, want 401", tc.method, tc.path, resp401.StatusCode)
		}
	}
}

type mockBrandingReader struct {
	records map[uuid.UUID]branding.Record
}

func (m mockBrandingReader) Get(ctx context.Context) (branding.Record, error) {
	// Return the single configured record if present.
	for _, rec := range m.records {
		return rec, nil
	}
	return branding.Record{}, nil
}

func TestListTenantsLimitStatusAndAlerts(t *testing.T) {
	store := newMockStore()
	orgID := uuid.New()
	store.orgs[orgID] = provisioning.OrgRecord{
		OrgID:         orgID,
		Name:          "Acme",
		Slug:          "acme",
		ProvisionedAt: time.Now().UTC(),
	}
	store.subscriptions[orgID] = entitlements.Subscription{
		OrgID:   orgID,
		PlanKey: "free",
		Status:  "active",
	}
	limit10 := int64(10)
	limit100 := int64(100)
	store.overrides[orgID] = entitlements.LimitOverrides{
		OrgID: orgID,
		Limits: entitlements.Limits{
			Seats:       &limit10,
			ActiveItems: &limit100,
		},
	}
	store.used = map[planlimits.Meter]int64{
		planlimits.MeterSeats:       8,   // 80% -> near
		planlimits.MeterActiveItems: 105, // 105% -> over
	}

	app := fiber.New()
	staff.Handler{Store: store}.RegisterRoutes(app.Group("/api/v1/staff"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/tenants", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body staff.TenantListResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(body.Items))
	}
	if body.Items[0].LimitStatus != "over" {
		t.Fatalf("limit_status = %q, want over", body.Items[0].LimitStatus)
	}
	if len(body.Items[0].LimitAlerts) != 2 {
		t.Fatalf("limit_alerts = %+v, want 2 alerts", body.Items[0].LimitAlerts)
	}
}

func TestTenantDetailIncludesBrandingSummary(t *testing.T) {
	store := newMockStore()
	orgID := uuid.New()
	store.orgs[orgID] = provisioning.OrgRecord{
		OrgID:         orgID,
		Name:          "Fryto",
		Slug:          "fryto",
		ProvisionedAt: time.Now().UTC(),
	}
	store.subscriptions[orgID] = entitlements.Subscription{
		OrgID:   orgID,
		PlanKey: "pro",
		Status:  "active",
	}
	display := "فرایتو"
	primary := "#B82132"
	logoKey := "logos/fryto.png"

	app := fiber.New()
	staff.Handler{
		Store: store,
		Branding: mockBrandingReader{
			records: map[uuid.UUID]branding.Record{
				orgID: {
					DisplayName:  &display,
					PrimaryColor: &primary,
					LogoKey:      &logoKey,
				},
			},
		},
	}.RegisterRoutes(app.Group("/api/v1/staff"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/tenants/"+orgID.String(), nil)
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
	if detail.Branding == nil || detail.Branding.Primary == nil || *detail.Branding.Primary != "#B82132" {
		t.Fatalf("branding = %+v, want primary #B82132", detail.Branding)
	}
	if detail.Branding.LogoURL == nil || *detail.Branding.LogoURL != "/api/v1/public/tenants/fryto/logo" {
		t.Fatalf("logo_url = %v, want /api/v1/public/tenants/fryto/logo", detail.Branding.LogoURL)
	}
}

type mockReportSourceWriter struct {
	sources map[uuid.UUID]string
}

func newMockReportSourceWriter() *mockReportSourceWriter {
	return &mockReportSourceWriter{sources: make(map[uuid.UUID]string)}
}

func (m *mockReportSourceWriter) SetReportSource(_ context.Context, orgID uuid.UUID, source string) (string, error) {
	m.sources[orgID] = source
	return source, nil
}

func TestStaffUpdateReportSource(t *testing.T) {
	orgID := uuid.New()
	store := newMockStore()
	store.orgs[orgID] = provisioning.OrgRecord{OrgID: orgID, Name: "Fryto", Slug: "fryto"}
	writer := newMockReportSourceWriter()

	app := fiber.New()
	staff.Handler{Store: store, ReportSource: writer}.RegisterRoutes(app.Group("/api/v1/staff"))

	t.Run("validates entries and ledger", func(t *testing.T) {
		for _, source := range []string{"ledger", "entries"} {
			body := `{"report_source":"` + source + `","reason":"parity test passed"}`
			req := httptest.NewRequest(http.MethodPut, "/api/v1/staff/tenants/"+orgID.String()+"/ledger/report-source", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("source=%s status = %d, want 200", source, resp.StatusCode)
			}
			var got staff.ReportSourceResponse
			if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if got.OrgID != orgID || got.ReportSource != source {
				t.Fatalf("got = %+v, want org=%s source=%s", got, orgID, source)
			}
			if writer.sources[orgID] != source {
				t.Fatalf("persisted source = %q, want %q", writer.sources[orgID], source)
			}
		}
		if len(store.audits) != 2 {
			t.Fatalf("audit entries = %d, want 2", len(store.audits))
		}
	})

	t.Run("rejects invalid report_source", func(t *testing.T) {
		for _, bad := range []string{"", "LEDGER", "other", "v2"} {
			req := httptest.NewRequest(http.MethodPut, "/api/v1/staff/tenants/"+orgID.String()+"/ledger/report-source", strings.NewReader(`{"report_source":"`+bad+`"}`))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("bad=%q status = %d, want 400", bad, resp.StatusCode)
			}
		}
	})

	t.Run("rejects unknown tenant", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/staff/tenants/"+uuid.NewString()+"/ledger/report-source", strings.NewReader(`{"report_source":"ledger"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
	})

	t.Run("503 when report source writer is nil", func(t *testing.T) {
		unconfigured := fiber.New()
		staff.Handler{Store: store}.RegisterRoutes(unconfigured.Group("/api/v1/staff"))
		req := httptest.NewRequest(http.MethodPut, "/api/v1/staff/tenants/"+orgID.String()+"/ledger/report-source", strings.NewReader(`{"report_source":"ledger"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := unconfigured.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", resp.StatusCode)
		}
	})
}
