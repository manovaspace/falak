package receipts

import (
	"testing"
	"time"
)

func basePaymentHash() string {
	return paymentRequestHash("r1", "2000000", "20000000", "cash")
}

func TestPaymentRequestHashIsStableAndFieldSensitive(t *testing.T) {
	base := basePaymentHash()
	if again := basePaymentHash(); again != base {
		t.Fatalf("same input hashed to %q and %q", base, again)
	}
	cases := map[string]string{
		"receipt id":  paymentRequestHash("r2", "2000000", "20000000", "cash"),
		"entered":     paymentRequestHash("r1", "2000001", "20000000", "cash"),
		"minor units": paymentRequestHash("r1", "2000000", "20000001", "cash"),
		"method":      paymentRequestHash("r1", "2000000", "20000000", "card"),
	}
	for name, got := range cases {
		if got == base {
			t.Fatalf("changing %s did not change the hash", name)
		}
	}
}

func TestOptionalHashTimeNormalisesZoneAndAbsentIsEmpty(t *testing.T) {
	utc := time.Date(2026, 10, 10, 2, 30, 0, 0, time.UTC)
	tehran := utc.In(time.FixedZone("+0330", 3*3600+30*60))
	if optionalHashTime(&utc) != optionalHashTime(&tehran) {
		t.Fatal("the same instant in two zones hashed differently")
	}
	if optionalHashTime(nil) != "" {
		t.Fatal("an absent instant must hash as empty text")
	}
}

func baseReceiptFields() receiptHashFields {
	return receiptHashFields{
		Title: "market", CategoryID: "c1", EnteredAmount: "125.5", AmountMinorUnits: "1255",
		Quantity: "2.25", QuantityUnit: "kg", Notes: "weekly", PurchaseAt: "2026-10-10T02:30:00Z",
		DueOn: "2026-11-10", PayerAccountID: "p1", ReceiverID: "v1", FileDigest: fileDigest([]byte("%PDF-1.7\nx")),
		OriginalFilename: "a.pdf", MediaType: "application/pdf",
		HasPayment: true, PaymentEnteredAmount: "2000000", PaymentAmountMinorUnits: "20000000", PaymentMethod: "transfer",
		PaymentPaidAt: "2026-10-10T02:30:00Z",
		Extras:        `{"a":"1"}`, Lines: `[{"description":"milk"}]`,
	}
}

func TestReceiptRequestHashIsStableAndFieldSensitive(t *testing.T) {
	base := receiptRequestHash(baseReceiptFields())
	if again := receiptRequestHash(baseReceiptFields()); again != base {
		t.Fatalf("same input hashed to %q and %q", base, again)
	}
	mutations := map[string]func(*receiptHashFields){
		"title":             func(f *receiptHashFields) { f.Title = "other" },
		"category":          func(f *receiptHashFields) { f.CategoryID = "c2" },
		"entered amount":    func(f *receiptHashFields) { f.EnteredAmount = "126" },
		"minor units":       func(f *receiptHashFields) { f.AmountMinorUnits = "1260" },
		"quantity":          func(f *receiptHashFields) { f.Quantity = "3" },
		"quantity unit":     func(f *receiptHashFields) { f.QuantityUnit = "g" },
		"notes":             func(f *receiptHashFields) { f.Notes = "monthly" },
		"purchase at":       func(f *receiptHashFields) { f.PurchaseAt = "2026-10-10T02:31:00Z" },
		"purchase at sent":  func(f *receiptHashFields) { f.PurchaseAt = "" },
		"due on":            func(f *receiptHashFields) { f.DueOn = "" },
		"payer account":     func(f *receiptHashFields) { f.PayerAccountID = "p2" },
		"receiver":          func(f *receiptHashFields) { f.ReceiverID = "" },
		"file contents":     func(f *receiptHashFields) { f.FileDigest = fileDigest([]byte("other")) },
		"file absent":       func(f *receiptHashFields) { f.FileDigest = "" },
		"original filename": func(f *receiptHashFields) { f.OriginalFilename = "b.pdf" },
		"media type":        func(f *receiptHashFields) { f.MediaType = "image/png" },
		"payment absent":    func(f *receiptHashFields) { f.HasPayment = false },
		"payment entered":   func(f *receiptHashFields) { f.PaymentEnteredAmount = "1" },
		"payment minor":     func(f *receiptHashFields) { f.PaymentAmountMinorUnits = "10" },
		"payment method":    func(f *receiptHashFields) { f.PaymentMethod = "cash" },
		"payment paid at":   func(f *receiptHashFields) { f.PaymentPaidAt = "2026-10-10T03:00:00Z" },
		"payment paid sent": func(f *receiptHashFields) { f.PaymentPaidAt = "" },
		"extras":            func(f *receiptHashFields) { f.Extras = `{"a":"2"}` },
		"lines":             func(f *receiptHashFields) { f.Lines = `[]` },
	}
	for name, mutate := range mutations {
		fields := baseReceiptFields()
		mutate(&fields)
		if got := receiptRequestHash(fields); got == base {
			t.Fatalf("changing %s did not change the hash", name)
		}
	}
}

func TestFileDigestAndCanonicalJSON(t *testing.T) {
	if fileDigest(nil) != "" {
		t.Fatal("no file must digest to empty text")
	}
	if fileDigest([]byte("a")) == fileDigest([]byte("b")) {
		t.Fatal("different file contents digested the same")
	}
	first, err := canonicalJSON(map[string]any{"b": 1, "a": "x"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := canonicalJSON(map[string]any{"a": "x", "b": 1})
	if err != nil {
		t.Fatal(err)
	}
	if first != second || first != `{"a":"x","b":1}` {
		t.Fatalf("canonical JSON = %q and %q, want sorted keys", first, second)
	}
}
