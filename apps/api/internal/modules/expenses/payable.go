package expenses

import (
	"context"
	"database/sql"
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
		factor := big.NewRat(1, 1)
		if line.conversionFactor != "" {
			f, fErr := parseDecimal(line.conversionFactor)
			if fErr != nil || f.Sign() <= 0 {
				return 0, fmt.Errorf("expenses: conversion factor: %q", line.conversionFactor)
			}
			factor = f
		}
		expected := new(big.Rat).Mul(billed, factor)
		if received.Cmp(expected) >= 0 {
			continue
		}
		shortfall := new(big.Rat).Sub(expected, received)
		pricePerStock := new(big.Rat).Quo(price, factor)
		total.Add(total, shortfall.Mul(shortfall, pricePerStock))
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
	if err := s.applyPayableReductionTx(ctx, tx, orgID, expenseID, reduction); err != nil {
		return err
	}
	return tx.Commit()
}

// ledgerActionPayableReduction is the LedgerRepostEvent action of a change to the received
// shortfall of a bill (manovaspace/falak#693). Only this action re-posts through the seam;
// every other action is journaled by its write path.
const ledgerActionPayableReduction = "payable_reduction"

// applyPayableReductionTx stores a new received shortfall of one bill in the caller's
// transaction and, when it moved, re-posts the bill's journal entry through the ledger
// reposter. The bill row is locked first, so the journal state read before the change is
// the state the change starts from. The generation moves only when a reposter will re-post,
// so the journal key never follows a posting that was not re-posted.
func (s *PostgresStore) applyPayableReductionTx(ctx context.Context, tx *sql.Tx, orgID, expenseID uuid.UUID, reduction int64) error {
	q := sqlcgen.New(tx)
	if _, err := q.LockExpenseForPayable(ctx, sqlcgen.LockExpenseForPayableParams{OrgID: orgID, ID: expenseID}); err != nil {
		return fmt.Errorf("expenses: lock bill for payable: %w", err)
	}
	before, err := loadLedgerBefore(ctx, tx, orgID, expenseID)
	if err != nil {
		return err
	}
	var generationStep int32
	if s.reposter != nil {
		generationStep = 1
	}
	changed, err := q.SetPayableReduction(ctx, sqlcgen.SetPayableReductionParams{
		OrgID:                      orgID,
		ID:                         expenseID,
		PayableReductionMinorUnits: reduction,
		GenerationStep:             generationStep,
	})
	if err != nil {
		return err
	}
	if changed == 0 {
		return nil
	}
	return s.repostTx(ctx, tx, LedgerRepostEvent{
		OrgID:         orgID,
		ExpenseID:     expenseID,
		Action:        ledgerActionPayableReduction,
		journalBefore: &before,
	})
}
