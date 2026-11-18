// Package planlimits is the port a module calls before a write that a plan
// limit can refuse (ADR-061). It is consumer-side: modules depend on this
// package only. The Postgres implementation lives in the entitlements module,
// which imports no product module.
//
// A module supplies the usage count of the meters it owns as a Usage function
// and counts its own rows. No module reads another module's tables, and the
// usage projection in the metering module is not the source of these checks:
// it has no monthly expenses dimension, and it records no seats or storage.
//
// Concurrency. AdmitTx runs in the caller's transaction. It locks the
// organization's subscription row FOR UPDATE before it counts, so the checked
// writes of one organization run one at a time, and each counts the rows the
// earlier ones committed. Admit does not lock. It is for a write that happens
// outside the database, such as a file upload, so concurrent writes can pass
// the same limit together.
package planlimits

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// Meter names one quantity a plan limits. The values are the names the plan
// response and the 403 body use.
type Meter string

const (
	// MeterSeats counts the subjects that hold at least one Falak role in the
	// organization. A grant to a subject who holds none takes a new seat.
	MeterSeats Meter = "seats"
	// MeterActiveItems counts the active inventory items.
	MeterActiveItems Meter = "active_items"
	// MeterExpensesPerMonth counts the expenses created in the current calendar
	// month, in UTC.
	MeterExpensesPerMonth Meter = "expenses_per_month"
	// MeterStorageBytes sums the bytes of the stored expense files.
	MeterStorageBytes Meter = "storage_bytes"
)

// Meters returns every meter in the order the plan response lists them.
func Meters() []Meter {
	return []Meter{MeterSeats, MeterActiveItems, MeterExpensesPerMonth, MeterStorageBytes}
}

// ErrorCode is the error field of the 403 body a refused write returns.
const ErrorCode = "plan_limit_reached"

var (
	// ErrLimitReached matches every refusal by a plan limit.
	ErrLimitReached = errors.New("plan limit reached")
	// ErrNoUsage is returned when a check or a plan read has no usage counter
	// for a meter. The write is refused rather than admitted without a count.
	ErrNoUsage = errors.New("planlimits: no usage counter for meter")
)

// Querier is the read side of *sql.DB and *sql.Tx. A usage count runs on the
// caller's transaction when there is one, so it sees the lock holder's view.
type Querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Usage counts the organization's current use of one meter, before the write
// that is being checked.
type Usage func(ctx context.Context, q Querier, orgID uuid.UUID) (int64, error)

// Usages maps each meter to its counter. The plan read asks it for every meter.
type Usages map[Meter]Usage

// Limits is the port a module calls before a write.
type Limits interface {
	// AdmitTx checks that adding delta units of meter fits the organization's
	// plan. It runs inside the caller's transaction, locks the subscription row,
	// counts the usage with used and refuses with a *LimitError when used+delta
	// is over the limit. It returns nil when the organization has no
	// subscription or its plan leaves the meter unlimited.
	AdmitTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, meter Meter, delta int64, used Usage) error
	// Admit checks the same limit for a write that has no transaction of its
	// own. It does not lock, so concurrent writes can pass the limit together.
	Admit(ctx context.Context, orgID uuid.UUID, meter Meter, delta int64, used Usage) error
}

// LimitError is the refusal of a write by a plan limit. Limit is the plan's
// cap and Used is the usage before the refused write.
type LimitError struct {
	Meter Meter
	Limit int64
	Used  int64
}

// Error describes the refusal.
func (e *LimitError) Error() string {
	return fmt.Sprintf("plan limit reached for %s: %d used of %d", e.Meter, e.Used, e.Limit)
}

// Unwrap makes errors.Is(err, ErrLimitReached) match every LimitError.
func (e *LimitError) Unwrap() error {
	return ErrLimitReached
}

// ResponseBody is the JSON body of the 403 response. Its fields are declared
// in the order the API documents them, so the encoded text keeps that order.
type ResponseBody struct {
	Error string `json:"error"`
	Meter string `json:"meter"`
	Limit int64  `json:"limit"`
	Used  int64  `json:"used"`
}

// ResponseBody returns the 403 body for this refusal, for example
// {"error":"plan_limit_reached","meter":"active_items","limit":5,"used":5}.
func (e *LimitError) ResponseBody() ResponseBody {
	return ResponseBody{Error: ErrorCode, Meter: string(e.Meter), Limit: e.Limit, Used: e.Used}
}

// Decide admits delta units when used+delta is within limit, and returns a
// *LimitError otherwise. A nil limit is unlimited and always admits.
func Decide(meter Meter, limit *int64, used, delta int64) error {
	if limit == nil || used+delta <= *limit {
		return nil
	}
	return &LimitError{Meter: meter, Limit: *limit, Used: used}
}
