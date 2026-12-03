package expenses

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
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
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func decodeMAJSON[T any](t *testing.T, res *http.Response, wantStatus int) T {
	t.Helper()
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != wantStatus {
		t.Fatalf("status = %d, want %d; body = %s", res.StatusCode, wantStatus, raw)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode JSON: %v; body = %s", err, raw)
	}
	return out
}

func TestMoneyAccountExpenseSummaryAndEntriesFilter(t *testing.T) {
	h := setupMoneyAccountsHarness(t, nil)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	outCat, err := h.store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Nature: ptrNature(NatureCostOfSales),
		Slug:   "ma-summary-cogs",
		NameFA: "خرید تست",
		NameEN: "Summary Test COGS",
		Actor:  "setup",
	})
	if err != nil {
		t.Fatalf("insert out category: %v", err)
	}
	inCat, err := h.store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Nature: ptrNature(NatureSales),
		Slug:   "ma-summary-sales",
		NameFA: "فروش تست",
		NameEN: "Summary Test Sales",
		Actor:  "setup",
	})
	if err != nil {
		t.Fatalf("insert in category: %v", err)
	}
	supplier, err := h.partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind:         parties.KindOrganization,
		DisplayName:  "تامین‌کننده خلاصه",
		Roles:        []parties.RoleInput{{Role: parties.RoleSupplier}},
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create supplier: %v", err)
	}

	accA := decodeMAJSON[MoneyAccount](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		fmt.Sprintf(`{"kind":"cash_box","label":"صندوق الف","site_id":%q,"holder_party_id":%q}`, h.siteA, h.partyA)),
		http.StatusCreated)
	accB := decodeMAJSON[MoneyAccount](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		fmt.Sprintf(`{"kind":"cash_box","label":"صندوق ب","site_id":%q}`, h.siteB)),
		http.StatusCreated)
	accEmpty := decodeMAJSON[MoneyAccount](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/money-accounts",
		`{"kind":"bank_account","label":"حساب خالی","bank_name":"ملت"}`),
		http.StatusCreated)

	// Hand-calculated fixture for accA:
	// E1: posted out 1000 Toman (10000 minor), money_account_id=accA, immediate payment 400 Toman (4000 minor) from accA -> unpaid 6000, open.
	e1 := decodeMAJSON[Entry](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"1000","title":"E1 partial","site_id":%q,"money_account_id":%q,"payment":{"money_account_id":%q,"method":"cash","amount":"400","paid_at":"2026-11-20T10:00:00Z"}}`,
		outCat.ID, h.siteA, accA.ID, accA.ID,
	)), http.StatusCreated)

	// E2: posted out 2000 Toman (20000 minor), no top-level account_id, counterparty=supplier;
	// paid 500 Toman (5000 minor) via standalone payment from accA + 300 Toman (3000 minor) voided payment from accA -> unpaid 15000, open.
	e2 := decodeMAJSON[Entry](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"2000","title":"E2 payment-linked","site_id":%q,"counterparty_party_id":%q}`,
		outCat.ID, h.siteA, supplier.ID,
	)), http.StatusCreated)
	_ = decodeMAJSON[FinancePayment](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"500","method":"cash","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"500"}]}`,
		accA.ID, supplier.ID, e2.ID,
	)), http.StatusCreated)
	pVoidOnE2 := decodeMAJSON[FinancePayment](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"300","method":"cash","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"300"}]}`,
		accA.ID, supplier.ID, e2.ID,
	)), http.StatusCreated)
	_ = decodeMAJSON[FinancePayment](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/payments/"+pVoidOnE2.ID+"/void", `{"reason":"duplicate"}`), http.StatusOK)

	// E3: posted out 500 Toman (5000 minor), money_account_id=accA, fully paid 500 Toman -> unpaid 0, not open.
	e3 := decodeMAJSON[Entry](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"500","title":"E3 paid","site_id":%q,"money_account_id":%q,"payment":{"money_account_id":%q,"method":"cash","paid_at":"2026-11-21T10:00:00Z"}}`,
		outCat.ID, h.siteA, accA.ID, accA.ID,
	)), http.StatusCreated)

	// E4: posted out 300 Toman (3000 minor), money_account_id=accA, unpaid -> unpaid 3000, open.
	e4 := decodeMAJSON[Entry](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"300","title":"E4 unpaid","site_id":%q,"money_account_id":%q}`,
		outCat.ID, h.siteA, accA.ID,
	)), http.StatusCreated)

	// Excluded from accA expense_summary:
	// E5: posted in entry 1500 Toman on accA.
	e5 := decodeMAJSON[Entry](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"in","category_id":%q,"amount":"1500","title":"E5 in","site_id":%q,"money_account_id":%q}`,
		inCat.ID, h.siteA, accA.ID,
	)), http.StatusCreated)
	// E6: posted transfer 1000 Toman from accA to accB.
	e6 := decodeMAJSON[Entry](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/transfers", fmt.Sprintf(
		`{"money_account_id":%q,"to_money_account_id":%q,"amount":"1000","title":"E6 transfer"}`,
		accA.ID, accB.ID,
	)), http.StatusCreated)
	// E7: voided out entry 900 Toman on accA.
	e7 := decodeMAJSON[Entry](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"900","title":"E7 voided","site_id":%q,"money_account_id":%q}`,
		outCat.ID, h.siteA, accA.ID,
	)), http.StatusCreated)
	_ = decodeMAJSON[Entry](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/entries/"+e7.ID+"/void", `{"reason":"cancelled","expected_version":1}`), http.StatusOK)
	// E8: draft out entry 800 Toman on accA.
	draftTitle := "E8 draft"
	draftEntered := "800"
	draftMinor := "8000"
	siteAStr := h.siteA.String()
	if err := h.store.InsertDraft(ctx, DraftInsert{
		ID:               uuid.NewString(),
		Title:            &draftTitle,
		CategoryID:       &outCat.ID,
		EnteredAmount:    &draftEntered,
		AmountMinorUnits: &draftMinor,
		AccountID:        &accA.ID,
		SiteID:           &siteAStr,
		UploaderSubject:  "ma-admin",
	}); err != nil {
		t.Fatalf("insert draft E8: %v", err)
	}
	// E9: posted out entry 700 Toman with no account_id, paid from accA then voided.
	e9 := decodeMAJSON[Entry](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"700","title":"E9 voided payment only","site_id":%q,"counterparty_party_id":%q}`,
		outCat.ID, h.siteA, supplier.ID,
	)), http.StatusCreated)
	pVoidE9 := decodeMAJSON[FinancePayment](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"700","method":"cash","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"700"}]}`,
		accA.ID, supplier.ID, e9.ID,
	)), http.StatusCreated)
	_ = decodeMAJSON[FinancePayment](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/payments/"+pVoidE9.ID+"/void", `{"reason":"reversed"}`), http.StatusOK)
	// E10: posted out entry 600 Toman on accB (site B).
	e10 := decodeMAJSON[Entry](t, h.req(t, "ma-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"600","title":"E10 accB","site_id":%q,"money_account_id":%q}`,
		outCat.ID, h.siteB, accB.ID,
	)), http.StatusCreated)

	// Hand-calculated totals for accA:
	// total_minor_units  = 10000 (E1) + 20000 (E2) + 5000 (E3) + 3000 (E4) = 38000
	// unpaid_minor_units =  6000 (E1) + 15000 (E2) +    0 (E3) + 3000 (E4) = 24000
	// open_count         = 3 (E1, E2, E4)
	detailA := decodeMAJSON[MoneyAccount](t, h.req(t, "ma-admin", http.MethodGet, "/api/v1/money-accounts/"+accA.ID, ""), http.StatusOK)
	if detailA.ExpenseSummary == nil {
		t.Fatalf("GET /api/v1/money-accounts/%s expense_summary is nil", accA.ID)
	}
	if detailA.ExpenseSummary.TotalMinorUnits != 38000 || detailA.ExpenseSummary.UnpaidMinorUnits != 24000 || detailA.ExpenseSummary.OpenCount != 3 {
		t.Fatalf("accA expense_summary = %+v, want {TotalMinorUnits:38000 UnpaidMinorUnits:24000 OpenCount:3}", *detailA.ExpenseSummary)
	}

	// Empty account returns zero summary, not nil/error.
	detailEmpty := decodeMAJSON[MoneyAccount](t, h.req(t, "ma-admin", http.MethodGet, "/api/v1/money-accounts/"+accEmpty.ID, ""), http.StatusOK)
	if detailEmpty.ExpenseSummary == nil || *detailEmpty.ExpenseSummary != (MoneyAccountExpenseSummary{}) {
		t.Fatalf("accEmpty expense_summary = %+v, want zero summary", detailEmpty.ExpenseSummary)
	}

	// List endpoint does not include expense_summary.
	list := decodeMAJSON[[]MoneyAccount](t, h.req(t, "ma-admin", http.MethodGet, "/api/v1/money-accounts", ""), http.StatusOK)
	for _, item := range list {
		if item.ExpenseSummary != nil {
			t.Fatalf("list item %s unexpectedly included expense_summary: %+v", item.ID, item.ExpenseSummary)
		}
	}

	// GET /api/v1/entries?money_account_id=<accA> returns posted entries on accA (direct + transfer + active payment),
	// and excludes voided entries, drafts, voided-only payments, and accB entries.
	entriesA := decodeMAJSON[pagination.Result[Entry]](t, h.req(t, "ma-admin", http.MethodGet, "/api/v1/entries?money_account_id="+accA.ID, ""), http.StatusOK)
	gotIDs := make(map[string]bool, len(entriesA.Items))
	for _, item := range entriesA.Items {
		gotIDs[item.ID] = true
	}
	for _, wantID := range []string{e1.ID, e2.ID, e3.ID, e4.ID, e5.ID, e6.ID} {
		if !gotIDs[wantID] {
			t.Fatalf("GET /entries?money_account_id=%s missing %s (got %v)", accA.ID, wantID, gotIDs)
		}
	}
	for _, unwantedID := range []string{e7.ID, e9.ID, e10.ID} {
		if gotIDs[unwantedID] {
			t.Fatalf("GET /entries?money_account_id=%s unexpectedly included %s", accA.ID, unwantedID)
		}
	}

	// Legacy account_id filter on /api/v1/entries and /api/v1/expenses still works.
	legacyEntriesA := decodeMAJSON[pagination.Result[Entry]](t, h.req(t, "ma-admin", http.MethodGet, "/api/v1/entries?account_id="+accA.ID, ""), http.StatusOK)
	if legacyEntriesA.Total != entriesA.Total {
		t.Fatalf("GET /entries?account_id=%s total = %d, want %d", accA.ID, legacyEntriesA.Total, entriesA.Total)
	}
	legacyExpensesA := decodeMAJSON[pagination.Result[Expense]](t, h.req(t, "ma-admin", http.MethodGet, "/api/v1/expenses?account_id="+accA.ID, ""), http.StatusOK)
	if legacyExpensesA.Total != 3 {
		t.Fatalf("GET /expenses?account_id=%s total = %d, want 3 (E1, E3, E4)", accA.ID, legacyExpensesA.Total)
	}

	// Transfer target account filter also returns the transfer.
	entriesB := decodeMAJSON[pagination.Result[Entry]](t, h.req(t, "ma-admin", http.MethodGet, "/api/v1/entries?money_account_id="+accB.ID, ""), http.StatusOK)
	if entriesB.Total != 2 {
		t.Fatalf("GET /entries?money_account_id=%s total = %d, want 2 (E6 transfer + E10)", accB.ID, entriesB.Total)
	}

	// Invalid UUID filter is refused with 400 invalid_filter.
	requireAPIError(t, h.req(t, "ma-admin", http.MethodGet, "/api/v1/entries?money_account_id=not-a-uuid", ""), http.StatusBadRequest, apierr.InvalidFilter)
	requireAPIError(t, h.req(t, "ma-admin", http.MethodGet, "/api/v1/entries?account_id=not-a-uuid", ""), http.StatusBadRequest, apierr.InvalidFilter)
}

func TestMoneyAccountNamesWithoutPartiesPermissionAndSiteScopeContract(t *testing.T) {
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
	siteB, err := siteStore.CreateSite(orgCtx, structure.CreateSiteInput{Name: "شعبه شرق", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("create site B: %v", err)
	}

	partyStore := parties.NewPostgresStore(db).WithSites(testStructureSiteReader{store: siteStore})
	mobile := "+989121234567"
	email := "holder@example.com"
	nationalCode := "0011223344"
	holderA, err := partyStore.CreateParty(orgCtx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "مریم کاظمی",
		Mobile:       &mobile,
		Email:        &email,
		NationalCode: &nationalCode,
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create party A: %v", err)
	}
	holderB, err := partyStore.CreateParty(orgCtx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "رضا حسینی",
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create party B: %v", err)
	}

	// Role with ONLY finance.accounts.read (no parties.read, no parties.sensitive.read, no structure.sites.read).
	accessStore := identity.NewPostgresAccessStore(db)
	if err := accessStore.CreateRoleDefinition(orgCtx, identity.RoleDefinition{
		Key:         "accounts_only_reader",
		Name:        "Accounts Only Reader",
		Permissions: []authorization.Permission{identity.PermFinanceAccountsRead},
	}, "setup"); err != nil {
		t.Fatalf("create accounts_only_reader role: %v", err)
	}

	for _, assign := range []struct {
		subject, role, scopeType, scopeID string
	}{
		{"name-admin", "admin", "", ""},
		{"name-accountant", "accountant", "", ""},
		{"name-accounts-only", "accounts_only_reader", "", ""},
		{"name-site-a-only", "accounts_only_reader", "site", siteA.ID.String()},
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
	auth := identity.Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  identity.Repository{Store: accessStore},
		Authorizer:  authorizer,
	}

	store := newTestExpenseStore(db).WithPartySync(partyStore)
	app := newTestApp()
	Handler{
		Store:     store,
		Storage:   &memoryObjectStore{objects: make(map[string][]byte)},
		Sites:     testStructureSiteReader{store: siteStore},
		Parties:   testPartyPort{store: partyStore},
		MaxUpload: 10 << 20,
		Auth:      auth,
	}.RegisterRoutes(app.Group("/api/v1"))

	tokens := make(map[string]string)
	for _, sub := range []string{"name-admin", "name-accountant", "name-accounts-only", "name-site-a-only"} {
		tok, signErr := orbittoken.SignAccessToken(key, "test-key", sub, time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		tokens[sub] = tok
	}
	reqAs := func(who, method, path, body string) *http.Response {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tokens[who])
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		res, reqErr := app.Test(req, fiber.TestConfig{Timeout: 0})
		if reqErr != nil {
			t.Fatal(reqErr)
		}
		return res
	}

	cat, err := store.InsertExpenseCategory(orgCtx, ExpenseCategoryInsert{
		Nature: ptrNature(NatureOperating),
		Slug:   "name-test-op",
		NameFA: "عملیاتی",
		NameEN: "Operating",
		Actor:  "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	accSiteA := decodeMAJSON[MoneyAccount](t, reqAs("name-admin", http.MethodPost, "/api/v1/money-accounts", fmt.Sprintf(
		`{"kind":"cash_box","label":"صندوق مرکزی","site_id":%q,"holder_party_id":%q,"card_number":"6037991122334455"}`,
		siteA.ID, holderA.ID,
	)), http.StatusCreated)
	if accSiteA.SiteName == nil || *accSiteA.SiteName != siteA.Name {
		t.Fatalf("created site_name = %v, want %q", accSiteA.SiteName, siteA.Name)
	}
	if accSiteA.HolderPartyName == nil || *accSiteA.HolderPartyName != "مریم کاظمی" {
		t.Fatalf("created holder_party_name = %v, want مریم کاظمی", accSiteA.HolderPartyName)
	}

	accSiteB := decodeMAJSON[MoneyAccount](t, reqAs("name-admin", http.MethodPost, "/api/v1/money-accounts", fmt.Sprintf(
		`{"kind":"cash_box","label":"صندوق شرق","site_id":%q,"holder_party_id":%q}`,
		siteB.ID, holderB.ID,
	)), http.StatusCreated)
	accOrg := decodeMAJSON[MoneyAccount](t, reqAs("name-admin", http.MethodPost, "/api/v1/money-accounts",
		`{"kind":"bank_account","label":"حساب سازمانی","bank_name":"سامان"}`), http.StatusCreated)

	// Site A entry paid via accSiteA (1000 Toman = 10000 minor, unpaid) + Site B entry paid via accSiteA (2500 Toman = 25000 minor).
	_ = decodeMAJSON[Entry](t, reqAs("name-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"1000","title":"Site A cost","site_id":%q,"money_account_id":%q}`,
		cat.ID, siteA.ID, accSiteA.ID,
	)), http.StatusCreated)
	_ = decodeMAJSON[Entry](t, reqAs("name-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"2500","title":"Site B cost paid via A","site_id":%q,"money_account_id":%q}`,
		cat.ID, siteB.ID, accSiteA.ID,
	)), http.StatusCreated)

	// 1. Callers with finance.accounts.read and WITHOUT parties.read (accountant & accounts_only_reader)
	// get holder_party_name and site_name on list and detail, and NO extra party fields.
	forbiddenPartyFields := []string{
		"mobile", "email", "national_code", "national_id", "economic_code",
		"legal_name", "first_name", "last_name", "payment_details", "roles",
		"user_subject", "holder_party", "party",
	}
	for _, who := range []string{"name-accountant", "name-accounts-only"} {
		rawDetail := decodeMAJSON[map[string]any](t, reqAs(who, http.MethodGet, "/api/v1/money-accounts/"+accSiteA.ID, ""), http.StatusOK)
		if rawDetail["site_name"] != siteA.Name {
			t.Fatalf("%s detail site_name = %v, want %q", who, rawDetail["site_name"], siteA.Name)
		}
		if rawDetail["holder_party_name"] != "مریم کاظمی" {
			t.Fatalf("%s detail holder_party_name = %v, want مریم کاظمی", who, rawDetail["holder_party_name"])
		}
		if rawDetail["card_number"] != "****4455" {
			t.Fatalf("%s detail card_number = %v, want ****4455", who, rawDetail["card_number"])
		}
		for _, field := range forbiddenPartyFields {
			if _, exists := rawDetail[field]; exists {
				t.Fatalf("%s detail unexpectedly exposed party field %q", who, field)
			}
		}

		listRaw := decodeMAJSON[[]map[string]any](t, reqAs(who, http.MethodGet, "/api/v1/money-accounts", ""), http.StatusOK)
		if len(listRaw) != 3 {
			t.Fatalf("%s list len = %d, want 3", who, len(listRaw))
		}
		for _, row := range listRaw {
			for _, field := range forbiddenPartyFields {
				if _, exists := row[field]; exists {
					t.Fatalf("%s list unexpectedly exposed party field %q", who, field)
				}
			}
			if row["id"] == accSiteA.ID {
				if row["site_name"] != siteA.Name || row["holder_party_name"] != "مریم کاظمی" {
					t.Fatalf("%s list row accSiteA names = (%v, %v)", who, row["site_name"], row["holder_party_name"])
				}
			}
		}
	}

	// 2. Site-scope contract test: site-A caller sees ONLY Site A accounts and names in list,
	// sees summary ONLY over Site A entries on accSiteA, and gets 403 on Site B & org-level accounts.
	siteAList := decodeMAJSON[[]MoneyAccount](t, reqAs("name-site-a-only", http.MethodGet, "/api/v1/money-accounts", ""), http.StatusOK)
	if len(siteAList) != 1 || siteAList[0].ID != accSiteA.ID {
		t.Fatalf("site-A list = %+v, want only accSiteA (%s)", siteAList, accSiteA.ID)
	}
	if siteAList[0].SiteName == nil || *siteAList[0].SiteName != siteA.Name ||
		siteAList[0].HolderPartyName == nil || *siteAList[0].HolderPartyName != "مریم کاظمی" {
		t.Fatalf("site-A list names = (%v, %v)", siteAList[0].SiteName, siteAList[0].HolderPartyName)
	}

	siteADetail := decodeMAJSON[MoneyAccount](t, reqAs("name-site-a-only", http.MethodGet, "/api/v1/money-accounts/"+accSiteA.ID, ""), http.StatusOK)
	if siteADetail.SiteName == nil || *siteADetail.SiteName != siteA.Name ||
		siteADetail.HolderPartyName == nil || *siteADetail.HolderPartyName != "مریم کاظمی" {
		t.Fatalf("site-A detail names = (%v, %v)", siteADetail.SiteName, siteADetail.HolderPartyName)
	}
	if siteADetail.ExpenseSummary == nil || siteADetail.ExpenseSummary.TotalMinorUnits != 10000 ||
		siteADetail.ExpenseSummary.UnpaidMinorUnits != 10000 || siteADetail.ExpenseSummary.OpenCount != 1 {
		t.Fatalf("site-A detail expense_summary = %+v, want Site A only {Total:10000 Unpaid:10000 OpenCount:1}", siteADetail.ExpenseSummary)
	}

	// Org-scoped admin sees both Site A and Site B entries on accSiteA (35000 minor, 2 open).
	adminDetail := decodeMAJSON[MoneyAccount](t, reqAs("name-admin", http.MethodGet, "/api/v1/money-accounts/"+accSiteA.ID, ""), http.StatusOK)
	if adminDetail.ExpenseSummary == nil || adminDetail.ExpenseSummary.TotalMinorUnits != 35000 || adminDetail.ExpenseSummary.OpenCount != 2 {
		t.Fatalf("admin detail expense_summary = %+v, want {Total:35000 Unpaid:35000 OpenCount:2}", adminDetail.ExpenseSummary)
	}

	// Site-A caller cannot access Site B or org-level account detail.
	for _, deniedID := range []string{accSiteB.ID, accOrg.ID} {
		r := reqAs("name-site-a-only", http.MethodGet, "/api/v1/money-accounts/"+deniedID, "")
		_ = r.Body.Close()
		if r.StatusCode != http.StatusForbidden {
			t.Fatalf("site-A GET /money-accounts/%s = %d, want 403", deniedID, r.StatusCode)
		}
	}
}
