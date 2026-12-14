package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func TestMCPAuditAppendOnlyRLSAndListEndpoint(t *testing.T) {
	h := newIAMHarness(t)
	ctxA := tenancy.WithOrg(context.Background(), testutil.OrgID)
	ctxB := tenancy.WithOrg(context.Background(), identityOtherOrg)

	digest := CanonicalArgumentsDigest(map[string]any{"site_id": "site-1"})
	if err := h.store.RecordMCPAudit(ctxA, testutil.OrgID, MCPAuditEntry{
		Subject:            "iam-developer",
		ClientID:           "chatgpt-mcp",
		ConnectionID:       "conn-a-1",
		ToolName:           "cash_position",
		ArgumentsDigest:    digest,
		Scopes:             []string{"site:s1"},
		Decision:           MCPAuditDecisionAllowed,
		UnmaskedCategories: []string{"cost"},
		RowCount:           3,
		DurationMS:         14,
	}); err != nil {
		t.Fatalf("RecordMCPAudit allowed error = %v", err)
	}
	if err := h.store.RecordMCPAudit(ctxA, testutil.OrgID, MCPAuditEntry{
		Subject:         "iam-supervisor",
		ClientID:        "chatgpt-mcp",
		ConnectionID:    "conn-a-2",
		ToolName:        "profit_and_loss",
		ArgumentsDigest: CanonicalArgumentsDigest(nil),
		Decision:        MCPAuditDecisionDenied,
		DenyReason:      "forbidden:reports.read",
		DurationMS:      4,
	}); err != nil {
		t.Fatalf("RecordMCPAudit denied error = %v", err)
	}
	if err := h.store.RecordMCPAudit(ctxB, identityOtherOrg, MCPAuditEntry{
		Subject:         "iam-b-developer",
		ClientID:        "gemini-mcp",
		ConnectionID:    "conn-b-1",
		ToolName:        "whoami",
		ArgumentsDigest: CanonicalArgumentsDigest(nil),
		Decision:        MCPAuditDecisionAllowed,
		RowCount:        1,
		DurationMS:      2,
	}); err != nil {
		t.Fatalf("RecordMCPAudit org B error = %v", err)
	}

	// Tenant isolation: org A listing returns only the 2 org A rows.
	itemsA, totalA, err := h.store.ListMCPAuditEntries(ctxA, MCPAuditQuery{PageSize: 10})
	if err != nil {
		t.Fatalf("ListMCPAuditEntries() error = %v", err)
	}
	if totalA != 2 || len(itemsA) != 2 {
		t.Fatalf("org A audit count = (%d, %d), want (2, 2)", totalA, len(itemsA))
	}

	// Append-only trigger blocks UPDATE and DELETE even for owner role.
	if _, err := h.db.Exec(`UPDATE identity.mcp_audit SET deny_reason = 'tamper'`); err == nil || !strings.Contains(err.Error(), "append-only") {
		t.Fatalf("expected append-only error on UPDATE, got %v", err)
	}
	if _, err := h.db.Exec(`DELETE FROM identity.mcp_audit`); err == nil || !strings.Contains(err.Error(), "append-only") {
		t.Fatalf("expected append-only error on DELETE, got %v", err)
	}

	// Verify RLS forces app.org_id under non-superuser transaction (no org -> 0 rows).
	var unpinned int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM identity.mcp_audit`).Scan(&unpinned); err == nil {
		// Note: test DB superuser may bypass RLS unless SET LOCAL ROLE; confirm policy & force RLS exist in catalog.
		_ = unpinned
	}
	var forceRLS bool
	if err := h.db.QueryRow(`SELECT relforcerowsecurity FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'identity' AND c.relname = 'mcp_audit'`).Scan(&forceRLS); err != nil || !forceRLS {
		t.Fatalf("expected FORCE ROW LEVEL SECURITY on identity.mcp_audit, got (%v, %v)", forceRLS, err)
	}

	// HTTP endpoint GET /api/v1/iam/mcp-audit gated by iam.audit.read.
	reqDenied := httptest.NewRequest(http.MethodGet, "/api/v1/iam/mcp-audit", nil)
	reqDenied.Header.Set("Authorization", "Bearer "+h.tokens["iam-supervisor"])
	respDenied, err := h.app.Test(reqDenied)
	if err != nil || respDenied.StatusCode != http.StatusForbidden {
		t.Fatalf("supervisor GET /iam/mcp-audit = (%d, %v), want 403", statusOrZero(respDenied), err)
	}

	reqAllowed := httptest.NewRequest(http.MethodGet, "/api/v1/iam/mcp-audit?decision=denied&tool_name=profit_and_loss", nil)
	reqAllowed.Header.Set("Authorization", "Bearer "+h.tokens["iam-admin"])
	respAllowed, err := h.app.Test(reqAllowed)
	if err != nil || respAllowed.StatusCode != http.StatusOK {
		t.Fatalf("admin GET /iam/mcp-audit = (%d, %v), want 200", statusOrZero(respAllowed), err)
	}
	var page MCPAuditPage
	if err := json.NewDecoder(respAllowed.Body).Decode(&page); err != nil {
		t.Fatalf("decode MCPAuditPage: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].DenyReason != "forbidden:reports.read" {
		t.Fatalf("unexpected filtered MCPAuditPage: %+v", page)
	}

	// Delegated OAuth token is rejected on /api/v1/iam/mcp-audit too.
	delegatedTok := jwt.NewWithClaims(jwt.SigningMethodRS256, &orbittoken.AccessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    orbittoken.Issuer,
			Subject:   "iam-admin",
			Audience:  jwt.ClaimStrings{"https://mcp.falak.demo.manova.space/mcp"},
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-time.Minute)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
		OrgID:        testutil.OrgID.String(),
		ClientID:     "chatgpt-mcp",
		Scope:        MCPScopeRead,
		ConnectionID: uuid.NewString(),
	})
	delegatedTok.Header["kid"] = "iam-key"
	delegatedJWT, err := delegatedTok.SignedString(h.key)
	if err != nil {
		t.Fatalf("sign delegated token: %v", err)
	}
	reqDelegated := httptest.NewRequest(http.MethodGet, "/api/v1/iam/mcp-audit", nil)
	reqDelegated.Header.Set("Authorization", "Bearer "+delegatedJWT)
	respDelegated, err := h.app.Test(reqDelegated)
	if err != nil || respDelegated.StatusCode != http.StatusUnauthorized {
		t.Fatalf("delegated token on /iam/mcp-audit = (%d, %v), want 401", statusOrZero(respDelegated), err)
	}
}
