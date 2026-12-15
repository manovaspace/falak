package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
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
	for _, want := range []string{"category", "party", "site", "recorder", "nature", "month", "payment_status"} {
		if !slices.Contains(groupEnum, want) {
			t.Fatalf("totals_summary.group_by enum = %v, missing %q", groupEnum, want)
		}
	}
	for _, bad := range []string{"day"} {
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

func TestCreateExpenseDraftAndDoJSONAllowlist(t *testing.T) {
	var capturedPath string
	var capturedBody string
	app := fiber.New()
	app.Post("/api/v1/expenses/drafts", func(c fiber.Ctx) error {
		capturedPath = c.Path()
		capturedBody = string(c.Body())
		return c.Status(http.StatusCreated).JSON(map[string]any{"id": "draft-1", "status": "draft", "revision": 1})
	})
	verifier := &InternalAccessVerifier{Base: staticVerifier{}}
	d := &InternalDispatcher{
		App:               app,
		Verifier:          verifier,
		TenantURLTemplate: "https://{slug}.falak.demo.manova.space",
		TenantSlug: func(context.Context, uuid.UUID) (string, error) {
			return "acme", nil
		},
	}

	orgID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	caller := CallContext{Subject: "owner-1", OrgID: orgID, ClientID: "chatgpt-mcp"}

	// Disallowed POST route is refused.
	_, _, refusal, err := d.DoJSON(context.Background(), caller, http.MethodPost, "/api/v1/expenses", map[string]any{})
	if err != nil || refusal == nil || refusal.Reason != "route_not_allowed" {
		t.Fatalf("disallowed POST = (%+v, %v), want route_not_allowed", refusal, err)
	}

	dec := identity.MCPAuthDecision{
		Subject:      "owner-1",
		OrgID:        orgID,
		ClientID:     "chatgpt-mcp",
		ConnectionID: "conn-1",
		AllScopes:    true,
	}

	// Non-multiple-of-10 IRR amount is refused.
	_, refusal, _, err = runCreateExpenseDraft(context.Background(), d, dec, map[string]any{
		"idempotency_key": "k-1",
		"unit":            "IRR",
		"amount":          float64(125),
		"title":           "Coffee beans",
	})
	if err != nil || refusal == nil || refusal.Reason != "invalid_amount" {
		t.Fatalf("non-10 IRR = (%+v, %v), want invalid_amount", refusal, err)
	}

	// Valid TOMAN draft creates step 2 wizard draft and returns tenant deep link + audit meta.
	env, refusal, rows, err := runCreateExpenseDraft(context.Background(), d, dec, map[string]any{
		"idempotency_key": "idem-coffee-1",
		"unit":            "TOMAN",
		"amount":          float64(50000),
		"title":           "Coffee beans",
	})
	if err != nil || refusal != nil || rows != 1 {
		t.Fatalf("runCreateExpenseDraft = (refusal=%+v, rows=%d, err=%v)", refusal, rows, err)
	}
	if capturedPath != "/api/v1/expenses/drafts" || capturedBody == "" {
		t.Fatalf("captured = (%q, %q)", capturedPath, capturedBody)
	}
	var draftPayload struct {
		WizardState struct {
			EntryType string `json:"entryType"`
			Defaults  struct {
				Kind string `json:"kind"`
			} `json:"defaults"`
		} `json:"wizard_state"`
	}
	if err := json.Unmarshal([]byte(capturedBody), &draftPayload); err != nil {
		t.Fatalf("decode captured draft body: %v", err)
	}
	if draftPayload.WizardState.EntryType != "out" || draftPayload.WizardState.Defaults.Kind != "receipt" {
		t.Fatalf("wizard_state = (%q, %q), want (out, receipt)", draftPayload.WizardState.EntryType, draftPayload.WizardState.Defaults.Kind)
	}
	data := env.Data.(map[string]any)
	wantPrefix := "https://acme.falak.demo.manova.space/finance/expenses?action=expense&draft="
	if gotURL, _ := data["confirmation_url"].(string); !slices.Contains([]bool{true}, len(gotURL) > len(wantPrefix) && gotURL[:len(wantPrefix)] == wantPrefix) {
		t.Fatalf("confirmation_url = %q, want prefix %q", gotURL, wantPrefix)
	}
	if env.Audit == nil || env.Audit.EntityType != "expense_draft" || env.Audit.IdempotencyKey != "idem-coffee-1" || env.Audit.AmountMinorUnits == nil || *env.Audit.AmountMinorUnits != 500_000 {
		t.Fatalf("unexpected AuditMeta = %+v", env.Audit)
	}
}

func TestStaffScopedToolsSchemasAndRouting(t *testing.T) {
	registry := buildToolCatalog()
	byName := make(map[string]toolDef, len(registry))
	for _, tool := range registry {
		byName[tool.Descriptor.Name] = tool
	}

	if byName["list_items"].AcrossScopeType != "location" {
		t.Fatalf("list_items AcrossScopeType = %q, want location", byName["list_items"].AcrossScopeType)
	}
	for _, name := range []string{"list_sites", "list_locations", "sales_day_closes", "list_expense_drafts", "discrepancies", "assets"} {
		tool, ok := byName[name]
		if !ok {
			t.Fatalf("missing tool %q in catalog", name)
		}
		if !tool.Descriptor.Annotations.ReadOnlyHint || tool.Descriptor.Annotations.DestructiveHint {
			t.Fatalf("tool %q must be read-only non-destructive", name)
		}
	}

	var paths []string
	app := fiber.New()
	app.Get("/api/v1/*", func(c fiber.Ctx) error {
		paths = append(paths, c.OriginalURL())
		if c.Path() == "/api/v1/structure/sites" {
			return c.JSON([]any{map[string]any{"id": "site-1"}})
		}
		if c.Path() == "/api/v1/expenses/drafts" {
			return c.JSON(map[string]any{"items": []any{map[string]any{"id": "draft-1"}}})
		}
		return c.JSON(map[string]any{"items": []any{}})
	})
	d := &InternalDispatcher{
		App:               app,
		Verifier:          &InternalAccessVerifier{Base: staticVerifier{}},
		TenantURLTemplate: "https://{slug}.falak.demo.manova.space",
		TenantSlug:        func(context.Context, uuid.UUID) (string, error) { return "acme", nil },
	}
	dec := identity.MCPAuthDecision{Subject: "cashier-1", OrgID: uuid.New(), ClientID: "chatgpt-mcp"}

	if _, refusal, rows, err := runListSites(context.Background(), d, dec, map[string]any{}); err != nil || refusal != nil || rows != 1 {
		t.Fatalf("runListSites = (%+v, %d, %v)", refusal, rows, err)
	}
	if _, refusal, _, err := runListLocations(context.Background(), d, dec, map[string]any{"is_active": true}); err != nil || refusal != nil {
		t.Fatalf("runListLocations = (%+v, %v)", refusal, err)
	}
	if _, refusal, _, err := runSalesDayCloses(context.Background(), d, dec, map[string]any{"mode": "tips_balances", "site_id": "site-1"}); err != nil || refusal != nil {
		t.Fatalf("runSalesDayCloses = (%+v, %v)", refusal, err)
	}
	env, refusal, _, err := runListExpenseDrafts(context.Background(), d, dec, map[string]any{})
	if err != nil || refusal != nil {
		t.Fatalf("runListExpenseDrafts = (%+v, %v)", refusal, err)
	}
	draftItems := env.Data.(map[string]any)["items"].([]any)
	if draftItems[0].(map[string]any)["confirmation_url"] != "https://acme.falak.demo.manova.space/finance/expenses?action=expense&draft=draft-1" {
		t.Fatalf("unexpected confirmation_url on draft item: %+v", draftItems[0])
	}
	if _, refusal, _, err := runDiscrepancies(context.Background(), d, dec, map[string]any{"include_summary": true}); err != nil || refusal != nil {
		t.Fatalf("runDiscrepancies = (%+v, %v)", refusal, err)
	}
	if _, refusal, _, err := runAssets(context.Background(), d, dec, map[string]any{"mode": "reminders"}); err != nil || refusal != nil {
		t.Fatalf("runAssets = (%+v, %v)", refusal, err)
	}
	if len(paths) != 7 {
		t.Fatalf("dispatched %d requests (%v), want 7", len(paths), paths)
	}
}

func TestWhoamiIncludesSystemMetadataAndNewToolsDispatch(t *testing.T) {
	var paths []string
	app := fiber.New()
	app.Get("/api/v1/*", func(c fiber.Ctx) error {
		paths = append(paths, c.OriginalURL())
		return c.JSON(map[string]any{"items": []any{}})
	})
	d := &InternalDispatcher{
		App:      app,
		Verifier: &InternalAccessVerifier{},
		System: SystemInfo{
			Service:     "falak-mcp",
			Version:     "0.54.0",
			BuildID:     "abc1234",
			Environment: "demo",
		},
	}
	dec := identity.MCPAuthDecision{
		Subject:      "user-1",
		OrgID:        uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		ClientID:     "gemini-mcp",
		ConnectionID: "conn-1",
		TokenScopes:  []string{identity.MCPScopeRead},
	}

	whoamiEnv, refusal, _, err := runWhoami(context.Background(), d, dec, nil)
	if err != nil || refusal != nil {
		t.Fatalf("runWhoami = (%+v, %v)", refusal, err)
	}
	sys, ok := whoamiEnv.Data.(map[string]any)["system"].(SystemInfo)
	if !ok || sys.Version != "0.54.0" || sys.BuildID != "abc1234" || sys.Environment != "demo" {
		t.Fatalf("unexpected system metadata in whoami: %+v", whoamiEnv.Data)
	}

	if _, refusal, _, err := runOrgPlan(context.Background(), d, dec, nil); err != nil || refusal != nil {
		t.Fatalf("runOrgPlan = (%+v, %v)", refusal, err)
	}
	if _, refusal, _, err := runCheques(context.Background(), d, dec, map[string]any{"reminders": true, "site_id": "site-1"}); err != nil || refusal != nil {
		t.Fatalf("runCheques reminders = (%+v, %v)", refusal, err)
	}
	if _, refusal, _, err := runPeoplePayslips(context.Background(), d, dec, map[string]any{"period": "1405-09"}); err != nil || refusal != nil {
		t.Fatalf("runPeoplePayslips = (%+v, %v)", refusal, err)
	}
	if _, refusal, _, err := runPeopleWorkLogs(context.Background(), d, dec, map[string]any{"period": "1405-09"}); err != nil || refusal != nil {
		t.Fatalf("runPeopleWorkLogs = (%+v, %v)", refusal, err)
	}
	if len(paths) != 6 {
		t.Fatalf("dispatched %d requests (%v), want 6", len(paths), paths)
	}

	cal, ok := whoamiEnv.Data.(map[string]any)["calendar"].(map[string]any)
	if !ok || cal["timezone"] != "Asia/Tehran" || cal["today_jalali"] == "" || cal["current_week_from"] == "" {
		t.Fatalf("unexpected calendar in whoami: %+v", whoamiEnv.Data)
	}

	// Persian/Jalali date & period normalization + BiDi control stripping.
	paths = nil
	totalsEnv, refusal, _, err := runTotalsSummary(context.Background(), d, dec, map[string]any{
		"from": "۱۴۰۵/۰۹/۲۱",
		"to":   "1405-09-24",
		"q":    "\u202Eتست",
	})
	if err != nil || refusal != nil {
		t.Fatalf("runTotalsSummary = (%+v, %v)", refusal, err)
	}
	if len(paths) != 1 || paths[0] != "/api/v1/reports/totals?from=2026-12-12&to=2026-12-15&unit=TOMAN" {
		t.Fatalf("unexpected totals path: %v", paths)
	}
	if totalsEnv.Meta == nil || totalsEnv.Meta["jalali_context"] == nil {
		t.Fatalf("expected jalali_context in Meta: %+v", totalsEnv.Meta)
	}

	if _, refusal, _, err := runPeoplePayslips(context.Background(), d, dec, map[string]any{"period": "۱۴۰۵/۰۹"}); err != nil || refusal != nil {
		t.Fatalf("runPeoplePayslips persian digits = (%+v, %v)", refusal, err)
	}
	if _, refusal, _, err := runPeoplePayslips(context.Background(), d, dec, map[string]any{"period": "bad"}); err != nil || refusal == nil || refusal.Reason != "invalid_period" {
		t.Fatalf("expected actionable invalid_period refusal, got (%+v, %v)", refusal, err)
	}
	if got := strArg(map[string]any{"q": "\u202Eسلام\u2069"}, "q"); got != "سلام" {
		t.Fatalf("strArg BiDi strip = %q, want سلام", got)
	}
}

func TestToolContractsAndSummaries(t *testing.T) {
	registry := buildToolCatalog()
	byName := make(map[string]toolDef, len(registry))
	for _, tool := range registry {
		byName[tool.Descriptor.Name] = tool
	}

	assertEnum := func(toolName, prop string, want []string) {
		t.Helper()
		props := byName[toolName].Descriptor.InputSchema["properties"].(map[string]any)
		got := props[prop].(map[string]any)["enum"].([]string)
		for _, w := range want {
			if !slices.Contains(got, w) {
				t.Fatalf("%s.%s enum = %v, missing %q", toolName, prop, got, w)
			}
		}
	}

	assertEnum("find_party", "role", []string{"supplier", "staff", "customer", "landlord", "owner", "courier", "authority"})
	assertEnum("supplier_balances", "direction", []string{"business_owes", "party_owes", "settled"})
	assertEnum("recent_movements", "movement_type", []string{"intake", "transfer", "usage", "waste", "adjust"})
	assertEnum("sales_day_closes", "status", []string{"open", "closed"})
	assertEnum("assets", "status", []string{"in_service", "in_repair", "idle", "disposed", "lost"})
	assertEnum("discrepancies", "status", []string{"open", "resolved", "dismissed", "all"})
	assertEnum("cheques", "mode", []string{"list", "reminders", "summary"})
	assertEnum("cheques", "status", []string{"drafted", "registered", "delivered", "received", "confirmed", "deposited", "cleared", "bounced", "transferred", "cancelled", "returned"})
	chequeStatusEnum := byName["cheques"].Descriptor.InputSchema["properties"].(map[string]any)["status"].(map[string]any)["enum"].([]string)
	if slices.Contains(chequeStatusEnum, "pending") {
		t.Fatalf("cheques.status enum unexpectedly contains invalid 'pending': %v", chequeStatusEnum)
	}
	assertEnum("stock_levels", "mode", []string{"list", "summary"})
	assertEnum("assets", "mode", []string{"list", "reminders", "counts", "summary"})
	assertEnum("people_payslips", "mode", []string{"list", "summary"})

	if byName["spend_by_party"].RequiredPerm != identity.PermFinanceEntriesRead {
		t.Fatalf("spend_by_party perm = %q, want %q", byName["spend_by_party"].RequiredPerm, identity.PermFinanceEntriesRead)
	}
	if byName["people_work_logs"].RequiredPerm != identity.PermPeopleWorkLogsRecord || byName["people_work_logs"].AlternatePerm != "" {
		t.Fatalf("people_work_logs perms = (%q, %q), want (%q, \"\")",
			byName["people_work_logs"].RequiredPerm, byName["people_work_logs"].AlternatePerm, identity.PermPeopleWorkLogsRecord)
	}

	var requests []string
	app := fiber.New()
	app.Get("/api/v1/entries", func(c fiber.Ctx) error {
		requests = append(requests, strings.Clone(c.OriginalURL()))
		return c.JSON(fiber.Map{
			"page":      1,
			"page_size": 20,
			"total":     45,
			"items": []any{
				fiber.Map{"id": "e1", "amount_minor_units": 638000000, "currency": "IRR"},
				fiber.Map{"id": "e2", "amount_minor_units": 1000, "currency": "USD"},
			},
		})
	})
	app.Get("/api/v1/expenses/spend-by-party", func(c fiber.Ctx) error {
		requests = append(requests, strings.Clone(c.OriginalURL()))
		return c.JSON(fiber.Map{"items": []any{fiber.Map{"party_name": "پروتئین پگاه", "total_amount": 63800000}}})
	})
	app.Get("/api/v1/cheques", func(c fiber.Ctx) error {
		requests = append(requests, strings.Clone(c.OriginalURL()))
		return c.JSON(fiber.Map{"page": 1, "page_size": 20, "total": 1, "items": []any{}})
	})
	app.Get("/api/v1/cheques/summary", func(c fiber.Ctx) error {
		requests = append(requests, strings.Clone(c.OriginalURL()))
		return c.JSON(fiber.Map{"total_count": 3, "amount_minor_units": 15000000})
	})
	app.Get("/api/v1/dashboard-summary", func(c fiber.Ctx) error {
		requests = append(requests, strings.Clone(c.OriginalURL()))
		return c.JSON(fiber.Map{"low_count": 2})
	})
	app.Get("/api/v1/assets/summary", func(c fiber.Ctx) error {
		requests = append(requests, strings.Clone(c.OriginalURL()))
		return c.JSON(fiber.Map{"total_count": 5, "cost_minor_units": 50000000})
	})
	app.Get("/api/v1/sales/day-closes", func(c fiber.Ctx) error {
		requests = append(requests, strings.Clone(c.OriginalURL()))
		return c.JSON(fiber.Map{"page": 1, "page_size": 20, "total": 0, "items": []any{}})
	})
	app.Get("/api/v1/sales/day-closes/revenue-summary", func(c fiber.Ctx) error {
		requests = append(requests, strings.Clone(c.OriginalURL()))
		return c.JSON(fiber.Map{"close_count": 2, "total_sales_minor_units": 20000000})
	})
	app.Get("/api/v1/discrepancies", func(c fiber.Ctx) error {
		requests = append(requests, strings.Clone(c.OriginalURL()))
		return c.JSON(fiber.Map{"page": 1, "page_size": 20, "total": 0, "items": []any{}})
	})
	app.Get("/api/v1/people/payslips", func(c fiber.Ctx) error {
		requests = append(requests, strings.Clone(c.OriginalURL()))
		return c.JSON([]any{
			fiber.Map{"status": "paid", "gross_minor_units": "100000000", "net_minor_units": "90000000"},
			fiber.Map{"status": "draft", "gross_minor_units": "50000000", "net_minor_units": "45000000"},
		})
	})

	d := &InternalDispatcher{App: app, Verifier: &InternalAccessVerifier{Base: staticVerifier{}}}
	dec := identity.MCPAuthDecision{Subject: "u1", OrgID: uuid.New(), ClientID: "chatgpt"}

	// 1. unpaid_purchases sends single request with unpaid,partial and attaches meta.pagination + TOMAN *_display.
	upEnv, refusal, _, err := runUnpaidPurchases(context.Background(), d, dec, map[string]any{})
	if err != nil || refusal != nil {
		t.Fatalf("runUnpaidPurchases = (%+v, %v)", refusal, err)
	}
	if len(requests) != 1 || !containsSubstr(requests[0], "payment_status=unpaid%2Cpartial") {
		t.Fatalf("unpaid_purchases requests = %v", requests)
	}
	pag := upEnv.Meta["pagination"].(map[string]any)
	if pag["total"] != 45 || pag["has_more"] != true {
		t.Fatalf("pagination = %+v", pag)
	}
	upItems := upEnv.Data.(map[string]any)["items"].([]any)
	if upItems[0].(map[string]any)["amount_display"] != int64(63800000) {
		t.Fatalf("IRR item amount_display = %v, want 63800000", upItems[0])
	}
	if _, hasUSDDisplay := upItems[1].(map[string]any)["amount_display"]; hasUSDDisplay {
		t.Fatalf("non-IRR USD item should not get amount_display: %+v", upItems[1])
	}

	// 2. spend_by_party maps party_role, sort_by, limit.
	requests = nil
	if _, ref, _, err := runSpendByParty(context.Background(), d, dec, map[string]any{
		"type":       "out",
		"party_role": "supplier",
		"sort_by":    "total_desc",
		"limit":      3,
	}); err != nil || ref != nil {
		t.Fatalf("runSpendByParty = (%+v, %v)", ref, err)
	}
	if len(requests) != 1 || !containsSubstr(requests[0], "/api/v1/expenses/spend-by-party?") || !containsSubstr(requests[0], "party_role=supplier") || !containsSubstr(requests[0], "limit=3") {
		t.Fatalf("spend_by_party requests = %v", requests)
	}

	// 3. Cross-module query mappings and summaries.
	requests = nil
	if _, ref, _, err := runCheques(context.Background(), d, dec, map[string]any{
		"site_id":  "site-1",
		"due_from": "2026-01-01",
		"due_to":   "2026-01-31",
	}); err != nil || ref != nil {
		t.Fatalf("runCheques list = (%+v, %v)", ref, err)
	}
	if _, ref, _, err := runCheques(context.Background(), d, dec, map[string]any{"mode": "summary", "site_id": "site-1"}); err != nil || ref != nil {
		t.Fatalf("runCheques summary = (%+v, %v)", ref, err)
	}
	if _, ref, _, err := runStockLevels(context.Background(), d, dec, map[string]any{"mode": "summary"}); err != nil || ref != nil {
		t.Fatalf("runStockLevels summary = (%+v, %v)", ref, err)
	}
	if _, ref, _, err := runAssets(context.Background(), d, dec, map[string]any{"mode": "summary"}); err != nil || ref != nil {
		t.Fatalf("runAssets summary = (%+v, %v)", ref, err)
	}
	if _, ref, _, err := runSalesDayCloses(context.Background(), d, dec, map[string]any{"q": "فرود", "status": "closed"}); err != nil || ref != nil {
		t.Fatalf("runSalesDayCloses list = (%+v, %v)", ref, err)
	}
	if _, ref, _, err := runSalesDayCloses(context.Background(), d, dec, map[string]any{"mode": "summary"}); err != nil || ref != nil {
		t.Fatalf("runSalesDayCloses summary = (%+v, %v)", ref, err)
	}
	if _, ref, _, err := runDiscrepancies(context.Background(), d, dec, map[string]any{"source_module": "inventory"}); err != nil || ref != nil {
		t.Fatalf("runDiscrepancies = (%+v, %v)", ref, err)
	}
	paySumEnv, ref, _, err := runPeoplePayslips(context.Background(), d, dec, map[string]any{"period": "1405-09", "mode": "summary"})
	if err != nil || ref != nil {
		t.Fatalf("runPeoplePayslips summary = (%+v, %v)", ref, err)
	}
	payMap := paySumEnv.Data.(map[string]any)
	if payMap["payslip_count"] != 2 || payMap["net_display"] != int64(13500000) {
		t.Fatalf("payslip summary = %+v", payMap)
	}
	if !containsSubstr(requests[0], "site_id=site-1") || !containsSubstr(requests[0], "due_from=2026-01-01") || !containsSubstr(requests[0], "due_to=2026-01-31") ||
		!containsSubstr(requests[1], "/api/v1/cheques/summary") ||
		!containsSubstr(requests[4], "search=") || !containsSubstr(requests[5], "/api/v1/sales/day-closes/revenue-summary") ||
		!containsSubstr(requests[6], "module=inventory") {
		t.Fatalf("unexpected requests: %v", requests)
	}
}

func containsSubstr(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexStr(s, sub) >= 0)
}

func indexStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
