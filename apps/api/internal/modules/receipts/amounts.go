package receipts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Receipt status values exposed by the read model.
const (
	statusUnpaid  = "unpaid"
	statusPartial = "partial"
	statusPaid    = "paid"
)

var errInvalidReceiptID = errors.New("invalid receipt ID")

// Payment is one recorded movement of money against a receipt. Rows are
// append-only: a correction sets the void fields instead of changing the
// recorded amount.
type Payment struct {
	ID                string     `json:"id"`
	ReceiptID         string     `json:"receipt_id"`
	EnteredAmount     string     `json:"entered_amount"`
	AmountMinorUnits  string     `json:"amount_minor_units"`
	PaidAt            time.Time  `json:"paid_at"`
	RecordedAt        time.Time  `json:"recorded_at"`
	Method            string     `json:"method"`
	Reference         *string    `json:"reference,omitempty"`
	Note              *string    `json:"note,omitempty"`
	RecordedBySubject string     `json:"recorded_by_subject"`
	RecordedByName    string     `json:"recorded_by_name"`
	VoidedAt          *time.Time `json:"voided_at,omitempty"`
	VoidedBySubject   *string    `json:"voided_by_subject,omitempty"`
	VoidReason        *string    `json:"void_reason,omitempty"`
}

const paymentSelect = `SELECT p.id,p.receipt_id,p.entered_amount::text,p.amount_minor_units::text,p.paid_at,p.recorded_at,p.method,p.reference,p.note,p.recorded_by_subject,COALESCE(rb.display_name,''),p.voided_at,p.voided_by_subject,p.void_reason FROM receipt_payments p LEFT JOIN fryto_access_subjects rb ON rb.subject_id=p.recorded_by_subject`

// fromMinorUnits converts Rial minor units to a Toman decimal string with
// trailing zeros trimmed: "2000" is "200" and "1255" is "125.5".
func fromMinorUnits(minor string) (string, error) {
	value := strings.TrimSpace(minor)
	rat, ok := new(big.Rat).SetString(value)
	if !ok || !rat.IsInt() {
		return "", fmt.Errorf("invalid minor units")
	}
	rat.Quo(rat, big.NewRat(10, 1))
	return trimToman(rat.FloatString(8)), nil
}

func trimToman(value string) string {
	if !strings.Contains(value, ".") {
		return value
	}
	value = strings.TrimRight(value, "0")
	return strings.TrimSuffix(value, ".")
}

// deriveReceipt fills the paid, remaining, status, and overdue fields from the
// receipt total and the paid Rial aggregate. It never mutates the total.
func deriveReceipt(item *Receipt, now time.Time) {
	deriveReceiptForDay(item, todayTehran(now))
}

// deriveReceiptForDay derives against an already resolved Tehran day so a
// batch (the CSV export) cannot straddle midnight between rows.
func deriveReceiptForDay(item *Receipt, today string) {
	total, _ := strconv.ParseInt(strings.TrimSpace(item.AmountMinorUnits), 10, 64)
	paid, err := strconv.ParseInt(strings.TrimSpace(item.PaidMinorUnits), 10, 64)
	if err != nil || paid < 0 {
		paid = 0
	}
	if total < 0 {
		total = 0
	}
	remaining := total - paid
	if remaining < 0 {
		remaining = 0
	}
	item.PaidMinorUnits = strconv.FormatInt(paid, 10)
	item.RemainingMinorUnits = strconv.FormatInt(remaining, 10)
	item.PaidEnteredAmount, _ = fromMinorUnits(item.PaidMinorUnits)
	item.RemainingEnteredAmount, _ = fromMinorUnits(item.RemainingMinorUnits)
	switch {
	case paid == 0:
		item.Status = statusUnpaid
	case remaining == 0:
		item.Status = statusPaid
	default:
		item.Status = statusPartial
	}
	// Due today is not yet overdue; the grace ends when the Tehran day rolls over.
	item.IsOverdue = remaining > 0 && item.DueOn != nil && *item.DueOn < today
}

// todayTehran is the calendar day in Tehran, which owns the due-date boundary.
func todayTehran(now time.Time) string {
	location, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return now.UTC().Format("2006-01-02")
	}
	return now.In(location).Format("2006-01-02")
}

// loadReceipt is the full read model: derived amounts plus the payment ledger,
// oldest payment first. It returns the storage object key alongside the
// receipt, and sql.ErrNoRows when the receipt does not exist.
func loadReceipt(ctx context.Context, db *sql.DB, id string) (Receipt, *string, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Receipt{}, nil, errInvalidReceiptID
	}
	item, key, err := scanReceipt(db.QueryRowContext(ctx, receiptSelect+` WHERE r.id=$1`, id))
	if err != nil {
		return Receipt{}, nil, err
	}
	deriveReceipt(&item, time.Now())
	payments, err := loadPayments(ctx, db, item.ID)
	if err != nil {
		return Receipt{}, nil, err
	}
	item.Payments = payments
	return item, key, nil
}

func loadPayments(ctx context.Context, db *sql.DB, receiptID string) ([]Payment, error) {
	rows, err := db.QueryContext(ctx, paymentSelect+` WHERE p.receipt_id=$1 ORDER BY p.paid_at,p.recorded_at,p.id`, receiptID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	payments := make([]Payment, 0)
	for rows.Next() {
		var payment Payment
		if err := rows.Scan(&payment.ID, &payment.ReceiptID, &payment.EnteredAmount, &payment.AmountMinorUnits, &payment.PaidAt, &payment.RecordedAt, &payment.Method, &payment.Reference, &payment.Note, &payment.RecordedBySubject, &payment.RecordedByName, &payment.VoidedAt, &payment.VoidedBySubject, &payment.VoidReason); err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return payments, nil
}
