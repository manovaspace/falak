package expenses

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type chequeBounceHarness struct {
	db               *sql.DB
	app              *fiber.App
	store            *PostgresStore
	discrepancyStore *discrepancies.PostgresStore
	authorizer       authorization.Authorizer
	objects          *memoryObjectStore
	siteA            uuid.UUID
	siteB            uuid.UUID
	orgB             uuid.UUID
	outCatID         uuid.UUID
	inCatID          uuid.UUID
	supplierID       uuid.UUID
	customerID       uuid.UUID
	orgBPartyID      uuid.UUID
	siteABankID      uuid.UUID
	siteBBankID      uuid.UUID
	orgBBankID       uuid.UUID
	tokens           map[string]string
	orgBAdminToken   string
}

func setupChequeBounceHarness(t *testing.T) *chequeBounceHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("sync org A roles: %v", err)
	}

	orgB := uuid.MustParse("00000000-0000-4000-8000-000000000096")
	if _, err := db.Exec(`INSERT INTO provisioning.orgs (org_id, source, name, slug) VALUES ($1, 'test', 'Org B', 'org-b-bounce') ON CONFLICT (org_id) DO NOTHING`, orgB); err != nil {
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
	siteB, err := siteStore.CreateSite(orgACtx, structure.CreateSiteInput{Name: "شعبه غرب", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("create site B: %v", err)
	}
	if _, err := siteStore.CreateSite(orgBCtx, structure.CreateSiteInput{Name: "مرکز سازمان ب", Type: structure.SiteBranch}); err != nil {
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
		Kind: parties.KindOrganization, DisplayName: "طرف حساب ب", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	discStore := discrepancies.NewPostgresStore(db)
	store := newTestExpenseStore(db).
		WithPartySync(partyStore).
		WithPartyReader(testPartyPort{store: partyStore}).
		WithDiscrepancies(testDiscrepancyAdapter{port: discrepancies.NewPort(discStore)})

	siteABank, err := store.InsertMoneyAccount(orgACtx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب بانک الف", SiteID: &siteA.ID, Currency: "IRR", ActorSubject: "setup",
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
		Kind: KindBankAccount, Label: "حساب سازمان ب", Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	outNature := NatureOperating
	outCat, err := store.InsertExpenseCategory(orgACtx, ExpenseCategoryInsert{
		ID: uuid.NewString(), Nature: &outNature, Slug: "bounce-out", NameFA: "خرید", NameEN: "Purchases", Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	inNature := NatureSales
	inCat, err := store.InsertExpenseCategory(orgACtx, ExpenseCategoryInsert{
		ID: uuid.NewString(), Nature: &inNature, Slug: "bounce-in", NameFA: "فروش", NameEN: "Sales", Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	accessStore := identity.NewPostgresAccessStore(db)
	if err := accessStore.CreateRoleDefinition(orgACtx, identity.RoleDefinition{
		Key:         "cheque_writer",
		Name:        "Cheque Writer",
		Permissions: []authorization.Permission{identity.PermFinanceChequesWrite},
	}, "setup"); err != nil {
		t.Fatalf("create custom role cheque_writer: %v", err)
	}

	for _, assign := range []struct {
		org            uuid.UUID
		subject, role  string
		scopeType, sid string
	}{
		{testutil.OrgID, "cb-owner", string(identity.RoleOwner), "", ""},
		{testutil.OrgID, "cb-admin", string(identity.RoleAdmin), "", ""},
		{testutil.OrgID, "cb-developer", string(identity.RoleDeveloper), "", ""},
		{testutil.OrgID, "cb-accountant", string(identity.RoleAccountant), "", ""},
		{testutil.OrgID, "cb-site-a-mgr", string(identity.RoleSiteManager), "site", siteA.ID.String()},
		{testutil.OrgID, "cb-site-a-writer", "cheque_writer", "site", siteA.ID.String()},
		{testutil.OrgID, "cb-cashier", string(identity.RoleCashier), "site", siteA.ID.String()},
		{orgB, "cb-orgb-owner", string(identity.RoleOwner), "", ""},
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

	objects := &memoryObjectStore{objects: make(map[string][]byte)}
	app := newTestApp()
	Handler{
		Store:     store,
		Storage:   objects,
		Sites:     testStructureSiteReader{store: siteStore},
		Parties:   testPartyPort{store: partyStore},
		MaxUpload: 10 << 20,
		Auth:      auth,
	}.RegisterRoutes(app.Group("/api/v1"))

	sign := func(orgID uuid.UUID, subject string) string {
		tok, signErr := orbittoken.SignAccessTokenWithOrg(key, "test-key", subject, orgID.String(), time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		return tok
	}

	return &chequeBounceHarness{
		db:               db,
		app:              app,
		store:            store,
		discrepancyStore: discStore,
		authorizer:       authorizer,
		objects:          objects,
		siteA:            siteA.ID,
		siteB:            siteB.ID,
		orgB:             orgB,
		outCatID:         uuid.MustParse(outCat.ID),
		inCatID:          uuid.MustParse(inCat.ID),
		supplierID:       supplier.ID,
		customerID:       customer.ID,
		orgBPartyID:      orgBParty.ID,
		siteABankID:      uuid.MustParse(siteABank.ID),
		siteBBankID:      uuid.MustParse(siteBBank.ID),
		orgBBankID:       uuid.MustParse(orgBBank.ID),
		tokens: map[string]string{
			"cb-owner":         sign(testutil.OrgID, "cb-owner"),
			"cb-admin":         sign(testutil.OrgID, "cb-admin"),
			"cb-developer":     sign(testutil.OrgID, "cb-developer"),
			"cb-accountant":    sign(testutil.OrgID, "cb-accountant"),
			"cb-site-a-mgr":    sign(testutil.OrgID, "cb-site-a-mgr"),
			"cb-site-a-writer": sign(testutil.OrgID, "cb-site-a-writer"),
			"cb-cashier":       sign(testutil.OrgID, "cb-cashier"),
		},
		orgBAdminToken: sign(orgB, "cb-orgb-owner"),
	}
}

func (h *chequeBounceHarness) req(t *testing.T, token, method, path, body string) *http.Response {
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

func (h *chequeBounceHarness) uploadChequeAttachment(t *testing.T, token, chequeID, kind, caption, filename string, payload []byte) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filename))
	partHeader.Set("Content-Type", "application/pdf")
	part, err := mw.CreatePart(partHeader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(payload); err != nil {
		t.Fatal(err)
	}
	if kind != "" {
		_ = mw.WriteField("kind", kind)
	}
	if caption != "" {
		_ = mw.WriteField("caption", caption)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/cheques/"+chequeID+"/attachments", &buf)
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	res, err := h.app.Test(r, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestIssuedAndReceivedChequeBounceBankFeeDiscrepancyAndFollowUp(t *testing.T) {
	h := setupChequeBounceHarness(t)
	admin := h.tokens["cb-admin"]
	accountant := h.tokens["cb-accountant"]

	// Seed opening balance 50,000,000 minor units on siteABank.
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":%q,"amount":"5000000","method":"bank_transfer","counterparty_party_id":%q,"paid_at":"2026-12-01T08:00:00Z"}`,
		h.siteABankID, h.customerID,
	)), http.StatusCreated)

	// 1. Create supplier bill and pay by issued cheque (delivered).
	bill := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"2000000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"خرید مواد اولیه"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)

	issued := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"1111000011110001","serial":"BN-101","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":20000000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions", `{"kind":"register"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions", `{"kind":"deliver"}`), http.StatusOK)
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"2000000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"2000000"}]}`,
		h.siteABankID, issued.ID, h.supplierID, bill.ID,
	)), http.StatusCreated)

	// Upload non-payment certificate attachment to the issued cheque.
	certBytes := []byte("%PDF-1.4 non-payment certificate")
	certAtt := decodeChequeJSON[Attachment](t, h.uploadChequeAttachment(t, admin, issued.ID, "non_payment_certificate", "گواهی عدم پرداخت بانک", "cert.pdf", certBytes), http.StatusCreated)
	if certAtt.OwnerType != AttachmentOwnerCheque || certAtt.Kind != AttachmentKindNonPaymentCertificate {
		t.Fatalf("unexpected cheque attachment = %+v", certAtt)
	}
	dlRes := h.req(t, accountant, http.MethodGet, "/api/v1/cheques/"+issued.ID+"/attachments/"+certAtt.ID+"/file", "")
	if dlRes.StatusCode != http.StatusOK {
		t.Fatalf("download cert status = %d, want 200", dlRes.StatusCode)
	}
	gotBytes, _ := io.ReadAll(dlRes.Body)
	_ = dlRes.Body.Close()
	if !bytes.Equal(gotBytes, certBytes) {
		t.Fatalf("downloaded cert bytes mismatch")
	}

	// 2. Without a bank-fee category, bounce with bank_fee_minor_units is refused with 400 cheque_bank_fee_category_not_found and creates NO category.
	var catCountBefore int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.expense_categories WHERE org_id=$1`, testutil.OrgID).Scan(&catCountBefore); err != nil {
		t.Fatal(err)
	}
	noCatRes := h.req(t, accountant, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions", fmt.Sprintf(
		`{"kind":"bounce","reason":"کسری موجودی","bounce_date":"2026-12-02","non_payment_certificate_attachment_id":%q,"bank_fee_minor_units":50000}`,
		certAtt.ID,
	))
	requireAPIError(t, noCatRes, http.StatusBadRequest, apierr.ChequeBankFeeCategoryNotFound)
	var catCountAfter int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.expense_categories WHERE org_id=$1`, testutil.OrgID).Scan(&catCountAfter); err != nil {
		t.Fatal(err)
	}
	if catCountAfter != catCountBefore {
		t.Fatalf("category count changed from %d to %d; must not silently create category", catCountBefore, catCountAfter)
	}

	// Create the tenant's «کارمزد بانک» operating category; bounce now succeeds and creates fee entry + discrepancy.
	feeNature := NatureOperating
	feeCat, err := h.store.InsertExpenseCategory(tenancy.WithOrg(context.Background(), testutil.OrgID), ExpenseCategoryInsert{
		ID: uuid.NewString(), Nature: &feeNature, Slug: "bank-fee", NameFA: "کارمزد بانک", NameEN: "Bank Fee", Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	bounced := decodeChequeJSON[Cheque](t, h.req(t, accountant, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions", fmt.Sprintf(
		`{"kind":"bounce","reason":"کسری موجودی","bounce_date":"2026-12-02","occurred_at":"2026-12-02T14:00:00Z","non_payment_certificate_attachment_id":%q,"follow_up_note":"تماس با تامین‌کننده","follow_up_on":"2026-12-05","bank_fee_minor_units":50000}`,
		certAtt.ID,
	)), http.StatusOK)
	if bounced.Status != ChequeStatusBounced {
		t.Fatalf("bounced status = %s, want bounced", bounced.Status)
	}
	if bounced.BounceReason == nil || *bounced.BounceReason != "کسری موجودی" {
		t.Fatalf("bounce_reason = %v", bounced.BounceReason)
	}
	if bounced.BouncedOn == nil || *bounced.BouncedOn != "2026-12-02" {
		t.Fatalf("bounced_on = %v, want 2026-12-02", bounced.BouncedOn)
	}
	if bounced.NonPaymentCertificateAttachmentID == nil || *bounced.NonPaymentCertificateAttachmentID != certAtt.ID {
		t.Fatalf("certificate attachment id = %v, want %s", bounced.NonPaymentCertificateAttachmentID, certAtt.ID)
	}
	if bounced.FollowUpNote == nil || *bounced.FollowUpNote != "تماس با تامین‌کننده" || bounced.FollowUpOn == nil || *bounced.FollowUpOn != "2026-12-05" {
		t.Fatalf("follow-up fields = (%v, %v)", bounced.FollowUpNote, bounced.FollowUpOn)
	}
	if len(bounced.Attachments) != 1 || bounced.Attachments[0].ID != certAtt.ID {
		t.Fatalf("cheque.Attachments = %+v, want [%s]", bounced.Attachments, certAtt.ID)
	}
	if bounced.BankFeeEntryID == nil || bounced.DiscrepancyID == nil {
		t.Fatalf("expected BankFeeEntryID and DiscrepancyID to be populated, got (%v, %v)", bounced.BankFeeEntryID, bounced.DiscrepancyID)
	}

	// Verify bill reopened!
	billReopened := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+bill.ID, ""), http.StatusOK)
	if billReopened.AmountPaidUnits != "0" || billReopened.AmountRemainingUnits != "20000000" || billReopened.PaymentStatus != "unpaid" {
		t.Fatalf("bill after bounce = paid:%s remaining:%s status:%s", billReopened.AmountPaidUnits, billReopened.AmountRemainingUnits, billReopened.PaymentStatus)
	}

	// Verify bank fee entry is operating, linked to cheque, and reduced siteABank balance by 50,000.
	feeEntry := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+*bounced.BankFeeEntryID, ""), http.StatusOK)
	if feeEntry.CategoryID == nil || *feeEntry.CategoryID != feeCat.ID || feeEntry.AmountMinorUnits != "50000" || feeEntry.SourceType == nil || *feeEntry.SourceType != "cheque" || feeEntry.SourceID == nil || *feeEntry.SourceID != issued.ID {
		t.Fatalf("feeEntry = %+v", feeEntry)
	}
	accAfterFee := decodeChequeJSON[MoneyAccount](t, h.req(t, admin, http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if accAfterFee.BalanceMinorUnits != 49_950_000 {
		t.Fatalf("balance after bank fee = %d, want 49950000", accAfterFee.BalanceMinorUnits)
	}

	// Verify cheque_bounced discrepancy record (accountant role, open, source ref to finance:cheque, due_on=2026-12-05).
	disc, err := h.discrepancyStore.Get(tenancy.WithOrg(context.Background(), testutil.OrgID), uuid.MustParse(*bounced.DiscrepancyID))
	if err != nil {
		t.Fatalf("load discrepancy: %v", err)
	}
	if disc.Kind != discrepancies.KindChequeBounced || disc.Status != discrepancies.StatusOpen || disc.AssignedRole != "accountant" {
		t.Fatalf("discrepancy = %+v", disc)
	}
	if disc.DueOn == nil || *disc.DueOn != "2026-12-05" || len(disc.SourceRefs) != 1 || disc.SourceRefs[0].Type != "cheque" || disc.SourceRefs[0].ID.String() != issued.ID {
		t.Fatalf("discrepancy due/sourceRefs = (%v, %+v)", disc.DueOn, disc.SourceRefs)
	}

	// Update follow-up via PATCH /cheques/:id/follow-up and verify follow_up event is appended.
	updatedFollow := decodeChequeJSON[Cheque](t, h.req(t, accountant, http.MethodPatch, "/api/v1/cheques/"+issued.ID+"/follow-up",
		`{"follow_up_note":"پیگیری مجدد","follow_up_on":"2026-12-08"}`), http.StatusOK)
	if updatedFollow.FollowUpNote == nil || *updatedFollow.FollowUpNote != "پیگیری مجدد" || updatedFollow.FollowUpOn == nil || *updatedFollow.FollowUpOn != "2026-12-08" {
		t.Fatalf("updated follow-up = %+v", updatedFollow)
	}

	// 3. Bouncing a received cheque (deposited -> bounced) reopens the customer's receivable!
	receivable := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"in","category_id":%q,"amount":"3000000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T10:00:00Z","title":"فروش به مشتری"}`,
		h.inCatID, h.customerID, h.siteA,
	)), http.StatusCreated)
	received := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"2222000011110002","serial":"REC-BN-1","bank_code":"MELLAT","drawer_party_id":%q,"amount_minor_units":30000000,"issue_date":"2026-12-01","due_date":"2026-12-03"}`,
		h.customerID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":null,"cheque_id":%q,"amount":"3000000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"3000000"}]}`,
		received.ID, h.customerID, receivable.ID,
	)), http.StatusCreated)
	recSettled := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+receivable.ID, ""), http.StatusOK)
	if recSettled.AmountRemainingUnits != "0" {
		t.Fatalf("receivable before bounce = %+v", recSettled)
	}

	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+received.ID+"/transitions", `{"kind":"confirm"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+received.ID+"/transitions", fmt.Sprintf(`{"kind":"deposit","money_account_id":%q}`, h.siteABankID)), http.StatusOK)
	recBounced := decodeChequeJSON[Cheque](t, h.req(t, accountant, http.MethodPost, "/api/v1/cheques/"+received.ID+"/transitions", fmt.Sprintf(
		`{"kind":"bounce","reason":"دستور عدم پرداخت","bounce_date":"2026-12-03","bank_fee_minor_units":25000,"bank_fee_category_id":%q}`,
		feeCat.ID,
	)), http.StatusOK)
	if recBounced.Status != ChequeStatusBounced || recBounced.DiscrepancyID == nil {
		t.Fatalf("received bounced cheque = %+v", recBounced)
	}
	recReopened := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+receivable.ID, ""), http.StatusOK)
	if recReopened.AmountPaidUnits != "0" || recReopened.AmountRemainingUnits != "30000000" || recReopened.PaymentStatus != "unpaid" {
		t.Fatalf("receivable after bounce = paid:%s remaining:%s status:%s", recReopened.AmountPaidUnits, recReopened.AmountRemainingUnits, recReopened.PaymentStatus)
	}

	// Verify DescribeMany resolves finance:cheque summary cleanly for authorized callers and restricts unauthorized callers.
	callerCtx := func(subject string) context.Context {
		c := tenancy.WithOrg(context.Background(), testutil.OrgID)
		c = middleware.WithSubject(c, subject)
		return identity.WithAuthorization(c, h.authorizer, authorization.Principal{
			Subject: subject,
			OrgID:   testutil.OrgID.String(),
		})
	}
	chqRef := []refs.Ref{{Module: "finance", Type: "cheque", ID: uuid.MustParse(issued.ID), Version: 4}}
	adminSummaries, err := h.store.DescribeMany(callerCtx("cb-admin"), chqRef)
	if err != nil || len(adminSummaries) != 1 || !adminSummaries[0].Accessible || adminSummaries[0].Path != "/finance/cheques?open="+issued.ID {
		t.Fatalf("admin DescribeMany = (%+v, %v), want accessible", adminSummaries, err)
	}
	cashierSummaries, err := h.store.DescribeMany(callerCtx("cb-cashier"), chqRef)
	if err != nil || len(cashierSummaries) != 1 || cashierSummaries[0].Accessible {
		t.Fatalf("cashier DescribeMany = (%+v, %v), want restricted", cashierSummaries, err)
	}
}

func TestChequeReplacementTransactionAtomicityAndDiscrepancyClose(t *testing.T) {
	h := setupChequeBounceHarness(t)
	admin := h.tokens["cb-admin"]

	// Bill + issued cheque -> register -> deliver -> payment -> bounce.
	bill := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"1500000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"قبض تعویضی"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)
	oldCheque := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"3333000011110001","serial":"OLD-1","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":15000000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+oldCheque.ID+"/transitions", `{"kind":"register"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+oldCheque.ID+"/transitions", `{"kind":"deliver"}`), http.StatusOK)
	oldPay := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"1500000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"1500000"}]}`,
		h.siteABankID, oldCheque.ID, h.supplierID, bill.ID,
	)), http.StatusCreated)

	oldCheque = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+oldCheque.ID+"/transitions",
		`{"kind":"bounce","reason":"عدم کفایت موجودی"}`), http.StatusOK)

	// 1. Atomic rollback test: fail right before commit in CreateCheque with replaces_cheque_id.
	h.store.testBeforeChequeCreateCommit = func() error {
		return errors.New("simulated create replacement commit failure")
	}
	failRes := h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"3333000011110002","serial":"NEW-1","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":15000000,"issue_date":"2026-12-03","due_date":"2026-12-10","replaces_cheque_id":%q}`,
		h.siteABankID, h.supplierID, oldCheque.ID,
	))
	if failRes.StatusCode != http.StatusInternalServerError {
		t.Fatalf("injected commit error status = %d, want 500", failRes.StatusCode)
	}
	_ = failRes.Body.Close()
	h.store.testBeforeChequeCreateCommit = nil

	// Nothing changed: old cheque still bounced, payment not voided, discrepancy still open.
	oldAfterFail := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodGet, "/api/v1/cheques/"+oldCheque.ID, ""), http.StatusOK)
	if oldAfterFail.Status != ChequeStatusBounced {
		t.Fatalf("old cheque status after rollback = %s, want bounced", oldAfterFail.Status)
	}
	payAfterFail := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodGet, "/api/v1/payments/"+oldPay.ID, ""), http.StatusOK)
	if payAfterFail.VoidedAt != nil {
		t.Fatalf("old payment should NOT be voided after rollback")
	}

	// 2. Real replacement succeeds in one transaction: new cheque links to old, old becomes returned, old payment voided, discrepancy auto-closed.
	replacement := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"3333000011110002","serial":"NEW-1","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":15000000,"issue_date":"2026-12-03","due_date":"2026-12-10","replaces_cheque_id":%q,"replace_reason":"تعویض با چک جدید"}`,
		h.siteABankID, h.supplierID, oldCheque.ID,
	)), http.StatusCreated)
	if replacement.ReplacesChequeID == nil || *replacement.ReplacesChequeID != oldCheque.ID {
		t.Fatalf("replacement.ReplacesChequeID = %v, want %s", replacement.ReplacesChequeID, oldCheque.ID)
	}

	oldAfterReplace := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodGet, "/api/v1/cheques/"+oldCheque.ID, ""), http.StatusOK)
	if oldAfterReplace.Status != ChequeStatusReturned {
		t.Fatalf("old cheque status after replace = %s, want returned", oldAfterReplace.Status)
	}
	oldPayAfterReplace := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodGet, "/api/v1/payments/"+oldPay.ID, ""), http.StatusOK)
	if oldPayAfterReplace.VoidedAt == nil {
		t.Fatal("expected old cheque payment to be voided on replacement")
	}

	// Discrepancy auto-closed with replacement cheque as resulting ref.
	discAfter, err := h.discrepancyStore.Get(tenancy.WithOrg(context.Background(), testutil.OrgID), uuid.MustParse(*oldCheque.DiscrepancyID))
	if err != nil {
		t.Fatal(err)
	}
	if discAfter.Status != discrepancies.StatusResolved || len(discAfter.ResultingRefs) != 1 || discAfter.ResultingRefs[0].ID.String() != replacement.ID {
		t.Fatalf("discrepancy after replacement = %+v", discAfter)
	}

	// Replacement cheque cannot replace the same already-returned cheque again.
	dupReplace := h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"3333000011110003","serial":"NEW-2","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":15000000,"issue_date":"2026-12-03","due_date":"2026-12-10","replaces_cheque_id":%q}`,
		h.siteABankID, h.supplierID, oldCheque.ID,
	))
	requireAPIError(t, dupReplace, http.StatusConflict, apierr.ChequeInvalidTransition)

	// New payment with replacement cheque settles the reopened bill.
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+replacement.ID+"/transitions", `{"kind":"register"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+replacement.ID+"/transitions", `{"kind":"deliver"}`), http.StatusOK)
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"1500000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"1500000"}]}`,
		h.siteABankID, replacement.ID, h.supplierID, bill.ID,
	)), http.StatusCreated)
	billResettled := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodGet, "/api/v1/entries/"+bill.ID, ""), http.StatusOK)
	if billResettled.AmountRemainingUnits != "0" || billResettled.PaymentStatus != "paid" {
		t.Fatalf("bill after replacement cheque = %+v", billResettled)
	}
}

func TestOwnerOnlyReverseClearedToBouncedAndIsolationContracts(t *testing.T) {
	h := setupChequeBounceHarness(t)
	owner := h.tokens["cb-owner"]
	admin := h.tokens["cb-admin"]

	// Seed 100,000,000 minor units on siteABank.
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":%q,"amount":"10000000","method":"bank_transfer","counterparty_party_id":%q,"paid_at":"2026-12-01T08:00:00Z"}`,
		h.siteABankID, h.customerID,
	)), http.StatusCreated)

	// Create bill (30M), issued cheque (30M), register -> deliver -> pay -> clear.
	bill := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"3000000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"فاکتور کلر"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)
	issued := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"4444000011110001","serial":"REV-1","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":30000000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions", `{"kind":"register"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions", `{"kind":"deliver"}`), http.StatusOK)
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"3000000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"3000000"}]}`,
		h.siteABankID, issued.ID, h.supplierID, bill.ID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"clear","occurred_at":"2026-12-02T12:00:00Z"}`), http.StatusOK)

	accCleared := decodeChequeJSON[MoneyAccount](t, h.req(t, admin, http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if accCleared.BalanceMinorUnits != 70_000_000 {
		t.Fatalf("balance after clear = %d, want 70000000", accCleared.BalanceMinorUnits)
	}

	// Non-owners are refused: admin, accountant, site_manager, developer get 403 cheque_owner_required;
	// cashier & cheque_writer lack finance.cheques.settle -> 403 forbidden.
	for _, sub := range []string{"cb-admin", "cb-accountant", "cb-site-a-mgr", "cb-developer"} {
		requireAPIError(t, h.req(t, h.tokens[sub], http.MethodPost, "/api/v1/cheques/"+issued.ID+"/reverse-bounce",
			`{"reason":"خطای بانکی"}`), http.StatusForbidden, apierr.ChequeOwnerRequired)
	}
	for _, sub := range []string{"cb-cashier", "cb-site-a-writer"} {
		requireAPIError(t, h.req(t, h.tokens[sub], http.MethodPost, "/api/v1/cheques/"+issued.ID+"/reverse-bounce",
			`{"reason":"خطای بانکی"}`), http.StatusForbidden, apierr.Forbidden)
	}

	// Cross-org and site-scope contracts:
	// - Org B owner gets 404 cheque_not_found on Org A's cheque.
	requireAPIError(t, h.req(t, h.orgBAdminToken, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/reverse-bounce",
		`{"reason":"cross org"}`), http.StatusNotFound, apierr.ChequeNotFound)
	requireAPIError(t, h.req(t, h.orgBAdminToken, http.MethodPatch, "/api/v1/cheques/"+issued.ID+"/follow-up",
		`{"follow_up_note":"cross org"}`), http.StatusNotFound, apierr.ChequeNotFound)
	requireAPIError(t, h.uploadChequeAttachment(t, h.orgBAdminToken, issued.ID, "other", "cross", "x.pdf", []byte("x")), http.StatusNotFound, apierr.ChequeNotFound)

	// - Site A manager gets 403 forbidden on Site B cheque for bounce/follow-up/attachments/replacement.
	siteBCheque := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"4444000011110002","serial":"SB-BNC","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.siteBBankID, h.supplierID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+siteBCheque.ID+"/transitions", `{"kind":"register"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+siteBCheque.ID+"/transitions", `{"kind":"deliver"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+siteBCheque.ID+"/transitions", `{"kind":"bounce","reason":"برگشت"}`), http.StatusOK)

	requireAPIError(t, h.req(t, h.tokens["cb-site-a-mgr"], http.MethodPatch, "/api/v1/cheques/"+siteBCheque.ID+"/follow-up",
		`{"follow_up_note":"forbidden"}`), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.uploadChequeAttachment(t, h.tokens["cb-site-a-mgr"], siteBCheque.ID, "other", "forbidden", "f.pdf", []byte("x")), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, h.tokens["cb-site-a-mgr"], http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"4444000011110003","serial":"SA-REP","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-02","due_date":"2026-12-06","replaces_cheque_id":%q}`,
		h.siteABankID, siteBCheque.ID,
	)), http.StatusForbidden, apierr.Forbidden)

	// Missing reason is refused for owner too.
	requireAPIError(t, h.req(t, owner, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/reverse-bounce", `{}`), http.StatusBadRequest, apierr.ReasonRequired)

	// Owner reverses cleared -> bounced with reason:
	// bank account balance restored (70M -> 100M), bill reopens (0 -> 30M), reverse_bounce event written, discrepancy opened.
	reversed := decodeChequeJSON[Cheque](t, h.req(t, owner, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/reverse-bounce",
		`{"reason":"خطای اعلامی بانک و برگشت چک","bounce_date":"2026-12-03","follow_up_note":"پیگیری با بانک","follow_up_on":"2026-12-07"}`), http.StatusOK)
	if reversed.Status != ChequeStatusBounced || reversed.DiscrepancyID == nil {
		t.Fatalf("reversed cheque = %+v", reversed)
	}
	accRestored := decodeChequeJSON[MoneyAccount](t, h.req(t, owner, http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if accRestored.BalanceMinorUnits != 100_000_000 {
		t.Fatalf("balance after reverse_bounce = %d, want 100000000", accRestored.BalanceMinorUnits)
	}
	billAfterReverse := decodeChequeJSON[Entry](t, h.req(t, owner, http.MethodGet, "/api/v1/entries/"+bill.ID, ""), http.StatusOK)
	if billAfterReverse.AmountPaidUnits != "0" || billAfterReverse.AmountRemainingUnits != "30000000" {
		t.Fatalf("bill after reverse_bounce = paid:%s remaining:%s", billAfterReverse.AmountPaidUnits, billAfterReverse.AmountRemainingUnits)
	}

	// Verify reverse_bounce event in cheque_events.
	eventsWrap := decodeChequeJSON[struct {
		Items []ChequeEvent `json:"items"`
	}](t, h.req(t, owner, http.MethodGet, "/api/v1/cheques/"+issued.ID+"/events", ""), http.StatusOK)
	lastEvent := eventsWrap.Items[len(eventsWrap.Items)-1]
	if lastEvent.Kind != ChequeEventReverseBounce || lastEvent.FromStatus == nil || *lastEvent.FromStatus != ChequeStatusCleared || lastEvent.ToStatus != ChequeStatusBounced {
		t.Fatalf("last event = %+v", lastEvent)
	}
}

func TestChequeBouncedAutoClosedByNonChequePayment(t *testing.T) {
	h := setupChequeBounceHarness(t)
	admin := h.tokens["cb-admin"]

	// Seed balance on siteABank.
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":%q,"amount":"10000000","method":"bank_transfer","counterparty_party_id":%q,"paid_at":"2026-12-01T08:00:00Z"}`,
		h.siteABankID, h.customerID,
	)), http.StatusCreated)

	// 1. Direct non-cheque payment settling a bounced cheque's bill closes the discrepancy.
	bill1 := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"1000000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"قبض برگشتی ۱"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)
	chq1 := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"5555000011110001","serial":"NC-1","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":10000000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+chq1.ID+"/transitions", `{"kind":"register"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+chq1.ID+"/transitions", `{"kind":"deliver"}`), http.StatusOK)
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"1000000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"1000000"}]}`,
		h.siteABankID, chq1.ID, h.supplierID, bill1.ID,
	)), http.StatusCreated)
	chq1 = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+chq1.ID+"/transitions",
		`{"kind":"bounce","reason":"عدم کفایت موجودی"}`), http.StatusOK)
	if chq1.DiscrepancyID == nil {
		t.Fatal("expected DiscrepancyID on bounced cheque 1")
	}

	pay1 := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"1000000","method":"bank_transfer","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"1000000"}]}`,
		h.siteABankID, h.supplierID, bill1.ID,
	)), http.StatusCreated)
	disc1, err := h.discrepancyStore.Get(tenancy.WithOrg(context.Background(), testutil.OrgID), uuid.MustParse(*chq1.DiscrepancyID))
	if err != nil {
		t.Fatal(err)
	}
	if disc1.Status != discrepancies.StatusResolved || disc1.ResolutionKind == nil || *disc1.ResolutionKind != "auto_closed" {
		t.Fatalf("disc1 after direct non-cheque payment = %+v", disc1)
	}
	if len(disc1.ResultingRefs) != 1 || disc1.ResultingRefs[0].ID.String() != pay1.ID {
		t.Fatalf("disc1.ResultingRefs = %+v, want [%s]", disc1.ResultingRefs, pay1.ID)
	}

	// 2. Allocating an existing unallocated non-cheque payment also closes the discrepancy.
	bill2 := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"500000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"قبض برگشتی ۲"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)
	chq2 := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","sayad_id":"5555000011110002","serial":"NC-2","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+chq2.ID+"/transitions", `{"kind":"register"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+chq2.ID+"/transitions", `{"kind":"deliver"}`), http.StatusOK)
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"500000","method":"cheque","counterparty_party_id":%q,"allocations":[{"entry_id":%q,"amount":"500000"}]}`,
		h.siteABankID, chq2.ID, h.supplierID, bill2.ID,
	)), http.StatusCreated)
	chq2 = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+chq2.ID+"/transitions",
		`{"kind":"bounce","reason":"عدم کفایت موجودی"}`), http.StatusOK)
	if chq2.DiscrepancyID == nil {
		t.Fatal("expected DiscrepancyID on bounced cheque 2")
	}

	pay2 := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"500000","method":"bank_transfer","counterparty_party_id":%q}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments/"+pay2.ID+"/allocations", fmt.Sprintf(
		`{"allocations":[{"entry_id":%q,"amount":"500000"}]}`,
		bill2.ID,
	)), http.StatusOK)
	disc2, err := h.discrepancyStore.Get(tenancy.WithOrg(context.Background(), testutil.OrgID), uuid.MustParse(*chq2.DiscrepancyID))
	if err != nil {
		t.Fatal(err)
	}
	if disc2.Status != discrepancies.StatusResolved || disc2.ResolutionKind == nil || *disc2.ResolutionKind != "auto_closed" {
		t.Fatalf("disc2 after allocated non-cheque payment = %+v", disc2)
	}
	if len(disc2.ResultingRefs) != 1 || disc2.ResultingRefs[0].ID.String() != pay2.ID {
		t.Fatalf("disc2.ResultingRefs = %+v, want [%s]", disc2.ResultingRefs, pay2.ID)
	}
}
