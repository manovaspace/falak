package expenses

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func setupGuaranteesHarness(t *testing.T) *chequesHarness {
	t.Helper()
	h := setupChequesHarness(t)

	orgACtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	accessStore := identity.NewPostgresAccessStore(h.db)
	if err := accessStore.CreateRoleDefinition(orgACtx, identity.RoleDefinition{
		Key:         "guarantee_mgr",
		Name:        "Guarantee Manager",
		Permissions: []authorization.Permission{identity.PermFinanceGuaranteesManage},
	}, "setup"); err != nil {
		t.Fatalf("create guarantee_mgr role: %v", err)
	}

	for _, assign := range []struct {
		subject, role, scopeType, scopeID, displayName string
	}{
		{"guar-site-a-only", "guarantee_mgr", "site", h.siteA.String(), "مسئول ضمانت شعبه یک"},
		{"guar-org-only", "guarantee_mgr", "", "", "مسئول ضمانت کل"},
	} {
		if _, err := h.db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`,
			testutil.OrgID, assign.subject, assign.role, assign.scopeType, assign.scopeID); err != nil {
			t.Fatal(err)
		}
		if _, err := h.db.Exec(`INSERT INTO identity.access_subjects(org_id,subject_id,display_name) VALUES($1,$2,$3) ON CONFLICT (org_id, subject_id) DO UPDATE SET display_name=EXCLUDED.display_name`,
			testutil.OrgID, assign.subject, assign.displayName); err != nil {
			t.Fatal(err)
		}
		tok, err := orbittoken.SignAccessTokenWithOrg(h.signingKey, "test-key", assign.subject, testutil.OrgID.String(), time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		h.tokens[assign.subject] = tok
	}
	return h
}

func TestGuaranteeCreateNoMoneyEffectAndPaymentRefusal(t *testing.T) {
	h := setupGuaranteesHarness(t)
	orgACtx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	outNature := NatureOperating
	outCat, err := h.store.InsertExpenseCategory(orgACtx, ExpenseCategoryInsert{
		ID: uuid.NewString(), Nature: &outNature, Slug: "guar-test-out", NameFA: "خرید تست", NameEN: "Test Purchases", Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	inNature := NatureOtherIncome
	inCat, err := h.store.InsertExpenseCategory(orgACtx, ExpenseCategoryInsert{
		ID: uuid.NewString(), Nature: &inNature, Slug: "guar-test-in", NameFA: "درآمد تست", NameEN: "Test Income", Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Fund siteABank with an opening balance of 50,000,000 minor units so we can verify zero change.
	openingEntry := h.req(t, "chq-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"in","category_id":%q,"amount":"5000000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T08:00:00Z","payment":{"money_account_id":%q,"method":"bank_transfer"}}`,
		inCat.ID, h.partyDrawerID, h.siteA, h.siteABankID,
	))
	_ = decodeChequeJSON[Expense](t, openingEntry, http.StatusCreated)

	beforeAcc := decodeChequeJSON[MoneyAccount](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	var paymentsBefore, allocsBefore, entriesBefore int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.payments WHERE org_id = $1`, testutil.OrgID).Scan(&paymentsBefore); err != nil {
		t.Fatal(err)
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.payment_allocations WHERE org_id = $1`, testutil.OrgID).Scan(&allocsBefore); err != nil {
		t.Fatal(err)
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.expenses WHERE org_id = $1`, testutil.OrgID).Scan(&entriesBefore); err != nil {
		t.Fatal(err)
	}

	// Create an issued guarantee cheque (rent_deposit) attached to siteABankID.
	issuedRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"issued","party_id":%q,"reason":"rent_deposit","expected_return_on":"2027-06-01","serial":"G-1001","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":200000000,"sayad_id":"7777888899990001","note":"ودیعه اجاره شعبه یک"}`,
		h.partyPayeeID, h.siteABankID,
	))
	issued := decodeChequeJSON[Guarantee](t, issuedRes, http.StatusCreated)
	if issued.Purpose != ChequePurposeGuarantee || issued.Status != ChequeStatusHeld || issued.Reason != GuaranteeReasonRentDeposit {
		t.Fatalf("created issued guarantee = %+v", issued)
	}
	if issued.PartyID != h.partyPayeeID.String() || issued.PayeePartyID == nil || *issued.PayeePartyID != h.partyPayeeID.String() {
		t.Fatalf("issued guarantee party mapping = %+v", issued)
	}
	if issued.SiteID == nil || *issued.SiteID != h.siteA.String() {
		t.Fatalf("issued guarantee site_id = %v, want %s", issued.SiteID, h.siteA)
	}
	if len(issued.Events) != 1 || issued.Events[0].Kind != ChequeEventCreated || issued.Events[0].ToStatus != ChequeStatusHeld || issued.Events[0].FromStatus != nil {
		t.Fatalf("issued guarantee initial events = %+v", issued.Events)
	}

	// Create a received guarantee cheque (employment) with direct site_id and no money_account_id.
	receivedRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"employment","expected_return_on":"2027-08-01","serial":"G-2001","bank_code":"MELLAT","site_id":%q,"amount_minor_units":100000000}`,
		h.partyDrawerID, h.siteA,
	))
	received := decodeChequeJSON[Guarantee](t, receivedRes, http.StatusCreated)
	if received.Purpose != ChequePurposeGuarantee || received.Status != ChequeStatusHeld || received.Reason != GuaranteeReasonEmployment {
		t.Fatalf("created received guarantee = %+v", received)
	}
	if received.PartyID != h.partyDrawerID.String() || received.DrawerPartyID == nil || *received.DrawerPartyID != h.partyDrawerID.String() {
		t.Fatalf("received guarantee party mapping = %+v", received)
	}

	// Verify zero balance change (neither balance nor balance_after_due_cheques), zero payments, zero allocations, zero entries.
	afterAcc := decodeChequeJSON[MoneyAccount](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if afterAcc.BalanceMinorUnits != beforeAcc.BalanceMinorUnits || afterAcc.BalanceAfterDueChequesMinorUnits != beforeAcc.BalanceAfterDueChequesMinorUnits {
		t.Fatalf("account balances changed after guarantee create: before=%+v after=%+v", beforeAcc, afterAcc)
	}
	var paymentsAfter, allocsAfter, entriesAfter int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.payments WHERE org_id = $1`, testutil.OrgID).Scan(&paymentsAfter); err != nil {
		t.Fatal(err)
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.payment_allocations WHERE org_id = $1`, testutil.OrgID).Scan(&allocsAfter); err != nil {
		t.Fatal(err)
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.expenses WHERE org_id = $1`, testutil.OrgID).Scan(&entriesAfter); err != nil {
		t.Fatal(err)
	}
	if paymentsAfter != paymentsBefore || allocsAfter != allocsBefore || entriesAfter != entriesBefore {
		t.Fatalf("unexpected finance writes: payments %d->%d, allocs %d->%d, entries %d->%d",
			paymentsBefore, paymentsAfter, allocsBefore, allocsAfter, entriesBefore, entriesAfter)
	}

	// Verify guarantee cheques are isolated from /api/v1/cheques endpoints.
	chList := decodeChequeJSON[pagination.Result[Cheque]](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques", ""), http.StatusOK)
	if chList.Total != 0 {
		t.Fatalf("/api/v1/cheques leaked guarantees: %+v", chList.Items)
	}
	requireAPIError(t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques/"+issued.ID, ""), http.StatusNotFound, apierr.ChequeNotFound)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques/"+issued.ID+"/events", ""), http.StatusNotFound, apierr.ChequeNotFound)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions", `{"kind":"return","reason":"no"}`), http.StatusNotFound, apierr.ChequeNotFound)

	// A payment referencing a guarantee cheque (standalone payment, with or without money_account_id, and immediate entry payment) MUST be refused.
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"cheque_id":%q,"amount":"20000000","method":"cheque","counterparty_party_id":%q}`,
		h.siteABankID, issued.ID, h.partyPayeeID,
	)), http.StatusBadRequest, apierr.ChequeInvalidPurpose)

	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":null,"cheque_id":%q,"amount":"20000000","method":"cheque","counterparty_party_id":%q}`,
		issued.ID, h.partyPayeeID,
	)), http.StatusBadRequest, apierr.ChequeInvalidPurpose)

	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":null,"cheque_id":%q,"amount":"10000000","method":"cheque","counterparty_party_id":%q}`,
		received.ID, h.partyDrawerID,
	)), http.StatusBadRequest, apierr.ChequeInvalidPurpose)

	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"20000000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-02T10:00:00Z","payment":{"money_account_id":%q,"cheque_id":%q,"method":"cheque"}}`,
		outCat.ID, h.partyPayeeID, h.siteA, h.siteABankID, issued.ID,
	)), http.StatusBadRequest, apierr.ChequeInvalidPurpose)

	// Confirm still zero payments/allocations/entries added.
	var paymentsFinal, allocsFinal, entriesFinal int
	_ = h.db.QueryRow(`SELECT COUNT(*) FROM expenses.payments WHERE org_id = $1`, testutil.OrgID).Scan(&paymentsFinal)
	_ = h.db.QueryRow(`SELECT COUNT(*) FROM expenses.payment_allocations WHERE org_id = $1`, testutil.OrgID).Scan(&allocsFinal)
	_ = h.db.QueryRow(`SELECT COUNT(*) FROM expenses.expenses WHERE org_id = $1`, testutil.OrgID).Scan(&entriesFinal)
	if paymentsFinal != paymentsBefore || allocsFinal != allocsBefore || entriesFinal != entriesBefore {
		t.Fatalf("refused payment attempts mutated finance tables")
	}

	// Enforcing a guarantee without money_account_id (when none was attached) is refused with 400 payment_account_required
	// and leaves status held and balances untouched.
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+received.ID+"/transitions",
		`{"kind":"enforce","reason":"عدم تسویه تعهدات پایان همکاری"}`), http.StatusBadRequest, apierr.PaymentAccountRequired)
	stillHeld := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/guarantees/"+received.ID, ""), http.StatusOK)
	if stillHeld.Status != ChequeStatusHeld || stillHeld.Version != 1 || stillHeld.EnforcedEntryID != nil {
		t.Fatalf("guarantee after refused enforce = %+v", stillHeld)
	}

	// Return transition writes 1 event, leaves balances untouched, and creates no entry or payment.
	returned := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+issued.ID+"/transitions",
		`{"kind":"return","reason":"پایان قرارداد و عودت چک"}`), http.StatusOK)
	if returned.Status != ChequeStatusReturned || returned.Version != 2 || len(returned.Events) != 2 || returned.EnforcedEntryID != nil {
		t.Fatalf("returned guarantee = %+v", returned)
	}
	if returned.Events[1].Kind != ChequeEventReturn || *returned.Events[1].FromStatus != ChequeStatusHeld || returned.Events[1].ToStatus != ChequeStatusReturned {
		t.Fatalf("return event = %+v", returned.Events[1])
	}
	afterReturnAcc := decodeChequeJSON[MoneyAccount](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if afterReturnAcc.BalanceMinorUnits != beforeAcc.BalanceMinorUnits || afterReturnAcc.BalanceAfterDueChequesMinorUnits != beforeAcc.BalanceAfterDueChequesMinorUnits {
		t.Fatalf("account balances changed after guarantee return: before=%+v after=%+v", beforeAcc, afterReturnAcc)
	}

	// Enforcing a received guarantee with money_account_id posts an 'in' entry + immediate payment + ledger entry
	// and increases the account balance by 100,000,000 minor units.
	enforced := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+received.ID+"/transitions", fmt.Sprintf(
		`{"kind":"enforce","money_account_id":%q,"reason":"عدم تسویه تعهدات پایان همکاری"}`, h.siteABankID,
	)), http.StatusOK)
	if enforced.Status != ChequeStatusEnforced || enforced.Version != 2 || len(enforced.Events) != 2 {
		t.Fatalf("enforced guarantee = %+v", enforced)
	}
	if enforced.MoneyAccountID == nil || *enforced.MoneyAccountID != h.siteABankID.String() {
		t.Fatalf("enforced guarantee money_account_id = %v, want %s", enforced.MoneyAccountID, h.siteABankID)
	}
	if enforced.EnforcedEntryID == nil || *enforced.EnforcedEntryID == "" {
		t.Fatalf("expected enforced_entry_id on enforced guarantee, got nil")
	}
	if enforced.Events[1].Kind != ChequeEventEnforce || *enforced.Events[1].FromStatus != ChequeStatusHeld || enforced.Events[1].ToStatus != ChequeStatusEnforced {
		t.Fatalf("enforce event = %+v", enforced.Events[1])
	}
	if enforced.Events[1].MoneyAccountID == nil || *enforced.Events[1].MoneyAccountID != h.siteABankID.String() {
		t.Fatalf("enforce event money_account_id = %v, want %s", enforced.Events[1].MoneyAccountID, h.siteABankID)
	}

	enforcedEntry := decodeChequeJSON[Entry](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/entries/"+*enforced.EnforcedEntryID, ""), http.StatusOK)
	if enforcedEntry.Type != EntryTypeIn || enforcedEntry.AmountMinorUnits != "100000000" || enforcedEntry.PaymentStatus != statusPaid {
		t.Fatalf("enforced received entry = %+v", enforcedEntry)
	}
	if enforcedEntry.Nature == nil || *enforcedEntry.Nature != NatureFinancing {
		t.Fatalf("enforced entry nature = %v, want financing", enforcedEntry.Nature)
	}
	if enforcedEntry.SourceType == nil || *enforcedEntry.SourceType != "guarantee" || enforcedEntry.SourceID == nil || *enforcedEntry.SourceID != received.ID {
		t.Fatalf("enforced entry source = (%v, %v), want (guarantee, %s)", enforcedEntry.SourceType, enforcedEntry.SourceID, received.ID)
	}
	if enforcedEntry.CounterpartyPartyID == nil || *enforcedEntry.CounterpartyPartyID != h.partyDrawerID.String() {
		t.Fatalf("enforced entry counterparty = %v, want %s", enforcedEntry.CounterpartyPartyID, h.partyDrawerID)
	}
	if len(enforcedEntry.Payments) != 1 || enforcedEntry.Payments[0].Method != PaymentMethodCheque || enforcedEntry.Payments[0].ChequeID != nil {
		t.Fatalf("enforced entry payments = %+v", enforcedEntry.Payments)
	}

	afterReceivedEnforceAcc := decodeChequeJSON[MoneyAccount](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if afterReceivedEnforceAcc.BalanceMinorUnits != beforeAcc.BalanceMinorUnits+100_000_000 ||
		afterReceivedEnforceAcc.BalanceAfterDueChequesMinorUnits != beforeAcc.BalanceAfterDueChequesMinorUnits+100_000_000 {
		t.Fatalf("balance after received enforce = %+v, want +100000000 over %+v", afterReceivedEnforceAcc, beforeAcc)
	}

	// Verify balanced ledger journal lines for the received guarantee enforcement (Dr 1104 bank / Cr 1210 financing).
	assertGuaranteeJournalLines(t, h.db, uuid.MustParse(*enforced.EnforcedEntryID),
		ledger.AccountBank, ledger.AccountFinancing, 100_000_000, h.partyDrawerID, h.siteABankID)

	// Enforcing an issued guarantee that already carries money_account_id posts an 'out' entry + payment + ledger entry
	// and reduces the account balance by 200,000,000 minor units.
	issuedToEnforce := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"issued","party_id":%q,"reason":"contract","expected_return_on":"2027-06-15","serial":"G-1002","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":200000000,"sayad_id":"7777888899990002"}`,
		h.partyPayeeID, h.siteABankID,
	)), http.StatusCreated)
	enforcedIssued := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+issuedToEnforce.ID+"/transitions",
		`{"kind":"enforce","reason":"ضبط ضمانت قرارداد"}`), http.StatusOK)
	if enforcedIssued.Status != ChequeStatusEnforced || enforcedIssued.EnforcedEntryID == nil {
		t.Fatalf("enforced issued guarantee = %+v", enforcedIssued)
	}

	enforcedIssuedEntry := decodeChequeJSON[Entry](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/entries/"+*enforcedIssued.EnforcedEntryID, ""), http.StatusOK)
	if enforcedIssuedEntry.Type != EntryTypeOut || enforcedIssuedEntry.AmountMinorUnits != "200000000" || enforcedIssuedEntry.PaymentStatus != statusPaid {
		t.Fatalf("enforced issued entry = %+v", enforcedIssuedEntry)
	}
	if enforcedIssuedEntry.CounterpartyPartyID == nil || *enforcedIssuedEntry.CounterpartyPartyID != h.partyPayeeID.String() {
		t.Fatalf("enforced issued entry counterparty = %v, want %s", enforcedIssuedEntry.CounterpartyPartyID, h.partyPayeeID)
	}

	afterIssuedEnforceAcc := decodeChequeJSON[MoneyAccount](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	wantFinalBal := beforeAcc.BalanceMinorUnits + 100_000_000 - 200_000_000
	if afterIssuedEnforceAcc.BalanceMinorUnits != wantFinalBal ||
		afterIssuedEnforceAcc.BalanceAfterDueChequesMinorUnits != wantFinalBal {
		t.Fatalf("balance after issued enforce = %+v, want %d", afterIssuedEnforceAcc, wantFinalBal)
	}

	// Verify balanced ledger journal lines for the issued guarantee enforcement (Dr 1210 financing / Cr 1104 bank).
	assertGuaranteeJournalLines(t, h.db, uuid.MustParse(*enforcedIssued.EnforcedEntryID),
		ledger.AccountFinancing, ledger.AccountBank, 200_000_000, h.partyPayeeID, h.siteABankID)

	// Invalid transitions return 409 and write zero events.
	for _, tc := range []struct {
		id   string
		body string
	}{
		{issued.ID, `{"kind":"enforce"}`},
		{issued.ID, `{"kind":"return"}`},
		{enforced.ID, `{"kind":"return"}`},
		{enforced.ID, `{"kind":"enforce"}`},
		{issued.ID, `{"kind":"clear"}`},
	} {
		requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+tc.id+"/transitions", tc.body), http.StatusConflict, apierr.ChequeInvalidTransition)
	}
	var issuedEventsCount int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.cheque_events WHERE cheque_id = $1`, issued.ID).Scan(&issuedEventsCount); err != nil {
		t.Fatal(err)
	}
	if issuedEventsCount != 2 {
		t.Fatalf("issued events count = %d, want 2 after refused transitions", issuedEventsCount)
	}

	// Unknown transition kind returns 400.
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+issued.ID+"/transitions", `{"kind":"unknown"}`), http.StatusBadRequest, apierr.ChequeInvalidTransitionKind)

	// Verify GET /api/v1/guarantees/:id and list include enforced_entry_id only on enforced guarantees.
	gotEnforced := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/guarantees/"+received.ID, ""), http.StatusOK)
	if gotEnforced.EnforcedEntryID == nil || *gotEnforced.EnforcedEntryID != *enforced.EnforcedEntryID {
		t.Fatalf("GET enforced guarantee enforced_entry_id = %v, want %s", gotEnforced.EnforcedEntryID, *enforced.EnforcedEntryID)
	}
	_ = orgACtx
}

func TestGuaranteesFiltersAndOverdueAsiaTehran(t *testing.T) {
	h := setupGuaranteesHarness(t)

	var yesterday, today, tomorrow string
	if err := h.db.QueryRow(`SELECT
		((now() AT TIME ZONE 'Asia/Tehran')::date - 1)::text,
		(now() AT TIME ZONE 'Asia/Tehran')::date::text,
		((now() AT TIME ZONE 'Asia/Tehran')::date + 1)::text`).Scan(&yesterday, &today, &tomorrow); err != nil {
		t.Fatalf("query Tehran dates: %v", err)
	}

	createG := func(dir string, partyID uuid.UUID, reason, expectedReturn, serial string) Guarantee {
		res := h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
			`{"direction":%q,"party_id":%q,"reason":%q,"expected_return_on":%q,"serial":%q,"bank_code":"SAMAN","amount_minor_units":50000000}`,
			dir, partyID, reason, expectedReturn, serial,
		))
		return decodeChequeJSON[Guarantee](t, res, http.StatusCreated)
	}

	gHeldOverdue := createG("received", h.partyDrawerID, "contract", yesterday, "OV-1")
	gHeldToday := createG("received", h.partyDrawerID, "contract", today, "OV-2")
	gHeldFuture := createG("issued", h.partyPayeeID, "rent_deposit", tomorrow, "OV-3")
	gReturnedPast := createG("received", h.partyDrawerID, "employment", yesterday, "OV-4")
	gEnforcedPast := createG("issued", h.partyPayeeID, "contract", yesterday, "OV-5")

	_ = decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+gReturnedPast.ID+"/transitions", `{"kind":"return"}`), http.StatusOK)
	_ = decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+gEnforcedPast.ID+"/transitions", fmt.Sprintf(
		`{"kind":"enforce","money_account_id":%q}`, h.siteABankID,
	)), http.StatusOK)

	// overdue=true returns ONLY held guarantees whose expected_return_on is before today in Asia/Tehran.
	overduePage := decodeChequeJSON[pagination.Result[Guarantee]](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/guarantees?overdue=true", ""), http.StatusOK)
	if overduePage.Total != 1 || len(overduePage.Items) != 1 || overduePage.Items[0].ID != gHeldOverdue.ID || !overduePage.Items[0].IsOverdue {
		t.Fatalf("overdue=true got %+v, want only %s", overduePage.Items, gHeldOverdue.ID)
	}

	// overdue=false excludes gHeldOverdue and includes the other 4.
	notOverduePage := decodeChequeJSON[pagination.Result[Guarantee]](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/guarantees?overdue=false", ""), http.StatusOK)
	if notOverduePage.Total != 4 {
		t.Fatalf("overdue=false total = %d, want 4", notOverduePage.Total)
	}
	for _, it := range notOverduePage.Items {
		if it.ID == gHeldOverdue.ID || it.IsOverdue {
			t.Fatalf("overdue=false unexpectedly returned %+v", it)
		}
	}

	// Filter by party_id + reason.
	partyReasonPage := decodeChequeJSON[pagination.Result[Guarantee]](t, h.req(t, "chq-admin", http.MethodGet, fmt.Sprintf(
		"/api/v1/guarantees?party_id=%s&reason=contract", h.partyDrawerID,
	), ""), http.StatusOK)
	if partyReasonPage.Total != 2 {
		t.Fatalf("party_id+reason total = %d, want 2 (gHeldOverdue, gHeldToday)", partyReasonPage.Total)
	}
	_ = gHeldToday
	_ = gHeldFuture
}

func TestGuaranteesCrossOrgIsolationAndSiteScopeContract(t *testing.T) {
	h := setupGuaranteesHarness(t)

	createG := func(who, body string) Guarantee {
		return decodeChequeJSON[Guarantee](t, h.req(t, who, http.MethodPost, "/api/v1/guarantees", body), http.StatusCreated)
	}

	gSiteAViaSite := createG("chq-admin", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"employment","expected_return_on":"2027-01-15","serial":"GS-1","bank_code":"MELLI","site_id":%q,"amount_minor_units":10000000}`,
		h.partyDrawerID, h.siteA,
	))
	gSiteAViaBank := createG("chq-admin", fmt.Sprintf(
		`{"direction":"issued","party_id":%q,"reason":"rent_deposit","expected_return_on":"2027-01-20","serial":"GS-2","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":20000000}`,
		h.partyPayeeID, h.siteABankID,
	))
	gSiteB := createG("chq-admin", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"contract","expected_return_on":"2027-01-25","serial":"GS-3","bank_code":"MELLI","site_id":%q,"amount_minor_units":30000000}`,
		h.partyDrawerID, h.siteB,
	))
	gOrgLevel := createG("chq-admin", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"contract","expected_return_on":"2027-01-30","serial":"GS-4","bank_code":"MELLI","amount_minor_units":40000000}`,
		h.partyDrawerID,
	))

	// Cross-org isolation: Org B cannot see, get, or transition Org A guarantees, nor attach Org A party/site/account.
	orgBList := decodeChequeJSON[pagination.Result[Guarantee]](t, h.reqWithToken(t, h.orgBAdminToken, http.MethodGet, "/api/v1/guarantees", ""), http.StatusOK)
	if orgBList.Total != 0 || len(orgBList.Items) != 0 {
		t.Fatalf("org B saw org A guarantees: %+v", orgBList.Items)
	}
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodGet, "/api/v1/guarantees/"+gSiteAViaSite.ID, ""), http.StatusNotFound, apierr.GuaranteeNotFound)
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/guarantees/"+gSiteAViaSite.ID+"/transitions", `{"kind":"return"}`), http.StatusNotFound, apierr.GuaranteeNotFound)

	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"contract","expected_return_on":"2027-01-15","serial":"XB-1","bank_code":"MELLI","amount_minor_units":1000000}`,
		h.partyDrawerID,
	)), http.StatusNotFound, apierr.PartyNotFound)
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"contract","expected_return_on":"2027-01-15","serial":"XB-2","bank_code":"MELLI","site_id":%q,"amount_minor_units":1000000}`,
		h.orgBPartyID, h.siteA,
	)), http.StatusNotFound, apierr.SiteNotFound)

	// Site-scope contract: guar-site-a-only sees ONLY Site A guarantees (gSiteAViaSite and gSiteAViaBank).
	siteAPage := decodeChequeJSON[pagination.Result[Guarantee]](t, h.req(t, "guar-site-a-only", http.MethodGet, "/api/v1/guarantees", ""), http.StatusOK)
	if siteAPage.Total != 2 || len(siteAPage.Items) != 2 {
		t.Fatalf("site A guarantee list total = %d, want 2", siteAPage.Total)
	}
	seenSiteA := map[string]bool{}
	for _, it := range siteAPage.Items {
		seenSiteA[it.ID] = true
	}
	if !seenSiteA[gSiteAViaSite.ID] || !seenSiteA[gSiteAViaBank.ID] {
		t.Fatalf("site A list = %+v, want %s and %s", seenSiteA, gSiteAViaSite.ID, gSiteAViaBank.ID)
	}

	// Site A manager is denied (403) on Site B and org-level guarantees.
	for _, forbiddenID := range []string{gSiteB.ID, gOrgLevel.ID} {
		requireAPIError(t, h.req(t, "guar-site-a-only", http.MethodGet, "/api/v1/guarantees/"+forbiddenID, ""), http.StatusForbidden, apierr.Forbidden)
		requireAPIError(t, h.req(t, "guar-site-a-only", http.MethodPost, "/api/v1/guarantees/"+forbiddenID+"/transitions", `{"kind":"return"}`), http.StatusForbidden, apierr.Forbidden)
	}
	requireAPIError(t, h.req(t, "guar-site-a-only", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"contract","expected_return_on":"2027-01-15","serial":"F-1","bank_code":"MELLI","site_id":%q,"amount_minor_units":1000000}`,
		h.partyDrawerID, h.siteB,
	)), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "guar-site-a-only", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"contract","expected_return_on":"2027-01-15","serial":"F-2","bank_code":"MELLI","amount_minor_units":1000000}`,
		h.partyDrawerID,
	)), http.StatusForbidden, apierr.Forbidden)

	// Site A guarantee manager CAN create and transition Site A guarantee, and is denied /cheques (no implies leak).
	gSiteACreated := createG("guar-site-a-only", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"employment","expected_return_on":"2027-02-01","serial":"GS-5","bank_code":"MELLI","site_id":%q,"amount_minor_units":15000000}`,
		h.partyDrawerID, h.siteA,
	))
	_ = decodeChequeJSON[Guarantee](t, h.req(t, "guar-site-a-only", http.MethodPost, "/api/v1/guarantees/"+gSiteACreated.ID+"/transitions", `{"kind":"return"}`), http.StatusOK)
	requireAPIError(t, h.req(t, "guar-site-a-only", http.MethodGet, "/api/v1/cheques", ""), http.StatusForbidden, apierr.Forbidden)

	// Cheque reader/writer without finance.guarantees.manage is denied on /guarantees.
	requireAPIError(t, h.req(t, "chq-site-a-reader", http.MethodGet, "/api/v1/guarantees", ""), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-site-a-writer", http.MethodGet, "/api/v1/guarantees", ""), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-cashier", http.MethodGet, "/api/v1/guarantees", ""), http.StatusForbidden, apierr.Forbidden)

	// Payment cheque cannot be loaded or transitioned via /guarantees.
	payCheque := decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"PAY-1","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":1000000,"issue_date":"2026-12-01","due_date":"2026-12-10"}`,
		h.siteABankID,
	)), http.StatusCreated)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/guarantees/"+payCheque.ID, ""), http.StatusNotFound, apierr.GuaranteeNotFound)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+payCheque.ID+"/transitions", `{"kind":"return"}`), http.StatusNotFound, apierr.GuaranteeNotFound)
}

func TestGuaranteeEnforceMoneyMovementEdgeCases(t *testing.T) {
	h := setupGuaranteesHarness(t)
	orgACtx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	otherIncNature := NatureOtherIncome
	otherIncCat, err := h.store.InsertExpenseCategory(orgACtx, ExpenseCategoryInsert{
		ID: uuid.NewString(), Nature: &otherIncNature, Slug: "guar-other-income", NameFA: "درآمد ضبط ضمانت", NameEN: "Guarantee Forfeiture", Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	gSiteA := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"employment","expected_return_on":"2027-05-01","serial":"GE-1","bank_code":"MELLAT","site_id":%q,"amount_minor_units":50000000}`,
		h.partyDrawerID, h.siteA,
	)), http.StatusCreated)

	// return rejects money_account_id and category_id.
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+gSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"return","money_account_id":%q}`, h.siteABankID,
	)), http.StatusBadRequest, apierr.InvalidBody)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+gSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"return","category_id":%q}`, otherIncCat.ID,
	)), http.StatusBadRequest, apierr.InvalidBody)

	// Site-scoped guarantee manager cannot enforce into a Site B account (403) and admin cannot mix Site A guarantee with Site B account (400).
	requireAPIError(t, h.req(t, "guar-site-a-only", http.MethodPost, "/api/v1/guarantees/"+gSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"enforce","money_account_id":%q}`, h.siteBBankID,
	)), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+gSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"enforce","money_account_id":%q}`, h.siteBBankID,
	)), http.StatusBadRequest, apierr.InvalidBody)

	// Issued guarantee with other_income category is refused (400 expense_category_invalid_nature) and rolls back cleanly.
	gIssued := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"issued","party_id":%q,"reason":"contract","expected_return_on":"2027-05-05","serial":"GE-2","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":25000000}`,
		h.partyPayeeID, h.siteABankID,
	)), http.StatusCreated)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+gIssued.ID+"/transitions", fmt.Sprintf(
		`{"kind":"enforce","category_id":%q}`, otherIncCat.ID,
	)), http.StatusBadRequest, apierr.ExpenseCategoryInvalidNature)

	// Explicit other_income category on received guarantee enforce succeeds and records the entry under that category.
	enforcedOtherInc := decodeChequeJSON[Guarantee](t, h.req(t, "guar-site-a-only", http.MethodPost, "/api/v1/guarantees/"+gSiteA.ID+"/transitions", fmt.Sprintf(
		`{"kind":"enforce","money_account_id":%q,"category_id":%q,"occurred_at":"2026-12-04T10:00:00Z"}`,
		h.siteABankID, otherIncCat.ID,
	)), http.StatusOK)
	if enforcedOtherInc.EnforcedEntryID == nil {
		t.Fatalf("expected enforced_entry_id on custom-category enforce")
	}
	customEntry := decodeChequeJSON[Entry](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/entries/"+*enforcedOtherInc.EnforcedEntryID, ""), http.StatusOK)
	if customEntry.CategoryID == nil || *customEntry.CategoryID != otherIncCat.ID {
		t.Fatalf("custom entry category_id = %v, want %s", customEntry.CategoryID, otherIncCat.ID)
	}
	accAfterCustom := decodeChequeJSON[MoneyAccount](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/money-accounts/"+h.siteABankID.String(), ""), http.StatusOK)
	if accAfterCustom.BalanceMinorUnits != 50_000_000 {
		t.Fatalf("balance after received enforce = %d, want 50000000", accAfterCustom.BalanceMinorUnits)
	}

	// Closed fiscal period rejects enforce with 403 period_closed and leaves guarantee held with zero new entries.
	closedPeriod := &stubClosedPeriodChecker{closedBefore: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}
	h.store.WithPeriodChecker(closedPeriod)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+gIssued.ID+"/transitions",
		`{"kind":"enforce","occurred_at":"2026-12-04T11:00:00Z"}`), http.StatusForbidden, apierr.PeriodClosed)
	stillHeld := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/guarantees/"+gIssued.ID, ""), http.StatusOK)
	if stillHeld.Status != ChequeStatusHeld || stillHeld.Version != 1 || stillHeld.EnforcedEntryID != nil {
		t.Fatalf("guarantee after closed-period enforce = %+v, want held v1 with no entry", stillHeld)
	}
}

func assertGuaranteeJournalLines(
	t *testing.T,
	db interface {
		QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	},
	entryID uuid.UUID,
	wantDebitCode, wantCreditCode string,
	wantAmount int64,
	wantPartyID, wantAccountID uuid.UUID,
) {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), `
		SELECT jl.side, jl.account_code, jl.amount_minor::bigint, jl.party_id, jl.money_account_id
		FROM ledger.journal_entries je
		JOIN ledger.journal_lines jl ON jl.org_id = je.org_id AND jl.entry_id = je.id
		WHERE je.org_id = $1 AND je.source_type = $2 AND je.source_id = $3
		ORDER BY jl.side, jl.account_code`, testutil.OrgID, ledgerSourceEntry, entryID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	type lineRow struct {
		Side           string
		AccountCode    string
		AmountMinor    int64
		PartyID        uuid.NullUUID
		MoneyAccountID uuid.NullUUID
	}
	var lines []lineRow
	for rows.Next() {
		var l lineRow
		if err := rows.Scan(&l.Side, &l.AccountCode, &l.AmountMinor, &l.PartyID, &l.MoneyAccountID); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, l)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("journal line count for entry %s = %d, want 2: %+v", entryID, len(lines), lines)
	}
	// Ordered by side: 'credit' < 'debit'.
	creditLine := lines[0]
	debitLine := lines[1]
	if creditLine.Side != string(ledger.SideCredit) || creditLine.AccountCode != wantCreditCode || creditLine.AmountMinor != wantAmount {
		t.Fatalf("unexpected credit line: %+v (want code=%s amount=%d)", creditLine, wantCreditCode, wantAmount)
	}
	if debitLine.Side != string(ledger.SideDebit) || debitLine.AccountCode != wantDebitCode || debitLine.AmountMinor != wantAmount {
		t.Fatalf("unexpected debit line: %+v (want code=%s amount=%d)", debitLine, wantDebitCode, wantAmount)
	}
	for _, l := range lines {
		switch l.AccountCode {
		case ledger.AccountFinancing:
			if !l.PartyID.Valid || l.PartyID.UUID != wantPartyID || l.MoneyAccountID.Valid {
				t.Fatalf("financing line %+v missing party %s or unexpectedly has account", l, wantPartyID)
			}
		case ledger.AccountBank:
			if !l.MoneyAccountID.Valid || l.MoneyAccountID.UUID != wantAccountID || l.PartyID.Valid {
				t.Fatalf("bank line %+v missing account %s or unexpectedly has party", l, wantAccountID)
			}
		}
	}
}
