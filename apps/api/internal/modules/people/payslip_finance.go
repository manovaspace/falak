package people

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// FinanceLedger is the finance side of a payslip: the salary entry an approval
// posts, the payment that settles it, and the void that reverses the entry. The
// composition root implements it over the finance module, inside the transaction
// the payslip store holds, so the payslip state and the money rows commit or fail
// together (money design section 11, option b, in one process).
type FinanceLedger interface {
	PostEntry(ctx context.Context, tx *sql.Tx, in PayslipEntryPost) (uuid.UUID, error)
	PayEntry(ctx context.Context, tx *sql.Tx, in PayslipPaymentPost) (uuid.UUID, error)
	// VoidEntry reverses the entry inside tx. The returned step runs after tx commits.
	VoidEntry(ctx context.Context, tx *sql.Tx, entryID uuid.UUID, actor, reason string) (afterCommit func(), err error)
	// VoidPayment reverses a payslip's payment with the same steps as a finance payment void.
	VoidPayment(ctx context.Context, tx *sql.Tx, paymentID uuid.UUID, actor, reason string) error
}

// PayslipEntryPost is what an approval posts. EarningsMinor is the labor cost:
// gross plus the KPI bonus, in Rial minor units.
type PayslipEntryPost struct {
	PayslipID  uuid.UUID
	PartyID    uuid.UUID
	Period     string
	OccurredAt time.Time
	// EarningsMinor is the labor cost: gross plus the KPI bonus, in Rial minor units.
	EarningsMinor int64
	// Version is the payslip version after the approval; the entry keeps it as its source version.
	Version int64
	Actor   string
}

// PayslipPaymentPost settles the net pay of an approved payslip.
type PayslipPaymentPost struct {
	PayslipID      uuid.UUID
	EntryID        uuid.UUID
	PartyID        uuid.UUID
	MoneyAccountID uuid.UUID
	AmountMinor    int64
	Method         string
	PaidAt         time.Time
	Actor          string
}

// PaymentGate checks the caller's permissions before a payslip touches money. It
// runs in the handler with the request, so the finance site scope and amount
// limits apply exactly as they do to a finance payment. A nil gate refuses.
type PaymentGate interface {
	// CheckEntryPermission requires an organization-level finance permission.
	CheckEntryPermission(c fiber.Ctx, perm authorization.Permission) error
	// CheckPayslipPayment requires finance.payments.record on the account's site
	// for amountMinor, and a valid closed payment method.
	CheckPayslipPayment(c fiber.Ctx, accountID uuid.UUID, amountMinor int64, method string) error
	// CheckPayslipPaymentVoid requires finance.payments.void on the payment's site, the
	// same check a finance payment void makes.
	CheckPayslipPaymentVoid(c fiber.Ctx, paymentID uuid.UUID) error
}

// Finance permissions a payslip action needs.
var (
	PermPayslipApprove = identity.PermFinanceEntriesWrite
	PermPayslipVoid    = identity.PermFinanceEntriesVoid
)

// ErrFinanceUnavailable means the store was built without the finance ledger, so
// no payslip can be approved, paid or voided.
var ErrFinanceUnavailable = errors.New("people payslips have no finance ledger")

// ErrPayslipNotApproved means a payment was asked for a payslip that is not approved.
var ErrPayslipNotApproved = errors.New("payslip is not approved")

// ErrPayrollCategoryMissing means the organization has no active salary category
// with nature staff, so an approval cannot post its entry.
var ErrPayrollCategoryMissing = errors.New("no active salary category with nature staff")

// ErrPayslipNetNotPayable means the net pay is not a positive amount the entry can settle.
var ErrPayslipNetNotPayable = errors.New("payslip net pay is not payable")

// ErrPayslipNotPaid means a payment reversal was asked for a payslip that is not paid.
var ErrPayslipNotPaid = errors.New("payslip is not paid")

// ErrPayslipPaymentAlreadyVoided means the payslip's payment was already voided.
var ErrPayslipPaymentAlreadyVoided = errors.New("payslip payment is already voided")

// ErrPayslipPeriodClosed means the fiscal period of the payment is closed.
var ErrPayslipPeriodClosed = errors.New("fiscal period is closed")

// ErrPayslipEntryHasPayments means the payslip's entry still has active payments.
var ErrPayslipEntryHasPayments = errors.New("payslip entry has active payments")

// payslipContentHash fingerprints what a payslip says it pays: period, employee,
// party, engagement, amounts and lines. Status, note and version are not in it.
func payslipContentHash(p Payslip) string {
	lines := make([]map[string]any, 0, len(p.Lines))
	for _, line := range p.Lines {
		lines = append(lines, map[string]any{
			"position": line.Position, "kind": line.Kind, "code": line.Code, "amount": formatMinor(line.AmountMinor),
		})
	}
	content := map[string]any{
		"period": p.Period, "employee_id": p.EmployeeID, "party_id": p.PartyID.String(),
		"engagement_id": p.EngagementID.String(), "allowance": formatMinor(p.AllowanceMinor),
		"gross": formatMinor(p.GrossMinor), "kpi_bonus": formatMinor(p.KPIBonusMinor),
		"deduction": formatMinor(p.DeductionMinor), "net": formatMinor(p.NetMinor), "lines": lines,
	}
	raw, err := json.Marshal(content)
	if err != nil {
		// The map holds only strings, ints and slices of them; marshalling cannot fail.
		panic(err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// Behind reports whether the People document now says something other than the
// approved payslip, and so its finance entry, was posted with.
func (p Payslip) Behind() bool {
	return p.DocumentDraftHash != nil && *p.DocumentDraftHash != payslipContentHash(p)
}

// financeLedger returns the ledger or ErrFinanceUnavailable.
func (s *Store) financeLedger() (FinanceLedger, error) {
	if s.finance == nil {
		return nil, ErrFinanceUnavailable
	}
	return s.finance, nil
}

// WithFinance sets the finance ledger that approve, pay and void write through.
func (s *Store) WithFinance(ledger FinanceLedger) *Store {
	s.finance = ledger
	return s
}

// nullUUIDPtrFrom returns a pointer to a valid nullable uuid, nil otherwise.
func nullUUIDPtrFrom(id uuid.NullUUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	v := id.UUID
	return &v
}

// nullTimePtr returns a pointer to a valid nullable instant, nil otherwise.
func nullTimePtr(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time.UTC()
	return &v
}
