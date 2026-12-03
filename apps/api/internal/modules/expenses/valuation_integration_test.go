package expenses_test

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
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type valuationTestEnv struct {
	db        *sql.DB
	app       *fiber.App
	rateStore *rates.PostgresStore
	siteA     uuid.UUID
	catID     uuid.UUID
	accID     uuid.UUID
	orgB      uuid.UUID
	catBID    uuid.UUID
	tokens    map[string]string
	staffTok  string
}

func newValuationTestEnv(t *testing.T) *valuationTestEnv {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrations.Up: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("SyncSystemRoles(orgA): %v", err)
	}

	orgB := uuid.New()
	if _, err := db.Exec(`INSERT INTO provisioning.orgs (org_id, source, name, slug) VALUES ($1, 'test', 'Org B', $2)`,
		orgB, "org-b-"+orgB.String()[:8]); err != nil {
		t.Fatalf("insert orgB: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, orgB); err != nil {
		t.Fatalf("SyncSystemRoles(orgB): %v", err)
	}
	var catBID uuid.UUID
	ctxB := tenancy.WithOrg(context.Background(), orgB)
	if err := db.QueryRowContext(ctxB, `
		INSERT INTO expenses.expense_categories (id, org_id, slug, name_fa, name_en, nature, sort_order)
		VALUES ($1, $2, 'ops-b', 'عملیات ب', 'Ops B', 'operating', 1)
		RETURNING id`, uuid.New(), orgB).Scan(&catBID); err != nil {
		t.Fatalf("seed orgB category: %v", err)
	}

	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteStore := structure.NewPostgresStore(db)
	siteA, err := siteStore.DefaultSite(orgCtx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	var catID uuid.UUID
	if err := db.QueryRowContext(orgCtx, `SELECT id FROM expenses.expense_categories WHERE org_id=$1 AND is_active=true ORDER BY sort_order LIMIT 1`, testutil.OrgID).Scan(&catID); err != nil {
		t.Fatalf("lookup category: %v", err)
	}

	partyStore := parties.NewPostgresStore(db).WithSites(valStructureSites{store: siteStore})
	rateStore := rates.NewPostgresStore(db)
	expStore := expenses.NewPostgresStore(db, identity.NewClient(identity.NewPostgresAccessStore(db))).
		WithPartySync(partyStore).
		WithPartyReader(httpapi.NewPartyReaderPort(partyStore)).
		WithRates(httpapi.NewRatePort(rateStore))

	acc, err := expStore.InsertMoneyAccount(orgCtx, expenses.MoneyAccountInput{
		Kind:         expenses.KindCashBox,
		Label:        "صندوق تست",
		SiteID:       &siteA.ID,
		Currency:     "IRR",
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create money account: %v", err)
	}
	accID := uuid.MustParse(acc.ID)

	for _, assign := range []struct {
		org  uuid.UUID
		sub  string
		role string
	}{
		{testutil.OrgID, "val-admin", "admin"},
		{testutil.OrgID, "val-cashier", "cashier"},
		{orgB, "val-orgb-admin", "admin"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments (org_id, subject, role_key) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
			assign.org, assign.sub, assign.role); err != nil {
			t.Fatalf("assign %s: %v", assign.sub, err)
		}
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"val-key": &key.PublicKey}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(jwksServer.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwksServer.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	accessStore := identity.NewPostgresAccessStore(db)
	identityClient := identity.NewClient(accessStore)
	authorizer, err := identity.NewAuthorizerWithScopes(
		identity.NewPostgresAuthorizationStore(db),
		httpapi.NewScopeContainmentPort(structure.NewPort(siteStore, nil)),
	)
	if err != nil {
		t.Fatal(err)
	}
	identityClient.Authorizer = authorizer

	staffAuth := &staff.StaffAuthenticator{
		Verifier: &staff.StaticKeyVerifier{Key: &key.PublicKey},
		Issuer:   "https://auth.manova.test",
		Audience: "falak-staff",
	}

	router := app.NewRouter(app.ModeAll, app.RouterConfig{BodyLimit: 4 << 20}, httpapi.RouteDependencies{
		Database:       db,
		ExpenseStore:   expStore,
		AccessStore:    accessStore,
		StructureStore: siteStore,
		PartyStore:     partyStore,
		RatesStore:     rateStore,
		Authenticator: identity.Authenticator{
			Verifier:        verifier,
			Repository:      identity.Repository{Store: accessStore, Roles: identityClient},
			Authorizer:      authorizer,
			RequireOrgClaim: true,
		},
		StaffAuthenticator: staffAuth,
	})

	signTenant := func(sub string, org uuid.UUID) string {
		signed, err := orbittoken.SignAccessTokenWithOrg(key, "val-key", sub, org.String(), time.Now().Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		return signed
	}
	staffJWT := jwt.NewWithClaims(jwt.SigningMethodRS256, staff.StaffClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "staff-user-1",
			Issuer:    "https://auth.manova.test",
			Audience:  jwt.ClaimStrings{"falak-staff"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		Roles: []string{"staff"},
	})
	staffSigned, err := staffJWT.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}

	return &valuationTestEnv{
		db:        db,
		app:       router,
		rateStore: rateStore,
		siteA:     siteA.ID,
		catID:     catID,
		accID:     accID,
		orgB:      orgB,
		catBID:    catBID,
		tokens: map[string]string{
			"val-admin":      signTenant("val-admin", testutil.OrgID),
			"val-cashier":    signTenant("val-cashier", testutil.OrgID),
			"val-orgb-admin": signTenant("val-orgb-admin", orgB),
		},
		staffTok: staffSigned,
	}
}

type valStructureSites struct{ store structure.Store }

func (a valStructureSites) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.store.SiteExists(ctx, id)
}

func (a valStructureSites) SiteNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string)
	if len(ids) == 0 {
		return out, nil
	}
	sites, err := a.store.ListSites(ctx, true)
	if err != nil {
		return nil, err
	}
	wanted := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if id != uuid.Nil {
			wanted[id] = struct{}{}
		}
	}
	for _, s := range sites {
		if _, ok := wanted[s.ID]; ok {
			out[s.ID] = s.Name
		}
	}
	return out, nil
}

func (e *valuationTestEnv) req(t *testing.T, method, path, token string, body any) (int, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, raw
}

func (e *valuationTestEnv) seedQuote(t *testing.T, unit, rate string, quotedAt time.Time) {
	t.Helper()
	if _, err := e.rateStore.InsertQuotes(context.Background(), []rates.Quote{{
		UnitCode:      unit,
		RateInIRR:     rate,
		QuotedAt:      quotedAt.UTC(),
		Source:        "tgju",
		SourceVersion: "tgju-ajax-v1",
		SourceKey:     "test",
	}}); err != nil {
		t.Fatalf("seedQuote(%s): %v", unit, err)
	}
}

func findValuation(vals []expenses.Valuation, unit string) (expenses.Valuation, bool) {
	for _, v := range vals {
		if v.Unit == unit {
			return v, true
		}
	}
	return expenses.Valuation{}, false
}

func TestValuationEndToEndIntegration(t *testing.T) {
	env := newValuationTestEnv(t)
	T := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	// 1. Selection and freshness: quotes at T-5d, T-2h, T+1h
	env.seedQuote(t, "USD", "2500000", T.Add(-5*24*time.Hour))
	env.seedQuote(t, "USD", "2950210", T.Add(-2*time.Hour))
	env.seedQuote(t, "USD", "3100000", T.Add(1*time.Hour))
	env.seedQuote(t, "GOLD_18K_GRAM", "258779000", T.Add(-2*time.Hour))

	// Entry at T -> takes T-2h quote (not stale)
	status, raw := env.req(t, http.MethodPost, "/api/v1/entries", env.tokens["val-admin"], map[string]any{
		"type":        "out",
		"title":       "Entry at T",
		"category_id": env.catID.String(),
		"amount":      "2950210", // Toman -> 29,502,100 Rial
		"occurred_at": T.Format(time.RFC3339),
		"site_id":     env.siteA.String(),
	})
	if status != http.StatusCreated {
		t.Fatalf("create entry at T status=%d body=%s", status, raw)
	}
	var entryT expenses.Entry
	if err := json.Unmarshal(raw, &entryT); err != nil {
		t.Fatal(err)
	}
	usdT, ok := findValuation(entryT.Valuations, "USD")
	if !ok || usdT.Missing || usdT.IsStale || usdT.RateInIRR == nil || *usdT.RateInIRR != "2950210" || usdT.EquivalentAmount == nil || *usdT.EquivalentAmount != "10.00" {
		t.Fatalf("entry at T USD valuation = %+v", usdT)
	}
	goldT, _ := findValuation(entryT.Valuations, "GOLD_18K_GRAM")
	t.Logf("step 1 (at T): USD=(%s) GOLD=(%s)", formatValForLog(usdT), formatValForLog(goldT))

	// Backdated entry at T-3d -> takes T-5d quote and is stale (> 24h)
	status, raw = env.req(t, http.MethodPost, "/api/v1/entries", env.tokens["val-admin"], map[string]any{
		"type":        "out",
		"title":       "Entry at T-3d",
		"category_id": env.catID.String(),
		"amount":      "2500000",
		"occurred_at": T.Add(-3 * 24 * time.Hour).Format(time.RFC3339),
		"site_id":     env.siteA.String(),
	})
	if status != http.StatusCreated {
		t.Fatalf("create entry at T-3d status=%d body=%s", status, raw)
	}
	var entryStale expenses.Entry
	if err := json.Unmarshal(raw, &entryStale); err != nil {
		t.Fatal(err)
	}
	usdStale, ok := findValuation(entryStale.Valuations, "USD")
	if !ok || usdStale.Missing || !usdStale.IsStale || usdStale.RateInIRR == nil || *usdStale.RateInIRR != "2500000" || usdStale.EquivalentAmount == nil || *usdStale.EquivalentAmount != "10.00" {
		t.Fatalf("entry at T-3d USD valuation = %+v", usdStale)
	}
	t.Logf("step 1 (at T-3d stale): %s", formatValForLog(usdStale))

	// Entry before any quote (T-10d) -> missing
	status, raw = env.req(t, http.MethodPost, "/api/v1/entries", env.tokens["val-admin"], map[string]any{
		"type":        "out",
		"title":       "Entry at T-10d",
		"category_id": env.catID.String(),
		"amount":      "1000000",
		"occurred_at": T.Add(-10 * 24 * time.Hour).Format(time.RFC3339),
		"site_id":     env.siteA.String(),
	})
	if status != http.StatusCreated {
		t.Fatalf("create entry at T-10d status=%d body=%s", status, raw)
	}
	var entryMissing expenses.Entry
	if err := json.Unmarshal(raw, &entryMissing); err != nil {
		t.Fatal(err)
	}
	usdMissing, ok := findValuation(entryMissing.Valuations, "USD")
	if !ok || !usdMissing.Missing || usdMissing.IsStale || usdMissing.RateInIRR != nil || usdMissing.EquivalentAmount != nil {
		t.Fatalf("entry at T-10d USD valuation = %+v", usdMissing)
	}
	t.Logf("step 1 (at T-10d missing): %s", formatValForLog(usdMissing))

	// 2. Later quotes never change already-posted valuations (quote at T+30m)
	env.seedQuote(t, "USD", "3500000", T.Add(30*time.Minute))
	status, raw = env.req(t, http.MethodGet, "/api/v1/entries/"+entryT.ID, env.tokens["val-admin"], nil)
	if status != http.StatusOK {
		t.Fatalf("get entryT status=%d body=%s", status, raw)
	}
	var entryTReloaded expenses.Entry
	if err := json.Unmarshal(raw, &entryTReloaded); err != nil {
		t.Fatal(err)
	}
	usdReloaded, _ := findValuation(entryTReloaded.Valuations, "USD")
	if usdReloaded.RateInIRR == nil || *usdReloaded.RateInIRR != "2950210" || *usdReloaded.EquivalentAmount != "10.00" {
		t.Fatalf("entryT valuation mutated by later quote: %+v", usdReloaded)
	}
	t.Logf("step 2 (after later quote): %s", formatValForLog(usdReloaded))

	// 3. Amount edit: same rate, new equivalent; history shows both; revision Details have valuations_before and valuations_after
	status, raw = env.req(t, http.MethodPut, "/api/v1/entries/"+entryT.ID, env.tokens["val-admin"], map[string]any{
		"expected_version": entryTReloaded.Version,
		"amount":           "5900420", // 59,004,200 Rial -> 20.00 USD
	})
	if status != http.StatusOK {
		t.Fatalf("update entryT amount status=%d body=%s", status, raw)
	}
	var entryEditedAmt expenses.Entry
	if err := json.Unmarshal(raw, &entryEditedAmt); err != nil {
		t.Fatal(err)
	}
	usdAmtEdit, _ := findValuation(entryEditedAmt.Valuations, "USD")
	if usdAmtEdit.RateInIRR == nil || *usdAmtEdit.RateInIRR != "2950210" || usdAmtEdit.EquivalentAmount == nil || *usdAmtEdit.EquivalentAmount != "20.00" {
		t.Fatalf("after amount edit USD = %+v", usdAmtEdit)
	}
	t.Logf("step 3 (after amount edit): %s", formatValForLog(usdAmtEdit))

	// Check entry valuations history endpoint
	status, raw = env.req(t, http.MethodGet, "/api/v1/entries/"+entryT.ID+"/valuations", env.tokens["val-admin"], nil)
	if status != http.StatusOK {
		t.Fatalf("get valuations history status=%d body=%s", status, raw)
	}
	var valHist struct {
		Items []expenses.ValuationHistoryItem `json:"items"`
	}
	if err := json.Unmarshal(raw, &valHist); err != nil {
		t.Fatal(err)
	}
	var usdHistCount int
	for _, item := range valHist.Items {
		if item.Unit == "USD" {
			usdHistCount++
		}
	}
	if usdHistCount != 2 {
		t.Fatalf("USD valuation history count = %d, want 2", usdHistCount)
	}

	// Check revision details
	status, raw = env.req(t, http.MethodGet, "/api/v1/expenses/"+entryT.ID+"/revisions", env.tokens["val-admin"], nil)
	if status != http.StatusOK {
		t.Fatalf("list revisions status=%d body=%s", status, raw)
	}
	var revList struct {
		Items []expenses.Revision `json:"items"`
	}
	if err := json.Unmarshal(raw, &revList); err != nil {
		t.Fatal(err)
	}
	if len(revList.Items) == 0 || revList.Items[0].Details["valuations_before"] == nil || revList.Items[0].Details["valuations_after"] == nil {
		t.Fatalf("expected valuations_before and valuations_after in revision details, got %+v", revList.Items)
	}

	// 4. Date edit: editing occurred_at picks quote at new time (T+2h after T+1h quote)
	status, raw = env.req(t, http.MethodPut, "/api/v1/entries/"+entryT.ID, env.tokens["val-admin"], map[string]any{
		"expected_version": entryEditedAmt.Version,
		"occurred_at":      T.Add(2 * time.Hour).Format(time.RFC3339),
	})
	if status != http.StatusOK {
		t.Fatalf("update entryT occurred_at status=%d body=%s", status, raw)
	}
	var entryEditedDate expenses.Entry
	if err := json.Unmarshal(raw, &entryEditedDate); err != nil {
		t.Fatal(err)
	}
	usdDateEdit, _ := findValuation(entryEditedDate.Valuations, "USD")
	if usdDateEdit.RateInIRR == nil || *usdDateEdit.RateInIRR != "3100000" {
		t.Fatalf("after date edit USD rate = %+v, want 3100000", usdDateEdit)
	}
	t.Logf("step 4 (after occurred_at edit): %s", formatValForLog(usdDateEdit))

	// 5. Payment: uses paid_at (T+45m -> 3,500,000), not entry occurred_at (T+2h -> 3,100,000)
	status, raw = env.req(t, http.MethodPost, "/api/v1/payments", env.tokens["val-admin"], map[string]any{
		"direction":        "out",
		"money_account_id": env.accID.String(),
		"amount":           "700000", // 7,000,000 Rial -> 2.00 USD at 3,500,000
		"paid_at":          T.Add(45 * time.Minute).Format(time.RFC3339),
		"method":           "cash",
		"allocations":      []map[string]any{{"entry_id": entryEditedDate.ID, "amount": "700000"}},
	})
	if status != http.StatusCreated {
		t.Fatalf("create payment status=%d body=%s", status, raw)
	}
	var pay expenses.FinancePayment
	if err := json.Unmarshal(raw, &pay); err != nil {
		t.Fatal(err)
	}
	usdPay, ok := findValuation(pay.Valuations, "USD")
	if !ok || usdPay.RateInIRR == nil || *usdPay.RateInIRR != "3500000" || usdPay.EquivalentAmount == nil || *usdPay.EquivalentAmount != "2.00" {
		t.Fatalf("payment USD valuation = %+v", usdPay)
	}
	t.Logf("step 5 (payment at paid_at): %s", formatValForLog(usdPay))

	// 6. Override: without finance.rates.override -> 403; blank reason -> 400; valid -> 200 + superseded + revision
	status, _ = env.req(t, http.MethodPut, "/api/v1/entries/"+entryEditedDate.ID+"/valuations/USD", env.tokens["val-cashier"], map[string]any{
		"rate_in_irr": "4000000",
		"reason":      "agreed market rate",
	})
	if status != http.StatusForbidden {
		t.Fatalf("override without permission status = %d, want 403", status)
	}
	status, _ = env.req(t, http.MethodPut, "/api/v1/entries/"+entryEditedDate.ID+"/valuations/USD", env.tokens["val-admin"], map[string]any{
		"rate_in_irr": "4000000",
		"reason":      "   ",
	})
	if status != http.StatusBadRequest {
		t.Fatalf("override with blank reason status = %d, want 400", status)
	}
	status, raw = env.req(t, http.MethodPut, "/api/v1/entries/"+entryEditedDate.ID+"/valuations/USD", env.tokens["val-admin"], map[string]any{
		"rate_in_irr": "4000000",
		"reason":      "agreed settlement rate",
	})
	if status != http.StatusOK {
		t.Fatalf("valid override status = %d body=%s", status, raw)
	}
	var overridden expenses.Valuation
	if err := json.Unmarshal(raw, &overridden); err != nil {
		t.Fatal(err)
	}
	if !overridden.IsManualOverride || overridden.RateInIRR == nil || *overridden.RateInIRR != "4000000" {
		t.Fatalf("overridden valuation = %+v", overridden)
	}
	t.Logf("step 6 (manual override): %s", formatValForLog(overridden))
	status, raw = env.req(t, http.MethodGet, "/api/v1/expenses/"+entryEditedDate.ID+"/revisions", env.tokens["val-admin"], nil)
	if status != http.StatusOK {
		t.Fatalf("list revisions after override status=%d", status)
	}
	if err := json.Unmarshal(raw, &revList); err != nil {
		t.Fatal(err)
	}
	if revList.Items[0].Action != "valuation_overridden" {
		t.Fatalf("latest revision action = %q, want valuation_overridden", revList.Items[0].Action)
	}

	// 7. Tenants and rates:
	status, raw = env.req(t, http.MethodGet, "/api/v1/reference-units", env.tokens["val-cashier"], nil)
	if status != http.StatusOK || !strings.Contains(string(raw), "GOLD_18K_GRAM") {
		t.Fatalf("GET /reference-units status=%d body=%s", status, raw)
	}
	status, raw = env.req(t, http.MethodGet, "/api/v1/rate-quotes?unit=USD&limit=2&offset=0", env.tokens["val-cashier"], nil)
	if status != http.StatusOK || !strings.Contains(string(raw), "3500000") {
		t.Fatalf("GET /rate-quotes status=%d body=%s", status, raw)
	}
	// Tenant token refused on staff route
	status, _ = env.req(t, http.MethodPost, "/api/v1/staff/rate-quotes", env.tokens["val-admin"], map[string]any{
		"unit":        "USD",
		"rate_in_irr": "5000000",
		"quoted_at":   T.Add(4 * time.Hour).Format(time.RFC3339),
		"reason":      "tenant attempt",
	})
	if status != http.StatusUnauthorized && status != http.StatusForbidden {
		t.Fatalf("tenant token on staff rate-quotes status = %d, want 401/403", status)
	}
	// Staff adds manual quote, and later entry uses it
	status, raw = env.req(t, http.MethodPost, "/api/v1/staff/rate-quotes", env.staffTok, map[string]any{
		"unit":        "USD",
		"rate_in_irr": "5000000",
		"quoted_at":   T.Add(4 * time.Hour).Format(time.RFC3339),
		"reason":      "manual fallback",
	})
	if status != http.StatusCreated {
		t.Fatalf("staff manual quote status = %d body=%s", status, raw)
	}
	status, raw = env.req(t, http.MethodPost, "/api/v1/entries", env.tokens["val-admin"], map[string]any{
		"type":        "out",
		"title":       "After manual quote",
		"category_id": env.catID.String(),
		"amount":      "1000000", // 10,000,000 Rial -> 2.00 USD
		"occurred_at": T.Add(5 * time.Hour).Format(time.RFC3339),
		"site_id":     env.siteA.String(),
	})
	if status != http.StatusCreated {
		t.Fatalf("create entry after manual quote status=%d body=%s", status, raw)
	}
	var entryManual expenses.Entry
	if err := json.Unmarshal(raw, &entryManual); err != nil {
		t.Fatal(err)
	}
	usdMan, _ := findValuation(entryManual.Valuations, "USD")
	if usdMan.RateInIRR == nil || *usdMan.RateInIRR != "5000000" || usdMan.Source == nil || *usdMan.Source != "manual" || usdMan.EquivalentAmount == nil || *usdMan.EquivalentAmount != "2.00" {
		t.Fatalf("entry after manual quote USD = %+v", usdMan)
	}
	t.Logf("step 7 (entry after staff manual quote): %s", formatValForLog(usdMan))

	// 8. Tenancy: org B cannot read org A's valuations (API and RLS)
	status, _ = env.req(t, http.MethodGet, "/api/v1/entries/"+entryT.ID+"/valuations", env.tokens["val-orgb-admin"], nil)
	if status != http.StatusNotFound {
		t.Fatalf("org B reading org A entry valuations status = %d, want 404", status)
	}
	rlsRole := "val_rls_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := env.db.Exec(fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, rlsRole)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = env.db.Exec(fmt.Sprintf(`DROP OWNED BY "%s"`, rlsRole))
		_, _ = env.db.Exec(fmt.Sprintf(`DROP ROLE IF EXISTS "%s"`, rlsRole))
	})
	if _, err := env.db.Exec(fmt.Sprintf(`GRANT USAGE ON SCHEMA expenses TO "%s"; GRANT SELECT ON expenses.valuations TO "%s"`, rlsRole, rlsRole)); err != nil {
		t.Fatal(err)
	}
	txB, err := env.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = txB.Rollback() }()
	if _, err := txB.Exec(`SELECT set_config('app.org_id', $1, true)`, env.orgB.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := txB.Exec(fmt.Sprintf(`SET LOCAL ROLE "%s"`, rlsRole)); err != nil {
		t.Fatal(err)
	}
	var orgBCount int
	if err := txB.QueryRow(`SELECT COUNT(*) FROM expenses.valuations WHERE record_id = $1`, entryT.ID).Scan(&orgBCount); err != nil {
		t.Fatal(err)
	}
	if orgBCount != 0 {
		t.Fatalf("org B RLS saw %d valuations of org A, want 0", orgBCount)
	}
	_ = txB.Rollback()

	// 9. Units: org with only USD in org_valuation_units gets one valuation per record
	txUnits, err := env.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := txUnits.Exec(`SELECT set_config('app.org_id', $1, true)`, env.orgB.String()); err != nil {
		_ = txUnits.Rollback()
		t.Fatal(err)
	}
	if _, err := txUnits.Exec(`
		INSERT INTO expenses.org_valuation_units (org_id, unit_code, position)
		VALUES ($1, 'USD', 0)
		ON CONFLICT (org_id, unit_code) DO NOTHING`, env.orgB); err != nil {
		_ = txUnits.Rollback()
		t.Fatal(err)
	}
	if _, err := txUnits.Exec(`DELETE FROM expenses.org_valuation_units WHERE org_id = $1 AND unit_code <> 'USD'`, env.orgB); err != nil {
		_ = txUnits.Rollback()
		t.Fatal(err)
	}
	if err := txUnits.Commit(); err != nil {
		t.Fatal(err)
	}
	status, raw = env.req(t, http.MethodPost, "/api/v1/entries", env.tokens["val-orgb-admin"], map[string]any{
		"type":        "out",
		"title":       "Org B single unit",
		"category_id": env.catBID.String(),
		"amount":      "1000000",
		"occurred_at": T.Add(5 * time.Hour).Format(time.RFC3339),
	})
	if status != http.StatusCreated {
		t.Fatalf("org B create entry status=%d body=%s", status, raw)
	}
	var entryOrgB expenses.Entry
	if err := json.Unmarshal(raw, &entryOrgB); err != nil {
		t.Fatal(err)
	}
	if len(entryOrgB.Valuations) != 1 || entryOrgB.Valuations[0].Unit != "USD" {
		t.Fatalf("org B valuations = %+v, want single USD valuation", entryOrgB.Valuations)
	}
	t.Logf("step 9 (org B USD-only): %s", formatValForLog(entryOrgB.Valuations[0]))

	// Verify list endpoints batch-load valuations cleanly
	status, raw = env.req(t, http.MethodGet, "/api/v1/entries?page=1&page_size=20", env.tokens["val-admin"], nil)
	if status != http.StatusOK {
		t.Fatalf("list entries status=%d body=%s", status, raw)
	}
	var listResp struct {
		Items []expenses.Entry `json:"items"`
	}
	if err := json.Unmarshal(raw, &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Items) == 0 || len(listResp.Items[0].Valuations) == 0 {
		t.Fatalf("expected valuations in list entries response, got %+v", listResp.Items)
	}
}

func TestRateQuotesTenantOmitsStaffActorAndReason(t *testing.T) {
	env := newValuationTestEnv(t)
	T := time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC)

	status, raw := env.req(t, http.MethodPost, "/api/v1/staff/rate-quotes", env.staffTok, map[string]any{
		"unit":        "USD",
		"rate_in_irr": "5123456",
		"quoted_at":   T.Format(time.RFC3339),
		"reason":      "internal desk rate check",
	})
	if status != http.StatusCreated {
		t.Fatalf("staff POST /rate-quotes status=%d body=%s", status, raw)
	}
	var staffResp map[string]any
	if err := json.Unmarshal(raw, &staffResp); err != nil {
		t.Fatal(err)
	}
	if staffResp["is_manual"] != true || staffResp["manual_actor"] != "staff:staff-user-1" || staffResp["manual_reason"] != "internal desk rate check" {
		t.Fatalf("staff response missing manual fields: %v", staffResp)
	}
	for _, key := range []string{"id", "unit_code", "rate_in_irr", "quoted_at", "fetched_at", "source", "source_version", "source_key"} {
		if _, ok := staffResp[key]; !ok {
			t.Fatalf("staff response missing key %q: %v", key, staffResp)
		}
	}

	status, raw = env.req(t, http.MethodGet, "/api/v1/rate-quotes?unit=USD", env.tokens["val-admin"], nil)
	if status != http.StatusOK {
		t.Fatalf("tenant GET /rate-quotes status=%d body=%s", status, raw)
	}
	var tenantResp struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &tenantResp); err != nil {
		t.Fatal(err)
	}
	var manualItem map[string]any
	for _, item := range tenantResp.Items {
		if item["is_manual"] == true {
			manualItem = item
			break
		}
	}
	if manualItem == nil {
		t.Fatalf("expected a manual quote in GET /rate-quotes, got %v", tenantResp.Items)
	}
	if _, hasActor := manualItem["manual_actor"]; hasActor {
		t.Fatalf("tenant GET /rate-quotes exposed manual_actor: %v", manualItem)
	}
	if _, hasReason := manualItem["manual_reason"]; hasReason {
		t.Fatalf("tenant GET /rate-quotes exposed manual_reason: %v", manualItem)
	}
	for _, key := range []string{"id", "unit_code", "rate_in_irr", "quoted_at", "fetched_at", "source", "source_version", "source_key", "is_manual"} {
		if _, ok := manualItem[key]; !ok {
			t.Fatalf("tenant GET /rate-quotes missing key %q: %v", key, manualItem)
		}
	}
}

func TestEntryValuationOverrideActorPermission(t *testing.T) {
	env := newValuationTestEnv(t)
	T := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	env.seedQuote(t, "USD", "3000000", T.Add(-time.Hour))

	status, raw := env.req(t, http.MethodPost, "/api/v1/entries", env.tokens["val-cashier"], map[string]any{
		"type":        "out",
		"title":       "Cashier entry for override actor test",
		"category_id": env.catID.String(),
		"amount":      "600000",
		"occurred_at": T.Format(time.RFC3339),
		"site_id":     env.siteA.String(),
	})
	if status != http.StatusCreated {
		t.Fatalf("cashier create entry status=%d body=%s", status, raw)
	}
	var created expenses.Entry
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatal(err)
	}

	status, raw = env.req(t, http.MethodPut, "/api/v1/entries/"+created.ID+"/valuations/USD", env.tokens["val-admin"], map[string]any{
		"rate_in_irr": "4000000",
		"reason":      "override for test",
	})
	if status != http.StatusOK {
		t.Fatalf("admin override valuation status=%d body=%s", status, raw)
	}

	status, raw = env.req(t, http.MethodGet, "/api/v1/entries/"+created.ID+"/valuations", env.tokens["val-cashier"], nil)
	if status != http.StatusOK {
		t.Fatalf("cashier GET valuations status=%d body=%s", status, raw)
	}
	var cashierVals struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &cashierVals); err != nil {
		t.Fatal(err)
	}
	var cashierOverride map[string]any
	for _, item := range cashierVals.Items {
		if item["unit"] == "USD" && item["is_manual_override"] == true {
			cashierOverride = item
			break
		}
	}
	if cashierOverride == nil {
		t.Fatalf("expected manual override item for cashier, got %v", cashierVals.Items)
	}
	if _, hasActor := cashierOverride["override_actor"]; hasActor {
		t.Fatalf("reader without finance.rates.override exposed override_actor: %v", cashierOverride)
	}

	status, raw = env.req(t, http.MethodGet, "/api/v1/entries/"+created.ID, env.tokens["val-cashier"], nil)
	if status != http.StatusOK {
		t.Fatalf("cashier GET entry status=%d body=%s", status, raw)
	}
	var cashierEntry struct {
		Valuations []map[string]any `json:"valuations"`
	}
	if err := json.Unmarshal(raw, &cashierEntry); err != nil {
		t.Fatal(err)
	}
	for _, v := range cashierEntry.Valuations {
		if _, hasActor := v["override_actor"]; hasActor {
			t.Fatalf("entry valuation exposed override_actor: %v", v)
		}
	}

	status, raw = env.req(t, http.MethodGet, "/api/v1/entries/"+created.ID+"/valuations", env.tokens["val-admin"], nil)
	if status != http.StatusOK {
		t.Fatalf("admin GET valuations status=%d body=%s", status, raw)
	}
	var adminVals struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &adminVals); err != nil {
		t.Fatal(err)
	}
	var adminOverride map[string]any
	for _, item := range adminVals.Items {
		if item["unit"] == "USD" && item["is_manual_override"] == true {
			adminOverride = item
			break
		}
	}
	if adminOverride == nil {
		t.Fatalf("expected manual override item for admin, got %v", adminVals.Items)
	}
	if adminOverride["override_actor"] != "val-admin" {
		t.Fatalf("holder of finance.rates.override override_actor = %v, want val-admin", adminOverride["override_actor"])
	}
}

func formatValForLog(v expenses.Valuation) string {
	rate := "<nil>"
	if v.RateInIRR != nil {
		rate = *v.RateInIRR
	}
	equiv := "<nil>"
	if v.EquivalentAmount != nil {
		equiv = *v.EquivalentAmount
	}
	return fmt.Sprintf("unit=%s rate=%s equivalent=%s stale=%v missing=%v", v.Unit, rate, equiv, v.IsStale, v.Missing)
}
