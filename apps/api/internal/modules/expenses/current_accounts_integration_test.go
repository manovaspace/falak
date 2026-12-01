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
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type currentAccountHarness struct {
	app            *fiber.App
	store          *PostgresStore
	partyStore     parties.Store
	siteA          uuid.UUID
	siteB          uuid.UUID
	partyP         uuid.UUID // staff member
	partyO         uuid.UUID // owner
	partyS         uuid.UUID // supplier
	partyZ         uuid.UUID // settled party (zero balance)
	partyOtherOrg  uuid.UUID // another org party
	pCardID        uuid.UUID
	cashBoxSiteAID uuid.UUID
	cashBoxSiteBID uuid.UUID
	orgBankID      uuid.UUID
	billCatID      uuid.UUID
	advanceCatID   uuid.UUID
	ownerDrawCatID uuid.UUID
	ownerContCatID uuid.UUID
	ownerOptCatID  uuid.UUID
	tokenAdmin     string
	tokenSiteAMgr  string
	tokenCashierA  string
	sensitiveVals  []string
}

func setupCurrentAccountHarness(t *testing.T) *currentAccountHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("sync system roles: %v", err)
	}

	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteStore := structure.NewPostgresStore(db)
	siteA, err := siteStore.DefaultSite(ctx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	siteB, err := siteStore.CreateSite(ctx, structure.CreateSiteInput{Name: "شعبه دوم", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("create site B: %v", err)
	}

	partyStore := parties.NewPostgresStore(db).WithSites(testStructureSiteReader{store: siteStore})
	natCodeP := "0012345678"
	partyP, err := partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "کارمند پارسا",
		NationalCode: &natCodeP,
		Roles:        []parties.RoleInput{{Role: parties.RoleStaff}},
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	pCardDetailVal := "6037991122334455"
	pIBANDetailVal := "IR060560000000000123456789"
	if _, err := partyStore.AddPaymentDetail(ctx, partyP.ID, parties.PaymentDetailInput{
		Kind: parties.PaymentKindCard, Value: pCardDetailVal, IsDefault: true, ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := partyStore.AddPaymentDetail(ctx, partyP.ID, parties.PaymentDetailInput{
		Kind: parties.PaymentKindIBAN, Value: pIBANDetailVal, ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	natCodeO := "0098765432"
	partyO, err := partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "شریک امید",
		NationalCode: &natCodeO,
		Roles:        []parties.RoleInput{{Role: parties.RoleOwner}},
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	partyS, err := partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind:         parties.KindOrganization,
		DisplayName:  "تامین‌کننده بهار",
		Roles:        []parties.RoleInput{{Role: parties.RoleSupplier}},
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	partyZ, err := partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "کارمند تسویه‌شده",
		Roles:        []parties.RoleInput{{Role: parties.RoleStaff}},
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	otherOrgCtx := tenancy.WithOrg(context.Background(), uuid.MustParse("b7d4e72c-3f9a-4a94-9c0e-5ab9f63b1d24"))
	otherParty, err := partyStore.CreateParty(otherOrgCtx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "شخص سازمان دیگر",
		Roles:        []parties.RoleInput{{Role: parties.RoleStaff}},
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, assign := range []struct {
		subject, role, scopeType, scopeID string
	}{
		{"ca-admin", "admin", "", ""},
		{"ca-site-a-mgr", "site_manager", "site", siteA.ID.String()},
		{"ca-cashier-a", "cashier", "site", siteA.ID.String()},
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
		Repository:  identity.Repository{Store: identity.NewPostgresAccessStore(db)},
		Authorizer:  authorizer,
	}

	store := newTestExpenseStore(db).WithPartySync(partyStore).WithPartyReader(testPartyPort{store: partyStore})
	app := newTestApp()
	Handler{
		Store:     store,
		Storage:   &memoryObjectStore{objects: make(map[string][]byte)},
		Sites:     testStructureSiteReader{store: siteStore},
		Parties:   testPartyPort{store: partyStore},
		MaxUpload: 10 << 20,
		Auth:      authenticator,
	}.RegisterRoutes(app.Group("/api/v1"))

	billCat, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "ca-ingredients", NameFA: "مواد تست جاری", NameEN: "CA Ingredients",
		Nature: ptrCategoryNature(NatureCostOfSales), SortOrder: 1001, Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	advCat, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "ca-staff-advance", NameFA: "مساعده تست جاری", NameEN: "CA Staff Advance",
		Nature: ptrCategoryNature(NatureFinancing),
		FieldToggles: &CoreFieldToggles{
			Counterparty: FieldOptional, Person: FieldOptional, Site: FieldOptional,
			ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldOptional,
		},
		SortOrder: 1002, Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	ownerDrawCat, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "ca-owner-withdrawal", NameFA: "برداشت شریک تست جاری", NameEN: "CA Owner Withdrawal",
		Nature: ptrCategoryNature(NatureOwner),
		FieldToggles: &CoreFieldToggles{
			Counterparty: FieldOptional, Person: FieldRequired, Site: FieldOptional,
			ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldOptional,
		},
		SortOrder: 1003, Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	ownerContCat, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "ca-owner-contribution", NameFA: "آورده شریک تست جاری", NameEN: "CA Owner Contribution",
		Nature: ptrCategoryNature(NatureOwner),
		FieldToggles: &CoreFieldToggles{
			Counterparty: FieldOptional, Person: FieldRequired, Site: FieldOptional,
			ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldOptional,
		},
		SortOrder: 1004, Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	ownerOptCat, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "ca-owner-optional", NameFA: "عملیات شریک تست جاری", NameEN: "CA Owner Optional",
		Nature:    ptrCategoryNature(NatureOwner),
		SortOrder: 1005, Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	pCardSensitive := "6219861012345678"
	pCardIBANSensitive := "IR880170000000109988776655"
	pCard, err := store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind:          KindPersonal,
		Label:         "کارت شخصی پارسا",
		SiteID:        &siteA.ID,
		HolderPartyID: &partyP.ID,
		Currency:      "IRR",
		CardNumber:    &pCardSensitive,
		IBAN:          &pCardIBANSensitive,
		ActorSubject:  "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	cashA, err := store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind: KindCashBox, Label: "صندوق شعبه اول", SiteID: &siteA.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	cashB, err := store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind: KindCashBox, Label: "صندوق شعبه دوم", SiteID: &siteB.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	orgBank, err := store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب بانکی مرکزی", Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	mint := func(sub string) string {
		tok, signErr := orbittoken.SignAccessToken(key, "test-key", sub, time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		return tok
	}

	return &currentAccountHarness{
		app:            app,
		store:          store,
		partyStore:     partyStore,
		siteA:          siteA.ID,
		siteB:          siteB.ID,
		partyP:         partyP.ID,
		partyO:         partyO.ID,
		partyS:         partyS.ID,
		partyZ:         partyZ.ID,
		partyOtherOrg:  otherParty.ID,
		pCardID:        uuid.MustParse(pCard.ID),
		cashBoxSiteAID: uuid.MustParse(cashA.ID),
		cashBoxSiteBID: uuid.MustParse(cashB.ID),
		orgBankID:      uuid.MustParse(orgBank.ID),
		billCatID:      uuid.MustParse(billCat.ID),
		advanceCatID:   uuid.MustParse(advCat.ID),
		ownerDrawCatID: uuid.MustParse(ownerDrawCat.ID),
		ownerContCatID: uuid.MustParse(ownerContCat.ID),
		ownerOptCatID:  uuid.MustParse(ownerOptCat.ID),
		tokenAdmin:     mint("ca-admin"),
		tokenSiteAMgr:  mint("ca-site-a-mgr"),
		tokenCashierA:  mint("ca-cashier-a"),
		sensitiveVals:  []string{natCodeP, natCodeO, pCardDetailVal, pIBANDetailVal, pCardSensitive, pCardIBANSensitive},
	}
}

func (h *currentAccountHarness) req(t *testing.T, tok, method, path, body string) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = jsonReaderString(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := h.app.Test(req)
	if err != nil {
		t.Fatalf("http %s %s: %v", method, path, err)
	}
	return resp
}

func assertNoSensitiveValues(t *testing.T, raw []byte, sensitive []string) {
	t.Helper()
	body := string(raw)
	for _, s := range sensitive {
		if strings.Contains(body, s) {
			t.Fatalf("response leaked sensitive value %q: %s", s, body)
		}
	}
}

func TestCurrentAccountsEndToEndAndConsistency(t *testing.T) {
	h := setupCurrentAccountHarness(t)

	// Step 1: P's personal card pays a 500,000 Toman (5,000,000 minor) supplier bill.
	billBody := fmt.Sprintf(`{
		"type":"out","category_id":%q,"amount":"500000","title":"خرید مرغ",
		"occurred_at":"2026-11-01T10:00:00Z","counterparty_party_id":%q,"site_id":%q,
		"payment":{"money_account_id":%q,"method":"card_to_card","paid_at":"2026-11-01T10:05:00Z"}
	}`, h.billCatID, h.partyS, h.siteA, h.pCardID)
	decodeJSONBody[Entry](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", billBody), http.StatusCreated)

	p1 := decodeJSONBody[CurrentAccountDetailResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyP.String(), ""), http.StatusOK)
	if p1.BalanceMinorUnits != "5000000" || p1.Direction != CurrentAccountDirectionBusinessOwes || p1.Nature != NatureFinancing {
		t.Fatalf("step 1 P = %+v, want balance=5000000 direction=business_owes nature=financing", p1)
	}
	if len(p1.Movements) != 1 || p1.Movements[0].Kind != MovementPaidFromPersonalAccount || p1.Movements[0].AmountMinorUnits != "5000000" {
		t.Fatalf("step 1 movements = %+v", p1.Movements)
	}

	// Consistency test: Term A equals -balance_minor_units of P's personal account.
	maAfter1 := decodeJSONBody[MoneyAccount](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/money-accounts/"+h.pCardID.String(), ""), http.StatusOK)
	if p1.BalanceMinorUnits != fmt.Sprintf("%d", -maAfter1.BalanceMinorUnits) {
		t.Fatalf("consistency step 1: current account %s != -money_account %d", p1.BalanceMinorUnits, maAfter1.BalanceMinorUnits)
	}

	// Step 2: Cash box (site A) transfers 200,000 Toman (2,000,000 minor) to P's card.
	transferBody := fmt.Sprintf(`{
		"money_account_id":%q,"to_money_account_id":%q,"amount":"200000",
		"title":"تسویه بخشی کارت پارسا","occurred_at":"2026-11-02T10:00:00Z"
	}`, h.cashBoxSiteAID, h.pCardID)
	decodeJSONBody[Entry](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/transfers", transferBody), http.StatusCreated)

	p2 := decodeJSONBody[CurrentAccountDetailResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyP.String(), ""), http.StatusOK)
	if p2.BalanceMinorUnits != "3000000" || p2.Direction != CurrentAccountDirectionBusinessOwes {
		t.Fatalf("step 2 P = %+v, want balance=3000000 direction=business_owes", p2)
	}
	maAfter2 := decodeJSONBody[MoneyAccount](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/money-accounts/"+h.pCardID.String(), ""), http.StatusOK)
	if p2.BalanceMinorUnits != fmt.Sprintf("%d", -maAfter2.BalanceMinorUnits) {
		t.Fatalf("consistency step 2: current account %s != -money_account %d", p2.BalanceMinorUnits, maAfter2.BalanceMinorUnits)
	}

	// Step 3: staff-advance (financing, out) of 400,000 Toman (4,000,000 minor) to P paid from cash box (site A).
	advBody := fmt.Sprintf(`{
		"type":"out","category_id":%q,"amount":"400000","title":"مساعده پارسا",
		"occurred_at":"2026-11-03T10:00:00Z","person_party_id":%q,"site_id":%q,
		"payment":{"money_account_id":%q,"method":"cash","paid_at":"2026-11-03T10:05:00Z"}
	}`, h.advanceCatID, h.partyP, h.siteA, h.cashBoxSiteAID)
	advEntry := decodeJSONBody[Entry](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", advBody), http.StatusCreated)
	if len(advEntry.Payments) != 1 {
		t.Fatalf("expected 1 payment on staff advance, got %d", len(advEntry.Payments))
	}
	advPaymentID := advEntry.Payments[0].ID

	p3 := decodeJSONBody[CurrentAccountDetailResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyP.String(), ""), http.StatusOK)
	if p3.BalanceMinorUnits != "-1000000" || p3.Direction != CurrentAccountDirectionPartyOwes {
		t.Fatalf("step 3 P = %+v, want balance=-1000000 direction=party_owes", p3)
	}

	// Step 4: Void the advance payment; also create a draft advance. Balance returns to +3,000,000.
	decodeJSONBody[FinancePayment](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments/"+advPaymentID+"/void", `{"reason":"لغو مساعده تست"}`), http.StatusOK)
	draftBody := fmt.Sprintf(`{"title":"پیش‌نویس مساعده","category_id":%q,"amount":"150000","site_id":%q}`, h.advanceCatID, h.siteA)
	decodeJSONBody[ExpenseDraft](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/expenses/drafts", draftBody), http.StatusCreated)

	p4 := decodeJSONBody[CurrentAccountDetailResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyP.String(), ""), http.StatusOK)
	if p4.BalanceMinorUnits != "3000000" || p4.Direction != CurrentAccountDirectionBusinessOwes {
		t.Fatalf("step 4 P = %+v, want balance=3000000 direction=business_owes", p4)
	}

	// Step 5: owner-withdrawal with P is refused (400 entry_owner_party_required); with O is accepted.
	badOwnerBody := fmt.Sprintf(`{
		"type":"out","category_id":%q,"amount":"250000","title":"برداشت نامعتبر",
		"occurred_at":"2026-11-04T10:00:00Z","person_party_id":%q,"site_id":%q
	}`, h.ownerDrawCatID, h.partyP, h.siteA)
	expectErrorStatus(t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", badOwnerBody), http.StatusBadRequest, apierr.EntryOwnerPartyRequired)

	goodOwnerDraw := fmt.Sprintf(`{
		"type":"out","category_id":%q,"amount":"250000","title":"برداشت شریک",
		"occurred_at":"2026-11-04T11:00:00Z","person_party_id":%q,"site_id":%q,
		"payment":{"money_account_id":%q,"method":"cash","paid_at":"2026-11-04T11:05:00Z"}
	}`, h.ownerDrawCatID, h.partyO, h.siteA, h.cashBoxSiteAID)
	decodeJSONBody[Entry](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", goodOwnerDraw), http.StatusCreated)

	o5 := decodeJSONBody[CurrentAccountDetailResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyO.String(), ""), http.StatusOK)
	if o5.BalanceMinorUnits != "-2500000" || o5.Direction != CurrentAccountDirectionPartyOwes || o5.Nature != NatureOwner {
		t.Fatalf("step 5 O = %+v, want balance=-2500000 direction=party_owes nature=owner", o5)
	}

	// Step 6: owner-contribution in of 1,000,000 Toman (10,000,000 minor) from O raises O's balance to +7,500,000.
	ownerCont := fmt.Sprintf(`{
		"type":"in","category_id":%q,"amount":"1000000","title":"آورده شریک",
		"occurred_at":"2026-11-05T10:00:00Z","person_party_id":%q,"site_id":%q,
		"payment":{"money_account_id":%q,"method":"bank_transfer","paid_at":"2026-11-05T10:05:00Z"}
	}`, h.ownerContCatID, h.partyO, h.siteA, h.cashBoxSiteAID)
	decodeJSONBody[Entry](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", ownerCont), http.StatusCreated)

	o6 := decodeJSONBody[CurrentAccountDetailResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyO.String(), ""), http.StatusOK)
	if o6.BalanceMinorUnits != "7500000" || o6.Direction != CurrentAccountDirectionBusinessOwes || o6.Nature != NatureOwner {
		t.Fatalf("step 6 O = %+v, want balance=7500000 direction=business_owes nature=owner", o6)
	}

	// Step 7: List route shows O (7500000) then P (3000000) sorted by abs(balance) desc, hides Z (zero balance).
	listResp := h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts", "")
	listRaw, _ := io.ReadAll(listResp.Body)
	_ = listResp.Body.Close()
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("step 7 list status = %d, want 200; body = %s", listResp.StatusCode, listRaw)
	}
	assertNoSensitiveValues(t, listRaw, h.sensitiveVals)
	var list CurrentAccountListResponse
	if err := json.Unmarshal(listRaw, &list); err != nil {
		t.Fatal(err)
	}
	if list.Scope != "org" || list.Total != 2 || len(list.Items) != 2 {
		t.Fatalf("step 7 list = %+v, want total=2 scope=org", list)
	}
	if list.Items[0].PartyID != h.partyO.String() || list.Items[0].BalanceMinorUnits != "7500000" {
		t.Fatalf("step 7 item[0] = %+v, want O 7500000", list.Items[0])
	}
	if list.Items[1].PartyID != h.partyP.String() || list.Items[1].BalanceMinorUnits != "3000000" {
		t.Fatalf("step 7 item[1] = %+v, want P 3000000", list.Items[1])
	}

	// Step 8: Site scope (add a Site B movement for P: cash box B transfers 100,000 to P's card, and an org-bank transfer of 50,000).
	siteBTransfer := fmt.Sprintf(`{
		"money_account_id":%q,"to_money_account_id":%q,"amount":"100000",
		"title":"تسویه شعبه دو","occurred_at":"2026-11-06T10:00:00Z"
	}`, h.cashBoxSiteBID, h.pCardID)
	decodeJSONBody[Entry](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/transfers", siteBTransfer), http.StatusCreated)
	orgTransfer := fmt.Sprintf(`{
		"money_account_id":%q,"to_money_account_id":%q,"amount":"50000",
		"title":"تسویه مرکزی","occurred_at":"2026-11-07T10:00:00Z"
	}`, h.orgBankID, h.pCardID)
	decodeJSONBody[Entry](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/transfers", orgTransfer), http.StatusCreated)

	// Site-A reader sees only Site-A movements (3,000,000) and scope="sites".
	siteAResp := h.req(t, h.tokenSiteAMgr, http.MethodGet, "/api/v1/current-accounts/"+h.partyP.String(), "")
	siteARaw, _ := io.ReadAll(siteAResp.Body)
	_ = siteAResp.Body.Close()
	if siteAResp.StatusCode != http.StatusOK {
		t.Fatalf("step 8 siteA status = %d; body = %s", siteAResp.StatusCode, siteARaw)
	}
	assertNoSensitiveValues(t, siteARaw, h.sensitiveVals)
	var siteADetail CurrentAccountDetailResponse
	if err := json.Unmarshal(siteARaw, &siteADetail); err != nil {
		t.Fatal(err)
	}
	if siteADetail.Scope != "sites" || siteADetail.BalanceMinorUnits != "3000000" || siteADetail.Total != 2 {
		t.Fatalf("step 8 siteA detail = %+v, want scope=sites balance=3000000 total=2", siteADetail)
	}

	// Org reader sees all movements: 3,000,000 - 1,000,000 - 500,000 = 1,500,000 and scope="org".
	orgDetail := decodeJSONBody[CurrentAccountDetailResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyP.String(), ""), http.StatusOK)
	if orgDetail.Scope != "org" || orgDetail.BalanceMinorUnits != "1500000" || orgDetail.Total != 4 {
		t.Fatalf("step 8 org detail = %+v, want scope=org balance=1500000 total=4", orgDetail)
	}
	// Consistency test holds for Term A vs money account balance even after transfers across sites.
	maFinal := decodeJSONBody[MoneyAccount](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/money-accounts/"+h.pCardID.String(), ""), http.StatusOK)
	if orgDetail.BalanceMinorUnits != fmt.Sprintf("%d", -maFinal.BalanceMinorUnits) {
		t.Fatalf("consistency final: current account %s != -money_account %d", orgDetail.BalanceMinorUnits, maFinal.BalanceMinorUnits)
	}

	// Cashier (.own-only) gets 403 on both routes.
	expectErrorStatus(t, h.req(t, h.tokenCashierA, http.MethodGet, "/api/v1/current-accounts", ""), http.StatusForbidden, apierr.Forbidden)
	expectErrorStatus(t, h.req(t, h.tokenCashierA, http.MethodGet, "/api/v1/current-accounts/"+h.partyP.String(), ""), http.StatusForbidden, apierr.Forbidden)

	// Step 9: Unknown party & cross-org party both return 404 party_not_found.
	expectErrorStatus(t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+uuid.NewString(), ""), http.StatusNotFound, apierr.PartyNotFound)
	expectErrorStatus(t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyOtherOrg.String(), ""), http.StatusNotFound, apierr.PartyNotFound)

	// Bonus: no double counting when staff-advance for P is paid from P's own personal card.
	selfPaidAdv := fmt.Sprintf(`{
		"type":"out","category_id":%q,"amount":"100000","title":"مساعده با کارت شخصی",
		"occurred_at":"2026-11-08T10:00:00Z","person_party_id":%q,"site_id":%q,
		"payment":{"money_account_id":%q,"method":"card_to_card","paid_at":"2026-11-08T10:05:00Z"}
	}`, h.advanceCatID, h.partyP, h.siteA, h.pCardID)
	decodeJSONBody[Entry](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", selfPaidAdv), http.StatusCreated)
	afterSelfPaid := decodeJSONBody[CurrentAccountDetailResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyP.String(), ""), http.StatusOK)
	// Term A adds +1,000,000; Term B skips it -> 1,500,000 + 1,000,000 = 2,500,000.
	if afterSelfPaid.BalanceMinorUnits != "2500000" || afterSelfPaid.Total != 5 {
		t.Fatalf("no double counting: got balance=%s total=%d, want 2500000 and 5", afterSelfPaid.BalanceMinorUnits, afterSelfPaid.Total)
	}

	// Bonus: petty_cash held by P does not affect P's current account.
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	pettyCash, err := h.store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind: KindPettyCash, Label: "تنخواه پارسا", SiteID: &h.siteA, HolderPartyID: &h.partyP, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	pettyBill := fmt.Sprintf(`{
		"type":"out","category_id":%q,"amount":"70000","title":"خرید از تنخواه",
		"occurred_at":"2026-11-09T10:00:00Z","counterparty_party_id":%q,"site_id":%q,
		"payment":{"money_account_id":%q,"method":"cash","paid_at":"2026-11-09T10:05:00Z"}
	}`, h.billCatID, h.partyS, h.siteA, pettyCash.ID)
	decodeJSONBody[Entry](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", pettyBill), http.StatusCreated)
	afterPetty := decodeJSONBody[CurrentAccountDetailResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyP.String(), ""), http.StatusOK)
	if afterPetty.BalanceMinorUnits != "2500000" || afterPetty.Total != 5 {
		t.Fatalf("petty_cash leaked into current account: got %+v", afterPetty)
	}

	// Bonus: settled party Z returns 200 with balance "0" and direction "settled".
	zDetail := decodeJSONBody[CurrentAccountDetailResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyZ.String(), ""), http.StatusOK)
	if zDetail.BalanceMinorUnits != "0" || zDetail.Direction != CurrentAccountDirectionSettled || zDetail.Total != 0 {
		t.Fatalf("settled party Z = %+v", zDetail)
	}

	// Bonus: from/to/limit/offset windowing on P's statement keeps whole-history balance.
	windowed := decodeJSONBody[CurrentAccountDetailResponse](t, h.req(t, h.tokenAdmin, http.MethodGet,
		"/api/v1/current-accounts/"+h.partyP.String()+"?from=2026-11-02T00:00:00Z&to=2026-11-08T00:00:00Z&limit=2&offset=1", ""), http.StatusOK)
	if windowed.BalanceMinorUnits != "2500000" || windowed.OpeningBalanceMinorUnits != "5000000" || windowed.Total != 3 || len(windowed.Movements) != 2 {
		t.Fatalf("windowed P = %+v, want balance=2500000 opening=5000000 total=3 len=2", windowed)
	}
	if windowed.Movements[0].RunningBalanceMinorUnits != "2000000" || windowed.Movements[1].RunningBalanceMinorUnits != "1500000" {
		t.Fatalf("windowed running balances = %+v", windowed.Movements)
	}

	// Bonus: direction filter & pagination on GET /api/v1/current-accounts.
	filtered := decodeJSONBody[CurrentAccountListResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts?direction=business_owes&page=1&page_size=1", ""), http.StatusOK)
	if filtered.Total != 2 || len(filtered.Items) != 1 || filtered.Items[0].PartyID != h.partyO.String() {
		t.Fatalf("filtered list = %+v", filtered)
	}
	emptyDir := decodeJSONBody[CurrentAccountListResponse](t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts?direction=party_owes", ""), http.StatusOK)
	if emptyDir.Total != 0 || len(emptyDir.Items) != 0 {
		t.Fatalf("party_owes list = %+v, want empty", emptyDir)
	}
	expectErrorStatus(t, h.req(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts?direction=invalid", ""), http.StatusBadRequest, apierr.InvalidFilter)
}

func TestOwnerEntryPartyRequiredRule(t *testing.T) {
	h := setupCurrentAccountHarness(t)

	// 1. POST /api/v1/entries with owner category and staff party -> 400 entry_owner_party_required.
	entryBad := fmt.Sprintf(`{
		"type":"out","category_id":%q,"amount":"100000","title":"برداشت",
		"occurred_at":"2026-11-01T10:00:00Z","person_party_id":%q,"site_id":%q
	}`, h.ownerDrawCatID, h.partyP, h.siteA)
	expectErrorStatus(t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", entryBad), http.StatusBadRequest, apierr.EntryOwnerPartyRequired)

	// 2. POST /api/v1/entries with financing category and owner party -> allowed.
	finWithOwner := fmt.Sprintf(`{
		"type":"in","category_id":%q,"amount":"100000","title":"وام از شریک",
		"occurred_at":"2026-11-01T10:00:00Z","person_party_id":%q,"site_id":%q
	}`, h.advanceCatID, h.partyO, h.siteA)
	createdFin := decodeJSONBody[Entry](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", finWithOwner), http.StatusCreated)

	// 3. PUT /api/v1/entries/:id changing category to owner while person is P (staff) or changing person on owner entry.
	updateToOwnerBad := fmt.Sprintf(`{"category_id":%q,"person_party_id":%q,"expected_version":%d}`, h.ownerContCatID, h.partyP, createdFin.Version)
	expectErrorStatus(t, h.req(t, h.tokenAdmin, http.MethodPut, "/api/v1/entries/"+createdFin.ID, updateToOwnerBad), http.StatusBadRequest, apierr.EntryOwnerPartyRequired)

	// Update to owner with O succeeds, then changing person to P fails.
	updateToOwnerOK := fmt.Sprintf(`{"category_id":%q,"expected_version":%d}`, h.ownerContCatID, createdFin.Version)
	updatedOwner := decodeJSONBody[Entry](t, h.req(t, h.tokenAdmin, http.MethodPut, "/api/v1/entries/"+createdFin.ID, updateToOwnerOK), http.StatusOK)

	changePartyToNonOwner := fmt.Sprintf(`{"person_party_id":%q,"expected_version":%d}`, h.partyP, updatedOwner.Version)
	expectErrorStatus(t, h.req(t, h.tokenAdmin, http.MethodPut, "/api/v1/entries/"+createdFin.ID, changePartyToNonOwner), http.StatusBadRequest, apierr.EntryOwnerPartyRequired)

	// 4. POST /api/v1/expenses (legacy) with owner optional category and no party -> 400 entry_owner_party_required.
	reqLegacy := httptest.NewRequest(http.MethodPost, "/api/v1/expenses", strings.NewReader(
		fmt.Sprintf("category_id=%s&amount=100000&title=legacy&site_id=%s", h.ownerOptCatID, h.siteA),
	))
	reqLegacy.Header.Set("Authorization", "Bearer "+h.tokenAdmin)
	reqLegacy.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	respLegacy, err := h.app.Test(reqLegacy)
	if err != nil {
		t.Fatal(err)
	}
	expectErrorStatus(t, respLegacy, http.StatusBadRequest, apierr.EntryOwnerPartyRequired)

	// 5. POST /api/v1/expenses/drafts/:id/post with owner optional category and non-owner provider -> 400 entry_owner_party_required.
	draftBody := fmt.Sprintf(`{"title":"پیش‌نویس شریک","category_id":%q,"amount":"100000","site_id":%q}`, h.ownerOptCatID, h.siteA)
	draft := decodeJSONBody[ExpenseDraft](t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/expenses/drafts", draftBody), http.StatusCreated)
	expectErrorStatus(t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/post", `{}`), http.StatusBadRequest, apierr.EntryOwnerPartyRequired)

	// 6. POST /api/v1/entries with owner-withdrawal and a party whose owner role ended yesterday -> 400 entry_owner_party_required.
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	var yesterday string
	if err := h.store.db.QueryRowContext(orgCtx, `SELECT ((now() AT TIME ZONE 'Asia/Tehran')::date - 1)::text`).Scan(&yesterday); err != nil {
		t.Fatal(err)
	}
	formerOwner, err := h.partyStore.CreateParty(orgCtx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "شریک سابق",
		Roles:        []parties.RoleInput{{Role: parties.RoleOwner, Until: &yesterday}},
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	entryFormerOwner := fmt.Sprintf(`{
		"type":"out","category_id":%q,"amount":"100000","title":"برداشت شریک سابق",
		"occurred_at":"2026-11-01T10:00:00Z","person_party_id":%q,"site_id":%q
	}`, h.ownerDrawCatID, formerOwner.ID, h.siteA)
	expectErrorStatus(t, h.req(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", entryFormerOwner), http.StatusBadRequest, apierr.EntryOwnerPartyRequired)
}
