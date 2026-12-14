package expenses

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func TestCreateExpenseWithInitialPayment(t *testing.T) {
	server := newExpenseTestServer(t)
	fields := map[string]string{
		"title":          "advance payment",
		"category_id":    "c1111111-1111-1111-1111-111111111111",
		"amount":         "10000000",
		"purchase_at":    "2026-10-10T06:00:00+03:30",
		"due_on":         "2026-11-10",
		"paid_amount":    "2000000",
		"payment_method": "transfer",
		"account_id":     insertAccount(t, server),
	}
	response := server.upload(t, fields, "advance.pdf", []byte("%PDF-1.7\nadvance"))
	if response.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("create with initial payment status = %d, body = %s", response.StatusCode, body)
	}
	created := decodeExpense(t, response)
	if created.Status != "partial" || created.PaidEnteredAmount != "2000000" || created.RemainingEnteredAmount != "8000000" {
		t.Fatalf("created expense = %q / %q / %q, want partial / 2000000 / 8000000", created.Status, created.PaidEnteredAmount, created.RemainingEnteredAmount)
	}
	if created.PaidMinorUnits != "20000000" || created.RemainingMinorUnits != "80000000" {
		t.Fatalf("created minor units = %q / %q, want 20000000 / 80000000", created.PaidMinorUnits, created.RemainingMinorUnits)
	}
	if created.DueOn == nil || *created.DueOn != "2026-11-10" {
		t.Fatalf("created due_on = %v, want 2026-11-10", created.DueOn)
	}
	if len(created.Payments) != 1 {
		t.Fatalf("created expense carries %d payments, want 1", len(created.Payments))
	}
	payment := created.Payments[0]
	if payment.Method != "transfer" || payment.EnteredAmount != "2000000.00000000" || payment.AmountMinorUnits != "20000000" {
		t.Fatalf("initial payment = %+v", payment)
	}
	if payment.ExpenseID != created.ID || payment.RecordedBySubject != "expense-manager" || payment.VoidedAt != nil {
		t.Fatalf("initial payment attribution = %+v", payment)
	}
	// paid_at defaults to the expense's purchase_at: 06:00+03:30 is 02:30 UTC.
	if want := time.Date(2026, 10, 10, 2, 30, 0, 0, time.UTC); !payment.PaidAt.Equal(want) {
		t.Fatalf("initial payment paid_at = %v, want %v", payment.PaidAt, want)
	}
	// A create-time payment has no idempotency key; the column must hold NULL.
	var idempotencyKey sql.NullString
	if err := server.db.QueryRow(`SELECT idempotency_key FROM payments WHERE id=$1`, payment.ID).Scan(&idempotencyKey); err != nil {
		t.Fatal(err)
	}
	if idempotencyKey.Valid {
		t.Fatalf("create-time payment stored idempotency_key %q, want NULL", idempotencyKey.String)
	}

	var expensesBefore, paymentsBefore int
	if err := server.db.QueryRow(`SELECT count(*) FROM expenses`).Scan(&expensesBefore); err != nil {
		t.Fatal(err)
	}
	if err := server.db.QueryRow(`SELECT count(*) FROM payments`).Scan(&paymentsBefore); err != nil {
		t.Fatal(err)
	}
	fields["paid_amount"] = "11000000"
	overpaid := server.upload(t, fields, "overpaid.pdf", []byte("%PDF-1.7\noverpaid"))
	if overpaid.StatusCode != fiber.StatusBadRequest {
		body, _ := io.ReadAll(overpaid.Body)
		t.Fatalf("overpaid initial payment status = %d, want 400, body = %s", overpaid.StatusCode, body)
	}
	_ = overpaid.Body.Close()
	var expensesAfter, paymentsAfter int
	if err := server.db.QueryRow(`SELECT count(*) FROM expenses`).Scan(&expensesAfter); err != nil {
		t.Fatal(err)
	}
	if err := server.db.QueryRow(`SELECT count(*) FROM payments`).Scan(&paymentsAfter); err != nil {
		t.Fatal(err)
	}
	if expensesAfter != expensesBefore || paymentsAfter != paymentsBefore {
		t.Fatalf("rejected create persisted rows: expenses %d -> %d, payments %d -> %d", expensesBefore, expensesAfter, paymentsBefore, paymentsAfter)
	}
	if len(server.objects.objects) != 1 {
		t.Fatalf("rejected create left %d object(s), want only the accepted expense", len(server.objects.objects))
	}
}

func TestCreateExpenseRollsBackWhenPaymentInsertFails(t *testing.T) {
	server := newExpenseTestServer(t)
	if _, err := server.db.Exec(`CREATE FUNCTION reject_payment_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected payment failure'; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`CREATE TRIGGER reject_payment_insert BEFORE INSERT ON payments FOR EACH ROW EXECUTE FUNCTION reject_payment_insert()`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = server.db.Exec(`DROP TRIGGER IF EXISTS reject_payment_insert ON payments`)
		_, _ = server.db.Exec(`DROP FUNCTION IF EXISTS reject_payment_insert()`)
	})
	fields := map[string]string{
		"title": "rolled back", "category_id": "c1111111-1111-1111-1111-111111111111",
		"amount": "10000000", "purchase_at": "2026-10-10T06:00:00+03:30",
		"paid_amount": "2000000", "payment_method": "cash",
		"account_id": insertAccount(t, server),
	}
	response := server.upload(t, fields, "rolled-back.pdf", []byte("%PDF-1.7\nrolled back"))
	if response.StatusCode != fiber.StatusInternalServerError {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("failed payment insert status = %d, want 500, body = %s", response.StatusCode, body)
	}
	_ = response.Body.Close()
	var expenses int
	if err := server.db.QueryRow(`SELECT count(*) FROM expenses`).Scan(&expenses); err != nil {
		t.Fatal(err)
	}
	if expenses != 0 {
		t.Fatalf("failed payment insert persisted %d expense row(s), want zero", expenses)
	}
	if len(server.objects.objects) != 0 {
		t.Fatalf("failed payment insert left %d object(s), want cleanup", len(server.objects.objects))
	}
}

func TestCreateExpenseRejectsInvalidDueOnBeforeUpload(t *testing.T) {
	server := newExpenseTestServer(t)
	for _, dueOn := range []string{"2026-02-30", "2026-11-10T00:00:00Z"} {
		fields := map[string]string{
			"title": "bad due date", "category_id": "c1111111-1111-1111-1111-111111111111",
			"amount": "10000000", "purchase_at": "2026-10-10T06:00:00+03:30",
			"due_on": dueOn,
		}
		response := server.upload(t, fields, "bad-due-on.pdf", []byte("%PDF-1.7\nbad due date"))
		if response.StatusCode != fiber.StatusBadRequest {
			body, _ := io.ReadAll(response.Body)
			t.Fatalf("due_on %q status = %d, want 400, body = %s", dueOn, response.StatusCode, body)
		}
		_ = response.Body.Close()
		var expenses int
		if err := server.db.QueryRow(`SELECT count(*) FROM expenses`).Scan(&expenses); err != nil {
			t.Fatal(err)
		}
		if expenses != 0 {
			t.Fatalf("due_on %q persisted %d expense row(s), want zero", dueOn, expenses)
		}
		if len(server.objects.objects) != 0 {
			t.Fatalf("due_on %q left %d object(s), want validation before upload", dueOn, len(server.objects.objects))
		}
	}
}

func TestCreateExpensePaymentFieldsWithoutAmountAreIgnored(t *testing.T) {
	server := newExpenseTestServer(t)
	fields := map[string]string{
		"title": "no payment", "category_id": "c1111111-1111-1111-1111-111111111111",
		"amount": "10000000", "purchase_at": "2026-10-10T06:00:00+03:30",
		"due_on": "2126-11-10", "payment_method": "transfer", "paid_at": "2026-10-20T10:00:00Z",
	}
	response := server.upload(t, fields, "no-payment.pdf", []byte("%PDF-1.7\nno payment"))
	if response.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("create without paid_amount status = %d, want 201, body = %s", response.StatusCode, body)
	}
	created := decodeExpense(t, response)
	if created.Status != "unpaid" || created.IsOverdue || created.PaidEnteredAmount != "0" || created.RemainingEnteredAmount != "10000000" {
		t.Fatalf("expense without paid_amount = %q / overdue %v / %q / %q, want unpaid / false / 0 / 10000000", created.Status, created.IsOverdue, created.PaidEnteredAmount, created.RemainingEnteredAmount)
	}
	if len(created.Payments) != 0 {
		t.Fatalf("expense without paid_amount carries %d payments, want none", len(created.Payments))
	}
	var payments int
	if err := server.db.QueryRow(`SELECT count(*) FROM payment_allocations WHERE entry_id=$1`, created.ID).Scan(&payments); err != nil {
		t.Fatal(err)
	}
	if payments != 0 {
		t.Fatalf("expense without paid_amount stored %d payment row(s), want none", payments)
	}

	fields["title"] = "explicit paid at"
	fields["paid_amount"] = "1000000"
	fields["account_id"] = insertAccount(t, server)
	fields["payment_method"] = "card"
	fields["paid_at"] = "2026-10-20T10:00:00Z"
	response = server.upload(t, fields, "explicit-paid-at.pdf", []byte("%PDF-1.7\nexplicit paid at"))
	if response.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("create with explicit paid_at status = %d, want 201, body = %s", response.StatusCode, body)
	}
	created = decodeExpense(t, response)
	if len(created.Payments) != 1 {
		t.Fatalf("expense with explicit paid_at carries %d payments, want 1", len(created.Payments))
	}
	wantPaidAt := time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC)
	if !created.Payments[0].PaidAt.Equal(wantPaidAt) || created.Payments[0].Method != "card" {
		t.Fatalf("explicit payment = %v / %q, want %v / card", created.Payments[0].PaidAt, created.Payments[0].Method, wantPaidAt)
	}
	if created.Payments[0].PaidAt.Equal(created.PurchaseAt) {
		t.Fatal("explicit paid_at was replaced by purchase_at")
	}
}

func TestPaymentSchemaConstraints(t *testing.T) {
	server := newExpenseTestServer(t)
	expense := decodeExpense(t, server.upload(t, expenseFields("schema", "2026-10-10T06:00:00+03:30", ""), "r.pdf", []byte("%PDF-1.7\nx")))
	const insert = `INSERT INTO payments(id,org_id,direction,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key) VALUES($1,$2,'out',$3,$4,now(),'cash','tester',$5)`
	if _, err := server.db.Exec(insert, uuid.New(), testutil.OrgID, "0", "0", uuid.NewString()); err == nil {
		t.Fatal("zero-amount payment was accepted")
	}
	paymentID := uuid.New()
	if _, err := server.db.Exec(insert, paymentID, testutil.OrgID, "1", "10", "same-key"); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(insert, uuid.New(), testutil.OrgID, "1", "10", "same-key"); err == nil {
		t.Fatal("duplicate idempotency key was accepted")
	}
	if _, err := server.db.Exec(`INSERT INTO payments(id,org_id,direction,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key) VALUES($1,$2,'out','1','10',now(),'barter','tester',$3)`, uuid.New(), testutil.OrgID, uuid.NewString()); err == nil {
		t.Fatal("unknown payment method was accepted")
	}
	if _, err := server.db.Exec(insert, uuid.New(), testutil.OrgID, "1", "100", uuid.NewString()); err == nil {
		t.Fatal("payment whose Rial minor units disagree with the toman amount was accepted")
	}
	const voidInsert = `INSERT INTO payments(id,org_id,direction,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key,voided_at,voided_by_subject,void_reason) VALUES($1,$2,'out','1','10',now(),'cash','tester',$3,now(),'tester',$4)`
	if _, err := server.db.Exec(voidInsert, uuid.New(), testutil.OrgID, uuid.NewString(), nil); err == nil {
		t.Fatal("voided payment without a reason was accepted")
	}
	if _, err := server.db.Exec(voidInsert, uuid.New(), testutil.OrgID, uuid.NewString(), "no"); err == nil {
		t.Fatal("void reason shorter than 3 characters was accepted")
	}

	// Both amount columns move together so only the append-only trigger can
	// reject the update; the Rial/toman ratio CHECK stays satisfied.
	if _, err := server.db.Exec(`UPDATE payments SET entered_amount=2, amount_minor_units=20 WHERE id=$1`, paymentID); err == nil {
		t.Fatal("recorded payment amount was updated")
	}

	var paidBefore time.Time
	var amountBefore string
	if err := server.db.QueryRow(`SELECT paid_at,amount_minor_units::text FROM payments WHERE id=$1`, paymentID).Scan(&paidBefore, &amountBefore); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`UPDATE payments SET voided_at=now(),voided_by_subject='tester',void_reason='typo' WHERE id=$1`, paymentID); err != nil {
		t.Fatalf("first void was rejected: %v", err)
	}
	var paidAfter time.Time
	var amountAfter, voidedBy, voidReason string
	if err := server.db.QueryRow(`SELECT paid_at,amount_minor_units::text,voided_by_subject,void_reason FROM payments WHERE id=$1`, paymentID).Scan(&paidAfter, &amountAfter, &voidedBy, &voidReason); err != nil {
		t.Fatal(err)
	}
	if !paidAfter.Equal(paidBefore) || amountAfter != amountBefore || voidedBy != "tester" || voidReason != "typo" {
		t.Fatalf("void changed recorded values: paid_at %v -> %v, amount %s -> %s, voided_by %q, reason %q", paidBefore, paidAfter, amountBefore, amountAfter, voidedBy, voidReason)
	}
	if _, err := server.db.Exec(`UPDATE payments SET void_reason='again' WHERE id=$1`, paymentID); err == nil {
		t.Fatal("second update on a voided payment was accepted")
	}
	if _, err := server.db.Exec(`DELETE FROM payments WHERE id=$1`, paymentID); err == nil {
		t.Fatal("payment delete was accepted")
	}

	var dueOnType string
	if err := server.db.QueryRow(`SELECT pg_typeof(due_on)::text FROM expenses WHERE id=$1`, expense.ID).Scan(&dueOnType); err != nil {
		t.Fatalf("due_on column missing: %v", err)
	}
	if dueOnType != "date" {
		t.Fatalf("expenses.due_on type = %q, want date", dueOnType)
	}
}

// paymentTestServer signs tokens for more than one subject so the payment
// permission boundary can be exercised. The upload fixture signs only the admin
// token and keeps its key private.
type paymentTestServer struct {
	expenseTestServer
	key *rsa.PrivateKey
}

func newPaymentTestServer(t *testing.T) paymentTestServer {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	for _, grant := range []struct{ subject, role string }{
		{"expense-manager", "admin"},
		{"expense-supervisor", "supervisor"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, testutil.OrgID, grant.subject, grant.role); err != nil {
			t.Fatal(err)
		}
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"test-key": &key.PublicKey}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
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
	objects := &memoryObjectStore{objects: make(map[string][]byte)}
	app := newTestApp()
	api := app.Group("/api/v1")
	Handler{Store: newTestExpenseStore(db), Storage: objects, MaxUpload: 32, Auth: identity.Authenticator{FallbackOrg: testutil.OrgID, Verifier: verifier, Repository: identity.Repository{Store: identity.NewPostgresAccessStore(db)}, Authorizer: authorizer}}.RegisterRoutes(api)
	return paymentTestServer{
		expenseTestServer: expenseTestServer{app: app, db: db, objects: objects, token: signPaymentToken(t, key, "expense-manager")},
		key:               key,
	}
}

func signPaymentToken(t *testing.T, key *rsa.PrivateKey, subject string) string {
	t.Helper()
	token, err := orbittoken.SignAccessToken(key, "test-key", subject, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func (s paymentTestServer) tokenFor(t *testing.T, subject string) string {
	t.Helper()
	return signPaymentToken(t, s.key, subject)
}

// postJSON issues a JSON request without touching *testing.T so it is safe from
// a goroutine that races another payment.
func postJSON(server expenseTestServer, method, path, body, token string) (*http.Response, error) {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	return server.app.Test(request, fiber.TestConfig{Timeout: 0})
}

func (s paymentTestServer) postJSON(t *testing.T, method, path, body, token string) *http.Response {
	t.Helper()
	response, err := postJSON(s.expenseTestServer, method, path, body, token)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func decodePayment(t *testing.T, response *http.Response) Payment {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var payment Payment
	if err := json.NewDecoder(response.Body).Decode(&payment); err != nil {
		t.Fatal(err)
	}
	return payment
}

func createTenMillionExpense(t *testing.T, server expenseTestServer) Expense {
	t.Helper()
	response := server.upload(t, map[string]string{
		"title": "payments", "category_id": "c1111111-1111-1111-1111-111111111111",
		"amount": "10000000", "purchase_at": "2026-10-10T06:00:00+03:30",
	}, "payments.pdf", []byte("%PDF-1.7\npayments"))
	if response.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("create expense status = %d, body = %s", response.StatusCode, body)
	}
	return decodeExpense(t, response)
}

func paymentCount(t *testing.T, server expenseTestServer, expenseID string) int {
	t.Helper()
	var count int
	if err := server.db.QueryRow(`SELECT count(*) FROM payment_allocations WHERE entry_id=$1`, expenseID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func getExpense(t *testing.T, server expenseTestServer, expenseID string) Expense {
	t.Helper()
	response := server.request(t, http.MethodGet, "/api/v1/expenses/"+expenseID, "", "")
	if response.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		t.Fatalf("get expense status = %d, body = %s", response.StatusCode, body)
	}
	return decodeExpense(t, response)
}

func TestRecordPaymentOverpayIdempotencyAndVoid(t *testing.T) {
	server := newPaymentTestServer(t)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	path := "/api/v1/expenses/" + expense.ID + "/payments"

	first := server.postJSON(t, http.MethodPost, path, `{"amount":"2000000","method":"cash","reference":"RC-1","note":"part one","idempotency_key":"k1"}`, server.token)
	if first.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(first.Body)
		_ = first.Body.Close()
		t.Fatalf("record payment status = %d, want 201, body = %s", first.StatusCode, body)
	}
	payment := decodePayment(t, first)
	if payment.ExpenseID != expense.ID || payment.Method != "cash" || payment.AmountMinorUnits != "20000000" || payment.EnteredAmount != "2000000.00000000" {
		t.Fatalf("recorded payment = %+v", payment)
	}
	if payment.Reference == nil || *payment.Reference != "RC-1" || payment.Note == nil || *payment.Note != "part one" {
		t.Fatalf("recorded payment reference/note = %v / %v", payment.Reference, payment.Note)
	}
	if payment.RecordedBySubject != "expense-manager" || payment.VoidedAt != nil {
		t.Fatalf("recorded payment attribution = %+v", payment)
	}
	detail := getExpense(t, server.expenseTestServer, expense.ID)
	if detail.Status != "partial" || detail.PaidEnteredAmount != "2000000" || detail.RemainingEnteredAmount != "8000000" || len(detail.Payments) != 1 {
		t.Fatalf("expense after first payment = %q / %q / %q with %d payments", detail.Status, detail.PaidEnteredAmount, detail.RemainingEnteredAmount, len(detail.Payments))
	}
	// The history list carries the payment facts of a payment revision.
	historyResponse := server.postJSON(t, http.MethodGet, "/api/v1/expenses/"+expense.ID+"/revisions", "", server.token)
	if historyResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("history status = %d", historyResponse.StatusCode)
	}
	var history pagination.Result[Revision]
	if err := json.NewDecoder(historyResponse.Body).Decode(&history); err != nil {
		t.Fatal(err)
	}
	_ = historyResponse.Body.Close()
	if len(history.Items) == 0 || history.Items[0].Action != "payment_recorded" || history.Items[0].Details["payment_id"] != payment.ID || history.Items[0].Details["method"] != "cash" {
		t.Fatalf("latest revision = %+v", history.Items)
	}
	var firstPaidAt time.Time
	var firstRecordedAt time.Time
	if err := server.db.QueryRow(`SELECT paid_at,recorded_at FROM payments WHERE id=$1`, payment.ID).Scan(&firstPaidAt, &firstRecordedAt); err != nil {
		t.Fatal(err)
	}

	replay := server.postJSON(t, http.MethodPost, path, `{"amount":"2000000","method":"cash","idempotency_key":"k1"}`, server.token)
	if replay.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(replay.Body)
		_ = replay.Body.Close()
		t.Fatalf("replayed payment status = %d, want 201, body = %s", replay.StatusCode, body)
	}
	replayed := decodePayment(t, replay)
	if replayed.ID != payment.ID {
		t.Fatalf("replay created payment %q, want the original %q", replayed.ID, payment.ID)
	}
	if got := paymentCount(t, server.expenseTestServer, expense.ID); got != 1 {
		t.Fatalf("replay stored %d payments, want 1", got)
	}

	badMethod := server.postJSON(t, http.MethodPost, path, `{"amount":"1000000","method":"barter"}`, server.token)
	if badMethod.StatusCode != fiber.StatusBadRequest {
		body, _ := io.ReadAll(badMethod.Body)
		_ = badMethod.Body.Close()
		t.Fatalf("invalid method status = %d, want 400, body = %s", badMethod.StatusCode, body)
	}
	_ = badMethod.Body.Close()

	overpay := server.postJSON(t, http.MethodPost, path, `{"amount":"9000000","method":"cash"}`, server.token)
	if overpay.StatusCode != fiber.StatusConflict {
		body, _ := io.ReadAll(overpay.Body)
		_ = overpay.Body.Close()
		t.Fatalf("overpayment status = %d, want 409, body = %s", overpay.StatusCode, body)
	}
	overpayBody, err := io.ReadAll(overpay.Body)
	_ = overpay.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(overpayBody), "remaining 8000000") {
		t.Fatalf("overpayment body = %s, want the remaining Toman amount", overpayBody)
	}
	detail = getExpense(t, server.expenseTestServer, expense.ID)
	if detail.PaidMinorUnits != "20000000" || detail.Status != "partial" {
		t.Fatalf("overpayment changed paid to %q / %q", detail.PaidMinorUnits, detail.Status)
	}

	settle := server.postJSON(t, http.MethodPost, path, `{"amount":"8000000","method":"cash"}`, server.token)
	if settle.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(settle.Body)
		_ = settle.Body.Close()
		t.Fatalf("settling payment status = %d, want 201, body = %s", settle.StatusCode, body)
	}
	_ = decodePayment(t, settle)
	detail = getExpense(t, server.expenseTestServer, expense.ID)
	if detail.Status != "paid" || detail.RemainingEnteredAmount != "0" {
		t.Fatalf("expense after settling = %q / %q", detail.Status, detail.RemainingEnteredAmount)
	}

	// A retry of the first key beats the overpay check: the expense is full now.
	lastReplay := server.postJSON(t, http.MethodPost, path, `{"amount":"2000000","method":"cash","idempotency_key":"k1"}`, server.token)
	if lastReplay.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(lastReplay.Body)
		_ = lastReplay.Body.Close()
		t.Fatalf("replay after settle status = %d, want 201, body = %s", lastReplay.StatusCode, body)
	}
	lastReplayed := decodePayment(t, lastReplay)
	if lastReplayed.ID != payment.ID {
		t.Fatalf("replay after settle returned %q, want %q", lastReplayed.ID, payment.ID)
	}
	if got := paymentCount(t, server.expenseTestServer, expense.ID); got != 2 {
		t.Fatalf("replay after settle stored %d payments, want 2", got)
	}

	voidPath := path + "/" + payment.ID + "/void"
	tooShort := server.postJSON(t, http.MethodPost, voidPath, `{"reason":"no"}`, server.token)
	if tooShort.StatusCode != fiber.StatusBadRequest {
		body, _ := io.ReadAll(tooShort.Body)
		_ = tooShort.Body.Close()
		t.Fatalf("short void reason status = %d, want 400, body = %s", tooShort.StatusCode, body)
	}
	_ = tooShort.Body.Close()
	detail = getExpense(t, server.expenseTestServer, expense.ID)
	if len(detail.Payments) != 2 || detail.Payments[0].VoidedAt != nil {
		t.Fatalf("rejected void changed the ledger: %+v", detail.Payments)
	}

	voided := server.postJSON(t, http.MethodPost, voidPath, `{"reason":"wrong entry"}`, server.token)
	if voided.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(voided.Body)
		_ = voided.Body.Close()
		t.Fatalf("void status = %d, want 200, body = %s", voided.StatusCode, body)
	}
	voidPayment := decodePayment(t, voided)
	if voidPayment.ID != payment.ID || voidPayment.VoidedAt == nil || voidPayment.VoidReason == nil || *voidPayment.VoidReason != "wrong entry" {
		t.Fatalf("voided payment = %+v", voidPayment)
	}
	if voidPayment.VoidedBySubject == nil || *voidPayment.VoidedBySubject != "expense-manager" {
		t.Fatalf("voided payment actor = %v", voidPayment.VoidedBySubject)
	}
	if !voidPayment.PaidAt.Equal(firstPaidAt) || !voidPayment.RecordedAt.Equal(firstRecordedAt) {
		t.Fatalf("void changed recorded times: paid_at %v vs %v, recorded_at %v vs %v", voidPayment.PaidAt, firstPaidAt, voidPayment.RecordedAt, firstRecordedAt)
	}

	detail = getExpense(t, server.expenseTestServer, expense.ID)
	if detail.Status != "partial" || detail.PaidEnteredAmount != "8000000" || len(detail.Payments) != 2 {
		t.Fatalf("expense after void = %q / %q with %d payments", detail.Status, detail.PaidEnteredAmount, len(detail.Payments))
	}
	active := 0
	for _, item := range detail.Payments {
		if item.VoidedAt == nil {
			active++
		}
	}
	if active != 1 {
		t.Fatalf("expense after void has %d active payments, want 1", active)
	}

	again := server.postJSON(t, http.MethodPost, voidPath, `{"reason":"second attempt"}`, server.token)
	if again.StatusCode != fiber.StatusConflict {
		body, _ := io.ReadAll(again.Body)
		_ = again.Body.Close()
		t.Fatalf("second void status = %d, want 409, body = %s", again.StatusCode, body)
	}
	_ = again.Body.Close()
	if got := paymentCount(t, server.expenseTestServer, expense.ID); got != 2 {
		t.Fatalf("second void stored %d payments, want 2", got)
	}
}

func TestConcurrentPaymentsCannotExceedTotal(t *testing.T) {
	server := newPaymentTestServer(t)
	// The isolated test schema opens one connection; a real race needs two.
	server.db.SetMaxOpenConns(4)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	path := "/api/v1/expenses/" + expense.ID + "/payments"

	type result struct {
		status int
		body   string
		err    error
	}
	results := make(chan result, 2)
	var wait sync.WaitGroup
	for _, key := range []string{"race-a", "race-b"} {
		wait.Add(1)
		go func(key string) {
			defer wait.Done()
			response, err := postJSON(server.expenseTestServer, http.MethodPost, path, `{"amount":"6000000","method":"cash","idempotency_key":"`+key+`"}`, server.token)
			if err != nil {
				results <- result{err: err}
				return
			}
			body, readErr := io.ReadAll(response.Body)
			_ = response.Body.Close()
			results <- result{status: response.StatusCode, body: string(body), err: readErr}
		}(key)
	}
	wait.Wait()
	close(results)

	created, rejected := 0, 0
	for item := range results {
		if item.err != nil {
			t.Fatal(item.err)
		}
		switch item.status {
		case fiber.StatusCreated:
			created++
		case fiber.StatusConflict:
			rejected++
		default:
			t.Fatalf("concurrent payment status = %d, body = %s", item.status, item.body)
		}
	}
	if created != 1 || rejected != 1 {
		t.Fatalf("concurrent payments: %d created, %d rejected, want one each", created, rejected)
	}
	var paid string
	if err := server.db.QueryRow(`SELECT COALESCE(SUM(pa.amount_minor_units),0)::text FROM payment_allocations pa JOIN payments p ON p.id=pa.payment_id WHERE pa.entry_id=$1 AND p.voided_at IS NULL`, expense.ID).Scan(&paid); err != nil {
		t.Fatal(err)
	}
	if paid != "60000000" {
		t.Fatalf("concurrent payments stored %q minor units, want 60000000", paid)
	}
	if got := paymentCount(t, server.expenseTestServer, expense.ID); got != 1 {
		t.Fatalf("concurrent payments stored %d rows, want 1", got)
	}
}

func TestUpdateBelowPaidIsRejected(t *testing.T) {
	server := newPaymentTestServer(t)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	path := "/api/v1/expenses/" + expense.ID + "/payments"
	recorded := server.postJSON(t, http.MethodPost, path, `{"amount":"8000000","method":"cash"}`, server.token)
	if recorded.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(recorded.Body)
		_ = recorded.Body.Close()
		t.Fatalf("record payment status = %d, body = %s", recorded.StatusCode, body)
	}
	_ = decodePayment(t, recorded)

	belowPaid := server.postJSON(t, http.MethodPut, "/api/v1/expenses/"+expense.ID, `{"amount":"5000000"}`, server.token)
	if belowPaid.StatusCode != fiber.StatusConflict {
		body, _ := io.ReadAll(belowPaid.Body)
		_ = belowPaid.Body.Close()
		t.Fatalf("update below paid status = %d, want 409, body = %s", belowPaid.StatusCode, body)
	}
	_ = belowPaid.Body.Close()

	detail := getExpense(t, server.expenseTestServer, expense.ID)
	if detail.AmountMinorUnits != "100000000" || detail.EnteredAmount != "10000000.00000000" {
		t.Fatalf("rejected update changed the total to %q / %q", detail.EnteredAmount, detail.AmountMinorUnits)
	}
	if detail.PaidEnteredAmount != "8000000" || detail.Status != "partial" {
		t.Fatalf("rejected update changed the paid state to %q / %q", detail.PaidEnteredAmount, detail.Status)
	}

	// Raising the total above paid still works and clears the due date.
	raised := server.postJSON(t, http.MethodPut, "/api/v1/expenses/"+expense.ID, `{"amount":"12000000","due_on":""}`, server.token)
	if raised.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(raised.Body)
		_ = raised.Body.Close()
		t.Fatalf("raise total status = %d, body = %s", raised.StatusCode, body)
	}
	raisedExpense := decodeExpense(t, raised)
	if raisedExpense.AmountMinorUnits != "120000000" || raisedExpense.RemainingEnteredAmount != "4000000" {
		t.Fatalf("raised expense = %q / %q, want 120000000 / 4000000", raisedExpense.AmountMinorUnits, raisedExpense.RemainingEnteredAmount)
	}
	if raisedExpense.DueOn != nil {
		t.Fatalf("empty due_on did not clear the date: %v", raisedExpense.DueOn)
	}
	setDue := server.postJSON(t, http.MethodPut, "/api/v1/expenses/"+expense.ID, `{"due_on":"2026-12-01"}`, server.token)
	if setDue.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(setDue.Body)
		_ = setDue.Body.Close()
		t.Fatalf("set due_on status = %d, body = %s", setDue.StatusCode, body)
	}
	if due := decodeExpense(t, setDue); due.DueOn == nil || *due.DueOn != "2026-12-01" {
		t.Fatalf("set due_on = %v, want 2026-12-01", due.DueOn)
	}
}

func TestPaymentRoutesRequireRecordPermission(t *testing.T) {
	server := newPaymentTestServer(t)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	supervisor := server.tokenFor(t, "expense-supervisor")
	path := "/api/v1/expenses/" + expense.ID + "/payments"

	record := server.postJSON(t, http.MethodPost, path, `{"amount":"1000000","method":"cash"}`, supervisor)
	if record.StatusCode != fiber.StatusForbidden {
		body, _ := io.ReadAll(record.Body)
		_ = record.Body.Close()
		t.Fatalf("supervisor record payment status = %d, want 403, body = %s", record.StatusCode, body)
	}
	_ = record.Body.Close()
	void := server.postJSON(t, http.MethodPost, path+"/"+uuid.NewString()+"/void", `{"reason":"wrong entry"}`, supervisor)
	if void.StatusCode != fiber.StatusForbidden {
		body, _ := io.ReadAll(void.Body)
		_ = void.Body.Close()
		t.Fatalf("supervisor void status = %d, want 403, body = %s", void.StatusCode, body)
	}
	_ = void.Body.Close()
	if got := paymentCount(t, server.expenseTestServer, expense.ID); got != 0 {
		t.Fatalf("forbidden requests stored %d payments, want zero", got)
	}

	// The admin token still passes the same middleware.
	allowed := server.postJSON(t, http.MethodPost, path, `{"amount":"1000000","method":"cash"}`, server.token)
	if allowed.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(allowed.Body)
		_ = allowed.Body.Close()
		t.Fatalf("admin record payment status = %d, body = %s", allowed.StatusCode, body)
	}
	_ = decodePayment(t, allowed)
}

func TestConcurrentSameKeyPaymentsAreIdempotent(t *testing.T) {
	server := newPaymentTestServer(t)
	server.db.SetMaxOpenConns(4)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	path := "/api/v1/expenses/" + expense.ID + "/payments"
	body := `{"amount":"6000000","method":"cash","idempotency_key":"same-key"}`

	type result struct {
		status  int
		body    string
		payment Payment
		err     error
	}
	results := make(chan result, 2)
	var wait sync.WaitGroup
	for range []int{0, 1} {
		wait.Add(1)
		go func() {
			defer wait.Done()
			response, err := postJSON(server.expenseTestServer, http.MethodPost, path, body, server.token)
			if err != nil {
				results <- result{err: err}
				return
			}
			defer func() { _ = response.Body.Close() }()
			contents, readErr := io.ReadAll(response.Body)
			if readErr != nil {
				results <- result{err: readErr}
				return
			}
			var payment Payment
			if response.StatusCode == fiber.StatusCreated {
				_ = json.Unmarshal(contents, &payment)
			}
			results <- result{status: response.StatusCode, body: string(contents), payment: payment}
		}()
	}
	wait.Wait()
	close(results)

	ids := make([]string, 0, 2)
	for item := range results {
		if item.err != nil {
			t.Fatal(item.err)
		}
		if item.status != fiber.StatusCreated {
			t.Fatalf("concurrent same-key status = %d, want 201, body = %s", item.status, item.body)
		}
		ids = append(ids, item.payment.ID)
	}
	if len(ids) != 2 || ids[0] != ids[1] {
		t.Fatalf("concurrent same-key returned ids %v, want the same payment twice", ids)
	}
	if got := paymentCount(t, server.expenseTestServer, expense.ID); got != 1 {
		t.Fatalf("concurrent same-key stored %d payments, want 1", got)
	}
	var paid string
	if err := server.db.QueryRow(`SELECT COALESCE(SUM(pa.amount_minor_units),0)::text FROM payment_allocations pa JOIN payments p ON p.id=pa.payment_id WHERE pa.entry_id=$1 AND p.voided_at IS NULL`, expense.ID).Scan(&paid); err != nil {
		t.Fatal(err)
	}
	if paid != "60000000" {
		t.Fatalf("concurrent same-key paid %q minor units, want 60000000", paid)
	}
}

func TestIdempotencyKeyCannotCrossExpenses(t *testing.T) {
	server := newPaymentTestServer(t)
	first := createTenMillionExpense(t, server.expenseTestServer)
	second := createTenMillionExpense(t, server.expenseTestServer)
	firstPath := "/api/v1/expenses/" + first.ID + "/payments"
	secondPath := "/api/v1/expenses/" + second.ID + "/payments"
	body := `{"amount":"2000000","method":"cash","idempotency_key":"shared-key"}`

	created := server.postJSON(t, http.MethodPost, firstPath, body, server.token)
	if created.StatusCode != fiber.StatusCreated {
		contents, _ := io.ReadAll(created.Body)
		_ = created.Body.Close()
		t.Fatalf("first expense payment status = %d, want 201, body = %s", created.StatusCode, contents)
	}
	original := decodePayment(t, created)

	cross := server.postJSON(t, http.MethodPost, secondPath, body, server.token)
	if cross.StatusCode != fiber.StatusConflict {
		contents, _ := io.ReadAll(cross.Body)
		_ = cross.Body.Close()
		t.Fatalf("cross-expense key status = %d, want 409, body = %s", cross.StatusCode, contents)
	}
	crossBody, err := io.ReadAll(cross.Body)
	_ = cross.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(crossBody), "idempotency_key") {
		t.Fatalf("cross-expense key body = %s, want an idempotency conflict message", crossBody)
	}

	untouched := getExpense(t, server.expenseTestServer, second.ID)
	if untouched.Status != "unpaid" || untouched.PaidMinorUnits != "0" || len(untouched.Payments) != 0 {
		t.Fatalf("cross-expense key changed the second expense: %q / %q / %d payments", untouched.Status, untouched.PaidMinorUnits, len(untouched.Payments))
	}
	if got := paymentCount(t, server.expenseTestServer, second.ID); got != 0 {
		t.Fatalf("cross-expense key stored %d payments on the second expense, want 0", got)
	}

	replay := server.postJSON(t, http.MethodPost, firstPath, body, server.token)
	if replay.StatusCode != fiber.StatusCreated {
		contents, _ := io.ReadAll(replay.Body)
		_ = replay.Body.Close()
		t.Fatalf("original replay status = %d, want 201, body = %s", replay.StatusCode, contents)
	}
	if replayed := decodePayment(t, replay); replayed.ID != original.ID {
		t.Fatalf("original replay returned %q, want %q", replayed.ID, original.ID)
	}
}

func TestDuplicateKeyWinsOverOverpayAfterLockWait(t *testing.T) {
	server := newPaymentTestServer(t)
	server.db.SetMaxOpenConns(4)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	path := "/api/v1/expenses/" + expense.ID + "/payments"
	body := `{"amount":"6000000","method":"cash","idempotency_key":"held-key"}`

	tx, err := server.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	var locked string
	if err := tx.QueryRow(`SELECT amount_minor_units::text FROM expenses WHERE id=$1 FOR UPDATE`, expense.ID).Scan(&locked); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	type outcome struct {
		response *http.Response
		err      error
	}
	done := make(chan outcome, 1)
	go func() {
		response, err := postJSON(server.expenseTestServer, http.MethodPost, path, body, server.token)
		done <- outcome{response: response, err: err}
	}()
	// Let the request pass the unlocked key lookup and block on the expense lock.
	// If it is slower than this, it simply finds the key after the commit and the
	// assertions below still hold.
	time.Sleep(150 * time.Millisecond)
	winnerID := uuid.NewString()
	if _, err := tx.Exec(`INSERT INTO payments(id,org_id,direction,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key) VALUES($1,$2,'out','6000000','60000000',now(),'cash','expense-manager','held-key')`, winnerID, testutil.OrgID); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if _, err := tx.Exec(`INSERT INTO payment_allocations(id,org_id,payment_id,entry_id,amount_minor_units,recorded_by_subject) VALUES($1,$2,$3,$4,'60000000','expense-manager')`, uuid.NewString(), testutil.OrgID, winnerID, expense.ID); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	var got outcome
	select {
	case got = <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("payment request did not finish after the expense lock was released")
	}
	if got.err != nil {
		t.Fatal(got.err)
	}
	if got.response.StatusCode != fiber.StatusCreated {
		contents, _ := io.ReadAll(got.response.Body)
		_ = got.response.Body.Close()
		t.Fatalf("blocked duplicate status = %d, want 201, body = %s", got.response.StatusCode, contents)
	}
	if payment := decodePayment(t, got.response); payment.ID != winnerID {
		t.Fatalf("blocked duplicate returned %q, want the committed payment %q", payment.ID, winnerID)
	}
	if count := paymentCount(t, server.expenseTestServer, expense.ID); count != 1 {
		t.Fatalf("blocked duplicate stored %d payments, want 1", count)
	}
}

func TestUpdateDueOnStates(t *testing.T) {
	server := newPaymentTestServer(t)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	path := "/api/v1/expenses/" + expense.ID
	storedDueOn := func(t *testing.T) string {
		t.Helper()
		var value sql.NullString
		if err := server.db.QueryRow(`SELECT due_on::text FROM expenses WHERE id=$1`, expense.ID).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value.String
	}
	put := func(t *testing.T, body string) Expense {
		t.Helper()
		response := server.postJSON(t, http.MethodPut, path, body, server.token)
		if response.StatusCode != fiber.StatusOK {
			contents, _ := io.ReadAll(response.Body)
			_ = response.Body.Close()
			t.Fatalf("PUT %s status = %d, want 200, body = %s", body, response.StatusCode, contents)
		}
		return decodeExpense(t, response)
	}
	putBad := func(t *testing.T, body string) {
		t.Helper()
		response := server.postJSON(t, http.MethodPut, path, body, server.token)
		if response.StatusCode != fiber.StatusBadRequest {
			contents, _ := io.ReadAll(response.Body)
			_ = response.Body.Close()
			t.Fatalf("PUT %s status = %d, want 400, body = %s", body, response.StatusCode, contents)
		}
		_ = response.Body.Close()
	}

	got := put(t, `{"due_on":"2026-11-10"}`)
	if got.DueOn == nil || *got.DueOn != "2026-11-10" || storedDueOn(t) != "2026-11-10" {
		t.Fatalf("set due_on returned %v, stored %q", got.DueOn, storedDueOn(t))
	}
	// Absent keeps the stored date.
	got = put(t, `{"title":"kept"}`)
	if got.DueOn == nil || *got.DueOn != "2026-11-10" || storedDueOn(t) != "2026-11-10" {
		t.Fatalf("absent due_on returned %v, stored %q, want 2026-11-10", got.DueOn, storedDueOn(t))
	}
	// JSON null clears it.
	got = put(t, `{"due_on":null}`)
	if got.DueOn != nil || storedDueOn(t) != "" {
		t.Fatalf("null due_on returned %v, stored %q, want cleared", got.DueOn, storedDueOn(t))
	}
	// An empty string clears it too.
	got = put(t, `{"due_on":"2026-12-01"}`)
	if got.DueOn == nil || *got.DueOn != "2026-12-01" {
		t.Fatalf("second set due_on returned %v, want 2026-12-01", got.DueOn)
	}
	got = put(t, `{"due_on":""}`)
	if got.DueOn != nil || storedDueOn(t) != "" {
		t.Fatalf("empty due_on returned %v, stored %q, want cleared", got.DueOn, storedDueOn(t))
	}
	// Anything else is a caller error and leaves the stored value alone.
	for _, body := range []string{`{"due_on":"2026-02-30"}`, `{"due_on":"2026-12-01T00:00:00Z"}`, `{"due_on":20261201}`, `{"due_on":true}`} {
		putBad(t, body)
		if due := storedDueOn(t); due != "" {
			t.Fatalf("rejected %s stored due_on %q, want unchanged", body, due)
		}
	}
}

func TestIdempotencyKeyReplayWithMixedCaseExpenseID(t *testing.T) {
	server := newPaymentTestServer(t)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	upper := strings.ToUpper(expense.ID)
	if upper == expense.ID {
		t.Fatal("expense id has no letters to uppercase")
	}
	path := "/api/v1/expenses/" + upper + "/payments"
	body := `{"amount":"2000000","method":"cash","idempotency_key":"case-key"}`

	first := server.postJSON(t, http.MethodPost, path, body, server.token)
	if first.StatusCode != fiber.StatusCreated {
		contents, _ := io.ReadAll(first.Body)
		_ = first.Body.Close()
		t.Fatalf("mixed-case record status = %d, want 201, body = %s", first.StatusCode, contents)
	}
	payment := decodePayment(t, first)

	replay := server.postJSON(t, http.MethodPost, path, body, server.token)
	if replay.StatusCode != fiber.StatusCreated {
		contents, _ := io.ReadAll(replay.Body)
		_ = replay.Body.Close()
		t.Fatalf("mixed-case replay status = %d, want 201, body = %s", replay.StatusCode, contents)
	}
	if replayed := decodePayment(t, replay); replayed.ID != payment.ID || replayed.ExpenseID != payment.ExpenseID {
		t.Fatalf("mixed-case replay returned %q / %q, want %q / %q", replayed.ID, replayed.ExpenseID, payment.ID, payment.ExpenseID)
	}
	if got := paymentCount(t, server.expenseTestServer, expense.ID); got != 1 {
		t.Fatalf("mixed-case replay stored %d payments, want 1", got)
	}
}

func TestPaymentNotFoundPaths(t *testing.T) {
	server := newPaymentTestServer(t)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	other := createTenMillionExpense(t, server.expenseTestServer)

	unknownExpense := server.postJSON(t, http.MethodPost, "/api/v1/expenses/"+uuid.NewString()+"/payments", `{"amount":"1000000","method":"cash"}`, server.token)
	if unknownExpense.StatusCode != fiber.StatusNotFound {
		contents, _ := io.ReadAll(unknownExpense.Body)
		_ = unknownExpense.Body.Close()
		t.Fatalf("unknown expense record status = %d, want 404, body = %s", unknownExpense.StatusCode, contents)
	}
	_ = unknownExpense.Body.Close()

	unknownPayment := server.postJSON(t, http.MethodPost, "/api/v1/expenses/"+expense.ID+"/payments/"+uuid.NewString()+"/void", `{"reason":"no such payment"}`, server.token)
	if unknownPayment.StatusCode != fiber.StatusNotFound {
		contents, _ := io.ReadAll(unknownPayment.Body)
		_ = unknownPayment.Body.Close()
		t.Fatalf("unknown payment void status = %d, want 404, body = %s", unknownPayment.StatusCode, contents)
	}
	_ = unknownPayment.Body.Close()

	created := server.postJSON(t, http.MethodPost, "/api/v1/expenses/"+other.ID+"/payments", `{"amount":"1000000","method":"cash"}`, server.token)
	if created.StatusCode != fiber.StatusCreated {
		contents, _ := io.ReadAll(created.Body)
		_ = created.Body.Close()
		t.Fatalf("payment on second expense status = %d, want 201, body = %s", created.StatusCode, contents)
	}
	payment := decodePayment(t, created)

	// The payment exists but belongs to another expense: 404, not a void.
	crossExpense := server.postJSON(t, http.MethodPost, "/api/v1/expenses/"+expense.ID+"/payments/"+payment.ID+"/void", `{"reason":"wrong expense"}`, server.token)
	if crossExpense.StatusCode != fiber.StatusNotFound {
		contents, _ := io.ReadAll(crossExpense.Body)
		_ = crossExpense.Body.Close()
		t.Fatalf("cross-expense void status = %d, want 404, body = %s", crossExpense.StatusCode, contents)
	}
	_ = crossExpense.Body.Close()

	var voidedAt sql.NullTime
	if err := server.db.QueryRow(`SELECT voided_at FROM payments WHERE id=$1`, payment.ID).Scan(&voidedAt); err != nil {
		t.Fatal(err)
	}
	if voidedAt.Valid {
		t.Fatalf("cross-expense void set voided_at to %v", voidedAt.Time)
	}
	detail := getExpense(t, server.expenseTestServer, other.ID)
	if detail.Status != "partial" || detail.PaidEnteredAmount != "1000000" || len(detail.Payments) != 1 || detail.Payments[0].VoidedAt != nil {
		t.Fatalf("cross-expense void changed the owning ledger: %q / %q with %+v", detail.Status, detail.PaidEnteredAmount, detail.Payments)
	}
}

func TestUpdateFailureUsesTheExpenseMessage(t *testing.T) {
	server := newPaymentTestServer(t)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	if _, err := server.db.Exec(`CREATE FUNCTION reject_expense_update() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected update failure'; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`CREATE TRIGGER reject_expense_update BEFORE UPDATE ON expenses FOR EACH ROW EXECUTE FUNCTION reject_expense_update()`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = server.db.Exec(`DROP TRIGGER IF EXISTS reject_expense_update ON expenses`)
		_, _ = server.db.Exec(`DROP FUNCTION IF EXISTS reject_expense_update()`)
	})

	response := server.postJSON(t, http.MethodPut, "/api/v1/expenses/"+expense.ID, `{"title":"blocked"}`, server.token)
	if response.StatusCode != fiber.StatusInternalServerError {
		contents, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		t.Fatalf("failing update status = %d, want 500, body = %s", response.StatusCode, contents)
	}
	contents, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(contents), "unable to update expense") {
		t.Fatalf("failing update body = %s, want the expense update message", contents)
	}
	if strings.Contains(string(contents), "payment") {
		t.Fatalf("failing update body = %s, must not mention payments", contents)
	}
}
