package parties

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func decodeRawPartyMap(t *testing.T, res *http.Response) map[string]json.RawMessage {
	t.Helper()
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode JSON map (%s): %v", raw, err)
	}
	return out
}

func assertPartyAllowedActions(t *testing.T, m map[string]json.RawMessage) []string {
	t.Helper()
	raw, ok := m["allowed_actions"]
	if !ok {
		t.Fatalf("party response missing allowed_actions key: %v", m)
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "null" || !strings.HasPrefix(trimmed, "[") {
		t.Fatalf("party allowed_actions must serialize as JSON array (never null), got %s", trimmed)
	}
	var actions []string
	if err := json.Unmarshal(raw, &actions); err != nil {
		t.Fatalf("unmarshal allowed_actions (%s): %v", trimmed, err)
	}
	return actions
}

func TestPartyAllowedActionsPerRole(t *testing.T) {
	h := newPartyTestHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteStore := structure.NewPostgresStore(h.db)
	siteA, err := siteStore.DefaultSite(orgCtx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}

	if err := h.access.CreateRoleDefinition(orgCtx, identity.RoleDefinition{
		Key:         "party_reader",
		Name:        "Party Reader",
		Permissions: []authorization.Permission{identity.PermPartiesRead},
	}, "setup"); err != nil {
		t.Fatal(err)
	}
	if err := h.access.CreateRoleDefinition(orgCtx, identity.RoleDefinition{
		Key:  "party_pd_only",
		Name: "Party Payment Details Only",
		Permissions: []authorization.Permission{
			identity.PermPartiesRead,
			identity.PermPartiesPaymentDetailsManage,
		},
	}, "setup"); err != nil {
		t.Fatal(err)
	}

	for _, assign := range []struct {
		subject, role, scopeType, scopeID string
	}{
		{"pa-owner", string(identity.RoleOwner), "", ""},
		{"pa-admin", string(identity.RoleAdmin), "", ""},
		{"pa-site-mgr", string(identity.RoleSiteManager), string(identity.ScopeSite), siteA.ID.String()},
		{"pa-accountant", string(identity.RoleAccountant), "", ""},
		{"pa-cashier", string(identity.RoleCashier), string(identity.ScopeSite), siteA.ID.String()},
		{"pa-supervisor", string(identity.RoleSupervisor), string(identity.ScopeSite), siteA.ID.String()},
		{"pa-staff", string(identity.RoleStaff), "", ""},
		{"pa-reader", "party_reader", "", ""},
		{"pa-pd-only", "party_pd_only", "", ""},
	} {
		if err := h.access.TouchSubject(orgCtx, assign.subject); err != nil {
			t.Fatal(err)
		}
		if _, err := h.access.CreateRoleAssignmentEntry(orgCtx, identity.CreateRoleAssignmentInput{
			Subject:      assign.subject,
			Role:         assign.role,
			ScopeType:    assign.scopeType,
			ScopeID:      assign.scopeID,
			ActorSubject: "setup",
		}); err != nil {
			t.Fatal(err)
		}
	}

	tokens := map[string]string{
		"owner":        h.token(t, testutil.OrgID, "pa-owner"),
		"admin":        h.token(t, testutil.OrgID, "pa-admin"),
		"site_manager": h.token(t, testutil.OrgID, "pa-site-mgr"),
		"accountant":   h.token(t, testutil.OrgID, "pa-accountant"),
		"cashier":      h.token(t, testutil.OrgID, "pa-cashier"),
		"supervisor":   h.token(t, testutil.OrgID, "pa-supervisor"),
		"staff":        h.token(t, testutil.OrgID, "pa-staff"),
		"reader":       h.token(t, testutil.OrgID, "pa-reader"),
		"pd_only":      h.token(t, testutil.OrgID, "pa-pd-only"),
	}

	roleExpectations := []struct {
		role        string
		canRead     bool
		wantActions []string
	}{
		{role: "owner", canRead: true, wantActions: []string{"edit", "link", "manage_payment_details", "merge"}},
		{role: "admin", canRead: true, wantActions: []string{"edit", "link", "manage_payment_details", "merge"}},
		{role: "site_manager", canRead: true, wantActions: []string{"edit", "link"}},
		{role: "reader", canRead: true, wantActions: []string{}},
		{role: "pd_only", canRead: true, wantActions: []string{"manage_payment_details"}},
		{role: "accountant", canRead: false},
		{role: "cashier", canRead: false},
		{role: "supervisor", canRead: false},
		{role: "staff", canRead: false},
	}

	for _, tc := range roleExpectations {
		t.Run("role_"+tc.role, func(t *testing.T) {
			target, err := h.store.CreateParty(orgCtx, CreatePartyInput{
				Kind: KindPerson, DisplayName: "Target " + tc.role, ActorSubject: "setup",
			})
			if err != nil {
				t.Fatal(err)
			}
			dupSource, err := h.store.CreateParty(orgCtx, CreatePartyInput{
				Kind: KindPerson, DisplayName: "Dup " + tc.role, ActorSubject: "setup",
			})
			if err != nil {
				t.Fatal(err)
			}

			tok := tokens[tc.role]
			getRes := h.do(t, http.MethodGet, "/api/v1/parties/"+target.ID.String(), tok, nil)
			if !tc.canRead {
				_ = getRes.Body.Close()
				if getRes.StatusCode != http.StatusForbidden {
					t.Fatalf("%s GET party = %d, want 403", tc.role, getRes.StatusCode)
				}
				return
			}
			got := assertPartyAllowedActions(t, decodeRawPartyMap(t, getRes))
			slices.Sort(got)
			want := append([]string(nil), tc.wantActions...)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Fatalf("%s GET party allowed_actions = %v, want %v", tc.role, got, want)
			}

			// List parity check.
			listRes := h.do(t, http.MethodGet, "/api/v1/parties?page_size=200", tok, nil)
			listMap := decodeRawPartyMap(t, listRes)
			var items []map[string]json.RawMessage
			_ = json.Unmarshal(listMap["items"], &items)
			for _, it := range items {
				var id string
				_ = json.Unmarshal(it["id"], &id)
				if id == target.ID.String() {
					la := assertPartyAllowedActions(t, it)
					slices.Sort(la)
					if !slices.Equal(la, want) {
						t.Fatalf("%s list party allowed_actions = %v, want %v", tc.role, la, want)
					}
				}
			}

			// Test edit.
			ver := target.Version
			editRes := h.do(t, http.MethodPatch, "/api/v1/parties/"+target.ID.String(), tok, map[string]any{
				"expected_version": ver,
				"display_name":     "Updated " + tc.role,
			})
			_ = editRes.Body.Close()
			if slices.Contains(got, "edit") != (editRes.StatusCode == http.StatusOK) {
				t.Fatalf("%s PATCH party = %d vs allowed=%v", tc.role, editRes.StatusCode, got)
			}

			// Test manage_payment_details.
			pdRes := h.do(t, http.MethodPost, "/api/v1/parties/"+target.ID.String()+"/payment-details", tok, map[string]any{
				"kind":  "card",
				"value": "6037991122334455",
			})
			_ = pdRes.Body.Close()
			if slices.Contains(got, "manage_payment_details") != (pdRes.StatusCode == http.StatusCreated) {
				t.Fatalf("%s POST payment-details = %d vs allowed=%v", tc.role, pdRes.StatusCode, got)
			}

			// Test link.
			linkRes := h.do(t, http.MethodPost, "/api/v1/parties/"+target.ID.String()+"/link", tok, map[string]any{
				"subject": "sub-" + tc.role + "-" + uuid.NewString()[:8],
			})
			_ = linkRes.Body.Close()
			if slices.Contains(got, "link") != (linkRes.StatusCode == http.StatusOK) {
				t.Fatalf("%s POST link = %d vs allowed=%v", tc.role, linkRes.StatusCode, got)
			}

			// Once linked, "link" is no longer in allowed_actions and linking with a new subject is refused (409/403).
			afterLinkRes := h.do(t, http.MethodGet, "/api/v1/parties/"+target.ID.String(), tok, nil)
			afterLinkActions := assertPartyAllowedActions(t, decodeRawPartyMap(t, afterLinkRes))
			if slices.Contains(got, "link") && slices.Contains(afterLinkActions, "link") {
				t.Fatalf("already-linked party still listed 'link': %v", afterLinkActions)
			}

			// Test merge.
			mergeRes := h.do(t, http.MethodPost, "/api/v1/parties/"+target.ID.String()+"/merge", tok, map[string]any{
				"source_party_id": dupSource.ID.String(),
			})
			_ = mergeRes.Body.Close()
			if slices.Contains(got, "merge") != (mergeRes.StatusCode == http.StatusOK) {
				t.Fatalf("%s POST merge = %d vs allowed=%v", tc.role, mergeRes.StatusCode, got)
			}
		})
	}
}
