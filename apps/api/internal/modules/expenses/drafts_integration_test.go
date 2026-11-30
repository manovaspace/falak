package expenses

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/csv"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// TestDraftsNeverCountAndPostingValidates enforces ADR-083: server drafts are
// excluded from balances, lists, summaries, exports, payments and revisions,
// isolate access between author/reader/manager, flag drafts older than 30 days,
// audit draft deletion, and run full validation when posted.
func TestDraftsNeverCountAndPostingValidates(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	// Seed subjects: manager (admin), reader (custom role with finance.entries.read only),
	// and staff (no finance permissions).
	if err := identity.NewPostgresAccessStore(db).CreateRoleDefinition(ctx, identity.RoleDefinition{
		Key:         "finance-reader",
		Name:        "Finance Reader",
		Permissions: []authorization.Permission{identity.PermFinanceEntriesRead},
	}, "test-fixture"); err != nil {
		t.Fatal(err)
	}
	for _, assign := range []struct{ subject, role string }{
		{"draft-manager", "admin"},
		{"draft-author-2", "admin"},
		{"draft-reader", "finance-reader"},
		{"draft-staff", "staff"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, testutil.OrgID, assign.subject, assign.role); err != nil {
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
	Handler{Store: newTestExpenseStore(db), Storage: objects, MaxUpload: 10 << 20, Auth: authenticator}.RegisterRoutes(app.Group("/api/v1"))

	sign := func(subject string) string {
		tok, signErr := orbittoken.SignAccessToken(key, "test-key", subject, time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		return tok
	}
	tokens := map[string]string{
		"manager": sign("draft-manager"),
		"author2": sign("draft-author-2"),
		"reader":  sign("draft-reader"),
		"staff":   sign("draft-staff"),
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

	// Create one account, one provider, and one baseline posted expense.
	accRes := reqAs("manager", http.MethodPost, "/api/v1/accounts", `{"holder_name":"Reza","bank_name":"Melli"}`, "application/json")
	if accRes.StatusCode != http.StatusCreated {
		t.Fatalf("create account status = %d", accRes.StatusCode)
	}
	var acc Account
	if err := json.NewDecoder(accRes.Body).Decode(&acc); err != nil {
		t.Fatal(err)
	}
	_ = accRes.Body.Close()

	provRes := reqAs("manager", http.MethodPost, "/api/v1/providers", `{"name":"Amin Poultry"}`, "application/json")
	if provRes.StatusCode != http.StatusCreated {
		t.Fatalf("create provider status = %d", provRes.StatusCode)
	}
	var prov Provider
	if err := json.NewDecoder(provRes.Body).Decode(&prov); err != nil {
		t.Fatal(err)
	}
	_ = provRes.Body.Close()

	postedRes := reqAs("manager", http.MethodPost, "/api/v1/expenses",
		`category_id=c1111111-1111-1111-1111-111111111111&amount=1000&title=posted-baseline&account_id=`+acc.ID+`&provider_id=`+prov.ID,
		fiber.MIMEApplicationForm)
	if postedRes.StatusCode != http.StatusCreated {
		t.Fatalf("create posted status = %d", postedRes.StatusCode)
	}
	postedBase := decodeExpense(t, postedRes)
	if postedBase.RecordStatus != "posted" {
		t.Fatalf("posted record_status = %q, want posted", postedBase.RecordStatus)
	}

	// Create a partial draft (no category, no amount, with attachment) via multipart.
	var mpBuf bytes.Buffer
	mw := multipart.NewWriter(&mpBuf)
	_ = mw.WriteField("title", "partial draft receipt")
	_ = mw.WriteField("account_id", acc.ID)
	_ = mw.WriteField("provider_id", prov.ID)
	_ = mw.WriteField("amount", "500000")
	_ = mw.WriteField("paid_amount", "200000")
	_ = mw.WriteField("paid_all", "false")
	_ = mw.WriteField("step", "1")
	fw, _ := mw.CreateFormFile("file", "draft.pdf")
	_, _ = fw.Write([]byte("%PDF-1.7\ndraft-bytes"))
	_ = mw.Close()

	d1Res := reqAs("manager", http.MethodPost, "/api/v1/expenses/drafts", mpBuf.String(), mw.FormDataContentType())
	if d1Res.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(d1Res.Body)
		t.Fatalf("create draft status = %d, body = %s", d1Res.StatusCode, body)
	}
	var d1 ExpenseDraft
	if err := json.NewDecoder(d1Res.Body).Decode(&d1); err != nil {
		t.Fatal(err)
	}
	_ = d1Res.Body.Close()
	if d1.RecordStatus != "draft" || d1.Stale || d1.IsOlderThan30Days || d1.CategoryID != nil {
		t.Fatalf("unexpected draft d1 = %+v", d1)
	}

	// Create a second partial draft by author2 with minimal fields.
	d2Res := reqAs("author2", http.MethodPost, "/api/v1/expenses/drafts", `{"title":"author2 draft"}`, "application/json")
	if d2Res.StatusCode != http.StatusCreated {
		t.Fatalf("create d2 status = %d", d2Res.StatusCode)
	}
	var d2 ExpenseDraft
	if err := json.NewDecoder(d2Res.Body).Decode(&d2); err != nil {
		t.Fatal(err)
	}
	_ = d2Res.Body.Close()

	// Strict exclusion across every read, summary, export, payment, and revision path.
	listRes := reqAs("manager", http.MethodGet, "/api/v1/expenses", "", "")
	var listPage pagination.Result[Expense]
	_ = json.NewDecoder(listRes.Body).Decode(&listPage)
	_ = listRes.Body.Close()
	if listPage.Total != 1 || len(listPage.Items) != 1 || listPage.Items[0].ID != postedBase.ID {
		t.Fatalf("GET /expenses leaked draft: %+v", listPage)
	}

	for _, check := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/expenses/" + d1.ID, ""},
		{http.MethodGet, "/api/v1/expenses/" + d1.ID + "/file", ""},
		{http.MethodPut, "/api/v1/expenses/" + d1.ID, `{"title":"tamper"}`},
		{http.MethodPost, "/api/v1/expenses/" + d1.ID + "/payments", `{"amount":"100","method":"cash"}`},
		{http.MethodGet, "/api/v1/expenses/" + d1.ID + "/revisions", ""},
	} {
		r := reqAs("manager", check.method, check.path, check.body, "application/json")
		_ = r.Body.Close()
		if r.StatusCode != http.StatusNotFound {
			t.Fatalf("%s %s on draft status = %d, want 404", check.method, check.path, r.StatusCode)
		}
	}

	csvRes := reqAs("manager", http.MethodGet, "/api/v1/expenses/export.csv", "", "")
	csvRows, _ := csv.NewReader(csvRes.Body).ReadAll()
	_ = csvRes.Body.Close()
	if len(csvRows) != 2 {
		t.Fatalf("export.csv rows = %d, want header + 1 posted expense", len(csvRows))
	}

	accSumRes := reqAs("manager", http.MethodGet, "/api/v1/accounts/"+acc.ID, "", "")
	var accDetail AccountDetail
	_ = json.NewDecoder(accSumRes.Body).Decode(&accDetail)
	_ = accSumRes.Body.Close()
	if accDetail.Summary.ExpenseCount != 1 || accDetail.Summary.TotalMinorUnits != "10000" {
		t.Fatalf("account summary leaked draft: %+v", accDetail.Summary)
	}

	provSumRes := reqAs("manager", http.MethodGet, "/api/v1/providers/"+prov.ID, "", "")
	var provDetail ProviderDetail
	_ = json.NewDecoder(provSumRes.Body).Decode(&provDetail)
	_ = provSumRes.Body.Close()
	if provDetail.Summary.ExpenseCount != 1 || provDetail.Summary.TotalMinorUnits != "10000" {
		t.Fatalf("provider summary leaked draft: %+v", provDetail.Summary)
	}

	monthCount, err := ExpensesThisMonthUsage(ctx, db, testutil.OrgID)
	if err != nil || monthCount != 1 {
		t.Fatalf("ExpensesThisMonthUsage = %d (err=%v), want 1", monthCount, err)
	}

	// Authorization checks: staff 403, reader can read all drafts but cannot write/delete/post.
	for _, staffPath := range []string{"/api/v1/expenses/drafts", "/api/v1/expenses/drafts/" + d1.ID} {
		r := reqAs("staff", http.MethodGet, staffPath, "", "")
		_ = r.Body.Close()
		if r.StatusCode != http.StatusForbidden {
			t.Fatalf("staff GET %s status = %d, want 403", staffPath, r.StatusCode)
		}
	}
	readerList := reqAs("reader", http.MethodGet, "/api/v1/expenses/drafts", "", "")
	var readerPage pagination.Result[ExpenseDraft]
	_ = json.NewDecoder(readerList.Body).Decode(&readerPage)
	_ = readerList.Body.Close()
	if readerList.StatusCode != http.StatusOK || readerPage.Total != 2 {
		t.Fatalf("reader list status=%d total=%d, want 200 total=2", readerList.StatusCode, readerPage.Total)
	}
	for _, forbidden := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/v1/expenses/drafts", `{}`},
		{http.MethodPut, "/api/v1/expenses/drafts/" + d1.ID, `{"title":"x"}`},
		{http.MethodDelete, "/api/v1/expenses/drafts/" + d1.ID, ""},
		{http.MethodPost, "/api/v1/expenses/drafts/" + d1.ID + "/post", ""},
	} {
		r := reqAs("reader", forbidden.method, forbidden.path, forbidden.body, "application/json")
		_ = r.Body.Close()
		if r.StatusCode != http.StatusForbidden {
			t.Fatalf("reader %s %s status = %d, want 403", forbidden.method, forbidden.path, r.StatusCode)
		}
	}

	// Stale (>30 days) flag check.
	if _, err := db.Exec(`UPDATE expenses.expenses SET created_at = now() - interval '31 days' WHERE org_id=$1 AND id=$2`, testutil.OrgID, d2.ID); err != nil {
		t.Fatal(err)
	}
	staleRes := reqAs("manager", http.MethodGet, "/api/v1/expenses/drafts?stale=true", "", "")
	var stalePage pagination.Result[ExpenseDraft]
	_ = json.NewDecoder(staleRes.Body).Decode(&stalePage)
	_ = staleRes.Body.Close()
	if stalePage.Total != 1 || stalePage.Items[0].ID != d2.ID || !stalePage.Items[0].Stale || !stalePage.Items[0].IsOlderThan30Days {
		t.Fatalf("stale drafts page = %+v, want d2 flagged stale", stalePage)
	}

	// Delete draft d2 and verify audited deletion + object cleanup.
	delRes := reqAs("author2", http.MethodDelete, "/api/v1/expenses/drafts/"+d2.ID, "", "")
	_ = delRes.Body.Close()
	if delRes.StatusCode != http.StatusNoContent {
		t.Fatalf("delete draft status = %d, want 204", delRes.StatusCode)
	}
	var remaining int
	if err := db.QueryRow(`SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND id=$2`, testutil.OrgID, d2.ID).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("deleted draft still exists: count=%d err=%v", remaining, err)
	}
	var auditCount int
	if err := db.QueryRow(`SELECT count(*) FROM expenses.expense_audit WHERE org_id=$1 AND action='draft.deleted' AND target_id=$2 AND actor_subject='draft-author-2'`, testutil.OrgID, d2.ID).Scan(&auditCount); err != nil || auditCount != 1 {
		t.Fatalf("audit rows for draft.deleted = %d (err=%v), want 1", auditCount, err)
	}

	// Posting incomplete draft d1 (no category_id yet) fails full validation and stays draft.
	badPost := reqAs("manager", http.MethodPost, "/api/v1/expenses/drafts/"+d1.ID+"/post", "", "")
	badCode := revisionErrorCode(t, badPost)
	if badPost.StatusCode != http.StatusBadRequest || badCode != "expense_category_id_required" {
		t.Fatalf("incomplete post status=%d code=%q, want 400 expense_category_id_required", badPost.StatusCode, badCode)
	}

	// Update d1 with category_id and post it; verify full posted state + payment + revision + summary.
	updRes := reqAs("manager", http.MethodPut, "/api/v1/expenses/drafts/"+d1.ID, `{"category_id":"c1111111-1111-1111-1111-111111111111"}`, "application/json")
	if updRes.StatusCode != http.StatusOK {
		t.Fatalf("update draft status = %d", updRes.StatusCode)
	}
	_ = updRes.Body.Close()

	postRes := reqAs("manager", http.MethodPost, "/api/v1/expenses/drafts/"+d1.ID+"/post", `{"idempotency_key":"post-d1-key"}`, "application/json")
	if postRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(postRes.Body)
		t.Fatalf("post draft status = %d, body = %s", postRes.StatusCode, body)
	}
	postedD1 := decodeExpense(t, postRes)
	if postedD1.RecordStatus != "posted" || postedD1.Status != "partial" || postedD1.PaidEnteredAmount != "200000" || postedD1.RemainingEnteredAmount != "300000" || postedD1.Version != 1 {
		t.Fatalf("posted draft = %+v", postedD1)
	}

	// Draft endpoint now treats posted row as 404.
	afterPostDraftGet := reqAs("manager", http.MethodGet, "/api/v1/expenses/drafts/"+d1.ID, "", "")
	_ = afterPostDraftGet.Body.Close()
	if afterPostDraftGet.StatusCode != http.StatusNotFound {
		t.Fatalf("GET draft after post status = %d, want 404", afterPostDraftGet.StatusCode)
	}

	// Summaries and monthly usage now include posted d1.
	accAfterRes := reqAs("manager", http.MethodGet, "/api/v1/accounts/"+acc.ID, "", "")
	var accAfter AccountDetail
	_ = json.NewDecoder(accAfterRes.Body).Decode(&accAfter)
	_ = accAfterRes.Body.Close()
	if accAfter.Summary.ExpenseCount != 2 || accAfter.Summary.TotalMinorUnits != "5010000" || accAfter.Summary.PaidMinorUnits != "2000000" {
		t.Fatalf("account summary after post = %+v", accAfter.Summary)
	}
	monthAfter, err := ExpensesThisMonthUsage(ctx, db, testutil.OrgID)
	if err != nil || monthAfter != 2 {
		t.Fatalf("ExpensesThisMonthUsage after post = %d (err=%v), want 2", monthAfter, err)
	}
}
