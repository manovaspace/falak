package expenses

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// Expense status values exposed by the read model.
const (
	statusUnpaid  = "unpaid"
	statusPartial = "partial"
	statusPaid    = "paid"
)

var errInvalidExpenseID = errors.New("invalid expense ID")

// Payment is one recorded movement of money against an expense. Rows are
// append-only: a correction sets the void fields instead of changing the
// recorded amount.
type Payment struct {
	ID                string      `json:"id"`
	ExpenseID         string      `json:"expense_id"`
	SiteID            *string     `json:"site_id"`
	EnteredAmount     string      `json:"entered_amount"`
	AmountMinorUnits  string      `json:"amount_minor_units"`
	PaidAt            time.Time   `json:"paid_at"`
	RecordedAt        time.Time   `json:"recorded_at"`
	Method            string      `json:"method"`
	Reference         *string     `json:"reference,omitempty"`
	Note              *string     `json:"note,omitempty"`
	RecordedBySubject string      `json:"recorded_by_subject"`
	RecordedByName    string      `json:"recorded_by_name"`
	VoidedAt          *time.Time  `json:"voided_at,omitempty"`
	VoidedBySubject   *string     `json:"voided_by_subject,omitempty"`
	VoidReason        *string     `json:"void_reason,omitempty"`
	Valuations        []Valuation `json:"valuations"`
	AllowedActions    []string    `json:"allowed_actions"`
	// RequestHash is the stored paymentRequestHash, read only to compare a replay.
	// It is never serialized.
	RequestHash string `json:"-"`
}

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

// deriveExpense fills the paid, remaining, status, and overdue fields from the
// expense total and the paid Rial aggregate. It never mutates the total.
func deriveExpense(item *Expense, now time.Time) {
	deriveExpenseForDay(item, todayTehran(now))
}

// deriveExpenseForDay derives against an already resolved Tehran day so a
// batch (the CSV export) cannot straddle midnight between rows.
func deriveExpenseForDay(item *Expense, today string) {
	total, totalOK := new(big.Int).SetString(strings.TrimSpace(item.AmountMinorUnits), 10)
	if !totalOK || total.Sign() < 0 {
		total = new(big.Int)
	}
	paid, paidOK := new(big.Int).SetString(strings.TrimSpace(item.PaidMinorUnits), 10)
	if !paidOK || paid.Sign() < 0 {
		paid = new(big.Int)
	}
	// The payable is the total minus the received shortfall (#674). The total stays as billed.
	reduction, reductionOK := new(big.Int).SetString(strings.TrimSpace(item.PayableReductionMinorUnits), 10)
	if !reductionOK || reduction.Sign() < 0 {
		reduction = new(big.Int)
	}
	payable := new(big.Int).Sub(total, reduction)
	if payable.Sign() < 0 {
		payable.SetInt64(0)
	}
	remaining := new(big.Int).Sub(payable, paid)
	if remaining.Sign() < 0 {
		remaining.SetInt64(0)
	}
	item.PaidMinorUnits = paid.String()
	item.RemainingMinorUnits = remaining.String()
	item.PaidEnteredAmount, _ = fromMinorUnits(item.PaidMinorUnits)
	item.RemainingEnteredAmount, _ = fromMinorUnits(item.RemainingMinorUnits)
	switch {
	case paid.Sign() == 0 && payable.Sign() > 0:
		item.Status = statusUnpaid
	case remaining.Sign() == 0:
		item.Status = statusPaid
	default:
		item.Status = statusPartial
	}
	// Due today is not yet overdue; the grace ends when the Tehran day rolls over.
	item.IsOverdue = remaining.Sign() > 0 && item.DueOn != nil && *item.DueOn < today
}

// todayTehran is the calendar day in Tehran, which owns the due-date boundary.
func todayTehran(now time.Time) string {
	location, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return now.UTC().Format("2006-01-02")
	}
	return now.In(location).Format("2006-01-02")
}

// newExpenseSummary builds the summary of an account or provider from the
// aggregate query. The totals keep the text the expense read model returns
// (entered amounts and minor units as stored); the paid and remaining entered
// amounts are formatted from minor units with fromMinorUnits, as
// deriveExpenseForDay does for one expense.
func newExpenseSummary(count, unpaid int, totalEntered, totalMinor, paidMinor, remainingMinor string) (ExpenseSummary, error) {
	paidEntered, err := fromMinorUnits(paidMinor)
	if err != nil {
		return ExpenseSummary{}, err
	}
	remainingEntered, err := fromMinorUnits(remainingMinor)
	if err != nil {
		return ExpenseSummary{}, err
	}
	return ExpenseSummary{
		ExpenseCount:           count,
		TotalEnteredAmount:     totalEntered,
		TotalMinorUnits:        totalMinor,
		PaidEnteredAmount:      paidEntered,
		PaidMinorUnits:         paidMinor,
		RemainingEnteredAmount: remainingEntered,
		RemainingMinorUnits:    remainingMinor,
		UnpaidCount:            unpaid,
	}, nil
}
