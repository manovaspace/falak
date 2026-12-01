package sales_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type dayCloseTestHarness struct {
	app        *fiber.App
	orgID      uuid.UUID
	siteA      uuid.UUID
	siteB      uuid.UUID
	tokens     map[string]string
	expenseDB  *expenses.PostgresStore
	ratesStore *rates.PostgresStore
}

func newDayCloseHarness(t *testing.T) dayCloseTestHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	orgID := uuid.New()
	ctx := context.Background()
	prov := provisioning.NewStore(db, []entitlements.Module{
		entitlements.ModuleInventory,
		entitlements.ModuleFinance,
		entitlements.ModuleSales,
	}, "pilot")
	if err := prov.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("ProvisionOrg: %v", err)
	}

	orgCtx := tenancy.WithOrg(ctx, orgID)
	structStore := structure.NewPostgresStore(db)
	sites, err := structStore.ListSites(orgCtx, true)
	if err != nil || len(sites) == 0 {
		t.Fatalf("ListSites: (%+v, %v)", sites, err)
	}
	siteA := sites[0].ID
	siteBObj, err := structStore.CreateSite(orgCtx, structure.CreateSiteInput{
		Name:         "شعبه دوم",
		Type:         structure.SiteBranch,
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("CreateSite B: %v", err)
	}
	siteB := siteBObj.ID

	ratesStore := rates.NewPostgresStore(db)
	quoteTime := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	if _, err := ratesStore.InsertManualQuote(ctx, rates.ManualQuoteInput{
		UnitCode:  "USD",
		RateInIRR: "700000",
		QuotedAt:  quoteTime,
		Actor:     "staff-1",
		Reason:    "test rate",
	}); err != nil {
		t.Fatalf("insert USD quote: %v", err)
	}
	if _, err := ratesStore.InsertManualQuote(ctx, rates.ManualQuoteInput{
		UnitCode:  "GOLD_18K_GRAM",
		RateInIRR: "45000000",
		QuotedAt:  quoteTime,
		Actor:     "staff-1",
		Reason:    "test gold quote",
	}); err != nil {
		t.Fatalf("insert GOLD quote: %v", err)
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"dc-test-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	access := identity.NewPostgresAccessStore(db)
	authorizer, err := identity.NewAuthorizerWithScopes(identity.NewPostgresAuthorizationStore(db), nil)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}

	if err := access.CreateRoleDefinition(orgCtx, identity.RoleDefinition{
		Key:         "day_close_clerk",
		Name:        "Day Close Clerk",
		Permissions: []authorization.Permission{identity.PermSalesDayCloseRead, identity.PermSalesDayCloseWrite},
	}, "setup"); err != nil {
		t.Fatalf("CreateRoleDefinition(day_close_clerk): %v", err)
	}

	assign := func(subject string, role string, scopeType identity.ScopeType, scopeID string) {
		if err := access.TouchSubject(orgCtx, subject); err != nil {
			t.Fatalf("TouchSubject(%s): %v", subject, err)
		}
		var st string
		if scopeID != "" {
			st = string(scopeType)
		}
		if _, err := access.CreateRoleAssignmentEntry(orgCtx, identity.CreateRoleAssignmentInput{
			Subject:      subject,
			Role:         role,
			ScopeType:    st,
			ScopeID:      scopeID,
			ActorSubject: "setup",
		}); err != nil {
			t.Fatalf("CreateRoleAssignmentEntry(%s, %s): %v", subject, role, err)
		}
	}

	assign("owner-1", string(identity.RoleOwner), identity.ScopeOrg, "")
	assign("accountant-1", string(identity.RoleAccountant), identity.ScopeOrg, "")
	assign("mgr-a", string(identity.RoleSiteManager), identity.ScopeSite, siteA.String())
	assign("cashier-a", "day_close_clerk", identity.ScopeSite, siteA.String())

	tokens := map[string]string{}
	for _, subj := range []string{"owner-1", "accountant-1", "mgr-a", "cashier-a"} {
		tok, signErr := orbittoken.SignAccessTokenWithOrg(key, "dc-test-key", subj, orgID.String(), time.Now().Add(5*time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		tokens[subj] = tok
	}

	expenseStore := expenses.NewPostgresStore(db, identity.NewClient(access)).WithRates(httpapi.NewRatePort(ratesStore))
	partyStore := parties.NewPostgresStore(db)
	salesStore := sales.NewPostgresStore(db)
	entStore := entitlements.NewPostgresStore(db)

	auth := identity.Authenticator{
		Verifier:        verifier,
		RequireOrgClaim: true,
		Repository:      identity.Repository{Store: access, Roles: identity.NewClient(access)},
		Authorizer:      authorizer,
		Evaluator:       evaluator,
		Provisioning:    prov,
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	httpapi.Register(app, httpapi.RouteDependencies{
		Database:       db,
		ExpenseStore:   expenseStore,
		AccessStore:    access,
		StructureStore: structStore,
		PartyStore:     partyStore,
		SalesStore:     salesStore,
		Entitlements:   entStore,
		Subscriptions:  entStore,
		Authenticator:  auth,
		RatesStore:     ratesStore,
	})

	return dayCloseTestHarness{
		app:        app,
		expenseDB:  expenseStore,
		ratesStore: ratesStore,
		orgID:      orgID,
		siteA:      siteA,
		siteB:      siteB,
		tokens:     tokens,
	}
}

func (h dayCloseTestHarness) req(t *testing.T, method, path, subj string, body any) *http.Response {
	t.Helper()
	var raw []byte
	if body != nil {
		var err error
		raw, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(raw))
	r.Header.Set("Authorization", "Bearer "+h.tokens[subj])
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	resp, err := h.app.Test(r, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func decodeBodyMap(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode JSON (%d): %v; body=%s", resp.StatusCode, err, string(raw))
	}
	return out
}

func readBodyString(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestDayCloseLifecycleFinancePostingReopenAndBalances(t *testing.T) {
	h := newDayCloseHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), h.orgID)

	// Create money accounts: cash box (siteA), POS terminal (siteA), and org bank account (snappfood).
	cashAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind:         expenses.KindCashBox,
		Label:        "صندوق شعبه اصلی",
		SiteID:       &h.siteA,
		Currency:     "IRR",
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("InsertMoneyAccount cash: %v", err)
	}
	cashAccID := uuid.MustParse(cashAcc.ID)
	posAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind:         expenses.KindPOSTerminal,
		Label:        "کارتخوان شعبه اصلی",
		SiteID:       &h.siteA,
		Currency:     "IRR",
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("InsertMoneyAccount pos: %v", err)
	}
	posAccID := uuid.MustParse(posAcc.ID)
	snappAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind:         expenses.KindMarketplace,
		Label:        "حساب تسویه اسنپ‌فود",
		SiteID:       &h.siteA,
		Currency:     "IRR",
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("InsertMoneyAccount snapp: %v", err)
	}
	snappAccID := uuid.MustParse(snappAcc.ID)

	// Create marketplace channel via HTTP.
	partyResp := h.req(t, http.MethodPost, "/api/v1/parties", "owner-1", map[string]any{
		"kind":         "organization",
		"display_name": "اسنپ‌فود",
	})
	if partyResp.StatusCode != http.StatusCreated {
		t.Fatalf("create party status = %d, body = %s", partyResp.StatusCode, readBodyString(t, partyResp))
	}
	partyObj := decodeBodyMap(t, partyResp)
	snappPartyID, _ := partyObj["id"].(string)

	chResp := h.req(t, http.MethodPost, "/api/v1/sales/channels", "owner-1", map[string]any{
		"kind":     "marketplace",
		"name":     "اسنپ‌فود",
		"party_id": snappPartyID,
	})
	if chResp.StatusCode != http.StatusCreated {
		t.Fatalf("create channel status = %d, body = %s", chResp.StatusCode, readBodyString(t, chResp))
	}
	chObj := decodeBodyMap(t, chResp)
	snappChannelID, _ := chObj["id"].(string)

	// 1. Configure only cash mapping initially (card_on_pos intentionally unmapped).
	mapResp := h.req(t, http.MethodPut, "/api/v1/sales/sites/"+h.siteA.String()+"/payment-method-accounts", "mgr-a", map[string]any{
		"mappings": []map[string]any{
			{"payment_method": "cash", "money_account_id": cashAcc.ID},
		},
	})
	if mapResp.StatusCode != http.StatusOK {
		t.Fatalf("PUT payment-method-accounts status = %d, body = %s", mapResp.StatusCode, readBodyString(t, mapResp))
	}
	_ = mapResp.Body.Close()

	// 2. Cashier creates open day close for 2026-11-15 with cash + card_on_pos lines.
	createResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "cashier-a", map[string]any{
		"site_id":       h.siteA.String(),
		"business_date": "2026-11-15",
		"notes":         "شیفت شب",
		"lines": []map[string]any{
			{"payment_method": "cash", "amount_minor": 500000, "order_count": 10},
			{"payment_method": "card_on_pos", "amount_minor": 1200000, "order_count": 20},
		},
	})
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST day-closes status = %d, body = %s", createResp.StatusCode, readBodyString(t, createResp))
	}
	dc := decodeBodyMap(t, createResp)
	dcID, _ := dc["id"].(string)
	if dcID == "" || dc["status"] != "open" {
		t.Fatalf("created day close = %+v", dc)
	}

	// Duplicate day close for same site & business_date returns 409.
	dupResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "cashier-a", map[string]any{
		"site_id":       h.siteA.String(),
		"business_date": "2026-11-15",
		"lines":         []map[string]any{},
	})
	if dupResp.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate day close status = %d, want 409; body = %s", dupResp.StatusCode, readBodyString(t, dupResp))
	}
	_ = dupResp.Body.Close()

	// Cashier cannot close.
	cashierClose := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "cashier-a", map[string]any{})
	if cashierClose.StatusCode != http.StatusForbidden {
		t.Fatalf("cashier close status = %d, want 403", cashierClose.StatusCode)
	}
	_ = cashierClose.Body.Close()

	// Closing with missing mapping for card_on_pos returns 400 naming card_on_pos.
	missingMapClose := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "mgr-a", map[string]any{})
	if missingMapClose.StatusCode != http.StatusBadRequest {
		t.Fatalf("close with missing mapping status = %d, want 400; body = %s", missingMapClose.StatusCode, readBodyString(t, missingMapClose))
	}
	missingMsg := readBodyString(t, missingMapClose)
	if !strings.Contains(missingMsg, "card_on_pos") {
		t.Fatalf("missing mapping error body = %q, want to name card_on_pos", missingMsg)
	}

	// Add card_on_pos mapping.
	mapResp2 := h.req(t, http.MethodPut, "/api/v1/sales/sites/"+h.siteA.String()+"/payment-method-accounts", "mgr-a", map[string]any{
		"mappings": []map[string]any{
			{"payment_method": "cash", "money_account_id": cashAcc.ID},
			{"payment_method": "card_on_pos", "money_account_id": posAcc.ID},
		},
	})
	if mapResp2.StatusCode != http.StatusOK {
		t.Fatalf("PUT payment-method-accounts 2 status = %d, body = %s", mapResp2.StatusCode, readBodyString(t, mapResp2))
	}
	_ = mapResp2.Body.Close()

	// Close day close.
	closeResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "mgr-a", map[string]any{})
	if closeResp.StatusCode != http.StatusOK {
		t.Fatalf("close day close status = %d, body = %s", closeResp.StatusCode, readBodyString(t, closeResp))
	}
	closedDC := decodeBodyMap(t, closeResp)
	if closedDC["status"] != "closed" {
		t.Fatalf("closed day close = %+v", closedDC)
	}

	// Closing already-closed returns 409.
	closeAgain := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "mgr-a", map[string]any{})
	if closeAgain.StatusCode != http.StatusConflict {
		t.Fatalf("second close status = %d, want 409", closeAgain.StatusCode)
	}
	_ = closeAgain.Body.Close()

	// Editing closed day close returns 409.
	editClosed := h.req(t, http.MethodPatch, "/api/v1/sales/day-closes/"+dcID, "mgr-a", map[string]any{
		"notes": "cannot edit",
	})
	if editClosed.StatusCode != http.StatusConflict {
		t.Fatalf("edit closed day close status = %d, want 409", editClosed.StatusCode)
	}
	_ = editClosed.Body.Close()

	// Verify money-account balances include the posted sales.
	cashBal, err := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, cashAccID)
	if err != nil {
		t.Fatal(err)
	}
	if cashBal != 500000 {
		t.Fatalf("cashAcc balance = %d, want 500000", cashBal)
	}
	posBal, err := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, posAccID)
	if err != nil {
		t.Fatal(err)
	}
	if posBal != 1200000 {
		t.Fatalf("posAcc balance = %d, want 1200000", posBal)
	}

	// Verify posted Finance entries have nature=sales, source refs, valuations, and end-of-business-date occurred_at.
	entriesResp := h.req(t, http.MethodGet, "/api/v1/entries?source_module=sales", "owner-1", nil)
	if entriesResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/v1/entries status = %d, body = %s", entriesResp.StatusCode, readBodyString(t, entriesResp))
	}
	var entriesPage pagination.Result[expenses.Entry]
	if err := json.NewDecoder(entriesResp.Body).Decode(&entriesPage); err != nil {
		t.Fatal(err)
	}
	_ = entriesResp.Body.Close()
	if len(entriesPage.Items) != 2 {
		t.Fatalf("posted sales entries count = %d, want 2: %+v", len(entriesPage.Items), entriesPage.Items)
	}
	wantDate, _ := businessday.ParseDate("2026-11-15")
	wantOccurredAt := businessday.BusinessDayEnd(wantDate, businessday.DefaultCutoff).UTC()
	for _, entry := range entriesPage.Items {
		if entry.Type != expenses.EntryTypeIn {
			t.Fatalf("entry.Type = %q, want in", entry.Type)
		}
		if entry.Nature == nil || *entry.Nature != expenses.NatureSales {
			t.Fatalf("entry.Nature = %v, want sales", entry.Nature)
		}
		if entry.SourceModule == nil || *entry.SourceModule != "sales" ||
			entry.SourceType == nil || *entry.SourceType != "day_close" ||
			entry.SourceID == nil || *entry.SourceID != dcID {
			t.Fatalf("entry source refs = (%v, %v, %v, %v), want (sales, day_close, %s)",
				entry.SourceModule, entry.SourceType, entry.SourceID, entry.SourceVersion, dcID)
		}
		if entry.PaymentStatus != "paid" {
			t.Fatalf("entry.PaymentStatus = %q, want paid", entry.PaymentStatus)
		}
		if !entry.OccurredAt.UTC().Equal(wantOccurredAt) {
			t.Fatalf("entry.OccurredAt = %s, want %s", entry.OccurredAt.UTC(), wantOccurredAt)
		}
		if len(entry.Valuations) == 0 || entry.Valuations[0].Missing || entry.Valuations[0].EquivalentAmount == nil {
			t.Fatalf("entry.Valuations = %+v, want populated valuation snapshot", entry.Valuations)
		}
	}

	// Reopen requires sales.day_close.reopen and non-empty reason.
	mgrReopen := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/reopen", "mgr-a", map[string]any{
		"reason": "need change",
	})
	if mgrReopen.StatusCode != http.StatusForbidden {
		t.Fatalf("site_manager reopen status = %d, want 403", mgrReopen.StatusCode)
	}
	_ = mgrReopen.Body.Close()

	blankReasonReopen := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/reopen", "accountant-1", map[string]any{
		"reason": "   ",
	})
	if blankReasonReopen.StatusCode != http.StatusBadRequest {
		t.Fatalf("blank reason reopen status = %d, want 400", blankReasonReopen.StatusCode)
	}
	_ = blankReasonReopen.Body.Close()

	reopenResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/reopen", "accountant-1", map[string]any{
		"reason": "اصلاح مبلغ کارتخوان",
	})
	if reopenResp.StatusCode != http.StatusOK {
		t.Fatalf("reopen status = %d, body = %s", reopenResp.StatusCode, readBodyString(t, reopenResp))
	}
	reopened := decodeBodyMap(t, reopenResp)
	if reopened["status"] != "open" {
		t.Fatalf("reopened day close = %+v", reopened)
	}

	// Reopening an already-open day close returns 409.
	reopenAgain := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/reopen", "accountant-1", map[string]any{
		"reason": "again",
	})
	if reopenAgain.StatusCode != http.StatusConflict {
		t.Fatalf("reopen already-open status = %d, want 409", reopenAgain.StatusCode)
	}
	_ = reopenAgain.Body.Close()

	// Balances return to 0 after reopen.
	if bal, _ := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, cashAccID); bal != 0 {
		t.Fatalf("cashAcc balance after reopen = %d, want 0", bal)
	}
	if bal, _ := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, posAccID); bal != 0 {
		t.Fatalf("posAcc balance after reopen = %d, want 0", bal)
	}

	// Edit amounts while open + add marketplace channel line (unmapped initially).
	editResp := h.req(t, http.MethodPatch, "/api/v1/sales/day-closes/"+dcID, "mgr-a", map[string]any{
		"notes": "اصلاح شده",
		"lines": []map[string]any{
			{"payment_method": "cash", "amount_minor": 600000, "order_count": 12},
			{"payment_method": "card_on_pos", "amount_minor": 1500000, "order_count": 25},
			{"channel_id": snappChannelID, "payment_method": "marketplace", "amount_minor": 300000, "order_count": 5},
		},
	})
	if editResp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH open day close status = %d, body = %s", editResp.StatusCode, readBodyString(t, editResp))
	}
	_ = editResp.Body.Close()

	// Closing without snappfood channel+method mapping returns 400 naming channel and method.
	unmappedChClose := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "mgr-a", map[string]any{})
	if unmappedChClose.StatusCode != http.StatusBadRequest {
		t.Fatalf("close unmapped channel status = %d, want 400", unmappedChClose.StatusCode)
	}
	unmappedChMsg := readBodyString(t, unmappedChClose)
	if !strings.Contains(unmappedChMsg, "marketplace") || !strings.Contains(unmappedChMsg, "اسنپ‌فود") {
		t.Fatalf("unmapped channel error = %q, want channel name and marketplace", unmappedChMsg)
	}

	// Map snappfood channel + marketplace method.
	mapResp3 := h.req(t, http.MethodPut, "/api/v1/sales/sites/"+h.siteA.String()+"/payment-method-accounts", "mgr-a", map[string]any{
		"mappings": []map[string]any{
			{"payment_method": "cash", "money_account_id": cashAcc.ID},
			{"payment_method": "card_on_pos", "money_account_id": posAcc.ID},
			{"payment_method": "marketplace", "channel_id": snappChannelID, "money_account_id": snappAcc.ID},
		},
	})
	if mapResp3.StatusCode != http.StatusOK {
		t.Fatalf("PUT payment-method-accounts 3 status = %d, body = %s", mapResp3.StatusCode, readBodyString(t, mapResp3))
	}
	_ = mapResp3.Body.Close()

	// Close again.
	closeResp2 := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "mgr-a", map[string]any{})
	if closeResp2.StatusCode != http.StatusOK {
		t.Fatalf("re-close day close status = %d, body = %s", closeResp2.StatusCode, readBodyString(t, closeResp2))
	}
	_ = closeResp2.Body.Close()

	// Account balances reflect ONLY the new close.
	if bal, _ := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, cashAccID); bal != 600000 {
		t.Fatalf("cashAcc balance after re-close = %d, want 600000", bal)
	}
	if bal, _ := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, posAccID); bal != 1500000 {
		t.Fatalf("posAcc balance after re-close = %d, want 1500000", bal)
	}
	if bal, _ := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, snappAccID); bal != 300000 {
		t.Fatalf("snappAcc balance after re-close = %d, want 300000", bal)
	}

	// Entry history shows original in (2) + reversal (2) + new in (3) = 7 entries.
	entriesResp2 := h.req(t, http.MethodGet, "/api/v1/entries?source_module=sales&page_size=20", "owner-1", nil)
	if entriesResp2.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/v1/entries 2 status = %d", entriesResp2.StatusCode)
	}
	var entriesPage2 pagination.Result[expenses.Entry]
	if err := json.NewDecoder(entriesResp2.Body).Decode(&entriesPage2); err != nil {
		t.Fatal(err)
	}
	_ = entriesResp2.Body.Close()
	if len(entriesPage2.Items) != 7 {
		t.Fatalf("sales entries history count = %d, want 7", len(entriesPage2.Items))
	}
	var inCount, revCount int
	for _, entry := range entriesPage2.Items {
		switch entry.Type {
		case expenses.EntryTypeIn:
			inCount++
		case expenses.EntryTypeReversal:
			revCount++
			if entry.Nature == nil || *entry.Nature != expenses.NatureSales {
				t.Fatalf("reversal entry nature = %v, want sales", entry.Nature)
			}
			if len(entry.Valuations) == 0 || entry.Valuations[0].Missing {
				t.Fatalf("reversal entry valuations = %+v, want snapshot", entry.Valuations)
			}
		}
	}
	if inCount != 5 || revCount != 2 {
		t.Fatalf("entry counts (in=%d, reversal=%d), want (5, 2)", inCount, revCount)
	}

	// Revisions endpoint records created, closed, reopened, updated, closed.
	revResp := h.req(t, http.MethodGet, "/api/v1/sales/day-closes/"+dcID+"/revisions", "mgr-a", nil)
	if revResp.StatusCode != http.StatusOK {
		t.Fatalf("GET revisions status = %d, body = %s", revResp.StatusCode, readBodyString(t, revResp))
	}
	var revs []map[string]any
	if err := json.NewDecoder(revResp.Body).Decode(&revs); err != nil {
		t.Fatal(err)
	}
	_ = revResp.Body.Close()
	if len(revs) < 5 {
		t.Fatalf("revisions count = %d, want >= 5: %+v", len(revs), revs)
	}
}

func TestDayCloseLateEventAndCustomCutoff(t *testing.T) {
	h := newDayCloseHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), h.orgID)

	// Set custom cutoff 05:00 on siteA; siteB keeps default 04:00.
	patchSite := h.req(t, http.MethodPatch, "/api/v1/structure/sites/"+h.siteA.String(), "owner-1", map[string]any{
		"business_day_cutoff": "05:00",
	})
	if patchSite.StatusCode != http.StatusOK {
		t.Fatalf("PATCH site cutoff status = %d, body = %s", patchSite.StatusCode, readBodyString(t, patchSite))
	}
	_ = patchSite.Body.Close()

	cashAccA, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "صندوق A", SiteID: &h.siteA, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	mapResp := h.req(t, http.MethodPut, "/api/v1/sales/sites/"+h.siteA.String()+"/payment-method-accounts", "owner-1", map[string]any{
		"mappings": []map[string]any{
			{"payment_method": "cash", "money_account_id": cashAccA.ID},
		},
	})
	if mapResp.StatusCode != http.StatusOK {
		t.Fatalf("PUT mapping status = %d", mapResp.StatusCode)
	}
	_ = mapResp.Body.Close()

	// Late event at 01:30 Tehran on 2026-11-16 attributes to 2026-11-15 under cutoff.
	createResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "owner-1", map[string]any{
		"site_id":     h.siteA.String(),
		"occurred_at": "2026-11-16T01:30:00+03:30",
		"lines": []map[string]any{
			{"payment_method": "cash", "amount_minor": 100000},
		},
	})
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST day-closes late event status = %d, body = %s", createResp.StatusCode, readBodyString(t, createResp))
	}
	dc := decodeBodyMap(t, createResp)
	if dc["business_date"] != "2026-11-15" {
		t.Fatalf("business_date = %v, want 2026-11-15", dc["business_date"])
	}
	dcID, _ := dc["id"].(string)

	closeResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "owner-1", map[string]any{})
	if closeResp.StatusCode != http.StatusOK {
		t.Fatalf("close late day close status = %d, body = %s", closeResp.StatusCode, readBodyString(t, closeResp))
	}
	_ = closeResp.Body.Close()

	entriesResp := h.req(t, http.MethodGet, "/api/v1/entries?source_module=sales", "owner-1", nil)
	if entriesResp.StatusCode != http.StatusOK {
		t.Fatal(entriesResp.StatusCode)
	}
	var entriesPage pagination.Result[expenses.Entry]
	_ = json.NewDecoder(entriesResp.Body).Decode(&entriesPage)
	_ = entriesResp.Body.Close()
	if len(entriesPage.Items) != 1 {
		t.Fatalf("entries count = %d, want 1", len(entriesPage.Items))
	}
	wantDate, _ := businessday.ParseDate("2026-11-15")
	wantEnd := businessday.BusinessDayEnd(wantDate, 5*time.Hour).UTC()
	if !entriesPage.Items[0].OccurredAt.UTC().Equal(wantEnd) {
		t.Fatalf("posted entry OccurredAt = %s, want %s", entriesPage.Items[0].OccurredAt.UTC(), wantEnd)
	}
}

func TestDayCloseSiteScopeContract(t *testing.T) {
	h := newDayCloseHarness(t)

	// Owner creates one day close on siteA and one on siteB.
	rA := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "owner-1", map[string]any{
		"site_id":       h.siteA.String(),
		"business_date": "2026-11-15",
		"lines":         []map[string]any{},
	})
	if rA.StatusCode != http.StatusCreated {
		t.Fatalf("create dcA status = %d, body = %s", rA.StatusCode, readBodyString(t, rA))
	}
	dcA := decodeBodyMap(t, rA)
	dcAID, _ := dcA["id"].(string)

	rB := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "owner-1", map[string]any{
		"site_id":       h.siteB.String(),
		"business_date": "2026-11-15",
		"lines":         []map[string]any{},
	})
	if rB.StatusCode != http.StatusCreated {
		t.Fatalf("create dcB status = %d, body = %s", rB.StatusCode, readBodyString(t, rB))
	}
	dcB := decodeBodyMap(t, rB)
	dcBID, _ := dcB["id"].(string)

	// mgr-a (scoped to siteA) lists only siteA's day closes.
	listResp := h.req(t, http.MethodGet, "/api/v1/sales/day-closes", "mgr-a", nil)
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("mgr-a list status = %d, body = %s", listResp.StatusCode, readBodyString(t, listResp))
	}
	var listPage pagination.Result[map[string]any]
	if err := json.NewDecoder(listResp.Body).Decode(&listPage); err != nil {
		t.Fatal(err)
	}
	_ = listResp.Body.Close()
	if len(listPage.Items) != 1 || listPage.Items[0]["id"] != dcAID {
		t.Fatalf("mgr-a list items = %+v, want only dcA (%s)", listPage.Items, dcAID)
	}

	// mgr-a targeting siteB is denied (403) across all operations.
	for _, tc := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/sales/day-closes?site_id=" + h.siteB.String(), nil},
		{http.MethodGet, "/api/v1/sales/day-closes/" + dcBID, nil},
		{http.MethodGet, "/api/v1/sales/day-closes/" + dcBID + "/revisions", nil},
		{http.MethodPost, "/api/v1/sales/day-closes", map[string]any{"site_id": h.siteB.String(), "business_date": "2026-11-16", "lines": []map[string]any{}}},
		{http.MethodPatch, "/api/v1/sales/day-closes/" + dcBID, map[string]any{"notes": "nope"}},
		{http.MethodPost, "/api/v1/sales/day-closes/" + dcBID + "/close", map[string]any{}},
		{http.MethodGet, "/api/v1/sales/sites/" + h.siteB.String() + "/payment-method-accounts", nil},
		{http.MethodPut, "/api/v1/sales/sites/" + h.siteB.String() + "/payment-method-accounts", map[string]any{"mappings": []any{}}},
	} {
		resp := h.req(t, tc.method, tc.path, "mgr-a", tc.body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("%s %s as siteA-only mgr returned %d, want 403", tc.method, tc.path, resp.StatusCode)
		}
	}
}
