package mcp

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func TestV1ToolSchemasAndQueryMapping(t *testing.T) {
	registry := buildToolCatalog()
	byName := make(map[string]toolDef, len(registry))
	for _, tool := range registry {
		byName[tool.Descriptor.Name] = tool
	}

	// totals_summary advertises the exact group_by values reports/handler.go accepts.
	totalsProps := byName["totals_summary"].Descriptor.InputSchema["properties"].(map[string]any)
	groupEnum := totalsProps["group_by"].(map[string]any)["enum"].([]string)
	for _, want := range []string{"category", "site", "recorder", "nature"} {
		if !slices.Contains(groupEnum, want) {
			t.Fatalf("totals_summary.group_by enum = %v, missing %q", groupEnum, want)
		}
	}
	for _, bad := range []string{"day", "month"} {
		if slices.Contains(groupEnum, bad) {
			t.Fatalf("totals_summary.group_by enum = %v, should not contain %q", groupEnum, bad)
		}
	}

	// stock_levels advertises the exact status values inventory/handler.go validates.
	stockProps := byName["stock_levels"].Descriptor.InputSchema["properties"].(map[string]any)
	statusEnum := stockProps["status"].(map[string]any)["enum"].([]string)
	for _, want := range []string{"critical", "approaching", "ok", "alert"} {
		if !slices.Contains(statusEnum, want) {
			t.Fatalf("stock_levels.status enum = %v, missing %q", statusEnum, want)
		}
	}
	if _, hasInStock := stockProps["in_stock"]; hasInStock {
		t.Fatal("stock_levels should not advertise unsupported in_stock property")
	}

	// list_finance_categories should not advertise unsupported nature filter.
	catProps := byName["list_finance_categories"].Descriptor.InputSchema["properties"].(map[string]any)
	if _, hasNature := catProps["nature"]; hasNature {
		t.Fatal("list_finance_categories should not advertise unsupported nature property")
	}

	// find_party maps kind -> type and page_size -> limit without page.
	var capturedQuery url.Values
	app := fiber.New()
	app.Get("/api/v1/parties/lookup", func(c fiber.Ctx) error {
		capturedQuery, _ = url.ParseQuery(string(c.Request().URI().QueryString()))
		return c.JSON(fiber.Map{"items": []any{}})
	})
	dispatcher := &InternalDispatcher{
		App:      app,
		Verifier: &InternalAccessVerifier{Base: staticVerifier{}},
	}
	dec := identity.MCPAuthDecision{
		Subject:  "u1",
		OrgID:    uuid.New(),
		ClientID: "chatgpt",
	}
	_, refusal, _, err := byName["find_party"].Run(context.Background(), dispatcher, dec, map[string]any{
		"q":         "ali",
		"kind":      "person",
		"page_size": 15,
	})
	if err != nil || refusal != nil {
		t.Fatalf("find_party Run failed: err=%v refusal=%+v", err, refusal)
	}
	if capturedQuery.Get("type") != "person" || capturedQuery.Get("limit") != "15" || capturedQuery.Has("kind") || capturedQuery.Has("page") || capturedQuery.Has("page_size") {
		t.Fatalf("find_party query = %v, want type=person&limit=15 without kind/page/page_size", capturedQuery)
	}
}

type staticVerifier struct{}

func (staticVerifier) ParseAccessToken(string) (*orbittoken.AccessClaims, error) {
	return nil, http.ErrNotSupported
}

func TestParseAPIErrorRefusalPreservesLimitMinorUnits(t *testing.T) {
	raw := []byte(`{"error":"amount_limit_exceeded","reason":"amount_limit_exceeded","message":"amount exceeds role assignment limit","limit_minor_units":5000,"fixable_by":["owner","admin"]}`)
	got := parseAPIErrorRefusal(http.StatusForbidden, raw)
	if got.Code != "amount_limit_exceeded" || got.Reason != "amount_limit_exceeded" {
		t.Fatalf("refusal = %+v, want amount_limit_exceeded", got)
	}
	if got.LimitMinorUnits != float64(5000) {
		t.Fatalf("LimitMinorUnits = %#v (%T), want 5000", got.LimitMinorUnits, got.LimitMinorUnits)
	}
	if len(got.FixableBy) != 2 || got.FixableBy[0] != "owner" {
		t.Fatalf("FixableBy = %v, want [owner admin]", got.FixableBy)
	}
}
