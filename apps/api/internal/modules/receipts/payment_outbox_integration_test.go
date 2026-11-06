package receipts

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestPaymentsWriteOutboxInTheSameTransaction proves the producer contract:
// recording a payment writes `payments.payment.created` and
// `payments.payment.succeeded` in the same transaction, and voiding it writes
// `payments.payment.refunded`. The rollback case lives in the outbox package,
// where a rolled-back insert leaves no row.
func TestPaymentsWriteOutboxInTheSameTransaction(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	orgID := config.DefaultOrganizationID
	ctx := tenancy.WithOrg(context.Background(), orgID)
	subject := "outbox-test-subject"
	categoryID, receiptID := uuid.New(), uuid.New()

	if _, err := db.ExecContext(ctx,
		`INSERT INTO identity.fryto_access_subjects(subject_id,org_id) VALUES($1,$2)`, subject, orgID); err != nil {
		t.Fatalf("subject: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO receipts.receipt_categories(id,org_id,slug,name_fa,name_en,sort_order)
		 VALUES($1,$2,'outbox-test','دسته','Outbox',1)`, categoryID, orgID); err != nil {
		t.Fatalf("category: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO receipts.receipts(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,purchase_at,uploader_subject)
		 VALUES($1,$2,'outbox','`+categoryID.String()+`','IRR','toman','100','1000',now(),$3)`, receiptID, orgID, subject); err != nil {
		t.Fatalf("receipt: %v", err)
	}

	store := NewPostgresStore(db, &fakeIdentity{})
	paidAt := time.Now().UTC()
	providerRef := "provider-ref-1"
	payment, err := store.RecordPayment(ctx, PaymentRecord{
		ReceiptID:        receiptID.String(),
		EnteredAmount:    "10",
		AmountMinorUnits: "100",
		Method:           "cash",
		PaidAt:           paidAt,
		Reference:        &providerRef,
		ActorSubject:     subject,
		IdempotencyKey:   "outbox-key-1",
	})
	if err != nil {
		t.Fatalf("record payment: %v", err)
	}

	created := assertPaymentEvent(t, ctx, db, PaymentCreatedSubject, payment.ID,
		[]string{"amount", "currency", "method", "org_id", "payment_id"})
	if got := created["payment_id"]; got != payment.ID {
		t.Fatalf("created payment_id = %v, want %s", got, payment.ID)
	}
	if got := created["org_id"]; got != orgID.String() {
		t.Fatalf("created org_id = %v, want %s", got, orgID.String())
	}
	if got := created["amount"]; got != "100" {
		t.Fatalf("created amount = %v, want 100", got)
	}
	if got := created["currency"]; got != "IRR" {
		t.Fatalf("created currency = %v, want IRR", got)
	}
	if got := created["method"]; got != "cash" {
		t.Fatalf("created method = %v, want cash", got)
	}

	succeeded := assertPaymentEvent(t, ctx, db, PaymentSucceededSubject, payment.ID,
		[]string{"org_id", "paid_at", "payment_id", "provider_ref"})
	if got := succeeded["payment_id"]; got != payment.ID {
		t.Fatalf("succeeded payment_id = %v, want %s", got, payment.ID)
	}
	if got := succeeded["org_id"]; got != orgID.String() {
		t.Fatalf("succeeded org_id = %v, want %s", got, orgID.String())
	}
	if got := succeeded["provider_ref"]; got != providerRef {
		t.Fatalf("succeeded provider_ref = %v, want %s", got, providerRef)
	}
	paidAtValue, ok := succeeded["paid_at"].(string)
	if !ok {
		t.Fatalf("succeeded paid_at = %v, want an RFC3339 string", succeeded["paid_at"])
	}
	parsedPaidAt, err := time.Parse(time.RFC3339Nano, paidAtValue)
	if err != nil {
		t.Fatalf("succeeded paid_at = %q: %v", paidAtValue, err)
	}
	if !parsedPaidAt.Equal(paidAt) {
		t.Fatalf("succeeded paid_at = %s, want %s", parsedPaidAt, paidAt)
	}

	if _, err := store.VoidPayment(ctx, receiptID.String(), payment.ID, subject, "test void"); err != nil {
		t.Fatalf("void payment: %v", err)
	}
	refunded := assertPaymentEvent(t, ctx, db, PaymentRefundedSubject, payment.ID,
		[]string{"amount", "org_id", "payment_id", "refund_id"})
	if got := refunded["payment_id"]; got != payment.ID {
		t.Fatalf("refunded payment_id = %v, want %s", got, payment.ID)
	}
	if got := refunded["org_id"]; got != orgID.String() {
		t.Fatalf("refunded org_id = %v, want %s", got, orgID.String())
	}
	if got := refunded["refund_id"]; got != payment.ID {
		t.Fatalf("refunded refund_id = %v, want %s", got, payment.ID)
	}
	if got := refunded["amount"]; got != "100" {
		t.Fatalf("refunded amount = %v, want 100", got)
	}

	var withdrawn int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM outbox_events WHERE subject IN ('receipts.payment.recorded','receipts.payment.voided')`).Scan(&withdrawn); err != nil {
		t.Fatalf("count withdrawn subjects: %v", err)
	}
	if withdrawn != 0 {
		t.Fatalf("withdrawn receipts payment subjects published %d rows, want 0", withdrawn)
	}
}

// TestFailedPaymentEventKeepsTheLifecycleContract covers the failure
// constructor, which no Falak payment path can trigger yet. The other three
// constructors run through RecordPayment and VoidPayment above.
func TestFailedPaymentEventKeepsTheLifecycleContract(t *testing.T) {
	orgID := config.DefaultOrganizationID
	paymentID := uuid.NewString()
	env, err := paymentFailedEvent(orgID, paymentID, "provider_declined")
	if err != nil {
		t.Fatalf("failed event: %v", err)
	}
	if env.Type != PaymentFailedSubject {
		t.Fatalf("type = %q, want %q", env.Type, PaymentFailedSubject)
	}
	if env.CorrelationID != paymentID {
		t.Fatalf("correlation_id = %q, want %q", env.CorrelationID, paymentID)
	}
	if env.Metadata["source"] != "falak" {
		t.Fatalf("metadata.source = %q, want falak", env.Metadata["source"])
	}
	if env.Metadata["version"] != "1" {
		t.Fatalf("metadata.version = %q, want 1", env.Metadata["version"])
	}
	if env.Metadata["idempotency_key"] == "" {
		t.Fatal("metadata.idempotency_key is empty")
	}
	var payload map[string]any
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	want := []string{"org_id", "payment_id", "reason_code"}
	got := make([]string, 0, len(payload))
	for key := range payload {
		got = append(got, key)
	}
	sort.Strings(got)
	if !slices.Equal(got, want) {
		t.Fatalf("payload keys = %v, want %v", got, want)
	}
	if payload["payment_id"] != paymentID || payload["org_id"] != orgID.String() || payload["reason_code"] != "provider_declined" {
		t.Fatalf("payload = %v, want the failed payment fact", payload)
	}
}

// assertPaymentEvent decodes the newest event for a subject and asserts the
// ADR-048 envelope and the exact v1 payload keys. It returns the payload so the
// caller can check the values.
func assertPaymentEvent(t *testing.T, ctx context.Context, db *sql.DB, subject, paymentID string, wantKeys []string) map[string]any {
	t.Helper()
	var count int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM outbox_events WHERE subject=$1`, subject).Scan(&count); err != nil {
		t.Fatalf("count %s: %v", subject, err)
	}
	if count != 1 {
		t.Fatalf("%s rows = %d, want 1", subject, count)
	}

	var raw string
	if err := db.QueryRowContext(ctx,
		`SELECT envelope::text FROM outbox_events WHERE subject=$1`, subject).Scan(&raw); err != nil {
		t.Fatalf("envelope %s: %v", subject, err)
	}
	var env struct {
		ID            string            `json:"id"`
		Type          string            `json:"type"`
		CorrelationID string            `json:"correlation_id"`
		Metadata      map[string]string `json:"metadata"`
		Payload       map[string]any    `json:"payload"`
	}
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatalf("decode %s: %v", subject, err)
	}
	if env.ID == "" || env.ID == paymentID {
		t.Fatalf("%s envelope id = %q, want a generated uuid distinct from the payment id", subject, env.ID)
	}
	if env.Type != subject {
		t.Fatalf("%s type = %q, want %q", subject, env.Type, subject)
	}
	if env.CorrelationID != paymentID {
		t.Fatalf("%s correlation_id = %q, want the payment id %q", subject, env.CorrelationID, paymentID)
	}
	if got := env.Metadata["source"]; got != "falak" {
		t.Fatalf("%s metadata.source = %q, want falak", subject, got)
	}
	if got := env.Metadata["version"]; got != "1" {
		t.Fatalf("%s metadata.version = %q, want 1", subject, got)
	}
	if env.Metadata["idempotency_key"] == "" {
		t.Fatalf("%s metadata.idempotency_key is empty", subject)
	}

	gotKeys := make([]string, 0, len(env.Payload))
	for key := range env.Payload {
		gotKeys = append(gotKeys, key)
	}
	sort.Strings(gotKeys)
	want := append([]string(nil), wantKeys...)
	sort.Strings(want)
	if !slices.Equal(gotKeys, want) {
		t.Fatalf("%s payload keys = %v, want %v", subject, gotKeys, want)
	}
	return env.Payload
}
