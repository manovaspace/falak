package expenses

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func TestCashierDefaultAndCustomAmountLimits(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrations.Up: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("SyncSystemRoles: %v", err)
	}

	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteStore := structure.NewPostgresStore(db)
	siteA, err := siteStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	partyStore := parties.NewPostgresStore(db).WithSites(testStructureSiteReader{store: siteStore})
	store := newTestExpenseStore(db).WithPartySync(partyStore).WithPartyReader(testPartyPort{store: partyStore})

	cat, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "amt-limit-cat", NameFA: "عملیاتی", NameEN: "Operating",
		Nature: ptrCategoryNature(NatureOperating), SortOrder: 1, Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	cashBox, err := store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind: KindCashBox, Label: "صندوق تست", SiteID: &siteA.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	legacyAcc, err := store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب تست", SiteID: &siteA.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	supplier, err := partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده تست", Roles: []parties.RoleInput{{Role: parties.RoleSupplier}}, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	accessStore := identity.NewPostgresAccessStore(db)
	for _, sub := range []string{"cashier-def", "cashier-clr", "cashier-combo", "payer-lim", "imm-pay-lim"} {
		if err := accessStore.TouchSubject(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}

	// Custom roles for unlimited combination, payment limit, and immediate payment split limits.
	if err := accessStore.CreateRoleDefinition(ctx, identity.RoleDefinition{
		Key: "unlim_writer", Name: "Unlimited Writer",
		Permissions: []authorization.Permission{identity.PermFinanceEntriesWriteOwn},
	}, "setup"); err != nil {
		t.Fatal(err)
	}
	if err := accessStore.CreateRoleDefinition(ctx, identity.RoleDefinition{
		Key: "limited_payer", Name: "Limited Payer",
		Permissions: []authorization.Permission{
			identity.PermFinanceEntriesRead,
			identity.PermFinanceEntriesWrite,
			identity.PermFinancePaymentsRecord,
		},
	}, "setup"); err != nil {
		t.Fatal(err)
	}
	if err := accessStore.CreateRoleDefinition(ctx, identity.RoleDefinition{
		Key: "payer_only", Name: "Payer Only",
		Permissions: []authorization.Permission{identity.PermFinancePaymentsRecord},
	}, "setup"); err != nil {
		t.Fatal(err)
	}

	// 1. cashier-def: default limit (100_000_000) via CreateRoleAssignmentEntry.
	if _, err := accessStore.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject: "cashier-def", Role: string(identity.RoleCashier),
		ScopeType: string(identity.ScopeSite), ScopeID: siteA.ID.String(),
		ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	// 2. cashier-clr: explicit null clears limit -> unlimited.
	if _, err := accessStore.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject: "cashier-clr", Role: string(identity.RoleCashier),
		ScopeType: string(identity.ScopeSite), ScopeID: siteA.ID.String(),
		MaxAmountSet: true, MaxAmountMinorUnits: nil,
		ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	// 3. cashier-combo: limited cashier + unlimited custom role -> unlimited.
	if _, err := accessStore.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject: "cashier-combo", Role: string(identity.RoleCashier),
		ScopeType: string(identity.ScopeSite), ScopeID: siteA.ID.String(),
		ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := accessStore.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject: "cashier-combo", Role: "unlim_writer",
		ScopeType: string(identity.ScopeSite), ScopeID: siteA.ID.String(),
		ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	// 4. payer-lim: limited_payer with 100_000_000 limit.
	lim100M := int64(100_000_000)
	if _, err := accessStore.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject: "payer-lim", Role: "limited_payer",
		ScopeType: string(identity.ScopeSite), ScopeID: siteA.ID.String(),
		MaxAmountSet: true, MaxAmountMinorUnits: &lim100M,
		ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	// 5. imm-pay-lim: unlimited entries.write + 50_000_000 payments.record.
	lim50M := int64(50_000_000)
	if _, err := accessStore.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject: "imm-pay-lim", Role: "unlim_writer",
		ScopeType: string(identity.ScopeSite), ScopeID: siteA.ID.String(),
		ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := accessStore.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject: "imm-pay-lim", Role: "payer_only",
		ScopeType: string(identity.ScopeSite), ScopeID: siteA.ID.String(),
		MaxAmountSet: true, MaxAmountMinorUnits: &lim50M,
		ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"limit-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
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
		Storage:   &memoryObjectStore{objects: make(map[string][]byte)},
		Sites:     testStructureSiteReader{store: siteStore},
		Parties:   testPartyPort{store: partyStore},
		MaxUpload: 10 << 20,
		Auth:      auth,
	}.RegisterRoutes(app.Group("/api/v1"))

	tokens := map[string]string{}
	for _, sub := range []string{"cashier-def", "cashier-clr", "cashier-combo", "payer-lim", "imm-pay-lim"} {
		tok, signErr := orbittoken.SignAccessToken(key, "limit-key", sub, time.Now().Add(time.Hour))
		if signErr != nil {
			t.Fatal(signErr)
		}
		tokens[sub] = tok
	}

	doJSON := func(who, method, path string, body any) (int, []byte) {
		t.Helper()
		var r io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			r = bytes.NewReader(b)
		}
		req := httptest.NewRequest(method, path, r)
		req.Header.Set("Authorization", "Bearer "+tokens[who])
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, raw
	}

	doExpenseForm := func(who, amount string) (int, []byte) {
		t.Helper()
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		_ = w.WriteField("category_id", cat.ID)
		_ = w.WriteField("amount", amount)
		_ = w.WriteField("site_id", siteA.ID.String())
		_ = w.Close()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/expenses", &buf)
		req.Header.Set("Authorization", "Bearer "+tokens[who])
		req.Header.Set("Content-Type", w.FormDataContentType())
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, raw
	}

	assertAmountExceeded := func(status int, raw []byte, wantLimit int64) {
		t.Helper()
		if status != http.StatusForbidden {
			t.Fatalf("status = %d body = %s, want 403 amount_limit_exceeded", status, raw)
		}
		var body struct {
			Error           string `json:"error"`
			LimitMinorUnits int64  `json:"limit_minor_units"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("decode 403 body %s: %v", raw, err)
		}
		if body.Error != "amount_limit_exceeded" || body.LimitMinorUnits != wantLimit {
			t.Fatalf("403 body = %+v (raw=%s), want error=amount_limit_exceeded limit_minor_units=%d", body, raw, wantLimit)
		}
	}

	// A. Create entry: 10,000,001 -> 403, 10,000,000 -> 201.
	st, raw := doJSON("cashier-def", http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": cat.ID, "amount": "10000001", "site_id": siteA.ID.String(),
	})
	assertAmountExceeded(st, raw, 100_000_000)

	st, raw = doJSON("cashier-def", http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": cat.ID, "amount": "10000000", "site_id": siteA.ID.String(),
	})
	if st != http.StatusCreated {
		t.Fatalf("cashier-def 10000000 entry status=%d body=%s, want 201", st, raw)
	}
	var entryCreated Entry
	if err := json.Unmarshal(raw, &entryCreated); err != nil {
		t.Fatal(err)
	}

	// B. Edit entry: 10,000,001 -> 403, 9,000,000 -> 200.
	st, raw = doJSON("cashier-def", http.MethodPut, "/api/v1/entries/"+entryCreated.ID, map[string]any{
		"expected_version": entryCreated.Version, "amount": "10000001",
	})
	assertAmountExceeded(st, raw, 100_000_000)

	st, raw = doJSON("cashier-def", http.MethodPut, "/api/v1/entries/"+entryCreated.ID, map[string]any{
		"expected_version": entryCreated.Version, "amount": "9000000",
	})
	if st != http.StatusOK {
		t.Fatalf("cashier-def update entry status=%d body=%s, want 200", st, raw)
	}

	// C. Create & edit legacy expense: 10,000,001 -> 403, 10,000,000 -> 201.
	st, raw = doExpenseForm("cashier-def", "10000001")
	assertAmountExceeded(st, raw, 100_000_000)

	st, raw = doExpenseForm("cashier-def", "10000000")
	if st != http.StatusCreated {
		t.Fatalf("cashier-def 10000000 expense status=%d body=%s, want 201", st, raw)
	}
	var expCreated Expense
	if err := json.Unmarshal(raw, &expCreated); err != nil {
		t.Fatal(err)
	}

	st, raw = doJSON("cashier-def", http.MethodPut, "/api/v1/expenses/"+expCreated.ID, map[string]any{
		"expected_version": expCreated.Version, "amount": "10000001",
	})
	assertAmountExceeded(st, raw, 100_000_000)

	st, raw = doJSON("cashier-def", http.MethodPut, "/api/v1/expenses/"+expCreated.ID, map[string]any{
		"expected_version": expCreated.Version, "amount": "9000000",
	})
	if st != http.StatusOK {
		t.Fatalf("cashier-def update expense status=%d body=%s, want 200", st, raw)
	}

	// D. Draft post: 10,000,001 -> 403, 10,000,000 -> 200.
	st, raw = doJSON("cashier-def", http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
		"category_id": cat.ID, "amount": "10000001", "site_id": siteA.ID.String(),
	})
	if st != http.StatusCreated {
		t.Fatalf("create draft status=%d body=%s", st, raw)
	}
	var draft ExpenseDraft
	if err := json.Unmarshal(raw, &draft); err != nil {
		t.Fatal(err)
	}
	st, raw = doJSON("cashier-def", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/post", map[string]any{})
	assertAmountExceeded(st, raw, 100_000_000)

	st, raw = doJSON("cashier-def", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/post", map[string]any{
		"amount": "10000000",
	})
	if st != http.StatusOK {
		t.Fatalf("post draft at 10000000 status=%d body=%s, want 200", st, raw)
	}

	// E. Cleared cashier & combo unlimited cashier succeed at 10,000,001.
	for _, who := range []string{"cashier-clr", "cashier-combo"} {
		st, raw = doJSON(who, http.MethodPost, "/api/v1/entries", map[string]any{
			"type": "out", "category_id": cat.ID, "amount": "10000001", "site_id": siteA.ID.String(),
		})
		if st != http.StatusCreated {
			t.Fatalf("%s 10000001 entry status=%d body=%s, want 201", who, st, raw)
		}
	}

	// F. Payment limits: POST /api/v1/payments and POST /api/v1/expenses/:id/payments.
	st, raw = doJSON("payer-lim", http.MethodPost, "/api/v1/payments", map[string]any{
		"direction": "out", "money_account_id": cashBox.ID, "amount": "10000001", "method": "cash", "counterparty_party_id": supplier.ID.String(),
	})
	assertAmountExceeded(st, raw, 100_000_000)

	st, raw = doJSON("payer-lim", http.MethodPost, "/api/v1/payments", map[string]any{
		"direction": "out", "money_account_id": cashBox.ID, "amount": "10000000", "method": "cash", "counterparty_party_id": supplier.ID.String(),
	})
	if st != http.StatusCreated {
		t.Fatalf("payer-lim 10000000 payment status=%d body=%s, want 201", st, raw)
	}

	// Create an unpaid expense with legacy account for /expenses/:id/payments test.
	st, raw = doJSON("payer-lim", http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": cat.ID, "amount": "10000000", "site_id": siteA.ID.String(), "account_id": legacyAcc.ID,
	})
	if st != http.StatusCreated {
		t.Fatalf("payer-lim create entry status=%d body=%s", st, raw)
	}
	var expForPay Entry
	if err := json.Unmarshal(raw, &expForPay); err != nil {
		t.Fatal(err)
	}
	st, raw = doJSON("payer-lim", http.MethodPost, "/api/v1/expenses/"+expForPay.ID+"/payments", map[string]any{
		"amount": "10000001", "method": "cash",
	})
	assertAmountExceeded(st, raw, 100_000_000)

	st, raw = doJSON("payer-lim", http.MethodPost, "/api/v1/expenses/"+expForPay.ID+"/payments", map[string]any{
		"amount": "5000000", "method": "cash",
	})
	if st != http.StatusCreated {
		t.Fatalf("payer-lim 5000000 expense payment status=%d body=%s, want 201", st, raw)
	}

	// G. Immediate payment on entry create respects PermFinancePaymentsRecord limit when held.
	st, raw = doJSON("imm-pay-lim", http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": cat.ID, "amount": "6000000", "site_id": siteA.ID.String(),
		"payment": map[string]any{"money_account_id": cashBox.ID, "method": "cash", "amount": "6000000"},
	})
	assertAmountExceeded(st, raw, 50_000_000)

	st, raw = doJSON("imm-pay-lim", http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": cat.ID, "amount": "6000000", "site_id": siteA.ID.String(),
		"payment": map[string]any{"money_account_id": cashBox.ID, "method": "cash", "amount": "5000000"},
	})
	if st != http.StatusCreated {
		t.Fatalf("imm-pay-lim immediate payment 5000000 status=%d body=%s, want 201", st, raw)
	}
	_ = uuid.Nil
}
