package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Payroll entries are the finance side of a People payslip (money design §12).
// People never writes expenses tables: it calls PayslipLedger inside its own
// transaction, and this file writes the entry and payment through the same
// helpers the finance routes use.

// SalaryCategorySlug is the template category a payslip posts to. The tenant
// must hold an active category with this slug and nature staff; nothing is
// created silently.
const SalaryCategorySlug = "salary"

// EntrySource names the module record an entry was derived from.
type EntrySource struct {
	Module  string
	Type    string
	ID      uuid.UUID
	Version int
}

// Errors of the payroll boundary. The HTTP mapping is in handler code.
var (
	// ErrPayrollEntryManaged means a finance route tried to change, void or pay a
	// payroll entry that People posted. The payslip is the only path.
	ErrPayrollEntryManaged = errors.New("payroll entry is managed by its payslip")
	// ErrPayrollCategoryMissing means the organization has no active salary
	// category with nature staff.
	ErrPayrollCategoryMissing = errors.New("no active salary category with nature staff")
)

// PayslipEntry is the salary entry a payslip approval posts. EarningsMinor is the
// labor cost (Rial minor units): gross plus the KPI bonus.
type PayslipEntry struct {
	PayslipID     uuid.UUID
	PartyID       uuid.UUID
	Period        string
	OccurredAt    time.Time
	EarningsMinor int64
	Version       int64
	Actor         string
}

// PayslipPayment is the payment that settles a payslip's net pay.
type PayslipPayment struct {
	PayslipID      uuid.UUID
	EntryID        uuid.UUID
	PartyID        uuid.UUID
	MoneyAccountID uuid.UUID
	AmountMinor    int64
	Method         string
	PaidAt         time.Time
	Actor          string
}

// PayslipLedger posts, pays and voids payroll entries inside a caller's
// transaction. The caller holds the payslip row lock.
type PayslipLedger struct {
	store *PostgresStore
}

// NewPayslipLedger returns the payroll ledger over the finance store.
func NewPayslipLedger(store *PostgresStore) *PayslipLedger {
	return &PayslipLedger{store: store}
}

// PostEntryTx writes the salary entry of an approved payslip. It is idempotent:
// a posted entry already linked to the payslip is returned unchanged.
func (l *PayslipLedger) PostEntryTx(ctx context.Context, tx *sql.Tx, in PayslipEntry) (uuid.UUID, error) {
	orgID := tenancy.MustOrg(ctx)
	queries := sqlcgen.New(tx)
	existing, err := queries.GetPostedPayslipEntryID(ctx, sqlcgen.GetPostedPayslipEntryIDParams{
		OrgID: orgID, SourceID: uuid.NullUUID{UUID: in.PayslipID, Valid: true},
	})
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, err
	}
	categoryID, err := queries.GetActiveSalaryCategoryID(ctx, sqlcgen.GetActiveSalaryCategoryIDParams{
		OrgID: orgID, Slug: SalaryCategorySlug,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, ErrPayrollCategoryMissing
	}
	if err != nil {
		return uuid.Nil, err
	}
	periodFrom, periodTo, err := payslipPeriodBounds(in.Period)
	if err != nil {
		return uuid.Nil, err
	}
	party := in.PartyID
	entryID := uuid.New()
	title := "فیش حقوقی " + in.Period
	insert := EntryInsert{
		ID:                  entryID,
		Type:                EntryTypeOut,
		Title:               &title,
		CategoryID:          categoryID,
		EnteredAmount:       minorToToman(in.EarningsMinor),
		AmountMinorUnits:    formatMinorUnits(in.EarningsMinor),
		OccurredAt:          in.OccurredAt,
		PeriodFrom:          &periodFrom,
		PeriodTo:            &periodTo,
		CounterpartyPartyID: &party,
		PersonPartyID:       &party,
		UploaderSubject:     in.Actor,
		Source:              &EntrySource{Module: "people", Type: "payslip", ID: in.PayslipID, Version: int(in.Version)},
	}
	if err := l.store.insertEntryTx(ctx, tx, orgID, insert, party); err != nil {
		return uuid.Nil, err
	}
	return entryID, nil
}

// PayTx records the payment that settles a payslip's net pay against its entry.
// The idempotency key is derived from the payslip, so a repeated call returns
// the payment the first call wrote.
func (l *PayslipLedger) PayTx(ctx context.Context, tx *sql.Tx, in PayslipPayment) (uuid.UUID, error) {
	orgID := tenancy.MustOrg(ctx)
	if in.AmountMinor <= 0 {
		return uuid.Nil, errPaymentAmount
	}
	party := in.PartyID
	// Each pay attempt has its own key: a payment reversed by void leaves its key
	// behind, and the next pay must create a new payment rather than return it. The
	// count runs under the payslip row lock, so concurrent pays see the same attempt.
	attempts, err := sqlcgen.New(tx).CountPayslipPaymentAttempts(ctx, sqlcgen.CountPayslipPaymentAttemptsParams{
		OrgID:          orgID,
		IdempotencyKey: sql.NullString{String: "people:payslip:" + in.PayslipID.String() + ":pay%", Valid: true},
	})
	if err != nil {
		return uuid.Nil, err
	}
	key := fmt.Sprintf("people:payslip:%s:pay:%d", in.PayslipID, attempts+1)
	hash := fmt.Sprintf("payslip=%s;entry=%s;account=%s;amount=%d", in.PayslipID, in.EntryID, in.MoneyAccountID, in.AmountMinor)
	reference := "فیش حقوقی " + in.PayslipID.String()
	accountID := in.MoneyAccountID
	return l.store.createFinancePaymentTx(ctx, tx, orgID, FinancePaymentCreateInput{
		ID:                  uuid.New(),
		Direction:           EntryTypeOut,
		MoneyAccountID:      &accountID,
		EnteredAmount:       minorToToman(in.AmountMinor),
		AmountMinorUnits:    formatMinorUnits(in.AmountMinor),
		PaidAt:              in.PaidAt,
		Method:              in.Method,
		CounterpartyPartyID: &party,
		Reference:           &reference,
		IdempotencyKey:      key,
		RequestHash:         hash,
		ActorSubject:        in.Actor,
		Allocations:         []Allocation{{EntryID: in.EntryID, AmountMinor: in.AmountMinor}},
	}, true)
}

// VoidEntryTx voids a payroll entry through its payslip. A payment still
// allocated to the entry refuses the void (ErrExpenseHasActivePayments), so the
// payslip keeps its state. It returns the step the caller runs after its
// transaction commits: the receives the void released are judged then, as
// VoidExpense judges them (#677).
func (l *PayslipLedger) VoidEntryTx(ctx context.Context, tx *sql.Tx, entryID uuid.UUID, actor, reason string) (func(), error) {
	orgID := tenancy.MustOrg(ctx)
	released, err := activeReceiptBatchesTx(ctx, tx, orgID, entryID)
	if err != nil {
		return nil, err
	}
	reasonCopy := reason
	if err := l.store.voidRecordTx(ctx, tx, orgID, VoidExpenseInput{
		ID: entryID, Actor: actor, Reason: &reasonCopy, FromPayslip: true,
	}, false); err != nil {
		return nil, err
	}
	return func() {
		l.store.judgeReleasedReceiptsAfterCommit(ctx, orgID, entryID, released, actor)
	}, nil
}

// VoidPaymentTx reverses a payslip's payment inside the caller's transaction. The
// caller holds the payslip row lock and has checked that the payment is the payslip's.
// It runs the same steps as a finance payment void: the payment row, the refund
// event and the reconciliation self-close. The payroll guard is skipped only here.
func (l *PayslipLedger) VoidPaymentTx(ctx context.Context, tx *sql.Tx, paymentID uuid.UUID, actor, reason string) error {
	return l.store.voidFinancePaymentTx(ctx, tx, tenancy.MustOrg(ctx), paymentID, actor, reason, true)
}

// refusePayrollAllocationsTx refuses a finance payment that allocates to an
// entry People posted: that money is settled through the payslip only.
func refusePayrollAllocationsTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, entryIDs []uuid.UUID) error {
	if len(entryIDs) == 0 {
		return nil
	}
	count, err := sqlcgen.New(tx).CountPeopleSourceEntries(ctx, sqlcgen.CountPeopleSourceEntriesParams{
		OrgID: orgID, EntryIdsCsv: uuidListCSV(entryIDs),
	})
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrPayrollEntryManaged
	}
	return nil
}

// isPayrollSourceModule reports whether an entry's source module is People.
func isPayrollSourceModule(module string) bool {
	return strings.EqualFold(strings.TrimSpace(module), "people")
}

// entrySourceParams returns the four source columns for an insert; NULL columns
// when the entry is not derived from another module.
func entrySourceParams(src *EntrySource) (sql.NullString, sql.NullString, uuid.NullUUID, sql.NullInt32) {
	if src == nil {
		return sql.NullString{}, sql.NullString{}, uuid.NullUUID{}, sql.NullInt32{}
	}
	return sql.NullString{String: src.Module, Valid: true},
		sql.NullString{String: src.Type, Valid: true},
		uuid.NullUUID{UUID: src.ID, Valid: true},
		sql.NullInt32{Int32: int32(src.Version), Valid: true}
}

// payslipPeriodBounds returns the first and last day of a YYYY-MM period.
func payslipPeriodBounds(period string) (time.Time, time.Time, error) {
	from, err := time.Parse("2006-01", period)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("period %q: %w", period, err)
	}
	to := from.AddDate(0, 1, -1)
	return from.UTC(), to.UTC(), nil
}

// minorToToman renders Rial minor units as an exact Toman decimal: 12340 is "1234"
// and 12345 is "1234.5". Work-log pay is whole Rial, so a payslip total can be
// any Rial amount. The minor units column is the amount of record; this text
// fills the entered amount, and it must not drop the last Rial digit.
func minorToToman(minor int64) string {
	sign := ""
	if minor < 0 {
		sign = "-"
		minor = -minor
	}
	whole, rial := minor/10, minor%10
	if rial == 0 {
		return sign + strconv.FormatInt(whole, 10)
	}
	return sign + strconv.FormatInt(whole, 10) + "." + strconv.FormatInt(rial, 10)
}

func formatMinorUnits(minor int64) string { return strconv.FormatInt(minor, 10) }

// refusePayrollEntry answers 409 payroll_entry_managed when the entry with the
// raw id was posted by People. Finance routes that change, void, restore or pay
// such an entry call it first; a missing or unreadable entry returns nil so the
// handler reports its own error.
func (h Handler) refusePayrollEntry(c fiber.Ctx, rawID string) error {
	item, err := h.Store.Entry(c.Context(), rawID)
	if err != nil || item.SourceModule == nil || !isPayrollSourceModule(*item.SourceModule) {
		return nil
	}
	return apierr.New(fiber.StatusConflict, apierr.PayrollEntryManaged, ErrPayrollEntryManaged.Error())
}
