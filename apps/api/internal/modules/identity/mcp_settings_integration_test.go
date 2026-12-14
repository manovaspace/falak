package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestMCPSettingsRLSEndpointsAndWriteAuditColumns(t *testing.T) {
	h := newIAMHarness(t)
	ctxA := tenancy.WithOrg(context.Background(), testutil.OrgID)
	ctxB := tenancy.WithOrg(context.Background(), identityOtherOrg)

	// Default is writes_enabled = false.
	def, err := h.store.GetMCPSettings(ctxA)
	if err != nil {
		t.Fatalf("GetMCPSettings default error = %v", err)
	}
	if def.WritesEnabled || def.MaxWriteAmountMinorUnits != nil {
		t.Fatalf("unexpected default MCPSettings: %+v", def)
	}

	// HTTP GET /api/v1/iam/mcp-settings returns default.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/iam/mcp-settings", nil)
	req.Header.Set("Authorization", "Bearer "+h.tokens["iam-admin"])
	resp, err := h.app.Test(req)
	if err != nil {
		t.Fatalf("GET /mcp-settings error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /mcp-settings status = %d, want 200", resp.StatusCode)
	}

	// HTTP PUT /api/v1/iam/mcp-settings enables writes + sets ceiling and writes iam_audit.
	putReq := httptest.NewRequest(http.MethodPut, "/api/v1/iam/mcp-settings", strings.NewReader(`{"writes_enabled":true,"max_write_amount_minor_units":5000000,"reason":"enable controlled expense drafts"}`))
	putReq.Header.Set("Authorization", "Bearer "+h.tokens["iam-admin"])
	putReq.Header.Set("Content-Type", "application/json")
	putResp, err := h.app.Test(putReq)
	if err != nil {
		t.Fatalf("PUT /mcp-settings error = %v", err)
	}
	defer func() { _ = putResp.Body.Close() }()
	if putResp.StatusCode != http.StatusOK {
		t.Fatalf("PUT /mcp-settings status = %d, want 200", putResp.StatusCode)
	}
	var updated MCPSettings
	if err := json.NewDecoder(putResp.Body).Decode(&updated); err != nil {
		t.Fatalf("decode updated MCPSettings: %v", err)
	}
	if !updated.WritesEnabled || updated.MaxWriteAmountMinorUnits == nil || *updated.MaxWriteAmountMinorUnits != 5_000_000 {
		t.Fatalf("unexpected updated MCPSettings: %+v", updated)
	}

	// Org B remains isolated with writes_enabled = false.
	defB, err := h.store.GetMCPSettings(ctxB)
	if err != nil {
		t.Fatalf("GetMCPSettings org B error = %v", err)
	}
	if defB.WritesEnabled {
		t.Fatalf("org B should remain isolated with writes_enabled=false, got %+v", defB)
	}

	// IAM audit recorded mcp.settings.updated.
	if rows := auditRows(t, h, AuditActionMCPSettingsUpdated, testutil.OrgID.String()); len(rows) != 1 {
		t.Fatalf("expected 1 mcp.settings.updated audit row, got %d", len(rows))
	}

	// Write audit columns round-trip through RecordMCPAudit & ListMCPAuditEntries.
	amt := int64(250_000)
	if err := h.store.RecordMCPAudit(ctxA, testutil.OrgID, MCPAuditEntry{
		Subject:          "iam-developer",
		ClientID:         "chatgpt-mcp",
		ConnectionID:     "conn-w-1",
		ToolName:         "create_expense_draft",
		ArgumentsDigest:  CanonicalArgumentsDigest(map[string]any{"amount": 250_000}),
		Scopes:           []string{"mcp:read", "mcp:write"},
		Decision:         MCPAuditDecisionAllowed,
		RowCount:         1,
		DurationMS:       22,
		EntityType:       "expense_draft",
		EntityID:         "11111111-1111-1111-1111-111111111111",
		IdempotencyKey:   "idem-1",
		ConfirmationRef:  "https://demo.falak.demo.manova.space/finance/expenses?action=expense&draft=11111111-1111-1111-1111-111111111111",
		AmountMinorUnits: &amt,
	}); err != nil {
		t.Fatalf("RecordMCPAudit write error = %v", err)
	}
	entries, _, err := h.store.ListMCPAuditEntries(ctxA, MCPAuditQuery{ToolName: "create_expense_draft", PageSize: 10})
	if err != nil || len(entries) != 1 {
		t.Fatalf("ListMCPAuditEntries write = (%+v, %v)", entries, err)
	}
	got := entries[0]
	if got.EntityType != "expense_draft" || got.IdempotencyKey != "idem-1" || got.AmountMinorUnits == nil || *got.AmountMinorUnits != amt || got.ConfirmationRef == "" {
		t.Fatalf("unexpected write audit entry: %+v", got)
	}
}
