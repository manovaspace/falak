package sales_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/notifications"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type dayCloseTestHarness struct {
	app        *fiber.App
	db         *sql.DB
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
	assign("cashier-a", string(identity.RoleCashier), identity.ScopeSite, siteA.String())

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
	notifStore := notifications.NewPostgresStore(db)
	discStore := discrepancies.NewPostgresStore(db).WithNotifications(
		httpapi.NewDiscrepancyNotifierPort(notifStore),
		httpapi.NewDiscrepancyRecipientPort(access),
	)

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
		Database:           db,
		ExpenseStore:       expenseStore,
		AccessStore:        access,
		StructureStore:     structStore,
		PartyStore:         partyStore,
		SalesStore:         salesStore,
		DiscrepancyStore:   discStore,
		NotificationStore:  notifStore,
		SalesDiscrepancies: testSalesDiscrepancyAdapter{port: discrepancies.NewPort(discStore)},
		Entitlements:       entStore,
		Subscriptions:      entStore,
		Authenticator:      auth,
		RatesStore:         ratesStore,
	})

	return dayCloseTestHarness{
		app:        app,
		db:         db,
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
		"site_id":            h.siteA.String(),
		"business_date":      "2026-11-15",
		"counted_cash_minor": 500000,
		"notes":              "شیفت شب",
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

	// Accountant is read-only: can read day closes, cannot create, edit, finalize, or reopen (403).
	acctList := h.req(t, http.MethodGet, "/api/v1/sales/day-closes", "accountant-1", nil)
	if acctList.StatusCode != http.StatusOK {
		t.Fatalf("accountant list status = %d, want 200", acctList.StatusCode)
	}
	_ = acctList.Body.Close()

	acctGet := h.req(t, http.MethodGet, "/api/v1/sales/day-closes/"+dcID, "accountant-1", nil)
	if acctGet.StatusCode != http.StatusOK {
		t.Fatalf("accountant get status = %d, want 200", acctGet.StatusCode)
	}
	_ = acctGet.Body.Close()

	acctCreate := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "accountant-1", map[string]any{
		"site_id":       h.siteA.String(),
		"business_date": "2026-11-16",
		"lines":         []map[string]any{},
	})
	if acctCreate.StatusCode != http.StatusForbidden {
		t.Fatalf("accountant create status = %d, want 403", acctCreate.StatusCode)
	}
	_ = acctCreate.Body.Close()

	acctPatch := h.req(t, http.MethodPatch, "/api/v1/sales/day-closes/"+dcID, "accountant-1", map[string]any{
		"notes": "forbidden",
	})
	if acctPatch.StatusCode != http.StatusForbidden {
		t.Fatalf("accountant patch status = %d, want 403", acctPatch.StatusCode)
	}
	_ = acctPatch.Body.Close()

	acctClose := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "accountant-1", map[string]any{})
	if acctClose.StatusCode != http.StatusForbidden {
		t.Fatalf("accountant close status = %d, want 403", acctClose.StatusCode)
	}
	_ = acctClose.Body.Close()

	// Cashier has sales.day_close.finalize: closing with missing mapping for card_on_pos reaches validation (400 naming card_on_pos).
	missingMapClose := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "cashier-a", map[string]any{})
	if missingMapClose.StatusCode != http.StatusBadRequest {
		t.Fatalf("cashier close with missing mapping status = %d, want 400; body = %s", missingMapClose.StatusCode, readBodyString(t, missingMapClose))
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

	// Cashier finalizes day close.
	closeResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "cashier-a", map[string]any{})
	if closeResp.StatusCode != http.StatusOK {
		t.Fatalf("cashier close day close status = %d, body = %s", closeResp.StatusCode, readBodyString(t, closeResp))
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

	// Reopen requires sales.day_close.reopen and non-empty reason:
	// cashier and accountant are forbidden (403); site_manager succeeds (200).
	cashierReopen := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/reopen", "cashier-a", map[string]any{
		"reason": "need change",
	})
	if cashierReopen.StatusCode != http.StatusForbidden {
		t.Fatalf("cashier reopen status = %d, want 403", cashierReopen.StatusCode)
	}
	_ = cashierReopen.Body.Close()

	acctReopen := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/reopen", "accountant-1", map[string]any{
		"reason": "need change",
	})
	if acctReopen.StatusCode != http.StatusForbidden {
		t.Fatalf("accountant reopen status = %d, want 403", acctReopen.StatusCode)
	}
	_ = acctReopen.Body.Close()

	blankReasonReopen := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/reopen", "mgr-a", map[string]any{
		"reason": "   ",
	})
	if blankReasonReopen.StatusCode != http.StatusBadRequest {
		t.Fatalf("blank reason reopen status = %d, want 400", blankReasonReopen.StatusCode)
	}
	_ = blankReasonReopen.Body.Close()

	reopenResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/reopen", "mgr-a", map[string]any{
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
	reopenAgain := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/reopen", "mgr-a", map[string]any{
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
		"notes":              "اصلاح شده",
		"counted_cash_minor": 600000,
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
		"site_id":            h.siteA.String(),
		"occurred_at":        "2026-11-16T01:30:00+03:30",
		"counted_cash_minor": 100000,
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

type testSalesDiscrepancyAdapter struct{ port discrepancies.Port }

func (a testSalesDiscrepancyAdapter) OpenCashOverShortDiscrepancy(ctx context.Context, input sales.CashOverShortDiscrepancyInput) (uuid.UUID, error) {
	tx, ok := database.TxFrom(ctx)
	if !ok {
		return uuid.Nil, fmt.Errorf("missing transaction in context")
	}
	detectedAt := input.OccurredAt.UTC()
	siteID := input.SiteID
	created, err := a.port.OpenTx(ctx, tx, discrepancies.OpenInput{
		SiteID:       &siteID,
		Kind:         discrepancies.KindCashOverShort,
		SourceRefs:   []refs.Ref{{Module: "sales", Type: "day_close", ID: input.DayCloseID, Version: int64(input.Version)}},
		Expected:     strconv.FormatInt(input.ExpectedMinor, 10),
		Actual:       strconv.FormatInt(input.ActualMinor, 10),
		Difference:   strconv.FormatInt(input.OverShortMinor, 10),
		Unit:         input.Unit,
		DetectedAt:   &detectedAt,
		AssignedRole: "site_manager",
	})
	if err != nil {
		return uuid.Nil, err
	}
	return created.ID, nil
}

func (a testSalesDiscrepancyAdapter) CloseBySource(ctx context.Context, source, closingRef refs.Ref, actor, note string) (int, error) {
	tx, ok := database.TxFrom(ctx)
	if !ok {
		return 0, fmt.Errorf("missing transaction in context")
	}
	return a.port.CloseBySourceTx(ctx, tx, source, closingRef, actor, note)
}

func (a testSalesDiscrepancyAdapter) DiscrepanciesByDayClose(ctx context.Context, dayCloseIDs []uuid.UUID) ([]sales.DayCloseDiscrepancyRef, error) {
	raw, err := a.port.DiscrepanciesBySourceRecords(ctx, "sales", "day_close", dayCloseIDs)
	if err != nil {
		return nil, err
	}
	out := make([]sales.DayCloseDiscrepancyRef, len(raw))
	for i, r := range raw {
		out[i] = sales.DayCloseDiscrepancyRef{
			DiscrepancyID: r.DiscrepancyID,
			DayCloseID:    r.SourceRecordID,
			Version:       r.SourceVersion,
		}
	}
	return out, nil
}

func TestDayCloseCashCountOverShortAndReopen(t *testing.T) {
	h := newDayCloseHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), h.orgID)

	bankAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind:         expenses.KindBankAccount,
		Label:        "بانک مرکزی",
		Currency:     "IRR",
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	cashAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind:         expenses.KindCashBox,
		Label:        "صندوق شعبه اصلی",
		SiteID:       &h.siteA,
		Currency:     "IRR",
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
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
		t.Fatal(err)
	}

	// Map cash and card_on_pos.
	mapResp := h.req(t, http.MethodPut, "/api/v1/sales/sites/"+h.siteA.String()+"/payment-method-accounts", "mgr-a", map[string]any{
		"mappings": []map[string]any{
			{"payment_method": "cash", "money_account_id": cashAcc.ID},
			{"payment_method": "card_on_pos", "money_account_id": posAcc.ID},
		},
	})
	if mapResp.StatusCode != http.StatusOK {
		t.Fatalf("PUT mappings status = %d, body = %s", mapResp.StatusCode, readBodyString(t, mapResp))
	}
	_ = mapResp.Body.Close()

	// Opening cash balance before 2026-11-15 window (04:00 Tehran = 00:30 UTC): 100,000 toman = 1,000,000 minor units.
	tBefore := "2026-11-14T20:00:00+03:30"
	tr1 := h.req(t, http.MethodPost, "/api/v1/transfers", "owner-1", map[string]any{
		"money_account_id":    bankAcc.ID,
		"to_money_account_id": cashAcc.ID,
		"amount":              "100000",
		"occurred_at":         tBefore,
	})
	if tr1.StatusCode != http.StatusCreated {
		t.Fatalf("opening transfer status = %d, body = %s", tr1.StatusCode, readBodyString(t, tr1))
	}
	_ = tr1.Body.Close()

	// Mid-day cash-in transfer during 2026-11-15 window: 20,000 toman = 200,000 minor units.
	tDuring := "2026-11-15T12:00:00+03:30"
	tr2 := h.req(t, http.MethodPost, "/api/v1/transfers", "owner-1", map[string]any{
		"money_account_id":    bankAcc.ID,
		"to_money_account_id": cashAcc.ID,
		"amount":              "20000",
		"occurred_at":         tDuring,
	})
	if tr2.StatusCode != http.StatusCreated {
		t.Fatalf("mid-day transfer status = %d, body = %s", tr2.StatusCode, readBodyString(t, tr2))
	}
	_ = tr2.Body.Close()

	// Mid-day cash-out expense payment from cash_box during 2026-11-15: 5,000 toman = 50,000 minor units.
	catsResp := h.req(t, http.MethodGet, "/api/v1/expense-categories", "owner-1", nil)
	if catsResp.StatusCode != http.StatusOK {
		t.Fatalf("GET categories status = %d", catsResp.StatusCode)
	}
	var cats []map[string]any
	_ = json.NewDecoder(catsResp.Body).Decode(&cats)
	_ = catsResp.Body.Close()
	if len(cats) == 0 {
		t.Fatal("no expense categories seeded")
	}
	var outCatID string
	for _, cat := range cats {
		if cat["nature"] == "operating" {
			outCatID, _ = cat["id"].(string)
			break
		}
	}
	if outCatID == "" {
		t.Fatal("no operating category found")
	}
	expResp := h.req(t, http.MethodPost, "/api/v1/entries", "owner-1", map[string]any{
		"type":        "out",
		"title":       "خرید یخ",
		"category_id": outCatID,
		"amount":      "5000",
		"occurred_at": tDuring,
		"site_id":     h.siteA.String(),
	})
	if expResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST out entry status = %d, body = %s", expResp.StatusCode, readBodyString(t, expResp))
	}
	expObj := decodeBodyMap(t, expResp)
	expID, _ := expObj["id"].(string)

	payResp := h.req(t, http.MethodPost, "/api/v1/payments", "owner-1", map[string]any{
		"direction":        "out",
		"money_account_id": cashAcc.ID,
		"amount":           "5000",
		"paid_at":          tDuring,
		"method":           "cash",
		"allocations": []map[string]any{
			{"entry_id": expID, "amount": "5000"},
		},
	})
	if payResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST payment status = %d, body = %s", payResp.StatusCode, readBodyString(t, payResp))
	}
	_ = payResp.Body.Close()

	// Expected cash = opening (1,000,000) + cashSales (500,000) + cashIn (200,000) - cashOut (50,000) = 1,650,000.
	// Counted cash = 1,530,000 -> short by 120,000 (-120,000).
	createResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "cashier-a", map[string]any{
		"site_id":            h.siteA.String(),
		"business_date":      "2026-11-15",
		"counted_cash_minor": 1530000,
		"lines": []map[string]any{
			{"payment_method": "cash", "amount_minor": 500000},
			{"payment_method": "card_on_pos", "amount_minor": 1200000},
		},
	})
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST day-closes status = %d, body = %s", createResp.StatusCode, readBodyString(t, createResp))
	}
	created := decodeBodyMap(t, createResp)
	dcID, _ := created["id"].(string)

	// Close day close (uses defaulted opening_cash_minor=1,000,000 and saved counted_cash_minor=1,530,000).
	closeResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "mgr-a", map[string]any{
		"difference_note": "کسری شمارش شیفت",
	})
	if closeResp.StatusCode != http.StatusOK {
		t.Fatalf("close day close status = %d, body = %s", closeResp.StatusCode, readBodyString(t, closeResp))
	}
	closedDC := decodeBodyMap(t, closeResp)
	if int64(closedDC["opening_cash_minor"].(float64)) != 1000000 {
		t.Fatalf("opening_cash_minor = %v, want 1000000", closedDC["opening_cash_minor"])
	}
	if int64(closedDC["expected_cash_minor"].(float64)) != 1650000 {
		t.Fatalf("expected_cash_minor = %v, want 1650000", closedDC["expected_cash_minor"])
	}
	if int64(closedDC["counted_cash_minor"].(float64)) != 1530000 {
		t.Fatalf("counted_cash_minor = %v, want 1530000", closedDC["counted_cash_minor"])
	}
	if int64(closedDC["over_short_minor"].(float64)) != -120000 {
		t.Fatalf("over_short_minor = %v, want -120000", closedDC["over_short_minor"])
	}
	if closedDC["cash_box_id"] != cashAcc.ID {
		t.Fatalf("cash_box_id = %v, want %s", closedDC["cash_box_id"], cashAcc.ID)
	}
	discID, _ := closedDC["discrepancy_id"].(string)
	if discID == "" {
		t.Fatalf("expected non-empty discrepancy_id, got %+v", closedDC)
	}

	// Cash box derived balance after adjustment equals counted_cash_minor (1,530,000).
	balAfterClose, err := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, cashAccID)
	if err != nil {
		t.Fatal(err)
	}
	if balAfterClose != 1530000 {
		t.Fatalf("cashBox derived balance = %d, want 1530000", balAfterClose)
	}

	// Verify one adjustment (out) entry was created on cash_box.
	adjResp := h.req(t, http.MethodGet, "/api/v1/entries?source_module=sales&type=adjustment", "owner-1", nil)
	if adjResp.StatusCode != http.StatusOK {
		t.Fatalf("GET adjustment entries status = %d", adjResp.StatusCode)
	}
	var adjPage pagination.Result[expenses.Entry]
	if err := json.NewDecoder(adjResp.Body).Decode(&adjPage); err != nil {
		t.Fatal(err)
	}
	_ = adjResp.Body.Close()
	if len(adjPage.Items) != 1 {
		t.Fatalf("adjustment entries count = %d, want 1", len(adjPage.Items))
	}
	if adjPage.Items[0].AdjustmentDirection == nil || *adjPage.Items[0].AdjustmentDirection != "out" {
		t.Fatalf("adjustment_direction = %v, want out", adjPage.Items[0].AdjustmentDirection)
	}
	if adjPage.Items[0].AmountMinorUnits != "120000" {
		t.Fatalf("adjustment amount_minor_units = %q, want 120000", adjPage.Items[0].AmountMinorUnits)
	}

	// Verify discrepancy is open, cash_over_short, assigned to site_manager.
	discResp := h.req(t, http.MethodGet, "/api/v1/discrepancies/"+discID, "mgr-a", nil)
	if discResp.StatusCode != http.StatusOK {
		t.Fatalf("GET discrepancy status = %d, body = %s", discResp.StatusCode, readBodyString(t, discResp))
	}
	discObj := decodeBodyMap(t, discResp)
	if discObj["kind"] != "cash_over_short" || discObj["status"] != "open" || discObj["assigned_role"] != "site_manager" {
		t.Fatalf("discrepancy = %+v", discObj)
	}
	trimZeroDec := func(v any) string {
		s, _ := v.(string)
		if strings.Contains(s, ".") {
			s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
		}
		return s
	}
	if trimZeroDec(discObj["expected"]) != "1650000" || trimZeroDec(discObj["actual"]) != "1530000" || trimZeroDec(discObj["difference"]) != "-120000" {
		t.Fatalf("discrepancy amounts = %+v", discObj)
	}

	// Verify site_manager received notification for the opened discrepancy.
	notifResp := h.req(t, http.MethodGet, "/api/v1/me/notifications", "mgr-a", nil)
	if notifResp.StatusCode != http.StatusOK {
		t.Fatalf("GET notifications status = %d", notifResp.StatusCode)
	}
	var notifPage pagination.Result[notifications.Notification]
	_ = json.NewDecoder(notifResp.Body).Decode(&notifPage)
	_ = notifResp.Body.Close()
	if len(notifPage.Items) == 0 {
		t.Fatalf("expected site_manager (mgr-a) to receive discrepancy notification, got 0")
	}

	// Reopen reverses sales entries, voids adjustment entry, and auto-closes the discrepancy.
	reopenResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/reopen", "mgr-a", map[string]any{
		"reason": "تصحیح شمارش صندوق",
	})
	if reopenResp.StatusCode != http.StatusOK {
		t.Fatalf("reopen status = %d, body = %s", reopenResp.StatusCode, readBodyString(t, reopenResp))
	}
	_ = reopenResp.Body.Close()

	balAfterReopen, err := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, cashAccID)
	if err != nil {
		t.Fatal(err)
	}
	// Opening (1,000,000) + transfer in (200,000) - out payment (50,000) = 1,150,000.
	if balAfterReopen != 1150000 {
		t.Fatalf("cashBox balance after reopen = %d, want 1150000", balAfterReopen)
	}

	// Discrepancy is now resolved.
	discAfterReopenResp := h.req(t, http.MethodGet, "/api/v1/discrepancies/"+discID, "mgr-a", nil)
	if discAfterReopenResp.StatusCode != http.StatusOK {
		t.Fatalf("GET discrepancy after reopen status = %d", discAfterReopenResp.StatusCode)
	}
	discAfterReopen := decodeBodyMap(t, discAfterReopenResp)
	if discAfterReopen["status"] != "resolved" {
		t.Fatalf("discrepancy status after reopen = %v, want resolved", discAfterReopen["status"])
	}

	// Update counted_cash_minor to the exact expected 1,650,000 and re-close.
	recloseResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "mgr-a", map[string]any{
		"counted_cash_minor": 1650000,
	})
	if recloseResp.StatusCode != http.StatusOK {
		t.Fatalf("re-close status = %d, body = %s", recloseResp.StatusCode, readBodyString(t, recloseResp))
	}
	reclosed := decodeBodyMap(t, recloseResp)
	if int64(reclosed["over_short_minor"].(float64)) != 0 {
		t.Fatalf("over_short_minor after exact count = %v, want 0", reclosed["over_short_minor"])
	}
	if reclosed["discrepancy_id"] != nil {
		t.Fatalf("expected nil discrepancy_id after exact count, got %v", reclosed["discrepancy_id"])
	}
	balAfterReclose, err := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, cashAccID)
	if err != nil {
		t.Fatal(err)
	}
	if balAfterReclose != 1650000 {
		t.Fatalf("cashBox balance after re-close = %d, want 1650000", balAfterReclose)
	}

	// Original discrepancy remains resolved and no new open discrepancies exist.
	openDiscsResp := h.req(t, http.MethodGet, "/api/v1/discrepancies?status=open&kind=cash_over_short", "mgr-a", nil)
	if openDiscsResp.StatusCode != http.StatusOK {
		t.Fatalf("GET open discrepancies status = %d", openDiscsResp.StatusCode)
	}
	var openPage pagination.Result[discrepancies.Discrepancy]
	_ = json.NewDecoder(openDiscsResp.Body).Decode(&openPage)
	_ = openDiscsResp.Body.Close()
	if len(openPage.Items) != 0 {
		t.Fatalf("expected 0 open cash_over_short discrepancies, got %d", len(openPage.Items))
	}
}

func TestDayCloseTipsHeldForOthersAndSeparateTipBox(t *testing.T) {
	h := newDayCloseHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), h.orgID)

	bankAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindBankAccount, Label: "بانک", Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	cashAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "صندوق", SiteID: &h.siteA, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	cashAccID := uuid.MustParse(cashAcc.ID)

	isTipTrue := true
	tipBoxAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "صندوق انعام", SiteID: &h.siteA, IsTipBox: true, Currency: "IRR", ActorSubject: "setup",
	})
	_ = isTipTrue
	if err != nil {
		t.Fatal(err)
	}
	tipBoxID := uuid.MustParse(tipBoxAcc.ID)

	posAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindPOSTerminal, Label: "کارتخوان", SiteID: &h.siteA, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	posAccID := uuid.MustParse(posAcc.ID)

	// Site B has a cash box, NO tip box.
	cashAccB, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "صندوق شعبه ۲", SiteID: &h.siteB, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Create two staff person parties (Ali & Sara).
	createPerson := func(name string) string {
		r := h.req(t, http.MethodPost, "/api/v1/parties", "owner-1", map[string]any{
			"kind": "person", "display_name": name,
		})
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("create party %s status = %d, body = %s", name, r.StatusCode, readBodyString(t, r))
		}
		return decodeBodyMap(t, r)["id"].(string)
	}
	aliID := createPerson("علی کارمند")
	saraID := createPerson("سارا کارمند")

	// Seed tip box opening balance: 10,000 toman = 100,000 minor units before 2026-11-15 window.
	trTip := h.req(t, http.MethodPost, "/api/v1/transfers", "owner-1", map[string]any{
		"money_account_id":    bankAcc.ID,
		"to_money_account_id": tipBoxAcc.ID,
		"amount":              "10000",
		"occurred_at":         "2026-11-14T20:00:00+03:30",
	})
	if trTip.StatusCode != http.StatusCreated {
		t.Fatalf("tip box opening transfer status = %d, body = %s", trTip.StatusCode, readBodyString(t, trTip))
	}
	_ = trTip.Body.Close()

	// Configure payment method mappings on siteA and siteB.
	for siteID, mappings := range map[uuid.UUID][]map[string]any{
		h.siteA: {
			{"payment_method": "cash", "money_account_id": cashAcc.ID},
			{"payment_method": "card_on_pos", "money_account_id": posAcc.ID},
		},
		h.siteB: {
			{"payment_method": "cash", "money_account_id": cashAccB.ID},
		},
	} {
		mr := h.req(t, http.MethodPut, "/api/v1/sales/sites/"+siteID.String()+"/payment-method-accounts", "owner-1", map[string]any{
			"mappings": mappings,
		})
		if mr.StatusCode != http.StatusOK {
			t.Fatalf("PUT mapping site %s status = %d", siteID, mr.StatusCode)
		}
		_ = mr.Body.Close()
	}

	// Closing on siteB with cash tips > 0 fails 400 (no active tip box on siteB).
	dcBResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "owner-1", map[string]any{
		"site_id":       h.siteB.String(),
		"business_date": "2026-11-15",
		"lines":         []map[string]any{{"payment_method": "cash", "amount_minor": 100000}},
		"tips":          []map[string]any{{"payment_method": "cash", "amount_minor": 20000}},
	})
	if dcBResp.StatusCode != http.StatusCreated {
		t.Fatalf("create dcB status = %d, body = %s", dcBResp.StatusCode, readBodyString(t, dcBResp))
	}
	dcBID := decodeBodyMap(t, dcBResp)["id"].(string)
	closeBResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcBID+"/close", "owner-1", map[string]any{})
	if closeBResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("close siteB without tip box status = %d, want 400; body = %s", closeBResp.StatusCode, readBodyString(t, closeBResp))
	}
	_ = closeBResp.Body.Close()

	// Create and close day close on siteA with cash/card sales AND shared + person tips, plus separate counts.
	dcAResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "mgr-a", map[string]any{
		"site_id":               h.siteA.String(),
		"business_date":         "2026-11-15",
		"counted_cash_minor":    400000, // cash box matches expected 400,000 exactly (over_short=0)
		"tip_box_counted_minor": 185000, // tip box expected = 100,000 + 50,000 + 30,000 = 180,000 (+5,000 over)
		"lines": []map[string]any{
			{"payment_method": "cash", "amount_minor": 400000},
			{"payment_method": "card_on_pos", "amount_minor": 800000},
		},
		"tips": []map[string]any{
			{"payment_method": "cash", "split_mode": "shared", "amount_minor": 50000},
			{"payment_method": "cash", "person_party_id": aliID, "amount_minor": 30000},
			{"payment_method": "card_on_pos", "person_party_id": saraID, "amount_minor": 40000},
		},
	})
	if dcAResp.StatusCode != http.StatusCreated {
		t.Fatalf("create dcA status = %d, body = %s", dcAResp.StatusCode, readBodyString(t, dcAResp))
	}
	dcA := decodeBodyMap(t, dcAResp)
	dcAID := dcA["id"].(string)
	if int64(dcA["tips_total_minor"].(float64)) != 120000 {
		t.Fatalf("tips_total_minor = %v, want 120000", dcA["tips_total_minor"])
	}

	closeAResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcAID+"/close", "mgr-a", map[string]any{
		"difference_note": "اضافه انعام نقدی",
	})
	if closeAResp.StatusCode != http.StatusOK {
		t.Fatalf("close dcA status = %d, body = %s", closeAResp.StatusCode, readBodyString(t, closeAResp))
	}
	closedA := decodeBodyMap(t, closeAResp)
	if int64(closedA["over_short_minor"].(float64)) != 0 {
		t.Fatalf("cash box over_short_minor = %v, want 0", closedA["over_short_minor"])
	}
	if int64(closedA["tip_box_opening_minor"].(float64)) != 100000 {
		t.Fatalf("tip_box_opening_minor = %v, want 100000", closedA["tip_box_opening_minor"])
	}
	if int64(closedA["tip_box_expected_minor"].(float64)) != 180000 {
		t.Fatalf("tip_box_expected_minor = %v, want 180000", closedA["tip_box_expected_minor"])
	}
	if int64(closedA["tip_box_over_short_minor"].(float64)) != 5000 {
		t.Fatalf("tip_box_over_short_minor = %v, want 5000", closedA["tip_box_over_short_minor"])
	}
	if closedA["tip_box_id"] != tipBoxAcc.ID {
		t.Fatalf("tip_box_id = %v, want %s", closedA["tip_box_id"], tipBoxAcc.ID)
	}

	// Verify account balances: cashBox = 400,000; tipBox = 185,000 (180,000 + 5,000 adjustment); posAcc = 840,000.
	if b, _ := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, cashAccID); b != 400000 {
		t.Fatalf("cashBox balance = %d, want 400000", b)
	}
	if b, _ := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, tipBoxID); b != 185000 {
		t.Fatalf("tipBox balance = %d, want 185000", b)
	}
	if b, _ := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, posAccID); b != 840000 {
		t.Fatalf("posAcc balance = %d, want 840000", b)
	}

	// Tips must appear ONLY under nature=held_for_others, NEVER under nature=sales or nature=staff.
	salesEntriesResp := h.req(t, http.MethodGet, "/api/v1/entries?nature=sales&page_size=20", "owner-1", nil)
	var salesPage pagination.Result[expenses.Entry]
	_ = json.NewDecoder(salesEntriesResp.Body).Decode(&salesPage)
	_ = salesEntriesResp.Body.Close()
	if len(salesPage.Items) != 2 {
		t.Fatalf("nature=sales entries = %d, want 2", len(salesPage.Items))
	}
	var salesSum int64
	for _, e := range salesPage.Items {
		v, _ := strconv.ParseInt(e.AmountMinorUnits, 10, 64)
		salesSum += v
	}
	if salesSum != 1200000 {
		t.Fatalf("nature=sales sum = %d, want 1200000", salesSum)
	}

	staffEntriesResp := h.req(t, http.MethodGet, "/api/v1/entries?nature=staff&page_size=20", "owner-1", nil)
	var staffPage pagination.Result[expenses.Entry]
	_ = json.NewDecoder(staffEntriesResp.Body).Decode(&staffPage)
	_ = staffEntriesResp.Body.Close()
	if len(staffPage.Items) != 0 {
		t.Fatalf("nature=staff entries = %d, want 0", len(staffPage.Items))
	}

	tipsEntriesResp := h.req(t, http.MethodGet, "/api/v1/entries?nature=held_for_others&page_size=20", "owner-1", nil)
	var tipsPage pagination.Result[expenses.Entry]
	_ = json.NewDecoder(tipsEntriesResp.Body).Decode(&tipsPage)
	_ = tipsEntriesResp.Body.Close()
	if len(tipsPage.Items) != 3 {
		t.Fatalf("nature=held_for_others entries = %d, want 3", len(tipsPage.Items))
	}
	var sharedSum, aliSum, saraSum int64
	for _, e := range tipsPage.Items {
		v, _ := strconv.ParseInt(e.AmountMinorUnits, 10, 64)
		switch {
		case e.PersonPartyID == nil:
			sharedSum += v
		case *e.PersonPartyID == aliID:
			aliSum += v
		case *e.PersonPartyID == saraID:
			saraSum += v
		}
	}
	if sharedSum != 50000 || aliSum != 30000 || saraSum != 40000 {
		t.Fatalf("tip splits = (shared=%d, ali=%d, sara=%d), want (50000, 30000, 40000)", sharedSum, aliSum, saraSum)
	}

	// Reopening reverses both sales and tips entries.
	reopenA := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcAID+"/reopen", "mgr-a", map[string]any{
		"reason": "اصلاح انعام",
	})
	if reopenA.StatusCode != http.StatusOK {
		t.Fatalf("reopenA status = %d, body = %s", reopenA.StatusCode, readBodyString(t, reopenA))
	}
	_ = reopenA.Body.Close()
	if b, _ := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, tipBoxID); b != 100000 {
		t.Fatalf("tipBox balance after reopen = %d, want 100000", b)
	}
	if b, _ := expenses.DeriveAccountBalance(orgCtx, h.expenseDB, posAccID); b != 0 {
		t.Fatalf("posAcc balance after reopen = %d, want 0", b)
	}
}

func TestDayCloseCashAndTipsSiteScopeContract(t *testing.T) {
	h := newDayCloseHarness(t)

	// Owner creates a day close on siteB.
	rB := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "owner-1", map[string]any{
		"site_id":       h.siteB.String(),
		"business_date": "2026-11-15",
		"lines":         []map[string]any{},
	})
	if rB.StatusCode != http.StatusCreated {
		t.Fatalf("create dcB status = %d, body = %s", rB.StatusCode, readBodyString(t, rB))
	}
	dcBID := decodeBodyMap(t, rB)["id"].(string)

	// SiteA-scoped manager cannot update cash counts/tips or close siteB day close (403).
	patchB := h.req(t, http.MethodPatch, "/api/v1/sales/day-closes/"+dcBID, "mgr-a", map[string]any{
		"counted_cash_minor": 100000,
		"tips":               []map[string]any{{"payment_method": "cash", "amount_minor": 10000}},
	})
	_ = patchB.Body.Close()
	if patchB.StatusCode != http.StatusForbidden {
		t.Fatalf("siteA mgr PATCH cash/tips on siteB returned %d, want 403", patchB.StatusCode)
	}

	closeB := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcBID+"/close", "mgr-a", map[string]any{
		"counted_cash_minor": 100000,
	})
	_ = closeB.Body.Close()
	if closeB.StatusCode != http.StatusForbidden {
		t.Fatalf("siteA mgr close with cash count on siteB returned %d, want 403", closeB.StatusCode)
	}

	// Invalid person_party_id on tips is rejected (404).
	badTipResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "mgr-a", map[string]any{
		"site_id":       h.siteA.String(),
		"business_date": "2026-11-16",
		"lines":         []map[string]any{},
		"tips": []map[string]any{
			{"payment_method": "cash", "person_party_id": uuid.NewString(), "amount_minor": 10000},
		},
	})
	_ = badTipResp.Body.Close()
	if badTipResp.StatusCode != http.StatusNotFound {
		t.Fatalf("non-existent person_party_id tip returned %d, want 404", badTipResp.StatusCode)
	}
}

func TestDayCloseDifferenceNoteAndTipBoxDiscrepancy(t *testing.T) {
	h := newDayCloseHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), h.orgID)

	cashAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "صندوق نقدی", SiteID: &h.siteA, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	tipBoxAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "صندوق انعام", SiteID: &h.siteA, IsTipBox: true, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = tipBoxAcc

	mr := h.req(t, http.MethodPut, "/api/v1/sales/sites/"+h.siteA.String()+"/payment-method-accounts", "owner-1", map[string]any{
		"mappings": []map[string]any{
			{"payment_method": "cash", "money_account_id": cashAcc.ID},
		},
	})
	if mr.StatusCode != http.StatusOK {
		t.Fatalf("PUT mapping status = %d", mr.StatusCode)
	}
	_ = mr.Body.Close()

	// 1. Create day close with cash over/short != 0 and tip_box_over_short == 0.
	dcCashResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "mgr-a", map[string]any{
		"site_id":               h.siteA.String(),
		"business_date":         "2026-11-15",
		"counted_cash_minor":    450000, // expected 500,000 -> -50,000 short
		"tip_box_counted_minor": 20000,  // expected 20,000 -> 0
		"lines": []map[string]any{
			{"payment_method": "cash", "amount_minor": 500000},
		},
		"tips": []map[string]any{
			{"payment_method": "cash", "split_mode": "shared", "amount_minor": 20000},
		},
	})
	if dcCashResp.StatusCode != http.StatusCreated {
		t.Fatalf("create dcCash status = %d, body = %s", dcCashResp.StatusCode, readBodyString(t, dcCashResp))
	}
	dcCashID := decodeBodyMap(t, dcCashResp)["id"].(string)

	// Closing without difference_note must fail 400.
	noNote := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcCashID+"/close", "mgr-a", map[string]any{})
	if noNote.StatusCode != http.StatusBadRequest {
		t.Fatalf("close cash diff without difference_note = %d, want 400; body = %s", noNote.StatusCode, readBodyString(t, noNote))
	}
	_ = noNote.Body.Close()

	// Blank difference_note must fail 400.
	blankNote := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcCashID+"/close", "mgr-a", map[string]any{
		"difference_note": "   ",
	})
	if blankNote.StatusCode != http.StatusBadRequest {
		t.Fatalf("close cash diff with blank difference_note = %d, want 400", blankNote.StatusCode)
	}
	_ = blankNote.Body.Close()

	// Closing with difference_note succeeds and stores difference_note.
	closeCash := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcCashID+"/close", "mgr-a", map[string]any{
		"difference_note": "کسری شمارش شیفت شب",
	})
	if closeCash.StatusCode != http.StatusOK {
		t.Fatalf("close cash diff with difference_note = %d, body = %s", closeCash.StatusCode, readBodyString(t, closeCash))
	}
	closedCash := decodeBodyMap(t, closeCash)
	if closedCash["difference_note"] != "کسری شمارش شیفت شب" {
		t.Fatalf("difference_note = %v, want stored note", closedCash["difference_note"])
	}

	getCash := h.req(t, http.MethodGet, "/api/v1/sales/day-closes/"+dcCashID, "mgr-a", nil)
	if getCash.StatusCode != http.StatusOK {
		t.Fatalf("GET dcCash status = %d", getCash.StatusCode)
	}
	gotCash := decodeBodyMap(t, getCash)
	if gotCash["difference_note"] != "کسری شمارش شیفت شب" {
		t.Fatalf("GET difference_note = %v, want stored note", gotCash["difference_note"])
	}

	// 2. Create day close on 2026-11-16 with cash over/short == 0 and tip_box_over_short != 0, plus later both != 0.
	// Note: 2026-11-15 left cashBox=450,000 and tipBox=20,000, so on 2026-11-16:
	// expected cash = 450,000 + 300,000 = 750,000; expected tip box = 20,000 + 25,000 = 45,000.
	dcTipResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "mgr-a", map[string]any{
		"site_id":               h.siteA.String(),
		"business_date":         "2026-11-16",
		"counted_cash_minor":    750000, // expected 750,000 -> 0
		"tip_box_counted_minor": 55000,  // expected 45,000 -> +10,000 over
		"lines": []map[string]any{
			{"payment_method": "cash", "amount_minor": 300000},
		},
		"tips": []map[string]any{
			{"payment_method": "cash", "split_mode": "shared", "amount_minor": 25000},
		},
	})
	if dcTipResp.StatusCode != http.StatusCreated {
		t.Fatalf("create dcTip status = %d, body = %s", dcTipResp.StatusCode, readBodyString(t, dcTipResp))
	}
	dcTipID := decodeBodyMap(t, dcTipResp)["id"].(string)

	// Non-zero tip_box_over_short without difference_note must fail 400.
	noTipNote := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcTipID+"/close", "mgr-a", map[string]any{})
	if noTipNote.StatusCode != http.StatusBadRequest {
		t.Fatalf("close tip diff without difference_note = %d, want 400; body = %s", noTipNote.StatusCode, readBodyString(t, noTipNote))
	}
	_ = noTipNote.Body.Close()

	// Closing with difference_note opens tip-box discrepancy and exposes tip_box_discrepancy_id.
	closeTip := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcTipID+"/close", "mgr-a", map[string]any{
		"difference_note": "اضافه انعام نقدی",
	})
	if closeTip.StatusCode != http.StatusOK {
		t.Fatalf("close tip diff = %d, body = %s", closeTip.StatusCode, readBodyString(t, closeTip))
	}
	closedTip := decodeBodyMap(t, closeTip)
	if closedTip["discrepancy_id"] != nil {
		t.Fatalf("expected nil cash discrepancy_id when cash over_short == 0, got %v", closedTip["discrepancy_id"])
	}
	tipDiscID, _ := closedTip["tip_box_discrepancy_id"].(string)
	if tipDiscID == "" {
		t.Fatalf("expected non-empty tip_box_discrepancy_id, got %+v", closedTip)
	}

	discResp := h.req(t, http.MethodGet, "/api/v1/discrepancies/"+tipDiscID, "mgr-a", nil)
	if discResp.StatusCode != http.StatusOK {
		t.Fatalf("GET tip discrepancy status = %d", discResp.StatusCode)
	}
	discObj := decodeBodyMap(t, discResp)
	if discObj["kind"] != "cash_over_short" || discObj["status"] != "open" || discObj["assigned_role"] != "site_manager" {
		t.Fatalf("tip discrepancy = %+v", discObj)
	}

	// GET /day-closes/:id also returns tip_box_discrepancy_id.
	getTip := h.req(t, http.MethodGet, "/api/v1/sales/day-closes/"+dcTipID, "mgr-a", nil)
	if getTip.StatusCode != http.StatusOK {
		t.Fatalf("GET dcTip status = %d", getTip.StatusCode)
	}
	if gotTip := decodeBodyMap(t, getTip); gotTip["tip_box_discrepancy_id"] != tipDiscID {
		t.Fatalf("GET tip_box_discrepancy_id = %v, want %s", gotTip["tip_box_discrepancy_id"], tipDiscID)
	}

	// Reopening auto-closes tip-box discrepancy and clears difference_note & tip_box_discrepancy_id.
	reopenTip := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcTipID+"/reopen", "mgr-a", map[string]any{
		"reason": "بازشماری انعام",
	})
	if reopenTip.StatusCode != http.StatusOK {
		t.Fatalf("reopen tip dc status = %d, body = %s", reopenTip.StatusCode, readBodyString(t, reopenTip))
	}
	reopenedTip := decodeBodyMap(t, reopenTip)
	if reopenedTip["tip_box_discrepancy_id"] != nil || reopenedTip["difference_note"] != nil {
		t.Fatalf("expected cleared tip_box_discrepancy_id and difference_note on reopen, got %+v", reopenedTip)
	}
	discAfterReopen := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/discrepancies/"+tipDiscID, "mgr-a", nil))
	if discAfterReopen["status"] != "resolved" {
		t.Fatalf("tip discrepancy status after reopen = %v, want resolved", discAfterReopen["status"])
	}

	// Re-close with BOTH cash and tip-box differences -> opens TWO distinct discrepancies.
	recloseBoth := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcTipID+"/close", "mgr-a", map[string]any{
		"counted_cash_minor":    740000, // -10,000 short
		"tip_box_counted_minor": 50000,  // +5,000 over
		"difference_note":       "مغایرت صندوق و انعام",
	})
	if recloseBoth.StatusCode != http.StatusOK {
		t.Fatalf("reclose both diffs status = %d, body = %s", recloseBoth.StatusCode, readBodyString(t, recloseBoth))
	}
	closedBoth := decodeBodyMap(t, recloseBoth)
	cashDisc2, _ := closedBoth["discrepancy_id"].(string)
	tipDisc2, _ := closedBoth["tip_box_discrepancy_id"].(string)
	if cashDisc2 == "" || tipDisc2 == "" || cashDisc2 == tipDisc2 {
		t.Fatalf("expected two distinct discrepancy IDs, got cash=%q tip=%q", cashDisc2, tipDisc2)
	}
}

func readDayCloseDiscrepancyColumns(t *testing.T, h dayCloseTestHarness, dayCloseID string) (sql.NullString, sql.NullString) {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), h.orgID)
	tx, err := database.BeginTx(ctx, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	var cash, tip sql.NullString
	if err := tx.QueryRowContext(ctx, `
		SELECT discrepancy_id::text, tip_box_discrepancy_id::text
		FROM sales.day_closes
		WHERE org_id = $1 AND id = $2`, h.orgID, dayCloseID,
	).Scan(&cash, &tip); err != nil {
		t.Fatalf("read day close discrepancy columns: %v", err)
	}
	return cash, tip
}

// TestDayCloseTipBoxDiscrepancyIDPersisted checks that the cash and tip-box discrepancy ids of one
// close are stored on the day close row, returned by a fresh GET, and cleared with both
// discrepancies closed on reopen (manovaspace/falak#1101).
func TestDayCloseTipBoxDiscrepancyIDPersisted(t *testing.T) {
	h := newDayCloseHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), h.orgID)

	cashAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "صندوق نقدی", SiteID: &h.siteA, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "صندوق انعام", SiteID: &h.siteA, IsTipBox: true, Currency: "IRR", ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	mr := h.req(t, http.MethodPut, "/api/v1/sales/sites/"+h.siteA.String()+"/payment-method-accounts", "owner-1", map[string]any{
		"mappings": []map[string]any{
			{"payment_method": "cash", "money_account_id": cashAcc.ID},
		},
	})
	if mr.StatusCode != http.StatusOK {
		t.Fatalf("PUT mapping status = %d", mr.StatusCode)
	}
	_ = mr.Body.Close()

	// Cash is 50,000 short (expected 500,000) and the tip box is 5,000 over (expected 20,000).
	createResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "mgr-a", map[string]any{
		"site_id":               h.siteA.String(),
		"business_date":         "2026-11-15",
		"counted_cash_minor":    450000,
		"tip_box_counted_minor": 25000,
		"lines": []map[string]any{
			{"payment_method": "cash", "amount_minor": 500000},
		},
		"tips": []map[string]any{
			{"payment_method": "cash", "split_mode": "shared", "amount_minor": 20000},
		},
	})
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", createResp.StatusCode, readBodyString(t, createResp))
	}
	dayCloseID := decodeBodyMap(t, createResp)["id"].(string)

	closeResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dayCloseID+"/close", "mgr-a", map[string]any{
		"difference_note": "مغایرت صندوق و انعام",
	})
	if closeResp.StatusCode != http.StatusOK {
		t.Fatalf("close status = %d, body = %s", closeResp.StatusCode, readBodyString(t, closeResp))
	}
	closed := decodeBodyMap(t, closeResp)
	cashDiscID, _ := closed["discrepancy_id"].(string)
	tipDiscID, _ := closed["tip_box_discrepancy_id"].(string)
	if cashDiscID == "" || tipDiscID == "" || cashDiscID == tipDiscID {
		t.Fatalf("expected two distinct discrepancy ids, got cash=%q tip=%q", cashDiscID, tipDiscID)
	}

	got := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/sales/day-closes/"+dayCloseID, "mgr-a", nil))
	if got["discrepancy_id"] != cashDiscID || got["tip_box_discrepancy_id"] != tipDiscID {
		t.Fatalf("fresh GET discrepancy ids = (%v, %v), want (%s, %s)", got["discrepancy_id"], got["tip_box_discrepancy_id"], cashDiscID, tipDiscID)
	}
	storedCash, storedTip := readDayCloseDiscrepancyColumns(t, h, dayCloseID)
	if storedCash.String != cashDiscID || storedTip.String != tipDiscID {
		t.Fatalf("stored discrepancy ids = (%q, %q), want (%s, %s)", storedCash.String, storedTip.String, cashDiscID, tipDiscID)
	}
	for _, id := range []string{cashDiscID, tipDiscID} {
		d := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/discrepancies/"+id, "mgr-a", nil))
		if d["kind"] != "cash_over_short" || d["status"] != "open" {
			t.Fatalf("discrepancy %s before reopen = %+v", id, d)
		}
	}

	reopenResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dayCloseID+"/reopen", "mgr-a", map[string]any{
		"reason": "بازشماری صندوق و انعام",
	})
	if reopenResp.StatusCode != http.StatusOK {
		t.Fatalf("reopen status = %d, body = %s", reopenResp.StatusCode, readBodyString(t, reopenResp))
	}
	reopened := decodeBodyMap(t, reopenResp)
	if reopened["discrepancy_id"] != nil || reopened["tip_box_discrepancy_id"] != nil {
		t.Fatalf("expected cleared discrepancy ids on reopen, got %+v", reopened)
	}
	storedCash, storedTip = readDayCloseDiscrepancyColumns(t, h, dayCloseID)
	if storedCash.Valid || storedTip.Valid {
		t.Fatalf("stored discrepancy ids after reopen = (%q, %q), want NULL", storedCash.String, storedTip.String)
	}
	for _, id := range []string{cashDiscID, tipDiscID} {
		d := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/discrepancies/"+id, "mgr-a", nil))
		if d["status"] != "resolved" {
			t.Fatalf("discrepancy %s status after reopen = %v, want resolved", id, d["status"])
		}
	}
}

func TestDayCloseOpenLivePreviewAndClosedArtifacts(t *testing.T) {
	h := newDayCloseHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), h.orgID)

	bankAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindBankAccount, Label: "بانک", Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	cashAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "صندوق", SiteID: &h.siteA, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	tipBoxAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "انعام", SiteID: &h.siteA, IsTipBox: true, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	posAcc, err := h.expenseDB.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind: expenses.KindPOSTerminal, Label: "پوز", SiteID: &h.siteA, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	mr := h.req(t, http.MethodPut, "/api/v1/sales/sites/"+h.siteA.String()+"/payment-method-accounts", "owner-1", map[string]any{
		"mappings": []map[string]any{
			{"payment_method": "cash", "money_account_id": cashAcc.ID},
			{"payment_method": "card_on_pos", "money_account_id": posAcc.ID},
		},
	})
	if mr.StatusCode != http.StatusOK {
		t.Fatalf("PUT mapping status = %d", mr.StatusCode)
	}
	_ = mr.Body.Close()

	// Seed opening cash (100,000 toman = 1,000,000 minor) and tip box opening (10,000 toman = 100,000 minor) before 2026-11-15.
	for _, tr := range []struct {
		to  string
		amt string
		at  string
	}{
		{cashAcc.ID, "100000", "2026-11-14T20:00:00+03:30"},
		{tipBoxAcc.ID, "10000", "2026-11-14T20:00:00+03:30"},
		{cashAcc.ID, "20000", "2026-11-15T12:00:00+03:30"}, // mid-day cash-in 200,000 minor
	} {
		r := h.req(t, http.MethodPost, "/api/v1/transfers", "owner-1", map[string]any{
			"money_account_id": bankAcc.ID, "to_money_account_id": tr.to, "amount": tr.amt, "occurred_at": tr.at,
		})
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("transfer status = %d, body = %s", r.StatusCode, readBodyString(t, r))
		}
		_ = r.Body.Close()
	}

	// Mid-day cash-out payment: 5,000 toman = 50,000 minor.
	catsResp := h.req(t, http.MethodGet, "/api/v1/expense-categories", "owner-1", nil)
	var cats []map[string]any
	_ = json.NewDecoder(catsResp.Body).Decode(&cats)
	_ = catsResp.Body.Close()
	var outCatID string
	for _, cat := range cats {
		if cat["nature"] == "operating" {
			outCatID, _ = cat["id"].(string)
			break
		}
	}
	expResp := h.req(t, http.MethodPost, "/api/v1/entries", "owner-1", map[string]any{
		"type": "out", "title": "یخ", "category_id": outCatID, "amount": "5000",
		"occurred_at": "2026-11-15T14:00:00+03:30", "site_id": h.siteA.String(),
	})
	expID := decodeBodyMap(t, expResp)["id"].(string)
	payResp := h.req(t, http.MethodPost, "/api/v1/payments", "owner-1", map[string]any{
		"direction": "out", "money_account_id": cashAcc.ID, "amount": "5000",
		"paid_at": "2026-11-15T14:00:00+03:30", "method": "cash",
		"allocations": []map[string]any{{"entry_id": expID, "amount": "5000"}},
	})
	_ = payResp.Body.Close()

	// Create open day close with cash + card lines and cash tips.
	createResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "cashier-a", map[string]any{
		"site_id":       h.siteA.String(),
		"business_date": "2026-11-15",
		"lines": []map[string]any{
			{"payment_method": "cash", "amount_minor": 500000},
			{"payment_method": "card_on_pos", "amount_minor": 1200000},
		},
		"tips": []map[string]any{
			{"payment_method": "cash", "split_mode": "shared", "amount_minor": 40000},
		},
	})
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", createResp.StatusCode, readBodyString(t, createResp))
	}
	dcID := decodeBodyMap(t, createResp)["id"].(string)

	// GET /day-closes/:id on open day returns live cash & tip-box preview + allowed_actions.
	getOpen := h.req(t, http.MethodGet, "/api/v1/sales/day-closes/"+dcID, "cashier-a", nil)
	if getOpen.StatusCode != http.StatusOK {
		t.Fatalf("GET open status = %d", getOpen.StatusCode)
	}
	openDC := decodeBodyMap(t, getOpen)
	// opening=1,000,000, cash_sales=500,000, cash_in=200,000, cash_out=50,000 => expected=1,650,000.
	// tip_box_opening=100,000, cash_tips=40,000 => tip_box_expected=140,000.
	for field, want := range map[string]int64{
		"opening_cash_minor":     1000000,
		"cash_sales_minor":       500000,
		"cash_in_minor":          200000,
		"cash_out_minor":         50000,
		"expected_cash_minor":    1650000,
		"tip_box_opening_minor":  100000,
		"tip_box_expected_minor": 140000,
	} {
		raw, ok := openDC[field].(float64)
		if !ok || int64(raw) != want {
			t.Fatalf("open GET %s = %v (ok=%t), want %d", field, openDC[field], ok, want)
		}
	}

	assertActions := func(dc map[string]any, want []string, label string) {
		t.Helper()
		raw, ok := dc["allowed_actions"].([]any)
		if !ok {
			t.Fatalf("%s: missing or non-array allowed_actions: %T %+v", label, dc["allowed_actions"], dc)
		}
		got := make([]string, len(raw))
		for i, v := range raw {
			got[i], _ = v.(string)
		}
		if len(got) != len(want) {
			t.Fatalf("%s: allowed_actions = %v, want %v", label, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s: allowed_actions = %v, want %v", label, got, want)
			}
		}
	}
	assertActions(openDC, []string{"edit", "finalize"}, "cashier open")
	acctOpen := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/sales/day-closes/"+dcID, "accountant-1", nil))
	assertActions(acctOpen, []string{}, "accountant open")

	// Close day close with exact counts.
	closeResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcID+"/close", "cashier-a", map[string]any{
		"counted_cash_minor":    1650000,
		"tip_box_counted_minor": 140000,
	})
	if closeResp.StatusCode != http.StatusOK {
		t.Fatalf("close status = %d, body = %s", closeResp.StatusCode, readBodyString(t, closeResp))
	}
	closedDC := decodeBodyMap(t, closeResp)
	assertActions(closedDC, []string{}, "cashier closed")

	postedIDs, ok := closedDC["posted_entry_ids"].([]any)
	if !ok || len(postedIDs) != 3 { // cash sales + card sales + shared cash tip
		t.Fatalf("posted_entry_ids = %v (ok=%t), want 3 entry IDs", closedDC["posted_entry_ids"], ok)
	}
	vals, ok := closedDC["valuations"].([]any)
	if !ok || len(vals) < 2 {
		t.Fatalf("closed valuations = %v (ok=%t), want USD and GOLD_18K_GRAM", closedDC["valuations"], ok)
	}

	// Insert a much later quote; GET /day-closes/:id must preserve the closed snapshot.
	if _, err := h.ratesStore.InsertManualQuote(orgCtx, rates.ManualQuoteInput{
		UnitCode: "USD", RateInIRR: "9999999", QuotedAt: time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC),
		Actor: "staff-1", Reason: "later rate change",
	}); err != nil {
		t.Fatal(err)
	}
	mgrClosed := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/sales/day-closes/"+dcID, "mgr-a", nil))
	assertActions(mgrClosed, []string{"reopen"}, "site_manager closed")
	mgrVals := mgrClosed["valuations"].([]any)
	var usdRate string
	for _, rawV := range mgrVals {
		vm := rawV.(map[string]any)
		if vm["unit"] == "USD" {
			usdRate, _ = vm["rate_in_irr"].(string)
		}
	}
	if usdRate != "700000" {
		t.Fatalf("closed USD valuation rate_in_irr = %q, want preserved 700000", usdRate)
	}
}

func TestDayCloseSearchSummaryAndReadPermissions(t *testing.T) {
	h := newDayCloseHarness(t)

	// 1. /payment-methods and /channels allow sales.day_close.read (accountant & site-scoped cashier/mgr).
	for _, subj := range []string{"accountant-1", "cashier-a", "mgr-a"} {
		for _, ep := range []string{"/api/v1/sales/payment-methods", "/api/v1/sales/channels"} {
			r := h.req(t, http.MethodGet, ep, subj, nil)
			_ = r.Body.Close()
			if r.StatusCode != http.StatusOK {
				t.Fatalf("%s GET %s = %d, want 200", subj, ep, r.StatusCode)
			}
		}
	}

	// 2. Search matches site name and notes within site scope.
	todayTehran := businessday.BusinessDate(time.Now().UTC(), businessday.DefaultCutoff)
	prevDay1 := todayTehran.AddDays(-1).String()
	prevDay2 := todayTehran.AddDays(-2).String()
	prevDay3 := todayTehran.AddDays(-3).String()

	createDC := func(site uuid.UUID, date, note string) string {
		r := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "owner-1", map[string]any{
			"site_id":            site.String(),
			"business_date":      date,
			"counted_cash_minor": 0,
			"notes":              note,
			"lines":              []map[string]any{},
		})
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("createDC(%s, %s) = %d, body=%s", site, date, r.StatusCode, readBodyString(t, r))
		}
		return decodeBodyMap(t, r)["id"].(string)
	}

	dcA1 := createDC(h.siteA, prevDay1, "یادداشت ویژه آلفا")
	_ = createDC(h.siteA, prevDay2, "روز قبل")
	dcAClosed := createDC(h.siteA, prevDay3, "بسته شده")
	if _, err := h.expenseDB.InsertMoneyAccount(tenancy.WithOrg(context.Background(), h.orgID), expenses.MoneyAccountInput{
		Kind:         expenses.KindCashBox,
		Label:        "صندوق شعبه اول",
		SiteID:       &h.siteA,
		Currency:     "IRR",
		ActorSubject: "setup",
	}); err != nil {
		t.Fatalf("InsertMoneyAccount cashBox: %v", err)
	}
	closeResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dcAClosed+"/close", "owner-1", map[string]any{})
	if closeResp.StatusCode != http.StatusOK {
		t.Fatalf("close dcAClosed = %d", closeResp.StatusCode)
	}
	_ = closeResp.Body.Close()
	_ = createDC(h.siteA, todayTehran.String(), "امروز باز") // today's open day close must NOT count as previous day
	_ = createDC(h.siteB, prevDay1, "یادداشت عادی")

	// Search by note (including Arabic yeh normalization).
	searchNote := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/sales/day-closes?search=ويژه", "owner-1", nil))
	if int(searchNote["total"].(float64)) != 1 {
		t.Fatalf("search note total = %v, want 1", searchNote["total"])
	}
	items := searchNote["items"].([]any)
	if items[0].(map[string]any)["id"] != dcA1 {
		t.Fatalf("search note item id = %v, want %s", items[0].(map[string]any)["id"], dcA1)
	}

	// Search by siteB name ("شعبه دوم") with Arabic kaf/yeh normalization -> owner sees siteB row; mgr-a (siteA-only) sees 0.
	searchSiteOwner := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/sales/day-closes?search=دوم", "owner-1", nil))
	if int(searchSiteOwner["total"].(float64)) != 1 {
		t.Fatalf("search siteB owner total = %v, want 1", searchSiteOwner["total"])
	}
	searchSiteMgrA := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/sales/day-closes?search=دوم", "mgr-a", nil))
	if int(searchSiteMgrA["total"].(float64)) != 0 {
		t.Fatalf("search siteB mgr-a total = %v, want 0", searchSiteMgrA["total"])
	}

	// 3. Summary endpoint: siteA has 2 unclosed previous days (prevDay1, prevDay2); siteB has 1 (prevDay1).
	sumOwner := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/sales/day-closes/summary", "owner-1", nil))
	if int(sumOwner["unclosed_previous_count"].(float64)) != 3 {
		t.Fatalf("owner unclosed_previous_count = %v, want 3", sumOwner["unclosed_previous_count"])
	}
	sumOwnerSiteA := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/sales/day-closes/summary?site_id="+h.siteA.String(), "owner-1", nil))
	if int(sumOwnerSiteA["unclosed_previous_count"].(float64)) != 2 {
		t.Fatalf("owner siteA unclosed_previous_count = %v, want 2", sumOwnerSiteA["unclosed_previous_count"])
	}
	sumCashier := decodeBodyMap(t, h.req(t, http.MethodGet, "/api/v1/sales/day-closes/summary", "cashier-a", nil))
	if int(sumCashier["unclosed_previous_count"].(float64)) != 2 {
		t.Fatalf("cashier-a unclosed_previous_count = %v, want 2", sumCashier["unclosed_previous_count"])
	}
	forbiddenSum := h.req(t, http.MethodGet, "/api/v1/sales/day-closes/summary?site_id="+h.siteB.String(), "mgr-a", nil)
	_ = forbiddenSum.Body.Close()
	if forbiddenSum.StatusCode != http.StatusForbidden {
		t.Fatalf("mgr-a summary for siteB status = %d, want 403", forbiddenSum.StatusCode)
	}
}
