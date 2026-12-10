package expenses

import (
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
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type testPartyPort struct{ store parties.Store }

func (p testPartyPort) PartyExists(ctx context.Context, id uuid.UUID) (bool, error) {
	_, err := p.store.GetParty(ctx, id)
	if err == nil {
		return true, nil
	}
	if err == parties.ErrNotFound {
		return false, nil
	}
	return false, err
}

func (p testPartyPort) PartyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	return p.store.PartyNames(ctx, ids)
}

func (p testPartyPort) SearchPartyIDs(ctx context.Context, query string) ([]uuid.UUID, error) {
	return p.store.SearchPartyIDs(ctx, query)
}

func (p testPartyPort) PartyRoles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]PartyRole, error) {
	raw, err := p.store.PartyRoles(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID][]PartyRole, len(raw))
	for id, roles := range raw {
		mapped := make([]PartyRole, len(roles))
		for i, r := range roles {
			mapped[i] = PartyRole(r)
		}
		out[id] = mapped
	}
	return out, nil
}

func (p testPartyPort) PartyPaymentDetailBelongsToParty(ctx context.Context, partyID, detailID uuid.UUID) (bool, error) {
	return p.store.PartyPaymentDetailBelongsToParty(ctx, partyID, detailID)
}

type stubAccountUsageChecker struct {
	inUse map[uuid.UUID]bool
}

func (c stubAccountUsageChecker) AccountInUseTx(_ context.Context, _ *sql.Tx, _, accountID uuid.UUID) (bool, error) {
	return c.inUse[accountID], nil
}

type moneyAccountsHarness struct {
	db         *sql.DB
	app        *fiber.App
	store      *PostgresStore
	siteStore  structure.Store
	partyStore parties.Store
	siteA      uuid.UUID
	siteB      uuid.UUID
	partyA     uuid.UUID
	partyB     uuid.UUID
	tokens     map[string]string
}

func setupMoneyAccountsHarness(t *testing.T, usage AccountUsageChecker) *moneyAccountsHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("sync system roles: %v", err)
	}

	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteStore := structure.NewPostgresStore(db)
	siteA, err := siteStore.DefaultSite(orgCtx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	siteB, err := siteStore.CreateSite(orgCtx, structure.CreateSiteInput{Name: "شعبه دوم", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("create site B: %v", err)
	}

	partyStore := parties.NewPostgresStore(db).WithSites(testStructureSiteReader{store: siteStore})
	pA, err := partyStore.CreateParty(orgCtx, parties.CreatePartyInput{
		Kind: parties.KindPerson, DisplayName: "علی محمدی", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create party A: %v", err)
	}
	pB, err := partyStore.CreateParty(orgCtx, parties.CreatePartyInput{
		Kind: parties.KindPerson, DisplayName: "سارا رضایی", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create party B: %v", err)
	}

	// Custom role granting site-scoped finance.accounts.read + finance.accounts.manage.
	accessStore := identity.NewPostgresAccessStore(db)
	if err := accessStore.CreateRoleDefinition(orgCtx, identity.RoleDefinition{
		Key:  "site_account_mgr",
		Name: "Site Account Manager",
		Permissions: []authorization.Permission{
			identity.PermFinanceAccountsRead,
			identity.PermFinanceAccountsManage,
			identity.PermStructureSitesRead,
		},
	}, "setup"); err != nil {
		t.Fatalf("create custom role: %v", err)
	}

	for _, assign := range []struct {
		subject, role, scopeType, scopeID string
	}{
		{"ma-admin", "admin", "", ""},
		{"ma-accountant", "accountant", "", ""},
		{"ma-cashier", "cashier", "site", siteA.ID.String()},
		{"ma-site-a-mgr", "site_manager", "site", siteA.ID.String()},
		{"ma-site-a-acct-mgr", "site_account_mgr", "site", siteA.ID.String()},
		{"ma-site-b-acct-mgr", "site_account_mgr", "site", siteB.ID.String()},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`,
			testutil.OrgID, assign.subject, assign.role, assign.scopeType, assign.scopeID); err != nil {
			t.Fatal(err)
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
	authenticator := identity.Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  identity.Repository{Store: accessStore},
		Authorizer:  authorizer,
	}

	store := newTestExpenseStore(db).WithPartySync(partyStore)
	if usage != nil {
		store = store.WithAccountUsageChecker(usage)
	}

	app := newTestApp()
	Handler{
		Store:     store,
		Storage:   &memoryObjectStore{objects: make(map[string][]byte)},
		Sites:     testStructureSiteReader{store: siteStore},
		Parties:   testPartyPort{store: partyStore},
		MaxUpload: 10 << 20,
		Auth:      authenticator,
	}.RegisterRoutes(app.Group("/api/v1"))

	tokens := make(map[string]string)
	for _, sub := range []string{"ma-admin", "ma-accountant", "ma-cashier", "ma-site-a-mgr", "ma-site-a-acct-mgr", "ma-site-b-acct-mgr"} {
		tok, signErr := orbittoken.SignAccessToken(key, "test-key", sub, time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		tokens[sub] = tok
	}

	return &moneyAccountsHarness{
		db:         db,
		app:        app,
		store:      store,
		siteStore:  siteStore,
		partyStore: partyStore,
		siteA:      siteA.ID,
		siteB:      siteB.ID,
		partyA:     pA.ID,
		partyB:     pB.ID,
		tokens:     tokens,
	}
}

func (h *moneyAccountsHarness) req(t *testing.T, who, method, path, body string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+h.tokens[who])
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := h.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func requireAPIError(t *testing.T, res *http.Response, wantStatus int, wantCode apierr.Code) {
	t.Helper()
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != wantStatus {
		t.Fatalf("status = %d, want %d; body = %s", res.StatusCode, wantStatus, raw)
	}
	if wantCode != "" {
		var env struct {
			Error apierr.Code `json:"error"`
		}
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatalf("decode error envelope: %v; body = %s", err, raw)
		}
		if env.Error != wantCode {
			t.Fatalf("error code = %q, want %q; body = %s", env.Error, wantCode, raw)
		}
	}
}

func TestMoneyAccountsTypedKindsConstraintsAndHolderSync(t *testing.T) {
	h := setupMoneyAccountsHarness(t, nil)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	// 1. Legacy POST /api/v1/accounts sets holder_party_id in the same tx without duplicating party.
	res1 := h.req(t, "ma-admin", http.MethodPost, "/api/v1/accounts", `{"holder_name":"علی محمدی","bank_name":"سامان","account_ref":"6219-1111"}`)
	if res1.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(res1.Body)
		t.Fatalf("POST /api/v1/accounts status = %d, body = %s", res1.StatusCode, b)
	}
	var legacyAcc Account
	_ = json.NewDecoder(res1.Body).Decode(&legacyAcc)
	_ = res1.Body.Close()

	var gotKind, gotCurrency string
	var gotHolderParty uuid.NullUUID
	if err := h.db.QueryRow(`SELECT kind, currency, holder_party_id FROM expenses.accounts WHERE org_id=$1 AND id=$2`,
		testutil.OrgID, legacyAcc.ID).Scan(&gotKind, &gotCurrency, &gotHolderParty); err != nil {
		t.Fatalf("query legacy created account: %v", err)
	}
	if gotKind != "bank_card" || gotCurrency != "IRR" || !gotHolderParty.Valid || gotHolderParty.UUID != h.partyA {
		t.Fatalf("legacy account = (kind=%q, currency=%q, holder_party_id=%+v), want (bank_card, IRR, %s)",
			gotKind, gotCurrency, gotHolderParty, h.partyA)
	}

	// 2. Separate cash_box and «صندوق انعام» tip cash box per site.
	cbRes := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		fmt.Sprintf(`{"kind":"cash_box","label":"صندوق شعبه اصلی","site_id":%q,"is_tip_box":false}`, h.siteA))
	if cbRes.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(cbRes.Body)
		t.Fatalf("create cash_box status = %d, body = %s", cbRes.StatusCode, b)
	}
	var cashBox MoneyAccount
	_ = json.NewDecoder(cbRes.Body).Decode(&cashBox)
	_ = cbRes.Body.Close()
	if cashBox.Kind != KindCashBox || cashBox.IsTipBox || cashBox.SiteID == nil || *cashBox.SiteID != h.siteA.String() {
		t.Fatalf("cash_box = %+v", cashBox)
	}

	tipRes := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		fmt.Sprintf(`{"kind":"cash_box","label":"صندوق انعام","site_id":%q,"is_tip_box":true}`, h.siteA))
	if tipRes.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(tipRes.Body)
		t.Fatalf("create tip box status = %d, body = %s", tipRes.StatusCode, b)
	}
	var tipBox MoneyAccount
	_ = json.NewDecoder(tipRes.Body).Decode(&tipBox)
	_ = tipRes.Body.Close()
	if tipBox.Kind != KindCashBox || !tipBox.IsTipBox || tipBox.SiteID == nil || *tipBox.SiteID != h.siteA.String() {
		t.Fatalf("tip box = %+v", tipBox)
	}

	// Second active tip box on the same site is refused (409).
	dupTip := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		fmt.Sprintf(`{"kind":"cash_box","label":"صندوق انعام ۲","site_id":%q,"is_tip_box":true}`, h.siteA))
	requireAPIError(t, dupTip, http.StatusConflict, apierr.MoneyAccountTipBoxExists)

	// Separate tip box on site B succeeds.
	tipB := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		fmt.Sprintf(`{"kind":"cash_box","label":"صندوق انعام شعبه ۲","site_id":%q,"is_tip_box":true}`, h.siteB))
	if tipB.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(tipB.Body)
		t.Fatalf("create site B tip box = %d, body = %s", tipB.StatusCode, b)
	}
	_ = tipB.Body.Close()

	// 3. Support all remaining kinds: petty_cash, personal, bank_account, pos_terminal, marketplace.
	for _, tc := range []struct {
		name string
		body string
	}{
		{"petty_cash", fmt.Sprintf(`{"kind":"petty_cash","label":"تنخواه علی","holder_party_id":%q}`, h.partyA)},
		{"personal", fmt.Sprintf(`{"kind":"personal","label":"کارت شخصی مدیر","holder_party_id":%q,"card_number":"6037991122334455"}`, h.partyB)},
		{"bank_account", `{"kind":"bank_account","label":"حساب جاری سامان","bank_code":"SAMAN","bank_name":"سامان","account_number":"123-456","iban":"IR060560000000000123456789"}`},
		{"pos_terminal", fmt.Sprintf(`{"kind":"pos_terminal","label":"پوز صندوق ۱","site_id":%q,"bank_code":"MELLAT"}`, h.siteA)},
		{"marketplace", `{"kind":"marketplace","label":"اسنپ‌فود"}`},
	} {
		r := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts", tc.body)
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("create %s = %d, body = %s", tc.name, r.StatusCode, raw)
		}
		var obj map[string]any
		_ = json.Unmarshal(raw, &obj)
		if _, hasBalance := obj["balance"]; hasBalance {
			t.Fatalf("money account %s response unexpectedly exposed balance field", tc.name)
		}
		if _, hasBalanceMinor := obj["balance_minor"]; hasBalanceMinor {
			t.Fatalf("money account %s response unexpectedly exposed balance_minor field", tc.name)
		}
	}

	// 4. DB CHECK constraints enforce kind/site/holder/tip-box rules directly in PostgreSQL.
	for _, badSQL := range []struct {
		name  string
		query string
		args  []any
	}{
		{
			name:  "cash_box without site_id",
			query: `INSERT INTO expenses.accounts(id,org_id,kind,label,currency) VALUES($1,$2,'cash_box','No site','IRR')`,
			args:  []any{uuid.New(), testutil.OrgID},
		},
		{
			name:  "pos_terminal without site_id",
			query: `INSERT INTO expenses.accounts(id,org_id,kind,label,currency) VALUES($1,$2,'pos_terminal','No site POS','IRR')`,
			args:  []any{uuid.New(), testutil.OrgID},
		},
		{
			name:  "tip box on non-cash_box",
			query: `INSERT INTO expenses.accounts(id,org_id,kind,label,site_id,is_tip_box,currency) VALUES($1,$2,'bank_card','Bad tip',$3,true,'IRR')`,
			args:  []any{uuid.New(), testutil.OrgID, h.siteA},
		},
		{
			name:  "petty_cash without holder_party_id",
			query: `INSERT INTO expenses.accounts(id,org_id,kind,label,currency) VALUES($1,$2,'petty_cash','No holder','IRR')`,
			args:  []any{uuid.New(), testutil.OrgID},
		},
		{
			name:  "personal without holder_party_id",
			query: `INSERT INTO expenses.accounts(id,org_id,kind,label,currency) VALUES($1,$2,'personal','No holder personal','IRR')`,
			args:  []any{uuid.New(), testutil.OrgID},
		},
	} {
		tx, err := database.BeginTx(ctx, h.db, nil)
		if err != nil {
			t.Fatal(err)
		}
		_, execErr := tx.ExecContext(ctx, badSQL.query, badSQL.args...)
		_ = tx.Rollback()
		if execErr == nil {
			t.Fatalf("DB CHECK constraint did not reject %s", badSQL.name)
		}
	}
}

func TestMoneyAccountsImmutabilityAndAuditLog(t *testing.T) {
	checker := stubAccountUsageChecker{inUse: make(map[uuid.UUID]bool)}
	h := setupMoneyAccountsHarness(t, checker)

	// Create an unreferenced bank_account.
	createRes := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		`{"kind":"bank_account","label":"حساب اصلی","notes":"یادداشت اولیه","currency":"IRR"}`)
	if createRes.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(createRes.Body)
		t.Fatalf("create status = %d, body = %s", createRes.StatusCode, b)
	}
	var acc MoneyAccount
	_ = json.NewDecoder(createRes.Body).Decode(&acc)
	_ = createRes.Body.Close()

	// Verify account.created audit row exists.
	var auditCount int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.expense_audit WHERE org_id=$1 AND target_type='money_account' AND target_id=$2 AND action='account.created'`,
		testutil.OrgID, acc.ID).Scan(&auditCount); err != nil || auditCount != 1 {
		t.Fatalf("account.created audit count = %d (err=%v), want 1", auditCount, err)
	}

	// While unreferenced, kind and currency can be updated.
	unreferencedUpdate := h.req(t, "ma-admin", http.MethodPatch, "/api/v1/money-accounts/"+acc.ID,
		`{"kind":"bank_card","currency":"USD","label":"کارت دلاری","notes":"یادداشت دوم"}`)
	if unreferencedUpdate.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(unreferencedUpdate.Body)
		t.Fatalf("unreferenced kind/currency update = %d, body = %s", unreferencedUpdate.StatusCode, b)
	}
	_ = unreferencedUpdate.Body.Close()

	// Verify account.updated audit row captured before and after snapshots.
	var beforeRaw, afterRaw []byte
	if err := h.db.QueryRow(`SELECT before, after FROM expenses.expense_audit WHERE org_id=$1 AND target_type='money_account' AND target_id=$2 AND action='account.updated' ORDER BY created_at DESC LIMIT 1`,
		testutil.OrgID, acc.ID).Scan(&beforeRaw, &afterRaw); err != nil {
		t.Fatalf("query account.updated audit: %v", err)
	}
	var beforeSnap, afterSnap MoneyAccount
	_ = json.Unmarshal(beforeRaw, &beforeSnap)
	_ = json.Unmarshal(afterRaw, &afterSnap)
	if beforeSnap.Label != "حساب اصلی" || afterSnap.Label != "کارت دلاری" ||
		beforeSnap.Kind != KindBankAccount || afterSnap.Kind != KindBankCard ||
		beforeSnap.Currency != "IRR" || afterSnap.Currency != "USD" {
		t.Fatalf("audit before/after mismatch: before=%+v after=%+v", beforeSnap, afterSnap)
	}

	// Reference the account from an expense -> kind and currency must lock.
	catID := "c1111111-1111-1111-1111-111111111111"
	if _, err := h.db.Exec(`INSERT INTO expenses.expenses(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,purchase_at,uploader_subject,account_id,record_status,posted_at)
		VALUES($1,$2,'Test Expense',$3,'IRR','toman','100','1000',now(),'ma-admin',$4,'posted',now())`,
		uuid.New(), testutil.OrgID, catID, acc.ID); err != nil {
		t.Fatalf("insert referencing expense: %v", err)
	}

	kindLockRes := h.req(t, "ma-admin", http.MethodPatch, "/api/v1/money-accounts/"+acc.ID, `{"kind":"marketplace"}`)
	requireAPIError(t, kindLockRes, http.StatusConflict, apierr.MoneyAccountKindLocked)

	currLockRes := h.req(t, "ma-admin", http.MethodPatch, "/api/v1/money-accounts/"+acc.ID, `{"currency":"EUR"}`)
	requireAPIError(t, currLockRes, http.StatusConflict, apierr.MoneyAccountCurrencyLocked)

	// Sending the same kind/currency alongside a label/notes edit succeeds and audits before/after.
	metaRes := h.req(t, "ma-admin", http.MethodPatch, "/api/v1/money-accounts/"+acc.ID,
		`{"kind":"bank_card","currency":"USD","label":"کارت تاییدشده","notes":"یادداشت نهایی"}`)
	if metaRes.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(metaRes.Body)
		t.Fatalf("metadata edit on referenced account = %d, body = %s", metaRes.StatusCode, b)
	}
	_ = metaRes.Body.Close()

	// Also verify the AccountUsageChecker seam (#493 entries / #494 payments) locks kind & currency.
	createRes2 := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		`{"kind":"marketplace","label":"دیجی‌کالا"}`)
	if createRes2.StatusCode != http.StatusCreated {
		t.Fatal("create marketplace account failed")
	}
	var acc2 MoneyAccount
	_ = json.NewDecoder(createRes2.Body).Decode(&acc2)
	_ = createRes2.Body.Close()
	checker.inUse[uuid.MustParse(acc2.ID)] = true

	seamKindLock := h.req(t, "ma-admin", http.MethodPatch, "/api/v1/money-accounts/"+acc2.ID, `{"kind":"bank_account"}`)
	requireAPIError(t, seamKindLock, http.StatusConflict, apierr.MoneyAccountKindLocked)
}

func TestMoneyAccountsSiteScopeAndPermissions(t *testing.T) {
	h := setupMoneyAccountsHarness(t, nil)

	// Create one org-level account (site_id=nil), one Site A account, and one Site B account.
	decodeCreated := func(body string) MoneyAccount {
		res := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts", body)
		if res.StatusCode != http.StatusCreated {
			b, _ := io.ReadAll(res.Body)
			t.Fatalf("create %s = %d, body = %s", body, res.StatusCode, b)
		}
		var ma MoneyAccount
		_ = json.NewDecoder(res.Body).Decode(&ma)
		_ = res.Body.Close()
		return ma
	}
	orgAcc := decodeCreated(`{"kind":"bank_account","label":"حساب مرکزی سازمان"}`)
	siteAAcc := decodeCreated(fmt.Sprintf(`{"kind":"cash_box","label":"صندوق شعبه الف","site_id":%q}`, h.siteA))
	siteBAcc := decodeCreated(fmt.Sprintf(`{"kind":"cash_box","label":"صندوق شعبه ب","site_id":%q}`, h.siteB))

	// 1. Cashier has no finance.accounts.* permissions -> 403.
	cashierList := h.req(t, "ma-cashier", http.MethodGet, "/api/v1/money-accounts", "")
	_ = cashierList.Body.Close()
	if cashierList.StatusCode != http.StatusForbidden {
		t.Fatalf("cashier GET /api/v1/money-accounts = %d, want 403", cashierList.StatusCode)
	}

	// 2. Accountant has org-level finance.accounts.read (all accounts visible) but NOT manage -> 403 on write.
	acctList := h.req(t, "ma-accountant", http.MethodGet, "/api/v1/money-accounts", "")
	if acctList.StatusCode != http.StatusOK {
		t.Fatalf("accountant GET = %d, want 200", acctList.StatusCode)
	}
	var acctItems []MoneyAccount
	_ = json.NewDecoder(acctList.Body).Decode(&acctItems)
	_ = acctList.Body.Close()
	if len(acctItems) != 3 {
		t.Fatalf("accountant sees %d accounts, want 3 (org + siteA + siteB)", len(acctItems))
	}
	acctWrite := h.req(t, "ma-accountant", http.MethodPost, "/api/v1/money-accounts", `{"kind":"marketplace","label":"No"}`)
	_ = acctWrite.Body.Close()
	if acctWrite.StatusCode != http.StatusForbidden {
		t.Fatalf("accountant POST = %d, want 403", acctWrite.StatusCode)
	}

	// 3. Site-A manager (site_manager) sees only Site A accounts (not org-level, not Site B).
	smList := h.req(t, "ma-site-a-mgr", http.MethodGet, "/api/v1/money-accounts", "")
	if smList.StatusCode != http.StatusOK {
		t.Fatalf("site_manager GET = %d, want 200", smList.StatusCode)
	}
	var smItems []MoneyAccount
	_ = json.NewDecoder(smList.Body).Decode(&smItems)
	_ = smList.Body.Close()
	if len(smItems) != 1 || smItems[0].ID != siteAAcc.ID {
		t.Fatalf("site-A manager sees %+v, want only siteAAcc (%s)", smItems, siteAAcc.ID)
	}

	// Site-A caller cannot GET org-level account or Site B account directly, nor filter by siteB.
	for _, deniedPath := range []string{
		"/api/v1/money-accounts/" + orgAcc.ID,
		"/api/v1/money-accounts/" + siteBAcc.ID,
		"/api/v1/money-accounts?site_id=" + h.siteB.String(),
	} {
		r := h.req(t, "ma-site-a-acct-mgr", http.MethodGet, deniedPath, "")
		_ = r.Body.Close()
		if r.StatusCode != http.StatusForbidden {
			t.Fatalf("site-A caller GET %s = %d, want 403", deniedPath, r.StatusCode)
		}
	}

	// Site-A account manager can create/edit on Site A, but is refused on Site B or org-level (site_id=nil).
	okCreate := h.req(t, "ma-site-a-acct-mgr", http.MethodPost, "/api/v1/money-accounts",
		fmt.Sprintf(`{"kind":"pos_terminal","label":"پوز ۲ الف","site_id":%q}`, h.siteA))
	_ = okCreate.Body.Close()
	if okCreate.StatusCode != http.StatusCreated {
		t.Fatalf("site-A account manager create on site A = %d, want 201", okCreate.StatusCode)
	}

	for _, deniedCreate := range []string{
		`{"kind":"bank_account","label":"حساب سازمانی"}`,
		fmt.Sprintf(`{"kind":"pos_terminal","label":"پوز ب","site_id":%q}`, h.siteB),
	} {
		r := h.req(t, "ma-site-a-acct-mgr", http.MethodPost, "/api/v1/money-accounts", deniedCreate)
		_ = r.Body.Close()
		if r.StatusCode != http.StatusForbidden {
			t.Fatalf("site-A caller POST %s = %d, want 403", deniedCreate, r.StatusCode)
		}
	}

	for _, deniedPatch := range []struct {
		id   string
		body string
	}{
		{orgAcc.ID, `{"label":"Hijack org"}`},
		{siteBAcc.ID, `{"label":"Hijack site B"}`},
		{siteAAcc.ID, fmt.Sprintf(`{"site_id":%q}`, h.siteB)},
		{siteAAcc.ID, `{"site_id":null}`},
	} {
		r := h.req(t, "ma-site-a-acct-mgr", http.MethodPatch, "/api/v1/money-accounts/"+deniedPatch.id, deniedPatch.body)
		_ = r.Body.Close()
		if r.StatusCode != http.StatusForbidden {
			t.Fatalf("site-A caller PATCH %s %s = %d, want 403", deniedPatch.id, deniedPatch.body, r.StatusCode)
		}
	}
}

func TestLegacyAccountsRoutesIgnoreNonBankAndSiteBoundAccounts(t *testing.T) {
	h := setupMoneyAccountsHarness(t, nil)

	// 1. Legacy-created bank_card (org-level).
	legacyRes := h.req(t, "ma-admin", http.MethodPost, "/api/v1/accounts",
		`{"holder_name":"علی محمدی","bank_name":"سامان","account_ref":"6219-1111"}`)
	if legacyRes.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(legacyRes.Body)
		t.Fatalf("POST /api/v1/accounts = %d, body = %s", legacyRes.StatusCode, b)
	}
	var legacyCard Account
	_ = json.NewDecoder(legacyRes.Body).Decode(&legacyCard)
	_ = legacyRes.Body.Close()

	// 2. Org-level bank_account created through /api/v1/money-accounts.
	orgBankRes := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		`{"kind":"bank_account","label":"حساب جاری سازمانی","bank_name":"ملت"}`)
	if orgBankRes.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(orgBankRes.Body)
		t.Fatalf("create org bank_account = %d, body = %s", orgBankRes.StatusCode, b)
	}
	var orgBank MoneyAccount
	_ = json.NewDecoder(orgBankRes.Body).Decode(&orgBank)
	_ = orgBankRes.Body.Close()

	// 3. Site-bound cash_box, org-level petty_cash, and site-bound bank_card.
	createMA := func(body string) MoneyAccount {
		r := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts", body)
		if r.StatusCode != http.StatusCreated {
			b, _ := io.ReadAll(r.Body)
			t.Fatalf("create money account %s = %d, body = %s", body, r.StatusCode, b)
		}
		var ma MoneyAccount
		_ = json.NewDecoder(r.Body).Decode(&ma)
		_ = r.Body.Close()
		return ma
	}
	cashBox := createMA(fmt.Sprintf(`{"kind":"cash_box","label":"صندوق شعبه الف","site_id":%q}`, h.siteA))
	pettyCash := createMA(fmt.Sprintf(`{"kind":"petty_cash","label":"تنخواه علی","holder_party_id":%q}`, h.partyA))
	siteBankCard := createMA(fmt.Sprintf(`{"kind":"bank_card","label":"کارت شعبه ب","site_id":%q}`, h.siteB))

	// Both legacy list endpoints must contain only org-level bank_card / bank_account rows.
	for _, listPath := range []string{"/api/v1/accounts", "/api/v1/bank-accounts", "/api/v1/accounts?include_inactive=true"} {
		res := h.req(t, "ma-admin", http.MethodGet, listPath, "")
		if res.StatusCode != http.StatusOK {
			b, _ := io.ReadAll(res.Body)
			t.Fatalf("GET %s = %d, body = %s", listPath, res.StatusCode, b)
		}
		var items []Account
		_ = json.NewDecoder(res.Body).Decode(&items)
		_ = res.Body.Close()

		seen := make(map[string]bool, len(items))
		for _, item := range items {
			seen[item.ID] = true
		}
		if !seen[legacyCard.ID] {
			t.Fatalf("GET %s missing legacy bank_card %s", listPath, legacyCard.ID)
		}
		if !seen[orgBank.ID] {
			t.Fatalf("GET %s missing org-level bank_account %s", listPath, orgBank.ID)
		}
		for _, hidden := range []MoneyAccount{cashBox, pettyCash, siteBankCard} {
			if seen[hidden.ID] {
				t.Fatalf("GET %s leaked %s (%s)", listPath, hidden.Kind, hidden.ID)
			}
		}
	}

	// Legacy GET and PATCH on cash_box, petty_cash, and site-bound bank_card must return 404 account_not_found.
	for _, hidden := range []MoneyAccount{cashBox, pettyCash, siteBankCard} {
		getRes := h.req(t, "ma-admin", http.MethodGet, "/api/v1/accounts/"+hidden.ID, "")
		requireAPIError(t, getRes, http.StatusNotFound, apierr.AccountNotFound)

		patchRes := h.req(t, "ma-admin", http.MethodPatch, "/api/v1/accounts/"+hidden.ID, `{"is_active":false}`)
		requireAPIError(t, patchRes, http.StatusNotFound, apierr.AccountNotFound)

		bankPatchRes := h.req(t, "ma-admin", http.MethodPatch, "/api/v1/bank-accounts/"+hidden.ID, `{"holder_name":"Hijack"}`)
		requireAPIError(t, bankPatchRes, http.StatusNotFound, apierr.AccountNotFound)
	}

	// Legacy GET and PATCH on the legacy-created bank card still work as before.
	getLegacy := h.req(t, "ma-admin", http.MethodGet, "/api/v1/accounts/"+legacyCard.ID, "")
	if getLegacy.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(getLegacy.Body)
		t.Fatalf("GET /api/v1/accounts/%s = %d, body = %s", legacyCard.ID, getLegacy.StatusCode, b)
	}
	_ = getLegacy.Body.Close()

	patchLegacy := h.req(t, "ma-admin", http.MethodPatch, "/api/v1/accounts/"+legacyCard.ID, `{"account_ref":"6219-2222"}`)
	if patchLegacy.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(patchLegacy.Body)
		t.Fatalf("PATCH /api/v1/accounts/%s = %d, body = %s", legacyCard.ID, patchLegacy.StatusCode, b)
	}
	var updated Account
	_ = json.NewDecoder(patchLegacy.Body).Decode(&updated)
	_ = patchLegacy.Body.Close()
	if updated.AccountRef == nil || *updated.AccountRef != "6219-2222" {
		t.Fatalf("updated account_ref = %v, want 6219-2222", updated.AccountRef)
	}
}

func TestLegacyAccountPatchPreservesNullableHolderAndBankNames(t *testing.T) {
	h := setupMoneyAccountsHarness(t, nil)

	// Org-level bank_account created with NULL holder_name and NULL bank_name.
	createRes := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		`{"kind":"bank_account","label":"حساب اصلی سازمان"}`)
	if createRes.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(createRes.Body)
		t.Fatalf("create bank_account = %d, body = %s", createRes.StatusCode, b)
	}
	var ma MoneyAccount
	_ = json.NewDecoder(createRes.Body).Decode(&ma)
	_ = createRes.Body.Close()

	patchRes := h.req(t, "ma-admin", http.MethodPatch, "/api/v1/accounts/"+ma.ID, `{"is_active":false}`)
	if patchRes.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(patchRes.Body)
		t.Fatalf("PATCH /api/v1/accounts/%s = %d, body = %s", ma.ID, patchRes.StatusCode, b)
	}
	var patched Account
	_ = json.NewDecoder(patchRes.Body).Decode(&patched)
	_ = patchRes.Body.Close()
	if patched.IsActive {
		t.Fatalf("patched account is_active = true, want false")
	}

	var holderName, bankName sql.NullString
	var label string
	var isActive bool
	if err := h.db.QueryRow(`SELECT holder_name, bank_name, label, is_active FROM expenses.accounts WHERE org_id=$1 AND id=$2`,
		testutil.OrgID, ma.ID).Scan(&holderName, &bankName, &label, &isActive); err != nil {
		t.Fatalf("query account row: %v", err)
	}
	if holderName.Valid {
		t.Fatalf("holder_name after is_active-only PATCH = %q (Valid=true), want NULL", holderName.String)
	}
	if bankName.Valid {
		t.Fatalf("bank_name after is_active-only PATCH = %q (Valid=true), want NULL", bankName.String)
	}
	if label != "حساب اصلی سازمان" || isActive {
		t.Fatalf("label=%q is_active=%v, want 'حساب اصلی سازمان' and false", label, isActive)
	}

	// Org-level bank_account with non-null bank_name and NULL holder_name also keeps both byte-identical on is_active PATCH.
	createBankOnlyRes := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		`{"kind":"bank_account","label":"حساب جاری سامان","bank_name":"سامان"}`)
	if createBankOnlyRes.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(createBankOnlyRes.Body)
		t.Fatalf("create bank_account with bank_name = %d, body = %s", createBankOnlyRes.StatusCode, b)
	}
	var bankOnly MoneyAccount
	_ = json.NewDecoder(createBankOnlyRes.Body).Decode(&bankOnly)
	_ = createBankOnlyRes.Body.Close()

	patchBankOnlyRes := h.req(t, "ma-admin", http.MethodPatch, "/api/v1/accounts/"+bankOnly.ID, `{"is_active":false}`)
	if patchBankOnlyRes.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(patchBankOnlyRes.Body)
		t.Fatalf("PATCH /api/v1/accounts/%s = %d, body = %s", bankOnly.ID, patchBankOnlyRes.StatusCode, b)
	}
	_ = patchBankOnlyRes.Body.Close()

	if err := h.db.QueryRow(`SELECT holder_name, bank_name FROM expenses.accounts WHERE org_id=$1 AND id=$2`,
		testutil.OrgID, bankOnly.ID).Scan(&holderName, &bankName); err != nil {
		t.Fatalf("query bankOnly row: %v", err)
	}
	if holderName.Valid {
		t.Fatalf("bankOnly holder_name after is_active PATCH = %q (Valid=true), want NULL", holderName.String)
	}
	if !bankName.Valid || bankName.String != "سامان" {
		t.Fatalf("bankOnly bank_name after is_active PATCH = %+v, want سامان", bankName)
	}
}

func TestMoneyAccountsMaskSensitiveIdentifiers(t *testing.T) {
	h := setupMoneyAccountsHarness(t, nil)

	const (
		rawAccountNumber = "102030405678"
		rawCardNumber    = "6037991122334455"
		rawIBAN          = "IR060560000000000123456789"
	)

	createRes := h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts", fmt.Sprintf(
		`{"kind":"bank_account","label":"حساب جاری سامان","bank_code":"SAMAN","bank_name":"سامان","account_number":%q,"card_number":%q,"iban":%q}`,
		rawAccountNumber, rawCardNumber, rawIBAN,
	))
	if createRes.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(createRes.Body)
		_ = createRes.Body.Close()
		t.Fatalf("create bank_account = %d, body = %s", createRes.StatusCode, b)
	}
	var created MoneyAccount
	_ = json.NewDecoder(createRes.Body).Decode(&created)
	_ = createRes.Body.Close()

	// Caller without parties.sensitive.read (ma-accountant) gets last-4 masked identifiers on detail and list.
	maskedDetailRes := h.req(t, "ma-accountant", http.MethodGet, "/api/v1/money-accounts/"+created.ID, "")
	if maskedDetailRes.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(maskedDetailRes.Body)
		_ = maskedDetailRes.Body.Close()
		t.Fatalf("accountant GET detail = %d, body = %s", maskedDetailRes.StatusCode, b)
	}
	var maskedDetail MoneyAccount
	_ = json.NewDecoder(maskedDetailRes.Body).Decode(&maskedDetail)
	_ = maskedDetailRes.Body.Close()

	if maskedDetail.AccountNumber == nil || *maskedDetail.AccountNumber != "****5678" {
		t.Fatalf("accountant detail account_number = %v, want ****5678", maskedDetail.AccountNumber)
	}
	if maskedDetail.CardNumber == nil || *maskedDetail.CardNumber != "****4455" {
		t.Fatalf("accountant detail card_number = %v, want ****4455", maskedDetail.CardNumber)
	}
	if maskedDetail.IBAN == nil || *maskedDetail.IBAN != "****6789" {
		t.Fatalf("accountant detail iban = %v, want ****6789", maskedDetail.IBAN)
	}

	maskedListRes := h.req(t, "ma-accountant", http.MethodGet, "/api/v1/money-accounts", "")
	if maskedListRes.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(maskedListRes.Body)
		_ = maskedListRes.Body.Close()
		t.Fatalf("accountant GET list = %d, body = %s", maskedListRes.StatusCode, b)
	}
	var maskedList []MoneyAccount
	_ = json.NewDecoder(maskedListRes.Body).Decode(&maskedList)
	_ = maskedListRes.Body.Close()
	if len(maskedList) != 1 {
		t.Fatalf("accountant list len = %d, want 1", len(maskedList))
	}
	if maskedList[0].AccountNumber == nil || *maskedList[0].AccountNumber != "****5678" {
		t.Fatalf("accountant list account_number = %v, want ****5678", maskedList[0].AccountNumber)
	}
	if maskedList[0].CardNumber == nil || *maskedList[0].CardNumber != "****4455" {
		t.Fatalf("accountant list card_number = %v, want ****4455", maskedList[0].CardNumber)
	}
	if maskedList[0].IBAN == nil || *maskedList[0].IBAN != "****6789" {
		t.Fatalf("accountant list iban = %v, want ****6789", maskedList[0].IBAN)
	}

	// Caller with parties.sensitive.read (ma-admin) gets full unmasked values on detail and list.
	fullDetailRes := h.req(t, "ma-admin", http.MethodGet, "/api/v1/money-accounts/"+created.ID, "")
	if fullDetailRes.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(fullDetailRes.Body)
		_ = fullDetailRes.Body.Close()
		t.Fatalf("admin GET detail = %d, body = %s", fullDetailRes.StatusCode, b)
	}
	var fullDetail MoneyAccount
	_ = json.NewDecoder(fullDetailRes.Body).Decode(&fullDetail)
	_ = fullDetailRes.Body.Close()

	if fullDetail.AccountNumber == nil || *fullDetail.AccountNumber != rawAccountNumber {
		t.Fatalf("admin detail account_number = %v, want %q", fullDetail.AccountNumber, rawAccountNumber)
	}
	if fullDetail.CardNumber == nil || *fullDetail.CardNumber != rawCardNumber {
		t.Fatalf("admin detail card_number = %v, want %q", fullDetail.CardNumber, rawCardNumber)
	}
	if fullDetail.IBAN == nil || *fullDetail.IBAN != rawIBAN {
		t.Fatalf("admin detail iban = %v, want %q", fullDetail.IBAN, rawIBAN)
	}

	fullListRes := h.req(t, "ma-admin", http.MethodGet, "/api/v1/money-accounts", "")
	if fullListRes.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(fullListRes.Body)
		_ = fullListRes.Body.Close()
		t.Fatalf("admin GET list = %d, body = %s", fullListRes.StatusCode, b)
	}
	var fullList []MoneyAccount
	_ = json.NewDecoder(fullListRes.Body).Decode(&fullList)
	_ = fullListRes.Body.Close()
	if len(fullList) != 1 {
		t.Fatalf("admin list len = %d, want 1", len(fullList))
	}
	if fullList[0].AccountNumber == nil || *fullList[0].AccountNumber != rawAccountNumber {
		t.Fatalf("admin list account_number = %v, want %q", fullList[0].AccountNumber, rawAccountNumber)
	}
	if fullList[0].CardNumber == nil || *fullList[0].CardNumber != rawCardNumber {
		t.Fatalf("admin list card_number = %v, want %q", fullList[0].CardNumber, rawCardNumber)
	}
	if fullList[0].IBAN == nil || *fullList[0].IBAN != rawIBAN {
		t.Fatalf("admin list iban = %v, want %q", fullList[0].IBAN, rawIBAN)
	}
}
