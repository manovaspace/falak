package staff_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
)

const testUserID = "11111111-1111-4111-8111-111111111111"

func userJSON(id string) map[string]any {
	return map[string]any{
		"id": id, "email": "ali@example.com", "display_name": "Ali", "status": "active",
		"email_verified": true, "has_password": true, "created_at": "2026-11-01T00:00:00Z",
		"membership_count": 1,
	}
}

func TestListUsersForwardsFiltersAndDefaultPageSize(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusOK, map[string]any{"users": []any{userJSON(testUserID)}, "next_page_token": "next-1"}
	}

	status, _, body := h.do(t, http.MethodGet, "/api/v1/staff/users?q=+ali+&status=active&page_token=tok-1", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, body %v", status, body)
	}
	if body["next_page_token"] != "next-1" {
		t.Fatalf("next_page_token = %v", body["next_page_token"])
	}
	call := h.gateway.last()
	if call.Method != http.MethodGet || call.Path != "/api/v1/staff/users" {
		t.Fatalf("gateway call = %s %s", call.Method, call.Path)
	}
	if got := call.Query.Get("q"); got != "ali" {
		t.Fatalf("q = %q, want trimmed ali", got)
	}
	if got := call.Query.Get("status"); got != "active" {
		t.Fatalf("status = %q", got)
	}
	if got := call.Query.Get("page_token"); got != "tok-1" {
		t.Fatalf("page_token = %q", got)
	}
	if got := call.Query.Get("page_size"); got != "25" {
		t.Fatalf("page_size = %q, want default 25", got)
	}
	if got := call.Header.Get("Authorization"); got != "Bearer "+testStaffToken {
		t.Fatalf("Authorization = %q", got)
	}
	if got := call.Header.Get("X-Caller-Secret"); got != "" {
		t.Fatalf("caller header leaked to the gateway: %q", got)
	}
}

func TestListUsersRefusesBadFilters(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	cases := map[string]struct {
		path string
		code string
	}{
		"status":    {"/api/v1/staff/users?status=trial", "invalid_filter"},
		"page_size": {"/api/v1/staff/users?page_size=0", "invalid_pagination"},
		"too big":   {"/api/v1/staff/users?page_size=101", "invalid_pagination"},
		"not int":   {"/api/v1/staff/users?page_size=ten", "invalid_pagination"},
		"query":     {"/api/v1/staff/users?q=" + strings.Repeat("a", 201), "invalid_filter"},
	}
	for name, tc := range cases {
		before := h.gateway.callCount()
		status, _, body := h.do(t, http.MethodGet, tc.path, nil)
		if status != http.StatusBadRequest || body["error"] != tc.code {
			t.Fatalf("%s: status %d body %v", name, status, body)
		}
		if h.gateway.callCount() != before {
			t.Fatalf("%s: refused request reached the gateway", name)
		}
	}
}

func TestUserReadFailuresMapToUserCodes(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusNotFound, map[string]any{"error": "account not found"}
	}
	status, _, body := h.do(t, http.MethodGet, "/api/v1/staff/users/"+testUserID, nil)
	if status != http.StatusNotFound || body["error"] != "user_not_found" {
		t.Fatalf("404 with error: status %d body %v", status, body)
	}

	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusNotFound, "not found"
	}
	status, _, body = h.do(t, http.MethodGet, "/api/v1/staff/users/"+testUserID, nil)
	if status != http.StatusServiceUnavailable || body["error"] != "service_unavailable" {
		t.Fatalf("404 without JSON error: status %d body %v", status, body)
	}

	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusForbidden, map[string]any{"error": "forbidden"}
	}
	status, _, body = h.do(t, http.MethodGet, "/api/v1/staff/users", nil)
	if status != http.StatusForbidden || body["error"] != "forbidden" {
		t.Fatalf("403: status %d body %v", status, body)
	}
}

func TestGetUserJoinsMembershipsToTenantRecords(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	known := h.orgID
	unknown := uuid.New().String()
	h.store.orgs[known] = provisioning.OrgRecord{OrgID: known, Name: "Fryto", Slug: "fryto", ProvisionedAt: time.Now()}
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusOK, map[string]any{
			"user": userJSON(testUserID),
			"memberships": []any{
				map[string]any{"org_id": known.String(), "org_name": "Gateway name", "org_slug": "gw", "org_status": "active", "role": "owner", "status": "active", "joined_at": "2026-11-02T00:00:00Z"},
				map[string]any{"org_id": unknown, "org_name": "", "org_slug": "", "org_status": "active", "role": "member", "status": "active", "joined_at": "2026-11-03T00:00:00Z"},
			},
		}
	}

	status, headers, body := h.do(t, http.MethodGet, "/api/v1/staff/users/"+testUserID, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, body %v", status, body)
	}
	if got := headers.Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	memberships, ok := body["memberships"].([]any)
	if !ok || len(memberships) != 2 {
		t.Fatalf("memberships = %v", body["memberships"])
	}
	first := memberships[0].(map[string]any)
	if first["org_name"] != "Fryto" || first["org_slug"] != "fryto" {
		t.Fatalf("known org not joined: %v", first)
	}
	second := memberships[1].(map[string]any)
	if second["org_name"] != unknown || second["org_slug"] != "" {
		t.Fatalf("unknown org must keep its id: %v", second)
	}
	if h.gateway.last().Path != "/api/v1/staff/users/"+testUserID {
		t.Fatalf("gateway path = %s", h.gateway.last().Path)
	}
}

func TestGetUserRefusesInvalidID(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	before := h.gateway.callCount()
	status, _, body := h.do(t, http.MethodGet, "/api/v1/staff/users/not-a-uuid", nil)
	if status != http.StatusBadRequest || body["error"] != "invalid_id" {
		t.Fatalf("status %d body %v", status, body)
	}
	if h.gateway.callCount() != before {
		t.Fatal("invalid id reached the gateway")
	}
}

func TestDisableUserSendsTrimmedReason(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	h.gateway.respond = func(call gatewayCall) (int, any) {
		user := userJSON(testUserID)
		user["status"] = "disabled"
		user["disabled_reason"] = "Left the company"
		return http.StatusOK, user
	}

	status, headers, body := h.do(t, http.MethodPost, "/api/v1/staff/users/"+testUserID+"/disable", map[string]any{"reason": "  Left the company  "})
	if status != http.StatusOK {
		t.Fatalf("status = %d, body %v", status, body)
	}
	if got := headers.Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if body["status"] != "disabled" {
		t.Fatalf("status field = %v", body["status"])
	}
	call := h.gateway.last()
	if call.Method != http.MethodPost || call.Path != "/api/v1/staff/users/"+testUserID+"/disable" {
		t.Fatalf("gateway call = %s %s", call.Method, call.Path)
	}
	if got := call.Body["reason"]; got != "Left the company" {
		t.Fatalf("reason = %v, want trimmed", got)
	}
}

func TestEnableUserCallsEnableRoute(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusOK, userJSON(testUserID)
	}
	status, _, body := h.do(t, http.MethodPost, "/api/v1/staff/users/"+testUserID+"/enable", map[string]any{"reason": "Back from leave"})
	if status != http.StatusOK {
		t.Fatalf("status = %d, body %v", status, body)
	}
	if h.gateway.last().Path != "/api/v1/staff/users/"+testUserID+"/enable" {
		t.Fatalf("gateway path = %s", h.gateway.last().Path)
	}
}

func TestUserStateChangeRefusesBadReasonWithoutGateway(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	cases := map[string]struct {
		reason string
		code   string
	}{
		"short":  {"ab", "reason_required"},
		"blank":  {"   ", "reason_required"},
		"tooBig": {strings.Repeat("r", 501), "invalid_reason"},
	}
	for name, tc := range cases {
		before := h.gateway.callCount()
		status, _, body := h.do(t, http.MethodPost, "/api/v1/staff/users/"+testUserID+"/disable", map[string]any{"reason": tc.reason})
		if status != http.StatusBadRequest || body["error"] != tc.code {
			t.Fatalf("%s: status %d body %v", name, status, body)
		}
		if h.gateway.callCount() != before {
			t.Fatalf("%s: refused write reached the gateway", name)
		}
	}
}

func TestUserStateChangeConflictsMapToUserStateConflict(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	for _, upstream := range []int{http.StatusConflict, http.StatusBadRequest} {
		h.gateway.respond = func(call gatewayCall) (int, any) {
			return upstream, map[string]any{"error": "account is pending sign-up"}
		}
		status, _, body := h.do(t, http.MethodPost, "/api/v1/staff/users/"+testUserID+"/disable", map[string]any{"reason": "Duplicate account"})
		if status != http.StatusConflict || body["error"] != "user_state_conflict" {
			t.Fatalf("upstream %d: status %d body %v", upstream, status, body)
		}
		if body["message"] != "account is pending sign-up" {
			t.Fatalf("upstream %d: message %v", upstream, body["message"])
		}
	}
}

func TestUserStateChangeNotFoundMapsToUserNotFound(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusNotFound, map[string]any{"error": "account not found"}
	}
	status, _, body := h.do(t, http.MethodPost, "/api/v1/staff/users/"+testUserID+"/enable", map[string]any{"reason": "Back from leave"})
	if status != http.StatusNotFound || body["error"] != "user_not_found" {
		t.Fatalf("status %d body %v", status, body)
	}
}

func TestListUserEventsFiltersByUser(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusOK, map[string]any{
			"events": []any{map[string]any{
				"id": 7, "occurred_at": "2026-11-20T10:00:00Z", "action": "user.disabled",
				"actor_kind": "staff", "actor_id": "staff-1", "subject_user_id": testUserID,
				"reason": "Left the company", "details": map[string]any{"state": "disabled"},
			}},
			"next_page_token": "",
		}
	}
	status, _, body := h.do(t, http.MethodGet, "/api/v1/staff/users/"+testUserID+"/events?page_size=10", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, body %v", status, body)
	}
	events, ok := body["events"].([]any)
	if !ok || len(events) != 1 {
		t.Fatalf("events = %v", body["events"])
	}
	call := h.gateway.last()
	if call.Path != "/api/v1/staff/audit-events" {
		t.Fatalf("gateway path = %s", call.Path)
	}
	if got := call.Query.Get("user_id"); got != testUserID {
		t.Fatalf("user_id = %q", got)
	}
	if got := call.Query.Get("page_size"); got != "10" {
		t.Fatalf("page_size = %q", got)
	}
}

func TestListUserEventsRefusesBadPageSize(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	before := h.gateway.callCount()
	status, _, body := h.do(t, http.MethodGet, "/api/v1/staff/users/"+testUserID+"/events?page_size=500", nil)
	if status != http.StatusBadRequest || body["error"] != "invalid_pagination" {
		t.Fatalf("status %d body %v", status, body)
	}
	if h.gateway.callCount() != before {
		t.Fatal("refused request reached the gateway")
	}
}
