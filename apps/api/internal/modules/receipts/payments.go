package receipts

import (
	"context"
	"database/sql"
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
	ErrReceiptNotFound        = errors.New("receipt not found")
	ErrPaymentNotFound        = errors.New("payment not found")
	ErrPaymentAlreadyVoided   = errors.New("payment is already voided")
	ErrIdempotencyKeyConflict = errors.New("idempotency_key is already used by another receipt")

	errInvalidPaymentID      = errors.New("invalid payment ID")
	errPaymentAmount         = errors.New("amount must be a positive whole Toman value")
	errPaymentMethod         = errors.New("method must be cash, card, transfer, cheque, or other")
	errPaymentReference      = errors.New("reference must be at most 120 characters")
	errPaymentNote           = errors.New("note must be at most 1000 characters")
	errPaymentIdempotencyKey = errors.New("idempotency_key must be at most 64 characters")
	errPaymentActor          = errors.New("payment actor is required")
	errVoidReason            = errors.New("void_reason must be between 3 and 200 characters")
)

// OverpaymentError reports a payment that would take the receipt past its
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

// RecordPaymentInput is one movement of money against a receipt. AmountMinorUnits
// is the Rial derivation of EnteredAmount; when set it must agree with it.
type RecordPaymentInput struct {
	ReceiptID        string
	EnteredAmount    string
	AmountMinorUnits string
	Method           string
	PaidAt           time.Time
	Reference        string
	Note             string
	ActorSubject     string
	IdempotencyKey   string
}

// PaymentApplication records and voids receipt payments. Balances are always
// derived from the ledger under the receipt lock; no cached paid column exists
// to drift.
type PaymentApplication struct {
	db *sql.DB
}

func NewPaymentApplication(db *sql.DB) *PaymentApplication {
	return &PaymentApplication{db: db}
}

// Record adds a payment to the receipt ledger.
//
// The idempotency key is resolved before the balance check so a retried request
// returns the payment that already succeeded even when the receipt is now full.
// A key owned by another receipt is a conflict, never a replay. Otherwise the
// receipt row is locked, the voided-excluded sum is read, and the insert commits
// only when the sum still fits under the total; the balance check repeats the
// key lookup inside the lock so a duplicate that waited while the first request
// committed still returns that payment instead of an overpayment. Concurrent
// callers therefore serialize on the receipt row and cannot overpay it.
func (a *PaymentApplication) Record(ctx context.Context, in RecordPaymentInput) (Payment, error) {
	parsedReceiptID, err := uuid.Parse(strings.TrimSpace(in.ReceiptID))
	if err != nil {
		return Payment{}, errInvalidReceiptID
	}
	// PostgreSQL compares uuid values case-insensitively while Go compares
	// strings bytewise, so every idempotency comparison uses the canonical form.
	receiptID := parsedReceiptID.String()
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

	if idempotencyKey != "" {
		existing, err := paymentForReceipt(ctx, a.db, idempotencyKey, receiptID)
		if err == nil {
			return existing, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Payment{}, err
		}
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return Payment{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var totalMinor string
	if err := tx.QueryRowContext(ctx, `SELECT amount_minor_units::text FROM receipts WHERE id=$1 FOR UPDATE`, receiptID).Scan(&totalMinor); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Payment{}, ErrReceiptNotFound
		}
		return Payment{}, err
	}
	var paidMinor string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount_minor_units),0)::text FROM receipt_payments WHERE receipt_id=$1 AND voided_at IS NULL`, receiptID).Scan(&paidMinor); err != nil {
		return Payment{}, err
	}
	var overpayment *OverpaymentError
	if err := checkPaymentFits(totalMinor, paidMinor, minor); err != nil {
		// The pre-check can miss a concurrent duplicate that committed while this
		// request waited for the lock. Resolve the key against the locked state
		// before reporting an overpayment.
		if errors.As(err, &overpayment) && idempotencyKey != "" {
			existing, keyErr := paymentForReceipt(ctx, tx, idempotencyKey, receiptID)
			if keyErr == nil {
				return existing, nil
			}
			if !errors.Is(keyErr, sql.ErrNoRows) {
				return Payment{}, keyErr
			}
		}
		return Payment{}, err
	}

	var insertedID string
	err = tx.QueryRowContext(ctx, `INSERT INTO receipt_payments(id,receipt_id,entered_amount,amount_minor_units,paid_at,method,reference,note,recorded_by_subject,idempotency_key)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT (idempotency_key) DO NOTHING RETURNING id`,
		uuid.NewString(), receiptID, entered, minor, paidAt, method, reference, note, actor, nullableKey(idempotencyKey)).Scan(&insertedID)
	if errors.Is(err, sql.ErrNoRows) && idempotencyKey != "" {
		// A concurrent request with the same key won the insert. Return its row
		// when it belongs to this receipt; a key owned by another receipt is a
		// conflict, never a cross-receipt response.
		existing, findErr := paymentForReceipt(ctx, tx, idempotencyKey, receiptID)
		if findErr != nil {
			return Payment{}, findErr
		}
		if err := tx.Commit(); err != nil {
			return Payment{}, err
		}
		return existing, nil
	}
	if err != nil {
		return Payment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Payment{}, err
	}
	return a.load(ctx, insertedID)
}

// Void marks one payment as voided. Voiding only lowers the paid total, so it
// needs no receipt lock; the append-only trigger allows exactly one void per
// row. A blank or short reason is rejected before the database is touched.
func (a *PaymentApplication) Void(ctx context.Context, receiptID, paymentID, actor, reason string) (Payment, error) {
	parsedReceiptID, err := uuid.Parse(strings.TrimSpace(receiptID))
	if err != nil {
		return Payment{}, errInvalidReceiptID
	}
	parsedPaymentID, err := uuid.Parse(strings.TrimSpace(paymentID))
	if err != nil {
		return Payment{}, errInvalidPaymentID
	}
	receiptID, paymentID = parsedReceiptID.String(), parsedPaymentID.String()
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return Payment{}, errPaymentActor
	}
	reason = strings.TrimSpace(reason)
	if length := utf8.RuneCountInString(reason); length < 3 || length > 200 {
		return Payment{}, errVoidReason
	}

	var voidedID string
	err = a.db.QueryRowContext(ctx, `UPDATE receipt_payments SET voided_at=now(),voided_by_subject=$3,void_reason=$4 WHERE id=$1 AND receipt_id=$2 AND voided_at IS NULL RETURNING id`,
		paymentID, receiptID, actor, reason).Scan(&voidedID)
	if errors.Is(err, sql.ErrNoRows) {
		var alreadyVoided *time.Time
		err := a.db.QueryRowContext(ctx, `SELECT voided_at FROM receipt_payments WHERE id=$1 AND receipt_id=$2`, paymentID, receiptID).Scan(&alreadyVoided)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return Payment{}, ErrPaymentNotFound
		case err != nil:
			return Payment{}, err
		default:
			return Payment{}, ErrPaymentAlreadyVoided
		}
	}
	if err != nil {
		return Payment{}, err
	}
	return a.load(ctx, voidedID)
}

// findByKey works on both the pool and a transaction so a losing insert can
// read the winner's committed row before committing its own empty transaction.
func findByKey(ctx context.Context, queryer paymentQueryer, key string) (Payment, error) {
	return scanPayment(queryer.QueryRowContext(ctx, paymentSelect+` WHERE p.idempotency_key=$1`, key))
}

// paymentForReceipt resolves an idempotency key for this receipt. A key owned by
// another receipt is a conflict: returning that row under this receipt's path
// would leak a payment across receipts.
func paymentForReceipt(ctx context.Context, queryer paymentQueryer, key, receiptID string) (Payment, error) {
	payment, err := findByKey(ctx, queryer, key)
	if err != nil {
		return Payment{}, err
	}
	if payment.ReceiptID != receiptID {
		return Payment{}, ErrIdempotencyKeyConflict
	}
	return payment, nil
}

// paymentQueryer is the subset of *sql.DB and *sql.Tx the idempotency lookups
// need, so the same read works before and inside the recording transaction.
type paymentQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// load returns one payment by its primary key.
func (a *PaymentApplication) load(ctx context.Context, id string) (Payment, error) {
	payment, err := scanPayment(a.db.QueryRowContext(ctx, paymentSelect+` WHERE p.id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Payment{}, ErrPaymentNotFound
	}
	return payment, err
}

// scanPayment reads exactly the columns selected by paymentSelect.
func scanPayment(scanner interface{ Scan(...any) error }) (Payment, error) {
	var payment Payment
	err := scanner.Scan(&payment.ID, &payment.ReceiptID, &payment.EnteredAmount, &payment.AmountMinorUnits, &payment.PaidAt, &payment.RecordedAt, &payment.Method, &payment.Reference, &payment.Note, &payment.RecordedBySubject, &payment.RecordedByName, &payment.VoidedAt, &payment.VoidedBySubject, &payment.VoidReason)
	return payment, err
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

// TotalBelowPaidError rejects an edit that would cut the receipt total below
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

// checkTotalCoversPaid reports whether a new receipt total still covers the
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

// nullableKey stores no idempotency key as NULL: NULL is the absence of a key,
// and a unique index does not collide on NULLs.
func nullableKey(key string) any {
	if key == "" {
		return nil
	}
	return key
}
