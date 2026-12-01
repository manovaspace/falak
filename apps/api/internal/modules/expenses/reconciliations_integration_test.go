package expenses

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
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type testDiscrepancyAdapter struct {
	port discrepancies.Port
}

func (a testDiscrepancyAdapter) OpenReconciliationDiscrepancyTx(ctx context.Context, tx *sql.Tx, input ReconciliationDiscrepancyInput) (uuid.UUID, error) {
	created, err := a.port.OpenTx(ctx, tx, discrepancies.OpenInput{
		SiteID:     input.SiteID,
		Kind:       discrepancies.KindReconciliationDifference,
		SourceRefs: []refs.Ref{{Module: "finance", Type: "reconciliation", ID: input.ReconciliationID, Version: 1}},
		Expected:   fmt.Sprintf("%d", input.ExpectedMinor),
		Actual:     fmt.Sprintf("%d", input.ActualMinor),
		Difference: fmt.Sprintf("%d", input.DifferenceMinor),
		Unit:       input.Unit,
		DetectedAt: &input.DetectedAt,
	})
	if err != nil {
		return uuid.Nil, err
	}
	return created.ID, nil
}

func (a testDiscrepancyAdapter) CloseBySourceTx(ctx context.Context, tx *sql.Tx, source, closingRef refs.Ref, actor, note string) (int, error) {
	return a.port.CloseBySourceTx(ctx, tx, source, closingRef, actor, note)
}

type reconciliationHarness struct {
	db               *sql.DB
	app              *fiber.App
	store            *PostgresStore
	discrepancyStore discrepancies.Store
	siteA            uuid.UUID
	siteB            uuid.UUID
	supplierID       uuid.UUID
	costCatID        uuid.UUID
	tokens           map[string]string
}

func setupReconciliationHarness(t *testing.T) *reconciliationHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrations.Up: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("SyncSystemRoles: %v", err)
	}

	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteStore := structure.NewPostgresStore(db)
	siteA, err := siteStore.DefaultSite(orgCtx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	siteB, err := siteStore.CreateSite(orgCtx, structure.CreateSiteInput{Name: "شعبه دوم تطبیق", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("create site B: %v", err)
	}

	partyStore := parties.NewPostgresStore(db).WithSites(testStructureSiteReader{store: siteStore})
	supplier, err := partyStore.CreateParty(orgCtx, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده تطبیق", Roles: []parties.RoleInput{{Role: parties.RoleSupplier}}, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create supplier: %v", err)
	}

	for _, assign := range []struct {
		subject, role, scopeType, scopeID string
	}{
		{"rec-admin", "admin", "", ""},
		{"rec-accountant", "accountant", "", ""},
		{"rec-site-mgr-a", "site_manager", "site", siteA.ID.String()},
		{"rec-site-mgr-b", "site_manager", "site", siteB.ID.String()},
		{"rec-cashier-a", "cashier", "site", siteA.ID.String()},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`,
			testutil.OrgID, assign.subject, assign.role, assign.scopeType, assign.scopeID); err != nil {
			t.Fatalf("assign %s: %v", assign.subject, err)
		}
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"test-key": &key.PublicKey}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(jwksServer.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwksServer.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authorizer, err := identity.NewAuthorizer(identity.NewPostgresAuthorizationStore(db))
	if err != nil {
		t.Fatal(err)
	}
	accessStore := identity.NewPostgresAccessStore(db)
	authenticator := identity.Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  identity.Repository{Store: accessStore},
		Authorizer:  authorizer,
	}

	discStore := discrepancies.NewPostgresStore(db)
	store := newTestExpenseStore(db).
		WithPartySync(partyStore).
		WithPartyReader(testPartyPort{store: partyStore}).
		WithDiscrepancies(testDiscrepancyAdapter{port: discrepancies.NewPort(discStore)})

	app := newTestApp()
	v1 := app.Group("/api/v1")
	Handler{
		Store:     store,
		Storage:   &memoryObjectStore{objects: make(map[string][]byte)},
		Sites:     testStructureSiteReader{store: siteStore},
		Parties:   testPartyPort{store: partyStore},
		MaxUpload: 10 << 20,
		Auth:      authenticator,
	}.RegisterRoutes(v1)
	discrepancies.Handler{
		Store:     discStore,
		Describer: store,
		Auth:      authenticator,
	}.RegisterRoutes(v1)

	var costCatID uuid.UUID
	if err := db.QueryRowContext(orgCtx, `SELECT id FROM expenses.expense_categories WHERE org_id=$1 AND nature='cost_of_sales' AND is_active=true ORDER BY sort_order LIMIT 1`, testutil.OrgID).Scan(&costCatID); err != nil {
		t.Fatalf("find cost_of_sales category: %v", err)
	}

	tokens := make(map[string]string)
	for _, sub := range []string{"rec-admin", "rec-accountant", "rec-site-mgr-a", "rec-site-mgr-b", "rec-cashier-a"} {
		tok, signErr := orbittoken.SignAccessToken(key, "test-key", sub, time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		tokens[sub] = tok
	}

	return &reconciliationHarness{
		db:               db,
		app:              app,
		store:            store,
		discrepancyStore: discStore,
		siteA:            siteA.ID,
		siteB:            siteB.ID,
		supplierID:       supplier.ID,
		costCatID:        costCatID,
		tokens:           tokens,
	}
}

func (h *reconciliationHarness) req(t *testing.T, subject, method, path string, body any) *http.Response {
	t.Helper()
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Authorization", "Bearer "+h.tokens[subject])
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := h.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func (h *reconciliationHarness) createMoneyAccount(t *testing.T, kind string, label string, siteID *uuid.UUID) MoneyAccount {
	t.Helper()
	payload := map[string]any{
		"kind":  kind,
		"label": label,
	}
	if siteID != nil {
		payload["site_id"] = siteID.String()
	}
	return decodeJSONBody[MoneyAccount](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/money-accounts", payload), http.StatusCreated)
}

func (h *reconciliationHarness) seedOpening(t *testing.T, accountID string, amountMinor int64, occurredAt time.Time) {
	t.Helper()
	entered := fmt.Sprintf("%d", amountMinor/10)
	if _, err := h.db.Exec(`INSERT INTO expenses.expenses(id,org_id,type,record_status,posted_at,entered_amount,amount_minor_units,purchase_at,uploader_subject,account_id,currency_code,denomination_code)
		VALUES($1,$2,'opening','posted',now(),$3,$4,$5,'setup',$6,'IRR','toman')`,
		uuid.New(), testutil.OrgID, entered, fmt.Sprintf("%d", amountMinor), occurredAt.UTC(), accountID); err != nil {
		t.Fatalf("seed opening: %v", err)
	}
}

func TestReconciliationFlowAndBalances(t *testing.T) {
	h := setupReconciliationHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	t0 := time.Now().UTC().Add(-48 * time.Hour)

	cashBox := h.createMoneyAccount(t, "cash_box", "صندوق شعبه اصلی", &h.siteA)
	h.seedOpening(t, cashBox.ID, 1_000_000, t0)

	// Missing reason when difference != 0 returns 400 reason_required.
	noReasonResp := h.req(t, "rec-admin", http.MethodPost, "/api/v1/money-accounts/"+cashBox.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 880_000,
	})
	requireAPIError(t, noReasonResp, http.StatusBadRequest, apierr.ReasonRequired)

	// Missing counted_balance_minor returns 400 invalid_body.
	noCountResp := h.req(t, "rec-admin", http.MethodPost, "/api/v1/money-accounts/"+cashBox.ID+"/reconciliations", map[string]any{
		"reason": "missing count",
	})
	requireAPIError(t, noCountResp, http.StatusBadRequest, apierr.InvalidBody)

	// 1. Reconcile 120,000 below system balance (1,000,000 -> 880,000).
	tRec1 := time.Now().UTC().Add(-24 * time.Hour).Truncate(time.Second)
	rec1 := decodeJSONBody[Reconciliation](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/money-accounts/"+cashBox.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 880_000,
		"reason":                "کمبود شمارش صندوق",
		"reconciled_at":         tRec1.Format(time.RFC3339),
	}), http.StatusCreated)

	if rec1.SystemBalanceMinor != 1_000_000 || rec1.CountedBalanceMinor != 880_000 || rec1.DifferenceMinor != -120_000 {
		t.Fatalf("rec1 = %+v, want system=1000000 counted=880000 diff=-120000", rec1)
	}
	if rec1.ResultingEntryID == nil || rec1.DiscrepancyID == nil {
		t.Fatalf("rec1 expected resulting_entry_id and discrepancy_id, got %+v", rec1)
	}

	// Verify derived account balance now equals counted balance (880,000) and metadata updated.
	gotAcc := decodeJSONBody[MoneyAccount](t, h.req(t, "rec-admin", http.MethodGet, "/api/v1/money-accounts/"+cashBox.ID, nil), http.StatusOK)
	if gotAcc.BalanceMinorUnits != 880_000 {
		t.Fatalf("account balance after -120000 reconciliation = %d, want 880000", gotAcc.BalanceMinorUnits)
	}
	if gotAcc.LastReconciledAt == nil || gotAcc.LastReconciledDiffMinor == nil || *gotAcc.LastReconciledDiffMinor != -120_000 {
		t.Fatalf("account reconciliation metadata = (at=%v, diff=%v), want diff=-120000", gotAcc.LastReconciledAt, gotAcc.LastReconciledDiffMinor)
	}

	// Verify discrepancy opened via port.
	disc1, err := h.discrepancyStore.Get(orgCtx, uuid.MustParse(*rec1.DiscrepancyID))
	if err != nil {
		t.Fatalf("get discrepancy: %v", err)
	}
	if disc1.Kind != discrepancies.KindReconciliationDifference || disc1.Status != discrepancies.StatusOpen {
		t.Fatalf("discrepancy = %+v, want kind=reconciliation_difference status=open", disc1)
	}

	// 2. Reconcile above system balance (880,000 -> 930,000, +50,000) via /api/v1/finance alias.
	tRec2 := time.Now().UTC().Add(-12 * time.Hour).Truncate(time.Second)
	rec2 := decodeJSONBody[Reconciliation](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/finance/money-accounts/"+cashBox.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 930_000,
		"reason":                "اضافه صندوق",
		"reconciled_at":         tRec2.Format(time.RFC3339),
	}), http.StatusCreated)
	if rec2.SystemBalanceMinor != 880_000 || rec2.DifferenceMinor != 50_000 || rec2.ResultingEntryID == nil || rec2.DiscrepancyID == nil {
		t.Fatalf("rec2 = %+v, want system=880000 diff=50000 with entry+discrepancy", rec2)
	}
	gotAcc2 := decodeJSONBody[MoneyAccount](t, h.req(t, "rec-admin", http.MethodGet, "/api/v1/money-accounts/"+cashBox.ID, nil), http.StatusOK)
	if gotAcc2.BalanceMinorUnits != 930_000 {
		t.Fatalf("account balance after +50000 reconciliation = %d, want 930000", gotAcc2.BalanceMinorUnits)
	}

	// 3. Clean reconciliation (diff == 0): no reason required, no entry, no discrepancy.
	tRec3 := time.Now().UTC().Truncate(time.Second)
	rec3 := decodeJSONBody[Reconciliation](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/money-accounts/"+cashBox.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 930_000,
		"reconciled_at":         tRec3.Format(time.RFC3339),
	}), http.StatusCreated)
	if rec3.DifferenceMinor != 0 || rec3.ResultingEntryID != nil || rec3.DiscrepancyID != nil {
		t.Fatalf("clean rec3 = %+v, want diff=0 and nil entry/discrepancy", rec3)
	}

	// List reconciliations newest first on both routes.
	list1 := decodeJSONBody[pagination.Result[Reconciliation]](t, h.req(t, "rec-admin", http.MethodGet, "/api/v1/money-accounts/"+cashBox.ID+"/reconciliations", nil), http.StatusOK)
	list2 := decodeJSONBody[pagination.Result[Reconciliation]](t, h.req(t, "rec-admin", http.MethodGet, "/api/v1/finance/money-accounts/"+cashBox.ID+"/reconciliations", nil), http.StatusOK)
	if list1.Total != 3 || len(list1.Items) != 3 || list1.Items[0].ID != rec3.ID || list1.Items[2].ID != rec1.ID {
		t.Fatalf("reconciliations list = %+v, want 3 items newest first", list1)
	}
	if list2.Total != 3 {
		t.Fatalf("finance alias list total = %d, want 3", list2.Total)
	}

	// 4. Filter ?not_reconciled_days=7&sort=oldest_reconciled.
	neverAcc := h.createMoneyAccount(t, "bank_account", "بانک هرگز تطبیق‌نشده", nil)
	staleAcc := h.createMoneyAccount(t, "bank_account", "بانک قدیمی", nil)
	staleRecResp := h.req(t, "rec-admin", http.MethodPost, "/api/v1/money-accounts/"+staleAcc.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 0,
		"reconciled_at":         time.Now().UTC().Add(-10 * 24 * time.Hour).Format(time.RFC3339),
	})
	_ = staleRecResp.Body.Close()
	if staleRecResp.StatusCode != http.StatusCreated {
		t.Fatalf("stale reconciliation status = %d, want 201", staleRecResp.StatusCode)
	}

	filtered := decodeJSONBody[[]MoneyAccount](t, h.req(t, "rec-admin", http.MethodGet, "/api/v1/money-accounts?not_reconciled_days=7&sort=oldest_reconciled", nil), http.StatusOK)
	foundNever, foundStale, foundFresh := false, false, false
	for _, a := range filtered {
		switch a.ID {
		case neverAcc.ID:
			foundNever = true
		case staleAcc.ID:
			foundStale = true
		case cashBox.ID:
			foundFresh = true
		}
	}
	if !foundNever || !foundStale || foundFresh {
		t.Fatalf("not_reconciled_days=7 got never=%t stale=%t fresh=%t, want true/true/false", foundNever, foundStale, foundFresh)
	}
	// Never-reconciled (NULL) must sort before staleAcc when sort=oldest_reconciled.
	if len(filtered) < 2 || filtered[0].ID != neverAcc.ID {
		t.Fatalf("oldest_reconciled order = %+v, want never-reconciled first", filtered)
	}
}

func TestReconciliationDifferenceSelfClosesAfterMissingEntries(t *testing.T) {
	h := setupReconciliationHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	t0 := time.Now().UTC().Add(-72 * time.Hour).Truncate(time.Second)
	tRec := time.Now().UTC().Add(-24 * time.Hour).Truncate(time.Second)

	// Scenario A: Missing immediate entry payment dated before reconciliation closes the discrepancy.
	boxA := h.createMoneyAccount(t, "cash_box", "صندوق سناریو الف", &h.siteA)
	h.seedOpening(t, boxA.ID, 1_000_000, t0)

	recA := decodeJSONBody[Reconciliation](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/money-accounts/"+boxA.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 880_000,
		"reason":                "کسری پیدا نشده",
		"reconciled_at":         tRec.Format(time.RFC3339),
	}), http.StatusCreated)
	discAID := uuid.MustParse(*recA.DiscrepancyID)

	// Record the missing entry with immediate payment dated BEFORE tRec.
	entryRes := h.req(t, "rec-admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":                  "out",
		"title":                 "خرید فراموش‌شده",
		"category_id":           h.costCatID.String(),
		"amount":                "12000",
		"occurred_at":           tRec.Add(-2 * time.Hour).Format(time.RFC3339),
		"counterparty_party_id": h.supplierID.String(),
		"site_id":               h.siteA.String(),
		"payment": map[string]any{
			"money_account_id": boxA.ID,
			"method":           "cash",
			"paid_at":          tRec.Add(-2 * time.Hour).Format(time.RFC3339),
		},
	})
	createdEntry := decodeJSONBody[Entry](t, entryRes, http.StatusCreated)

	discAAfter, err := h.discrepancyStore.Get(orgCtx, discAID)
	if err != nil {
		t.Fatalf("get discA: %v", err)
	}
	if discAAfter.Status != discrepancies.StatusResolved || discAAfter.ResolutionKind == nil || *discAAfter.ResolutionKind != "auto_closed" {
		t.Fatalf("discA after missing entry = %+v, want resolved/auto_closed", discAAfter)
	}
	if len(discAAfter.ResultingRefs) != 1 || discAAfter.ResultingRefs[0].ID.String() != createdEntry.ID {
		t.Fatalf("discA resulting_refs = %+v, want entry %s", discAAfter.ResultingRefs, createdEntry.ID)
	}

	// Scenario B: Two standalone payments totaling the difference close it on the second one;
	// a payment dated AFTER tRec must NOT close it.
	boxB := h.createMoneyAccount(t, "cash_box", "صندوق سناریو ب", &h.siteA)
	h.seedOpening(t, boxB.ID, 500_000, t0)
	recB := decodeJSONBody[Reconciliation](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/money-accounts/"+boxB.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 400_000,
		"reason":                "کسری دو فاکتور",
		"reconciled_at":         tRec.Format(time.RFC3339),
	}), http.StatusCreated)
	discBID := uuid.MustParse(*recB.DiscrepancyID)

	// Payment dated AFTER tRec (-100,000) must NOT close recB.
	_ = decodeJSONBody[FinancePayment](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/payments", map[string]any{
		"direction":             "out",
		"money_account_id":      boxB.ID,
		"amount":                "10000",
		"method":                "cash",
		"paid_at":               tRec.Add(time.Hour).Format(time.RFC3339),
		"counterparty_party_id": h.supplierID.String(),
	}), http.StatusCreated)
	if d, _ := h.discrepancyStore.Get(orgCtx, discBID); d.Status != discrepancies.StatusOpen {
		t.Fatalf("post-reconciliation payment should NOT close discB, status=%s", d.Status)
	}

	// Partial payment dated BEFORE tRec (-40,000) leaves discB open.
	_ = decodeJSONBody[FinancePayment](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/payments", map[string]any{
		"direction":             "out",
		"money_account_id":      boxB.ID,
		"amount":                "4000",
		"method":                "cash",
		"paid_at":               tRec.Add(-3 * time.Hour).Format(time.RFC3339),
		"counterparty_party_id": h.supplierID.String(),
	}), http.StatusCreated)
	if d, _ := h.discrepancyStore.Get(orgCtx, discBID); d.Status != discrepancies.StatusOpen {
		t.Fatalf("partial payment should leave discB open, status=%s", d.Status)
	}

	// Second payment dated BEFORE tRec (-60,000) explains full -100,000 and closes discB!
	p2 := decodeJSONBody[FinancePayment](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/payments", map[string]any{
		"direction":             "out",
		"money_account_id":      boxB.ID,
		"amount":                "6000",
		"method":                "cash",
		"paid_at":               tRec.Add(-1 * time.Hour).Format(time.RFC3339),
		"counterparty_party_id": h.supplierID.String(),
	}), http.StatusCreated)
	discBAfter, err := h.discrepancyStore.Get(orgCtx, discBID)
	if err != nil {
		t.Fatal(err)
	}
	if discBAfter.Status != discrepancies.StatusResolved || len(discBAfter.ResultingRefs) != 1 || discBAfter.ResultingRefs[0].ID.String() != p2.ID {
		t.Fatalf("discB after full explanation = %+v, want resolved with payment %s", discBAfter, p2.ID)
	}

	// Scenario C: Missing incoming transfer dated before reconciliation closes +200,000 discrepancy.
	boxC := h.createMoneyAccount(t, "bank_account", "حساب بانکی سناریو ج", nil)
	recC := decodeJSONBody[Reconciliation](t, h.req(t, "rec-admin", http.MethodPost, "/api/v1/money-accounts/"+boxC.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 200_000,
		"reason":                "واریز ثبت‌نشده",
		"reconciled_at":         tRec.Format(time.RFC3339),
	}), http.StatusCreated)
	discCID := uuid.MustParse(*recC.DiscrepancyID)

	trResp := h.req(t, "rec-admin", http.MethodPost, "/api/v1/transfers", map[string]any{
		"money_account_id":    boxA.ID,
		"to_money_account_id": boxC.ID,
		"amount":              "20000",
		"occurred_at":         tRec.Add(-30 * time.Minute).Format(time.RFC3339),
	})
	tr := decodeJSONBody[Entry](t, trResp, http.StatusCreated)
	discCAfter, err := h.discrepancyStore.Get(orgCtx, discCID)
	if err != nil {
		t.Fatal(err)
	}
	if discCAfter.Status != discrepancies.StatusResolved || len(discCAfter.ResultingRefs) != 1 || discCAfter.ResultingRefs[0].ID.String() != tr.ID {
		t.Fatalf("discC after incoming transfer = %+v, want resolved with transfer %s", discCAfter, tr.ID)
	}
}

func TestReconciliationSiteScopeAndTenancyIsolation(t *testing.T) {
	h := setupReconciliationHarness(t)
	boxA := h.createMoneyAccount(t, "cash_box", "صندوق شعبه A", &h.siteA)
	boxB := h.createMoneyAccount(t, "cash_box", "صندوق شعبه B", &h.siteB)
	bankOrg := h.createMoneyAccount(t, "bank_account", "حساب کل", nil)

	// Cashier lacks finance.accounts.reconcile -> 403.
	cashierDenied := h.req(t, "rec-cashier-a", http.MethodPost, "/api/v1/money-accounts/"+boxA.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 0,
	})
	_ = cashierDenied.Body.Close()
	if cashierDenied.StatusCode != http.StatusForbidden {
		t.Fatalf("cashier reconcile status = %d, want 403", cashierDenied.StatusCode)
	}

	// Site A manager can reconcile Site A box (201) and read it (200),
	// but is forbidden on Site B box and org-level bank account (403).
	okSiteA := h.req(t, "rec-site-mgr-a", http.MethodPost, "/api/v1/money-accounts/"+boxA.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 0,
	})
	_ = okSiteA.Body.Close()
	if okSiteA.StatusCode != http.StatusCreated {
		t.Fatalf("siteA manager reconcile boxA status = %d, want 201", okSiteA.StatusCode)
	}
	listSiteA := h.req(t, "rec-site-mgr-a", http.MethodGet, "/api/v1/money-accounts/"+boxA.ID+"/reconciliations", nil)
	_ = listSiteA.Body.Close()
	if listSiteA.StatusCode != http.StatusOK {
		t.Fatalf("siteA manager list boxA reconciliations = %d, want 200", listSiteA.StatusCode)
	}

	for _, deniedID := range []string{boxB.ID, bankOrg.ID} {
		postDenied := h.req(t, "rec-site-mgr-a", http.MethodPost, "/api/v1/money-accounts/"+deniedID+"/reconciliations", map[string]any{
			"counted_balance_minor": 0,
		})
		_ = postDenied.Body.Close()
		if postDenied.StatusCode != http.StatusForbidden {
			t.Fatalf("siteA manager reconcile %s status = %d, want 403", deniedID, postDenied.StatusCode)
		}
		getDenied := h.req(t, "rec-site-mgr-a", http.MethodGet, "/api/v1/money-accounts/"+deniedID+"/reconciliations", nil)
		_ = getDenied.Body.Close()
		if getDenied.StatusCode != http.StatusForbidden {
			t.Fatalf("siteA manager list %s status = %d, want 403", deniedID, getDenied.StatusCode)
		}
	}

	// Accountant has finance.accounts.read only (not finance.accounts.reconcile) -> 403.
	acctDenied := h.req(t, "rec-accountant", http.MethodPost, "/api/v1/money-accounts/"+bankOrg.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 50_000,
		"reason":                "موجودی واقعی بانک",
	})
	_ = acctDenied.Body.Close()
	if acctDenied.StatusCode != http.StatusForbidden {
		t.Fatalf("accountant reconcile bankOrg status = %d, want 403", acctDenied.StatusCode)
	}

	// Admin (org-wide finance.accounts.reconcile) can reconcile org-level bank account (201).
	acctBank := h.req(t, "rec-admin", http.MethodPost, "/api/v1/money-accounts/"+bankOrg.ID+"/reconciliations", map[string]any{
		"counted_balance_minor": 50_000,
		"reason":                "موجودی واقعی بانک",
	})
	recBank := decodeJSONBody[Reconciliation](t, acctBank, http.StatusCreated)

	// Cross-org tenancy isolation: org B cannot see or reconcile org A's account.
	orgB := uuid.MustParse("b7d4e72c-3f9a-4a94-9c0e-5ab9f63b1d24")
	ctxB := tenancy.WithOrg(context.Background(), orgB)
	if _, err := h.store.ReconcileMoneyAccount(ctxB, ReconcileMoneyAccountInput{
		MoneyAccountID:      uuid.MustParse(bankOrg.ID),
		CountedBalanceMinor: 0,
		ActorSubject:        "orgb-admin",
	}); err != ErrMoneyAccountNotFound {
		t.Fatalf("cross-org ReconcileMoneyAccount err = %v, want ErrMoneyAccountNotFound", err)
	}
	if _, _, err := h.store.ListReconciliations(ctxB, uuid.MustParse(bankOrg.ID), 50, 0); err != ErrMoneyAccountNotFound {
		t.Fatalf("cross-org ListReconciliations err = %v, want ErrMoneyAccountNotFound", err)
	}

	// Insert-only trigger rejects UPDATE and DELETE on expenses.reconciliations.
	if _, err := h.db.Exec(`UPDATE expenses.reconciliations SET reason = 'tamper' WHERE id = $1`, recBank.ID); err == nil {
		t.Fatal("UPDATE on expenses.reconciliations succeeded, want append-only trigger rejection")
	}
	if _, err := h.db.Exec(`DELETE FROM expenses.reconciliations WHERE id = $1`, recBank.ID); err == nil {
		t.Fatal("DELETE on expenses.reconciliations succeeded, want append-only trigger rejection")
	}

	// Force RLS isolation check using a non-owner role.
	role := "falak_rec_rls_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	for _, stmt := range []string{
		fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA expenses TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, INSERT ON expenses.reconciliations TO "%s"`, role),
	} {
		if _, err := h.db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	t.Cleanup(func() {
		_, _ = h.db.Exec(fmt.Sprintf(`DROP OWNED BY "%s"`, role))
		_, _ = h.db.Exec(fmt.Sprintf(`DROP ROLE IF EXISTS "%s"`, role))
	})
	conn, err := h.db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(context.Background(), fmt.Sprintf(`SET ROLE "%s"`, role)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(context.Background(), `SELECT set_config('app.org_id', $1, false)`, orgB.String()); err != nil {
		t.Fatal(err)
	}
	var leakedCount int
	if err := conn.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM expenses.reconciliations`).Scan(&leakedCount); err != nil {
		t.Fatal(err)
	}
	if leakedCount != 0 {
		t.Fatalf("RLS under orgB leaked %d reconciliation rows, want 0", leakedCount)
	}
}
