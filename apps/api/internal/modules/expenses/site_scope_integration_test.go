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
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type testStructureSiteReader struct{ store structure.Store }

func (r testStructureSiteReader) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return r.store.SiteExists(ctx, id)
}

func (r testStructureSiteReader) SiteNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string)
	if len(ids) == 0 {
		return out, nil
	}
	sites, err := r.store.ListSites(ctx, true)
	if err != nil {
		return nil, err
	}
	wanted := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if id != uuid.Nil {
			wanted[id] = struct{}{}
		}
	}
	for _, s := range sites {
		if _, ok := wanted[s.ID]; ok {
			out[s.ID] = s.Name
		}
	}
	return out, nil
}

// TestFinanceSiteScopeContract enforces ADR-089: finance site isolation across
// list, detail, file, history, restore, export, drafts, payments, account/provider
// summaries, site moves, and unknown-site validation.
func TestFinanceSiteScopeContract(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}

	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	structureStore := structure.NewPostgresStore(db)
	siteARec, err := structureStore.CreateSite(orgCtx, structure.CreateSiteInput{Name: "Site Alpha", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("create site A: %v", err)
	}
	siteBRec, err := structureStore.CreateSite(orgCtx, structure.CreateSiteInput{Name: "Site Beta", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("create site B: %v", err)
	}
	siteA := siteARec.ID
	siteB := siteBRec.ID
	unknownSite := uuid.New()

	for _, assign := range []struct {
		subject, role, scopeType, scopeID string
	}{
		{"site-org-admin", "admin", "", ""},
		{"site-a-only", "admin", "site", siteA.String()},
		{"site-ab-user", "admin", "site", siteA.String()},
		{"site-ab-user", "admin", "site", siteB.String()},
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
	defer jwksServer.Close()
	verifier, err := orbittoken.NewRemoteVerifier(jwksServer.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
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
	objects := &memoryObjectStore{objects: make(map[string][]byte)}
	app := newTestApp()
	Handler{
		Store:     newTestExpenseStore(db),
		Storage:   objects,
		Sites:     testStructureSiteReader{store: structureStore},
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
	tokens := map[string]string{
		"org":   sign("site-org-admin"),
		"siteA": sign("site-a-only"),
		"ab":    sign("site-ab-user"),
	}
	reqAs := func(who, method, path, body, contentType string) *http.Response {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		req.Header.Set("Authorization", "Bearer "+tokens[who])
		res, reqErr := app.Test(req, fiber.TestConfig{Timeout: 0})
		if reqErr != nil {
			t.Fatal(reqErr)
		}
		return res
	}
	createMultipartExpense := func(who, title, amount string, siteID *uuid.UUID) *http.Response {
		t.Helper()
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("title", title)
		_ = mw.WriteField("category_id", "c1111111-1111-1111-1111-111111111111")
		_ = mw.WriteField("amount", amount)
		if siteID != nil {
			_ = mw.WriteField("site_id", siteID.String())
		}
		fw, _ := mw.CreateFormFile("file", "receipt.pdf")
		_, _ = fw.Write([]byte("%PDF-1.7\nreceipt-" + title))
		_ = mw.Close()
		return reqAs(who, http.MethodPost, "/api/v1/expenses", buf.String(), mw.FormDataContentType())
	}

	// Create shared account and provider.
	accRes := reqAs("org", http.MethodPost, "/api/v1/accounts", `{"holder_name":"Site Acc","bank_name":"Melli"}`, "application/json")
	if accRes.StatusCode != http.StatusCreated {
		t.Fatalf("create account status = %d", accRes.StatusCode)
	}
	var acc Account
	if err := json.NewDecoder(accRes.Body).Decode(&acc); err != nil {
		t.Fatal(err)
	}
	_ = accRes.Body.Close()

	provRes := reqAs("org", http.MethodPost, "/api/v1/providers", `{"name":"Site Prov"}`, "application/json")
	if provRes.StatusCode != http.StatusCreated {
		t.Fatalf("create provider status = %d", provRes.StatusCode)
	}
	var prov Provider
	if err := json.NewDecoder(provRes.Body).Decode(&prov); err != nil {
		t.Fatal(err)
	}
	_ = provRes.Body.Close()

	createPosted := func(title, amount string, siteID *uuid.UUID) Expense {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("title", title)
		_ = mw.WriteField("category_id", "c1111111-1111-1111-1111-111111111111")
		_ = mw.WriteField("amount", amount)
		_ = mw.WriteField("account_id", acc.ID)
		_ = mw.WriteField("provider_id", prov.ID)
		if siteID != nil {
			_ = mw.WriteField("site_id", siteID.String())
		}
		fw, _ := mw.CreateFormFile("file", "receipt.pdf")
		_, _ = fw.Write([]byte("%PDF-1.7\n" + title))
		_ = mw.Close()
		res := reqAs("org", http.MethodPost, "/api/v1/expenses", buf.String(), mw.FormDataContentType())
		if res.StatusCode != http.StatusCreated {
			body, _ := io.ReadAll(res.Body)
			t.Fatalf("create %s status = %d body = %s", title, res.StatusCode, body)
		}
		return decodeExpense(t, res)
	}

	expA := createPosted("expense-site-A", "100", &siteA)
	expB := createPosted("expense-site-B", "200", &siteB)
	expNull := createPosted("expense-org-null", "400", nil)

	// Record a payment on expB so voidPayment can be tested for site isolation.
	payBRes := reqAs("org", http.MethodPost, "/api/v1/expenses/"+expB.ID+"/payments", `{"amount":"50","method":"cash"}`, "application/json")
	if payBRes.StatusCode != http.StatusCreated {
		t.Fatalf("record payment on expB status = %d", payBRes.StatusCode)
	}
	payB := decodePayment(t, payBRes)

	// Create drafts for siteA, siteB, and nil.
	createDraft := func(title string, siteID *uuid.UUID) ExpenseDraft {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("title", title)
		if siteID != nil {
			_ = mw.WriteField("site_id", siteID.String())
		}
		fw, _ := mw.CreateFormFile("file", "draft.pdf")
		_, _ = fw.Write([]byte("%PDF-1.7\n" + title))
		_ = mw.Close()
		res := reqAs("org", http.MethodPost, "/api/v1/expenses/drafts", buf.String(), mw.FormDataContentType())
		if res.StatusCode != http.StatusCreated {
			body, _ := io.ReadAll(res.Body)
			t.Fatalf("create draft %s status = %d body = %s", title, res.StatusCode, body)
		}
		defer func() { _ = res.Body.Close() }()
		var d ExpenseDraft
		if err := json.NewDecoder(res.Body).Decode(&d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	draftA := createDraft("draft-site-A", &siteA)
	draftB := createDraft("draft-site-B", &siteB)
	draftNull := createDraft("draft-org-null", nil)

	// 1. Caller scoped to site A sees only site A rows across list, detail, file, history, export, drafts, and summaries.
	t.Run("site-A caller read isolation", func(t *testing.T) {
		listRes := reqAs("siteA", http.MethodGet, "/api/v1/expenses", "", "")
		if listRes.StatusCode != http.StatusOK {
			t.Fatalf("list status = %d", listRes.StatusCode)
		}
		var page pagination.Result[Expense]
		if err := json.NewDecoder(listRes.Body).Decode(&page); err != nil {
			t.Fatal(err)
		}
		_ = listRes.Body.Close()
		if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != expA.ID {
			t.Fatalf("siteA list = %+v, want only expA (%s)", page, expA.ID)
		}

		// Explicit site_id filter for site B is refused 403.
		badFilter := reqAs("siteA", http.MethodGet, "/api/v1/expenses?site_id="+siteB.String(), "", "")
		_ = badFilter.Body.Close()
		if badFilter.StatusCode != http.StatusForbidden {
			t.Fatalf("site_id=siteB filter status = %d, want 403", badFilter.StatusCode)
		}

		// Detail, file, revisions allowed for expA; 403 for expB and expNull.
		for _, path := range []string{
			"/api/v1/expenses/" + expA.ID,
			"/api/v1/expenses/" + expA.ID + "/file",
			"/api/v1/expenses/" + expA.ID + "/revisions",
			"/api/v1/expenses/" + expA.ID + "/revisions/1",
		} {
			r := reqAs("siteA", http.MethodGet, path, "", "")
			_ = r.Body.Close()
			if r.StatusCode != http.StatusOK {
				t.Fatalf("GET %s as siteA status = %d, want 200", path, r.StatusCode)
			}
		}
		for _, denied := range []string{expB.ID, expNull.ID} {
			for _, suffix := range []string{"", "/file", "/revisions", "/revisions/1"} {
				r := reqAs("siteA", http.MethodGet, "/api/v1/expenses/"+denied+suffix, "", "")
				_ = r.Body.Close()
				if r.StatusCode != http.StatusForbidden {
					t.Fatalf("GET /api/v1/expenses/%s%s as siteA status = %d, want 403", denied, suffix, r.StatusCode)
				}
			}
		}

		// CSV export contains only expA.
		csvRes := reqAs("siteA", http.MethodGet, "/api/v1/expenses/export.csv", "", "")
		csvBytes, _ := io.ReadAll(csvRes.Body)
		_ = csvRes.Body.Close()
		if csvRes.StatusCode != http.StatusOK {
			t.Fatalf("export status = %d", csvRes.StatusCode)
		}
		csvText := string(csvBytes)
		if !strings.Contains(csvText, "expense-site-A") || strings.Contains(csvText, "expense-site-B") || strings.Contains(csvText, "expense-org-null") {
			t.Fatalf("export leaked other sites: %s", csvText)
		}

		// Draft list, detail, file isolated to draftA.
		dListRes := reqAs("siteA", http.MethodGet, "/api/v1/expenses/drafts", "", "")
		if dListRes.StatusCode != http.StatusOK {
			t.Fatalf("drafts list status = %d", dListRes.StatusCode)
		}
		var dPage pagination.Result[ExpenseDraft]
		if err := json.NewDecoder(dListRes.Body).Decode(&dPage); err != nil {
			t.Fatal(err)
		}
		_ = dListRes.Body.Close()
		if dPage.Total != 1 || len(dPage.Items) != 1 || dPage.Items[0].ID != draftA.ID {
			t.Fatalf("siteA drafts = %+v, want only draftA (%s)", dPage, draftA.ID)
		}
		for _, okPath := range []string{"/api/v1/expenses/drafts/" + draftA.ID, "/api/v1/expenses/drafts/" + draftA.ID + "/file"} {
			r := reqAs("siteA", http.MethodGet, okPath, "", "")
			_ = r.Body.Close()
			if r.StatusCode != http.StatusOK {
				t.Fatalf("GET %s as siteA status = %d, want 200", okPath, r.StatusCode)
			}
		}
		for _, deniedDraft := range []string{draftB.ID, draftNull.ID} {
			for _, suffix := range []string{"", "/file"} {
				r := reqAs("siteA", http.MethodGet, "/api/v1/expenses/drafts/"+deniedDraft+suffix, "", "")
				_ = r.Body.Close()
				if r.StatusCode != http.StatusForbidden {
					t.Fatalf("GET /api/v1/expenses/drafts/%s%s as siteA status = %d, want 403", deniedDraft, suffix, r.StatusCode)
				}
			}
		}

		// Account and provider summaries include only site A (1 expense, 100 Toman).
		accSummaryRes := reqAs("siteA", http.MethodGet, "/api/v1/accounts/"+acc.ID, "", "")
		if accSummaryRes.StatusCode != http.StatusOK {
			t.Fatalf("account summary status = %d", accSummaryRes.StatusCode)
		}
		var accDetail AccountDetail
		if err := json.NewDecoder(accSummaryRes.Body).Decode(&accDetail); err != nil {
			t.Fatal(err)
		}
		_ = accSummaryRes.Body.Close()
		if accDetail.Summary.ExpenseCount != 1 || accDetail.Summary.TotalEnteredAmount != "100.00000000" || accDetail.Summary.TotalMinorUnits != "1000" {
			t.Fatalf("siteA account summary = %+v, want count=1 total=100.00000000 (1000 minor)", accDetail.Summary)
		}

		provSummaryRes := reqAs("siteA", http.MethodGet, "/api/v1/providers/"+prov.ID, "", "")
		if provSummaryRes.StatusCode != http.StatusOK {
			t.Fatalf("provider summary status = %d", provSummaryRes.StatusCode)
		}
		var provDetail ProviderDetail
		if err := json.NewDecoder(provSummaryRes.Body).Decode(&provDetail); err != nil {
			t.Fatal(err)
		}
		_ = provSummaryRes.Body.Close()
		if provDetail.Summary.ExpenseCount != 1 || provDetail.Summary.TotalEnteredAmount != "100.00000000" || provDetail.Summary.TotalMinorUnits != "1000" {
			t.Fatalf("siteA provider summary = %+v, want count=1 total=100.00000000 (1000 minor)", provDetail.Summary)
		}
	})

	// 2. Caller scoped to site A cannot create, edit, move, restore, or record/void payments for site B or null-site.
	t.Run("site-A caller write/move/restore/payment isolation", func(t *testing.T) {
		for _, target := range []*uuid.UUID{&siteB, nil} {
			r := createMultipartExpense("siteA", "forbidden", "50", target)
			_ = r.Body.Close()
			if r.StatusCode != http.StatusForbidden {
				t.Fatalf("create expense target=%v as siteA status = %d, want 403", target, r.StatusCode)
			}
		}
		// Unknown site as org caller returns 404 site_not_found.
		rUnknown := createMultipartExpense("org", "unknown-site", "50", &unknownSite)
		_ = rUnknown.Body.Close()
		if rUnknown.StatusCode != http.StatusNotFound {
			t.Fatalf("create expense unknown site status = %d, want 404", rUnknown.StatusCode)
		}

		forbidden := []struct {
			method, path, body string
		}{
			{http.MethodPost, "/api/v1/expenses/drafts", `{"title":"x","site_id":"` + siteB.String() + `"}`},
			{http.MethodPost, "/api/v1/expenses/drafts", `{"title":"x"}`},
			{http.MethodPut, "/api/v1/expenses/drafts/" + draftB.ID, `{"title":"x"}`},
			{http.MethodPut, "/api/v1/expenses/drafts/" + draftA.ID, `{"site_id":"` + siteB.String() + `"}`},
			{http.MethodDelete, "/api/v1/expenses/drafts/" + draftB.ID, ""},
			{http.MethodPost, "/api/v1/expenses/drafts/" + draftB.ID + "/post", `{}`},
			{http.MethodPut, "/api/v1/expenses/" + expB.ID, `{"title":"x"}`},
			{http.MethodPut, "/api/v1/expenses/" + expNull.ID, `{"title":"x"}`},
			{http.MethodPut, "/api/v1/expenses/" + expA.ID, `{"site_id":"` + siteB.String() + `"}`},
			{http.MethodPut, "/api/v1/expenses/" + expA.ID, `{"site_id":null}`},
			{http.MethodPost, "/api/v1/expenses/" + expB.ID + "/revisions/1/restore", `{}`},
			{http.MethodPost, "/api/v1/expenses/" + expNull.ID + "/revisions/1/restore", `{}`},
			{http.MethodPost, "/api/v1/expenses/" + expB.ID + "/payments", `{"amount":"10","method":"cash"}`},
			{http.MethodPost, "/api/v1/expenses/" + expNull.ID + "/payments", `{"amount":"10","method":"cash"}`},
			{http.MethodPost, "/api/v1/expenses/" + expA.ID + "/payments", `{"amount":"10","method":"cash","site_id":"` + siteB.String() + `"}`},
			{http.MethodPost, "/api/v1/expenses/" + expB.ID + "/payments/" + payB.ID + "/void", `{"reason":"denied"}`},
		}
		for _, tc := range forbidden {
			r := reqAs("siteA", tc.method, tc.path, tc.body, "application/json")
			_ = r.Body.Close()
			if r.StatusCode != http.StatusForbidden {
				t.Fatalf("%s %s body=%s as siteA status = %d, want 403", tc.method, tc.path, tc.body, r.StatusCode)
			}
		}
	})

	// 3. Org-scoped caller sees everything including null-site rows and full summaries.
	t.Run("org-scoped caller sees all sites and null-site", func(t *testing.T) {
		listRes := reqAs("org", http.MethodGet, "/api/v1/expenses", "", "")
		var page pagination.Result[Expense]
		if err := json.NewDecoder(listRes.Body).Decode(&page); err != nil {
			t.Fatal(err)
		}
		_ = listRes.Body.Close()
		if page.Total != 3 {
			t.Fatalf("org list total = %d, want 3", page.Total)
		}

		accSummaryRes := reqAs("org", http.MethodGet, "/api/v1/accounts/"+acc.ID, "", "")
		var accDetail AccountDetail
		if err := json.NewDecoder(accSummaryRes.Body).Decode(&accDetail); err != nil {
			t.Fatal(err)
		}
		_ = accSummaryRes.Body.Close()
		if accDetail.Summary.ExpenseCount != 3 || accDetail.Summary.TotalEnteredAmount != "700.00000000" || accDetail.Summary.TotalMinorUnits != "7000" {
			t.Fatalf("org account summary = %+v, want count=3 total=700.00000000 (7000 minor)", accDetail.Summary)
		}
	})

	// 4. Caller scoped to both A and B can move an expense from A to B, and can restore across A<->B,
	// while still denied moving to org-wide (nil).
	t.Run("two-site caller can move and restore between A and B but not nil", func(t *testing.T) {
		moveRes := reqAs("ab", http.MethodPut, "/api/v1/expenses/"+expA.ID, `{"site_id":"`+siteB.String()+`"}`, "application/json")
		if moveRes.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(moveRes.Body)
			t.Fatalf("move A->B status = %d body = %s", moveRes.StatusCode, body)
		}
		moved := decodeExpense(t, moveRes)
		if moved.SiteID == nil || *moved.SiteID != siteB.String() {
			t.Fatalf("moved site_id = %v, want %s", moved.SiteID, siteB.String())
		}

		// Restore back to revision 1 (siteA) succeeds for ab, fails 403 for siteA-only (because current is siteB).
		denyRestore := reqAs("siteA", http.MethodPost, "/api/v1/expenses/"+expA.ID+"/revisions/1/restore", `{}`, "application/json")
		_ = denyRestore.Body.Close()
		if denyRestore.StatusCode != http.StatusForbidden {
			t.Fatalf("restore on moved siteB expense as siteA status = %d, want 403", denyRestore.StatusCode)
		}
		okRestore := reqAs("ab", http.MethodPost, "/api/v1/expenses/"+expA.ID+"/revisions/1/restore", `{}`, "application/json")
		if okRestore.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(okRestore.Body)
			t.Fatalf("restore A<-B as ab status = %d body = %s", okRestore.StatusCode, body)
		}
		restored := decodeExpense(t, okRestore)
		if restored.SiteID == nil || *restored.SiteID != siteA.String() {
			t.Fatalf("restored site_id = %v, want %s", restored.SiteID, siteA.String())
		}

		denyNull := reqAs("ab", http.MethodPut, "/api/v1/expenses/"+expA.ID, `{"site_id":null}`, "application/json")
		_ = denyNull.Body.Close()
		if denyNull.StatusCode != http.StatusForbidden {
			t.Fatalf("move A->null as ab status = %d, want 403", denyNull.StatusCode)
		}
	})
}
