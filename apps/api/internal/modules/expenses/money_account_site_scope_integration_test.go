package expenses

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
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
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

const (
	acctScopeOrgWriter  = "acct-scope-org-writer"
	acctScopeSiteWriter = "acct-scope-site-a-writer"
	acctScopeRoleKey    = "acct_scope_writer"
	// acctScopeOwnWriter holds write.own only, scoped to site A: it may change its
	// own entries and nobody else's.
	acctScopeOwnWriter = "acct-scope-own-writer"
	acctScopeOwnKey    = "acct_scope_own_writer"
)

// acctScopeFixture is one API with an organization-level writer and a writer
// scoped to site A. Accounts: site A, site B, organization-wide, and a second
// site-A account that a test moves an expense onto before it restores.
type acctScopeFixture struct {
	t        *testing.T
	db       *sql.DB
	app      *fiber.App
	tokens   map[string]string
	siteA    uuid.UUID
	siteB    uuid.UUID
	category string
	accSiteA string
	accSiteB string
	accOrg   string
	accOther string
	// receive answers the receive checks of bills saved through the fixture.
	receive *acctScopeReceivePort
	// assets answers the assets port of bills saved through the fixture (disabled by default).
	assets *fakeAssetPort
}

func newAcctScopeFixture(t *testing.T) acctScopeFixture {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteStore := structure.NewPostgresStore(db)
	siteA, err := siteStore.CreateSite(ctx, structure.CreateSiteInput{Name: "Site Alpha", Type: structure.SiteBranch})
	if err != nil {
		t.Fatal(err)
	}
	siteB, err := siteStore.CreateSite(ctx, structure.CreateSiteInput{Name: "Site Beta", Type: structure.SiteBranch})
	if err != nil {
		t.Fatal(err)
	}
	store := newTestExpenseStore(db)
	cat, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "acct-scope-cat", NameFA: "عملیاتی", NameEN: "Operating",
		Nature: ptrCategoryNature(NatureOperating), SortOrder: 1, Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	f := acctScopeFixture{t: t, db: db, tokens: map[string]string{}, siteA: siteA.ID, siteB: siteB.ID, category: cat.ID,
		receive: &acctScopeReceivePort{site: siteB.ID}, assets: &fakeAssetPort{}}
	f.accSiteA = insertAcctScopeAccount(t, store, ctx, &f.siteA, "Site A account")
	f.accSiteB = insertAcctScopeAccount(t, store, ctx, &f.siteB, "Site B account")
	f.accOrg = insertAcctScopeAccount(t, store, ctx, nil, "Organization account")
	f.accOther = insertAcctScopeAccount(t, store, ctx, &f.siteA, "Second site A account")

	accessStore := identity.NewPostgresAccessStore(db)
	subjects := []string{acctScopeOrgWriter, acctScopeSiteWriter, acctScopeOwnWriter}
	for _, sub := range subjects {
		if err := accessStore.TouchSubject(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	if err := accessStore.CreateRoleDefinition(ctx, identity.RoleDefinition{
		Key: acctScopeRoleKey, Name: "Account Scope Writer",
		Permissions: []authorization.Permission{
			identity.PermFinanceEntriesRead,
			identity.PermFinanceEntriesWrite,
			identity.PermFinanceEntriesWriteOwn,
			identity.PermFinanceHistoryRead,
			identity.PermFinanceHistoryRestore,
			identity.PermFinancePaymentsRecord,
		},
	}, "setup"); err != nil {
		t.Fatal(err)
	}
	if err := accessStore.CreateRoleDefinition(ctx, identity.RoleDefinition{
		Key: acctScopeOwnKey, Name: "Own Entry Writer",
		Permissions: []authorization.Permission{
			identity.PermFinanceEntriesRead,
			identity.PermFinanceEntriesWriteOwn,
		},
	}, "setup"); err != nil {
		t.Fatal(err)
	}
	for _, grant := range []struct{ subject, scopeType, scopeID string }{
		{acctScopeOrgWriter, "", ""},
		{acctScopeSiteWriter, "site", f.siteA.String()},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5)`,
			testutil.OrgID, grant.subject, acctScopeRoleKey, grant.scopeType, grant.scopeID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5)`,
		testutil.OrgID, acctScopeOwnWriter, acctScopeOwnKey, "site", f.siteA.String()); err != nil {
		t.Fatal(err)
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"acct-scope-key": &key.PublicKey}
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
	for _, sub := range subjects {
		tok, signErr := orbittoken.SignAccessToken(key, "acct-scope-key", sub, time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		f.tokens[sub] = tok
	}
	f.app = newTestApp()
	Handler{
		Store:     store,
		Storage:   &memoryObjectStore{objects: make(map[string][]byte)},
		Sites:     testStructureSiteReader{store: siteStore},
		Receive:   f.receive,
		Describer: acctScopeDescriber{},
		Assets:    f.assets,
		Items:     acctScopeItemPort{},
		MaxUpload: 10 << 20,
		Auth: identity.Authenticator{
			FallbackOrg: testutil.OrgID,
			Verifier:    verifier,
			Repository:  identity.Repository{Store: accessStore},
			Authorizer:  authorizer,
		},
	}.RegisterRoutes(f.app.Group("/api/v1"))
	return f
}

func insertAcctScopeAccount(t *testing.T, store *PostgresStore, ctx context.Context, site *uuid.UUID, label string) string {
	t.Helper()
	acc, err := store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind: KindBankAccount, Label: label, SiteID: site, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	return acc.ID
}

// send issues one request as subject who. It never calls Fatal so it is safe
// inside a subtest that runs on the subtest's own *testing.T.
func (f acctScopeFixture) send(who, method, path, contentType string, body io.Reader) (int, []byte) {
	req := httptest.NewRequest(method, path, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Authorization", "Bearer "+f.tokens[who])
	res, err := f.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		f.t.Fatal(err)
	}
	return res.StatusCode, raw
}

func (f acctScopeFixture) do(who, method, path string, body map[string]any) (int, []byte) {
	f.t.Helper()
	raw := []byte{}
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			f.t.Fatal(err)
		}
		raw = encoded
	}
	return f.send(who, method, path, "application/json", bytes.NewReader(raw))
}

func (f acctScopeFixture) createLegacy(who string, fields map[string]string) (int, []byte) {
	f.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for key, value := range fields {
		_ = mw.WriteField(key, value)
	}
	fw, _ := mw.CreateFormFile("file", "receipt.pdf")
	_, _ = fw.Write([]byte("%PDF-1.7\nacct-scope"))
	_ = mw.Close()
	return f.send(who, http.MethodPost, "/api/v1/expenses", mw.FormDataContentType(), &buf)
}

// mustID checks a setup response and returns the id it carries.
func (f acctScopeFixture) mustID(status int, raw []byte) string {
	f.t.Helper()
	if status < 200 || status > 299 {
		f.t.Fatalf("setup status = %d body = %s, want 2xx", status, raw)
	}
	var v struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &v); err != nil || v.ID == "" {
		f.t.Fatalf("setup decode id from %s: %v", raw, err)
	}
	return v.ID
}

func (f acctScopeFixture) createEntryNoAccount() string {
	f.t.Helper()
	return f.mustID(f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": f.category, "amount": "1000", "site_id": f.siteA.String(),
	}))
}

func (f acctScopeFixture) createDraftNoAccount() string {
	f.t.Helper()
	return f.mustID(f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
		"category_id": f.category, "amount": "1000", "site_id": f.siteA.String(),
	}))
}

// assertMatrix runs the request for each writer and account pair the rule
// covers. The site-A writer succeeds only with the site-A account; the same
// writer is refused with the site-B and the organization-wide accounts; the
// organization writer succeeds with the organization-wide account.
func (f acctScopeFixture) assertMatrix(okStatus int, run func(fx acctScopeFixture, who, account string) (int, []byte)) {
	f.t.Helper()
	matrix := []struct {
		name, who, account string
		want               int
	}{
		{"site-A writer with site-A account", acctScopeSiteWriter, f.accSiteA, okStatus},
		{"site-A writer with site-B account", acctScopeSiteWriter, f.accSiteB, http.StatusForbidden},
		{"site-A writer with organization-wide account", acctScopeSiteWriter, f.accOrg, http.StatusForbidden},
		{"organization writer with organization-wide account", acctScopeOrgWriter, f.accOrg, okStatus},
		{"organization writer with site-A account", acctScopeOrgWriter, f.accSiteA, okStatus},
	}
	for _, c := range matrix {
		f.t.Run(c.name, func(t *testing.T) {
			fx := f
			fx.t = t
			status, raw := run(fx, c.who, c.account)
			if status != c.want {
				t.Fatalf("status = %d body = %s, want %d", status, raw, c.want)
			}
		})
	}
}

func TestMoneyAccountSiteScopeEntryCreate(t *testing.T) {
	f := newAcctScopeFixture(t)
	f.assertMatrix(http.StatusCreated, func(fx acctScopeFixture, who, account string) (int, []byte) {
		return fx.do(who, http.MethodPost, "/api/v1/entries", map[string]any{
			"type": "out", "category_id": fx.category, "amount": "1000",
			"site_id": fx.siteA.String(), "money_account_id": account,
		})
	})
}

func TestMoneyAccountSiteScopeEntryCreateWithImmediatePayment(t *testing.T) {
	f := newAcctScopeFixture(t)
	f.assertMatrix(http.StatusCreated, func(fx acctScopeFixture, who, account string) (int, []byte) {
		return fx.do(who, http.MethodPost, "/api/v1/entries", map[string]any{
			"type": "out", "category_id": fx.category, "amount": "1000",
			"site_id": fx.siteA.String(),
			"payment": map[string]any{"money_account_id": account, "method": "cash"},
		})
	})
}

func TestMoneyAccountSiteScopeEntryUpdate(t *testing.T) {
	f := newAcctScopeFixture(t)
	f.assertMatrix(http.StatusOK, func(fx acctScopeFixture, who, account string) (int, []byte) {
		id := fx.createEntryNoAccount()
		return fx.do(who, http.MethodPut, "/api/v1/entries/"+id, map[string]any{
			"expected_version": 1, "money_account_id": account,
		})
	})
}

func TestMoneyAccountSiteScopeDraftCreate(t *testing.T) {
	f := newAcctScopeFixture(t)
	f.assertMatrix(http.StatusCreated, func(fx acctScopeFixture, who, account string) (int, []byte) {
		return fx.do(who, http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
			"category_id": fx.category, "amount": "1000",
			"site_id": fx.siteA.String(), "account_id": account,
		})
	})
}

func TestMoneyAccountSiteScopeDraftUpdate(t *testing.T) {
	f := newAcctScopeFixture(t)
	f.assertMatrix(http.StatusOK, func(fx acctScopeFixture, who, account string) (int, []byte) {
		id := fx.createDraftNoAccount()
		return fx.do(who, http.MethodPut, "/api/v1/expenses/drafts/"+id, map[string]any{
			"account_id": account,
		})
	})
}

func TestMoneyAccountSiteScopeDraftPost(t *testing.T) {
	f := newAcctScopeFixture(t)
	f.assertMatrix(http.StatusOK, func(fx acctScopeFixture, who, account string) (int, []byte) {
		// The draft already holds the account, so posting it is the use.
		id := fx.mustID(fx.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
			"category_id": fx.category, "amount": "1000",
			"site_id": fx.siteA.String(), "account_id": account,
		}))
		return fx.do(who, http.MethodPost, "/api/v1/expenses/drafts/"+id+"/post", map[string]any{})
	})
}

func TestMoneyAccountSiteScopeLegacyCreateWithPaidAmount(t *testing.T) {
	f := newAcctScopeFixture(t)
	f.assertMatrix(http.StatusCreated, func(fx acctScopeFixture, who, account string) (int, []byte) {
		return fx.createLegacy(who, map[string]string{
			"title": "legacy paid", "category_id": fx.category, "amount": "1000",
			"site_id": fx.siteA.String(), "account_id": account,
			"paid_amount": "1000", "payment_method": "cash",
		})
	})
}

func TestMoneyAccountSiteScopeLegacyUpdate(t *testing.T) {
	f := newAcctScopeFixture(t)
	f.assertMatrix(http.StatusOK, func(fx acctScopeFixture, who, account string) (int, []byte) {
		id := fx.mustID(fx.createLegacy(acctScopeOrgWriter, map[string]string{
			"title": "legacy", "category_id": fx.category, "amount": "1000",
			"site_id": fx.siteA.String(),
		}))
		return fx.do(who, http.MethodPut, "/api/v1/expenses/"+id, map[string]any{
			"account_id": account,
		})
	})
}

func TestMoneyAccountSiteScopeEntryRevisionRestore(t *testing.T) {
	f := newAcctScopeFixture(t)
	f.assertMatrix(http.StatusOK, func(fx acctScopeFixture, who, account string) (int, []byte) {
		// Revision 1 holds the account under test; revision 2 moves the entry
		// to a site-A account so the restore changes the account.
		id := fx.mustID(fx.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries", map[string]any{
			"type": "out", "category_id": fx.category, "amount": "1000",
			"site_id": fx.siteA.String(), "money_account_id": account,
		}))
		fx.mustID(fx.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/entries/"+id, map[string]any{
			"expected_version": 1, "money_account_id": fx.accOther,
		}))
		return fx.do(who, http.MethodPost, "/api/v1/entries/"+id+"/revisions/1/restore", map[string]any{
			"expected_version": 2,
		})
	})
}

func TestMoneyAccountSiteScopeLegacyRevisionRestore(t *testing.T) {
	f := newAcctScopeFixture(t)
	f.assertMatrix(http.StatusOK, func(fx acctScopeFixture, who, account string) (int, []byte) {
		id := fx.mustID(fx.createLegacy(acctScopeOrgWriter, map[string]string{
			"title": "legacy restore", "category_id": fx.category, "amount": "1000",
			"site_id": fx.siteA.String(), "account_id": account,
		}))
		fx.mustID(fx.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/expenses/"+id, map[string]any{
			"account_id": fx.accOther,
		}))
		return fx.do(who, http.MethodPost, "/api/v1/expenses/"+id+"/revisions/1/restore", map[string]any{})
	})
}

// TestMoneyAccountSiteScopeUnchangedAccount covers an edit that leaves the stored
// account as it is. The site-A writer could make these edits before the rule
// and must still succeed although the account is organization-wide.
func TestMoneyAccountSiteScopeUnchangedAccount(t *testing.T) {
	f := newAcctScopeFixture(t)
	orgEntry := f.mustID(f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": f.category, "amount": "1000",
		"site_id": f.siteA.String(), "money_account_id": f.accOrg,
	}))
	if status, raw := f.do(acctScopeSiteWriter, http.MethodPut, "/api/v1/entries/"+orgEntry, map[string]any{
		"expected_version": 1, "amount": "2000", "money_account_id": f.accOrg,
	}); status != http.StatusOK {
		t.Fatalf("entry update with unchanged org-wide account status = %d body = %s, want 200", status, raw)
	}

	legacy := f.mustID(f.createLegacy(acctScopeOrgWriter, map[string]string{
		"title": "legacy unchanged", "category_id": f.category, "amount": "1000",
		"site_id": f.siteA.String(), "account_id": f.accOrg,
	}))
	if status, raw := f.do(acctScopeSiteWriter, http.MethodPut, "/api/v1/expenses/"+legacy, map[string]any{
		"account_id": f.accOrg, "title": "legacy renamed",
	}); status != http.StatusOK {
		t.Fatalf("legacy update with unchanged org-wide account status = %d body = %s, want 200", status, raw)
	}

	draft := f.mustID(f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
		"category_id": f.category, "amount": "1000",
		"site_id": f.siteA.String(), "account_id": f.accOrg,
	}))
	if status, raw := f.do(acctScopeSiteWriter, http.MethodPut, "/api/v1/expenses/drafts/"+draft, map[string]any{
		"title": "draft renamed", "account_id": f.accOrg,
	}); status != http.StatusOK {
		t.Fatalf("draft update with unchanged org-wide account status = %d body = %s, want 200", status, raw)
	}
}
