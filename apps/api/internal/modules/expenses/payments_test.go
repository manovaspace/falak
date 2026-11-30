package expenses

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPaymentSpreading(t *testing.T) {
	mustDate := func(y int, m time.Month, d int) *time.Time {
		dt := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
		return &dt
	}
	tehran := time.FixedZone("Asia/Tehran", 3*3600+30*60)

	id1 := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	id2 := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	id3 := uuid.MustParse("00000000-0000-0000-0000-000000000003")

	t.Run("oldest due_on first across three bills of one counterparty", func(t *testing.T) {
		open := []OpenEntry{
			{ID: id3, DueOn: mustDate(2026, 11, 20), OccurredAt: time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC), RemainingMinor: 300_000},
			{ID: id1, DueOn: mustDate(2026, 11, 5), OccurredAt: time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC), RemainingMinor: 200_000},
			{ID: id2, DueOn: mustDate(2026, 11, 10), OccurredAt: time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC), RemainingMinor: 400_000},
		}
		allocs, unallocated := SpreadPayment(900_000, open)
		if unallocated != 0 {
			t.Fatalf("unallocated = %d, want 0", unallocated)
		}
		if len(allocs) != 3 {
			t.Fatalf("allocations len = %d, want 3", len(allocs))
		}
		want := []Allocation{
			{EntryID: id1, AmountMinor: 200_000},
			{EntryID: id2, AmountMinor: 400_000},
			{EntryID: id3, AmountMinor: 300_000},
		}
		for i := range want {
			if allocs[i] != want[i] {
				t.Fatalf("allocs[%d] = %+v, want %+v", i, allocs[i], want[i])
			}
		}
	})

	t.Run("partial last bill", func(t *testing.T) {
		open := []OpenEntry{
			{ID: id1, DueOn: mustDate(2026, 11, 5), OccurredAt: time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC), RemainingMinor: 200_000},
			{ID: id2, DueOn: mustDate(2026, 11, 10), OccurredAt: time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC), RemainingMinor: 400_000},
			{ID: id3, DueOn: mustDate(2026, 11, 20), OccurredAt: time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC), RemainingMinor: 300_000},
		}
		allocs, unallocated := SpreadPayment(350_000, open)
		if unallocated != 0 {
			t.Fatalf("unallocated = %d, want 0", unallocated)
		}
		if len(allocs) != 2 {
			t.Fatalf("allocations len = %d, want 2", len(allocs))
		}
		if allocs[0] != (Allocation{EntryID: id1, AmountMinor: 200_000}) {
			t.Fatalf("allocs[0] = %+v", allocs[0])
		}
		if allocs[1] != (Allocation{EntryID: id2, AmountMinor: 150_000}) {
			t.Fatalf("allocs[1] = %+v", allocs[1])
		}
	})

	t.Run("excess kept as unallocated prepayment", func(t *testing.T) {
		open := []OpenEntry{
			{ID: id1, DueOn: mustDate(2026, 11, 5), OccurredAt: time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC), RemainingMinor: 200_000},
			{ID: id2, DueOn: mustDate(2026, 11, 10), OccurredAt: time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC), RemainingMinor: 300_000},
		}
		allocs, unallocated := SpreadPayment(750_000, open)
		if unallocated != 250_000 {
			t.Fatalf("unallocated = %d, want 250000", unallocated)
		}
		if len(allocs) != 2 || allocs[0].AmountMinor != 200_000 || allocs[1].AmountMinor != 300_000 {
			t.Fatalf("allocations = %+v", allocs)
		}
	})

	t.Run("null due_on falls back to occurred_at Tehran date and breaks ties by occurred_at then id", func(t *testing.T) {
		// 2026-11-09 21:00 UTC is 2026-11-10 00:30 Asia/Tehran -> due date 2026-11-10.
		lateNightTehran := time.Date(2026, 11, 9, 21, 0, 0, 0, time.UTC)
		// 2026-11-09 10:00 Tehran -> due date 2026-11-09.
		earlierTehran := time.Date(2026, 11, 9, 10, 0, 0, 0, tehran).UTC()
		open := []OpenEntry{
			// Explicit due_on 2026-11-10, occurred_at later than id1.
			{ID: id3, DueOn: mustDate(2026, 11, 10), OccurredAt: lateNightTehran.Add(time.Hour), RemainingMinor: 100_000},
			// Null due_on, Tehran date 2026-11-10, earlier occurred_at -> comes before id3.
			{ID: id2, DueOn: nil, OccurredAt: lateNightTehran, RemainingMinor: 100_000},
			// Null due_on, Tehran date 2026-11-09 -> comes first.
			{ID: id1, DueOn: nil, OccurredAt: earlierTehran, RemainingMinor: 100_000},
		}
		allocs, unallocated := SpreadPayment(250_000, open)
		if unallocated != 0 {
			t.Fatalf("unallocated = %d, want 0", unallocated)
		}
		if len(allocs) != 3 {
			t.Fatalf("allocations len = %d, want 3", len(allocs))
		}
		if allocs[0].EntryID != id1 || allocs[1].EntryID != id2 || allocs[2].EntryID != id3 {
			t.Fatalf("order = [%s, %s, %s], want [%s, %s, %s]",
				allocs[0].EntryID, allocs[1].EntryID, allocs[2].EntryID, id1, id2, id3)
		}
		if allocs[2].AmountMinor != 50_000 {
			t.Fatalf("last bill allocated = %d, want 50000", allocs[2].AmountMinor)
		}
	})

	t.Run("cross-counterparty allocation rejected", func(t *testing.T) {
		supplierA := uuid.New()
		supplierB := uuid.New()
		err := ValidateAllocations(
			PaymentRuleTarget{
				Direction:           EntryTypeOut,
				CounterpartyPartyID: &supplierA,
				UnallocatedMinor:    500_000,
			},
			[]Allocation{{EntryID: id1, AmountMinor: 200_000}},
			map[uuid.UUID]AllocationEntryTarget{
				id1: {
					ID:                  id1,
					Type:                EntryTypeOut,
					RecordStatus:        "posted",
					CounterpartyPartyID: &supplierB,
					RemainingMinor:      500_000,
				},
			},
		)
		if !errors.Is(err, ErrAllocationCounterpartyMismatch) {
			t.Fatalf("ValidateAllocations error = %v, want ErrAllocationCounterpartyMismatch", err)
		}
	})

	t.Run("later bill consumes earlier prepayment", func(t *testing.T) {
		supplierA := uuid.New()
		// Step 1: payment of 500_000 allocated 300_000 to bill 1, leaving 200_000 unallocated prepayment.
		initialAllocs, unallocated := SpreadPayment(500_000, []OpenEntry{
			{ID: id1, DueOn: mustDate(2026, 11, 1), OccurredAt: time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC), RemainingMinor: 300_000},
		})
		if unallocated != 200_000 || len(initialAllocs) != 1 || initialAllocs[0].AmountMinor != 300_000 {
			t.Fatalf("initial spread = (%+v, %d)", initialAllocs, unallocated)
		}
		// Step 2: a later bill 2 arrives with 450_000 remaining; spreading the unallocated 200_000 allocates 200_000 to bill 2.
		consumeAllocs, rest := SpreadPayment(unallocated, []OpenEntry{
			{ID: id2, DueOn: mustDate(2026, 11, 12), OccurredAt: time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC), RemainingMinor: 450_000},
		})
		if rest != 0 || len(consumeAllocs) != 1 || consumeAllocs[0] != (Allocation{EntryID: id2, AmountMinor: 200_000}) {
			t.Fatalf("consume spread = (%+v, %d)", consumeAllocs, rest)
		}
		if err := ValidateAllocations(
			PaymentRuleTarget{
				Direction:           EntryTypeOut,
				CounterpartyPartyID: &supplierA,
				UnallocatedMinor:    unallocated,
				ExistingEntryIDs:    map[uuid.UUID]struct{}{id1: {}},
			},
			consumeAllocs,
			map[uuid.UUID]AllocationEntryTarget{
				id2: {
					ID:                  id2,
					Type:                EntryTypeOut,
					RecordStatus:        "posted",
					CounterpartyPartyID: &supplierA,
					RemainingMinor:      450_000,
				},
			},
		); err != nil {
			t.Fatalf("ValidateAllocations for prepayment consumption failed: %v", err)
		}
	})
}

func TestValidateAllocationsRules(t *testing.T) {
	supplier := uuid.New()
	id1 := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	id2 := uuid.MustParse("00000000-0000-0000-0000-000000000002")

	baseEntries := map[uuid.UUID]AllocationEntryTarget{
		id1: {ID: id1, Type: EntryTypeOut, RecordStatus: "posted", CounterpartyPartyID: &supplier, RemainingMinor: 500_000},
		id2: {ID: id2, Type: EntryTypeOut, RecordStatus: "posted", CounterpartyPartyID: &supplier, RemainingMinor: 500_000},
	}

	tests := []struct {
		name    string
		payment PaymentRuleTarget
		allocs  []Allocation
		entries map[uuid.UUID]AllocationEntryTarget
		wantErr error
	}{
		{
			name:    "non-positive allocation amount",
			payment: PaymentRuleTarget{Direction: EntryTypeOut, CounterpartyPartyID: &supplier, UnallocatedMinor: 500_000},
			allocs:  []Allocation{{EntryID: id1, AmountMinor: 0}},
			entries: baseEntries,
			wantErr: ErrAllocationAmountInvalid,
		},
		{
			name:    "duplicate entry in request",
			payment: PaymentRuleTarget{Direction: EntryTypeOut, CounterpartyPartyID: &supplier, UnallocatedMinor: 500_000},
			allocs:  []Allocation{{EntryID: id1, AmountMinor: 100_000}, {EntryID: id1, AmountMinor: 100_000}},
			entries: baseEntries,
			wantErr: ErrAllocationDuplicateEntry,
		},
		{
			name:    "entry already allocated on payment",
			payment: PaymentRuleTarget{Direction: EntryTypeOut, CounterpartyPartyID: &supplier, UnallocatedMinor: 500_000, ExistingEntryIDs: map[uuid.UUID]struct{}{id1: {}}},
			allocs:  []Allocation{{EntryID: id1, AmountMinor: 100_000}},
			entries: baseEntries,
			wantErr: ErrAllocationDuplicateEntry,
		},
		{
			name:    "missing entry",
			payment: PaymentRuleTarget{Direction: EntryTypeOut, CounterpartyPartyID: &supplier, UnallocatedMinor: 500_000},
			allocs:  []Allocation{{EntryID: uuid.New(), AmountMinor: 100_000}},
			entries: baseEntries,
			wantErr: ErrAllocationEntryNotFound,
		},
		{
			name:    "draft entry rejected",
			payment: PaymentRuleTarget{Direction: EntryTypeOut, CounterpartyPartyID: &supplier, UnallocatedMinor: 500_000},
			allocs:  []Allocation{{EntryID: id1, AmountMinor: 100_000}},
			entries: map[uuid.UUID]AllocationEntryTarget{id1: {ID: id1, Type: EntryTypeOut, RecordStatus: "draft", CounterpartyPartyID: &supplier, RemainingMinor: 500_000}},
			wantErr: ErrAllocationEntryNotPosted,
		},
		{
			name:    "void entry rejected",
			payment: PaymentRuleTarget{Direction: EntryTypeOut, CounterpartyPartyID: &supplier, UnallocatedMinor: 500_000},
			allocs:  []Allocation{{EntryID: id1, AmountMinor: 100_000}},
			entries: map[uuid.UUID]AllocationEntryTarget{id1: {ID: id1, Type: EntryTypeOut, RecordStatus: "void", CounterpartyPartyID: &supplier, RemainingMinor: 500_000}},
			wantErr: ErrAllocationEntryNotPosted,
		},
		{
			name:    "direction mismatch rejected",
			payment: PaymentRuleTarget{Direction: EntryTypeIn, CounterpartyPartyID: &supplier, UnallocatedMinor: 500_000},
			allocs:  []Allocation{{EntryID: id1, AmountMinor: 100_000}},
			entries: baseEntries,
			wantErr: ErrAllocationDirectionMismatch,
		},
		{
			name:    "exceeds entry remaining",
			payment: PaymentRuleTarget{Direction: EntryTypeOut, CounterpartyPartyID: &supplier, UnallocatedMinor: 900_000},
			allocs:  []Allocation{{EntryID: id1, AmountMinor: 600_000}},
			entries: baseEntries,
			wantErr: ErrAllocationExceedsEntryRemaining,
		},
		{
			name:    "sum exceeds payment unallocated",
			payment: PaymentRuleTarget{Direction: EntryTypeOut, CounterpartyPartyID: &supplier, UnallocatedMinor: 400_000},
			allocs:  []Allocation{{EntryID: id1, AmountMinor: 250_000}, {EntryID: id2, AmountMinor: 200_000}},
			entries: baseEntries,
			wantErr: ErrAllocationExceedsPaymentAmount,
		},
		{
			name:    "no counterparty cannot leave unallocated prepayment",
			payment: PaymentRuleTarget{Direction: EntryTypeOut, CounterpartyPartyID: nil, UnallocatedMinor: 500_000},
			allocs:  []Allocation{{EntryID: id1, AmountMinor: 300_000}},
			entries: map[uuid.UUID]AllocationEntryTarget{id1: {ID: id1, Type: EntryTypeOut, RecordStatus: "posted", CounterpartyPartyID: nil, RemainingMinor: 500_000}},
			wantErr: ErrPrepaymentRequiresCounterparty,
		},
		{
			name:    "both null counterparties count as same when fully allocated",
			payment: PaymentRuleTarget{Direction: EntryTypeOut, CounterpartyPartyID: nil, UnallocatedMinor: 500_000},
			allocs:  []Allocation{{EntryID: id1, AmountMinor: 500_000}},
			entries: map[uuid.UUID]AllocationEntryTarget{id1: {ID: id1, Type: EntryTypeOut, RecordStatus: "posted", CounterpartyPartyID: nil, RemainingMinor: 500_000}},
			wantErr: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateAllocations(tc.payment, tc.allocs, tc.entries)
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("ValidateAllocations() error = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateAllocations() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
