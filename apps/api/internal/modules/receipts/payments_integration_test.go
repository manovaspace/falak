package receipts

import (
	"database/sql"
	"io"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func TestCreateReceiptWithInitialPayment(t *testing.T) {
	server := newReceiptTestServer(t)
	fields := map[string]string{
		"title":          "advance payment",
		"category_id":    "c1111111-1111-1111-1111-111111111111",
		"amount":         "10000000",
		"purchase_at":    "2026-10-10T06:00:00+03:30",
		"due_on":         "2026-11-10",
		"paid_amount":    "2000000",
		"payment_method": "transfer",
	}
	response := server.upload(t, fields, "advance.pdf", []byte("%PDF-1.7\nadvance"))
	if response.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("create with initial payment status = %d, body = %s", response.StatusCode, body)
	}
	created := decodeReceipt(t, response)
	if created.Status != "partial" || created.PaidEnteredAmount != "2000000" || created.RemainingEnteredAmount != "8000000" {
		t.Fatalf("created receipt = %q / %q / %q, want partial / 2000000 / 8000000", created.Status, created.PaidEnteredAmount, created.RemainingEnteredAmount)
	}
	if created.PaidMinorUnits != "20000000" || created.RemainingMinorUnits != "80000000" {
		t.Fatalf("created minor units = %q / %q, want 20000000 / 80000000", created.PaidMinorUnits, created.RemainingMinorUnits)
	}
	if created.DueOn == nil || *created.DueOn != "2026-11-10" {
		t.Fatalf("created due_on = %v, want 2026-11-10", created.DueOn)
	}
	if len(created.Payments) != 1 {
		t.Fatalf("created receipt carries %d payments, want 1", len(created.Payments))
	}
	payment := created.Payments[0]
	if payment.Method != "transfer" || payment.EnteredAmount != "2000000.00000000" || payment.AmountMinorUnits != "20000000" {
		t.Fatalf("initial payment = %+v", payment)
	}
	if payment.ReceiptID != created.ID || payment.RecordedBySubject != "receipt-manager" || payment.VoidedAt != nil {
		t.Fatalf("initial payment attribution = %+v", payment)
	}
	// paid_at defaults to the receipt's purchase_at: 06:00+03:30 is 02:30 UTC.
	if want := time.Date(2026, 10, 10, 2, 30, 0, 0, time.UTC); !payment.PaidAt.Equal(want) {
		t.Fatalf("initial payment paid_at = %v, want %v", payment.PaidAt, want)
	}
	// A create-time payment has no idempotency key; the column must hold NULL.
	var idempotencyKey sql.NullString
	if err := server.db.QueryRow(`SELECT idempotency_key FROM receipt_payments WHERE id=$1`, payment.ID).Scan(&idempotencyKey); err != nil {
		t.Fatal(err)
	}
	if idempotencyKey.Valid {
		t.Fatalf("create-time payment stored idempotency_key %q, want NULL", idempotencyKey.String)
	}

	var receiptsBefore, paymentsBefore int
	if err := server.db.QueryRow(`SELECT count(*) FROM receipts`).Scan(&receiptsBefore); err != nil {
		t.Fatal(err)
	}
	if err := server.db.QueryRow(`SELECT count(*) FROM receipt_payments`).Scan(&paymentsBefore); err != nil {
		t.Fatal(err)
	}
	fields["paid_amount"] = "11000000"
	overpaid := server.upload(t, fields, "overpaid.pdf", []byte("%PDF-1.7\noverpaid"))
	if overpaid.StatusCode != fiber.StatusBadRequest {
		body, _ := io.ReadAll(overpaid.Body)
		t.Fatalf("overpaid initial payment status = %d, want 400, body = %s", overpaid.StatusCode, body)
	}
	_ = overpaid.Body.Close()
	var receiptsAfter, paymentsAfter int
	if err := server.db.QueryRow(`SELECT count(*) FROM receipts`).Scan(&receiptsAfter); err != nil {
		t.Fatal(err)
	}
	if err := server.db.QueryRow(`SELECT count(*) FROM receipt_payments`).Scan(&paymentsAfter); err != nil {
		t.Fatal(err)
	}
	if receiptsAfter != receiptsBefore || paymentsAfter != paymentsBefore {
		t.Fatalf("rejected create persisted rows: receipts %d -> %d, payments %d -> %d", receiptsBefore, receiptsAfter, paymentsBefore, paymentsAfter)
	}
	if len(server.objects.objects) != 1 {
		t.Fatalf("rejected create left %d object(s), want only the accepted receipt", len(server.objects.objects))
	}
}

func TestCreateReceiptRollsBackWhenPaymentInsertFails(t *testing.T) {
	server := newReceiptTestServer(t)
	if _, err := server.db.Exec(`CREATE FUNCTION reject_payment_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected payment failure'; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`CREATE TRIGGER reject_payment_insert BEFORE INSERT ON receipt_payments FOR EACH ROW EXECUTE FUNCTION reject_payment_insert()`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = server.db.Exec(`DROP TRIGGER IF EXISTS reject_payment_insert ON receipt_payments`)
		_, _ = server.db.Exec(`DROP FUNCTION IF EXISTS reject_payment_insert()`)
	})
	fields := map[string]string{
		"title": "rolled back", "category_id": "c1111111-1111-1111-1111-111111111111",
		"amount": "10000000", "purchase_at": "2026-10-10T06:00:00+03:30",
		"paid_amount": "2000000", "payment_method": "cash",
	}
	response := server.upload(t, fields, "rolled-back.pdf", []byte("%PDF-1.7\nrolled back"))
	if response.StatusCode != fiber.StatusInternalServerError {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("failed payment insert status = %d, want 500, body = %s", response.StatusCode, body)
	}
	_ = response.Body.Close()
	var receipts int
	if err := server.db.QueryRow(`SELECT count(*) FROM receipts`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if receipts != 0 {
		t.Fatalf("failed payment insert persisted %d receipt row(s), want zero", receipts)
	}
	if len(server.objects.objects) != 0 {
		t.Fatalf("failed payment insert left %d object(s), want cleanup", len(server.objects.objects))
	}
}

func TestCreateReceiptRejectsInvalidDueOnBeforeUpload(t *testing.T) {
	server := newReceiptTestServer(t)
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
		var receipts int
		if err := server.db.QueryRow(`SELECT count(*) FROM receipts`).Scan(&receipts); err != nil {
			t.Fatal(err)
		}
		if receipts != 0 {
			t.Fatalf("due_on %q persisted %d receipt row(s), want zero", dueOn, receipts)
		}
		if len(server.objects.objects) != 0 {
			t.Fatalf("due_on %q left %d object(s), want validation before upload", dueOn, len(server.objects.objects))
		}
	}
}

func TestCreateReceiptPaymentFieldsWithoutAmountAreIgnored(t *testing.T) {
	server := newReceiptTestServer(t)
	fields := map[string]string{
		"title": "no payment", "category_id": "c1111111-1111-1111-1111-111111111111",
		"amount": "10000000", "purchase_at": "2026-10-10T06:00:00+03:30",
		"due_on": "2026-11-10", "payment_method": "transfer", "paid_at": "2026-10-20T10:00:00Z",
	}
	response := server.upload(t, fields, "no-payment.pdf", []byte("%PDF-1.7\nno payment"))
	if response.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("create without paid_amount status = %d, want 201, body = %s", response.StatusCode, body)
	}
	created := decodeReceipt(t, response)
	if created.Status != "unpaid" || created.IsOverdue || created.PaidEnteredAmount != "0" || created.RemainingEnteredAmount != "10000000" {
		t.Fatalf("receipt without paid_amount = %q / overdue %v / %q / %q, want unpaid / false / 0 / 10000000", created.Status, created.IsOverdue, created.PaidEnteredAmount, created.RemainingEnteredAmount)
	}
	if len(created.Payments) != 0 {
		t.Fatalf("receipt without paid_amount carries %d payments, want none", len(created.Payments))
	}
	var payments int
	if err := server.db.QueryRow(`SELECT count(*) FROM receipt_payments WHERE receipt_id=$1`, created.ID).Scan(&payments); err != nil {
		t.Fatal(err)
	}
	if payments != 0 {
		t.Fatalf("receipt without paid_amount stored %d payment row(s), want none", payments)
	}

	fields["title"] = "explicit paid at"
	fields["paid_amount"] = "1000000"
	fields["payment_method"] = "card"
	fields["paid_at"] = "2026-10-20T10:00:00Z"
	response = server.upload(t, fields, "explicit-paid-at.pdf", []byte("%PDF-1.7\nexplicit paid at"))
	if response.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("create with explicit paid_at status = %d, want 201, body = %s", response.StatusCode, body)
	}
	created = decodeReceipt(t, response)
	if len(created.Payments) != 1 {
		t.Fatalf("receipt with explicit paid_at carries %d payments, want 1", len(created.Payments))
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
	server := newReceiptTestServer(t)
	receipt := decodeReceipt(t, server.upload(t, receiptFields("schema", "2026-10-10T06:00:00+03:30", ""), "r.pdf", []byte("%PDF-1.7\nx")))
	const insert = `INSERT INTO receipt_payments(id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key) VALUES($1,$2,$3,$4,now(),'cash','tester',$5)`
	if _, err := server.db.Exec(insert, uuid.New(), receipt.ID, "0", "0", uuid.NewString()); err == nil {
		t.Fatal("zero-amount payment was accepted")
	}
	paymentID := uuid.New()
	if _, err := server.db.Exec(insert, paymentID, receipt.ID, "1", "10", "same-key"); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(insert, uuid.New(), receipt.ID, "1", "10", "same-key"); err == nil {
		t.Fatal("duplicate idempotency key was accepted")
	}
	if _, err := server.db.Exec(`INSERT INTO receipt_payments(id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key) VALUES($1,$2,'1','10',now(),'barter','tester',$3)`, uuid.New(), receipt.ID, uuid.NewString()); err == nil {
		t.Fatal("unknown payment method was accepted")
	}
	if _, err := server.db.Exec(insert, uuid.New(), receipt.ID, "1", "100", uuid.NewString()); err == nil {
		t.Fatal("payment whose Rial minor units disagree with the toman amount was accepted")
	}
	const voidInsert = `INSERT INTO receipt_payments(id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key,voided_at,voided_by_subject,void_reason) VALUES($1,$2,'1','10',now(),'cash','tester',$3,now(),'tester',$4)`
	if _, err := server.db.Exec(voidInsert, uuid.New(), receipt.ID, uuid.NewString(), nil); err == nil {
		t.Fatal("voided payment without a reason was accepted")
	}
	if _, err := server.db.Exec(voidInsert, uuid.New(), receipt.ID, uuid.NewString(), "no"); err == nil {
		t.Fatal("void reason shorter than 3 characters was accepted")
	}

	if _, err := server.db.Exec(`UPDATE receipt_payments SET amount_minor_units=20 WHERE id=$1`, paymentID); err == nil {
		t.Fatal("recorded payment amount was updated")
	}

	var paidBefore time.Time
	var amountBefore string
	if err := server.db.QueryRow(`SELECT paid_at,amount_minor_units::text FROM receipt_payments WHERE id=$1`, paymentID).Scan(&paidBefore, &amountBefore); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`UPDATE receipt_payments SET voided_at=now(),voided_by_subject='tester',void_reason='typo' WHERE id=$1`, paymentID); err != nil {
		t.Fatalf("first void was rejected: %v", err)
	}
	var paidAfter time.Time
	var amountAfter, voidedBy, voidReason string
	if err := server.db.QueryRow(`SELECT paid_at,amount_minor_units::text,voided_by_subject,void_reason FROM receipt_payments WHERE id=$1`, paymentID).Scan(&paidAfter, &amountAfter, &voidedBy, &voidReason); err != nil {
		t.Fatal(err)
	}
	if !paidAfter.Equal(paidBefore) || amountAfter != amountBefore || voidedBy != "tester" || voidReason != "typo" {
		t.Fatalf("void changed recorded values: paid_at %v -> %v, amount %s -> %s, voided_by %q, reason %q", paidBefore, paidAfter, amountBefore, amountAfter, voidedBy, voidReason)
	}
	if _, err := server.db.Exec(`UPDATE receipt_payments SET void_reason='again' WHERE id=$1`, paymentID); err == nil {
		t.Fatal("second update on a voided payment was accepted")
	}
	if _, err := server.db.Exec(`DELETE FROM receipt_payments WHERE id=$1`, paymentID); err == nil {
		t.Fatal("payment delete was accepted")
	}

	var dueOnType string
	if err := server.db.QueryRow(`SELECT pg_typeof(due_on)::text FROM receipts WHERE id=$1`, receipt.ID).Scan(&dueOnType); err != nil {
		t.Fatalf("due_on column missing: %v", err)
	}
	if dueOnType != "date" {
		t.Fatalf("receipts.due_on type = %q, want date", dueOnType)
	}
}
