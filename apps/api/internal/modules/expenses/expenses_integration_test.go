package expenses

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type memoryObjectStore struct {
	objects map[string][]byte
	failPut bool
}

var _ storage.ObjectStore = (*memoryObjectStore)(nil)

func (s *memoryObjectStore) Put(_ context.Context, key string, body io.Reader, _ int64, _ string) error {
	if s.failPut {
		return errors.New("injected object write failure")
	}
	contents, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	s.objects[key] = contents
	return nil
}

func (s *memoryObjectStore) Get(_ context.Context, key string) (io.ReadCloser, error) {
	contents, ok := s.objects[key]
	if !ok {
		return nil, errors.New("object not found")
	}
	return io.NopCloser(bytes.NewReader(contents)), nil
}

func (s *memoryObjectStore) Delete(_ context.Context, key string) error {
	delete(s.objects, key)
	return nil
}

func (s *memoryObjectStore) Ping(context.Context) error { return nil }

type expenseTestServer struct {
	app     *fiber.App
	db      *sql.DB
	objects *memoryObjectStore
	token   string
	auth    identity.Authenticator
}

func newExpenseTestServer(t *testing.T) expenseTestServer {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,'expense-manager','admin') ON CONFLICT DO NOTHING`, testutil.OrgID); err != nil {
		t.Fatal(err)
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
	authenticator := identity.Authenticator{FallbackOrg: testutil.OrgID, Verifier: verifier, Repository: identity.Repository{Store: identity.NewPostgresAccessStore(db)}, Authorizer: authorizer}
	objects := &memoryObjectStore{objects: make(map[string][]byte)}
	app := newTestApp()
	api := app.Group("/api/v1")
	Handler{Store: newTestExpenseStore(db), Storage: objects, MaxUpload: 32, Auth: authenticator}.RegisterRoutes(api)
	rawToken, err := orbittoken.SignAccessToken(key, "test-key", "expense-manager", time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return expenseTestServer{app: app, db: db, objects: objects, token: rawToken, auth: authenticator}
}

func (s expenseTestServer) request(t *testing.T, method, path, body, contentType string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	request.Header.Set("Authorization", "Bearer "+s.token)
	response, err := s.app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func (s expenseTestServer) upload(t *testing.T, fields map[string]string, filename string, contents []byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	file, err := form.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(contents); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	return s.request(t, http.MethodPost, "/api/v1/expenses", body.String(), form.FormDataContentType())
}

func decodeExpense(t *testing.T, response *http.Response) Expense {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var expense Expense
	if err := json.NewDecoder(response.Body).Decode(&expense); err != nil {
		t.Fatal(err)
	}
	return expense
}

// decodeExpenseRaw also returns the response bytes. Decoding into Expense cannot
// tell an omitted key from an explicit null, so presence assertions read the JSON.
func decodeExpenseRaw(t *testing.T, response *http.Response) (Expense, []byte) {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var expense Expense
	if err := json.Unmarshal(raw, &expense); err != nil {
		t.Fatal(err)
	}
	return expense, raw
}

func expenseFields(title, purchaseAt, notes string) map[string]string {
	return map[string]string{
		"title": title, "category_id": "c1111111-1111-1111-1111-111111111111",
		"amount": "125.5", "quantity": "2.25", "quantity_unit": "kg",
		"notes": notes, "purchase_at": purchaseAt,
	}
}

func TestExpenseUploadUpdateDownloadPaginationAndCSVExport(t *testing.T) {
	server := newExpenseTestServer(t)
	contents := []byte("%PDF-1.7\nexpense-content")
	firstResponse := server.upload(t, expenseFields("paper towels", "2026-10-10T06:00:00+03:30", "=IMPORTDATA(\"https://example.invalid\")"), `../../expenses/first.pdf`, contents)
	if firstResponse.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(firstResponse.Body)
		t.Fatalf("first upload status = %d, body = %s", firstResponse.StatusCode, body)
	}
	first := decodeExpense(t, firstResponse)
	if first.EnteredAmount != "125.50000000" || first.AmountMinorUnits != "1255" || first.Quantity == nil || *first.Quantity != "2.250000" {
		t.Fatalf("unexpected persisted expense values: %+v", first)
	}
	if first.OriginalFilename == nil || *first.OriginalFilename != "first.pdf" || first.CurrencyLabel != "Rial" || first.Denomination != "toman" {
		t.Fatalf("unexpected expense metadata: %+v", first)
	}

	secondResponse := server.upload(t, expenseFields("paper flour", "2026-10-10T08:00:00+03:30", "ordinary note"), "second.pdf", contents)
	if secondResponse.StatusCode != fiber.StatusCreated {
		t.Fatalf("second upload status = %d", secondResponse.StatusCode)
	}
	second := decodeExpense(t, secondResponse)
	// Force all sort keys except ID to tie so page ordering proves the final
	// deterministic tie-breaker instead of relying on insertion timing.
	if _, err := server.db.Exec(`UPDATE expenses SET purchase_at=$1,created_at=$2 WHERE id IN ($3,$4)`,
		time.Date(2026, 10, 10, 6, 0, 0, 0, time.UTC),
		time.Date(2026, 10, 10, 7, 0, 0, 0, time.UTC), first.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	thirdResponse := server.upload(t, map[string]string{
		"title": "oil", "category_id": "c2222222-2222-2222-2222-222222222222", "amount": "9",
	}, "third.pdf", contents)
	if thirdResponse.StatusCode != fiber.StatusCreated {
		t.Fatalf("third upload status = %d", thirdResponse.StatusCode)
	}
	_ = decodeExpense(t, thirdResponse)

	filter := url.Values{
		"category_id": {"c1111111-1111-1111-1111-111111111111"},
		"q":           {"paper"},
		"from":        {"2026-10-10"},
		"to":          {"2026-10-11"},
		"page":        {"1"},
		"page_size":   {"1"},
	}
	listResponse := server.request(t, http.MethodGet, "/api/v1/expenses?"+filter.Encode(), "", "")
	if listResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("filtered list status = %d", listResponse.StatusCode)
	}
	var page struct {
		Items    []Expense `json:"items"`
		Page     int       `json:"page"`
		PageSize int       `json:"page_size"`
		Total    int       `json:"total"`
	}
	if err := json.NewDecoder(listResponse.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	_ = listResponse.Body.Close()
	wantFirstPageID := first.ID
	if second.ID > wantFirstPageID {
		wantFirstPageID = second.ID
	}
	if page.Total != 2 || len(page.Items) != 1 || page.Page != 1 || page.PageSize != 1 || page.Items[0].ID != wantFirstPageID {
		t.Fatalf("unexpected filtered page: %+v", page)
	}

	filter.Del("page")
	filter.Del("page_size")
	csvResponse := server.request(t, http.MethodGet, "/api/v1/expenses/export.csv?"+filter.Encode(), "", "")
	if csvResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("filtered CSV status = %d", csvResponse.StatusCode)
	}
	rows, err := csv.NewReader(csvResponse.Body).ReadAll()
	_ = csvResponse.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("CSV has %d rows, want header plus both filtered expenses", len(rows))
	}
	formulaSafeValue := `'=IMPORTDATA("https://example.invalid")`
	formulaWasNeutralized := false
	for _, row := range rows[1:] {
		if row[9] == formulaSafeValue {
			formulaWasNeutralized = true
			break
		}
	}
	if !formulaWasNeutralized {
		t.Fatalf("CSV rows do not contain spreadsheet-safe formula value %q", formulaSafeValue)
	}

	update := `{"title":"edited paper","amount":"200","purchase_at":"2026-10-10T10:00:00+03:30"}`
	updateResponse := server.request(t, http.MethodPut, "/api/v1/expenses/"+first.ID, update, "application/json")
	if updateResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("metadata update status = %d", updateResponse.StatusCode)
	}
	updated := decodeExpense(t, updateResponse)
	if updated.Title == nil || *updated.Title != "edited paper" || updated.AmountMinorUnits != "2000" || updated.EnteredAmount != "200.00000000" {
		t.Fatalf("metadata update returned unexpected values: %+v", updated)
	}

	download := server.request(t, http.MethodGet, "/api/v1/expenses/"+first.ID+"/file", "", "")
	if download.StatusCode != fiber.StatusOK {
		t.Fatalf("authenticated download status = %d", download.StatusCode)
	}
	gotContents, err := io.ReadAll(download.Body)
	_ = download.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotContents, contents) {
		t.Fatalf("downloaded content = %q, want original PDF bytes", gotContents)
	}
}

func TestExpenseDerivedAmountsAndCSV(t *testing.T) {
	server := newExpenseTestServer(t)
	contents := []byte("%PDF-1.7\nexpense")
	fields := func(title, amount string) map[string]string {
		return map[string]string{
			"title": title, "category_id": "c1111111-1111-1111-1111-111111111111",
			"amount": amount, "purchase_at": "2026-10-10T06:00:00+03:30",
		}
	}
	first, firstRaw := decodeExpenseRaw(t, server.upload(t, fields("ten million", "10000000"), "first.pdf", contents))
	second := decodeExpense(t, server.upload(t, fields("five hundred", "500"), "second.pdf", contents))
	// An expense created without a due date must still carry the key, as null.
	if !bytes.Contains(firstRaw, []byte(`"due_on":null`)) {
		t.Fatalf("expense without a due date must serialize due_on as null: %s", firstRaw)
	}
	if first.AmountMinorUnits != "100000000" {
		t.Fatalf("first expense minor units = %q, want 100000000", first.AmountMinorUnits)
	}
	if _, err := server.db.Exec(`UPDATE expenses SET due_on='2020-01-01' WHERE id=$1`, first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`INSERT INTO access_subjects(subject_id,org_id,display_name) VALUES('account',$1,'Pardis Account')`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	const insertPayment = `INSERT INTO payments(id,org_id,direction,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key,voided_at,voided_by_subject,void_reason) VALUES($1,$2,'out',$3,$4,$5,'cash','account',$6,$7,$8,$9)`
	const insertAlloc = `INSERT INTO payment_allocations(id,org_id,payment_id,entry_id,amount_minor_units,recorded_by_subject) VALUES($1,$2,$3,$4,$5,'account')`
	paidAt := time.Date(2026, 10, 12, 8, 0, 0, 0, time.UTC)
	p1 := uuid.New()
	if _, err := server.db.Exec(insertPayment, p1, testutil.OrgID, "2000000", "20000000", paidAt, uuid.NewString(), nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(insertAlloc, uuid.New(), testutil.OrgID, p1, first.ID, "20000000"); err != nil {
		t.Fatal(err)
	}
	// A voided payment must never count towards the paid aggregate.
	voidedAt := time.Date(2026, 10, 13, 8, 0, 0, 0, time.UTC)
	p2 := uuid.New()
	if _, err := server.db.Exec(insertPayment, p2, testutil.OrgID, "1000000", "10000000", voidedAt, uuid.NewString(), voidedAt, "account", "duplicate entry"); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(insertAlloc, uuid.New(), testutil.OrgID, p2, first.ID, "10000000"); err != nil {
		t.Fatal(err)
	}

	listResponse := server.request(t, http.MethodGet, "/api/v1/expenses", "", "")
	if listResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("list status = %d", listResponse.StatusCode)
	}
	var page struct {
		Items []Expense `json:"items"`
	}
	if err := json.NewDecoder(listResponse.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	_ = listResponse.Body.Close()
	listed := make(map[string]Expense, len(page.Items))
	for _, item := range page.Items {
		listed[item.ID] = item
	}
	partial := listed[first.ID]
	if partial.Status != "partial" || partial.PaidEnteredAmount != "2000000" || partial.PaidMinorUnits != "20000000" {
		t.Fatalf("list paid values = %q / %q / %q, want partial / 2000000 / 20000000", partial.Status, partial.PaidEnteredAmount, partial.PaidMinorUnits)
	}
	if partial.RemainingEnteredAmount != "8000000" || partial.RemainingMinorUnits != "80000000" {
		t.Fatalf("list remaining = %q / %q, want 8000000 / 80000000", partial.RemainingEnteredAmount, partial.RemainingMinorUnits)
	}
	if partial.DueOn == nil || *partial.DueOn != "2020-01-01" || !partial.IsOverdue {
		t.Fatalf("list due_on/overdue = %v / %v, want 2020-01-01 overdue", partial.DueOn, partial.IsOverdue)
	}
	if len(partial.Payments) != 0 {
		t.Fatalf("list rows carry %d payments, want none", len(partial.Payments))
	}
	unpaid := listed[second.ID]
	if unpaid.Status != "unpaid" || unpaid.PaidEnteredAmount != "0" || unpaid.RemainingEnteredAmount != "500" || unpaid.IsOverdue {
		t.Fatalf("second expense = %+v, want unpaid with 500 remaining and not overdue", unpaid)
	}

	csvResponse := server.request(t, http.MethodGet, "/api/v1/expenses/export.csv", "", "")
	if csvResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("CSV status = %d", csvResponse.StatusCode)
	}
	rows, err := csv.NewReader(csvResponse.Body).ReadAll()
	_ = csvResponse.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("CSV has %d rows, want header plus two expenses", len(rows))
	}
	wantHeader := []string{"due_on", "paid_toman", "remaining_toman", "status"}
	if len(rows[0]) != 13+len(wantHeader) {
		t.Fatalf("CSV header = %v, want 13 original columns plus %v", rows[0], wantHeader)
	}
	for i, column := range wantHeader {
		if rows[0][13+i] != column {
			t.Fatalf("CSV header column %d = %q, want %q", 13+i, rows[0][13+i], column)
		}
	}
	for _, row := range rows[1:] {
		if len(row) != 13+len(wantHeader) {
			t.Fatalf("CSV row %q has %d columns", row[0], len(row))
		}
		switch row[0] {
		case first.ID:
			if row[13] != "2020-01-01" || row[14] != "2000000" || row[15] != "8000000" || row[16] != "partial" {
				t.Fatalf("first CSV row tail = %v, want 2020-01-01 / 2000000 / 8000000 / partial", row[13:])
			}
			if row[6] != "100000000" || row[9] != "" {
				t.Fatalf("first CSV row moved the amount or notes column: %v", row)
			}
		case second.ID:
			if row[13] != "" || row[14] != "0" || row[15] != "500" || row[16] != "unpaid" {
				t.Fatalf("second CSV row tail = %v, want empty due_on / 0 / 500 / unpaid", row[13:])
			}
		default:
			t.Fatalf("unexpected CSV row id %q", row[0])
		}
	}

	// A second, earlier payment proves oldest-first ordering and the recorded-by join.
	p3 := uuid.New()
	if _, err := server.db.Exec(insertPayment, p3, testutil.OrgID, "500000", "5000000", paidAt.Add(-24*time.Hour), uuid.NewString(), nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(insertAlloc, uuid.New(), testutil.OrgID, p3, first.ID, "5000000"); err != nil {
		t.Fatal(err)
	}
	getResponse := server.request(t, http.MethodGet, "/api/v1/expenses/"+first.ID, "", "")
	if getResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("get status = %d", getResponse.StatusCode)
	}
	detail := decodeExpense(t, getResponse)
	if detail.Status != "partial" || detail.PaidEnteredAmount != "2500000" || detail.RemainingEnteredAmount != "7500000" {
		t.Fatalf("detail = %q / %q / %q, want partial / 2500000 / 7500000", detail.Status, detail.PaidEnteredAmount, detail.RemainingEnteredAmount)
	}
	if len(detail.Payments) != 3 {
		t.Fatalf("detail has %d payments, want 3 including the void", len(detail.Payments))
	}
	if detail.Payments[0].PaidAt.After(detail.Payments[1].PaidAt) {
		t.Fatalf("payments are not oldest-first: %v then %v", detail.Payments[0].PaidAt, detail.Payments[1].PaidAt)
	}
	active := detail.Payments[0]
	if active.EnteredAmount != "500000.00000000" || active.RecordedByName != "Pardis Account" || active.Method != "cash" || active.VoidedAt != nil {
		t.Fatalf("oldest payment = %+v", active)
	}
	voided := detail.Payments[2]
	if voided.VoidedAt == nil || voided.VoidReason == nil || *voided.VoidReason != "duplicate entry" || voided.RecordedByName != "Pardis Account" {
		t.Fatalf("voided payment = %+v", voided)
	}
}

func TestExpenseUploadFailurePathsDoNotPersistBrokenMetadata(t *testing.T) {
	server := newExpenseTestServer(t)
	fields := expenseFields("failed expense", "2026-10-10T06:00:00+03:30", "")
	validPDF := []byte("%PDF-1.7\nexpense")

	unsupported := server.upload(t, fields, "expense.txt", []byte("plain text"))
	if unsupported.StatusCode != fiber.StatusUnsupportedMediaType {
		t.Fatalf("unsupported content status = %d, want 415", unsupported.StatusCode)
	}
	_ = unsupported.Body.Close()
	oversized := server.upload(t, fields, "large.pdf", bytes.Repeat([]byte("x"), 33))
	if oversized.StatusCode != fiber.StatusRequestEntityTooLarge {
		t.Fatalf("oversized content status = %d, want 413", oversized.StatusCode)
	}
	_ = oversized.Body.Close()

	server.objects.failPut = true
	storageFailure := server.upload(t, fields, "expense.pdf", validPDF)
	if storageFailure.StatusCode != fiber.StatusServiceUnavailable {
		t.Fatalf("storage failure status = %d, want 503", storageFailure.StatusCode)
	}
	_ = storageFailure.Body.Close()
	server.objects.failPut = false

	if _, err := server.db.Exec(`CREATE FUNCTION reject_expense_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected metadata failure'; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`CREATE TRIGGER reject_expense_insert BEFORE INSERT ON expenses FOR EACH ROW EXECUTE FUNCTION reject_expense_insert()`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = server.db.Exec(`DROP TRIGGER IF EXISTS reject_expense_insert ON expenses`)
		_, _ = server.db.Exec(`DROP FUNCTION IF EXISTS reject_expense_insert()`)
	})
	metadataFailure := server.upload(t, fields, "expense.pdf", validPDF)
	if metadataFailure.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("metadata failure status = %d, want 500", metadataFailure.StatusCode)
	}
	_ = metadataFailure.Body.Close()
	if len(server.objects.objects) != 0 {
		t.Fatalf("failed metadata insert left %d object(s), want cleanup", len(server.objects.objects))
	}
	var count int
	if err := server.db.QueryRow(`SELECT COUNT(*) FROM expenses`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("failed uploads persisted %d expense rows, want zero", count)
	}
}
