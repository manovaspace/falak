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
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type chequesHarness struct {
	db             *sql.DB
	app            *fiber.App
	store          *PostgresStore
	siteA          uuid.UUID
	siteB          uuid.UUID
	orgB           uuid.UUID
	orgBankID      uuid.UUID
	siteABankID    uuid.UUID
	siteBBankID    uuid.UUID
	orgBBankID     uuid.UUID
	partyDrawerID  uuid.UUID
	partyPayeeID   uuid.UUID
	orgBPartyID    uuid.UUID
	tokens         map[string]string
	orgBAdminToken string
	signingKey     *rsa.PrivateKey
}

func setupChequesHarness(t *testing.T) *chequesHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("sync system roles: %v", err)
	}

	orgB := uuid.MustParse("00000000-0000-4000-8000-000000000098")
	if _, err := db.Exec(`INSERT INTO provisioning.orgs (org_id, source, name, slug) VALUES ($1, 'test', 'Org B', 'org-b') ON CONFLICT (org_id) DO NOTHING`, orgB); err != nil {
		t.Fatalf("seed org B: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, orgB); err != nil {
		t.Fatalf("sync org B system roles: %v", err)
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
	if _, err := siteStore.CreateSite(orgBCtx, structure.CreateSiteInput{Name: "مرکز سازمان ب", Type: structure.SiteBranch}); err != nil {
		t.Fatalf("create org B site: %v", err)
	}

	partyStore := parties.NewPostgresStore(db).WithSites(testStructureSiteReader{store: siteStore})
	drawer, err := partyStore.CreateParty(orgACtx, parties.CreatePartyInput{
		Kind: parties.KindPerson, DisplayName: "مشتری نمونه", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	payee, err := partyStore.CreateParty(orgACtx, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده بهار", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	orgBParty, err := partyStore.CreateParty(orgBCtx, parties.CreatePartyInput{
		Kind: parties.KindPerson, DisplayName: "طرف حساب ب", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	store := newTestExpenseStore(db).WithPartySync(partyStore).WithPartyReader(testPartyPort{store: partyStore})
	orgBank, err := store.InsertMoneyAccount(orgACtx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب اصلی سازمان", Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	siteABank, err := store.InsertMoneyAccount(orgACtx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب شعبه اول", SiteID: &siteA.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	siteBBank, err := store.InsertMoneyAccount(orgACtx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب شعبه دوم", SiteID: &siteB.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	orgBBank, err := store.InsertMoneyAccount(orgBCtx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب سازمان ب", Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	accessStore := identity.NewPostgresAccessStore(db)
	for _, customRole := range []identity.RoleDefinition{
		{
			Key:         "cheque_reader",
			Name:        "Cheque Reader",
			Permissions: []authorization.Permission{identity.PermFinanceChequesRead},
		},
		{
			Key:         "cheque_writer",
			Name:        "Cheque Writer",
			Permissions: []authorization.Permission{identity.PermFinanceChequesWrite},
		},
	} {
		if err := accessStore.CreateRoleDefinition(orgACtx, customRole, "setup"); err != nil {
			t.Fatalf("create custom role %s: %v", customRole.Key, err)
		}
	}

	for _, assign := range []struct {
		orgID                        uuid.UUID
		subject, role, scopeType, id string
		displayName                  string
	}{
		{testutil.OrgID, "chq-admin", "admin", "", "", "مدیر کل"},
		{testutil.OrgID, "chq-accountant", "accountant", "", "", "حسابدار"},
		{testutil.OrgID, "chq-site-a-mgr", "site_manager", "site", siteA.ID.String(), "مدیر شعبه یک"},
		{testutil.OrgID, "chq-site-a-reader", "cheque_reader", "site", siteA.ID.String(), "ناظر شعبه یک"},
		{testutil.OrgID, "chq-site-a-writer", "cheque_writer", "site", siteA.ID.String(), "ثبت‌کننده شعبه یک"},
		{testutil.OrgID, "chq-cashier", "cashier", "site", siteA.ID.String(), "صندوق‌دار"},
		{orgB, "chq-orgb-admin", "admin", "", "", "مدیر سازمان ب"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`,
			assign.orgID, assign.subject, assign.role, assign.scopeType, assign.id); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO identity.access_subjects(org_id,subject_id,display_name) VALUES($1,$2,$3) ON CONFLICT (org_id, subject_id) DO UPDATE SET display_name=EXCLUDED.display_name`,
			assign.orgID, assign.subject, assign.displayName); err != nil {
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

	tokens := make(map[string]string)
	for _, sub := range []string{"chq-admin", "chq-accountant", "chq-site-a-mgr", "chq-site-a-reader", "chq-site-a-writer", "chq-cashier"} {
		tok, signErr := orbittoken.SignAccessTokenWithOrg(key, "test-key", sub, testutil.OrgID.String(), time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		tokens[sub] = tok
	}
	orgBTok, err := orbittoken.SignAccessTokenWithOrg(key, "test-key", "chq-orgb-admin", orgB.String(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	return &chequesHarness{
		db:             db,
		app:            app,
		store:          store,
		siteA:          siteA.ID,
		siteB:          siteB.ID,
		orgB:           orgB,
		orgBankID:      uuid.MustParse(orgBank.ID),
		siteABankID:    uuid.MustParse(siteABank.ID),
		siteBBankID:    uuid.MustParse(siteBBank.ID),
		orgBBankID:     uuid.MustParse(orgBBank.ID),
		partyDrawerID:  drawer.ID,
		partyPayeeID:   payee.ID,
		orgBPartyID:    orgBParty.ID,
		tokens:         tokens,
		orgBAdminToken: orgBTok,
		signingKey:     key,
	}
}

func (h *chequesHarness) reqWithToken(t *testing.T, token, method, path, body string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := h.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func (h *chequesHarness) req(t *testing.T, who, method, path, body string) *http.Response {
	t.Helper()
	return h.reqWithToken(t, h.tokens[who], method, path, body)
}

func decodeChequeJSON[T any](t *testing.T, res *http.Response, wantStatus int) T {
	t.Helper()
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != wantStatus {
		t.Fatalf("status = %d, want %d, body = %s", res.StatusCode, wantStatus, raw)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal %s: %v", raw, err)
	}
	return out
}

func TestChequeRegisterLifecycleEventsAndValidation(t *testing.T) {
	h := setupChequesHarness(t)

	// 1. due_date before issue_date returns 400 cheque_invalid_dates.
	badDatesRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"1001","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-10","due_date":"2026-12-09"}`,
		h.siteABankID, h.partyPayeeID,
	))
	requireAPIError(t, badDatesRes, http.StatusBadRequest, apierr.ChequeInvalidDates)

	// 2. Non-payment purpose is refused with 400 cheque_invalid_purpose.
	badPurposeRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","purpose":"guarantee","serial":"1001","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-10","due_date":"2026-12-20"}`,
		h.siteABankID,
	))
	requireAPIError(t, badPurposeRes, http.StatusBadRequest, apierr.ChequeInvalidPurpose)

	// 3. Invalid Sayad ID is refused with 400 cheque_invalid_sayad_id.
	badSayadRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"12345","serial":"1001","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-10","due_date":"2026-12-20"}`,
		h.siteABankID,
	))
	requireAPIError(t, badSayadRes, http.StatusBadRequest, apierr.ChequeInvalidSayadID)

	// 4. Create issued cheque WITHOUT sayad_id -> starts in drafted, 1 event row ('created').
	createIssuedRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"A-1001","bank_code":"SAMAN","branch":"ونک","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":25000000,"issue_date":"2026-12-01","due_date":"2026-12-15","occurred_at":"2026-12-01T10:00:00Z","note":"خرید مرغ"}`,
		h.siteABankID, h.partyPayeeID,
	))
	issued := decodeChequeJSON[Cheque](t, createIssuedRes, http.StatusCreated)
	if issued.Status != ChequeStatusDrafted || issued.Purpose != ChequePurposePayment || issued.SayadID != nil {
		t.Fatalf("created issued cheque = %+v", issued)
	}
	if issued.SiteID == nil || *issued.SiteID != h.siteA.String() {
		t.Fatalf("issued cheque site_id = %v, want %s", issued.SiteID, h.siteA)
	}
	if issued.PayeePartyName == nil || *issued.PayeePartyName != "تامین‌کننده بهار" {
		t.Fatalf("issued payee_party_name = %v", issued.PayeePartyName)
	}

	// 5. Register without sayad_id is refused with 400 cheque_sayad_id_required and writes zero events.
	var eventCountBefore int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.cheque_events WHERE cheque_id = $1`, issued.ID).Scan(&eventCountBefore); err != nil {
		t.Fatal(err)
	}
	if eventCountBefore != 1 {
		t.Fatalf("initial event count = %d, want 1", eventCountBefore)
	}
	regNoSayadRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"register","occurred_at":"2026-12-01T11:00:00Z"}`)
	requireAPIError(t, regNoSayadRes, http.StatusBadRequest, apierr.ChequeSayadIDRequired)

	// 6. Deliver from drafted (skipping register) is refused with 409 cheque_invalid_transition and writes zero events.
	badDeliverRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"deliver","occurred_at":"2026-12-01T11:00:00Z"}`)
	requireAPIError(t, badDeliverRes, http.StatusConflict, apierr.ChequeInvalidTransition)

	var eventCountAfterRefusal int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.cheque_events WHERE cheque_id = $1`, issued.ID).Scan(&eventCountAfterRefusal); err != nil {
		t.Fatal(err)
	}
	if eventCountAfterRefusal != 1 {
		t.Fatalf("event count after refused transitions = %d, want 1", eventCountAfterRefusal)
	}

	// 7. Register with 16-digit sayad_id succeeds and sets sayad_registered_at.
	sayad1 := "1111222233334444"
	regRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions", fmt.Sprintf(
		`{"kind":"register","sayad_id":%q,"occurred_at":"2026-12-01T11:30:00Z"}`, sayad1,
	))
	issued = decodeChequeJSON[Cheque](t, regRes, http.StatusOK)
	if issued.Status != ChequeStatusRegistered || issued.SayadID == nil || *issued.SayadID != sayad1 || issued.SayadRegisteredAt == nil {
		t.Fatalf("registered issued = %+v", issued)
	}

	// 8. Duplicate sayad_id in same org (on create AND on transition) returns 409 cheque_duplicate_sayad_id.
	dupCreateRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":%q,"serial":"R-2001","bank_code":"MELLAT","money_account_id":%q,"drawer_party_id":%q,"amount_minor_units":10000000,"issue_date":"2026-12-02","due_date":"2026-12-18"}`,
		sayad1, h.siteABankID, h.partyDrawerID,
	))
	requireAPIError(t, dupCreateRes, http.StatusConflict, apierr.ChequeDuplicateSayadID)

	secondIssuedRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"A-1002","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":1000000,"issue_date":"2026-12-02","due_date":"2026-12-18"}`,
		h.siteABankID,
	))
	secondIssued := decodeChequeJSON[Cheque](t, secondIssuedRes, http.StatusCreated)
	dupRegRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+secondIssued.ID+"/transitions", fmt.Sprintf(
		`{"kind":"register","sayad_id":%q}`, sayad1,
	))
	requireAPIError(t, dupRegRes, http.StatusConflict, apierr.ChequeDuplicateSayadID)

	// 9. Same sayad_id in Org B is allowed (unique per organization).
	orgBCreateRes := h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":%q,"serial":"B-1001","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-02","due_date":"2026-12-20"}`,
		sayad1, h.orgBBankID,
	))
	_ = decodeChequeJSON[Cheque](t, orgBCreateRes, http.StatusCreated)

	// 10. Deliver -> Clear issued cheque; verify reverse_bounce is refused on endpoint with 409 and writes 0 events.
	deliverRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"deliver","occurred_at":"2026-12-01T12:00:00Z"}`)
	issued = decodeChequeJSON[Cheque](t, deliverRes, http.StatusOK)
	if issued.Status != ChequeStatusDelivered {
		t.Fatalf("delivered status = %s", issued.Status)
	}

	clearRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"clear","occurred_at":"2026-12-15T10:00:00Z"}`)
	issued = decodeChequeJSON[Cheque](t, clearRes, http.StatusOK)
	if issued.Status != ChequeStatusCleared || issued.Version != 4 {
		t.Fatalf("cleared cheque = %+v", issued)
	}

	revEndpointRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"reverse_bounce","reason":"خطای بانکی"}`)
	requireAPIError(t, revEndpointRes, http.StatusConflict, apierr.ChequeInvalidTransition)

	// 11. Cancel requires reason; cancel secondIssued works with reason.
	cancelNoReason := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+secondIssued.ID+"/transitions", `{"kind":"cancel"}`)
	requireAPIError(t, cancelNoReason, http.StatusBadRequest, apierr.ReasonRequired)

	cancelOK := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+secondIssued.ID+"/transitions",
		`{"kind":"cancel","reason":"مفقودی برگ چک"}`)
	secondIssued = decodeChequeJSON[Cheque](t, cancelOK, http.StatusOK)
	if secondIssued.Status != ChequeStatusCancelled {
		t.Fatalf("cancelled status = %s", secondIssued.Status)
	}

	// 12. Verify events trail on issued cheque and append-only DB trigger.
	eventsRes := h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques/"+issued.ID+"/events", "")
	eventsWrap := decodeChequeJSON[struct {
		Items []ChequeEvent `json:"items"`
	}](t, eventsRes, http.StatusOK)
	if len(eventsWrap.Items) != 4 {
		t.Fatalf("issued events count = %d, want 4", len(eventsWrap.Items))
	}
	wantKinds := []ChequeEventKind{ChequeEventCreated, ChequeEventRegister, ChequeEventDeliver, ChequeEventClear}
	for i, wantKind := range wantKinds {
		if eventsWrap.Items[i].Kind != wantKind {
			t.Fatalf("event[%d].Kind = %s, want %s", i, eventsWrap.Items[i].Kind, wantKind)
		}
		if eventsWrap.Items[i].ActorName != "مدیر کل" {
			t.Fatalf("event[%d].ActorName = %q, want مدیر کل", i, eventsWrap.Items[i].ActorName)
		}
	}

	if _, err := h.db.Exec(`UPDATE expenses.cheque_events SET note = 'tamper' WHERE cheque_id = $1`, issued.ID); err == nil {
		t.Fatal("expected append-only trigger to reject UPDATE on expenses.cheque_events")
	}
	if _, err := h.db.Exec(`DELETE FROM expenses.cheque_events WHERE cheque_id = $1`, issued.ID); err == nil {
		t.Fatal("expected append-only trigger to reject DELETE on expenses.cheque_events")
	}

	// 13. Received cheque lifecycle: received -> confirmed -> deposited (with account) -> bounced -> returned; also filters!
	sayadRec := "5555666677778888"
	createRecRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":%q,"serial":"R-3001","bank_code":"MELLI","drawer_party_id":%q,"amount_minor_units":40000000,"issue_date":"2026-12-03","due_date":"2026-12-25"}`,
		sayadRec, h.partyDrawerID,
	))
	rec := decodeChequeJSON[Cheque](t, createRecRes, http.StatusCreated)
	if rec.Status != ChequeStatusReceived || rec.SayadConfirmedAt != nil {
		t.Fatalf("created received cheque = %+v", rec)
	}

	confirmRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+rec.ID+"/transitions",
		`{"kind":"confirm","occurred_at":"2026-12-03T14:00:00Z"}`)
	rec = decodeChequeJSON[Cheque](t, confirmRes, http.StatusOK)
	if rec.Status != ChequeStatusConfirmed || rec.SayadConfirmedAt == nil {
		t.Fatalf("confirmed received cheque = %+v", rec)
	}

	depositRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+rec.ID+"/transitions", fmt.Sprintf(
		`{"kind":"deposit","money_account_id":%q,"occurred_at":"2026-12-25T08:00:00Z"}`, h.orgBankID,
	))
	rec = decodeChequeJSON[Cheque](t, depositRes, http.StatusOK)
	if rec.Status != ChequeStatusDeposited || rec.MoneyAccountID == nil || *rec.MoneyAccountID != h.orgBankID.String() {
		t.Fatalf("deposited received cheque = %+v", rec)
	}

	bounceRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+rec.ID+"/transitions",
		`{"kind":"bounce","reason":"دستور عدم پرداخت","occurred_at":"2026-12-25T15:00:00Z"}`)
	rec = decodeChequeJSON[Cheque](t, bounceRes, http.StatusOK)
	if rec.Status != ChequeStatusBounced {
		t.Fatalf("bounced status = %s", rec.Status)
	}

	returnRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+rec.ID+"/transitions",
		`{"kind":"return","reason":"عودت به مشتری جهت تعویض","occurred_at":"2026-12-26T09:00:00Z"}`)
	rec = decodeChequeJSON[Cheque](t, returnRes, http.StatusOK)
	if rec.Status != ChequeStatusReturned {
		t.Fatalf("returned status = %s", rec.Status)
	}

	// List filters: direction, status, money_account_id, due_from, due_to.
	listFiltered := h.req(t, "chq-admin", http.MethodGet, fmt.Sprintf(
		"/api/v1/cheques?direction=received&status=returned&money_account_id=%s&due_from=2026-12-20&due_to=2026-12-30",
		h.orgBankID,
	), "")
	page := decodeChequeJSON[pagination.Result[Cheque]](t, listFiltered, http.StatusOK)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != rec.ID {
		t.Fatalf("filtered list = %+v, want only %s", page, rec.ID)
	}
}

func TestChequesCrossOrgIsolationAndSiteScopeContract(t *testing.T) {
	h := setupChequesHarness(t)

	// Create cheques in Org A: Site A, Site B, and Org-level (no site).
	createCheque := func(who string, body string) Cheque {
		res := h.req(t, who, http.MethodPost, "/api/v1/cheques", body)
		return decodeChequeJSON[Cheque](t, res, http.StatusCreated)
	}

	chSiteA := createCheque("chq-admin", fmt.Sprintf(
		`{"direction":"issued","serial":"SA-1","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":2000000,"issue_date":"2026-12-01","due_date":"2026-12-10"}`,
		h.siteABankID,
	))
	chSiteB := createCheque("chq-admin", fmt.Sprintf(
		`{"direction":"issued","serial":"SB-1","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":3000000,"issue_date":"2026-12-01","due_date":"2026-12-11"}`,
		h.siteBBankID,
	))
	chOrgLevel := createCheque("chq-admin", fmt.Sprintf(
		`{"direction":"issued","serial":"ORG-1","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":4000000,"issue_date":"2026-12-01","due_date":"2026-12-12"}`,
		h.orgBankID,
	))
	chNoAccount := createCheque("chq-admin",
		`{"direction":"received","serial":"NOACC-1","bank_code":"MELLI","amount_minor_units":5000000,"issue_date":"2026-12-01","due_date":"2026-12-13"}`,
	)

	// Cross-org isolation: Org B cannot list, get, transition, or read events of Org A's cheques,
	// nor reference Org A's money account or party.
	orgBList := h.reqWithToken(t, h.orgBAdminToken, http.MethodGet, "/api/v1/cheques", "")
	orgBPage := decodeChequeJSON[pagination.Result[Cheque]](t, orgBList, http.StatusOK)
	if orgBPage.Total != 0 || len(orgBPage.Items) != 0 {
		t.Fatalf("org B saw org A cheques: %+v", orgBPage.Items)
	}
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodGet, "/api/v1/cheques/"+chSiteA.ID, ""), http.StatusNotFound, apierr.ChequeNotFound)
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodGet, "/api/v1/cheques/"+chSiteA.ID+"/events", ""), http.StatusNotFound, apierr.ChequeNotFound)
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/cheques/"+chSiteA.ID+"/transitions",
		`{"kind":"cancel","reason":"cross org"}`), http.StatusNotFound, apierr.ChequeNotFound)

	// Org B cannot attach Org A's money_account_id or party_id.
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"X-1","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":100000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID,
	)), http.StatusNotFound, apierr.MoneyAccountNotFound)
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"X-2","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":100000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.orgBBankID, h.partyPayeeID,
	)), http.StatusNotFound, apierr.PartyNotFound)

	// Site-scope contract: Site A manager sees ONLY Site A cheques (never Site B or org-level/no-account cheques).
	siteAMgrList := h.req(t, "chq-site-a-mgr", http.MethodGet, "/api/v1/cheques", "")
	siteAPage := decodeChequeJSON[pagination.Result[Cheque]](t, siteAMgrList, http.StatusOK)
	if siteAPage.Total != 1 || len(siteAPage.Items) != 1 || siteAPage.Items[0].ID != chSiteA.ID {
		t.Fatalf("site A manager list = %+v, want only %s", siteAPage.Items, chSiteA.ID)
	}

	// Site A manager is denied (403) on Site B, org-level, and no-account cheques for get/events/transitions/create.
	for _, forbiddenID := range []string{chSiteB.ID, chOrgLevel.ID, chNoAccount.ID} {
		requireAPIError(t, h.req(t, "chq-site-a-mgr", http.MethodGet, "/api/v1/cheques/"+forbiddenID, ""), http.StatusForbidden, apierr.Forbidden)
		requireAPIError(t, h.req(t, "chq-site-a-mgr", http.MethodGet, "/api/v1/cheques/"+forbiddenID+"/events", ""), http.StatusForbidden, apierr.Forbidden)
		requireAPIError(t, h.req(t, "chq-site-a-mgr", http.MethodPost, "/api/v1/cheques/"+forbiddenID+"/transitions",
			`{"kind":"cancel","reason":"wrong site"}`), http.StatusForbidden, apierr.Forbidden)
	}
	requireAPIError(t, h.req(t, "chq-site-a-mgr", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"SB-2","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":100000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteBBankID,
	)), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-site-a-mgr", http.MethodPost, "/api/v1/cheques",
		`{"direction":"received","serial":"NOACC-2","bank_code":"MELLI","amount_minor_units":100000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
	), http.StatusForbidden, apierr.Forbidden)

	// Site A manager CAN create and transition a Site A cheque.
	chSiteA2 := createCheque("chq-site-a-mgr", fmt.Sprintf(
		`{"direction":"issued","serial":"SA-2","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":2500000,"issue_date":"2026-12-01","due_date":"2026-12-10"}`,
		h.siteABankID,
	))
	_ = decodeChequeJSON[Cheque](t, h.req(t, "chq-site-a-mgr", http.MethodPost, "/api/v1/cheques/"+chSiteA2.ID+"/transitions",
		`{"kind":"register","sayad_id":"9999888877776666"}`), http.StatusOK)

	// Permission boundaries:
	// - cashier has no cheque permissions -> 403 on all cheque endpoints.
	requireAPIError(t, h.req(t, "chq-cashier", http.MethodGet, "/api/v1/cheques", ""), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-cashier", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"C-1","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":100000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID,
	)), http.StatusForbidden, apierr.Forbidden)

	// - reader can read Site A cheques (including via implies? no, direct read) and is denied create/transition.
	_ = decodeChequeJSON[Cheque](t, h.req(t, "chq-site-a-reader", http.MethodGet, "/api/v1/cheques/"+chSiteA2.ID, ""), http.StatusOK)
	requireAPIError(t, h.req(t, "chq-site-a-reader", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"R-1","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":100000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID,
	)), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-site-a-reader", http.MethodPost, "/api/v1/cheques/"+chSiteA2.ID+"/transitions",
		`{"kind":"deliver"}`), http.StatusForbidden, apierr.Forbidden)

	// - writer can read (implied by finance.cheques.write) and deliver, but cannot cancel or settle (clear/bounce).
	_ = decodeChequeJSON[Cheque](t, h.req(t, "chq-site-a-writer", http.MethodGet, "/api/v1/cheques/"+chSiteA2.ID, ""), http.StatusOK)
	requireAPIError(t, h.req(t, "chq-site-a-writer", http.MethodPost, "/api/v1/cheques/"+chSiteA2.ID+"/transitions",
		`{"kind":"cancel","reason":"no cancel perm"}`), http.StatusForbidden, apierr.Forbidden)
	_ = decodeChequeJSON[Cheque](t, h.req(t, "chq-site-a-writer", http.MethodPost, "/api/v1/cheques/"+chSiteA2.ID+"/transitions",
		`{"kind":"deliver"}`), http.StatusOK)
	requireAPIError(t, h.req(t, "chq-site-a-writer", http.MethodPost, "/api/v1/cheques/"+chSiteA2.ID+"/transitions",
		`{"kind":"clear"}`), http.StatusForbidden, apierr.Forbidden)
}
