package expenses

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type entryTestEnv struct {
	db         *sql.DB
	app        *fiber.App
	store      *PostgresStore
	siteStore  structure.Store
	partyStore parties.Store
	authorizer authorization.Authorizer
	periods    *stubPeriodChecker
	siteA      uuid.UUID
	siteB      uuid.UUID
	supplierID uuid.UUID
	personID   uuid.UUID
	tokens     map[string]string
}

func newEntryTestEnv(t *testing.T) *entryTestEnv {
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
	siteBRec, err := siteStore.CreateSite(orgCtx, structure.CreateSiteInput{Name: "شعبه دوم تست", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("create site B: %v", err)
	}

	partyStore := parties.NewPostgresStore(db).WithSites(testStructureSiteReader{store: siteStore})
	supplier, err := partyStore.CreateParty(orgCtx, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده مرغ", Roles: []parties.RoleInput{{Role: parties.RoleSupplier}}, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create supplier party: %v", err)
	}
	person, err := partyStore.CreateParty(orgCtx, parties.CreatePartyInput{
		Kind: parties.KindPerson, DisplayName: "علی احمدی", Roles: []parties.RoleInput{{Role: parties.RoleStaff}}, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create person party: %v", err)
	}

	for _, assign := range []struct {
		subject, role, scopeType, scopeID string
	}{
		{"entry-admin", "admin", "", ""},
		{"entry-accountant", "accountant", "", ""},
		{"entry-site-mgr-a", "site_manager", "site", siteA.ID.String()},
		{"entry-site-mgr-ab", "site_manager", "site", siteA.ID.String()},
		{"entry-site-mgr-ab", "site_manager", "site", siteBRec.ID.String()},
		{"entry-cashier-a1", "cashier", "site", siteA.ID.String()},
		{"entry-cashier-a2", "cashier", "site", siteA.ID.String()},
		{"entry-cashier-b", "cashier", "site", siteBRec.ID.String()},
		{"entry-staff", "staff", "", ""},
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
	authenticator := identity.Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  identity.Repository{Store: identity.NewPostgresAccessStore(db)},
		Authorizer:  authorizer,
	}

	periods := &stubPeriodChecker{}
	store := newTestExpenseStore(db).WithPeriodChecker(periods).WithPartySync(partyStore)
	if setter, ok := any(store).(interface {
		WithPartyReader(PartyReader) *PostgresStore
	}); ok {
		store = setter.WithPartyReader(testPartyPort{store: partyStore})
	}
	objects := &memoryObjectStore{objects: make(map[string][]byte)}
	app := newTestApp()
	Handler{
		Store:     store,
		Storage:   objects,
		Sites:     testStructureSiteReader{store: siteStore},
		Parties:   testPartyPort{store: partyStore},
		MaxUpload: 10 << 20,
		Auth:      authenticator,
	}.RegisterRoutes(app.Group("/api/v1"))

	sign := func(subject string) string {
		tok, signErr := orbittoken.SignAccessToken(key, "test-key", subject, time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		return tok
	}
	return &entryTestEnv{
		db:         db,
		app:        app,
		store:      store,
		siteStore:  siteStore,
		partyStore: partyStore,
		authorizer: authorizer,
		periods:    periods,
		siteA:      siteA.ID,
		siteB:      siteBRec.ID,
		supplierID: supplier.ID,
		personID:   person.ID,
		tokens: map[string]string{
			"admin":      sign("entry-admin"),
			"accountant": sign("entry-accountant"),
			"mgrA":       sign("entry-site-mgr-a"),
			"mgrAB":      sign("entry-site-mgr-ab"),
			"cashierA1":  sign("entry-cashier-a1"),
			"cashierA2":  sign("entry-cashier-a2"),
			"cashierB":   sign("entry-cashier-b"),
			"staff":      sign("entry-staff"),
		},
	}
}

func (e *entryTestEnv) req(t *testing.T, who, method, path, body, contentType string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Authorization", "Bearer "+e.tokens[who])
	res, err := e.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func (e *entryTestEnv) reqJSON(t *testing.T, who, method, path string, payload any) *http.Response {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return e.req(t, who, method, path, string(raw), "application/json")
}

func requireEntryError(t *testing.T, res *http.Response, wantStatus int, wantCode apierr.Code) {
	t.Helper()
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != wantStatus {
		t.Fatalf("status = %d, want %d; body = %s", res.StatusCode, wantStatus, raw)
	}
	if wantCode != "" {
		var env struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatalf("decode error body %s: %v", raw, err)
		}
		if env.Error != string(wantCode) {
			t.Fatalf("error code = %q, want %q; body = %s", env.Error, wantCode, raw)
		}
	}
}

func createTestMoneyAccount(t *testing.T, env *entryTestEnv, kind MoneyAccountKind, label string, siteID, holderID *uuid.UUID) MoneyAccount {
	t.Helper()
	body := map[string]any{"kind": string(kind), "label": label}
	if siteID != nil {
		body["site_id"] = siteID.String()
	}
	if holderID != nil {
		body["holder_party_id"] = holderID.String()
	}
	res := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/money-accounts", body)
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(res.Body)
		t.Fatalf("create money account %s status = %d, body = %s", label, res.StatusCode, raw)
	}
	var acc MoneyAccount
	if err := json.NewDecoder(res.Body).Decode(&acc); err != nil {
		t.Fatal(err)
	}
	return acc
}

func createTestCategory(t *testing.T, env *entryTestEnv, nameEN string, nature CategoryNature, toggles CoreFieldToggles) ExpenseCategory {
	t.Helper()
	res := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expense-categories", map[string]any{
		"name_fa":       "دسته " + nameEN,
		"name_en":       nameEN,
		"nature":        string(nature),
		"field_toggles": toggles,
	})
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(res.Body)
		t.Fatalf("create category %s status = %d, body = %s", nameEN, res.StatusCode, raw)
	}
	var cat ExpenseCategory
	if err := json.NewDecoder(res.Body).Decode(&cat); err != nil {
		t.Fatal(err)
	}
	return cat
}

// TestEntryShapeAndTypeContract enforces ADR-079, ADR-082, ADR-083, and ADR-089
// for unified entries (in, out, transfer, system types), 6 category toggles,
// refunds by opposite direction, lines & allocations, instants, .own, void,
// usage locks, and derived balance movements.
func TestEntryShapeAndTypeContract(t *testing.T) {
	env := newEntryTestEnv(t)

	cashSiteA := createTestMoneyAccount(t, env, KindCashBox, "صندوق الف", &env.siteA, nil)
	posSiteA := createTestMoneyAccount(t, env, KindPOSTerminal, "کارتخوان الف", &env.siteA, nil)
	bankOrg := createTestMoneyAccount(t, env, KindBankAccount, "حساب بانک مرکزی", nil, nil)
	cashSiteB := createTestMoneyAccount(t, env, KindCashBox, "صندوق ب", &env.siteB, nil)

	salesCat := createTestCategory(t, env, "Sales Income", NatureSales, DefaultCoreFieldToggles())
	cogsCat := createTestCategory(t, env, "Raw Materials", NatureCostOfSales, DefaultCoreFieldToggles())
	staffToggles := DefaultCoreFieldToggles()
	staffToggles.Person = FieldRequired
	staffCat := createTestCategory(t, env, "Staff Wages", NatureStaff, staffToggles)
	rentToggles := DefaultCoreFieldToggles()
	rentToggles.Period = FieldRequired
	rentCat := createTestCategory(t, env, "Branch Rent", NatureOperating, rentToggles)
	hiddenPersonPeriodToggles := DefaultCoreFieldToggles()
	hiddenPersonPeriodToggles.Person = FieldHidden
	hiddenPersonPeriodToggles.Period = FieldHidden
	hiddenCat := createTestCategory(t, env, "Simple Operating", NatureOperating, hiddenPersonPeriodToggles)

	// Enable expense lines for line-item & allocation assertions.
	fcRes := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/expenses/field-config", map[string]any{
		"expense_lines_enabled": true,
		"fields":                []any{},
	})
	_ = fcRes.Body.Close()
	if fcRes.StatusCode != http.StatusOK {
		t.Fatalf("enable lines status = %d", fcRes.StatusCode)
	}

	// 1. Entry type rejection on POST /api/v1/entries: transfer -> entry_use_transfers; system types -> entry_type_not_allowed.
	t.Run("entry types and system types", func(t *testing.T) {
		resTransfer := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":                "transfer",
			"amount":              "5000",
			"money_account_id":    cashSiteA.ID,
			"to_money_account_id": bankOrg.ID,
		})
		requireEntryError(t, resTransfer, http.StatusBadRequest, apierr.Code("entry_use_transfers"))

		for _, sysType := range []string{"opening", "adjustment", "reversal"} {
			resSys := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
				"type":             sysType,
				"amount":           "5000",
				"money_account_id": cashSiteA.ID,
			})
			requireEntryError(t, resSys, http.StatusBadRequest, apierr.Code("entry_type_not_allowed"))
		}
	})

	// 2. Refund entries via opposite direction (sales + out, cost_of_sales + in).
	t.Run("refunds by opposite direction", func(t *testing.T) {
		resSalesRefund := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":                  "out",
			"category_id":           salesCat.ID,
			"amount":                "25000",
			"site_id":               env.siteA.String(),
			"counterparty_party_id": env.supplierID.String(),
			"occurred_at":           "2026-11-15T14:30:00+03:30",
			"title":                 "Customer refund",
		})
		if resSalesRefund.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(resSalesRefund.Body)
			_ = resSalesRefund.Body.Close()
			t.Fatalf("sales+out refund status = %d, body = %s", resSalesRefund.StatusCode, raw)
		}
		var refundOut map[string]any
		_ = json.NewDecoder(resSalesRefund.Body).Decode(&refundOut)
		_ = resSalesRefund.Body.Close()
		if refundOut["type"] != "out" || refundOut["nature"] != "sales" {
			t.Fatalf("sales+out refund = %+v", refundOut)
		}
		// Exact UTC instant preserved: 14:30+03:30 == 11:00:00Z (no noon UTC).
		if gotOcc, _ := refundOut["occurred_at"].(string); gotOcc != "2026-11-15T11:00:00Z" {
			t.Fatalf("occurred_at = %q, want 2026-11-15T11:00:00Z", gotOcc)
		}
		if refundOut["counterparty_name"] != "تامین‌کننده مرغ" {
			t.Fatalf("counterparty_name = %v, want تامین‌کننده مرغ", refundOut["counterparty_name"])
		}

		resSupplierRefund := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":                  "in",
			"category_id":           cogsCat.ID,
			"amount":                "12000",
			"site_id":               env.siteA.String(),
			"counterparty_party_id": env.supplierID.String(),
			"occurred_at":           "2026-11-15T15:00:00Z",
			"title":                 "Supplier return credit",
		})
		if resSupplierRefund.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(resSupplierRefund.Body)
			_ = resSupplierRefund.Body.Close()
			t.Fatalf("cost_of_sales+in refund status = %d, body = %s", resSupplierRefund.StatusCode, raw)
		}
		var refundIn map[string]any
		_ = json.NewDecoder(resSupplierRefund.Body).Decode(&refundIn)
		_ = resSupplierRefund.Body.Close()
		if refundIn["type"] != "in" || refundIn["nature"] != "cost_of_sales" {
			t.Fatalf("cost_of_sales+in refund = %+v", refundIn)
		}
	})

	// 3. Occurred_at instant validation (date-only rejected with 400).
	t.Run("occurred_at rejects date-only", func(t *testing.T) {
		resDateOnly := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": cogsCat.ID,
			"amount":      "1000",
			"occurred_at": "2026-11-15",
		})
		requireEntryError(t, resDateOnly, http.StatusBadRequest, apierr.InvalidDate)

		resTransferDateOnly := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/transfers", map[string]any{
			"money_account_id":    cashSiteA.ID,
			"to_money_account_id": posSiteA.ID,
			"amount":              "1000",
			"occurred_at":         "2026-11-15",
		})
		requireEntryError(t, resTransferDateOnly, http.StatusBadRequest, apierr.InvalidDate)
	})

	// 4. Category person & period toggles on in/out entries.
	t.Run("person and period core field toggles", func(t *testing.T) {
		resMissingPerson := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": staffCat.ID,
			"amount":      "50000",
		})
		requireEntryError(t, resMissingPerson, http.StatusBadRequest, apierr.ExpenseCoreFieldRequired)

		resWithPerson := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":            "out",
			"category_id":     staffCat.ID,
			"amount":          "50000",
			"person_party_id": env.personID.String(),
		})
		if resWithPerson.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(resWithPerson.Body)
			_ = resWithPerson.Body.Close()
			t.Fatalf("entry with person status = %d, body = %s", resWithPerson.StatusCode, raw)
		}
		var staffEntry map[string]any
		_ = json.NewDecoder(resWithPerson.Body).Decode(&staffEntry)
		_ = resWithPerson.Body.Close()
		if staffEntry["person_name"] != "علی احمدی" {
			t.Fatalf("person_name = %v, want علی احمدی", staffEntry["person_name"])
		}

		resMissingPeriod := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": rentCat.ID,
			"amount":      "80000",
		})
		requireEntryError(t, resMissingPeriod, http.StatusBadRequest, apierr.ExpenseCoreFieldRequired)

		resWithPeriod := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": rentCat.ID,
			"amount":      "80000",
			"period_from": "2026-11-01",
			"period_to":   "2026-11-30",
		})
		if resWithPeriod.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(resWithPeriod.Body)
			_ = resWithPeriod.Body.Close()
			t.Fatalf("entry with period status = %d, body = %s", resWithPeriod.StatusCode, raw)
		}
		_ = resWithPeriod.Body.Close()

		resHiddenPerson := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":            "out",
			"category_id":     hiddenCat.ID,
			"amount":          "10000",
			"person_party_id": env.personID.String(),
		})
		requireEntryError(t, resHiddenPerson, http.StatusBadRequest, apierr.ExpenseCoreFieldHidden)

		resHiddenPeriod := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": hiddenCat.ID,
			"amount":      "10000",
			"period_from": "2026-11-01",
			"period_to":   "2026-11-30",
		})
		requireEntryError(t, resHiddenPeriod, http.StatusBadRequest, apierr.ExpenseCoreFieldHidden)
	})

	// 5. Transfers contract, site permissions, usage locks, and balance movements.
	t.Run("transfers, usage locks, and balance movements", func(t *testing.T) {
		// Same account rejected.
		sameAcc := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/transfers", map[string]any{
			"money_account_id":    cashSiteA.ID,
			"to_money_account_id": cashSiteA.ID,
			"amount":              "5000",
		})
		if sameAcc.StatusCode != http.StatusBadRequest {
			t.Fatalf("same account transfer status = %d, want 400", sameAcc.StatusCode)
		}
		_ = sameAcc.Body.Close()

		// Rejects category / counterparty / site on transfer.
		withCat := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/transfers", map[string]any{
			"money_account_id":    cashSiteA.ID,
			"to_money_account_id": posSiteA.ID,
			"amount":              "5000",
			"category_id":         cogsCat.ID,
		})
		if withCat.StatusCode != http.StatusBadRequest {
			t.Fatalf("transfer with category status = %d, want 400", withCat.StatusCode)
		}
		_ = withCat.Body.Close()

		withCounterparty := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/transfers", map[string]any{
			"money_account_id":      cashSiteA.ID,
			"to_money_account_id":   posSiteA.ID,
			"amount":                "5000",
			"counterparty_party_id": env.supplierID.String(),
		})
		if withCounterparty.StatusCode != http.StatusBadRequest {
			t.Fatalf("transfer with counterparty status = %d, want 400", withCounterparty.StatusCode)
		}
		_ = withCounterparty.Body.Close()

		// Site-A manager can transfer between two site-A accounts, but NOT to site-B or org-level bankOrg.
		okSiteATransfer := env.reqJSON(t, "mgrA", http.MethodPost, "/api/v1/transfers", map[string]any{
			"money_account_id":    cashSiteA.ID,
			"to_money_account_id": posSiteA.ID,
			"amount":              "15000",
			"occurred_at":         "2026-11-16T08:00:00Z",
		})
		if okSiteATransfer.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(okSiteATransfer.Body)
			_ = okSiteATransfer.Body.Close()
			t.Fatalf("site-A manager transfer within site A status = %d, body = %s", okSiteATransfer.StatusCode, raw)
		}
		var trA map[string]any
		_ = json.NewDecoder(okSiteATransfer.Body).Decode(&trA)
		_ = okSiteATransfer.Body.Close()

		denyCrossSite := env.reqJSON(t, "mgrA", http.MethodPost, "/api/v1/transfers", map[string]any{
			"money_account_id":    cashSiteA.ID,
			"to_money_account_id": cashSiteB.ID,
			"amount":              "5000",
		})
		if denyCrossSite.StatusCode != http.StatusForbidden {
			t.Fatalf("site-A manager cross-site transfer status = %d, want 403", denyCrossSite.StatusCode)
		}
		_ = denyCrossSite.Body.Close()

		denyOrgLevel := env.reqJSON(t, "mgrA", http.MethodPost, "/api/v1/transfers", map[string]any{
			"money_account_id":    cashSiteA.ID,
			"to_money_account_id": bankOrg.ID,
			"amount":              "5000",
		})
		if denyOrgLevel.StatusCode != http.StatusForbidden {
			t.Fatalf("site-A manager org-level transfer status = %d, want 403", denyOrgLevel.StatusCode)
		}
		_ = denyOrgLevel.Body.Close()

		// Account in-use lock extends to to_money_account_id.
		patchToAcc := env.reqJSON(t, "admin", http.MethodPatch, "/api/v1/money-accounts/"+posSiteA.ID, map[string]any{
			"currency": "USD",
		})
		requireEntryError(t, patchToAcc, http.StatusConflict, apierr.MoneyAccountCurrencyLocked)

		// Cashier cannot record transfer (403).
		denyCashierTransfer := env.reqJSON(t, "cashierA1", http.MethodPost, "/api/v1/transfers", map[string]any{
			"money_account_id":    cashSiteA.ID,
			"to_money_account_id": posSiteA.ID,
			"amount":              "1000",
		})
		if denyCashierTransfer.StatusCode != http.StatusForbidden {
			t.Fatalf("cashier transfer status = %d, want 403", denyCashierTransfer.StatusCode)
		}
		_ = denyCashierTransfer.Body.Close()

		// AccountMovementReader + DeriveAccountBalance test against DB.
		reader, ok := any(env.store).(AccountMovementReader)
		if !ok {
			t.Fatal("PostgresStore does not implement AccountMovementReader")
		}
		orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
		posID := uuid.MustParse(posSiteA.ID)
		cashID := uuid.MustParse(cashSiteA.ID)

		// Seed opening & adjustment entries directly in DB (system types) plus an in/out entry (must NOT move money).
		if _, err := env.db.ExecContext(orgCtx, `
			INSERT INTO expenses.expenses (id, org_id, type, record_status, posted_at, entered_amount, amount_minor_units, purchase_at, uploader_subject, account_id, currency_code, denomination_code)
			VALUES
				($1, $5, 'opening', 'posted', now(), '100000', '1000000', now(), 'system', $6, 'IRR', 'toman'),
				($2, $5, 'adjustment', 'posted', now(), '2000', '20000', now(), 'system', $6, 'IRR', 'toman'),
				($3, $5, 'in', 'posted', now(), '9999', '99990', now(), 'system', $6, 'IRR', 'toman')`,
			uuid.New(), uuid.New(), uuid.New(), uuid.New(), testutil.OrgID, cashID); err != nil {
			// Wait: 4 placeholders vs 6 values; use exact count below.
			_ = err
		}
		for _, row := range []struct {
			typ   string
			catID *string
			amt   string
			minor string
		}{
			{"opening", nil, "100000", "1000000"},
			{"adjustment", nil, "2000", "20000"},
			{"in", &salesCat.ID, "9999", "99990"},
		} {
			var catArg any
			if row.catID != nil {
				catArg = *row.catID
			}
			if _, err := env.db.ExecContext(orgCtx, `
				INSERT INTO expenses.expenses (id, org_id, type, record_status, posted_at, category_id, entered_amount, amount_minor_units, purchase_at, uploader_subject, account_id, currency_code, denomination_code)
				VALUES ($1, $2, $3, 'posted', now(), $4, $5, $6, now(), 'system', $7, 'IRR', 'toman')`,
				uuid.New(), testutil.OrgID, row.typ, catArg, row.amt, row.minor, cashID); err != nil {
				t.Fatalf("seed %s row: %v", row.typ, err)
			}
		}

		// cashSiteA: +1000000 (opening) + 20000 (adjustment) - 150000 (outgoing_transfer) = 870000; 'in' does not count.
		cashBal, err := DeriveAccountBalance(orgCtx, reader, cashID)
		if err != nil {
			t.Fatalf("DeriveAccountBalance(cashSiteA): %v", err)
		}
		if cashBal != 870000 {
			t.Fatalf("cashSiteA derived balance = %d, want 870000", cashBal)
		}
		// posSiteA: +150000 (incoming_transfer)
		posBal, err := DeriveAccountBalance(orgCtx, reader, posID)
		if err != nil {
			t.Fatalf("DeriveAccountBalance(posSiteA): %v", err)
		}
		if posBal != 150000 {
			t.Fatalf("posSiteA derived balance = %d, want 150000", posBal)
		}

		// Voiding the transfer removes it from derived balance without writing a reversal mirror.
		trID, _ := trA["id"].(string)
		voidTr := env.reqJSON(t, "mgrA", http.MethodPost, "/api/v1/entries/"+trID+"/void", map[string]any{
			"reason":           "wrong account",
			"expected_version": 1,
		})
		if voidTr.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(voidTr.Body)
			_ = voidTr.Body.Close()
			t.Fatalf("void transfer status = %d, body = %s", voidTr.StatusCode, raw)
		}
		_ = voidTr.Body.Close()

		posBalAfterVoid, err := DeriveAccountBalance(orgCtx, reader, posID)
		if err != nil {
			t.Fatal(err)
		}
		if posBalAfterVoid != 0 {
			t.Fatalf("posSiteA balance after void = %d, want 0", posBalAfterVoid)
		}
	})

	// 6. Lines, line categories/sites, allocations, revision diff, and line category nature lock.
	t.Run("lines, allocations, revision diff, and line category lock", func(t *testing.T) {
		lineCat := createTestCategory(t, env, "Line Util", NatureOperating, DefaultCoreFieldToggles())

		// Bad allocation sum != 10000 rejected.
		badSum := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": cogsCat.ID,
			"amount":      "10000",
			"allocations": []map[string]any{
				{"site_id": env.siteA.String(), "basis_points": 5000},
				{"site_id": env.siteB.String(), "basis_points": 4000},
			},
		})
		if badSum.StatusCode != http.StatusBadRequest {
			t.Fatalf("bad allocation sum status = %d, want 400", badSum.StatusCode)
		}
		_ = badSum.Body.Close()

		// Duplicate site in allocation rejected.
		dupSite := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": cogsCat.ID,
			"amount":      "10000",
			"allocations": []map[string]any{
				{"site_id": env.siteA.String(), "basis_points": 5000},
				{"site_id": env.siteA.String(), "basis_points": 5000},
			},
		})
		if dupSite.StatusCode != http.StatusBadRequest {
			t.Fatalf("dup site allocation status = %d, want 400", dupSite.StatusCode)
		}
		_ = dupSite.Body.Close()

		// Non-null site_id with entry-level allocations rejected.
		withSiteAndAlloc := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": cogsCat.ID,
			"amount":      "10000",
			"site_id":     env.siteA.String(),
			"allocations": []map[string]any{
				{"site_id": env.siteA.String(), "basis_points": 6000},
				{"site_id": env.siteB.String(), "basis_points": 4000},
			},
		})
		if withSiteAndAlloc.StatusCode != http.StatusBadRequest {
			t.Fatalf("site_id + entry allocations status = %d, want 400", withSiteAndAlloc.StatusCode)
		}
		_ = withSiteAndAlloc.Body.Close()

		// Site-A manager cannot allocate to site B.
		denyAllocB := env.reqJSON(t, "mgrA", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": cogsCat.ID,
			"amount":      "10000",
			"site_id":     env.siteA.String(),
			"lines": []map[string]any{
				{
					"description": "shared line",
					"quantity":    1,
					"unit_price":  10000,
					"total_price": 10000,
					"allocations": []map[string]any{
						{"site_id": env.siteA.String(), "basis_points": 5000},
						{"site_id": env.siteB.String(), "basis_points": 5000},
					},
				},
			},
		})
		if denyAllocB.StatusCode != http.StatusForbidden {
			t.Fatalf("mgrA allocating to site B status = %d, want 403", denyAllocB.StatusCode)
		}
		_ = denyAllocB.Body.Close()

		// Admin creates org overhead entry with entry-level allocations (site_id is null) + line category_id.
		createdRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": cogsCat.ID,
			"amount":      "10000",
			"allocations": []map[string]any{
				{"site_id": env.siteA.String(), "basis_points": 7000},
				{"site_id": env.siteB.String(), "basis_points": 3000},
			},
			"lines": []map[string]any{
				{
					"category_id": lineCat.ID,
					"description": "overhead item",
					"quantity":    1,
					"unit_price":  10000,
					"total_price": 10000,
				},
			},
		})
		if createdRes.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(createdRes.Body)
			_ = createdRes.Body.Close()
			t.Fatalf("create allocated entry status = %d, body = %s", createdRes.StatusCode, raw)
		}
		var allocEntry map[string]any
		_ = json.NewDecoder(createdRes.Body).Decode(&allocEntry)
		_ = createdRes.Body.Close()
		allocID := allocEntry["id"].(string)
		if allocEntry["site_id"] != nil {
			t.Fatalf("allocated entry site_id = %v, want nil", allocEntry["site_id"])
		}

		// Site-scoped mgrAB does NOT see org-overhead entry (site_id IS NULL) in GET /entries or GET /entries/:id.
		mgrList := env.req(t, "mgrAB", http.MethodGet, "/api/v1/entries", "", "")
		var mgrPage struct {
			Items []map[string]any `json:"items"`
		}
		_ = json.NewDecoder(mgrList.Body).Decode(&mgrPage)
		_ = mgrList.Body.Close()
		for _, item := range mgrPage.Items {
			if item["id"] == allocID {
				t.Fatalf("site-scoped caller saw org overhead entry %s", allocID)
			}
		}
		mgrGet := env.req(t, "mgrAB", http.MethodGet, "/api/v1/entries/"+allocID, "", "")
		if mgrGet.StatusCode != http.StatusForbidden {
			t.Fatalf("site-scoped GET org overhead entry status = %d, want 403", mgrGet.StatusCode)
		}
		_ = mgrGet.Body.Close()

		// Line category nature is locked!
		lockRes := env.reqJSON(t, "admin", http.MethodPatch, "/api/v1/expense-categories/"+lineCat.ID, map[string]any{
			"nature": "assets",
		})
		requireEntryError(t, lockRes, http.StatusConflict, apierr.ExpenseCategoryNatureLocked)

		// PUT /entries/:id requires expected_version and replaces allocations as a whole set + diffs in revision.
		missingVer := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/entries/"+allocID, map[string]any{
			"title": "no version",
		})
		if missingVer.StatusCode != http.StatusBadRequest {
			t.Fatalf("PUT without expected_version status = %d, want 400", missingVer.StatusCode)
		}
		_ = missingVer.Body.Close()

		staleVer := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/entries/"+allocID, map[string]any{
			"title":            "stale",
			"expected_version": 99,
		})
		requireEntryError(t, staleVer, http.StatusConflict, apierr.ExpenseVersionConflict)

		changeType := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/entries/"+allocID, map[string]any{
			"type":             "in",
			"expected_version": 1,
		})
		if changeType.StatusCode != http.StatusBadRequest {
			t.Fatalf("PUT changing posted type status = %d, want 400", changeType.StatusCode)
		}
		_ = changeType.Body.Close()

		updateRes := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/entries/"+allocID, map[string]any{
			"expected_version": 1,
			"allocations": []map[string]any{
				{"site_id": env.siteA.String(), "basis_points": 5000},
				{"site_id": env.siteB.String(), "basis_points": 5000},
			},
		})
		if updateRes.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(updateRes.Body)
			_ = updateRes.Body.Close()
			t.Fatalf("update allocations status = %d, body = %s", updateRes.StatusCode, raw)
		}
		_ = updateRes.Body.Close()

		revRes := env.req(t, "admin", http.MethodGet, "/api/v1/expenses/"+allocID+"/revisions/2", "", "")
		if revRes.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(revRes.Body)
			_ = revRes.Body.Close()
			t.Fatalf("get revision 2 status = %d, body = %s", revRes.StatusCode, raw)
		}
		var rev Revision
		_ = json.NewDecoder(revRes.Body).Decode(&rev)
		_ = revRes.Body.Close()
		foundAllocDiff := false
		for _, ch := range rev.Changes {
			if ch.Field == "allocations" {
				foundAllocDiff = true
				break
			}
		}
		if !foundAllocDiff {
			t.Fatalf("revision 2 changes = %+v, want allocations diff", rev.Changes)
		}
	})

	// 7. .own permissions (cashier), void permission, and PeriodChecker.
	t.Run("own filter, void permission, and period lock", func(t *testing.T) {
		c1Res := env.reqJSON(t, "cashierA1", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": cogsCat.ID,
			"amount":      "3000",
			"site_id":     env.siteA.String(),
			"title":       "Cashier 1 entry",
		})
		if c1Res.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(c1Res.Body)
			_ = c1Res.Body.Close()
			t.Fatalf("cashierA1 create entry status = %d, body = %s", c1Res.StatusCode, raw)
		}
		var c1Entry map[string]any
		_ = json.NewDecoder(c1Res.Body).Decode(&c1Entry)
		_ = c1Res.Body.Close()
		c1ID := c1Entry["id"].(string)

		c2Res := env.reqJSON(t, "cashierA2", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": cogsCat.ID,
			"amount":      "4000",
			"site_id":     env.siteA.String(),
			"title":       "Cashier 2 entry",
		})
		if c2Res.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(c2Res.Body)
			_ = c2Res.Body.Close()
			t.Fatalf("cashierA2 create entry status = %d, body = %s", c2Res.StatusCode, raw)
		}
		var c2Entry map[string]any
		_ = json.NewDecoder(c2Res.Body).Decode(&c2Entry)
		_ = c2Res.Body.Close()
		c2ID := c2Entry["id"].(string)

		// Cashier A1 lists /entries and /expenses: sees ONLY own entry (c1ID), NOT c2ID.
		for _, path := range []string{"/api/v1/entries", "/api/v1/expenses"} {
			lRes := env.req(t, "cashierA1", http.MethodGet, path, "", "")
			if lRes.StatusCode != http.StatusOK {
				t.Fatalf("cashier list %s status = %d", path, lRes.StatusCode)
			}
			var page struct {
				Items []map[string]any `json:"items"`
			}
			_ = json.NewDecoder(lRes.Body).Decode(&page)
			_ = lRes.Body.Close()
			if len(page.Items) != 1 || page.Items[0]["id"] != c1ID {
				t.Fatalf("cashier list %s = %+v, want only %s", path, page.Items, c1ID)
			}
		}

		// Cashier A1 gets 404 on cashier A2's entry via /entries/:id, /expenses/:id, PUT.
		for _, tc := range []struct {
			method string
			path   string
			body   string
		}{
			{http.MethodGet, "/api/v1/entries/" + c2ID, ""},
			{http.MethodGet, "/api/v1/expenses/" + c2ID, ""},
			{http.MethodPut, "/api/v1/entries/" + c2ID, `{"title":"hijack","expected_version":1}`},
			{http.MethodPut, "/api/v1/expenses/" + c2ID, `{"title":"hijack"}`},
		} {
			r := env.req(t, "cashierA1", tc.method, tc.path, tc.body, "application/json")
			if r.StatusCode != http.StatusNotFound {
				raw, _ := io.ReadAll(r.Body)
				_ = r.Body.Close()
				t.Fatalf("cashierA1 %s %s status = %d, want 404; body = %s", tc.method, tc.path, r.StatusCode, raw)
			}
			_ = r.Body.Close()
		}

		// Cashier A1 drafts: creates own draft, cashier A2 gets 404 on GET/PUT/POST/DELETE.
		dRes := env.reqJSON(t, "cashierA1", http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
			"title":   "cashier1 draft",
			"site_id": env.siteA.String(),
		})
		if dRes.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(dRes.Body)
			_ = dRes.Body.Close()
			t.Fatalf("cashierA1 create draft status = %d, body = %s", dRes.StatusCode, raw)
		}
		var d1 ExpenseDraft
		_ = json.NewDecoder(dRes.Body).Decode(&d1)
		_ = dRes.Body.Close()

		for _, tc := range []struct {
			method string
			path   string
			body   string
		}{
			{http.MethodGet, "/api/v1/expenses/drafts/" + d1.ID, ""},
			{http.MethodPut, "/api/v1/expenses/drafts/" + d1.ID, `{"title":"nope"}`},
			{http.MethodPost, "/api/v1/expenses/drafts/" + d1.ID + "/post", `{}`},
			{http.MethodDelete, "/api/v1/expenses/drafts/" + d1.ID, ""},
		} {
			r := env.req(t, "cashierA2", tc.method, tc.path, tc.body, "application/json")
			if r.StatusCode != http.StatusNotFound {
				t.Fatalf("cashierA2 %s %s status = %d, want 404", tc.method, tc.path, r.StatusCode)
			}
			_ = r.Body.Close()
		}

		// Cashier cannot void (403).
		for _, voidPath := range []string{"/api/v1/entries/" + c1ID + "/void", "/api/v1/expenses/" + c1ID + "/void"} {
			vRes := env.reqJSON(t, "cashierA1", http.MethodPost, voidPath, map[string]any{"reason": "forbidden"})
			if vRes.StatusCode != http.StatusForbidden {
				t.Fatalf("cashier void %s status = %d, want 403", voidPath, vRes.StatusCode)
			}
			_ = vRes.Body.Close()
		}

		// Custom role with finance.entries.export + finance.entries.read.own only exports own entries!
		orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
		if err := identity.NewPostgresAccessStore(env.db).CreateRoleDefinition(orgCtx, identity.RoleDefinition{
			Key:         "own-exporter",
			Name:        "Own Exporter",
			Permissions: []authorization.Permission{identity.PermFinanceEntriesExport, identity.PermFinanceEntriesReadOwn},
		}, "test"); err != nil {
			t.Fatal(err)
		}
		if _, err := env.db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,'entry-cashier-a1','own-exporter','site',$2) ON CONFLICT DO NOTHING`,
			testutil.OrgID, env.siteA.String()); err != nil {
			t.Fatal(err)
		}
		csvRes := env.req(t, "cashierA1", http.MethodGet, "/api/v1/expenses/export.csv", "", "")
		if csvRes.StatusCode != http.StatusOK {
			t.Fatalf("own-exporter csv status = %d", csvRes.StatusCode)
		}
		rows, _ := csv.NewReader(csvRes.Body).ReadAll()
		_ = csvRes.Body.Close()
		if len(rows) != 2 {
			t.Fatalf("own-exporter csv rows = %d, want 2 (header + own entry)", len(rows))
		}

		// PeriodChecker blocks entry write and void in closed period.
		closedAt := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
		env.periods.setClosed(func(at time.Time) bool {
			return at.Before(time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC))
		})
		closedCreate := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": cogsCat.ID,
			"amount":      "1000",
			"occurred_at": closedAt.Format(time.RFC3339),
		})
		requireEntryError(t, closedCreate, http.StatusForbidden, apierr.PeriodClosed)

		// Open period, create entry in Oct, then close Oct and refuse void.
		env.periods.setClosed(nil)
		octRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":        "out",
			"category_id": cogsCat.ID,
			"amount":      "1000",
			"site_id":     env.siteA.String(),
			"occurred_at": closedAt.Format(time.RFC3339),
		})
		if octRes.StatusCode != http.StatusCreated {
			t.Fatalf("oct create status = %d", octRes.StatusCode)
		}
		var octEntry map[string]any
		_ = json.NewDecoder(octRes.Body).Decode(&octEntry)
		_ = octRes.Body.Close()
		octID := octEntry["id"].(string)

		env.periods.setClosed(func(at time.Time) bool {
			return at.Before(time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC))
		})
		closedVoid := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries/"+octID+"/void", map[string]any{
			"reason":           "period closed",
			"expected_version": 1,
		})
		requireEntryError(t, closedVoid, http.StatusForbidden, apierr.PeriodClosed)
	})
}

func TestMigratedExpensesAndAliasParity(t *testing.T) {
	env := newEntryTestEnv(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	// Legacy write through /api/v1/expenses with provider_id also sets counterparty_party_id.
	provRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/providers", map[string]any{
		"name": "Alias Supplier",
	})
	if provRes.StatusCode != http.StatusCreated {
		t.Fatalf("create provider status = %d", provRes.StatusCode)
	}
	var prov Provider
	_ = json.NewDecoder(provRes.Body).Decode(&prov)
	_ = provRes.Body.Close()

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("title", "Migrated Alias Out")
	_ = mw.WriteField("category_id", "c1111111-1111-1111-1111-111111111111")
	_ = mw.WriteField("amount", "25000")
	_ = mw.WriteField("provider_id", prov.ID)
	_ = mw.WriteField("site_id", env.siteA.String())
	_ = mw.Close()

	expRes := env.req(t, "admin", http.MethodPost, "/api/v1/expenses", buf.String(), mw.FormDataContentType())
	if expRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(expRes.Body)
		_ = expRes.Body.Close()
		t.Fatalf("POST /expenses status = %d, body = %s", expRes.StatusCode, raw)
	}
	legacyExp := decodeExpense(t, expRes)

	var gotType string
	var gotCounterparty sql.NullString
	if err := env.db.QueryRowContext(orgCtx, `SELECT type, counterparty_party_id::text FROM expenses.expenses WHERE org_id=$1 AND id=$2`, testutil.OrgID, legacyExp.ID).Scan(&gotType, &gotCounterparty); err != nil {
		t.Fatal(err)
	}
	if gotType != "out" || !gotCounterparty.Valid || gotCounterparty.String != prov.ID {
		t.Fatalf("stored type=%q counterparty=%+v, want out and %s", gotType, gotCounterparty, prov.ID)
	}

	// Same UUID is returned by /api/v1/entries/:id and matches core fields.
	entryGet := env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+legacyExp.ID, "", "")
	if entryGet.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(entryGet.Body)
		_ = entryGet.Body.Close()
		t.Fatalf("GET /entries/%s status = %d, body = %s", legacyExp.ID, entryGet.StatusCode, raw)
	}
	var entryBody map[string]any
	_ = json.NewDecoder(entryGet.Body).Decode(&entryBody)
	_ = entryGet.Body.Close()
	if entryBody["id"] != legacyExp.ID || entryBody["type"] != "out" || entryBody["amount_minor_units"] != legacyExp.AmountMinorUnits || entryBody["counterparty_party_id"] != prov.ID {
		t.Fatalf("/entries/%s = %+v, want parity with legacy %+v", legacyExp.ID, entryBody, legacyExp)
	}

	// Non-out entries (in, transfer) are excluded from /api/v1/expenses list, get, put, void, payments, revisions.
	salesCat := createTestCategory(t, env, "Alias Sales", NatureSales, DefaultCoreFieldToggles())
	inRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "in",
		"category_id": salesCat.ID,
		"amount":      "10000",
		"site_id":     env.siteA.String(),
		"title":       "Hidden from /expenses",
	})
	if inRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(inRes.Body)
		_ = inRes.Body.Close()
		t.Fatalf("POST /entries in status = %d, body = %s", inRes.StatusCode, raw)
	}
	var inEntry map[string]any
	_ = json.NewDecoder(inRes.Body).Decode(&inEntry)
	_ = inRes.Body.Close()
	inID := inEntry["id"].(string)

	aliasList := env.req(t, "admin", http.MethodGet, "/api/v1/expenses", "", "")
	var aliasPage pagination.Result[Expense]
	_ = json.NewDecoder(aliasList.Body).Decode(&aliasPage)
	_ = aliasList.Body.Close()
	if aliasPage.Total != 1 || aliasPage.Items[0].ID != legacyExp.ID {
		t.Fatalf("/expenses list leaked non-out entry: %+v", aliasPage.Items)
	}

	for _, tc := range []struct {
		method, path, body string
	}{
		{http.MethodGet, "/api/v1/expenses/" + inID, ""},
		{http.MethodPut, "/api/v1/expenses/" + inID, `{"title":"tamper"}`},
		{http.MethodPost, "/api/v1/expenses/" + inID + "/void", `{"reason":"tamper"}`},
		{http.MethodPost, "/api/v1/expenses/" + inID + "/payments", `{"amount":"100","method":"cash"}`},
		{http.MethodGet, "/api/v1/expenses/" + inID + "/revisions", ""},
	} {
		r := env.req(t, "admin", tc.method, tc.path, tc.body, "application/json")
		if r.StatusCode != http.StatusNotFound {
			t.Fatalf("%s %s on 'in' entry status = %d, want 404", tc.method, tc.path, r.StatusCode)
		}
		_ = r.Body.Close()
	}
}

func TestEntryDescriberMaskingAndScope(t *testing.T) {
	env := newEntryTestEnv(t)
	describer, ok := any(env.store).(refs.Describer)
	if !ok {
		t.Fatal("PostgresStore does not implement refs.Describer")
	}

	cogsCat := createTestCategory(t, env, "Describer COGS", NatureCostOfSales, DefaultCoreFieldToggles())

	// Cashier A1 creates an entry at site A; admin creates one at site B.
	c1Res := env.reqJSON(t, "cashierA1", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": cogsCat.ID,
		"amount":      "12000",
		"site_id":     env.siteA.String(),
		"title":       "Site A Cashier Entry",
	})
	if c1Res.StatusCode != http.StatusCreated {
		t.Fatalf("create site A entry status = %d", c1Res.StatusCode)
	}
	var eA map[string]any
	_ = json.NewDecoder(c1Res.Body).Decode(&eA)
	_ = c1Res.Body.Close()

	bRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": cogsCat.ID,
		"amount":      "45000",
		"site_id":     env.siteB.String(),
		"title":       "Site B Admin Entry",
	})
	if bRes.StatusCode != http.StatusCreated {
		t.Fatalf("create site B entry status = %d", bRes.StatusCode)
	}
	var eB map[string]any
	_ = json.NewDecoder(bRes.Body).Decode(&eB)
	_ = bRes.Body.Close()

	// Admin also creates another entry at site A (cashierA1 must NOT see it).
	aAdminRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": cogsCat.ID,
		"amount":      "30000",
		"site_id":     env.siteA.String(),
		"title":       "Site A Admin Entry",
	})
	if aAdminRes.StatusCode != http.StatusCreated {
		t.Fatalf("create site A admin entry status = %d", aAdminRes.StatusCode)
	}
	var eAAdmin map[string]any
	_ = json.NewDecoder(aAdminRes.Body).Decode(&eAAdmin)
	_ = aAdminRes.Body.Close()

	batch := []refs.Ref{
		{Module: "finance", Type: "entry", ID: uuid.MustParse(eA["id"].(string)), Version: 1},
		{Module: "finance", Type: "entry", ID: uuid.MustParse(eAAdmin["id"].(string)), Version: 1},
		{Module: "finance", Type: "entry", ID: uuid.MustParse(eB["id"].(string)), Version: 1},
	}
	callerCtx := func(subject string) context.Context {
		ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
		if subject != "" {
			ctx = middleware.WithSubject(ctx, subject)
			ctx = identity.WithAuthorization(ctx, env.authorizer, authorization.Principal{
				Subject: subject,
				OrgID:   testutil.OrgID.String(),
			})
		}
		return ctx
	}

	// Admin sees all 3.
	adminSummaries, err := describer.DescribeMany(callerCtx("entry-admin"), batch)
	if err != nil {
		t.Fatalf("admin DescribeMany: %v", err)
	}
	for i, s := range adminSummaries {
		if !s.Accessible || s.Amount == nil || s.Label == refs.GenericRestrictedLabel || s.Path == "" {
			t.Fatalf("admin[%d] = %+v, want accessible", i, s)
		}
	}

	// Site-A manager sees eA and eAAdmin, masks eB.
	mgrSummaries, err := describer.DescribeMany(callerCtx("entry-site-mgr-a"), batch)
	if err != nil {
		t.Fatalf("mgrA DescribeMany: %v", err)
	}
	if !mgrSummaries[0].Accessible || !mgrSummaries[1].Accessible {
		t.Fatalf("mgrA should see site A entries: %+v", mgrSummaries)
	}
	if mgrSummaries[2].Accessible || mgrSummaries[2].Amount != nil || mgrSummaries[2].Label != refs.GenericRestrictedLabel || mgrSummaries[2].Path != "" {
		t.Fatalf("mgrA[2] = %+v, want masked", mgrSummaries[2])
	}

	// Cashier A1 sees ONLY own eA; eAAdmin and eB are masked!
	cashierSummaries, err := describer.DescribeMany(callerCtx("entry-cashier-a1"), batch)
	if err != nil {
		t.Fatalf("cashierA1 DescribeMany: %v", err)
	}
	if !cashierSummaries[0].Accessible || cashierSummaries[0].Amount == nil {
		t.Fatalf("cashierA1[0] = %+v, want accessible own entry", cashierSummaries[0])
	}
	for _, idx := range []int{1, 2} {
		if cashierSummaries[idx].Accessible || cashierSummaries[idx].Amount != nil || cashierSummaries[idx].Label != refs.GenericRestrictedLabel || cashierSummaries[idx].Path != "" {
			t.Fatalf("cashierA1[%d] = %+v, want masked", idx, cashierSummaries[idx])
		}
	}

	// Staff (no finance permissions) and missing principal get all masked.
	for _, subj := range []string{"entry-staff", ""} {
		denied, err := describer.DescribeMany(callerCtx(subj), batch)
		if err != nil {
			t.Fatalf("subject %q DescribeMany: %v", subj, err)
		}
		for i, s := range denied {
			if s.Accessible || s.Amount != nil || s.Label != refs.GenericRestrictedLabel || s.Path != "" {
				t.Fatalf("subject %q[%d] = %+v, want masked", subj, i, s)
			}
		}
	}

	// Drafts are not accessible via /entries/{id}, so DescribeMany returns a restricted summary even for admin.
	draftRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
		"title":   "Describer Draft",
		"site_id": env.siteA.String(),
	})
	if draftRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(draftRes.Body)
		_ = draftRes.Body.Close()
		t.Fatalf("create draft status = %d, body = %s", draftRes.StatusCode, raw)
	}
	var draft ExpenseDraft
	_ = json.NewDecoder(draftRes.Body).Decode(&draft)
	_ = draftRes.Body.Close()
	draftSummaries, err := describer.DescribeMany(callerCtx("entry-admin"), []refs.Ref{
		{Module: "finance", Type: "entry", ID: uuid.MustParse(draft.ID), Version: 1},
	})
	if err != nil {
		t.Fatalf("admin DescribeMany draft: %v", err)
	}
	if len(draftSummaries) != 1 || draftSummaries[0].Accessible || draftSummaries[0].Amount != nil || draftSummaries[0].Label != refs.GenericRestrictedLabel || draftSummaries[0].Path != "" {
		t.Fatalf("draft summary = %+v, want restricted summary", draftSummaries)
	}
}

func TestEntryAllocationsPreserveLineAndEntrySets(t *testing.T) {
	env := newEntryTestEnv(t)
	cogsCat := createTestCategory(t, env, "Alloc COGS", NatureCostOfSales, DefaultCoreFieldToggles())

	fcRes := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/expenses/field-config", map[string]any{
		"expense_lines_enabled": true,
		"fields":                []any{},
	})
	_ = fcRes.Body.Close()
	if fcRes.StatusCode != http.StatusOK {
		t.Fatalf("enable lines status = %d", fcRes.StatusCode)
	}

	createRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": cogsCat.ID,
		"amount":      "10000",
		"allocations": []map[string]any{
			{"site_id": env.siteA.String(), "basis_points": 7000},
			{"site_id": env.siteB.String(), "basis_points": 3000},
		},
		"lines": []map[string]any{
			{
				"description": "shared line",
				"quantity":    1,
				"unit_price":  10000,
				"total_price": 10000,
				"allocations": []map[string]any{
					{"site_id": env.siteA.String(), "basis_points": 5000},
					{"site_id": env.siteB.String(), "basis_points": 5000},
				},
			},
		},
	})
	if createRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(createRes.Body)
		_ = createRes.Body.Close()
		t.Fatalf("create entry status = %d, body = %s", createRes.StatusCode, raw)
	}
	var created Entry
	_ = json.NewDecoder(createRes.Body).Decode(&created)
	_ = createRes.Body.Close()

	assertAllocPair := func(label string, allocs []EntryAllocation, wantA, wantB int) {
		t.Helper()
		if len(allocs) != 2 {
			t.Fatalf("%s allocations len = %d (%+v), want 2", label, len(allocs), allocs)
		}
		got := map[string]int{}
		for _, a := range allocs {
			got[a.SiteID] = a.BasisPoints
		}
		if got[env.siteA.String()] != wantA || got[env.siteB.String()] != wantB {
			t.Fatalf("%s allocations = %+v, want siteA=%d siteB=%d", label, got, wantA, wantB)
		}
	}

	getRes := env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+created.ID, "", "")
	if getRes.StatusCode != http.StatusOK {
		t.Fatalf("GET entry status = %d", getRes.StatusCode)
	}
	var fetched Entry
	_ = json.NewDecoder(getRes.Body).Decode(&fetched)
	_ = getRes.Body.Close()
	assertAllocPair("initial entry", fetched.Allocations, 7000, 3000)
	if len(fetched.Lines) != 1 {
		t.Fatalf("initial lines len = %d, want 1", len(fetched.Lines))
	}
	assertAllocPair("initial line", fetched.Lines[0].Allocations, 5000, 5000)

	// PUT sending only entry-level allocations keeps line allocations unchanged.
	putAllocRes := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/entries/"+created.ID, map[string]any{
		"expected_version": 1,
		"allocations": []map[string]any{
			{"site_id": env.siteA.String(), "basis_points": 4000},
			{"site_id": env.siteB.String(), "basis_points": 6000},
		},
	})
	if putAllocRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(putAllocRes.Body)
		_ = putAllocRes.Body.Close()
		t.Fatalf("PUT allocations status = %d, body = %s", putAllocRes.StatusCode, raw)
	}
	var afterAlloc Entry
	_ = json.NewDecoder(putAllocRes.Body).Decode(&afterAlloc)
	_ = putAllocRes.Body.Close()
	assertAllocPair("after alloc PUT entry", afterAlloc.Allocations, 4000, 6000)
	if len(afterAlloc.Lines) != 1 {
		t.Fatalf("after alloc PUT lines len = %d, want 1", len(afterAlloc.Lines))
	}
	assertAllocPair("after alloc PUT line", afterAlloc.Lines[0].Allocations, 5000, 5000)

	// PUT sending only lines (same line, no allocations) keeps entry-level allocations unchanged.
	putLinesRes := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/entries/"+created.ID, map[string]any{
		"expected_version": 2,
		"lines": []map[string]any{
			{
				"description": "shared line",
				"quantity":    1,
				"unit_price":  10000,
				"total_price": 10000,
			},
		},
	})
	if putLinesRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(putLinesRes.Body)
		_ = putLinesRes.Body.Close()
		t.Fatalf("PUT lines status = %d, body = %s", putLinesRes.StatusCode, raw)
	}
	var afterLines Entry
	_ = json.NewDecoder(putLinesRes.Body).Decode(&afterLines)
	_ = putLinesRes.Body.Close()
	assertAllocPair("after lines PUT entry", afterLines.Allocations, 4000, 6000)
}

func TestEntryRestoreRevisionPreservesNewFields(t *testing.T) {
	env := newEntryTestEnv(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	toggles := DefaultCoreFieldToggles()
	toggles.Counterparty = FieldOptional
	toggles.Person = FieldOptional
	toggles.Period = FieldOptional
	toggles.Site = FieldOptional
	cat := createTestCategory(t, env, "Restore Entry Cat", NatureOperating, toggles)

	supplier2, err := env.partyStore.CreateParty(orgCtx, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده دوم", Roles: []parties.RoleInput{{Role: parties.RoleSupplier}}, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	person2, err := env.partyStore.CreateParty(orgCtx, parties.CreatePartyInput{
		Kind: parties.KindPerson, DisplayName: "رضا کریمی", Roles: []parties.RoleInput{{Role: parties.RoleStaff}}, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	createRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":                  "out",
		"category_id":           cat.ID,
		"amount":                "20000",
		"counterparty_party_id": env.supplierID.String(),
		"person_party_id":       env.personID.String(),
		"period_from":           "2026-11-01",
		"period_to":             "2026-11-30",
		"allocations": []map[string]any{
			{"site_id": env.siteA.String(), "basis_points": 6000},
			{"site_id": env.siteB.String(), "basis_points": 4000},
		},
	})
	if createRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(createRes.Body)
		_ = createRes.Body.Close()
		t.Fatalf("create entry status = %d, body = %s", createRes.StatusCode, raw)
	}
	var created Entry
	_ = json.NewDecoder(createRes.Body).Decode(&created)
	_ = createRes.Body.Close()

	putRes := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/entries/"+created.ID, map[string]any{
		"expected_version":      1,
		"counterparty_party_id": supplier2.ID.String(),
		"person_party_id":       person2.ID.String(),
		"period_from":           "2026-12-01",
		"period_to":             "2026-12-15",
		"allocations": []map[string]any{
			{"site_id": env.siteA.String(), "basis_points": 2500},
			{"site_id": env.siteB.String(), "basis_points": 7500},
		},
	})
	if putRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(putRes.Body)
		_ = putRes.Body.Close()
		t.Fatalf("PUT entry status = %d, body = %s", putRes.StatusCode, raw)
	}
	_ = putRes.Body.Close()

	restoreRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/"+created.ID+"/revisions/1/restore", map[string]any{
		"expected_version": 2,
	})
	if restoreRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(restoreRes.Body)
		_ = restoreRes.Body.Close()
		t.Fatalf("restore revision 1 status = %d, body = %s", restoreRes.StatusCode, raw)
	}
	_ = restoreRes.Body.Close()

	getRes := env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+created.ID, "", "")
	if getRes.StatusCode != http.StatusOK {
		t.Fatalf("GET restored entry status = %d", getRes.StatusCode)
	}
	var restored Entry
	_ = json.NewDecoder(getRes.Body).Decode(&restored)
	_ = getRes.Body.Close()

	if restored.CounterpartyPartyID == nil || *restored.CounterpartyPartyID != env.supplierID.String() {
		t.Fatalf("restored counterparty_party_id = %v, want %s", restored.CounterpartyPartyID, env.supplierID)
	}
	if restored.PersonPartyID == nil || *restored.PersonPartyID != env.personID.String() {
		t.Fatalf("restored person_party_id = %v, want %s", restored.PersonPartyID, env.personID)
	}
	if restored.PeriodFrom == nil || *restored.PeriodFrom != "2026-11-01" || restored.PeriodTo == nil || *restored.PeriodTo != "2026-11-30" {
		t.Fatalf("restored period = (%v, %v), want (2026-11-01, 2026-11-30)", restored.PeriodFrom, restored.PeriodTo)
	}
	if len(restored.Allocations) != 2 {
		t.Fatalf("restored allocations len = %d (%+v), want 2", len(restored.Allocations), restored.Allocations)
	}
	gotAllocs := map[string]int{}
	for _, a := range restored.Allocations {
		gotAllocs[a.SiteID] = a.BasisPoints
	}
	if gotAllocs[env.siteA.String()] != 6000 || gotAllocs[env.siteB.String()] != 4000 {
		t.Fatalf("restored allocations = %+v, want siteA=6000 siteB=4000", gotAllocs)
	}

	readRev := func(rev int) Revision {
		t.Helper()
		r := env.req(t, "admin", http.MethodGet, "/api/v1/expenses/"+created.ID+"/revisions/"+strconvItoa(rev), "", "")
		if r.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(r.Body)
			_ = r.Body.Close()
			t.Fatalf("GET revision %d status = %d, body = %s", rev, r.StatusCode, raw)
		}
		var out Revision
		_ = json.NewDecoder(r.Body).Decode(&out)
		_ = r.Body.Close()
		return out
	}
	rev1 := readRev(1)
	rev3 := readRev(3)
	if diff := revisions.Diff(rev1.Snapshot, rev3.Snapshot); len(diff) != 0 {
		t.Fatalf("revision 3 snapshot differs from revision 1: %+v", diff)
	}
}

func strconvItoa(v int) string {
	if v == 1 {
		return "1"
	}
	if v == 3 {
		return "3"
	}
	return ""
}

func TestLegacyExpenseUpdateRejectsSiteOnAllocatedEntry(t *testing.T) {
	env := newEntryTestEnv(t)
	cogsCat := createTestCategory(t, env, "Legacy Site Guard", NatureCostOfSales, DefaultCoreFieldToggles())

	createRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": cogsCat.ID,
		"amount":      "15000",
		"allocations": []map[string]any{
			{"site_id": env.siteA.String(), "basis_points": 7000},
			{"site_id": env.siteB.String(), "basis_points": 3000},
		},
	})
	if createRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(createRes.Body)
		_ = createRes.Body.Close()
		t.Fatalf("create entry status = %d, body = %s", createRes.StatusCode, raw)
	}
	var created Entry
	_ = json.NewDecoder(createRes.Body).Decode(&created)
	_ = createRes.Body.Close()

	putRes := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/expenses/"+created.ID, map[string]any{
		"site_id":          env.siteA.String(),
		"expected_version": 1,
	})
	requireEntryError(t, putRes, http.StatusBadRequest, apierr.EntryAllocationInvalid)
}

func TestEntryPatchRoute(t *testing.T) {
	env := newEntryTestEnv(t)
	cogsCat := createTestCategory(t, env, "Patch COGS", NatureCostOfSales, DefaultCoreFieldToggles())

	createRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": cogsCat.ID,
		"amount":      "10000",
		"site_id":     env.siteA.String(),
		"title":       "Before patch",
	})
	if createRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(createRes.Body)
		_ = createRes.Body.Close()
		t.Fatalf("create entry status = %d, body = %s", createRes.StatusCode, raw)
	}
	var created Entry
	_ = json.NewDecoder(createRes.Body).Decode(&created)
	_ = createRes.Body.Close()

	patchRes := env.reqJSON(t, "admin", http.MethodPatch, "/api/v1/entries/"+created.ID, map[string]any{
		"title":            "After patch",
		"expected_version": 1,
	})
	if patchRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(patchRes.Body)
		_ = patchRes.Body.Close()
		t.Fatalf("PATCH /entries/%s status = %d, body = %s", created.ID, patchRes.StatusCode, raw)
	}
	var patched Entry
	_ = json.NewDecoder(patchRes.Body).Decode(&patched)
	_ = patchRes.Body.Close()
	if patched.Title == nil || *patched.Title != "After patch" || patched.Version != 2 {
		t.Fatalf("patched = %+v, want title='After patch' version=2", patched)
	}
}

func (e *entryTestEnv) reqMultipart(t *testing.T, who, method, path string, fields map[string]string, fileField, filename string, payload []byte) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if fileField != "" && filename != "" {
		fw, err := mw.CreateFormFile(fileField, filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(payload); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return e.req(t, who, method, path, buf.String(), mw.FormDataContentType())
}

func TestEntryRevisionsAndRestoreForOutInAndTransfer(t *testing.T) {
	env := newEntryTestEnv(t)

	cashSiteA := createTestMoneyAccount(t, env, KindCashBox, "صندوق تاریخچه الف", &env.siteA, nil)
	posSiteA := createTestMoneyAccount(t, env, KindPOSTerminal, "کارتخوان تاریخچه الف", &env.siteA, nil)
	cashSiteB := createTestMoneyAccount(t, env, KindCashBox, "صندوق تاریخچه ب", &env.siteB, nil)

	salesCat := createTestCategory(t, env, "History Sales", NatureSales, DefaultCoreFieldToggles())
	cogsCat := createTestCategory(t, env, "History COGS", NatureCostOfSales, DefaultCoreFieldToggles())

	readRevPage := func(who, entryID string) pagination.Result[Revision] {
		t.Helper()
		res := env.req(t, who, http.MethodGet, "/api/v1/entries/"+entryID+"/revisions", "", "")
		if res.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			t.Fatalf("GET /entries/%s/revisions = %d, body = %s", entryID, res.StatusCode, raw)
		}
		var page pagination.Result[Revision]
		if err := json.NewDecoder(res.Body).Decode(&page); err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		return page
	}

	readRevDetail := func(who, entryID string, rev int) Revision {
		t.Helper()
		path := "/api/v1/entries/" + entryID + "/revisions/" + strconv.Itoa(rev)
		res := env.req(t, who, http.MethodGet, path, "", "")
		if res.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			t.Fatalf("GET %s = %d, body = %s", path, res.StatusCode, raw)
		}
		var out Revision
		if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		return out
	}

	restoreRev := func(who, entryID string, rev, expectedVersion int) Entry {
		t.Helper()
		path := "/api/v1/entries/" + entryID + "/revisions/" + strconv.Itoa(rev) + "/restore"
		res := env.reqJSON(t, who, http.MethodPost, path, map[string]any{
			"expected_version": expectedVersion,
		})
		if res.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			t.Fatalf("POST %s = %d, body = %s", path, res.StatusCode, raw)
		}
		var out Entry
		if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		return out
	}

	// 1. Out entry via /api/v1/entries/:id/revisions (and /expenses/:id/revisions alias).
	outCreate := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":             "out",
		"category_id":      cogsCat.ID,
		"amount":           "50000",
		"title":            "out v1",
		"money_account_id": cashSiteA.ID,
		"site_id":          env.siteA.String(),
	})
	if outCreate.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(outCreate.Body)
		_ = outCreate.Body.Close()
		t.Fatalf("create out entry = %d, body = %s", outCreate.StatusCode, raw)
	}
	var outEntry Entry
	_ = json.NewDecoder(outCreate.Body).Decode(&outEntry)
	_ = outCreate.Body.Close()

	outEdit := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/entries/"+outEntry.ID, map[string]any{
		"expected_version": 1,
		"title":            "out v2",
		"amount":           "75000",
	})
	if outEdit.StatusCode != http.StatusOK {
		t.Fatalf("edit out entry = %d", outEdit.StatusCode)
	}
	_ = outEdit.Body.Close()

	outPage := readRevPage("admin", outEntry.ID)
	if outPage.Total != 2 || len(outPage.Items) != 2 || outPage.Items[0].Revision != 2 {
		t.Fatalf("out revisions = %+v", outPage)
	}
	outRestored := restoreRev("accountant", outEntry.ID, 1, 2)
	if outRestored.Version != 3 || outRestored.Title == nil || *outRestored.Title != "out v1" || trimToman(outRestored.EnteredAmount) != "50000" {
		t.Fatalf("restored out entry = %+v", outRestored)
	}
	outRev3 := readRevDetail("admin", outEntry.ID, 3)
	if outRev3.Action != "restored" || outRev3.RestoredFrom == nil || *outRev3.RestoredFrom != 1 {
		t.Fatalf("out rev 3 = %+v", outRev3)
	}
	// Legacy /expenses/:id/revisions alias works for out entries.
	legacyOut := env.req(t, "admin", http.MethodGet, "/api/v1/expenses/"+outEntry.ID+"/revisions", "", "")
	_ = legacyOut.Body.Close()
	if legacyOut.StatusCode != http.StatusOK {
		t.Fatalf("legacy GET /expenses/%s/revisions = %d, want 200", outEntry.ID, legacyOut.StatusCode)
	}

	// 2. In entry revisions and restore.
	inCreate := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":             "in",
		"category_id":      salesCat.ID,
		"amount":           "120000",
		"title":            "daily sales v1",
		"notes":            "shift 1",
		"money_account_id": posSiteA.ID,
		"site_id":          env.siteA.String(),
	})
	if inCreate.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(inCreate.Body)
		_ = inCreate.Body.Close()
		t.Fatalf("create in entry = %d, body = %s", inCreate.StatusCode, raw)
	}
	var inEntry Entry
	_ = json.NewDecoder(inCreate.Body).Decode(&inEntry)
	_ = inCreate.Body.Close()
	if !slices.Contains(inEntry.AllowedActions, ActionRestore) {
		t.Fatalf("in entry allowed_actions = %v, want %q included", inEntry.AllowedActions, ActionRestore)
	}

	inEdit := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/entries/"+inEntry.ID, map[string]any{
		"expected_version": 1,
		"title":            "daily sales v2",
		"amount":           "150000",
		"money_account_id": cashSiteA.ID,
	})
	if inEdit.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(inEdit.Body)
		_ = inEdit.Body.Close()
		t.Fatalf("edit in entry = %d, body = %s", inEdit.StatusCode, raw)
	}
	_ = inEdit.Body.Close()

	inPage := readRevPage("mgrA", inEntry.ID)
	if inPage.Total != 2 || len(inPage.Items) != 2 || inPage.Items[0].Action != "updated" {
		t.Fatalf("in revisions = %+v", inPage)
	}
	// Site manager has finance.history.read but NOT finance.history.restore.
	mgrRestore := env.reqJSON(t, "mgrA", http.MethodPost, "/api/v1/entries/"+inEntry.ID+"/revisions/1/restore", map[string]any{
		"expected_version": 2,
	})
	_ = mgrRestore.Body.Close()
	if mgrRestore.StatusCode != http.StatusForbidden {
		t.Fatalf("site_manager restore in entry = %d, want 403", mgrRestore.StatusCode)
	}
	// Cashier lacks finance.history.read.
	cashierHist := env.req(t, "cashierA1", http.MethodGet, "/api/v1/entries/"+inEntry.ID+"/revisions", "", "")
	_ = cashierHist.Body.Close()
	if cashierHist.StatusCode != http.StatusForbidden {
		t.Fatalf("cashier history read = %d, want 403", cashierHist.StatusCode)
	}
	// Stale expected_version returns 409 expense_version_conflict.
	inConflict := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries/"+inEntry.ID+"/revisions/1/restore", map[string]any{
		"expected_version": 1,
	})
	requireEntryError(t, inConflict, http.StatusConflict, apierr.ExpenseVersionConflict)

	inRestored := restoreRev("admin", inEntry.ID, 1, 2)
	if inRestored.Version != 3 || inRestored.Title == nil || *inRestored.Title != "daily sales v1" ||
		trimToman(inRestored.EnteredAmount) != "120000" || inRestored.MoneyAccountID == nil || *inRestored.MoneyAccountID != posSiteA.ID {
		t.Fatalf("restored in entry = %+v", inRestored)
	}
	inRev3 := readRevDetail("admin", inEntry.ID, 3)
	if inRev3.Action != "restored" || inRev3.RestoredFrom == nil || *inRev3.RestoredFrom != 1 {
		t.Fatalf("in rev 3 = %+v", inRev3)
	}
	// Legacy /expenses/:id/revisions still refuses in entries with 404.
	legacyIn := env.req(t, "admin", http.MethodGet, "/api/v1/expenses/"+inEntry.ID+"/revisions", "", "")
	requireEntryError(t, legacyIn, http.StatusNotFound, apierr.ExpenseNotFound)

	// 3. Transfer entry revisions and restore.
	trCreate := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/transfers", map[string]any{
		"money_account_id":    cashSiteA.ID,
		"to_money_account_id": posSiteA.ID,
		"amount":              "30000",
		"title":               "transfer v1",
		"notes":               "till drop",
	})
	if trCreate.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(trCreate.Body)
		_ = trCreate.Body.Close()
		t.Fatalf("create transfer = %d, body = %s", trCreate.StatusCode, raw)
	}
	var trEntry Entry
	_ = json.NewDecoder(trCreate.Body).Decode(&trEntry)
	_ = trCreate.Body.Close()
	if !slices.Contains(trEntry.AllowedActions, ActionRestore) {
		t.Fatalf("transfer allowed_actions = %v, want %q included", trEntry.AllowedActions, ActionRestore)
	}

	trEdit := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/entries/"+trEntry.ID, map[string]any{
		"expected_version":    1,
		"title":               "transfer v2",
		"amount":              "45000",
		"to_money_account_id": cashSiteB.ID,
	})
	if trEdit.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(trEdit.Body)
		_ = trEdit.Body.Close()
		t.Fatalf("edit transfer = %d, body = %s", trEdit.StatusCode, raw)
	}
	_ = trEdit.Body.Close()

	// Cross-site transfer (cashSiteA -> cashSiteB) is forbidden for single-site mgrA, allowed for mgrAB & admin.
	trMgrA := env.req(t, "mgrA", http.MethodGet, "/api/v1/entries/"+trEntry.ID+"/revisions", "", "")
	_ = trMgrA.Body.Close()
	if trMgrA.StatusCode != http.StatusForbidden {
		t.Fatalf("mgrA GET cross-site transfer revisions = %d, want 403", trMgrA.StatusCode)
	}
	trPage := readRevPage("mgrAB", trEntry.ID)
	if trPage.Total != 2 || len(trPage.Items) != 2 || trPage.Items[0].Action != "updated" {
		t.Fatalf("transfer revisions = %+v", trPage)
	}
	trRev1 := readRevDetail("admin", trEntry.ID, 1)
	if trRev1.Snapshot == nil || trRev1.Snapshot["to_money_account_id"] != posSiteA.ID {
		t.Fatalf("transfer rev 1 snapshot = %+v, want to_money_account_id=%s", trRev1.Snapshot, posSiteA.ID)
	}

	trRestored := restoreRev("admin", trEntry.ID, 1, 2)
	if trRestored.Version != 3 || trRestored.Type != EntryTypeTransfer || trRestored.CategoryID != nil ||
		trRestored.Title == nil || *trRestored.Title != "transfer v1" ||
		trimToman(trRestored.EnteredAmount) != "30000" ||
		trRestored.ToMoneyAccountID == nil || *trRestored.ToMoneyAccountID != posSiteA.ID {
		t.Fatalf("restored transfer = %+v", trRestored)
	}
	trRev3 := readRevDetail("admin", trEntry.ID, 3)
	if trRev3.Action != "restored" || trRev3.RestoredFrom == nil || *trRev3.RestoredFrom != 1 {
		t.Fatalf("transfer rev 3 = %+v", trRev3)
	}
	legacyTr := env.req(t, "admin", http.MethodGet, "/api/v1/expenses/"+trEntry.ID+"/revisions", "", "")
	requireEntryError(t, legacyTr, http.StatusNotFound, apierr.ExpenseNotFound)
}

func TestCreateInEntryWithRequiredAttachment(t *testing.T) {
	env := newEntryTestEnv(t)

	attRequiredToggles := DefaultCoreFieldToggles()
	attRequiredToggles.Attachment = FieldRequired
	reqInCat := createTestCategory(t, env, "Sales Receipt Required", NatureSales, attRequiredToggles)

	attHiddenToggles := DefaultCoreFieldToggles()
	attHiddenToggles.Attachment = FieldHidden
	hidInCat := createTestCategory(t, env, "Sales Receipt Hidden", NatureSales, attHiddenToggles)

	// 1. JSON create on attachment=required 'in' category -> 400 expense_core_field_required.
	jsonMissing := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "in",
		"category_id": reqInCat.ID,
		"amount":      "25000",
		"site_id":     env.siteA.String(),
	})
	requireEntryError(t, jsonMissing, http.StatusBadRequest, apierr.ExpenseCoreFieldRequired)

	// 2. Multipart create without file on attachment=required 'in' category -> 400 expense_core_field_required.
	mpMissing := env.reqMultipart(t, "admin", http.MethodPost, "/api/v1/entries", map[string]string{
		"type":        "in",
		"category_id": reqInCat.ID,
		"amount":      "25000",
		"site_id":     env.siteA.String(),
	}, "", "", nil)
	requireEntryError(t, mpMissing, http.StatusBadRequest, apierr.ExpenseCoreFieldRequired)

	// 3. Multipart create WITH file on attachment=required 'in' category -> 201 Created with attachment.
	pdfBytes := []byte("%PDF-1.7\nin-entry-required-receipt")
	mpOK := env.reqMultipart(t, "admin", http.MethodPost, "/api/v1/entries", map[string]string{
		"type":        "in",
		"category_id": reqInCat.ID,
		"amount":      "25000",
		"title":       "Deposit slip",
		"site_id":     env.siteA.String(),
		"kind":        "receipt",
		"caption":     "Bank slip",
	}, "file", "deposit.pdf", pdfBytes)
	if mpOK.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(mpOK.Body)
		_ = mpOK.Body.Close()
		t.Fatalf("multipart in create with attachment = %d, body = %s", mpOK.StatusCode, raw)
	}
	var created Entry
	if err := json.NewDecoder(mpOK.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	_ = mpOK.Body.Close()
	if created.Type != EntryTypeIn || created.AttachmentCount != 1 || !created.HasReceipt || len(created.Attachments) != 1 {
		t.Fatalf("created in entry = %+v, want attachment_count=1 has_receipt=true", created)
	}
	if created.Attachments[0].OriginalFilename != "deposit.pdf" || created.Attachments[0].Caption == nil || *created.Attachments[0].Caption != "Bank slip" {
		t.Fatalf("created attachment = %+v", created.Attachments[0])
	}

	// 4. Multipart create WITH file on attachment=hidden category -> 400 expense_core_field_hidden.
	mpHidden := env.reqMultipart(t, "admin", http.MethodPost, "/api/v1/entries", map[string]string{
		"type":        "in",
		"category_id": hidInCat.ID,
		"amount":      "10000",
		"site_id":     env.siteA.String(),
	}, "file", "forbidden.pdf", pdfBytes)
	requireEntryError(t, mpHidden, http.StatusBadRequest, apierr.ExpenseCoreFieldHidden)
}
