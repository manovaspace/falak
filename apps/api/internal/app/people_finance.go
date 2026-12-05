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
	case errors.Is(err, expenses.ErrPeriodClosed):
		return people.ErrPayslipPeriodClosed
	default:
		return err
	}
}
