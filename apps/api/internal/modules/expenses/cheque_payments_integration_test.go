package expenses

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"errors"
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
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type chequePaymentsHarness struct {
	db             *sql.DB
	app            *fiber.App
	store          *PostgresStore
	partyStore     *parties.PostgresStore
	accessStore    *identity.PostgresAccessStore
	signingKey     *rsa.PrivateKey
	siteA          uuid.UUID
	siteB          uuid.UUID
	orgB           uuid.UUID
	outCatID       uuid.UUID
	inCatID        uuid.UUID
	supplierID     uuid.UUID
	customerID     uuid.UUID
	orgBPartyID    uuid.UUID
	siteABankID    uuid.UUID
	siteACashID    uuid.UUID
	siteBBankID    uuid.UUID
	orgBBankID     uuid.UUID
	tokens         map[string]string
	orgBAdminToken string
}

func setupChequePaymentsHarness(t *testing.T) *chequePaymentsHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("sync org A roles: %v", err)
	}

	orgB := uuid.MustParse("00000000-0000-4000-8000-000000000097")
	if _, err := db.Exec(`INSERT INTO provisioning.orgs (org_id, source, name, slug) VALUES ($1, 'test', 'Org B', 'org-b-chqpay') ON CONFLICT (org_id) DO NOTHING`, orgB); err != nil {
		t.Fatalf("seed org B: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, orgB); err != nil {
		t.Fatalf("sync org B roles: %v", err)
	}

	orgACtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	orgBCtx := tenancy.WithOrg(context.Background(), orgB)

	siteStore := structure.NewPostgresStore(db)
	siteA, err := siteStore.DefaultSite(orgACtx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	siteB, err := siteStore.CreateSite(orgACtx, structure.CreateSiteInput{Name: "شعبه شرق", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("create site B: %v", err)
	}
	if _, err := siteStore.CreateSite(orgBCtx, structure.CreateSiteInput{Name: "مرکز ب", Type: structure.SiteBranch}); err != nil {
		t.Fatalf("create org B site: %v", err)
	}

	partyStore := parties.NewPostgresStore(db).WithSites(testStructureSiteReader{store: siteStore})
	supplier, err := partyStore.CreateParty(orgACtx, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده بهار", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	customer, err := partyStore.CreateParty(orgACtx, parties.CreatePartyInput{
		Kind: parties.KindPerson, DisplayName: "مشتری پارس", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	orgBParty, err := partyStore.CreateParty(orgBCtx, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده ب", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	store := newTestExpenseStore(db).WithPartySync(partyStore).WithPartyReader(testPartyPort{store: partyStore})
	siteABank, err := store.InsertMoneyAccount(orgACtx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب بانک الف", SiteID: &siteA.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	siteACash, err := store.InsertMoneyAccount(orgACtx, MoneyAccountInput{
		Kind: KindCashBox, Label: "صندوق الف", SiteID: &siteA.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	siteBBank, err := store.InsertMoneyAccount(orgACtx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب بانک ب", SiteID: &siteB.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	orgBBank, err := store.InsertMoneyAccount(orgBCtx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب بانک سازمان ب", Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	outNature := NatureOperating
	outCat, err := store.InsertExpenseCategory(orgACtx, ExpenseCategoryInsert{
		ID: uuid.NewString(), Nature: &outNature, Slug: "chqpay-out", NameFA: "خرید", NameEN: "Purchases", Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	inNature := NatureOperating
	inCat, err := store.InsertExpenseCategory(orgACtx, ExpenseCategoryInsert{
		ID: uuid.NewString(), Nature: &inNature, Slug: "chqpay-in", NameFA: "فروش", NameEN: "Sales", Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	accessStore := identity.NewPostgresAccessStore(db)
	for _, assign := range []struct {
		org            uuid.UUID
		subject, role  string
		scopeType, sid string
	}{
		{testutil.OrgID, "cp-admin", "admin", "", ""},
		{testutil.OrgID, "cp-site-a-mgr", "site_manager", "site", siteA.ID.String()},
		{orgB, "cp-orgb-admin", "admin", "", ""},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`,
			assign.org, assign.subject, assign.role, assign.scopeType, assign.sid); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO identity.access_subjects(org_id,subject_id,display_name) VALUES($1,$2,$3) ON CONFLICT (org_id, subject_id) DO UPDATE SET display_name=EXCLUDED.display_name`,
			assign.org, assign.subject, assign.subject); err != nil {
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

	app := newTestApp()
	Handler{
		Store:     store,
		Sites:     testStructureSiteReader{store: siteStore},
		Parties:   testPartyPort{store: partyStore},
		MaxUpload: 10 << 20,
		Auth:      auth,
	}.RegisterRoutes(app.Group("/api/v1"))

	sign := func(orgID uuid.UUID, subject string) string {
		tok, err := orbittoken.SignAccessTokenWithOrg(key, "test-key", subject, orgID.String(), time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}

	return &chequePaymentsHarness{
		db:             db,
		app:            app,
		store:          store,
		partyStore:     partyStore,
		accessStore:    accessStore,
		signingKey:     key,
		siteA:          siteA.ID,
		siteB:          siteB.ID,
		orgB:           orgB,
		outCatID:       uuid.MustParse(outCat.ID),
		inCatID:        uuid.MustParse(inCat.ID),
		supplierID:     supplier.ID,
		customerID:     customer.ID,
		orgBPartyID:    orgBParty.ID,
		siteABankID:    uuid.MustParse(siteABank.ID),
		siteACashID:    uuid.MustParse(siteACash.ID),
		siteBBankID:    uuid.MustParse(siteBBank.ID),
		orgBBankID:     uuid.MustParse(orgBBank.ID),
		tokens:         map[string]string{"cp-admin": sign(testutil.OrgID, "cp-admin"), "cp-site-a-mgr": sign(testutil.OrgID, "cp-site-a-mgr")},
		orgBAdminToken: sign(orgB, "cp-orgb-admin"),
	}
}

func (h *chequePaymentsHarness) req(t *testing.T, token, method, path, body string) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, path, reader)
	r.Header.Set("Authorization", "Bearer "+token)
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	res, err := h.app.Test(r, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return res
}

func TestChequePaymentPartialSplitClearingAndReturn(t *testing.T) {
	h := setupChequePaymentsHarness(t)
	admin := h.tokens["cp-admin"]

	// Seed opening balance 100,000,000 minor units (10,000,000 Toman) on siteABank.
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":%q,"amount":"10000000","method":"bank_transfer","counterparty_party_id":%q,"paid_at":"2026-12-01T08:00:00Z"}`,
		h.siteABankID, h.customerID,
	)), http.StatusCreated)

	// 1. Create a 40,000,000 minor-unit (4,000,000 Toman) bill for supplier.
	bill := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"4000000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"خرید مرغ"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)
	if bill.AmountRemainingUnits != "40000000" {
		t.Fatalf("initial bill remaining = %s, want 40000000", bill.AmountRemainingUnits)
	}

	// 2. Create a 25,000,000 minor-unit issued cheque (drafted) on siteABank.
	issued := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"CP-1001","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":25000000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)

	// Validation: cheque_id with non-cheque method is refused.
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"2500000","method":"cash","counterparty_party_id":%q}`,
		h.siteABankID, issued.ID, h.supplierID,
	)), http.StatusBadRequest, apierr.PaymentInvalidMethod)

	// Validation: cheque amount mismatch is refused.
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"2000000","method":"cheque","counterparty_party_id":%q}`,
		h.siteABankID, issued.ID, h.supplierID,
	)), http.StatusBadRequest, apierr.InvalidAmount)

	// Validation: cheque direction mismatch (issued cheque with in payment) is refused.
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":%q,"cheque_id":%q,"amount":"2500000","method":"cheque","counterparty_party_id":%q}`,
		h.siteABankID, issued.ID, h.supplierID,
	)), http.StatusBadRequest, apierr.PaymentInvalidDirection)

	// 3. Pay 25,000,000 by cheque (while drafted) and 15,000,000 by cash on siteABank.
	chqPay := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":null,"cheque_id":%q,"amount":"2500000","method":"cheque","counterparty_party_id":%q,"idempotency_key":"chq-pay-1","allocations":[{"entry_id":%q,"amount":"2500000"}]}`,
		issued.ID, h.supplierID, bill.ID,
	)), http.StatusCreated)
	if chqPay.ChequeID == nil || *chqPay.ChequeID != issued.ID {
		t.Fatalf("chqPay.ChequeID = %v, want %s", chqPay.ChequeID, issued.ID)
	}
	if chqPay.MoneyAccountID == nil || *chqPay.MoneyAccountID != h.siteABankID.String() {
		t.Fatalf("chqPay inherited MoneyAccountID = %v, want %s", chqPay.MoneyAccountID, h.siteABankID)
	}

	// Idempotency replay with same key & body returns existing.
	replayed := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":null,"cheque_id":%q,"amount":"2500000","method":"cheque","counterparty_party_id":%q,"idempotency_key":"chq-pay-1","allocations":[{"entry_id":%q,"amount":"2500000"}]}`,
		issued.ID, h.supplierID, bill.ID,
	)), http.StatusCreated)
	if replayed.ID != chqPay.ID {
		t.Fatalf("replayed payment ID = %s, want %s", replayed.ID, chqPay.ID)
	}

	// Duplicate active payment for same cheque+direction is refused with 409.
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"2500000","method":"cheque","counterparty_party_id":%q}`,
		h.siteABankID, issued.ID, h.supplierID,
	)), http.StatusConflict, apierr.Conflict)

	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"1500000","method":"cash","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"1500000"}]}`,
		h.siteABankID, h.supplierID, bill.ID,
	)), http.StatusCreated)

	// While cheque is drafted, only the 15M cash settles the bill (remaining = 25M).
	billDraft := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+bill.ID, ""), http.StatusOK)
	if billDraft.AmountPaidUnits != "15000000" || billDraft.AmountRemainingUnits != "25000000" {
		t.Fatalf("bill while cheque drafted = paid:%s remaining:%s, want 15000000/25000000", billDraft.AmountPaidUnits, billDraft.AmountRemainingUnits)
	}

	// Register then Deliver the cheque -> bill becomes settled (40M paid, 0 remaining, payment_status=paid).
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"register","sayad_id":"9000111122223333","occurred_at":"2026-12-01T10:00:00Z"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"deliver","occurred_at":"2026-12-01T11:00:00Z"}`), http.StatusOK)

	billSettled := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+bill.ID, ""), http.StatusOK)
	if billSettled.AmountPaidUnits != "40000000" || billSettled.AmountRemainingUnits != "0" || billSettled.PaymentStatus != "paid" {
		t.Fatalf("bill after cheque delivered = paid:%s remaining:%s status:%s", billSettled.AmountPaidUnits, billSettled.AmountRemainingUnits, billSettled.PaymentStatus)
	}

	// Uncleared delivered cheque does NOT change balance_minor_units (100M - 15M cash = 85M).
	// Since due_date (2026-12-02) <= today in Tehran, balance_after_due_cheques_minor_units = 85M - 25M = 60M.
	accBeforeClear := decodeChequeJSON[MoneyAccount](t, h.req(t, admin, http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if accBeforeClear.BalanceMinorUnits != 85_000_000 {
		t.Fatalf("balance_minor_units before clear = %d, want 85000000", accBeforeClear.BalanceMinorUnits)
	}
	if accBeforeClear.BalanceAfterDueChequesMinorUnits != 60_000_000 {
		t.Fatalf("balance_after_due_cheques_minor_units before clear = %d, want 60000000", accBeforeClear.BalanceAfterDueChequesMinorUnits)
	}

	// 4. Clear the cheque -> balance_minor_units drops by 25M to 60M; after-due matches 60M (no double count).
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"clear","occurred_at":"2026-12-02T12:00:00Z"}`), http.StatusOK)

	accAfterClear := decodeChequeJSON[MoneyAccount](t, h.req(t, admin, http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if accAfterClear.BalanceMinorUnits != 60_000_000 || accAfterClear.BalanceAfterDueChequesMinorUnits != 60_000_000 {
		t.Fatalf("after clear balances = (%d, %d), want (60000000, 60000000)", accAfterClear.BalanceMinorUnits, accAfterClear.BalanceAfterDueChequesMinorUnits)
	}

	// 5. Test delivered -> bounce -> return on a second bill & cheque:
	//    bounce reopens the obligation; return voids the linked payment + outbox event + keeps obligation open.
	bill2 := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"1000000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-02T09:00:00Z","title":"فاکتور دوم"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)
	ch2 := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"9000111122223334","serial":"CP-1002","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":10000000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch2.ID+"/transitions", `{ "kind": "register" }`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch2.ID+"/transitions", `{ "kind": "deliver" }`), http.StatusOK)

	pay2 := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"1000000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"1000000"}]}`,
		h.siteABankID, ch2.ID, h.supplierID, bill2.ID,
	)), http.StatusCreated)

	// Bill 2 is settled while ch2 is delivered.
	bill2Settled := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+bill2.ID, ""), http.StatusOK)
	if bill2Settled.AmountRemainingUnits != "0" {
		t.Fatalf("bill2 remaining while delivered = %s, want 0", bill2Settled.AmountRemainingUnits)
	}

	// Bounce ch2 -> bill2 reopens immediately.
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch2.ID+"/transitions",
		`{"kind":"bounce","reason":"کسری موجودی"}`), http.StatusOK)
	bill2Bounced := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+bill2.ID, ""), http.StatusOK)
	if bill2Bounced.AmountPaidUnits != "0" || bill2Bounced.AmountRemainingUnits != "10000000" {
		t.Fatalf("bill2 after bounce = paid:%s remaining:%s, want 0/10000000", bill2Bounced.AmountPaidUnits, bill2Bounced.AmountRemainingUnits)
	}

	// Return ch2 -> pay2 is voided and bill2 stays open.
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch2.ID+"/transitions",
		`{"kind":"return","reason":"عودت چک برگشتی"}`), http.StatusOK)

	pay2AfterReturn := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodGet, "/api/v1/payments/"+pay2.ID, ""), http.StatusOK)
	if pay2AfterReturn.VoidedAt == nil || pay2AfterReturn.VoidReason == nil || *pay2AfterReturn.VoidReason != "عودت چک برگشتی" {
		t.Fatalf("pay2 after return = %+v, want voided", pay2AfterReturn)
	}
	var outboxCount int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE subject = $1 AND envelope::text LIKE $2`, PaymentRefundedSubject, "%"+pay2.ID+"%").Scan(&outboxCount); err != nil {
		t.Fatal(err)
	}
	if outboxCount != 1 {
		t.Fatalf("outbox payment.refunded count = %d, want 1", outboxCount)
	}

	// Returned cheque cannot be linked to a new payment.
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"1000000","method":"cheque","counterparty_party_id":%q}`,
		h.siteABankID, ch2.ID, h.supplierID,
	)), http.StatusConflict, apierr.ChequeInvalidTransition)

	// 6. Immediate payment on POST /api/v1/entries with cheque_id.
	ch3 := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"9000111122223335","serial":"CP-1003","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":4000000,"issue_date":"2026-12-01","due_date":"2026-12-10"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch3.ID+"/transitions", `{"kind":"register"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch3.ID+"/transitions", `{"kind":"deliver"}`), http.StatusOK)

	bill3 := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"400000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-02T10:00:00Z","payment":{"money_account_id":%q,"cheque_id":%q,"method":"cheque"}}`,
		h.outCatID, h.supplierID, h.siteA, h.siteABankID, ch3.ID,
	)), http.StatusCreated)
	if bill3.AmountRemainingUnits != "0" || len(bill3.Payments) != 1 || bill3.Payments[0].ChequeID == nil || *bill3.Payments[0].ChequeID != ch3.ID {
		t.Fatalf("bill3 immediate cheque payment = %+v", bill3)
	}
}

func TestChequeReturnedTransactionAtomicity(t *testing.T) {
	h := setupChequePaymentsHarness(t)
	admin := h.tokens["cp-admin"]

	bill := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"500000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T10:00:00Z"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)

	ch := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"8000111122223333","serial":"TX-101","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-01","due_date":"2026-12-10"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch.ID+"/transitions", `{"kind":"register"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch.ID+"/transitions", `{"kind":"deliver"}`), http.StatusOK)

	pay := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"500000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"500000"}]}`,
		h.siteABankID, ch.ID, h.supplierID, bill.ID,
	)), http.StatusCreated)

	// Inject failure inside TransitionCheque transaction after cheque_events insert + payment void.
	h.store.testBeforeChequeTransitionCommit = func() error {
		return errors.New("simulated commit failure")
	}
	failRes := h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch.ID+"/transitions", `{"kind":"return","reason":"برگشت آزمایشی"}`)
	if failRes.StatusCode != http.StatusInternalServerError {
		t.Fatalf("injected failure status = %d, want 500", failRes.StatusCode)
	}
	_ = failRes.Body.Close()
	h.store.testBeforeChequeTransitionCommit = nil

	// Neither cheque status, cheque_events, payment void, nor outbox event was persisted.
	chAfterFail := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodGet, "/api/v1/cheques/"+ch.ID, ""), http.StatusOK)
	if chAfterFail.Status != ChequeStatusDelivered {
		t.Fatalf("cheque status after rolled back return = %s, want delivered", chAfterFail.Status)
	}
	var evCount int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.cheque_events WHERE cheque_id = $1`, ch.ID).Scan(&evCount); err != nil {
		t.Fatal(err)
	}
	if evCount != 3 { // created, register, deliver
		t.Fatalf("cheque_events count after rollback = %d, want 3", evCount)
	}
	payAfterFail := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodGet, "/api/v1/payments/"+pay.ID, ""), http.StatusOK)
	if payAfterFail.VoidedAt != nil {
		t.Fatalf("payment should NOT be voided after rollback: %+v", payAfterFail)
	}
	billAfterFail := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+bill.ID, ""), http.StatusOK)
	if billAfterFail.AmountRemainingUnits != "0" {
		t.Fatalf("bill remaining after rollback = %s, want 0", billAfterFail.AmountRemainingUnits)
	}
	var rolledBackOutbox int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE subject = $1 AND envelope::text LIKE $2`, PaymentRefundedSubject, "%"+pay.ID+"%").Scan(&rolledBackOutbox); err != nil {
		t.Fatal(err)
	}
	if rolledBackOutbox != 0 {
		t.Fatalf("outbox payment.refunded count after rollback = %d, want 0", rolledBackOutbox)
	}

	// Retry without hook -> both transition event and payment void commit together and bill reopens.
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch.ID+"/transitions", `{"kind":"return","reason":"برگشت واقعی"}`), http.StatusOK)
	payAfterCommit := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodGet, "/api/v1/payments/"+pay.ID, ""), http.StatusOK)
	if payAfterCommit.VoidedAt == nil {
		t.Fatal("expected payment to be voided after return commit")
	}
	billAfterCommit := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+bill.ID, ""), http.StatusOK)
	if billAfterCommit.AmountRemainingUnits != "5000000" {
		t.Fatalf("bill remaining after return commit = %s, want 5000000", billAfterCommit.AmountRemainingUnits)
	}
}

func TestMoneyAccountBalanceAfterDueChequesFixture(t *testing.T) {
	h := setupChequePaymentsHarness(t)
	admin := h.tokens["cp-admin"]

	// Determine today, yesterday, and tomorrow in Asia/Tehran directly from PostgreSQL.
	var yesterday, today, tomorrow string
	if err := h.db.QueryRow(`
		SELECT
			((now() AT TIME ZONE 'Asia/Tehran')::date - 1)::text,
			(now() AT TIME ZONE 'Asia/Tehran')::date::text,
			((now() AT TIME ZONE 'Asia/Tehran')::date + 1)::text
	`).Scan(&yesterday, &today, &tomorrow); err != nil {
		t.Fatal(err)
	}

	// Opening balance = 100,000,000 minor units on siteABank.
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":%q,"amount":"10000000","method":"bank_transfer","counterparty_party_id":%q,"paid_at":"2026-12-01T08:00:00Z"}`,
		h.siteABankID, h.customerID,
	)), http.StatusCreated)

	makeIssued := func(serial, dueDate string, amountMinor int64, targetStatus string) {
		ch := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
			`{"direction":"issued","sayad_id":%q,"serial":%q,"bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":%d,"issue_date":"2026-11-01","due_date":%q}`,
			fmt.Sprintf("7000000000000%s", serial), serial, h.siteABankID, amountMinor, dueDate,
		)), http.StatusCreated)
		if targetStatus == "drafted" {
			return
		}
		_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch.ID+"/transitions", `{"kind":"register"}`), http.StatusOK)
		if targetStatus == "registered" {
			return
		}
		_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch.ID+"/transitions", `{"kind":"deliver"}`), http.StatusOK)
		if targetStatus == "bounced" {
			_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+ch.ID+"/transitions", `{"kind":"bounce","reason":"برگشتی"}`), http.StatusOK)
		}
	}

	makeIssued("101", yesterday, 10_000_000, "delivered") // included (-10M)
	makeIssued("102", today, 5_000_000, "delivered")      // included (-5M)
	makeIssued("103", tomorrow, 20_000_000, "delivered")  // excluded (due tomorrow)
	makeIssued("104", yesterday, 7_000_000, "registered") // excluded (not delivered)
	makeIssued("105", yesterday, 3_000_000, "bounced")    // excluded (bounced)

	// Received cheque deposited to siteABank due yesterday -> excluded from balance_after_due_cheques.
	rec := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"7000000000000201","serial":"REC-201","bank_code":"MELLI","money_account_id":%q,"drawer_party_id":%q,"amount_minor_units":30000000,"issue_date":"2026-11-01","due_date":%q}`,
		h.siteABankID, h.customerID, yesterday,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+rec.ID+"/transitions", `{"kind":"confirm"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+rec.ID+"/transitions", `{"kind":"deposit"}`), http.StatusOK)

	// Verify GET /api/v1/money-accounts/:id and GET /api/v1/money-accounts.
	// Expected: balance = 100,000,000, balance_after_due_cheques = 100,000,000 - 10,000,000 - 5,000,000 = 85,000,000.
	detail := decodeChequeJSON[MoneyAccount](t, h.req(t, admin, http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if detail.BalanceMinorUnits != 100_000_000 || detail.BalanceAfterDueChequesMinorUnits != 85_000_000 {
		t.Fatalf("detail balances = (%d, %d), want (100000000, 85000000)", detail.BalanceMinorUnits, detail.BalanceAfterDueChequesMinorUnits)
	}

	list := decodeChequeJSON[[]MoneyAccount](t, h.req(t, admin, http.MethodGet, "/api/v1/money-accounts", ""), http.StatusOK)
	var found bool
	for _, acc := range list {
		if acc.ID == h.siteABankID.String() {
			found = true
			if acc.BalanceMinorUnits != 100_000_000 || acc.BalanceAfterDueChequesMinorUnits != 85_000_000 {
				t.Fatalf("list balances = (%d, %d), want (100000000, 85000000)", acc.BalanceMinorUnits, acc.BalanceAfterDueChequesMinorUnits)
			}
		}
	}
	if !found {
		t.Fatal("siteABank not found in GET /api/v1/money-accounts")
	}
}

func TestReceivedChequeClearingTransferAndSiteOrgIsolation(t *testing.T) {
	h := setupChequePaymentsHarness(t)
	admin := h.tokens["cp-admin"]
	siteAMgr := h.tokens["cp-site-a-mgr"]

	// 1. Received cheque settles customer receivable immediately; deposit/clear moves bank balance.
	receivable := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"in","category_id":%q,"amount":"3000000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T10:00:00Z","title":"فروش به مشتری"}`,
		h.inCatID, h.customerID, h.siteA,
	)), http.StatusCreated)

	recCheque := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"6000111122223333","serial":"RC-1","bank_code":"MELLAT","drawer_party_id":%q,"amount_minor_units":30000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.customerID,
	)), http.StatusCreated)

	// Record payment WITHOUT money_account_id on undeposited received cheque.
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":null,"cheque_id":%q,"amount":"3000000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"3000000"}]}`,
		recCheque.ID, h.customerID, receivable.ID,
	)), http.StatusCreated)

	recAfterPay := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+receivable.ID, ""), http.StatusOK)
	if recAfterPay.AmountRemainingUnits != "0" || recAfterPay.PaymentStatus != "paid" {
		t.Fatalf("receivable after receipt = %+v", recAfterPay)
	}

	// Confirm and deposit to siteABank -> balance is still 0.
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recCheque.ID+"/transitions", `{"kind":"confirm"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recCheque.ID+"/transitions", fmt.Sprintf(
		`{"kind":"deposit","money_account_id":%q}`, h.siteABankID,
	)), http.StatusOK)

	accDeposited := decodeChequeJSON[MoneyAccount](t, h.req(t, admin, http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if accDeposited.BalanceMinorUnits != 0 {
		t.Fatalf("balance while deposited = %d, want 0", accDeposited.BalanceMinorUnits)
	}

	// Clear received cheque -> siteABank balance rises to +30,000,000.
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recCheque.ID+"/transitions",
		`{"kind":"clear","occurred_at":"2026-12-05T10:00:00Z"}`), http.StatusOK)
	accCleared := decodeChequeJSON[MoneyAccount](t, h.req(t, admin, http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if accCleared.BalanceMinorUnits != 30_000_000 {
		t.Fatalf("balance after received cheque cleared = %d, want 30000000", accCleared.BalanceMinorUnits)
	}

	// 2. Transferred received cheque settles supplier bill without moving bank account balance.
	rec2 := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"6000111122224444","serial":"RC-2","bank_code":"MELLAT","drawer_party_id":%q,"amount_minor_units":12000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.customerID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+rec2.ID+"/transitions", `{"kind":"confirm"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+rec2.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q}`, h.supplierID,
	)), http.StatusOK)

	supplierBill := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"1200000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T10:00:00Z"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":null,"cheque_id":%q,"amount":"1200000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"1200000"}]}`,
		rec2.ID, h.supplierID, supplierBill.ID,
	)), http.StatusCreated)
	supplierBillAfter := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+supplierBill.ID, ""), http.StatusOK)
	if supplierBillAfter.AmountRemainingUnits != "0" {
		t.Fatalf("supplier bill after transferred cheque = %+v", supplierBillAfter)
	}
	accAfterTransfer := decodeChequeJSON[MoneyAccount](t, h.req(t, admin, http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if accAfterTransfer.BalanceMinorUnits != 30_000_000 {
		t.Fatalf("bank balance changed after transferred cheque: %d, want 30000000", accAfterTransfer.BalanceMinorUnits)
	}

	// 3. Cross-org isolation & site-scope contract:
	//    - Org B admin cannot link Org A cheque (404 cheque_not_found).
	//    - Site A manager cannot link Site B cheque or read Site B account (403 forbidden).
	//    - Site A manager CAN link Site A cheque.
	requireAPIError(t, h.req(t, h.orgBAdminToken, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"100000","method":"cheque","counterparty_party_id":%q}`,
		h.orgBBankID, recCheque.ID, h.orgBPartyID,
	)), http.StatusNotFound, apierr.ChequeNotFound)

	siteBCheque := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"6000111122225555","serial":"SB-1","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":8000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.siteBBankID, h.supplierID,
	)), http.StatusCreated)
	requireAPIError(t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"800000","method":"cheque","counterparty_party_id":%q}`,
		h.siteBBankID, siteBCheque.ID, h.supplierID,
	)), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, siteAMgr, http.MethodGet, "/api/v1/money-accounts/"+h.siteBBankID.String(), ""), http.StatusForbidden, apierr.Forbidden)

	siteACheque := decodeChequeJSON[Cheque](t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"6000111122226666","serial":"SA-1","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":6000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques/"+siteACheque.ID+"/transitions", `{"kind":"register"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques/"+siteACheque.ID+"/transitions", `{"kind":"deliver"}`), http.StatusOK)
	siteAPay := decodeChequeJSON[FinancePayment](t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":null,"cheque_id":%q,"amount":"600000","method":"cheque","counterparty_party_id":%q}`,
		siteACheque.ID, h.supplierID,
	)), http.StatusCreated)
	if siteAPay.ChequeID == nil || *siteAPay.ChequeID != siteACheque.ID {
		t.Fatalf("siteAMgr cheque payment failed: %+v", siteAPay)
	}
}

func TestChequeTransferWithSupplierPaymentOneStepAndBackwardCompatibility(t *testing.T) {
	h := setupChequePaymentsHarness(t)
	admin := h.tokens["cp-admin"]
	siteAMgr := h.tokens["cp-site-a-mgr"]
	orgACtx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	detail, err := h.partyStore.AddPaymentDetail(orgACtx, h.supplierID, parties.PaymentDetailInput{
		Kind: parties.PaymentKindIBAN, Value: "IR060560000000000123456789", IsDefault: true, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Backward compatibility: transfer without supplier_payment records only the transfer and creates no payment.
	recPlain := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"6100111122223331","serial":"TR-1","bank_code":"MELLAT","drawer_party_id":%q,"amount_minor_units":8000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.customerID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recPlain.ID+"/transitions", `{"kind":"confirm"}`), http.StatusOK)

	plainTransferred := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recPlain.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q}`, h.supplierID,
	)), http.StatusOK)
	if plainTransferred.Status != ChequeStatusTransferred || plainTransferred.SupplierPayment != nil {
		t.Fatalf("plain transfer = %+v, want transferred with nil supplier_payment", plainTransferred)
	}
	var plainPayCount int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.payments WHERE org_id = $1 AND cheque_id = $2`, testutil.OrgID, recPlain.ID).Scan(&plainPayCount); err != nil {
		t.Fatal(err)
	}
	if plainPayCount != 0 {
		t.Fatalf("payments count after plain transfer = %d, want 0", plainPayCount)
	}

	// 2. One-step transfer with unallocated supplier payment (prepayment) while customer 'in' payment already exists.
	receivable := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"in","category_id":%q,"amount":"1200000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"فروش اقساطی"}`,
		h.inCatID, h.customerID, h.siteA,
	)), http.StatusCreated)
	recAdv := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"6100111122223332","serial":"TR-2","bank_code":"MELLAT","drawer_party_id":%q,"amount_minor_units":12000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.customerID,
	)), http.StatusCreated)
	inPay := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":null,"cheque_id":%q,"amount":"1200000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"1200000"}]}`,
		recAdv.ID, h.customerID, receivable.ID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recAdv.ID+"/transitions", `{"kind":"confirm"}`), http.StatusOK)

	advTransferred := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recAdv.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"occurred_at":"2026-12-02T10:00:00Z","supplier_payment":{"reference":"XFER-ADV-1","note":"پیش‌پرداخت با چک"}}`,
		h.supplierID,
	)), http.StatusOK)
	if advTransferred.Status != ChequeStatusTransferred || advTransferred.SupplierPayment == nil {
		t.Fatalf("advTransferred = %+v, want transferred with supplier_payment", advTransferred)
	}
	spAdv := advTransferred.SupplierPayment
	if spAdv.Direction != EntryTypeOut || spAdv.Method != PaymentMethodCheque || spAdv.ChequeID == nil || *spAdv.ChequeID != recAdv.ID ||
		spAdv.MoneyAccountID != nil || spAdv.AmountMinorUnits != "12000000" || spAdv.EnteredAmount != "1200000.00000000" ||
		spAdv.CounterpartyPartyID == nil || *spAdv.CounterpartyPartyID != h.supplierID.String() ||
		spAdv.UnallocatedMinorUnits != "12000000" {
		t.Fatalf("unexpected unallocated supplier_payment: %+v", spAdv)
	}
	if inPay.ID == spAdv.ID {
		t.Fatalf("in and out payment IDs collided: %s", spAdv.ID)
	}
	// Customer receivable remains settled.
	recAfter := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+receivable.ID, ""), http.StatusOK)
	if recAfter.AmountRemainingUnits != "0" {
		t.Fatalf("receivable remaining after transfer = %s, want 0", recAfter.AmountRemainingUnits)
	}
	// A second out payment for the same transferred cheque is refused.
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":null,"cheque_id":%q,"amount":"1200000","method":"cheque","counterparty_party_id":%q}`,
		recAdv.ID, h.supplierID,
	)), http.StatusConflict, apierr.Conflict)

	// 3. One-step transfer as site manager on Site A cheque with multi-bill allocations, payment_detail_id,
	//    and counterparty inferred onto the transfer event when top-level party_id is omitted.
	bill1 := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"1000000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"فاکتور اول"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)
	bill2 := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"800000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T10:00:00Z","title":"فاکتور دوم"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)

	recSiteA := decodeChequeJSON[Cheque](t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"6100111122223333","serial":"TR-3","bank_code":"MELLAT","money_account_id":%q,"drawer_party_id":%q,"amount_minor_units":15000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.siteABankID, h.customerID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", `{"kind":"confirm"}`), http.StatusOK)

	allocBody := fmt.Sprintf(
		`{"kind":"transfer","expected_version":2,"supplier_payment":{"counterparty_party_id":%q,"payment_detail_id":%q,"amount":"1500000","idempotency_key":"xfer-sitea-1","allocations":[{"entry_id":%q,"amount":"1000000"},{"entry_id":%q,"amount":"500000"}]}}`,
		h.supplierID, detail.ID, bill1.ID, bill2.ID,
	)
	allocTransferred := decodeChequeJSON[Cheque](t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", allocBody), http.StatusOK)
	if allocTransferred.Status != ChequeStatusTransferred || allocTransferred.SupplierPayment == nil {
		t.Fatalf("allocTransferred = %+v", allocTransferred)
	}
	spAlloc := allocTransferred.SupplierPayment
	if spAlloc.SiteID == nil || *spAlloc.SiteID != h.siteA.String() ||
		spAlloc.PaymentDetailID == nil || *spAlloc.PaymentDetailID != detail.ID.String() ||
		spAlloc.MoneyAccountID != nil ||
		spAlloc.AllocatedMinorUnits != "15000000" || spAlloc.UnallocatedMinorUnits != "0" || len(spAlloc.Allocations) != 2 {
		t.Fatalf("unexpected allocated supplier_payment: %+v", spAlloc)
	}
	b1After := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+bill1.ID, ""), http.StatusOK)
	b2After := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+bill2.ID, ""), http.StatusOK)
	if b1After.AmountRemainingUnits != "0" || b1After.PaymentStatus != "paid" {
		t.Fatalf("bill1 after transfer = %+v, want paid", b1After)
	}
	if b2After.AmountRemainingUnits != "3000000" || b2After.PaymentStatus != "partial" {
		t.Fatalf("bill2 after transfer = %+v, want remaining 3000000 partial", b2After)
	}
	accAfter := decodeChequeJSON[MoneyAccount](t, h.req(t, admin, http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if accAfter.BalanceMinorUnits != 0 {
		t.Fatalf("siteABank balance = %d, want 0", accAfter.BalanceMinorUnits)
	}
	events := decodeChequeJSON[struct {
		Items []ChequeEvent `json:"items"`
	}](t, h.req(t, siteAMgr, http.MethodGet, "/api/v1/cheques/"+recSiteA.ID+"/events", ""), http.StatusOK)
	lastEv := events.Items[len(events.Items)-1]
	if lastEv.Kind != ChequeEventTransfer || lastEv.PartyID == nil || *lastEv.PartyID != h.supplierID.String() {
		t.Fatalf("transfer event = %+v, want party_id=%s", lastEv, h.supplierID)
	}

	// 4. Idempotency replay on the same cheque returns the same payment; mismatched body or another cheque returns 409.
	replayed := decodeChequeJSON[Cheque](t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", allocBody), http.StatusOK)
	if replayed.SupplierPayment == nil || replayed.SupplierPayment.ID != spAlloc.ID {
		t.Fatalf("replayed supplier_payment = %+v, want %s", replayed.SupplierPayment, spAlloc.ID)
	}
	requireAPIError(t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","supplier_payment":{"counterparty_party_id":%q,"amount":"1500000","idempotency_key":"xfer-sitea-1"}}`,
		h.supplierID,
	)), http.StatusConflict, apierr.PaymentIdempotencyKeyConflict)

	recOther := decodeChequeJSON[Cheque](t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"6100111122223334","serial":"TR-4","bank_code":"MELLAT","money_account_id":%q,"drawer_party_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.siteABankID, h.customerID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques/"+recOther.ID+"/transitions", `{"kind":"confirm"}`), http.StatusOK)
	requireAPIError(t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques/"+recOther.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{"idempotency_key":"xfer-sitea-1"}}`, h.supplierID,
	)), http.StatusConflict, apierr.PaymentIdempotencyKeyConflict)
	recOtherCheck := decodeChequeJSON[Cheque](t, h.req(t, siteAMgr, http.MethodGet, "/api/v1/cheques/"+recOther.ID, ""), http.StatusOK)
	if recOtherCheck.Status != ChequeStatusConfirmed {
		t.Fatalf("recOther status after idempotency conflict = %s, want confirmed", recOtherCheck.Status)
	}
}

func TestChequeTransferSupplierPaymentValidationPermissionsAndAtomicity(t *testing.T) {
	h := setupChequePaymentsHarness(t)
	admin := h.tokens["cp-admin"]
	siteAMgr := h.tokens["cp-site-a-mgr"]
	orgACtx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	// Custom role with finance.cheques.settle ONLY (no finance.payments.record).
	if err := h.accessStore.CreateRoleDefinition(orgACtx, identity.RoleDefinition{
		Key:         "cheque_settler_no_pay",
		Name:        "Cheque Settler Without Payment",
		Permissions: []authorization.Permission{identity.PermFinanceChequesSettle, identity.PermFinanceChequesRead},
	}, "setup"); err != nil {
		t.Fatal(err)
	}
	// Custom role with settle + limited payment record (max 1,000,000 minor units).
	if err := h.accessStore.CreateRoleDefinition(orgACtx, identity.RoleDefinition{
		Key:         "cheque_limited_payer",
		Name:        "Cheque Limited Payer",
		Permissions: []authorization.Permission{identity.PermFinanceChequesSettle, identity.PermFinanceChequesRead, identity.PermFinancePaymentsRecord},
	}, "setup"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.accessStore.CreateRoleAssignmentEntry(orgACtx, identity.CreateRoleAssignmentInput{
		Subject: "cp-settler-only", Role: "cheque_settler_no_pay",
		ScopeType: string(identity.ScopeSite), ScopeID: h.siteA.String(), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	lim1M := int64(1_000_000)
	if _, err := h.accessStore.CreateRoleAssignmentEntry(orgACtx, identity.CreateRoleAssignmentInput{
		Subject: "cp-limited-payer", Role: "cheque_limited_payer",
		ScopeType: string(identity.ScopeSite), ScopeID: h.siteA.String(),
		MaxAmountSet: true, MaxAmountMinorUnits: &lim1M, ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	sign := func(subject string) string {
		tok, err := orbittoken.SignAccessTokenWithOrg(h.signingKey, "test-key", subject, testutil.OrgID.String(), time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	settlerOnlyTok := sign("cp-settler-only")
	limitedPayerTok := sign("cp-limited-payer")

	customerDetail, err := h.partyStore.AddPaymentDetail(orgACtx, h.customerID, parties.PaymentDetailInput{
		Kind: parties.PaymentKindIBAN, Value: "IR060560000000000555555555", IsDefault: true, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	siteABill := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"500000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)
	siteBBill := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"500000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z"}`,
		h.outCatID, h.supplierID, h.siteB,
	)), http.StatusCreated)
	inEntry := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"in","category_id":%q,"amount":"500000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z"}`,
		h.inCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)
	orgBBill := decodeChequeJSON[Entry](t, h.req(t, h.orgBAdminToken, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"500000","counterparty_party_id":%q,"occurred_at":"2026-12-01T09:00:00Z"}`,
		func() string {
			inNat := NatureOperating
			orgBCtx := tenancy.WithOrg(context.Background(), h.orgB)
			c, err := h.store.InsertExpenseCategory(orgBCtx, ExpenseCategoryInsert{
				ID: uuid.NewString(), Nature: &inNat, Slug: "orgb-out", NameFA: "خرید ب", NameEN: "Org B Out", Actor: "setup",
			})
			if err != nil {
				t.Fatal(err)
			}
			return c.ID
		}(), h.orgBPartyID,
	)), http.StatusCreated)

	recSiteA := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"6200111122223331","serial":"VAL-1","bank_code":"MELLAT","money_account_id":%q,"drawer_party_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.siteABankID, h.customerID,
	)), http.StatusCreated)

	// Unconfirmed received cheque refuses transfer with supplier_payment (409 cheque_invalid_transition).
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{}}`, h.supplierID,
	)), http.StatusConflict, apierr.ChequeInvalidTransition)

	// supplier_payment is refused on non-transfer transition kinds.
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions",
		`{"kind":"confirm","supplier_payment":{}}`), http.StatusBadRequest, apierr.InvalidBody)

	// Confirm recSiteA for transfer validation cases.
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", `{"kind":"confirm"}`), http.StatusOK)

	// Permission checks: settler without finance.payments.record cannot pass supplier_payment;
	// limited payer exceeding max_amount is refused; siteAMgr cannot allocate to Site B bill;
	// Org B admin cannot transfer Org A cheque.
	requireAPIError(t, h.req(t, settlerOnlyTok, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{}}`, h.supplierID,
	)), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, limitedPayerTok, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{}}`, h.supplierID,
	)), http.StatusForbidden, apierr.AmountLimitExceeded)
	requireAPIError(t, h.req(t, siteAMgr, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{"allocations":[{"entry_id":%q,"amount":"500000"}]}}`,
		h.supplierID, siteBBill.ID,
	)), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, h.orgBAdminToken, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{}}`, h.orgBPartyID,
	)), http.StatusNotFound, apierr.ChequeNotFound)

	// Validation errors roll back cleanly without transitioning the cheque.
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{"counterparty_party_id":%q}}`, h.supplierID, h.customerID,
	)), http.StatusBadRequest, apierr.InvalidBody)
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{"payment_detail_id":%q}}`, h.supplierID, customerDetail.ID,
	)), http.StatusBadRequest, apierr.PaymentInvalidDetail)
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{"amount":"400000"}}`, h.supplierID,
	)), http.StatusBadRequest, apierr.InvalidAmount)
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions",
		`{"kind":"transfer","supplier_payment":{}}`), http.StatusBadRequest, apierr.PaymentPrepaymentRequiresCounterparty)
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{"allocations":[{"entry_id":%q,"amount":"500000"}]}}`,
		h.supplierID, inEntry.ID,
	)), http.StatusBadRequest, apierr.PaymentAllocationInvalid)
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{"allocations":[{"entry_id":%q,"amount":"500000"}]}}`,
		h.supplierID, orgBBill.ID,
	)), http.StatusNotFound, apierr.ExpenseNotFound)

	// Verify cheque is still confirmed with only 2 events (created, confirm) and 0 payments.
	stillConfirmed := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodGet, "/api/v1/cheques/"+recSiteA.ID, ""), http.StatusOK)
	if stillConfirmed.Status != ChequeStatusConfirmed {
		t.Fatalf("status after refused transfer = %s, want confirmed", stillConfirmed.Status)
	}
	var evCount, payCount int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.cheque_events WHERE cheque_id = $1`, recSiteA.ID).Scan(&evCount); err != nil {
		t.Fatal(err)
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.payments WHERE org_id = $1 AND cheque_id = $2`, testutil.OrgID, recSiteA.ID).Scan(&payCount); err != nil {
		t.Fatal(err)
	}
	if evCount != 2 || payCount != 0 {
		t.Fatalf("after refused transfers: events=%d payments=%d, want 2/0", evCount, payCount)
	}

	// Issued cheque refuses transfer with supplier_payment.
	issued := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"VAL-ISS-1","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	requireAPIError(t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{}}`, h.supplierID,
	)), http.StatusConflict, apierr.ChequeInvalidTransition)

	// DB commit failure rolls back cheque status, transfer event, payment, allocation, and outbox event atomically.
	h.store.testBeforeChequeTransitionCommit = func() error {
		return errors.New("simulated commit failure")
	}
	failRes := h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{"idempotency_key":"tx-atomic-1","allocations":[{"entry_id":%q,"amount":"500000"}]}}`,
		h.supplierID, siteABill.ID,
	))
	if failRes.StatusCode != http.StatusInternalServerError {
		t.Fatalf("injected failure status = %d, want 500", failRes.StatusCode)
	}
	_ = failRes.Body.Close()
	h.store.testBeforeChequeTransitionCommit = nil

	afterRollback := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodGet, "/api/v1/cheques/"+recSiteA.ID, ""), http.StatusOK)
	if afterRollback.Status != ChequeStatusConfirmed {
		t.Fatalf("status after rollback = %s, want confirmed", afterRollback.Status)
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.cheque_events WHERE cheque_id = $1`, recSiteA.ID).Scan(&evCount); err != nil {
		t.Fatal(err)
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.payments WHERE org_id = $1 AND cheque_id = $2`, testutil.OrgID, recSiteA.ID).Scan(&payCount); err != nil {
		t.Fatal(err)
	}
	if evCount != 2 || payCount != 0 {
		t.Fatalf("after commit rollback: events=%d payments=%d, want 2/0", evCount, payCount)
	}
	billAfterRollback := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+siteABill.ID, ""), http.StatusOK)
	if billAfterRollback.AmountRemainingUnits != "5000000" {
		t.Fatalf("bill remaining after rollback = %s, want 5000000", billAfterRollback.AmountRemainingUnits)
	}

	// Retry without hook succeeds cleanly and settles siteABill.
	committed := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+recSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"transfer","party_id":%q,"supplier_payment":{"idempotency_key":"tx-atomic-1","allocations":[{"entry_id":%q,"amount":"500000"}]}}`,
		h.supplierID, siteABill.ID,
	)), http.StatusOK)
	if committed.Status != ChequeStatusTransferred || committed.SupplierPayment == nil {
		t.Fatalf("committed transfer = %+v", committed)
	}
	billAfterCommit := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+siteABill.ID, ""), http.StatusOK)
	if billAfterCommit.AmountRemainingUnits != "0" {
		t.Fatalf("bill remaining after commit = %s, want 0", billAfterCommit.AmountRemainingUnits)
	}
}
