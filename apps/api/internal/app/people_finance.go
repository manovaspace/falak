package app

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/people"
)

// peopleFinanceLedger adapts the finance payroll ledger to the People port
// (ADR-052). People never names expenses tables; it reaches them only here, inside
// its own transaction.
type peopleFinanceLedger struct {
	ledger *expenses.PayslipLedger
}

// NewPeopleFinanceLedger returns the People finance port over the finance store.
func NewPeopleFinanceLedger(store *expenses.PostgresStore) people.FinanceLedger {
	return peopleFinanceLedger{ledger: expenses.NewPayslipLedger(store)}
}

func (p peopleFinanceLedger) PostEntry(ctx context.Context, tx *sql.Tx, in people.PayslipEntryPost) (uuid.UUID, error) {
	id, err := p.ledger.PostEntryTx(ctx, tx, expenses.PayslipEntry{
		PayslipID: in.PayslipID, PartyID: in.PartyID, Period: in.Period, OccurredAt: in.OccurredAt,
		EarningsMinor: in.EarningsMinor, Version: in.Version, Actor: in.Actor,
	})
	return id, mapPayrollFinanceError(err)
}

func (p peopleFinanceLedger) PayEntry(ctx context.Context, tx *sql.Tx, in people.PayslipPaymentPost) (uuid.UUID, error) {
	id, err := p.ledger.PayTx(ctx, tx, expenses.PayslipPayment{
		PayslipID: in.PayslipID, EntryID: in.EntryID, PartyID: in.PartyID, MoneyAccountID: in.MoneyAccountID,
		AmountMinor: in.AmountMinor, Method: in.Method, PaidAt: in.PaidAt, Actor: in.Actor,
	})
	return id, mapPayrollFinanceError(err)
}

func (p peopleFinanceLedger) VoidEntry(ctx context.Context, tx *sql.Tx, entryID uuid.UUID, actor, reason string) (func(), error) {
	afterCommit, err := p.ledger.VoidEntryTx(ctx, tx, entryID, actor, reason)
	return afterCommit, mapPayrollFinanceError(err)
}

func (p peopleFinanceLedger) VoidPayment(ctx context.Context, tx *sql.Tx, paymentID uuid.UUID, actor, reason string) error {
	return mapPayrollFinanceError(p.ledger.VoidPaymentTx(ctx, tx, paymentID, actor, reason))
}

// PostAdvance writes a staff advance inside the People transaction (#546).
func (p peopleFinanceLedger) PostAdvance(ctx context.Context, tx *sql.Tx, in people.AdvancePost) (people.AdvanceRecord, error) {
	rec, err := p.ledger.PostAdvanceTx(ctx, tx, expenses.AdvancePayment{
		PartyID: in.PartyID, AmountMinor: in.AmountMinor, MoneyAccountID: in.MoneyAccountID,
		Method: in.Method, PaidAt: in.PaidAt, Note: in.Note, Actor: in.Actor,
	})
	if err != nil {
		return people.AdvanceRecord{}, mapPayrollFinanceError(err)
	}
	return people.AdvanceRecord{EntryID: rec.EntryID, PaymentID: rec.PaymentID}, nil
}

// OpenAdvance returns what the party owes through financing, locked for tx (#546).
func (p peopleFinanceLedger) OpenAdvance(ctx context.Context, tx *sql.Tx, partyID uuid.UUID) (int64, error) {
	owed, err := p.ledger.OpenAdvanceTx(ctx, tx, partyID)
	return owed, mapPayrollFinanceError(err)
}

// SettleAdvance posts a payslip's advance settlement inside the People transaction (#546).
func (p peopleFinanceLedger) SettleAdvance(ctx context.Context, tx *sql.Tx, in people.AdvanceSettlementPost) (people.AdvanceSettlementRecord, error) {
	rec, err := p.ledger.SettleAdvanceTx(ctx, tx, expenses.AdvanceSettlement{
		PartyID: in.PartyID, SalaryEntryID: in.SalaryEntryID, Period: in.Period,
		AmountMinor: in.AmountMinor, PaidAt: in.PaidAt, Actor: in.Actor,
	})
	if err != nil {
		return people.AdvanceSettlementRecord{}, mapPayrollFinanceError(err)
	}
	return people.AdvanceSettlementRecord{
		RepaymentEntryID: rec.RepaymentEntryID, RepaymentPaymentID: rec.RepaymentPaymentID, OffsetPaymentID: rec.OffsetPaymentID,
	}, nil
}

// VoidAdvanceSettlement reverses a settlement inside the People transaction (#546).
func (p peopleFinanceLedger) VoidAdvanceSettlement(ctx context.Context, tx *sql.Tx, rec people.AdvanceSettlementRecord, actor, reason string) error {
	return mapPayrollFinanceError(p.ledger.VoidAdvanceSettlementTx(ctx, tx, expenses.AdvanceSettlementRecord{
		RepaymentEntryID: rec.RepaymentEntryID, RepaymentPaymentID: rec.RepaymentPaymentID, OffsetPaymentID: rec.OffsetPaymentID,
	}, actor, reason))
}

// mapPayrollFinanceError turns the finance refusals a payslip can meet into the
// People errors the handler maps to HTTP.
func mapPayrollFinanceError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, expenses.ErrPayrollCategoryMissing):
		return people.ErrPayrollCategoryMissing
	case errors.Is(err, expenses.ErrExpenseHasActivePayments):
		return people.ErrPayslipEntryHasPayments
	case errors.Is(err, expenses.ErrAllocationExceedsEntryRemaining):
		return people.ErrPayslipNetNotPayable
	case errors.Is(err, expenses.ErrPaymentAlreadyVoided):
		return people.ErrPayslipPaymentAlreadyVoided
	case errors.Is(err, expenses.ErrAdvanceCategoryMissing):
		return people.ErrAdvanceCategoryMissing
	case errors.Is(err, expenses.ErrPeriodClosed):
		return people.ErrPayslipPeriodClosed
	default:
		return err
	}
}
