package people

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// NewAdvance is one advance to a staff member, paid from a money account.
type NewAdvance struct {
	PartyID        uuid.UUID
	AmountMinor    int64
	MoneyAccountID uuid.UUID
	Method         string
	PaidAt         time.Time
	Note           *string
}

// AdvanceResult is the advance as recorded.
type AdvanceResult struct {
	EntryID        uuid.UUID
	PaymentID      uuid.UUID
	PartyID        uuid.UUID
	AmountMinor    int64
	MoneyAccountID uuid.UUID
	PaidAt         time.Time
}

// AdvanceSummary is the unsettled advance balance for the employee linked to a party.
type AdvanceSummary struct {
	PartyID        uuid.UUID
	EmployeeID     *string
	Linked         bool
	UnsettledMinor int64
}

// AdvanceSummary returns the total unsettled advance balance owed by the employee
// linked to partyID, in Rial minor units. A party not linked to an employee returns
// Linked=false and UnsettledMinor=0. A negative financing balance clamps to 0.
func (s *Store) AdvanceSummary(ctx context.Context, partyID uuid.UUID) (AdvanceSummary, error) {
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return AdvanceSummary{}, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := s.queries.WithTx(tx)

	rows, err := queries.ListEmployeePartyLinks(ctx, org)
	if err != nil {
		return AdvanceSummary{}, err
	}
	var employeeID *string
	for _, row := range rows {
		if row.PartyID == partyID {
			id := row.EmployeeID
			employeeID = &id
			break
		}
	}
	if employeeID == nil {
		return AdvanceSummary{PartyID: partyID, Linked: false, UnsettledMinor: 0}, nil
	}
	ledger, err := s.advanceLedger()
	if err != nil {
		return AdvanceSummary{}, err
	}
	owed, err := ledger.OpenAdvance(ctx, tx, partyID)
	if err != nil {
		return AdvanceSummary{}, err
	}
	return AdvanceSummary{
		PartyID:        partyID,
		EmployeeID:     employeeID,
		Linked:         true,
		UnsettledMinor: normalizeUnsettledAdvanceMinor(owed),
	}, nil
}

// normalizeUnsettledAdvanceMinor clamps negative financing balances to zero so
// the summary only reports advances owed by the employee.
func normalizeUnsettledAdvanceMinor(owed int64) int64 {
	if owed < 0 {
		return 0
	}
	return owed
}

// RecordAdvance posts an advance to a staff member. It needs the finance ledger and
// a party linked to a People employee; the caller checks the finance permissions and
// the amount limit first. The advance is a financing out entry, so it never counts as
// staff cost.
func (s *Store) RecordAdvance(ctx context.Context, in NewAdvance, actor string) (AdvanceResult, error) {
	ledger, err := s.advanceLedger()
	if err != nil {
		return AdvanceResult{}, err
	}
	if !validateAdvanceMinor(in.AmountMinor) {
		return AdvanceResult{}, ErrAdvanceAmountInvalid
	}
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return AdvanceResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	linked, err := s.queries.WithTx(tx).IsStaffPartyLinked(ctx, sqlcgen.IsStaffPartyLinkedParams{OrgID: org, PartyID: in.PartyID})
	if err != nil {
		return AdvanceResult{}, err
	}
	if !linked {
		return AdvanceResult{}, ErrAdvanceNotStaff
	}
	record, err := ledger.PostAdvance(ctx, tx, AdvancePost{
		PartyID: in.PartyID, AmountMinor: in.AmountMinor, MoneyAccountID: in.MoneyAccountID,
		Method: in.Method, PaidAt: in.PaidAt.UTC(), Note: in.Note, Actor: actor,
	})
	if err != nil {
		return AdvanceResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return AdvanceResult{}, err
	}
	return AdvanceResult{
		EntryID: record.EntryID, PaymentID: record.PaymentID, PartyID: in.PartyID,
		AmountMinor: in.AmountMinor, MoneyAccountID: in.MoneyAccountID, PaidAt: in.PaidAt.UTC(),
	}, nil
}

// SetAdvanceSettlement sets how much of an advance a draft payslip settles on pay. The
// amount is whole Toman, below the net pay and no more than the party owes on its
// current account at save time (checked again when the payslip is paid). Zero removes
// the settlement. The payslip's document amounts do not change.
func (s *Store) SetAdvanceSettlement(ctx context.Context, id uuid.UUID, expected int64, amountMinor int64, actor string) (Payslip, error) {
	ledger, err := s.advanceLedger()
	if err != nil {
		return Payslip{}, err
	}
	if amountMinor < 0 || (amountMinor > 0 && !validateAdvanceMinor(amountMinor)) {
		return Payslip{}, ErrAdvanceSettlementInvalid
	}
	return s.changePayslip(ctx, id, expected, actor, func(queries *sqlcgen.Queries, org uuid.UUID, current Payslip) (payslipChange, error) {
		if current.Status != PayslipDraft {
			return payslipChange{}, ErrPayslipNotDraft
		}
		if amountMinor >= current.NetMinor && amountMinor > 0 {
			return payslipChange{}, ErrAdvanceSettlementInvalid
		}
		return payslipChange{
			action:  "advance_set",
			next:    current,
			details: map[string]any{"amount_minor_units": formatMinor(amountMinor)},
			write: func(tx *sql.Tx) error {
				if amountMinor == 0 {
					_, err := queries.DeleteAdvanceSettlement(ctx, sqlcgen.DeleteAdvanceSettlementParams{OrgID: org, PayslipID: current.ID})
					return err
				}
				owed, err := ledger.OpenAdvance(ctx, tx, current.PartyID)
				if err != nil {
					return err
				}
				if amountMinor > owed {
					return ErrAdvanceSettlementExceedsOpen
				}
				return queries.UpsertAdvanceSettlement(ctx, sqlcgen.UpsertAdvanceSettlementParams{
					OrgID: org, PayslipID: current.ID, PartyID: current.PartyID,
					AmountMinorUnits: amountMinor, RecordedBySubject: actor,
				})
			},
		}, nil
	})
}

// AdvanceSettlementMinor returns the advance settlement a payslip carries, in Rial
// minor units; zero when it has none.
func (s *Store) AdvanceSettlementMinor(ctx context.Context, id uuid.UUID) (int64, error) {
	org := tenancy.MustOrg(ctx)
	row, err := s.queries.GetAdvanceSettlement(ctx, sqlcgen.GetAdvanceSettlementParams{OrgID: org, PayslipID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return row.AmountMinorUnits, nil
}

// advanceSettlementTx reads a payslip's settlement under the row lock the caller holds.
// It returns the amount (zero when none) and the posted rows, if the payslip was paid.
func advanceSettlementTx(ctx context.Context, queries *sqlcgen.Queries, org, payslipID uuid.UUID) (int64, *AdvanceSettlementRecord, error) {
	row, err := queries.GetAdvanceSettlement(ctx, sqlcgen.GetAdvanceSettlementParams{OrgID: org, PayslipID: payslipID})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil, nil
	}
	if err != nil {
		return 0, nil, err
	}
	if !row.RepaymentEntryID.Valid {
		return row.AmountMinorUnits, nil, nil
	}
	return row.AmountMinorUnits, &AdvanceSettlementRecord{
		RepaymentEntryID:   row.RepaymentEntryID.UUID,
		RepaymentPaymentID: row.RepaymentPaymentID.UUID,
		OffsetPaymentID:    row.OffsetPaymentID.UUID,
	}, nil
}
