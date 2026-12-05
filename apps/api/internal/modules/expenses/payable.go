package expenses

import (
	"context"
	"fmt"
	"math/big"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// payableReduction returns the Rial amount that a received shortfall removes from what a
// bill owes (#674, money design section 15, ADR-084). A bill line whose receives are known
// and whose received quantity is below the billed quantity owes the supplier only the
// received quantity times the bill unit price, so the shortfall times that price comes off
// the payable. The bill total is not changed. A line with a pending or failed receive, or
// with no receive at all, contributes nothing, and neither does a bill that is not posted.
// The sum is rounded half up to a whole Rial.
func payableReduction(lines []billLineSnapshot) (int64, error) {
	total := new(big.Rat)
	for _, line := range lines {
		if line.recordStatus != "posted" {
			return 0, nil
		}
		if line.allocOpen > 0 || (line.allocCount == 0 && line.linkCount == 0) {
			continue
		}
		billed, err := parseDecimal(line.billed)
		if err != nil {
			return 0, fmt.Errorf("expenses: billed quantity: %w", err)
		}
		received, err := parseDecimal(line.received)
		if err != nil {
			return 0, fmt.Errorf("expenses: received quantity: %w", err)
		}
		price, err := parseDecimal(line.billPrice)
		if err != nil {
			return 0, fmt.Errorf("expenses: bill unit price: %w", err)
		}
		if received.Cmp(billed) >= 0 {
			continue
		}
		shortfall := new(big.Rat).Sub(billed, received)
		total.Add(total, shortfall.Mul(shortfall, price))
	}
	return roundHalfUpRial(total), nil
}

// parseDecimal reads a decimal string exactly. An empty string is zero, because a line
// without a receive reads as an empty received total.
func parseDecimal(value string) (*big.Rat, error) {
	if value == "" {
		return new(big.Rat), nil
	}
	r, ok := new(big.Rat).SetString(value)
	if !ok {
		return nil, fmt.Errorf("not a decimal: %q", value)
	}
	return r, nil
}

// roundHalfUpRial rounds a non-negative rational to the nearest whole Rial, halves up.
func roundHalfUpRial(value *big.Rat) int64 {
	num := new(big.Int).Mul(value.Num(), big.NewInt(2))
	num.Add(num, value.Denom())
	den := new(big.Int).Mul(value.Denom(), big.NewInt(2))
	return new(big.Int).Quo(num, den).Int64()
}

// refreshPayableReduction recomputes the received shortfall of one bill from its current
// lines and receives, and stores it when the value moved. Only the reduction changes: the
// bill total, its lines and its payments stay as they are.
func (s *PostgresStore) refreshPayableReduction(ctx context.Context, orgID, expenseID uuid.UUID) error {
	lineIDs, err := s.billLineIDs(ctx, orgID, expenseID)
	if err != nil {
		return err
	}
	lines := make([]billLineSnapshot, 0, len(lineIDs))
	for _, lineID := range lineIDs {
		snap, ok, err := s.loadBillLineSnapshot(ctx, orgID, expenseID, lineID)
		if err != nil {
			return err
		}
		if ok {
			lines = append(lines, snap)
		}
	}
	reduction, err := payableReduction(lines)
	if err != nil {
		return err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := sqlcgen.New(tx).SetPayableReduction(ctx, sqlcgen.SetPayableReductionParams{
		OrgID:                      orgID,
		ID:                         expenseID,
		PayableReductionMinorUnits: reduction,
	}); err != nil {
		return err
	}
	return tx.Commit()
}
