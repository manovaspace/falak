package people

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

// AdvanceLedger is the finance side of staff advances (money design sections 3 and
// 7). The composition root implements it over the finance module, inside the
// transaction the caller holds. It is a separate interface so the payslip ledger
// keeps its shape; a FinanceLedger that also implements AdvanceLedger gets advances.
type AdvanceLedger interface {
	// PostAdvance writes an advance inside tx: a financing out entry and the payment
	// from the money account that hands the cash over.
	PostAdvance(ctx context.Context, tx *sql.Tx, in AdvancePost) (AdvanceRecord, error)
	// OpenAdvance returns what the party owes the business through financing, in
	// Rial minor units, and locks that balance for tx.
	OpenAdvance(ctx context.Context, tx *sql.Tx, partyID uuid.UUID) (int64, error)
	// SettleAdvance posts a payslip's settlement inside tx: a financing in entry with a
	// non-cash payment, and a non-cash payment against the salary entry.
	SettleAdvance(ctx context.Context, tx *sql.Tx, in AdvanceSettlementPost) (AdvanceSettlementRecord, error)
	// VoidAdvanceSettlement reverses a settlement inside tx.
	VoidAdvanceSettlement(ctx context.Context, tx *sql.Tx, rec AdvanceSettlementRecord, actor, reason string) error
}

// AdvancePost is what an advance writes.
type AdvancePost struct {
	PartyID        uuid.UUID
	AmountMinor    int64
	MoneyAccountID uuid.UUID
	Method         string
	PaidAt         time.Time
	Note           *string
	Actor          string
}

// AdvanceRecord names the rows an advance wrote.
type AdvanceRecord struct {
	EntryID   uuid.UUID
	PaymentID uuid.UUID
}

// AdvanceSettlementPost is what a payslip's pay settles against the party's advance.
type AdvanceSettlementPost struct {
	PartyID       uuid.UUID
	SalaryEntryID uuid.UUID
	Period        string
	AmountMinor   int64
	PaidAt        time.Time
	Actor         string
}

// AdvanceSettlementRecord names the rows a settlement wrote, so a payment reversal
// can void them.
type AdvanceSettlementRecord struct {
	RepaymentEntryID   uuid.UUID
	RepaymentPaymentID uuid.UUID
	OffsetPaymentID    uuid.UUID
}

// Advance errors. The finance adapter maps the finance refusals onto these.
var (
	// ErrAdvanceAmountInvalid means an advance is not a positive whole Toman amount.
	ErrAdvanceAmountInvalid = errors.New("advance amount must be a positive whole Toman amount")
	// ErrAdvanceFractionalToman means an advance or settlement amount is not a whole Toman.
	ErrAdvanceFractionalToman = errors.New("amount must be a whole Toman (a multiple of 10 Rial minor units)")
	// ErrAdvanceNotStaff means the advance party is not linked to a People employee.
	ErrAdvanceNotStaff = errors.New("advance party is not a staff member")
	// ErrAdvanceCategoryMissing means no active staff advance category with nature financing.
	ErrAdvanceCategoryMissing = errors.New("no active staff advance category with nature financing")
	// ErrAdvanceSettlementInvalid means a settlement is negative, not whole Toman, or not below the net pay.
	ErrAdvanceSettlementInvalid = errors.New("advance settlement must be whole Toman and below the net pay")
	// ErrAdvanceSettlementExceedsOpen means a settlement is more than the party owes on its current account.
	ErrAdvanceSettlementExceedsOpen = errors.New("advance settlement is more than the party owes on its current account")
)

// advanceLedger returns the advance side of the finance ledger or ErrFinanceUnavailable.
func (s *Store) advanceLedger() (AdvanceLedger, error) {
	ledger, err := s.financeLedger()
	if err != nil {
		return nil, err
	}
	advances, ok := ledger.(AdvanceLedger)
	if !ok {
		return nil, ErrFinanceUnavailable
	}
	return advances, nil
}

// validateAdvanceMinor reports whether a minor-unit amount is a positive whole Toman.
func validateAdvanceMinor(amountMinor int64) bool {
	return amountMinor > 0 && amountMinor%minorUnitsPerToman == 0 && amountMinor <= maxTomanAmount*minorUnitsPerToman
}
