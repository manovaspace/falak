package staff_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
)

// tenantListBody is the decoded GET /staff/tenants response.
type tenantListBody struct {
	Items []staff.TenantSummaryDTO `json:"items"`
	Total int64                    `json:"total"`
}

// addTenantOrg registers an organization in the fake store. A nil subscription
// means the organization has no subscription row.
func addTenantOrg(store *mockStore, name string, sub *entitlements.Subscription) uuid.UUID {
	id := uuid.New()
	store.orgs[id] = provisioning.OrgRecord{
		OrgID:         id,
		Name:          name,
		Slug:          name,
		ProvisionedAt: time.Now().Add(-48 * time.Hour),
	}
	if sub != nil {
		sub.OrgID = id
		store.subscriptions[id] = *sub
	}
	return id
}

func subscription(plan, status string, endsAt *time.Time) *entitlements.Subscription {
	return &entitlements.Subscription{
		PlanKey:   plan,
		Status:    status,
		StartedAt: time.Now().Add(-72 * time.Hour),
		EndsAt:    endsAt,
	}
}

func getTenantList(t *testing.T, app *fiber.App, query string) (int, []byte, tenantListBody) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/tenants"+query, nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var body tenantListBody
	if resp.StatusCode == http.StatusOK {
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("decode tenant list: %v", err)
		}
	}
	return resp.StatusCode, raw, body
}

func itemIDs(items []staff.TenantSummaryDTO) map[uuid.UUID]bool {
	ids := make(map[uuid.UUID]bool, len(items))
	for _, item := range items {
		ids[item.OrgID] = true
	}
	return ids
}

func TestListTenantsStatusSuspendedCountsFilteredMatches(t *testing.T) {
	store := newMockStore()
	app := setupTestApp(store, &mockAuditReader{})
	addTenantOrg(store, "alpha", subscription("free", "active", nil))
	suspended := addTenantOrg(store, "beta", subscription("free", "suspended", nil))
	addTenantOrg(store, "gamma", subscription("pro", "trial", nil))

	status, _, body := getTenantList(t, app, "?status=suspended")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if len(body.Items) != 1 || body.Items[0].OrgID != suspended {
		t.Fatalf("items = %+v, want only the suspended organization", body.Items)
	}
	if body.Total != 1 {
		t.Fatalf("total = %d, want 1", body.Total)
	}
	if body.Items[0].State != "suspended" {
		t.Fatalf("state = %q, want suspended", body.Items[0].State)
	}
}

func TestListTenantsStatusExpiredUsesEffectiveState(t *testing.T) {
	store := newMockStore()
	app := setupTestApp(store, &mockAuditReader{})
	past := time.Now().Add(-24 * time.Hour)
	future := time.Now().Add(24 * time.Hour)
	expired := addTenantOrg(store, "expired-org", subscription("pro", "active", &past))
	addTenantOrg(store, "running-org", subscription("pro", "active", &future))

	status, _, body := getTenantList(t, app, "?status=expired")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if len(body.Items) != 1 || body.Items[0].OrgID != expired {
		t.Fatalf("items = %+v, want only the organization whose end date passed", body.Items)
	}
	if body.Total != 1 {
		t.Fatalf("total = %d, want 1", body.Total)
	}
	item := body.Items[0]
	if item.State != "expired" || item.Status != "active" {
		t.Fatalf("state = %q status = %q, want expired with stored status active", item.State, item.Status)
	}
	if item.EndsAt == nil {
		t.Fatal("ends_at is nil, want the subscription end date")
	}
}

func TestListTenantsStatusActiveIncludesOrgWithoutSubscription(t *testing.T) {
	store := newMockStore()
	app := setupTestApp(store, &mockAuditReader{})
	bare := addTenantOrg(store, "bare-org", nil)
	suspended := addTenantOrg(store, "suspended-org", subscription("free", "suspended", nil))
	active := addTenantOrg(store, "active-org", subscription("pro", "active", nil))

	status, _, body := getTenantList(t, app, "?status=active")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	ids := itemIDs(body.Items)
	if !ids[bare] || !ids[active] || ids[suspended] {
		t.Fatalf("items = %v, want bare and active organizations only", ids)
	}
	if body.Total != 2 {
		t.Fatalf("total = %d, want 2", body.Total)
	}
}

func TestListTenantsPlanFilterExcludesOrgWithoutSubscription(t *testing.T) {
	store := newMockStore()
	app := setupTestApp(store, &mockAuditReader{})
	addTenantOrg(store, "bare-org", nil)
	pro := addTenantOrg(store, "pro-org", subscription("pro", "active", nil))

	status, _, body := getTenantList(t, app, "?plan=pro")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if len(body.Items) != 1 || body.Items[0].OrgID != pro || body.Total != 1 {
		t.Fatalf("items = %+v total = %d, want only the pro organization", body.Items, body.Total)
	}
}

func TestListTenantsOrgWithoutSubscriptionIsActiveWithEmptyPlan(t *testing.T) {
	store := newMockStore()
	app := setupTestApp(store, &mockAuditReader{})
	bare := addTenantOrg(store, "bare-org", nil)

	status, raw, body := getTenantList(t, app, "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if len(body.Items) != 1 || body.Items[0].OrgID != bare {
		t.Fatalf("items = %+v, want the organization without a subscription", body.Items)
	}
	item := body.Items[0]
	if item.State != "active" {
		t.Fatalf("state = %q, want active", item.State)
	}
	if item.PlanKey != "" || item.PlanNameFA != "" || item.PlanNameEN != "" || item.Status != "" {
		t.Fatalf("plan and status = %+v, want empty strings", item)
	}
	if item.EndsAt != nil {
		t.Fatal("ends_at is set, want nil")
	}
	var wire struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	if v, ok := wire.Items[0]["ends_at"]; !ok || v != nil {
		t.Fatalf("ends_at in JSON = %v (present %v), want null", v, ok)
	}
}

func TestListTenantsRejectsUnknownStatus(t *testing.T) {
	store := newMockStore()
	app := setupTestApp(store, &mockAuditReader{})
	addTenantOrg(store, "alpha", subscription("free", "active", nil))

	status, raw, _ := getTenantList(t, app, "?status=paused")
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", status)
	}
	var problem struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &problem); err != nil {
		t.Fatal(err)
	}
	if problem.Error != "invalid_filter" {
		t.Fatalf("error = %q, want invalid_filter", problem.Error)
	}
	if len(store.orgFilters) != 0 {
		t.Fatal("provisioning was asked for organizations after an invalid status")
	}
}

func TestListTenantsEmptyIDSetReturnsNothingWithoutListingAll(t *testing.T) {
	store := newMockStore()
	app := setupTestApp(store, &mockAuditReader{})
	addTenantOrg(store, "alpha", subscription("free", "active", nil))
	addTenantOrg(store, "beta", subscription("pro", "active", nil))

	for _, query := range []string{"?status=expired", "?plan=unknown-plan"} {
		status, _, body := getTenantList(t, app, query)
		if status != http.StatusOK {
			t.Fatalf("%s: status = %d, want 200", query, status)
		}
		if len(body.Items) != 0 || body.Total != 0 {
			t.Fatalf("%s: items = %d total = %d, want 0 and 0", query, len(body.Items), body.Total)
		}
	}
	if len(store.orgFilters) != 2 {
		t.Fatalf("ListOrgs calls = %d, want 2", len(store.orgFilters))
	}
	for _, filter := range store.orgFilters {
		if !filter.FilterOnly || len(filter.OnlyIDs) != 0 {
			t.Fatalf("filter = %+v, want an empty only-set, never all organizations", filter)
		}
	}
}

func TestListTenantsFilteredPageIsFullWhenMatchesAreOnLaterPages(t *testing.T) {
	store := newMockStore()
	app := setupTestApp(store, &mockAuditReader{})
	addTenantOrg(store, "one", subscription("free", "suspended", nil))
	addTenantOrg(store, "two", subscription("free", "active", nil))
	addTenantOrg(store, "three", subscription("free", "suspended", nil))

	status, _, body := getTenantList(t, app, "?status=suspended&page=2&page_size=1")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if len(body.Items) != 1 {
		t.Fatalf("items = %d, want 1 on the second page", len(body.Items))
	}
	if body.Items[0].State != "suspended" {
		t.Fatalf("state = %q, want suspended", body.Items[0].State)
	}
	if body.Total != 2 {
		t.Fatalf("total = %d, want 2", body.Total)
	}
}
