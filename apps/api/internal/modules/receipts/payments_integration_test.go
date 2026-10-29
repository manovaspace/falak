package receipts

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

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
