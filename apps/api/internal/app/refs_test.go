package app_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestDescriberRegistryBatchesOneCallPerModuleAndPreservesOrder(t *testing.T) {
	orgID := uuid.New()
	ctx := middleware.WithSubject(tenancy.WithOrg(context.Background(), orgID), "user-1")

	inv1 := refs.Ref{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 0}
	inv2 := refs.Ref{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 0}
	fin1 := refs.Ref{Module: "finance", Type: "document", ID: uuid.New(), Version: 1}
	fin2 := refs.Ref{Module: "finance", Type: "document", ID: uuid.New(), Version: 2}
	unknown1 := refs.Ref{Module: "people", Type: "payroll_run", ID: uuid.New(), Version: 1}

	var invCalls, finCalls int32
	var invBatchLen, finBatchLen int

	registry := app.NewDescriberRegistry()
	registry.Register("inventory", refs.DescriberFunc(func(_ context.Context, batch []refs.Ref) ([]refs.Summary, error) {
		atomic.AddInt32(&invCalls, 1)
		invBatchLen = len(batch)
		out := make([]refs.Summary, len(batch))
		for i, ref := range batch {
			out[i] = refs.Summary{
				Ref:        ref,
				Accessible: true,
				Label:      "Receive " + ref.ID.String()[:4],
				Status:     "received",
				Path:       "/inventory/movements/" + ref.ID.String(),
			}
		}
		return out, nil
	}))
	registry.Register("finance", refs.DescriberFunc(func(_ context.Context, batch []refs.Ref) ([]refs.Summary, error) {
		atomic.AddInt32(&finCalls, 1)
		finBatchLen = len(batch)
		out := make([]refs.Summary, len(batch))
		for i, ref := range batch {
			if ref == fin2 {
				// Simulate unauthorized summary with accidental leaked fields to verify SanitizeSummary.
				out[i] = refs.Summary{
					Ref:        ref,
					Accessible: false,
					Label:      "",
					Status:     "posted",
					Path:       "/finance/secret",
					Amount:     &refs.Money{AmountMinorUnits: "5000", Currency: "IRR"},
				}
				continue
			}
			out[i] = refs.Summary{
				Ref:        ref,
				Accessible: true,
				Label:      "Bill 123 · Amin Poultry",
				Status:     "posted",
				Path:       "/finance/expenses/" + ref.ID.String(),
				Amount:     &refs.Money{AmountMinorUnits: "250000", Currency: "IRR"},
			}
		}
		return out, nil
	}))

	// Interleaved refs plus a duplicate inv1 -> 6 inputs, 2 unique inventory, 2 unique finance, 1 unregistered.
	input := []refs.Ref{inv1, fin1, inv2, unknown1, inv1, fin2}
	summaries, err := registry.DescribeMany(ctx, input)
	if err != nil {
		t.Fatalf("DescribeMany: %v", err)
	}
	if got := atomic.LoadInt32(&invCalls); got != 1 {
		t.Fatalf("inventory calls = %d, want 1", got)
	}
	if got := atomic.LoadInt32(&finCalls); got != 1 {
		t.Fatalf("finance calls = %d, want 1", got)
	}
	if invBatchLen != 2 || finBatchLen != 2 {
		t.Fatalf("batch lengths = (inv=%d, fin=%d), want (2, 2)", invBatchLen, finBatchLen)
	}
	if len(summaries) != len(input) {
		t.Fatalf("len(summaries) = %d, want %d", len(summaries), len(input))
	}

	if summaries[0].Ref != inv1 || !summaries[0].Accessible {
		t.Fatalf("summaries[0] = %+v", summaries[0])
	}
	if summaries[1].Ref != fin1 || !summaries[1].Accessible || summaries[1].Amount == nil || summaries[1].Amount.AmountMinorUnits != "250000" {
		t.Fatalf("summaries[1] = %+v", summaries[1])
	}
	if summaries[2].Ref != inv2 || !summaries[2].Accessible {
		t.Fatalf("summaries[2] = %+v", summaries[2])
	}
	// Unregistered module fails closed.
	if summaries[3].Ref != unknown1 || summaries[3].Accessible || summaries[3].Amount != nil || summaries[3].Label != refs.GenericRestrictedLabel {
		t.Fatalf("summaries[3] = %+v", summaries[3])
	}
	// Duplicate inv1 preserved at index 4.
	if summaries[4].Ref != inv1 || !summaries[4].Accessible || summaries[4].Label != summaries[0].Label {
		t.Fatalf("summaries[4] = %+v", summaries[4])
	}
	// Unauthorized fin2 sanitized.
	if summaries[5].Ref != fin2 || summaries[5].Accessible || summaries[5].Amount != nil || summaries[5].Path != "" || summaries[5].Status != "" || summaries[5].Label != refs.GenericRestrictedLabel {
		t.Fatalf("summaries[5] = %+v", summaries[5])
	}
}

func TestDescriberRegistryHandlesEmptyInvalidAndErrors(t *testing.T) {
	registry := app.NewDescriberRegistry()
	empty, err := registry.DescribeMany(context.Background(), nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty DescribeMany = (%+v, %v)", empty, err)
	}

	if _, err := registry.DescribeMany(context.Background(), []refs.Ref{{Module: "", Type: "doc", ID: uuid.New()}}); !errors.Is(err, refs.ErrInvalidRef) {
		t.Fatalf("invalid ref error = %v, want ErrInvalidRef", err)
	}

	sentinel := errors.New("store failure")
	registry.Register("finance", refs.DescriberFunc(func(context.Context, []refs.Ref) ([]refs.Summary, error) {
		return nil, sentinel
	}))
	if _, err := registry.DescribeMany(context.Background(), []refs.Ref{{Module: "finance", Type: "document", ID: uuid.New()}}); !errors.Is(err, sentinel) {
		t.Fatalf("module error = %v, want %v", err, sentinel)
	}

	registry.Register("inventory", refs.DescriberFunc(func(context.Context, []refs.Ref) ([]refs.Summary, error) {
		return nil, nil // wrong count
	}))
	if _, err := registry.DescribeMany(context.Background(), []refs.Ref{{Module: "inventory", Type: "receive_batch", ID: uuid.New()}}); err == nil {
		t.Fatal("expected mismatch count error, got nil")
	}
}
