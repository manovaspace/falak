package expenses

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type stubAccountMovementReader struct {
	opening   int64
	movements []AccountMovement
	err       error
}

func (s stubAccountMovementReader) ListAccountMovements(_ context.Context, _ uuid.UUID) (int64, []AccountMovement, error) {
	return s.opening, s.movements, s.err
}

func TestDeriveBalance(t *testing.T) {
	tests := []struct {
		name      string
		opening   int64
		movements []AccountMovement
		want      int64
	}{
		{
			name:    "opening only with no movements",
			opening: 500_000,
			want:    500_000,
		},
		{
			name:    "full formula: opening + in + incoming_transfer + adjustment - out - outgoing_transfer - active_payments",
			opening: 1_000_000,
			movements: []AccountMovement{
				{Kind: MovementIn, AmountMinor: 250_000},
				{Kind: MovementIncomingTransfer, AmountMinor: 150_000},
				{Kind: MovementAdjustment, AmountMinor: 50_000},
				{Kind: MovementAdjustment, AmountMinor: -20_000},
				{Kind: MovementOut, AmountMinor: 300_000},
				{Kind: MovementOutgoingTransfer, AmountMinor: 100_000},
				{Kind: MovementActivePayment, AmountMinor: 80_000},
			},
			// 1_000_000 + 250_000 + 150_000 + 50_000 - 20_000 - 300_000 - 100_000 - 80_000 = 950_000
			want: 950_000,
		},
		{
			name:    "excludes drafts across all movement kinds",
			opening: 100_000,
			movements: []AccountMovement{
				{Kind: MovementIn, AmountMinor: 40_000},
				{Kind: MovementIn, AmountMinor: 99_000, IsDraft: true},
				{Kind: MovementIncomingTransfer, AmountMinor: 50_000, IsDraft: true},
				{Kind: MovementAdjustment, AmountMinor: 10_000, IsDraft: true},
				{Kind: MovementOut, AmountMinor: 15_000},
				{Kind: MovementOut, AmountMinor: 75_000, IsDraft: true},
				{Kind: MovementOutgoingTransfer, AmountMinor: 60_000, IsDraft: true},
				{Kind: MovementActivePayment, AmountMinor: 25_000, IsDraft: true},
			},
			want: 125_000,
		},
		{
			name:    "excludes voids across all movement kinds",
			opening: 200_000,
			movements: []AccountMovement{
				{Kind: MovementIn, AmountMinor: 30_000},
				{Kind: MovementIn, AmountMinor: 80_000, IsVoid: true},
				{Kind: MovementIncomingTransfer, AmountMinor: 40_000, IsVoid: true},
				{Kind: MovementAdjustment, AmountMinor: -20_000, IsVoid: true},
				{Kind: MovementOut, AmountMinor: 10_000},
				{Kind: MovementOut, AmountMinor: 50_000, IsVoid: true},
				{Kind: MovementOutgoingTransfer, AmountMinor: 30_000, IsVoid: true},
				{Kind: MovementActivePayment, AmountMinor: 5_000},
				{Kind: MovementActivePayment, AmountMinor: 90_000, IsVoid: true},
			},
			want: 215_000,
		},
		{
			name:    "excludes uncleared cheques",
			opening: 500_000,
			movements: []AccountMovement{
				{Kind: MovementIn, AmountMinor: 100_000},
				{Kind: MovementIn, AmountMinor: 300_000, UnclearedCheque: true},
				{Kind: MovementActivePayment, AmountMinor: 50_000},
				{Kind: MovementActivePayment, AmountMinor: 200_000, UnclearedCheque: true},
				{Kind: MovementOut, AmountMinor: 120_000, UnclearedCheque: true},
			},
			want: 550_000,
		},
		{
			name:    "negative balance allowed when outflows exceed inflows",
			opening: 50_000,
			movements: []AccountMovement{
				{Kind: MovementOut, AmountMinor: 120_000},
			},
			want: -70_000,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := DeriveBalance(tc.opening, tc.movements); got != tc.want {
				t.Fatalf("DeriveBalance(%d, %+v) = %d, want %d", tc.opening, tc.movements, got, tc.want)
			}
		})
	}
}

func TestDeriveAccountBalanceFromReader(t *testing.T) {
	ctx := context.Background()
	accountID := uuid.New()

	bal, err := DeriveAccountBalance(ctx, nil, accountID)
	if err != nil || bal != 0 {
		t.Fatalf("nil reader = (%d, %v), want (0, nil)", bal, err)
	}

	reader := stubAccountMovementReader{
		opening: 100_000,
		movements: []AccountMovement{
			{Kind: MovementIn, AmountMinor: 50_000},
			{Kind: MovementActivePayment, AmountMinor: 20_000},
			{Kind: MovementOut, AmountMinor: 99_000, UnclearedCheque: true},
		},
	}
	bal, err = DeriveAccountBalance(ctx, reader, accountID)
	if err != nil || bal != 130_000 {
		t.Fatalf("stub reader = (%d, %v), want (130000, nil)", bal, err)
	}

	wantErr := errors.New("boom")
	_, err = DeriveAccountBalance(ctx, stubAccountMovementReader{err: wantErr}, accountID)
	if !errors.Is(err, wantErr) {
		t.Fatalf("reader error = %v, want %v", err, wantErr)
	}
}
