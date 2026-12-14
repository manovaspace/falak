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
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type stubPeriodChecker struct {
	mu     sync.Mutex
	closed func(at time.Time) bool
}

func (s *stubPeriodChecker) setClosed(fn func(at time.Time) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = fn
}

func (s *stubPeriodChecker) IsPeriodClosed(_ context.Context, _ uuid.UUID, at time.Time) (bool, error) {
	s.mu.Lock()
	fn := s.closed
	s.mu.Unlock()
	if fn == nil {
		return false, nil
	}
	return fn(at), nil
}

type recordingLedgerReposter struct {
	mu     sync.Mutex
	events []LedgerRepostEvent
}

func (r *recordingLedgerReposter) RepostExpenseTx(_ context.Context, tx *sql.Tx, event LedgerRepostEvent) error {
	if tx == nil {
		return sql.ErrTxDone
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
	return nil
}

func (r *recordingLedgerReposter) snapshot() []LedgerRepostEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]LedgerRepostEvent, len(r.events))
	copy(out, r.events)
	return out
}

func newScopedHistoryTestEnv(t *testing.T, periods PeriodChecker, reposter LedgerReposter) (
	db *sql.DB,
	objects *memoryObjectStore,
	reqAs func(subject, method, path, body, contentType string) *http.Response,
	app *fiber.App,
	authenticator identity.Authenticator,
) {
	t.Helper()
	db = testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	for _, assign := range []struct{ subject, role string }{
		{"history-admin", "admin"},
		{"history-site-mgr", "site_manager"},
		{"history-accountant", "accountant"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`,
			testutil.OrgID, assign.subject, assign.role); err != nil {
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
	authenticator = identity.Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  identity.Repository{Store: identity.NewPostgresAccessStore(db)},
		Authorizer:  authorizer,
	}
	store := newTestExpenseStore(db).
		WithPeriodChecker(periods).
		WithLedgerReposter(reposter)
	objects = &memoryObjectStore{objects: make(map[string][]byte)}
	app = newTestApp()
	Handler{Store: store, Storage: objects, MaxUpload: 10 << 20, Auth: authenticator}.RegisterRoutes(app.Group("/api/v1"))

	reqAs = func(subject, method, path, body, contentType string) *http.Response {
		t.Helper()
		tok, signErr := orbittoken.SignAccessToken(key, "test-key", subject, time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		res, reqErr := app.Test(req, fiber.TestConfig{Timeout: 0})
		if reqErr != nil {
			t.Fatal(reqErr)
		}
		return res
	}
	return db, objects, reqAs, app, authenticator
}

func TestPostedEditAndRestoreRepostWithoutTouchingPayments(t *testing.T) {
	periods := &stubPeriodChecker{}
	reposter := &recordingLedgerReposter{}
	db, objects, reqAs, _, _ := newScopedHistoryTestEnv(t, periods, reposter)

	// Create account so payment can be recorded.
	accRes := reqAs("history-admin", http.MethodPost, "/api/v1/accounts", `{"holder_name":"Cashier","bank_name":"Melli"}`, "application/json")
	if accRes.StatusCode != http.StatusCreated {
		t.Fatalf("create account status = %d", accRes.StatusCode)
	}
	var acc Account
	if err := json.NewDecoder(accRes.Body).Decode(&acc); err != nil {
		t.Fatal(err)
	}
	_ = accRes.Body.Close()

	// Create posted expense with an attachment.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("title", "initial purchase")
	_ = mw.WriteField("category_id", "c1111111-1111-1111-1111-111111111111")
	_ = mw.WriteField("amount", "1000")
	_ = mw.WriteField("purchase_at", "2026-10-10T06:00:00Z")
	_ = mw.WriteField("account_id", acc.ID)
	fw, _ := mw.CreateFormFile("file", "invoice.pdf")
	const pdfPayload = "%PDF-1.7\noriginal-attachment"
	_, _ = fw.Write([]byte(pdfPayload))
	_ = mw.Close()

	createdRes := reqAs("history-admin", http.MethodPost, "/api/v1/expenses", buf.String(), mw.FormDataContentType())
	if createdRes.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(createdRes.Body)
		t.Fatalf("create expense status = %d, body = %s", createdRes.StatusCode, body)
	}
	exp := decodeExpense(t, createdRes)
	base := "/api/v1/expenses/" + exp.ID

	var storedObjectKey string
	if err := db.QueryRow(`SELECT object_key FROM expenses.attachments WHERE owner_type='entry' AND owner_id=$1 AND removed_at IS NULL`, exp.ID).Scan(&storedObjectKey); err != nil {
		t.Fatal(err)
	}

	// Record a partial payment of 500 Toman -> bumps version to 2.
	payRes := reqAs("history-admin", http.MethodPost, base+"/payments", `{"amount":"500","method":"cash"}`, "application/json")
	if payRes.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(payRes.Body)
		t.Fatalf("record payment status = %d, body = %s", payRes.StatusCode, body)
	}
	payment := decodePayment(t, payRes)

	// 1. Posted edit appends revision 3, invokes re-post seam, and leaves payment & attachment intact.
	editRes := reqAs("history-admin", http.MethodPut, base, `{"title":"edited purchase","amount":"1500","expected_version":2}`, "application/json")
	if editRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(editRes.Body)
		t.Fatalf("edit status = %d, body = %s", editRes.StatusCode, body)
	}
	edited := decodeExpense(t, editRes)
	if edited.Version != 3 || edited.PaidEnteredAmount != "500" || edited.RemainingEnteredAmount != "1000" {
		t.Fatalf("edited = %+v", edited)
	}
	if len(edited.Payments) != 1 || edited.Payments[0].ID != payment.ID {
		t.Fatalf("payments after edit = %+v, want payment preserved", edited.Payments)
	}
	if edited.OriginalFilename == nil || *edited.OriginalFilename != "invoice.pdf" {
		t.Fatalf("attachment metadata lost after edit: %+v", edited)
	}
	if string(objects.objects[storedObjectKey]) != pdfPayload {
		t.Fatalf("attachment bytes changed after edit")
	}

	events := reposter.snapshot()
	if len(events) != 1 || events[0].Action != revisions.ActionUpdated || events[0].Revision != 3 {
		t.Fatalf("repost events after edit = %+v, want 1 updated event at rev 3", events)
	}

	// 2. Refuse edit when total drops below paid_amount (500).
	belowPaidRes := reqAs("history-admin", http.MethodPut, base, `{"amount":"400","expected_version":3}`, "application/json")
	if belowPaidRes.StatusCode != http.StatusConflict || revisionErrorCode(t, belowPaidRes) != "expense_total_below_paid" {
		t.Fatalf("total < paid edit status = %d, want 409 expense_total_below_paid", belowPaidRes.StatusCode)
	}
	if len(reposter.snapshot()) != 1 {
		t.Fatal("failed below-paid edit must not invoke ledger reposter")
	}

	// 3. Restore to revision 1 (amount 1000 >= 500 paid) appends revision 4 (restored),
	// invokes re-post seam, and preserves payment & attachment.
	restoreRes := reqAs("history-admin", http.MethodPost, base+"/revisions/1/restore", `{"expected_version":3}`, "application/json")
	if restoreRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(restoreRes.Body)
		t.Fatalf("restore status = %d, body = %s", restoreRes.StatusCode, body)
	}
	restored := decodeExpense(t, restoreRes)
	if restored.Version != 4 || restored.EnteredAmount != "1000.00000000" || restored.PaidEnteredAmount != "500" || len(restored.Payments) != 1 {
		t.Fatalf("restored = %+v", restored)
	}
	if restored.OriginalFilename == nil || *restored.OriginalFilename != "invoice.pdf" {
		t.Fatalf("attachment metadata lost after restore: %+v", restored)
	}
	events = reposter.snapshot()
	if len(events) != 2 || events[1].Action != revisions.ActionRestored || events[1].Revision != 4 {
		t.Fatalf("repost events after restore = %+v, want restored event at rev 4", events)
	}

	// 4. Record another payment of 400 (paid = 900), edit up to 2000 (rev 6), then try restoring rev 1 (1000) -> OK,
	// wait: pay 600 more so paid = 1100? Total is 1000 so first edit up to 2000 (rev 5), pay 700 (paid = 1200, rev 6),
	// then restoring rev 1 (amount 1000 < 1200 paid) must be refused with 409 expense_total_below_paid.
	upRes := reqAs("history-admin", http.MethodPut, base, `{"amount":"2000","expected_version":4}`, "application/json")
	if upRes.StatusCode != http.StatusOK {
		t.Fatalf("edit up status = %d", upRes.StatusCode)
	}
	_ = upRes.Body.Close()

	pay2Res := reqAs("history-admin", http.MethodPost, base+"/payments", `{"amount":"700","method":"card"}`, "application/json")
	if pay2Res.StatusCode != http.StatusCreated {
		t.Fatalf("pay2 status = %d", pay2Res.StatusCode)
	}
	payment2 := decodePayment(t, pay2Res)

	restoreBelowPaid := reqAs("history-admin", http.MethodPost, base+"/revisions/1/restore", `{"expected_version":6}`, "application/json")
	if restoreBelowPaid.StatusCode != http.StatusConflict || revisionErrorCode(t, restoreBelowPaid) != "expense_total_below_paid" {
		t.Fatalf("restore below paid status = %d, want 409 expense_total_below_paid", restoreBelowPaid.StatusCode)
	}

	// 5. Closed period refuses both edit and restore (and void) without appending revisions or reposting.
	closedBefore := len(reposter.snapshot())
	periods.setClosed(func(at time.Time) bool {
		return at.Year() == 2026 && at.Month() == time.October
	})

	closedEdit := reqAs("history-admin", http.MethodPut, base, `{"title":"in closed period","expected_version":6}`, "application/json")
	if closedEdit.StatusCode != http.StatusForbidden || revisionErrorCode(t, closedEdit) != "period_closed" {
		t.Fatalf("closed period edit status = %d, want 403 period_closed", closedEdit.StatusCode)
	}
	closedRestore := reqAs("history-admin", http.MethodPost, base+"/revisions/3/restore", `{"expected_version":6}`, "application/json")
	if closedRestore.StatusCode != http.StatusForbidden || revisionErrorCode(t, closedRestore) != "period_closed" {
		t.Fatalf("closed period restore status = %d, want 403 period_closed", closedRestore.StatusCode)
	}
	closedVoid := reqAs("history-admin", http.MethodPost, base+"/void", `{"reason":"closed","expected_version":6}`, "application/json")
	if closedVoid.StatusCode != http.StatusForbidden || revisionErrorCode(t, closedVoid) != "period_closed" {
		t.Fatalf("closed period void status = %d, want 403 period_closed", closedVoid.StatusCode)
	}
	// Also refuse moving an expense from an open period INTO a closed period.
	periods.setClosed(func(at time.Time) bool {
		return at.Year() == 2026 && at.Month() == time.September
	})
	moveIntoClosed := reqAs("history-admin", http.MethodPut, base, `{"purchase_at":"2026-09-10T06:00:00Z","expected_version":6}`, "application/json")
	if moveIntoClosed.StatusCode != http.StatusForbidden || revisionErrorCode(t, moveIntoClosed) != "period_closed" {
		t.Fatalf("move into closed period status = %d, want 403 period_closed", moveIntoClosed.StatusCode)
	}
	if len(reposter.snapshot()) != closedBefore {
		t.Fatal("closed period refusals must not invoke ledger reposter")
	}
	periods.setClosed(nil)

	// 6. Void active payments first, then terminal void appends the final voided revision,
	// invokes reposter, excludes from list, and rejects all future edits, restores, payments,
	// payment voids, and re-voids.
	for _, pid := range []string{payment.ID, payment2.ID} {
		vpRes := reqAs("history-admin", http.MethodPost, base+"/payments/"+pid+"/void", `{"reason":"clear active payment before void"}`, "application/json")
		if vpRes.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(vpRes.Body)
			t.Fatalf("void payment %s status = %d, body = %s", pid, vpRes.StatusCode, body)
		}
		_ = vpRes.Body.Close()
	}

	voidRes := reqAs("history-admin", http.MethodPost, base+"/void", `{"reason":"duplicate bill","expected_version":8}`, "application/json")
	if voidRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(voidRes.Body)
		t.Fatalf("void expense status = %d, body = %s", voidRes.StatusCode, body)
	}
	voided := decodeExpense(t, voidRes)
	if voided.RecordStatus != "void" || voided.Version != 9 || voided.VoidedAt == nil || voided.VoidReason == nil || *voided.VoidReason != "duplicate bill" {
		t.Fatalf("voided expense = %+v", voided)
	}

	events = reposter.snapshot()
	lastEvent := events[len(events)-1]
	if lastEvent.Action != revisions.ActionVoided || lastEvent.Revision != 9 {
		t.Fatalf("last repost event = %+v, want voided at rev 9", lastEvent)
	}

	// History remains readable and the voided revision is the last revision.
	histRes := reqAs("history-admin", http.MethodGet, base+"/revisions", "", "")
	if histRes.StatusCode != http.StatusOK {
		t.Fatalf("history status = %d", histRes.StatusCode)
	}
	var histPage pagination.Result[Revision]
	if err := json.NewDecoder(histRes.Body).Decode(&histPage); err != nil {
		t.Fatal(err)
	}
	_ = histRes.Body.Close()
	if histPage.Total != 9 || histPage.Items[0].Revision != 9 || histPage.Items[0].Action != revisions.ActionVoided {
		t.Fatalf("history after void = %+v, want rev 9 action voided first (newest first)", histPage)
	}

	// List excludes voided expense while direct GET still returns it.
	listRes := reqAs("history-admin", http.MethodGet, "/api/v1/expenses", "", "")
	var listPage pagination.Result[Expense]
	_ = json.NewDecoder(listRes.Body).Decode(&listPage)
	_ = listRes.Body.Close()
	if listPage.Total != 0 {
		t.Fatalf("list after void total = %d, want 0", listPage.Total)
	}

	// Terminal void rejects edit, restore, payment, void-payment, and re-void.
	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPut, base, `{"title":"after void","expected_version":9}`},
		{http.MethodPost, base + "/revisions/1/restore", `{"expected_version":9}`},
		{http.MethodPost, base + "/payments", `{"amount":"10","method":"cash"}`},
		{http.MethodPost, base + "/payments/" + payment.ID + "/void", `{"reason":"after void"}`},
		{http.MethodPost, base + "/void", `{"reason":"second void"}`},
	} {
		r := reqAs("history-admin", tc.method, tc.path, tc.body, "application/json")
		code := revisionErrorCode(t, r)
		if r.StatusCode != http.StatusConflict || code != "expense_voided" {
			t.Fatalf("%s %s on voided expense: status=%d code=%q, want 409 expense_voided", tc.method, tc.path, r.StatusCode, code)
		}
	}

	// Version and revision count stay at 9.
	var finalVersion, finalRevCount int
	if err := db.QueryRow(`SELECT version FROM expenses.expenses WHERE id=$1`, exp.ID).Scan(&finalVersion); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM expenses.expense_revisions WHERE expense_id=$1`, exp.ID).Scan(&finalRevCount); err != nil {
		t.Fatal(err)
	}
	if finalVersion != 9 || finalRevCount != 9 {
		t.Fatalf("final version=%d revCount=%d, want 9 and 9", finalVersion, finalRevCount)
	}
}

func TestExpenseRevisionsAndPaymentsDBImmutability(t *testing.T) {
	db, _, reqAs, _, _ := newScopedHistoryTestEnv(t, nil, nil)
	ctx := context.Background()

	accRes := reqAs("history-admin", http.MethodPost, "/api/v1/accounts", `{"holder_name":"Payer","bank_name":"Saderat"}`, "application/json")
	if accRes.StatusCode != http.StatusCreated {
		t.Fatalf("create account status = %d", accRes.StatusCode)
	}
	var acc Account
	_ = json.NewDecoder(accRes.Body).Decode(&acc)
	_ = accRes.Body.Close()

	createRes := reqAs("history-admin", http.MethodPost, "/api/v1/expenses",
		`category_id=c1111111-1111-1111-1111-111111111111&amount=500&title=immutability&account_id=`+acc.ID,
		fiber.MIMEApplicationForm)
	if createRes.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d", createRes.StatusCode)
	}
	exp := decodeExpense(t, createRes)

	payRes := reqAs("history-admin", http.MethodPost, "/api/v1/expenses/"+exp.ID+"/payments", `{"amount":"200","method":"cash"}`, "application/json")
	if payRes.StatusCode != http.StatusCreated {
		t.Fatalf("pay status = %d", payRes.StatusCode)
	}
	payment := decodePayment(t, payRes)

	// Run inside an org-scoped transaction so RLS passes and triggers are exercised directly.
	runBlocked := func(stmt string, args ...any) {
		t.Helper()
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback() }()
		if _, err := tx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, testutil.OrgID.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, stmt, args...); err == nil {
			t.Fatalf("statement unexpectedly succeeded: %s", stmt)
		}
	}

	// Revision table blocks UPDATE and DELETE even as table owner.
	runBlocked(`UPDATE expenses.expense_revisions SET action='updated' WHERE expense_id=$1`, exp.ID)
	runBlocked(`DELETE FROM expenses.expense_revisions WHERE expense_id=$1`, exp.ID)

	// Payment and allocation tables block DELETE and non-void UPDATEs.
	runBlocked(`DELETE FROM expenses.payments WHERE id=$1`, payment.ID)
	runBlocked(`UPDATE expenses.payments SET amount_minor_units=9990 WHERE id=$1`, payment.ID)
	runBlocked(`UPDATE expenses.payments SET request_hash='tampered' WHERE id=$1`, payment.ID)
	runBlocked(`UPDATE expenses.payments SET site_id=NULL WHERE id=$1`, payment.ID)
	runBlocked(`UPDATE expenses.payments SET void_reason=NULL WHERE id=$1`, payment.ID)
	runBlocked(`DELETE FROM expenses.payment_allocations WHERE payment_id=$1`, payment.ID)
	runBlocked(`UPDATE expenses.payment_allocations SET amount_minor_units=9990 WHERE payment_id=$1`, payment.ID)

	// Voiding a payment once via API succeeds; second void or mutating voided row fails.
	voidPayRes := reqAs("history-admin", http.MethodPost, "/api/v1/expenses/"+exp.ID+"/payments/"+payment.ID+"/void", `{"reason":"mistake"}`, "application/json")
	if voidPayRes.StatusCode != http.StatusOK {
		t.Fatalf("void payment status = %d", voidPayRes.StatusCode)
	}
	_ = voidPayRes.Body.Close()

	runBlocked(`UPDATE expenses.payments SET void_reason='rewritten' WHERE id=$1`, payment.ID)
	runBlocked(`DELETE FROM expenses.payments WHERE id=$1`, payment.ID)
}

func TestRevisionHistoryMasksSensitiveFields(t *testing.T) {
	db, _, reqAs, _, _ := newScopedHistoryTestEnv(t, nil, nil)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	// Configure optional fields on the organization so payroll & sensitive identifier
	// extras pass validation.
	store := newTestExpenseStore(db)
	if _, err := store.SaveFieldConfig(ctx, OrgFieldConfig{
		Fields: []FieldDefinition{
			{Key: "source_module", Label: "Source", Type: "string"},
			{Key: "salary", Label: "Salary", Type: "string"},
			{Key: "iban", Label: "IBAN", Type: "string"},
			{Key: "national_code", Label: "National code", Type: "string"},
		},
	}); err != nil {
		t.Fatalf("SaveFieldConfig: %v", err)
	}

	// Create a payroll-derived expense with sensitive fields in extras.
	extrasJSON := `{"source_module":"people","salary":"25000000","iban":"IR123456789012345678901234","national_code":"0012345678"}`
	createRes := reqAs("history-admin", http.MethodPost, "/api/v1/expenses",
		`category_id=c1111111-1111-1111-1111-111111111111&amount=25000000&title=Farvardin+Salary&extras=`+extrasJSON,
		fiber.MIMEApplicationForm)
	if createRes.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(createRes.Body)
		t.Fatalf("create payroll expense status = %d, body = %s", createRes.StatusCode, body)
	}
	exp := decodeExpense(t, createRes)
	base := "/api/v1/expenses/" + exp.ID

	// Edit amount and salary so revision 2 captures a diff of sensitive fields.
	editRes := reqAs("history-admin", http.MethodPut, base, `{
		"amount":"27000000",
		"expected_version":1,
		"extras":{"source_module":"people","salary":"27000000","iban":"IR123456789012345678901234","national_code":"0012345678"}
	}`, "application/json")
	if editRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(editRes.Body)
		t.Fatalf("edit payroll expense status = %d, body = %s", editRes.StatusCode, body)
	}
	_ = editRes.Body.Close()

	// 1. Reader holding finance.history.read without people.manage (site_manager / accountant)
	// sees masked payroll fields and last-4 masked identifiers across revision list and detail.
	for _, reader := range []string{"history-site-mgr", "history-accountant"} {
		listRev := reqAs(reader, http.MethodGet, base+"/revisions", "", "")
		if listRev.StatusCode != http.StatusOK {
			t.Fatalf("%s list revisions status = %d", reader, listRev.StatusCode)
		}
		var page pagination.Result[Revision]
		if err := json.NewDecoder(listRev.Body).Decode(&page); err != nil {
			t.Fatal(err)
		}
		_ = listRev.Body.Close()
		if len(page.Items) != 2 {
			t.Fatalf("%s revisions len = %d, want 2", reader, len(page.Items))
		}
		rev2 := page.Items[0]
		var foundAmount, foundExtras bool
		for _, ch := range rev2.Changes {
			if ch.Field == "amount" {
				foundAmount = true
				if ch.Before != revisions.RedactedPlaceholder || ch.After != revisions.RedactedPlaceholder {
					t.Fatalf("%s amount change leaked: %+v", reader, ch)
				}
			}
			if ch.Field == "extras" {
				foundExtras = true
				beforeMap := ch.Before.(map[string]any)
				afterMap := ch.After.(map[string]any)
				if beforeMap["salary"] != revisions.RedactedPlaceholder || afterMap["salary"] != revisions.RedactedPlaceholder {
					t.Fatalf("%s extras salary leaked in diff: before=%v after=%v", reader, beforeMap, afterMap)
				}
				if beforeMap["iban"] != "****1234" || beforeMap["national_code"] != "****5678" {
					t.Fatalf("%s identifiers not last-4 masked in diff: %v", reader, beforeMap)
				}
			}
		}
		if !foundAmount || !foundExtras {
			t.Fatalf("%s expected amount & extras changes, got %+v", reader, rev2.Changes)
		}

		// Single revision read masks snapshot as well.
		singleRev := reqAs(reader, http.MethodGet, base+"/revisions/2", "", "")
		if singleRev.StatusCode != http.StatusOK {
			t.Fatalf("%s get revision 2 status = %d", reader, singleRev.StatusCode)
		}
		var detail Revision
		if err := json.NewDecoder(singleRev.Body).Decode(&detail); err != nil {
			t.Fatal(err)
		}
		_ = singleRev.Body.Close()
		if detail.Snapshot["amount"] != revisions.RedactedPlaceholder || detail.Snapshot["title"] != revisions.RedactedPlaceholder {
			t.Fatalf("%s snapshot leaked payroll fields: %+v", reader, detail.Snapshot)
		}
		snapExtras := detail.Snapshot["extras"].(map[string]any)
		if snapExtras["salary"] != revisions.RedactedPlaceholder || snapExtras["iban"] != "****1234" || snapExtras["national_code"] != "****5678" {
			t.Fatalf("%s snapshot extras leaked: %+v", reader, snapExtras)
		}
	}

	// 2. Admin holding the admin system role (which grants people.manage and
	// parties.sensitive.read) sees unmasked payroll fields and unmasked identifiers.
	adminRev := reqAs("history-admin", http.MethodGet, base+"/revisions/2", "", "")
	if adminRev.StatusCode != http.StatusOK {
		t.Fatalf("admin get revision 2 status = %d", adminRev.StatusCode)
	}
	var adminDetail Revision
	_ = json.NewDecoder(adminRev.Body).Decode(&adminDetail)
	_ = adminRev.Body.Close()
	if adminDetail.Snapshot["amount"] != "27000000" {
		t.Fatalf("admin snapshot amount = %v, want 27000000", adminDetail.Snapshot["amount"])
	}
	adminExtras := adminDetail.Snapshot["extras"].(map[string]any)
	if adminExtras["salary"] != "27000000" {
		t.Fatalf("admin snapshot salary = %v, want 27000000", adminExtras["salary"])
	}
	if adminExtras["iban"] != "IR123456789012345678901234" || adminExtras["national_code"] != "0012345678" {
		t.Fatalf("admin with parties.sensitive.read should get full identifiers: %+v", adminExtras)
	}

	// 3. Restoring revision 1 by accountant (who has finance.history.restore but not people.manage)
	// still restores the real stored snapshot values without corrupting them with "[masked]".
	restoreRes := reqAs("history-accountant", http.MethodPost, base+"/revisions/1/restore", `{"expected_version":2}`, "application/json")
	if restoreRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(restoreRes.Body)
		t.Fatalf("accountant restore status = %d, body = %s", restoreRes.StatusCode, body)
	}
	_ = restoreRes.Body.Close()

	// Admin verifies the restored amount is the real unmasked 25000000.
	afterRestore := reqAs("history-admin", http.MethodGet, base, "", "")
	restoredExp := decodeExpense(t, afterRestore)
	if restoredExp.EnteredAmount != "25000000.00000000" || restoredExp.Version != 3 {
		t.Fatalf("after restore = %+v, want amount 25000000 version 3", restoredExp)
	}

	// 4. people.manage alone does not unmask payroll: the salary stays masked, and
	// identifiers are last-4. Holding people.payroll.read unmasks the salary; the
	// identifiers stay last-4 until parties.sensitive.read is held too.
	for _, tc := range []struct {
		name       string
		perms      []authorization.Permission
		wantSalary string
	}{
		{"people.manage only", []authorization.Permission{identity.PermFinanceHistoryRead, identity.PermPeopleManage}, revisions.RedactedPlaceholder},
		{"people.payroll.read", []authorization.Permission{identity.PermFinanceHistoryRead, identity.PermPeoplePayrollRead}, "25000000"},
	} {
		payrollOnlyApp := newTestApp()
		payrollOnlyChecker := &fakePermChecker{allowed: tc.perms}
		payrollOnlyApp.Use(func(c fiber.Ctx) error {
			c.Locals("checker", payrollOnlyChecker)
			principal := identity.Principal{OrgID: testutil.OrgID, Subject: "payroll-only"}
			c.Locals("principal", principal)
			c.SetContext(identity.WithAuthorization(c.Context(), payrollOnlyChecker, principal.AuthorizationPrincipal()))
			return c.Next()
		})
		payrollOnlyApp.Get("/revisions/:revision", func(c fiber.Ctx) error {
			return c.JSON(maskRevisionForCaller(c.Context(), Revision{
				Snapshot: map[string]any{
					"amount": "25000000",
					"extras": map[string]any{
						"source_module": "people",
						"salary":        "25000000",
						"iban":          "IR123456789012345678901234",
						"national_code": "0012345678",
					},
				},
			}, true))
		})
		payrollOnlyRes, err := payrollOnlyApp.Test(httptest.NewRequest(http.MethodGet, "/revisions/1", nil), fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		var payrollOnly Revision
		_ = json.NewDecoder(payrollOnlyRes.Body).Decode(&payrollOnly)
		_ = payrollOnlyRes.Body.Close()
		payrollOnlyExtras := payrollOnly.Snapshot["extras"].(map[string]any)
		if payrollOnlyExtras["salary"] != tc.wantSalary || payrollOnlyExtras["iban"] != "****1234" || payrollOnlyExtras["national_code"] != "****5678" {
			t.Fatalf("%s without parties.sensitive.read = %+v, want salary %q + ****1234 / ****5678", tc.name, payrollOnlyExtras, tc.wantSalary)
		}
	}

	checker := &fakePermChecker{allowed: []authorization.Permission{
		identity.PermFinanceHistoryRead,
		identity.PermPeopleManage,
		identity.PermPartiesSensitiveRead,
	}}
	testApp := newTestApp()
	testApp.Use(func(c fiber.Ctx) error {
		c.Locals("checker", checker)
		principal := identity.Principal{OrgID: testutil.OrgID, Subject: "unmasker"}
		c.Locals("principal", principal)
		c.SetContext(identity.WithAuthorization(c.Context(), checker, principal.AuthorizationPrincipal()))
		return c.Next()
	})
	testApp.Get("/revisions/:revision", func(c fiber.Ctx) error {
		return c.JSON(maskRevisionForCaller(c.Context(), Revision{
			Snapshot: map[string]any{
				"amount": "25000000",
				"extras": map[string]any{
					"source_module": "people",
					"salary":        "25000000",
					"iban":          "IR123456789012345678901234",
					"national_code": "0012345678",
				},
			},
		}, true))
	})
	unmaskReq := httptest.NewRequest(http.MethodGet, "/revisions/1", nil)
	unmaskRes, err := testApp.Test(unmaskReq, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	var unmasked Revision
	_ = json.NewDecoder(unmaskRes.Body).Decode(&unmasked)
	_ = unmaskRes.Body.Close()
	if unmasked.Snapshot["extras"].(map[string]any)["iban"] != "IR123456789012345678901234" {
		t.Fatalf("unmasked iban = %v, want full IBAN", unmasked.Snapshot["extras"])
	}
}

func TestVoidExpenseRefusesActivePayments(t *testing.T) {
	db, _, reqAs, _, _ := newScopedHistoryTestEnv(t, nil, nil)

	accRes := reqAs("history-admin", http.MethodPost, "/api/v1/accounts", `{"holder_name":"Cashier","bank_name":"Melli"}`, "application/json")
	if accRes.StatusCode != http.StatusCreated {
		t.Fatalf("create account status = %d", accRes.StatusCode)
	}
	var acc Account
	_ = json.NewDecoder(accRes.Body).Decode(&acc)
	_ = accRes.Body.Close()

	createRes := reqAs("history-admin", http.MethodPost, "/api/v1/expenses",
		`category_id=c1111111-1111-1111-1111-111111111111&amount=1000&title=active-payment-guard&account_id=`+acc.ID,
		fiber.MIMEApplicationForm)
	if createRes.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d", createRes.StatusCode)
	}
	exp := decodeExpense(t, createRes)
	base := "/api/v1/expenses/" + exp.ID

	payRes := reqAs("history-admin", http.MethodPost, base+"/payments", `{"amount":"400","method":"cash"}`, "application/json")
	if payRes.StatusCode != http.StatusCreated {
		t.Fatalf("pay status = %d", payRes.StatusCode)
	}
	payment := decodePayment(t, payRes)

	// Attempting to void while an active payment exists returns 409 expense_has_active_payments
	// and leaves status posted, version unchanged, and no voided revision.
	refusedRes := reqAs("history-admin", http.MethodPost, base+"/void", `{"reason":"duplicate","expected_version":2}`, "application/json")
	if refusedCode := revisionErrorCode(t, refusedRes); refusedRes.StatusCode != http.StatusConflict || refusedCode != "expense_has_active_payments" {
		t.Fatalf("void with active payment: status=%d code=%q, want 409 expense_has_active_payments", refusedRes.StatusCode, refusedCode)
	}

	var status string
	var version, voidRevCount int
	if err := db.QueryRow(`SELECT record_status, version FROM expenses.expenses WHERE id=$1`, exp.ID).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != "posted" || version != 2 {
		t.Fatalf("after refused void: status=%q version=%d, want posted version 2", status, version)
	}
	if err := db.QueryRow(`SELECT count(*) FROM expenses.expense_revisions WHERE expense_id=$1 AND action='voided'`, exp.ID).Scan(&voidRevCount); err != nil {
		t.Fatal(err)
	}
	if voidRevCount != 0 {
		t.Fatalf("voided revision count = %d, want 0", voidRevCount)
	}

	// Void the active payment -> version advances to 3, then voiding the expense succeeds.
	voidPayRes := reqAs("history-admin", http.MethodPost, base+"/payments/"+payment.ID+"/void", `{"reason":"reversed payment"}`, "application/json")
	if voidPayRes.StatusCode != http.StatusOK {
		t.Fatalf("void payment status = %d", voidPayRes.StatusCode)
	}
	_ = voidPayRes.Body.Close()

	voidRes := reqAs("history-admin", http.MethodPost, base+"/void", `{"reason":"duplicate","expected_version":3}`, "application/json")
	if voidRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(voidRes.Body)
		t.Fatalf("void after clearing payments status = %d, body = %s", voidRes.StatusCode, body)
	}
	voided := decodeExpense(t, voidRes)
	if voided.RecordStatus != "void" || voided.Version != 4 {
		t.Fatalf("voided = %+v, want status=void version=4", voided)
	}
}

type fakePermChecker struct {
	allowed []authorization.Permission
}

func (f *fakePermChecker) Check(_ context.Context, _ authorization.Principal, perm authorization.Permission, _ authorization.Resource) (authorization.Decision, error) {
	return authorization.Decision{Allowed: slices.Contains(f.allowed, perm)}, nil
}

func (f *fakePermChecker) AllowedScopes(_ context.Context, _ authorization.Principal, _ authorization.Permission, _ string) (bool, []string, error) {
	return true, nil, nil
}
