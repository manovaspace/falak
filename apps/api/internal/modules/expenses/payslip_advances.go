package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Staff advances are the financing side of People (money design sections 3 and 7).
// An advance is an `out` entry of nature financing paid from a money account. A
// settlement repays part of it through a payslip: a financing `in` entry with a
// non-cash payment, and a non-cash payment against the payslip's salary entry. People
// reaches these methods through PayslipLedger, inside its own transaction.

// AdvanceCategorySlug is the template category an advance posts to. The tenant must
// hold an active category with this slug and nature financing.
const AdvanceCategorySlug = "staff_advance"

// ErrAdvanceCategoryMissing means the organization has no active staff advance
// category with nature financing, so an advance cannot be posted.
var ErrAdvanceCategoryMissing = errors.New("no active staff advance category with nature financing")

// AdvancePayment is the advance a person receives from a money account.
type AdvancePayment struct {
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

// AdvanceSettlement is the repayment a payslip's approval-to-pay settles against the
// party's current account. SalaryEntryID is the payslip's salary entry, which the
// non-cash offset closes by the same amount.
type AdvanceSettlement struct {
	PartyID       uuid.UUID
	SalaryEntryID uuid.UUID
	Period        string
	AmountMinor   int64
	PaidAt        time.Time
	Actor         string
}

// AdvanceSettlementRecord names the rows a settlement wrote, so a payment reversal can
// void them.
type AdvanceSettlementRecord struct {
	RepaymentEntryID   uuid.UUID
	RepaymentPaymentID uuid.UUID
	OffsetPaymentID    uuid.UUID
}

// advanceRef returns a pointer to a text value for an optional field.
func advanceRef(text string) *string { return &text }

// advanceCategoryTx returns the staff advance category or ErrAdvanceCategoryMissing.
func advanceCategoryTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) (uuid.UUID, error) {
	id, err := sqlcgen.New(tx).GetActiveAdvanceCategoryID(ctx, sqlcgen.GetActiveAdvanceCategoryIDParams{
		OrgID: orgID, Slug: AdvanceCategorySlug,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, ErrAdvanceCategoryMissing
	}
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

// PostAdvanceTx writes an advance: the financing out entry and the payment from the
// money account that hands the cash over, allocated to it. The entry carries no
// payroll source, so finance routes manage it like any other financing entry.
func (l *PayslipLedger) PostAdvanceTx(ctx context.Context, tx *sql.Tx, in AdvancePayment) (AdvanceRecord, error) {
	orgID := tenancy.MustOrg(ctx)
	if in.AmountMinor <= 0 {
		return AdvanceRecord{}, errPaymentAmount
	}
	categoryID, err := advanceCategoryTx(ctx, tx, orgID)
	if err != nil {
		return AdvanceRecord{}, err
	}
	party := in.PartyID
	entryID := uuid.New()
	title := "Staff advance"
	if err := l.store.insertEntryTx(ctx, tx, orgID, EntryInsert{
		ID:                  entryID,
		Type:                EntryTypeOut,
		Title:               &title,
		CategoryID:          categoryID,
		EnteredAmount:       minorToToman(in.AmountMinor),
		AmountMinorUnits:    formatMinorUnits(in.AmountMinor),
		Notes:               in.Note,
		OccurredAt:          in.PaidAt,
		CounterpartyPartyID: &party,
		PersonPartyID:       &party,
		UploaderSubject:     in.Actor,
	}, party); err != nil {
		return AdvanceRecord{}, err
	}
	paymentID, err := l.store.createFinancePaymentTx(ctx, tx, orgID, FinancePaymentCreateInput{
		ID:                  uuid.New(),
		Direction:           EntryTypeOut,
		MoneyAccountID:      &in.MoneyAccountID,
		EnteredAmount:       minorToToman(in.AmountMinor),
		AmountMinorUnits:    formatMinorUnits(in.AmountMinor),
		PaidAt:              in.PaidAt,
		Method:              in.Method,
		CounterpartyPartyID: &party,
		Reference:           advanceRef("staff advance"),
		IdempotencyKey:      "people:advance:" + entryID.String(),
		RequestHash:         fmt.Sprintf("advance=%s;account=%s;amount=%d", entryID, in.MoneyAccountID, in.AmountMinor),
		ActorSubject:        in.Actor,
		Allocations:         []Allocation{{EntryID: entryID, AmountMinor: in.AmountMinor}},
	}, false)
	if err != nil {
		return AdvanceRecord{}, err
	}
	// The advance entry's money is the payment just allocated to it. The entry was
	// written before the payment, so it is journaled now, with that payment.
	if err := postLedgerEntryWithPaymentsTx(ctx, tx, orgID, entryID); err != nil {
		return AdvanceRecord{}, err
	}
	return AdvanceRecord{EntryID: entryID, PaymentID: paymentID}, nil
}

// OpenAdvanceTx returns what the party owes the business on its current account
// through financing, in Rial minor units. The party's balance is locked for the
// caller's transaction, so two settlements cannot both spend the same advance.
func (l *PayslipLedger) OpenAdvanceTx(ctx context.Context, tx *sql.Tx, partyID uuid.UUID) (int64, error) {
	orgID := tenancy.MustOrg(ctx)
	queries := sqlcgen.New(tx)
	if err := queries.LockPartyAdvanceBalance(ctx, "people:advance:"+partyID.String()); err != nil {
		return 0, err
	}
	return queries.SumPartyFinancingOwedMinor(ctx, sqlcgen.SumPartyFinancingOwedMinorParams{
		OrgID: orgID, PersonPartyID: uuid.NullUUID{UUID: partyID, Valid: true},
	})
}

// SettleAdvanceTx posts a payslip's advance settlement inside the caller's transaction:
// the repayment entry (financing in) with a non-cash payment, and a non-cash payment
// against the salary entry for the same amount. No money account moves.
func (l *PayslipLedger) SettleAdvanceTx(ctx context.Context, tx *sql.Tx, in AdvanceSettlement) (AdvanceSettlementRecord, error) {
	orgID := tenancy.MustOrg(ctx)
	if in.AmountMinor <= 0 {
		return AdvanceSettlementRecord{}, errPaymentAmount
	}
	categoryID, err := advanceCategoryTx(ctx, tx, orgID)
	if err != nil {
		return AdvanceSettlementRecord{}, err
	}
	party := in.PartyID
	repayID := uuid.New()
	title := "Advance repaid " + in.Period
	if err := l.store.insertEntryTx(ctx, tx, orgID, EntryInsert{
		ID:                  repayID,
		Type:                EntryTypeIn,
		Title:               &title,
		CategoryID:          categoryID,
		EnteredAmount:       minorToToman(in.AmountMinor),
		AmountMinorUnits:    formatMinorUnits(in.AmountMinor),
		OccurredAt:          in.PaidAt,
		CounterpartyPartyID: &party,
		PersonPartyID:       &party,
		UploaderSubject:     in.Actor,
	}, party); err != nil {
		return AdvanceSettlementRecord{}, err
	}
	repayPaymentID, err := l.store.createFinancePaymentTx(ctx, tx, orgID, nonCashPaymentInput(in, EntryTypeIn, repayID, "repay"), false)
	if err != nil {
		return AdvanceSettlementRecord{}, err
	}
	offsetPaymentID, err := l.store.createFinancePaymentTx(ctx, tx, orgID, nonCashPaymentInput(in, EntryTypeOut, in.SalaryEntryID, "offset"), true)
	if err != nil {
		return AdvanceSettlementRecord{}, err
	}
	if err := postLedgerEntryTx(ctx, tx, orgID, repayID); err != nil {
		return AdvanceSettlementRecord{}, err
	}
	return AdvanceSettlementRecord{RepaymentEntryID: repayID, RepaymentPaymentID: repayPaymentID, OffsetPaymentID: offsetPaymentID}, nil
}

// nonCashPaymentInput is a payment with no money account, for a settlement that moves no cash.
func nonCashPaymentInput(in AdvanceSettlement, direction string, entryID uuid.UUID, purpose string) FinancePaymentCreateInput {
	party := in.PartyID
	return FinancePaymentCreateInput{
		ID:                  uuid.New(),
		Direction:           direction,
		EnteredAmount:       minorToToman(in.AmountMinor),
		AmountMinorUnits:    formatMinorUnits(in.AmountMinor),
		PaidAt:              in.PaidAt,
		Method:              PaymentMethodOther,
		CounterpartyPartyID: &party,
		Reference:           advanceRef("staff advance " + purpose + " " + in.Period),
		IdempotencyKey:      "people:" + purpose + ":" + uuid.NewString(),
		RequestHash:         fmt.Sprintf("%s=%s;amount=%d", purpose, entryID, in.AmountMinor),
		ActorSubject:        in.Actor,
		Allocations:         []Allocation{{EntryID: entryID, AmountMinor: in.AmountMinor}},
	}
}

// VoidAdvanceSettlementTx reverses a settlement: both payments are voided, then the
// repayment entry, all in the caller's transaction. The salary entry keeps its state.
func (l *PayslipLedger) VoidAdvanceSettlementTx(ctx context.Context, tx *sql.Tx, rec AdvanceSettlementRecord, actor, reason string) error {
	orgID := tenancy.MustOrg(ctx)
	if err := l.store.voidFinancePaymentTx(ctx, tx, orgID, rec.RepaymentPaymentID, actor, reason, true); err != nil {
		return err
	}
	if err := l.store.voidFinancePaymentTx(ctx, tx, orgID, rec.OffsetPaymentID, actor, reason, true); err != nil {
		return err
	}
	reasonCopy := reason
	return l.store.voidRecordTx(ctx, tx, orgID, VoidExpenseInput{
		ID: rec.RepaymentEntryID, Actor: actor, Reason: &reasonCopy, FromPayslip: true,
	}, false)
}
