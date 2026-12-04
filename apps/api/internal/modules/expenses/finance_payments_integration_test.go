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
	"net/url"
	"slices"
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
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type stubClosedPeriodChecker struct {
	closedBefore time.Time
}

func (c *stubClosedPeriodChecker) IsPeriodClosed(_ context.Context, _ uuid.UUID, at time.Time) (bool, error) {
	if c.closedBefore.IsZero() {
		return false, nil
	}
	return at.UTC().Before(c.closedBefore.UTC()), nil
}

type financePaymentsHarness struct {
	*moneyAccountsHarness
	periods       *stubClosedPeriodChecker
	outCatID      uuid.UUID
	inCatID       uuid.UUID
	partyA        uuid.UUID
	partyADetail  uuid.UUID
	partyB        uuid.UUID
	partyBDetail  uuid.UUID
	orgBankID     uuid.UUID
	siteACashID   uuid.UUID
	siteBCashID   uuid.UUID
	tokenAdmin    string
	tokenSiteAMgr string
	tokenCashierA string
	tokenViewer   string
	tokenMixed    string
}

func newPaymentsTestHarness(t *testing.T) *financePaymentsHarness {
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
	pA, err := partyStore.CreateParty(ctx, parties.CreatePartyInput{Kind: parties.KindPerson, DisplayName: "تامین‌کننده اول", ActorSubject: "setup"})
	if err != nil {
		t.Fatal(err)
	}
	pB, err := partyStore.CreateParty(ctx, parties.CreatePartyInput{Kind: parties.KindPerson, DisplayName: "تامین‌کننده دوم", ActorSubject: "setup"})
	if err != nil {
		t.Fatal(err)
	}
	detailA, err := partyStore.AddPaymentDetail(ctx, pA.ID, parties.PaymentDetailInput{
		Kind: parties.PaymentKindIBAN, Value: "IR060560000000000123456789", IsDefault: true, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	detailB, err := partyStore.AddPaymentDetail(ctx, pB.ID, parties.PaymentDetailInput{
		Kind: parties.PaymentKindIBAN, Value: "IR060560000000000987654321", IsDefault: true, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, assign := range []struct {
		subject, role, scopeType, scopeID string
	}{
		{"fp-admin", "admin", "", ""},
		{"fp-site-a-mgr", "site_manager", "site", siteA.ID.String()},
		{"fp-cashier-a", "cashier", "site", siteA.ID.String()},
		{"fp-accountant", "accountant", "", ""},
		{"fp-mixed", "site_manager", "site", siteA.ID.String()},
		{"fp-mixed", "cashier", "site", siteB.ID.String()},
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

	closedChecker := &stubClosedPeriodChecker{}
	store := newTestExpenseStore(db).WithPartySync(partyStore).WithPartyReader(testPartyPort{store: partyStore}).WithPeriodChecker(closedChecker)
	app := newTestApp()
	Handler{
		Store:     store,
		Storage:   &memoryObjectStore{objects: make(map[string][]byte)},
		Sites:     testStructureSiteReader{store: siteStore},
		Parties:   testPartyPort{store: partyStore},
		MaxUpload: 10 << 20,
		Auth:      authenticator,
	}.RegisterRoutes(app.Group("/api/v1"))

	outCat, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "supplier-goods", NameFA: "خرید کالا", NameEN: "Goods Purchase",
		Nature: ptrCategoryNature(NatureOperating), SortOrder: 1, Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	inCat, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "customer-sales", NameFA: "فروش", NameEN: "Sales",
		Nature: ptrCategoryNature(NatureSales), SortOrder: 2, Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	orgBank, err := store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب مرکزی", Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	siteACash, err := store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind: KindCashBox, Label: "صندوق شعبه اول", SiteID: &siteA.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	siteBCash, err := store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind: KindCashBox, Label: "صندوق شعبه دوم", SiteID: &siteB.ID, Currency: "IRR", ActorSubject: "setup",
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

	base := &moneyAccountsHarness{
		db:         db,
		app:        app,
		store:      store,
		siteStore:  siteStore,
		partyStore: partyStore,
		siteA:      siteA.ID,
		siteB:      siteB.ID,
		partyA:     pA.ID,
		partyB:     pB.ID,
	}
	return &financePaymentsHarness{
		moneyAccountsHarness: base,
		periods:              closedChecker,
		outCatID:             uuid.MustParse(outCat.ID),
		inCatID:              uuid.MustParse(inCat.ID),
		partyA:               pA.ID,
		partyADetail:         detailA.ID,
		partyB:               pB.ID,
		partyBDetail:         detailB.ID,
		orgBankID:            uuid.MustParse(orgBank.ID),
		siteACashID:          uuid.MustParse(siteACash.ID),
		siteBCashID:          uuid.MustParse(siteBCash.ID),
		tokenAdmin:           mint("fp-admin"),
		tokenSiteAMgr:        mint("fp-site-a-mgr"),
		tokenCashierA:        mint("fp-cashier-a"),
		tokenViewer:          mint("fp-accountant"),
		tokenMixed:           mint("fp-mixed"),
	}
}

func ptrCategoryNature(n CategoryNature) *CategoryNature { return &n }

func (h *financePaymentsHarness) doReq(t *testing.T, tok, method, path, body string) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = io.NopCloser(jsonReaderString(body))
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Authorization", "Bearer "+tok)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := h.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return resp
}

func jsonReaderString(s string) io.Reader { return &strReader{s: s} }

type strReader struct {
	s string
	i int
}

func (r *strReader) Read(p []byte) (int, error) {
	if r.i >= len(r.s) {
		return 0, io.EOF
	}
	n := copy(p, r.s[r.i:])
	r.i += n
	return n, nil
}

func decodeJSONBody[T any](t *testing.T, resp *http.Response, wantStatus int) T {
	t.Helper()
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != wantStatus {
		t.Fatalf("status = %d, want %d; body = %s", resp.StatusCode, wantStatus, raw)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode JSON: %v; raw = %s", err, raw)
	}
	return out
}

func expectErrorStatus(t *testing.T, resp *http.Response, wantStatus int, wantCode apierr.Code) {
	t.Helper()
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != wantStatus {
		t.Fatalf("status = %d, want %d (code %q); body = %s", resp.StatusCode, wantStatus, wantCode, raw)
	}
	if wantCode != "" {
		var body struct {
			Error apierr.Code `json:"error"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("decode error JSON: %v; raw = %s", err, raw)
		}
		if body.Error != wantCode {
			t.Fatalf("error code = %q, want %q; body = %s", body.Error, wantCode, raw)
		}
	}
}

func TestFinancePaymentsWorkflowAndPrepayment(t *testing.T) {
	h := newPaymentsTestHarness(t)

	// 1. Create two open 'out' entries for partyA on siteA and one on siteB (plus one 'in' entry for partyA).
	e1 := decodeJSONBody[Entry](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"1000","title":"فاکتور اول","due_on":"2026-11-10","occurred_at":"2026-11-01T10:00:00Z","counterparty_party_id":%q,"site_id":%q}`,
		h.outCatID, h.partyA, h.siteA,
	)), http.StatusCreated)
	e2 := decodeJSONBody[Entry](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"1500","title":"فاکتور دوم","due_on":"2026-11-20","occurred_at":"2026-11-02T10:00:00Z","counterparty_party_id":%q,"site_id":%q}`,
		h.outCatID, h.partyA, h.siteA,
	)), http.StatusCreated)
	eSiteB := decodeJSONBody[Entry](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"500","title":"فاکتور شعبه دو","due_on":"2026-11-05","occurred_at":"2026-11-01T08:00:00Z","counterparty_party_id":%q,"site_id":%q}`,
		h.outCatID, h.partyA, h.siteB,
	)), http.StatusCreated)
	eIn := decodeJSONBody[Entry](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"in","category_id":%q,"amount":"800","title":"فروش","occurred_at":"2026-11-03T10:00:00Z","counterparty_party_id":%q,"site_id":%q}`,
		h.inCatID, h.partyA, h.siteA,
	)), http.StatusCreated)

	// 2. POST /api/v1/payments/spread honors oldest due_on and site visibility.
	type spreadResp struct {
		Allocations           []spreadProposalItem `json:"allocations"`
		AllocatedMinorUnits   string               `json:"allocated_minor_units"`
		UnallocatedMinorUnits string               `json:"unallocated_minor_units"`
	}
	spSiteA := decodeJSONBody[spreadResp](t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments/spread", fmt.Sprintf(
		`{"direction":"out","counterparty_party_id":%q,"amount":"2700"}`, h.partyA,
	)), http.StatusOK)
	if len(spSiteA.Allocations) != 2 || spSiteA.Allocations[0].EntryID != e1.ID || spSiteA.Allocations[0].AmountMinorUnits != "10000" ||
		spSiteA.Allocations[1].EntryID != e2.ID || spSiteA.Allocations[1].AmountMinorUnits != "15000" ||
		spSiteA.UnallocatedMinorUnits != "2000" {
		t.Fatalf("siteA spread = %+v", spSiteA)
	}

	// 3. Input validation guards on POST /api/v1/payments.
	expectErrorStatus(t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"100","paid_at":"2026-11-20","method":"cash","counterparty_party_id":%q}`,
		h.siteACashID, h.partyA,
	)), http.StatusBadRequest, apierr.InvalidDate)
	expectErrorStatus(t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"100","method":"transfer","counterparty_party_id":%q}`,
		h.siteACashID, h.partyA,
	)), http.StatusBadRequest, apierr.PaymentInvalidMethod)
	expectErrorStatus(t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"100","method":"bank_transfer","counterparty_party_id":%q,"payment_detail_id":%q}`,
		h.orgBankID, h.partyA, h.partyBDetail,
	)), http.StatusBadRequest, apierr.PaymentInvalidDetail)
	expectErrorStatus(t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"100","method":"cash"}`,
		h.siteACashID,
	)), http.StatusBadRequest, apierr.PaymentPrepaymentRequiresCounterparty)
	expectErrorStatus(t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"100","method":"cash","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"100"}]}`,
		h.siteACashID, h.partyA, eIn.ID,
	)), http.StatusBadRequest, apierr.PaymentAllocationInvalid)

	h.periods.closedBefore = time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)
	expectErrorStatus(t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"100","paid_at":"2026-11-10T10:00:00Z","method":"cash","counterparty_party_id":%q}`,
		h.siteACashID, h.partyA,
	)), http.StatusForbidden, apierr.PeriodClosed)
	h.periods.closedBefore = time.Time{}

	// 4. Multi-bill payment on Site A cash box with partial allocation leaving unallocated prepayment + idempotency.
	pMultiBody := fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"1800","paid_at":"2026-11-21T10:00:00+03:30","method":"bank_transfer","counterparty_party_id":%q,"payment_detail_id":%q,"reference":"REF-99","idempotency_key":"multi-k1","allocations":[{"entry_id":%q,"amount":"1000"},{"entry_id":%q,"amount":"500"}]}`,
		h.siteACashID, h.partyA, h.partyADetail, e1.ID, e2.ID,
	)
	pMulti := decodeJSONBody[FinancePayment](t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments", pMultiBody), http.StatusCreated)
	if pMulti.AmountMinorUnits != "18000" || pMulti.AllocatedMinorUnits != "15000" || pMulti.UnallocatedMinorUnits != "3000" {
		t.Fatalf("pMulti amounts = total:%s alloc:%s unalloc:%s", pMulti.AmountMinorUnits, pMulti.AllocatedMinorUnits, pMulti.UnallocatedMinorUnits)
	}
	if pMulti.SiteID == nil || *pMulti.SiteID != h.siteA.String() {
		t.Fatalf("pMulti site_id = %v, want %s", pMulti.SiteID, h.siteA)
	}
	if pMulti.CounterpartyName == nil || *pMulti.CounterpartyName == "" || len(pMulti.Allocations) != 2 {
		t.Fatalf("pMulti hydrated fields = %+v", pMulti)
	}
	pMultiReplay := decodeJSONBody[FinancePayment](t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments", pMultiBody), http.StatusCreated)
	if pMultiReplay.ID != pMulti.ID {
		t.Fatalf("replay ID = %q, want %q", pMultiReplay.ID, pMulti.ID)
	}
	expectErrorStatus(t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"1700","method":"bank_transfer","counterparty_party_id":%q,"idempotency_key":"multi-k1"}`,
		h.siteACashID, h.partyA,
	)), http.StatusConflict, apierr.PaymentIdempotencyKeyConflict)

	// 5. GET /api/v1/entries/:id shows allocated_minor_units vs payment_total_minor_units!
	e2Detail := decodeJSONBody[Entry](t, h.doReq(t, h.tokenSiteAMgr, http.MethodGet, "/api/v1/entries/"+e2.ID, ""), http.StatusOK)
	if e2Detail.PaymentStatus != "partial" || e2Detail.AmountPaidUnits != "5000" || e2Detail.AmountRemainingUnits != "10000" || len(e2Detail.Payments) != 1 {
		t.Fatalf("e2 detail = status:%s paid:%s rem:%s payments:%d", e2Detail.PaymentStatus, e2Detail.AmountPaidUnits, e2Detail.AmountRemainingUnits, len(e2Detail.Payments))
	}
	if e2Detail.Payments[0].AllocatedMinorUnits != "5000" || e2Detail.Payments[0].PaymentTotalMinorUnits != "18000" {
		t.Fatalf("e2 payment allocated/total = %s / %s, want 5000 / 18000", e2Detail.Payments[0].AllocatedMinorUnits, e2Detail.Payments[0].PaymentTotalMinorUnits)
	}

	// 6. Legacy void route refuses multi-entry payment with 409 payment_has_other_allocations.
	expectErrorStatus(t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/expenses/"+e1.ID+"/payments/"+pMulti.ID+"/void", `{"reason":"legacy void check"}`), http.StatusConflict, apierr.PaymentHasOtherAllocations)

	// 7. Allocate remaining unallocated 300 Toman onto a third entry via POST /api/v1/payments/:id/allocations.
	e3 := decodeJSONBody[Entry](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"500","title":"فاکتور سوم","occurred_at":"2026-11-22T10:00:00Z","counterparty_party_id":%q,"site_id":%q}`,
		h.outCatID, h.partyA, h.siteA,
	)), http.StatusCreated)
	expectErrorStatus(t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments/"+pMulti.ID+"/allocations", fmt.Sprintf(
		`{"allocations":[{"entry_id":%q,"amount":"400"}]}`, e3.ID,
	)), http.StatusConflict, apierr.PaymentExceedsRemaining)
	expectErrorStatus(t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments/"+pMulti.ID+"/allocations", fmt.Sprintf(
		`{"allocations":[{"entry_id":%q,"amount":"100"}]}`, e2.ID,
	)), http.StatusBadRequest, apierr.PaymentAllocationInvalid)
	pMultiAfter := decodeJSONBody[FinancePayment](t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments/"+pMulti.ID+"/allocations", fmt.Sprintf(
		`{"allocations":[{"entry_id":%q,"amount":"300"}]}`, e3.ID,
	)), http.StatusOK)
	if pMultiAfter.AllocatedMinorUnits != "18000" || pMultiAfter.UnallocatedMinorUnits != "0" || len(pMultiAfter.Allocations) != 3 {
		t.Fatalf("pMultiAfter = %+v", pMultiAfter)
	}

	// 8. Org-wide payment (orgBankID -> NULL site_id) visibility rules + unallocated filter.
	pOrgWide := decodeJSONBody[FinancePayment](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"400","method":"bank_transfer","counterparty_party_id":%q}`,
		h.orgBankID, h.partyA,
	)), http.StatusCreated)
	if pOrgWide.SiteID != nil {
		t.Fatalf("org-wide payment site_id = %v, want nil", pOrgWide.SiteID)
	}
	expectErrorStatus(t, h.doReq(t, h.tokenSiteAMgr, http.MethodGet, "/api/v1/payments/"+pOrgWide.ID, ""), http.StatusForbidden, apierr.Forbidden)
	siteAList := decodeJSONBody[pagination.Result[FinancePayment]](t, h.doReq(t, h.tokenSiteAMgr, http.MethodGet, "/api/v1/payments", ""), http.StatusOK)
	for _, it := range siteAList.Items {
		if it.ID == pOrgWide.ID {
			t.Fatalf("siteA manager saw org-wide NULL-site payment %s in list", pOrgWide.ID)
		}
	}
	acctList := decodeJSONBody[pagination.Result[FinancePayment]](t, h.doReq(t, h.tokenViewer, http.MethodGet, "/api/v1/payments?unallocated=true", ""), http.StatusOK)
	if acctList.Total != 1 || acctList.Items[0].ID != pOrgWide.ID {
		t.Fatalf("unallocated list = %+v, want [%s]", acctList, pOrgWide.ID)
	}

	// 9. Cashier creates entry + immediate payment on siteACashID without finance.payments.record.
	expectErrorStatus(t, h.doReq(t, h.tokenCashierA, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"250","site_id":%q,"payment":{"money_account_id":%q,"method":"cash","paid_at":"2026-11-23"}}`,
		h.outCatID, h.siteA, h.siteACashID,
	)), http.StatusBadRequest, apierr.InvalidDate)
	expectErrorStatus(t, h.doReq(t, h.tokenCashierA, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"250","site_id":%q,"payment":{"money_account_id":%q,"method":"cash","amount":"300"}}`,
		h.outCatID, h.siteA, h.siteACashID,
	)), http.StatusConflict, apierr.PaymentExceedsRemaining)
	var entriesBeforeRollback int
	_ = h.db.QueryRow(`SELECT count(*) FROM expenses`).Scan(&entriesBeforeRollback)
	expectErrorStatus(t, h.doReq(t, h.tokenCashierA, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"250","site_id":%q,"payment":{"money_account_id":%q,"method":"cash","idempotency_key":"multi-k1"}}`,
		h.outCatID, h.siteA, h.siteACashID,
	)), http.StatusConflict, apierr.PaymentIdempotencyKeyConflict)
	var entriesAfterRollback int
	_ = h.db.QueryRow(`SELECT count(*) FROM expenses`).Scan(&entriesAfterRollback)
	if entriesAfterRollback != entriesBeforeRollback {
		t.Fatalf("entry count changed on immediate payment failure: %d -> %d", entriesBeforeRollback, entriesAfterRollback)
	}
	cashEntry := decodeJSONBody[Entry](t, h.doReq(t, h.tokenCashierA, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"250","title":"خرید فوری","occurred_at":"2026-11-23T09:00:00Z","site_id":%q,"payment":{"money_account_id":%q,"method":"cash","reference":"IMM-1"}}`,
		h.outCatID, h.siteA, h.siteACashID,
	)), http.StatusCreated)
	if cashEntry.PaymentStatus != "paid" || cashEntry.AmountPaidUnits != "2500" || cashEntry.AmountRemainingUnits != "0" || len(cashEntry.Payments) != 1 {
		t.Fatalf("cashier immediate payment entry = %+v", cashEntry)
	}
	if !cashEntry.Payments[0].PaidAt.Equal(cashEntry.OccurredAt) || cashEntry.Payments[0].AllocatedMinorUnits != "2500" || cashEntry.Payments[0].PaymentTotalMinorUnits != "2500" {
		t.Fatalf("cashier immediate payment details = %+v", cashEntry.Payments[0])
	}

	// 10. Voiding rules:
	expectErrorStatus(t, h.doReq(t, h.tokenCashierA, http.MethodPost, "/api/v1/payments/"+cashEntry.Payments[0].ID+"/void", `{"reason":"cashier test"}`), http.StatusForbidden, apierr.Forbidden)
	expectErrorStatus(t, h.doReq(t, h.tokenCashierA, http.MethodPost, "/api/v1/expenses/"+cashEntry.ID+"/payments/"+cashEntry.Payments[0].ID+"/void", `{"reason":"cashier test"}`), http.StatusForbidden, apierr.Forbidden)
	pSiteB := decodeJSONBody[FinancePayment](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"500","method":"card_to_card","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"500"}]}`,
		h.orgBankID, h.partyA, eSiteB.ID,
	)), http.StatusCreated)
	expectErrorStatus(t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments/"+pSiteB.ID+"/void", `{"reason":"wrong site"}`), http.StatusForbidden, apierr.Forbidden)

	voided := decodeJSONBody[FinancePayment](t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments/"+pMulti.ID+"/void", `{"reason":"اشتباه در ثبت"}`), http.StatusOK)
	if voided.VoidedAt == nil || voided.VoidReason == nil || *voided.VoidReason != "اشتباه در ثبت" {
		t.Fatalf("voided = %+v", voided)
	}
	expectErrorStatus(t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments/"+pMulti.ID+"/void", `{"reason":"second void"}`), http.StatusConflict, apierr.PaymentAlreadyVoided)
	expectErrorStatus(t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments/"+pMulti.ID+"/allocations", fmt.Sprintf(
		`{"allocations":[{"entry_id":%q,"amount":"100"}]}`, e1.ID,
	)), http.StatusConflict, apierr.PaymentAlreadyVoided)
	e1AfterVoid := decodeJSONBody[Entry](t, h.doReq(t, h.tokenSiteAMgr, http.MethodGet, "/api/v1/entries/"+e1.ID, ""), http.StatusOK)
	if e1AfterVoid.PaymentStatus != "unpaid" || e1AfterVoid.AmountPaidUnits != "0" {
		t.Fatalf("e1 after void = status:%s paid:%s", e1AfterVoid.PaymentStatus, e1AfterVoid.AmountPaidUnits)
	}
	withVoided := decodeJSONBody[pagination.Result[FinancePayment]](t, h.doReq(t, h.tokenSiteAMgr, http.MethodGet, "/api/v1/payments?include_voided=true", ""), http.StatusOK)
	if !slices.ContainsFunc(withVoided.Items, func(p FinancePayment) bool { return p.ID == pMulti.ID && p.VoidedAt != nil }) {
		t.Fatalf("include_voided=true missed voided payment %s", pMulti.ID)
	}

	// 11. Legacy method mapping round-trip on POST /expenses/:id/payments.
	legCard := decodeJSONBody[Payment](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/expenses/"+e1.ID+"/payments", `{"amount":"100","method":"card"}`), http.StatusCreated)
	legTrx := decodeJSONBody[Payment](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/expenses/"+e1.ID+"/payments", `{"amount":"100","method":"transfer"}`), http.StatusCreated)
	if legCard.Method != "card" || legTrx.Method != "transfer" {
		t.Fatalf("legacy mapped response methods = %q, %q", legCard.Method, legTrx.Method)
	}
	var dbCardMethod, dbTrxMethod string
	_ = h.db.QueryRow(`SELECT method FROM expenses.payments WHERE id=$1`, legCard.ID).Scan(&dbCardMethod)
	_ = h.db.QueryRow(`SELECT method FROM expenses.payments WHERE id=$1`, legTrx.ID).Scan(&dbTrxMethod)
	if dbCardMethod != "card_to_card" || dbTrxMethod != "bank_transfer" {
		t.Fatalf("stored closed methods = %q, %q, want card_to_card, bank_transfer", dbCardMethod, dbTrxMethod)
	}
}

func TestMoneyAccountDerivedBalancesEndToEnd(t *testing.T) {
	h := newPaymentsTestHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	_ = decodeJSONBody[Entry](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/transfers", fmt.Sprintf(
		`{"money_account_id":%q,"to_money_account_id":%q,"amount":"1000","occurred_at":"2026-11-01T10:00:00Z"}`,
		h.orgBankID, h.siteACashID,
	)), http.StatusCreated)

	_ = decodeJSONBody[FinancePayment](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"300","method":"cash","counterparty_party_id":%q}`,
		h.siteACashID, h.partyA,
	)), http.StatusCreated)
	_ = decodeJSONBody[FinancePayment](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":%q,"amount":"250","method":"card_on_pos","counterparty_party_id":%q}`,
		h.siteACashID, h.partyA,
	)), http.StatusCreated)
	toVoid := decodeJSONBody[FinancePayment](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"400","method":"cash","counterparty_party_id":%q}`,
		h.siteACashID, h.partyA,
	)), http.StatusCreated)
	_ = decodeJSONBody[FinancePayment](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments/"+toVoid.ID+"/void", `{"reason":"reversed"}`), http.StatusOK)

	_ = decodeJSONBody[FinancePayment](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"100","method":"bank_transfer","counterparty_party_id":%q}`,
		h.orgBankID, h.partyA,
	)), http.StatusCreated)

	noAccEntry := decodeJSONBody[Entry](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"200","site_id":%q}`,
		h.outCatID, h.siteA,
	)), http.StatusCreated)
	if _, err := h.store.RecordPayment(ctx, PaymentRecord{
		ExpenseID: noAccEntry.ID, EnteredAmount: "200", AmountMinorUnits: "2000",
		Method: "cash", PaidAt: time.Now().UTC(), ActorSubject: "fp-admin",
	}); err != nil {
		t.Fatalf("record nil-account legacy payment: %v", err)
	}

	detail := decodeJSONBody[MoneyAccount](t, h.doReq(t, h.tokenAdmin, http.MethodGet, "/api/v1/money-accounts/"+h.siteACashID.String(), ""), http.StatusOK)
	if detail.BalanceMinorUnits != 9500 {
		t.Fatalf("siteACash balance_minor_units = %d, want 9500", detail.BalanceMinorUnits)
	}
	orgDetail := decodeJSONBody[MoneyAccount](t, h.doReq(t, h.tokenAdmin, http.MethodGet, "/api/v1/money-accounts/"+h.orgBankID.String(), ""), http.StatusOK)
	if orgDetail.BalanceMinorUnits != -11000 {
		t.Fatalf("orgBank balance_minor_units = %d, want -11000", orgDetail.BalanceMinorUnits)
	}

	list := decodeJSONBody[[]MoneyAccount](t, h.doReq(t, h.tokenAdmin, http.MethodGet, "/api/v1/money-accounts", ""), http.StatusOK)
	found := map[string]int64{}
	for _, acc := range list {
		found[acc.ID] = acc.BalanceMinorUnits
	}
	if found[h.siteACashID.String()] != 9500 || found[h.orgBankID.String()] != -11000 || found[h.siteBCashID.String()] != 0 {
		t.Fatalf("list balances = %+v", found)
	}
}

func TestLegacyAndInitialPaymentPeriodChecks(t *testing.T) {
	h := newPaymentsTestHarness(t)
	h.periods.closedBefore = time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)

	openAt := "2026-11-20T10:00:00Z"
	closedAt := "2026-11-10T10:00:00Z"

	// 1. Entry created in open period cannot receive a legacy payment dated in a closed period.
	entry := decodeJSONBody[Entry](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"500","occurred_at":%q,"site_id":%q}`,
		h.outCatID, openAt, h.siteA,
	)), http.StatusCreated)
	expectErrorStatus(t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/expenses/"+entry.ID+"/payments", fmt.Sprintf(
		`{"amount":"200","method":"cash","paid_at":%q}`, closedAt,
	)), http.StatusForbidden, apierr.PeriodClosed)

	// 2. Legacy expense create in open period with initial payment dated in a closed period is refused.
	form := url.Values{
		"category_id":    {h.outCatID.String()},
		"amount":         {"300"},
		"purchase_at":    {openAt},
		"site_id":        {h.siteA.String()},
		"account_id":     {h.orgBankID.String()},
		"paid_amount":    {"300"},
		"payment_method": {"cash"},
		"paid_at":        {closedAt},
	}
	legacyReq := httptest.NewRequest(http.MethodPost, "/api/v1/expenses", strings.NewReader(form.Encode()))
	legacyReq.Header.Set("Authorization", "Bearer "+h.tokenAdmin)
	legacyReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	legacyRes, err := h.app.Test(legacyReq)
	if err != nil {
		t.Fatal(err)
	}
	expectErrorStatus(t, legacyRes, http.StatusForbidden, apierr.PeriodClosed)

	// 3. Draft posted in open period with initial payment dated in a closed period is refused.
	draft := decodeJSONBody[ExpenseDraft](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/expenses/drafts", fmt.Sprintf(
		`{"title":"closed-pay draft","category_id":%q,"amount":"400","purchase_at":%q,"site_id":%q,"account_id":%q,"paid_amount":"400","payment_method":"cash","paid_at":%q}`,
		h.outCatID, openAt, h.siteA, h.orgBankID, closedAt,
	)), http.StatusCreated)
	expectErrorStatus(t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/post", `{}`), http.StatusForbidden, apierr.PeriodClosed)
}
