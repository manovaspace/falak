package receipts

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

	"github.com/gofiber/fiber/v2"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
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

type receiptTestServer struct {
	app     *fiber.App
	db      *sql.DB
	objects *memoryObjectStore
	token   string
}

func newReceiptTestServer(t *testing.T) receiptTestServer {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO fryto_user_roles(subject_id,role,assigned_by) VALUES('receipt-manager','manager','test')`); err != nil {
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
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	authenticator := identity.Authenticator{Verifier: verifier, Repository: identity.Repository{DB: db}, Evaluator: evaluator}
	objects := &memoryObjectStore{objects: make(map[string][]byte)}
	app := fiber.New()
	api := app.Group("/api/v1")
	Handler{DB: db, Storage: objects, MaxUpload: 32, Auth: authenticator}.RegisterRoutes(api)
	rawToken, err := orbittoken.SignAccessToken(key, "test-key", "receipt-manager", time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return receiptTestServer{app: app, db: db, objects: objects, token: rawToken}
}

func (s receiptTestServer) request(t *testing.T, method, path, body, contentType string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	request.Header.Set("Authorization", "Bearer "+s.token)
	response, err := s.app.Test(request, -1)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func (s receiptTestServer) upload(t *testing.T, fields map[string]string, filename string, contents []byte) *http.Response {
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
	return s.request(t, http.MethodPost, "/api/v1/receipts", body.String(), form.FormDataContentType())
}

func decodeReceipt(t *testing.T, response *http.Response) Receipt {
	t.Helper()
	defer response.Body.Close()
	var receipt Receipt
	if err := json.NewDecoder(response.Body).Decode(&receipt); err != nil {
		t.Fatal(err)
	}
	return receipt
}

func receiptFields(title, purchaseAt, notes string) map[string]string {
	return map[string]string{
		"title": title, "category_id": "c1111111-1111-1111-1111-111111111111",
		"amount": "125.5", "quantity": "2.25", "quantity_unit": "kg",
		"notes": notes, "purchase_at": purchaseAt,
	}
}

func TestReceiptUploadUpdateDownloadPaginationAndCSVExport(t *testing.T) {
	server := newReceiptTestServer(t)
	contents := []byte("%PDF-1.7\nreceipt-content")
	firstResponse := server.upload(t, receiptFields("paper towels", "2026-10-10T06:00:00+03:30", "=IMPORTDATA(\"https://example.invalid\")"), `../../receipts/first.pdf`, contents)
	if firstResponse.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(firstResponse.Body)
		t.Fatalf("first upload status = %d, body = %s", firstResponse.StatusCode, body)
	}
	first := decodeReceipt(t, firstResponse)
	if first.EnteredAmount != "125.50000000" || first.AmountMinorUnits != "1255" || first.Quantity == nil || *first.Quantity != "2.250000" {
		t.Fatalf("unexpected persisted receipt values: %+v", first)
	}
	if first.OriginalFilename == nil || *first.OriginalFilename != "first.pdf" || first.CurrencyLabel != "Rial" || first.Denomination != "toman" {
		t.Fatalf("unexpected receipt metadata: %+v", first)
	}

	secondResponse := server.upload(t, receiptFields("paper flour", "2026-10-10T08:00:00+03:30", "ordinary note"), "second.pdf", contents)
	if secondResponse.StatusCode != fiber.StatusCreated {
		t.Fatalf("second upload status = %d", secondResponse.StatusCode)
	}
	second := decodeReceipt(t, secondResponse)
	// Force all sort keys except ID to tie so page ordering proves the final
	// deterministic tie-breaker instead of relying on insertion timing.
	if _, err := server.db.Exec(`UPDATE receipts SET purchase_at=$1,created_at=$2 WHERE id IN ($3,$4)`,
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
	_ = decodeReceipt(t, thirdResponse)

	filter := url.Values{
		"category_id": {"c1111111-1111-1111-1111-111111111111"},
		"q":           {"paper"},
		"from":        {"2026-10-10"},
		"to":          {"2026-10-11"},
		"page":        {"1"},
		"page_size":   {"1"},
	}
	listResponse := server.request(t, http.MethodGet, "/api/v1/receipts?"+filter.Encode(), "", "")
	if listResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("filtered list status = %d", listResponse.StatusCode)
	}
	var page struct {
		Items    []Receipt `json:"items"`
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
	csvResponse := server.request(t, http.MethodGet, "/api/v1/receipts/export.csv?"+filter.Encode(), "", "")
	if csvResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("filtered CSV status = %d", csvResponse.StatusCode)
	}
	rows, err := csv.NewReader(csvResponse.Body).ReadAll()
	_ = csvResponse.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("CSV has %d rows, want header plus both filtered receipts", len(rows))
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
	updateResponse := server.request(t, http.MethodPut, "/api/v1/receipts/"+first.ID, update, "application/json")
	if updateResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("metadata update status = %d", updateResponse.StatusCode)
	}
	updated := decodeReceipt(t, updateResponse)
	if updated.Title == nil || *updated.Title != "edited paper" || updated.AmountMinorUnits != "2000" || updated.EnteredAmount != "200.00000000" {
		t.Fatalf("metadata update returned unexpected values: %+v", updated)
	}

	download := server.request(t, http.MethodGet, "/api/v1/receipts/"+first.ID+"/file", "", "")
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

func TestReceiptUploadFailurePathsDoNotPersistBrokenMetadata(t *testing.T) {
	server := newReceiptTestServer(t)
	fields := receiptFields("failed receipt", "2026-10-10T06:00:00+03:30", "")
	validPDF := []byte("%PDF-1.7\nreceipt")

	unsupported := server.upload(t, fields, "receipt.txt", []byte("plain text"))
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
	storageFailure := server.upload(t, fields, "receipt.pdf", validPDF)
	if storageFailure.StatusCode != fiber.StatusServiceUnavailable {
		t.Fatalf("storage failure status = %d, want 503", storageFailure.StatusCode)
	}
	_ = storageFailure.Body.Close()
	server.objects.failPut = false

	if _, err := server.db.Exec(`CREATE FUNCTION reject_receipt_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected metadata failure'; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`CREATE TRIGGER reject_receipt_insert BEFORE INSERT ON receipts FOR EACH ROW EXECUTE FUNCTION reject_receipt_insert()`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = server.db.Exec(`DROP TRIGGER IF EXISTS reject_receipt_insert ON receipts`)
		_, _ = server.db.Exec(`DROP FUNCTION IF EXISTS reject_receipt_insert()`)
	})
	metadataFailure := server.upload(t, fields, "receipt.pdf", validPDF)
	if metadataFailure.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("metadata failure status = %d, want 500", metadataFailure.StatusCode)
	}
	_ = metadataFailure.Body.Close()
	if len(server.objects.objects) != 0 {
		t.Fatalf("failed metadata insert left %d object(s), want cleanup", len(server.objects.objects))
	}
	var count int
	if err := server.db.QueryRow(`SELECT COUNT(*) FROM receipts`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("failed uploads persisted %d receipt rows, want zero", count)
	}
}
