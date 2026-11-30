package expenses

import (
	"testing"
	"time"
)

func basePaymentHash() string {
	return paymentRequestHash("r1", "2000000", "20000000", "cash", "s1")
}

func TestPaymentRequestHashIsStableAndFieldSensitive(t *testing.T) {
	base := basePaymentHash()
	if again := basePaymentHash(); again != base {
		t.Fatalf("same input hashed to %q and %q", base, again)
	}
	cases := map[string]string{
		"expense id":  paymentRequestHash("r2", "2000000", "20000000", "cash", "s1"),
		"entered":     paymentRequestHash("r1", "2000001", "20000000", "cash", "s1"),
		"minor units": paymentRequestHash("r1", "2000000", "20000001", "cash", "s1"),
		"method":      paymentRequestHash("r1", "2000000", "20000000", "card", "s1"),
		"site id":     paymentRequestHash("r1", "2000000", "20000000", "cash", "s2"),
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

func baseExpenseFields() expenseHashFields {
	return expenseHashFields{
		Title: "market", CategoryID: "c1", EnteredAmount: "125.5", AmountMinorUnits: "1255",
		Quantity: "2.25", QuantityUnit: "kg", Notes: "weekly", PurchaseAt: "2026-10-10T02:30:00Z",
		DueOn: "2026-11-10", AccountID: "p1", ProviderID: "v1", SiteID: "s1", FileDigest: fileDigest([]byte("%PDF-1.7\nx")),
		OriginalFilename: "a.pdf", MediaType: "application/pdf",
		HasPayment: true, PaymentEnteredAmount: "2000000", PaymentAmountMinorUnits: "20000000", PaymentMethod: "transfer",
		PaymentPaidAt: "2026-10-10T02:30:00Z",
		Extras:        `{"a":"1"}`, Lines: `[{"description":"milk"}]`,
	}
}

func TestExpenseRequestHashIsStableAndFieldSensitive(t *testing.T) {
	base := expenseRequestHash(baseExpenseFields())
	if again := expenseRequestHash(baseExpenseFields()); again != base {
		t.Fatalf("same input hashed to %q and %q", base, again)
	}
	mutations := map[string]func(*expenseHashFields){
		"title":             func(f *expenseHashFields) { f.Title = "other" },
		"category":          func(f *expenseHashFields) { f.CategoryID = "c2" },
		"entered amount":    func(f *expenseHashFields) { f.EnteredAmount = "126" },
		"minor units":       func(f *expenseHashFields) { f.AmountMinorUnits = "1260" },
		"quantity":          func(f *expenseHashFields) { f.Quantity = "3" },
		"quantity unit":     func(f *expenseHashFields) { f.QuantityUnit = "g" },
		"notes":             func(f *expenseHashFields) { f.Notes = "monthly" },
		"purchase at":       func(f *expenseHashFields) { f.PurchaseAt = "2026-10-10T02:31:00Z" },
		"purchase at sent":  func(f *expenseHashFields) { f.PurchaseAt = "" },
		"due on":            func(f *expenseHashFields) { f.DueOn = "" },
		"account account":   func(f *expenseHashFields) { f.AccountID = "p2" },
		"provider":          func(f *expenseHashFields) { f.ProviderID = "" },
		"site id":           func(f *expenseHashFields) { f.SiteID = "s2" },
		"file contents":     func(f *expenseHashFields) { f.FileDigest = fileDigest([]byte("other")) },
		"file absent":       func(f *expenseHashFields) { f.FileDigest = "" },
		"original filename": func(f *expenseHashFields) { f.OriginalFilename = "b.pdf" },
		"media type":        func(f *expenseHashFields) { f.MediaType = "image/png" },
		"payment absent":    func(f *expenseHashFields) { f.HasPayment = false },
		"payment entered":   func(f *expenseHashFields) { f.PaymentEnteredAmount = "1" },
		"payment minor":     func(f *expenseHashFields) { f.PaymentAmountMinorUnits = "10" },
		"payment method":    func(f *expenseHashFields) { f.PaymentMethod = "cash" },
		"payment paid at":   func(f *expenseHashFields) { f.PaymentPaidAt = "2026-10-10T03:00:00Z" },
		"payment paid sent": func(f *expenseHashFields) { f.PaymentPaidAt = "" },
		"extras":            func(f *expenseHashFields) { f.Extras = `{"a":"2"}` },
		"lines":             func(f *expenseHashFields) { f.Lines = `[]` },
	}
	for name, mutate := range mutations {
		fields := baseExpenseFields()
		mutate(&fields)
		if got := expenseRequestHash(fields); got == base {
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
