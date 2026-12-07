package people

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
)

// TestGenerateRefusesOldFractionalDataAndWritesNothing stores a document with a fraction, as
// data saved before the rule existed, and checks that generation fails with the amount
// listed, writes no payslip, and runs again once the amount is whole.
func TestGenerateRefusesOldFractionalDataAndWritesNothing(t *testing.T) {
	store := openStore(t)
	org := uuid.New()
	ctx := orgCtx(org)
	vectors := loadPayrollVectors(t)
	raw := demoRawDocument(t)

	var doc struct {
		Employees []struct {
			ID string `json:"id"`
		} `json:"employees"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil || len(doc.Employees) == 0 {
		t.Fatalf("demo employees: %v", err)
	}
	fractional := doc.Employees[0].ID

	// Store.Put does not check the rule: this is the old data the generation must refuse.
	saved, err := store.Put(ctx, 0, editDocument(t, raw, fractional, 1000.5), "manager-1")
	if err != nil {
		t.Fatal(err)
	}

	_, err = store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1")
	var failed *FractionalTomanError
	if !errors.As(err, &failed) || !errors.Is(err, ErrFractionalToman) {
		t.Fatalf("GeneratePayslips() = %v, want a *FractionalTomanError", err)
	}
	if len(failed.Items) != 1 || failed.Items[0].ID != fractional || failed.Items[0].Field != "baseWageToman" || failed.Items[0].Value != "1000.5" {
		t.Fatalf("items = %+v, want the one base wage of %s", failed.Items, fractional)
	}
	payslips, err := store.ListPayslips(ctx, vectors.Demo.Period)
	if err != nil {
		t.Fatal(err)
	}
	if len(payslips) != 0 {
		t.Fatalf("payslips written = %d, want none: a refused run changes nothing", len(payslips))
	}

	if _, err := store.Put(ctx, saved.Version, demoRawDocument(t), "manager-1"); err != nil {
		t.Fatal(err)
	}
	result, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1")
	if err != nil {
		t.Fatalf("generation after the fix: %v", err)
	}
	if result.Created != 3 {
		t.Fatalf("created = %d after the fix, want 3", result.Created)
	}
}
