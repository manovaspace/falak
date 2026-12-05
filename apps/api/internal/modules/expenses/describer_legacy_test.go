package expenses

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

// TestLegacyLineDescriberMapsExpenseLineToBillLine checks the mapping without a database
// (#678): an expenses/expense_line ref is asked of the bill line describer as
// finance/document_line with the same id, and the answer keeps the legacy ref. Other
// expenses refs never reach the bill line describer.
func TestLegacyLineDescriberMapsExpenseLineToBillLine(t *testing.T) {
	legacyLine := refs.Ref{Module: "expenses", Type: "expense_line", ID: uuid.New(), Version: 1}
	unknownKind := refs.Ref{Module: "expenses", Type: "expense", ID: uuid.New(), Version: 1}
	otherModule := refs.Ref{Module: "people", Type: "expense_line", ID: uuid.New(), Version: 1}

	var asked []refs.Ref
	bills := refs.DescriberFunc(func(_ context.Context, batch []refs.Ref) ([]refs.Summary, error) {
		asked = append(asked, batch...)
		out := make([]refs.Summary, len(batch))
		for i, ref := range batch {
			out[i] = refs.Summary{Ref: ref, Accessible: true, Label: "Chicken Breast", Path: "/expenses/bill"}
		}
		return out, nil
	})

	got, err := NewLegacyLineDescriber(bills).DescribeMany(context.Background(), []refs.Ref{unknownKind, legacyLine, otherModule})
	if err != nil {
		t.Fatalf("DescribeMany: %v", err)
	}
	if len(asked) != 1 {
		t.Fatalf("bill describer asked %d refs, want 1: %+v", len(asked), asked)
	}
	want := refs.Ref{Module: "finance", Type: "document_line", ID: legacyLine.ID, Version: legacyLine.Version}
	if asked[0] != want {
		t.Fatalf("asked %+v, want %+v", asked[0], want)
	}
	if len(got) != 3 {
		t.Fatalf("len(got) = %d, want 3", len(got))
	}
	if got[0].Accessible || got[0].Ref != unknownKind {
		t.Fatalf("expense ref = %+v, want restricted summary", got[0])
	}
	if !got[1].Accessible || got[1].Ref != legacyLine || got[1].Label != "Chicken Breast" {
		t.Fatalf("legacy line = %+v, want the bill line label under the legacy ref", got[1])
	}
	if got[2].Accessible || got[2].Ref != otherModule {
		t.Fatalf("other module = %+v, want restricted summary", got[2])
	}
}

// TestLegacyLineDescriberRestrictsWhenBillLineHidden checks that the legacy ref inherits
// the bill line's restriction: the restricted summary keeps the legacy ref.
func TestLegacyLineDescriberRestrictsWhenBillLineHidden(t *testing.T) {
	legacyLine := refs.Ref{Module: "expenses", Type: "expense_line", ID: uuid.New(), Version: 1}
	bills := refs.DescriberFunc(func(_ context.Context, batch []refs.Ref) ([]refs.Summary, error) {
		out := make([]refs.Summary, len(batch))
		for i, ref := range batch {
			out[i] = refs.RestrictedSummary(ref)
		}
		return out, nil
	})

	got, err := NewLegacyLineDescriber(bills).DescribeMany(context.Background(), []refs.Ref{legacyLine})
	if err != nil {
		t.Fatalf("DescribeMany: %v", err)
	}
	if got[0].Accessible || got[0].Ref != legacyLine {
		t.Fatalf("hidden legacy line = %+v, want restricted summary under the legacy ref", got[0])
	}
}
