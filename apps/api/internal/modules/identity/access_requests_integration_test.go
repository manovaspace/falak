package identity

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// newAccessRequestHarness seeds an owner, a site A manager and a site B manager
// and returns the harness with the organization context the store needs.
func newAccessRequestHarness(t *testing.T) (m3ReviewHarness, context.Context) {
	t.Helper()
	h := newM3ReviewHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	for _, sub := range []string{"owner-1", "mgr-a", "mgr-b", "requester-1"} {
		if err := h.store.TouchSubject(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	for _, input := range []CreateRoleAssignmentInput{
		{Subject: "owner-1", Role: string(RoleOwner), ActorSubject: "setup"},
		{Subject: "mgr-a", Role: string(RoleSiteManager), ScopeType: string(ScopeSite), ScopeID: h.locs.siteA.String(), ActorSubject: "setup"},
		{Subject: "mgr-b", Role: string(RoleSiteManager), ScopeType: string(ScopeSite), ScopeID: h.locs.siteB.String(), ActorSubject: "setup"},
	} {
		if _, err := h.store.CreateRoleAssignmentEntry(ctx, input); err != nil {
			t.Fatal(err)
		}
	}
	return h, ctx
}

// seedAccessRequest records a pending request for finance.entries.read, which
// the site manager role holds, at the given scope (nil means organization-wide).
func seedAccessRequest(t *testing.T, h m3ReviewHarness, ctx context.Context, scope *AssignmentScope) AccessRequest {
	t.Helper()
	req, err := h.store.CreateAccessRequest(ctx, AccessRequest{
		Subject:    "requester-1",
		Permission: string(PermFinanceEntriesRead),
		Scope:      scope,
		Note:       "needs read access",
	})
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func resolvePath(id uuid.UUID) string {
	return fmt.Sprintf("/api/v1/iam/access-requests/%s/resolve", id)
}

func resolveBody(decision, note string) map[string]string {
	return map[string]string{"decision": decision, "note": note}
}

func assertErrorCode(t *testing.T, resp *http.Response, status int, code apierr.Code) {
	t.Helper()
	m := decodeJSONMap(t, resp)
	if got, _ := m["statusCode"].(float64); int(got) != status {
		t.Fatalf("statusCode = %v, want %d; body = %v", m["statusCode"], status, m)
	}
	if got := m["error"]; got != string(code) {
		t.Fatalf("error = %v, want %s; body = %v", got, code, m)
	}
}

func TestAccessRequestResolveApproveDismissAndList(t *testing.T) {
	h, ctx := newAccessRequestHarness(t)
	siteScope := &AssignmentScope{Type: string(ScopeSite), ID: h.locs.siteA.String()}
	approved := seedAccessRequest(t, h, ctx, siteScope)
	dismissed := seedAccessRequest(t, h, ctx, nil)

	resp := h.do(t, http.MethodPost, resolvePath(approved.ID), "owner-1", resolveBody("approved", "ok for the audit"))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("approve status = %d", resp.StatusCode)
	}
	m := decodeJSONMap(t, resp)
	if m["status"] != "approved" || m["resolved_by"] != "owner-1" || m["resolved_at"] == nil {
		t.Fatalf("approve body = %v", m)
	}

	resp = h.do(t, http.MethodPost, resolvePath(dismissed.ID), "owner-1", resolveBody("dismissed", ""))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dismiss status = %d", resp.StatusCode)
	}
	if m := decodeJSONMap(t, resp); m["status"] != "dismissed" {
		t.Fatalf("dismiss body = %v", m)
	}

	var entries int
	if err := h.db.QueryRow(`SELECT count(*) FROM identity.iam_audit WHERE action = 'access.request_resolved' AND target_id = $1`, approved.ID.String()).Scan(&entries); err != nil {
		t.Fatal(err)
	}
	if entries != 1 {
		t.Fatalf("resolve audit rows = %d, want 1", entries)
	}

	list := decodeJSONMap(t, h.do(t, http.MethodGet, "/api/v1/iam/access-requests", "owner-1", nil))
	items, _ := list["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("list items = %d, want 2: %v", len(items), list)
	}
	statusByID := map[string]any{}
	for _, raw := range items {
		item := raw.(map[string]any)
		statusByID[item["id"].(string)] = item["status"]
	}
	if statusByID[approved.ID.String()] != "approved" || statusByID[dismissed.ID.String()] != "dismissed" {
		t.Fatalf("derived statuses = %v", statusByID)
	}

	pending := seedAccessRequest(t, h, ctx, siteScope)
	filtered := decodeJSONMap(t, h.do(t, http.MethodGet, "/api/v1/iam/access-requests?status=pending", "owner-1", nil))
	pendingItems, _ := filtered["items"].([]any)
	if len(pendingItems) != 1 || pendingItems[0].(map[string]any)["id"] != pending.ID.String() {
		t.Fatalf("pending filter = %v", filtered)
	}
	if resp := h.do(t, http.MethodGet, "/api/v1/iam/access-requests?status=bogus", "owner-1", nil); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("bogus status filter = %d, want 400", resp.StatusCode)
	}
}

func TestAccessRequestResolveDoubleResolveConflicts(t *testing.T) {
	h, ctx := newAccessRequestHarness(t)
	req := seedAccessRequest(t, h, ctx, nil)

	if resp := h.do(t, http.MethodPost, resolvePath(req.ID), "owner-1", resolveBody("approved", "")); resp.StatusCode != http.StatusOK {
		t.Fatalf("first resolve = %d", resp.StatusCode)
	}
	assertErrorCode(t, h.do(t, http.MethodPost, resolvePath(req.ID), "owner-1", resolveBody("dismissed", "")), http.StatusConflict, apierr.AccessRequestResolved)
}

func TestAccessRequestResolveConcurrentDecisionsRecordOnce(t *testing.T) {
	h, ctx := newAccessRequestHarness(t)
	req := seedAccessRequest(t, h, ctx, nil)

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, decision := range []string{"approved", "dismissed"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = h.store.ResolveAccessRequest(ctx, req.ID, decision, "", "owner-1")
		}()
	}
	wg.Wait()
	ok, conflicts := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrAccessRequestResolved):
			conflicts++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if ok != 1 || conflicts != 1 {
		t.Fatalf("ok = %d, conflicts = %d; want 1 and 1", ok, conflicts)
	}
}

func TestAccessRequestResolveOtherOrgAndUnknownAreNotFound(t *testing.T) {
	h, _ := newAccessRequestHarness(t)
	otherCtx := tenancy.WithOrg(context.Background(), uuid.MustParse("99999999-9999-9999-9999-999999999999"))
	foreign, err := h.store.CreateAccessRequest(otherCtx, AccessRequest{
		Subject:    "requester-1",
		Permission: string(PermFinanceEntriesRead),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertErrorCode(t, h.do(t, http.MethodPost, resolvePath(foreign.ID), "owner-1", resolveBody("approved", "")), http.StatusNotFound, apierr.AccessRequestNotFound)
	assertErrorCode(t, h.do(t, http.MethodPost, resolvePath(uuid.New()), "owner-1", resolveBody("approved", "")), http.StatusNotFound, apierr.AccessRequestNotFound)
}

func TestAccessRequestResolveScopeRules(t *testing.T) {
	h, ctx := newAccessRequestHarness(t)
	siteA := &AssignmentScope{Type: string(ScopeSite), ID: h.locs.siteA.String()}
	locA1 := &AssignmentScope{Type: string(ScopeLocation), ID: h.locs.locA1.String()}

	inScope := seedAccessRequest(t, h, ctx, siteA)
	if resp := h.do(t, http.MethodPost, resolvePath(inScope.ID), "mgr-a", resolveBody("approved", "")); resp.StatusCode != http.StatusOK {
		t.Fatalf("site manager on in-scope request = %d, want 200", resp.StatusCode)
	}

	locationInScope := seedAccessRequest(t, h, ctx, locA1)
	if resp := h.do(t, http.MethodPost, resolvePath(locationInScope.ID), "mgr-a", resolveBody("dismissed", "")); resp.StatusCode != http.StatusOK {
		t.Fatalf("site manager on location inside its site = %d, want 200", resp.StatusCode)
	}

	outOfScope := seedAccessRequest(t, h, ctx, siteA)
	assert403FixableBy(t, h.do(t, http.MethodPost, resolvePath(outOfScope.ID), "mgr-b", resolveBody("approved", "")), "site B manager on site A request")

	orgWide := seedAccessRequest(t, h, ctx, nil)
	assert403FixableBy(t, h.do(t, http.MethodPost, resolvePath(orgWide.ID), "mgr-a", resolveBody("approved", "")), "site manager on org-wide request")
}

func TestAccessRequestResolveRejectsBadBody(t *testing.T) {
	h, ctx := newAccessRequestHarness(t)
	req := seedAccessRequest(t, h, ctx, nil)

	assertErrorCode(t, h.do(t, http.MethodPost, resolvePath(req.ID), "owner-1", resolveBody("pending", "")), http.StatusBadRequest, apierr.InvalidDecision)
	tooLong := strings.Repeat("ر", maxAccessRequestNoteRunes+1)
	assertErrorCode(t, h.do(t, http.MethodPost, resolvePath(req.ID), "owner-1", resolveBody("approved", tooLong)), http.StatusBadRequest, apierr.InvalidReason)

	// Rejected bodies record nothing, so the request is still resolvable.
	if resp := h.do(t, http.MethodPost, resolvePath(req.ID), "owner-1", resolveBody("approved", "")); resp.StatusCode != http.StatusOK {
		t.Fatalf("resolve after rejected bodies = %d", resp.StatusCode)
	}
}
