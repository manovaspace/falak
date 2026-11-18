package expenses

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// A replayed payment with the same key and body returns the payment already
// recorded: the same ID, and no second ledger row.
func TestRecordPaymentReplayWithSameKeyAndBodyReturnsSamePayment(t *testing.T) {
	server := newPaymentTestServer(t)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	path := "/api/v1/expenses/" + expense.ID + "/payments"
	body := `{"amount":"2000000","method":"cash","paid_at":"2026-10-10T06:00:00+03:30","reference":"RC-9","note":"same","idempotency_key":"pay-replay-1"}`

	first := server.postJSON(t, http.MethodPost, path, body, server.token)
	if first.StatusCode != fiber.StatusCreated {
		payload, _ := io.ReadAll(first.Body)
		_ = first.Body.Close()
		t.Fatalf("first payment status = %d, body = %s", first.StatusCode, payload)
	}
	payment := decodePayment(t, first)

	replay := server.postJSON(t, http.MethodPost, path, body, server.token)
	if replay.StatusCode != fiber.StatusCreated {
		payload, _ := io.ReadAll(replay.Body)
		_ = replay.Body.Close()
		t.Fatalf("replayed payment status = %d, body = %s", replay.StatusCode, payload)
	}
	replayed := decodePayment(t, replay)
	if replayed.ID != payment.ID {
		t.Fatalf("replay returned payment %q, want the original %q", replayed.ID, payment.ID)
	}
	if got := paymentCount(t, server.expenseTestServer, expense.ID); got != 1 {
		t.Fatalf("replay stored %d payments, want 1", got)
	}
}

// The same key with a different amount is a conflict, never the old payment.
func TestRecordPaymentSameKeyDifferentBodyIsConflict(t *testing.T) {
	server := newPaymentTestServer(t)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	path := "/api/v1/expenses/" + expense.ID + "/payments"

	first := server.postJSON(t, http.MethodPost, path, `{"amount":"2000000","method":"cash","paid_at":"2026-10-10T06:00:00+03:30","idempotency_key":"pay-conflict-1"}`, server.token)
	if first.StatusCode != fiber.StatusCreated {
		payload, _ := io.ReadAll(first.Body)
		_ = first.Body.Close()
		t.Fatalf("first payment status = %d, body = %s", first.StatusCode, payload)
	}
	_ = first.Body.Close()

	different := server.postJSON(t, http.MethodPost, path, `{"amount":"3000000","method":"cash","paid_at":"2026-10-10T06:00:00+03:30","idempotency_key":"pay-conflict-1"}`, server.token)
	if different.StatusCode != fiber.StatusConflict {
		payload, _ := io.ReadAll(different.Body)
		_ = different.Body.Close()
		t.Fatalf("different body under the same key status = %d, want 409, body = %s", different.StatusCode, payload)
	}
	if code := revisionErrorCode(t, different); code != string(apierr.PaymentIdempotencyKeyConflict) {
		t.Fatalf("error code = %q, want %q", code, apierr.PaymentIdempotencyKeyConflict)
	}
	if got := paymentCount(t, server.expenseTestServer, expense.ID); got != 1 {
		t.Fatalf("conflicting request stored a payment: count = %d, want 1", got)
	}
}

// A retried create with the same key and body returns the expense it made and
// writes nothing new: one expense row, one uploaded object.
func TestCreateReplayWithSameKeyAndBodyReturnsSameExpense(t *testing.T) {
	server := newExpenseTestServer(t)
	fields := expenseFields("market", "2026-10-10T06:00:00+03:30", "weekly")
	fields["idempotency_key"] = "create-replay-1"

	first := server.upload(t, fields, "market.pdf", []byte("%PDF-1.7\nreplay"))
	if first.StatusCode != fiber.StatusCreated {
		payload, _ := io.ReadAll(first.Body)
		_ = first.Body.Close()
		t.Fatalf("first create status = %d, body = %s", first.StatusCode, payload)
	}
	created := decodeExpense(t, first)

	replay := server.upload(t, fields, "market.pdf", []byte("%PDF-1.7\nreplay"))
	if replay.StatusCode != fiber.StatusCreated {
		payload, _ := io.ReadAll(replay.Body)
		_ = replay.Body.Close()
		t.Fatalf("replayed create status = %d, body = %s", replay.StatusCode, payload)
	}
	replayed := decodeExpense(t, replay)
	if replayed.ID != created.ID {
		t.Fatalf("replay returned expense %q, want the original %q", replayed.ID, created.ID)
	}

	var rows int
	if err := server.db.QueryRow(`SELECT count(*) FROM expenses WHERE creation_key=$1`, "create-replay-1").Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Fatalf("expenses holding the key = %d, want 1", rows)
	}
	if objects := len(server.objects.objects); objects != 1 {
		t.Fatalf("stored objects = %d, want 1: a replay must not upload again", objects)
	}
}

// The same create key with a different body is refused. Nothing is uploaded or
// inserted for the refused request.
func TestCreateReplayWithDifferentBodyIsRefused(t *testing.T) {
	server := newExpenseTestServer(t)
	fields := expenseFields("market", "2026-10-10T06:00:00+03:30", "weekly")
	fields["idempotency_key"] = "create-conflict-1"

	first := server.upload(t, fields, "market.pdf", []byte("%PDF-1.7\nfirst"))
	if first.StatusCode != fiber.StatusCreated {
		payload, _ := io.ReadAll(first.Body)
		_ = first.Body.Close()
		t.Fatalf("first create status = %d, body = %s", first.StatusCode, payload)
	}
	_ = first.Body.Close()

	fields["notes"] = "monthly"
	different := server.upload(t, fields, "market.pdf", []byte("%PDF-1.7\nsecond"))
	if different.StatusCode != fiber.StatusConflict {
		payload, _ := io.ReadAll(different.Body)
		_ = different.Body.Close()
		t.Fatalf("different create under the same key status = %d, want 409, body = %s", different.StatusCode, payload)
	}
	if code := revisionErrorCode(t, different); code != string(apierr.PaymentIdempotencyKeyConflict) {
		t.Fatalf("error code = %q, want %q", code, apierr.PaymentIdempotencyKeyConflict)
	}

	var rows int
	if err := server.db.QueryRow(`SELECT count(*) FROM expenses WHERE creation_key=$1`, "create-conflict-1").Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Fatalf("expenses holding the key = %d, want 1", rows)
	}
	if objects := len(server.objects.objects); objects != 1 {
		t.Fatalf("stored objects = %d, want 1: the refused create must not upload", objects)
	}
}

// A create key longer than 64 characters is refused before any upload.
func TestCreateRejectsLongIdempotencyKeyBeforeUpload(t *testing.T) {
	server := newExpenseTestServer(t)
	fields := expenseFields("market", "2026-10-10T06:00:00+03:30", "weekly")
	fields["idempotency_key"] = strings.Repeat("k", 65)

	response := server.upload(t, fields, "market.pdf", []byte("%PDF-1.7\nlong"))
	if response.StatusCode != fiber.StatusBadRequest {
		payload, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		t.Fatalf("long key status = %d, want 400, body = %s", response.StatusCode, payload)
	}
	if code := revisionErrorCode(t, response); code != string(apierr.PaymentInvalidIdempotencyKey) {
		t.Fatalf("error code = %q, want %q", code, apierr.PaymentInvalidIdempotencyKey)
	}
	if objects := len(server.objects.objects); objects != 0 {
		t.Fatalf("stored objects = %d, want 0", objects)
	}
}

// A create retried without purchase_at replays the expense. The server default
// for purchase_at is never hashed, so the retry matches the first request.
func TestCreateReplayWithoutPurchaseAtReplays(t *testing.T) {
	server := newExpenseTestServer(t)
	fields := map[string]string{
		"title": "no purchase time", "category_id": "c1111111-1111-1111-1111-111111111111",
		"amount": "125.5", "idempotency_key": "create-no-purchase-1",
	}

	first := server.upload(t, fields, "market.pdf", []byte("%PDF-1.7\nnodate"))
	if first.StatusCode != fiber.StatusCreated {
		payload, _ := io.ReadAll(first.Body)
		_ = first.Body.Close()
		t.Fatalf("first create status = %d, body = %s", first.StatusCode, payload)
	}
	created := decodeExpense(t, first)

	replay := server.upload(t, fields, "market.pdf", []byte("%PDF-1.7\nnodate"))
	if replay.StatusCode != fiber.StatusCreated {
		payload, _ := io.ReadAll(replay.Body)
		_ = replay.Body.Close()
		t.Fatalf("replay without purchase_at status = %d, want 201, body = %s", replay.StatusCode, payload)
	}
	if replayed := decodeExpense(t, replay); replayed.ID != created.ID {
		t.Fatalf("replay returned expense %q, want the original %q", replayed.ID, created.ID)
	}
}

// A payment replay that omits reference, note and paid_at still returns the
// payment it repeats: those fields are not part of the payment hash.
func TestRecordPaymentReplayIgnoresReferenceNoteAndPaidAt(t *testing.T) {
	server := newPaymentTestServer(t)
	expense := createTenMillionExpense(t, server.expenseTestServer)
	path := "/api/v1/expenses/" + expense.ID + "/payments"

	first := server.postJSON(t, http.MethodPost, path, `{"amount":"2000000","method":"cash","paid_at":"2026-10-10T06:00:00+03:30","reference":"RC-7","note":"first","idempotency_key":"pay-fields-1"}`, server.token)
	if first.StatusCode != fiber.StatusCreated {
		payload, _ := io.ReadAll(first.Body)
		_ = first.Body.Close()
		t.Fatalf("first payment status = %d, body = %s", first.StatusCode, payload)
	}
	payment := decodePayment(t, first)

	replay := server.postJSON(t, http.MethodPost, path, `{"amount":"2000000","method":"cash","idempotency_key":"pay-fields-1"}`, server.token)
	if replay.StatusCode != fiber.StatusCreated {
		payload, _ := io.ReadAll(replay.Body)
		_ = replay.Body.Close()
		t.Fatalf("replay without reference/note/paid_at status = %d, want 201, body = %s", replay.StatusCode, payload)
	}
	if replayed := decodePayment(t, replay); replayed.ID != payment.ID {
		t.Fatalf("replay returned payment %q, want the original %q", replayed.ID, payment.ID)
	}
}
