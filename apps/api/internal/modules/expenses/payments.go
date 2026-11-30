package expenses

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Payment workflow errors. The HTTP handler maps them to the status codes:
// missing rows are 404, a stale ledger is 409, and caller input is 400.
var (
	ErrExpenseNotFound        = errors.New("expense not found")
	ErrPaymentNotFound        = errors.New("payment not found")
	ErrPaymentAlreadyVoided   = errors.New("payment is already voided")
	ErrIdempotencyKeyConflict = errors.New("idempotency_key is already used by another expense")

	errInvalidPaymentID      = errors.New("invalid payment ID")
	errPaymentAmount         = errors.New("amount must be a positive whole Toman value")
	errPaymentMethod         = errors.New("method must be cash, card, transfer, cheque, or other")
	errPaymentReference      = errors.New("reference must be at most 120 characters")
	errPaymentNote           = errors.New("note must be at most 1000 characters")
	errPaymentIdempotencyKey = errors.New("idempotency_key must be at most 64 characters")
	errPaymentActor          = errors.New("payment actor is required")
	errVoidReason            = errors.New("void_reason must be between 3 and 200 characters")
)

// OverpaymentError reports a payment that would take the expense past its
// total. RemainingMinorUnits is Rial, matching amount_minor_units.
type OverpaymentError struct {
	RemainingMinorUnits string
}

func (e *OverpaymentError) Error() string {
	remaining := e.RemainingMinorUnits
	if toman, err := fromMinorUnits(remaining); err == nil {
		remaining = toman
	}
	return fmt.Sprintf("payment exceeds remaining %s Toman", remaining)
}

// RecordPaymentInput is one movement of money against an expense. AmountMinorUnits
// is the Rial derivation of EnteredAmount; when set it must agree with it.
type RecordPaymentInput struct {
	ExpenseID        string
	SiteID           *string
	EnteredAmount    string
	AmountMinorUnits string
	Method           string
	PaidAt           time.Time
	Reference        string
	Note             string
	ActorSubject     string
	IdempotencyKey   string
}

// PaymentApplication records and voids expense payments. Balances are always
// derived from the ledger under the expense lock; no cached paid column exists
// to drift.
type PaymentApplication struct {
	store Store
}

func NewPaymentApplication(store Store) *PaymentApplication {
	return &PaymentApplication{store: store}
}

// Record validates one payment and hands it to the store, which resolves the
// idempotency key and records the ledger row under the expense lock.
func (a *PaymentApplication) Record(ctx context.Context, in RecordPaymentInput) (Payment, error) {
	parsedExpenseID, err := uuid.Parse(strings.TrimSpace(in.ExpenseID))
	if err != nil {
		return Payment{}, errInvalidExpenseID
	}
	// PostgreSQL compares uuid values case-insensitively while Go compares
	// strings bytewise, so every idempotency comparison uses the canonical form.
	expenseID := parsedExpenseID.String()
	entered := strings.TrimSpace(in.EnteredAmount)
	minor, err := toMinorUnits(entered)
	if err != nil {
		return Payment{}, errPaymentAmount
	}
	if derived := strings.TrimSpace(in.AmountMinorUnits); derived != "" && derived != minor {
		return Payment{}, errPaymentAmount
	}
	method := strings.ToLower(strings.TrimSpace(in.Method))
	if !validPaymentMethod(method) {
		return Payment{}, errPaymentMethod
	}
	reference := optionalTrim(in.Reference)
	if reference != nil && utf8.RuneCountInString(*reference) > 120 {
		return Payment{}, errPaymentReference
	}
	note := optionalTrim(in.Note)
	if note != nil && utf8.RuneCountInString(*note) > 1000 {
		return Payment{}, errPaymentNote
	}
	actor := strings.TrimSpace(in.ActorSubject)
	if actor == "" {
		return Payment{}, errPaymentActor
	}
	idempotencyKey := strings.TrimSpace(in.IdempotencyKey)
	if utf8.RuneCountInString(idempotencyKey) > 64 {
		return Payment{}, errPaymentIdempotencyKey
	}
	paidAt := in.PaidAt
	if paidAt.IsZero() {
		paidAt = time.Now().UTC()
	}
	paidAt = paidAt.UTC()

	return a.store.RecordPayment(ctx, PaymentRecord{
		ExpenseID:        expenseID,
		SiteID:           in.SiteID,
		EnteredAmount:    entered,
		AmountMinorUnits: minor,
		Method:           method,
		PaidAt:           paidAt,
		Reference:        reference,
		Note:             note,
		ActorSubject:     actor,
		IdempotencyKey:   idempotencyKey,
	})
}

// Void validates the ids and reason, then marks one payment as voided. Voiding
// only lowers the paid total, so it needs no expense lock; the append-only
// trigger allows exactly one void per row.
func (a *PaymentApplication) Void(ctx context.Context, expenseID, paymentID, actor, reason string) (Payment, error) {
	parsedExpenseID, err := uuid.Parse(strings.TrimSpace(expenseID))
	if err != nil {
		return Payment{}, errInvalidExpenseID
	}
	parsedPaymentID, err := uuid.Parse(strings.TrimSpace(paymentID))
	if err != nil {
		return Payment{}, errInvalidPaymentID
	}
	expenseID, paymentID = parsedExpenseID.String(), parsedPaymentID.String()
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return Payment{}, errPaymentActor
	}
	reason = strings.TrimSpace(reason)
	if length := utf8.RuneCountInString(reason); length < 3 || length > 200 {
		return Payment{}, errVoidReason
	}
	return a.store.VoidPayment(ctx, expenseID, paymentID, actor, reason)
}

// checkPaymentFits compares the new payment against total minus paid. It returns
// *OverpaymentError, carrying the remaining amount before this payment.
func checkPaymentFits(totalMinor, paidMinor, newMinor string) error {
	total, totalOK := new(big.Int).SetString(strings.TrimSpace(totalMinor), 10)
	paid, paidOK := new(big.Int).SetString(strings.TrimSpace(paidMinor), 10)
	amount, amountOK := new(big.Int).SetString(strings.TrimSpace(newMinor), 10)
	if !totalOK || !paidOK || !amountOK {
		return errPaymentAmount
	}
	remaining := new(big.Int).Sub(total, paid)
	if remaining.Sign() < 0 {
		remaining.SetInt64(0)
	}
	if new(big.Int).Add(paid, amount).Cmp(total) > 0 {
		return &OverpaymentError{RemainingMinorUnits: remaining.String()}
	}
	return nil
}

// TotalBelowPaidError rejects an edit that would cut the expense total below
// the money already recorded against it.
type TotalBelowPaidError struct {
	PaidMinorUnits string
}

func (e *TotalBelowPaidError) Error() string {
	paid := e.PaidMinorUnits
	if toman, err := fromMinorUnits(paid); err == nil {
		paid = toman
	}
	return fmt.Sprintf("amount must not be less than the %s Toman already paid", paid)
}

// checkTotalCoversPaid reports whether a new expense total still covers the
// payments already recorded against it.
func checkTotalCoversPaid(newTotalMinor, paidMinor string) error {
	total, totalOK := new(big.Int).SetString(strings.TrimSpace(newTotalMinor), 10)
	paid, paidOK := new(big.Int).SetString(strings.TrimSpace(paidMinor), 10)
	if !totalOK || !paidOK {
		return errPaymentAmount
	}
	if total.Cmp(paid) < 0 {
		return &TotalBelowPaidError{PaidMinorUnits: paid.String()}
	}
	return nil
}
