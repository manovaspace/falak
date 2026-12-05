// Package periods serves the fiscal period routes of the ledger (ADR-088,
// manovaspace/falak#835): close and reopen a Jalali month of the organization.
//
//	POST /api/v1/finance/periods/{year}/{month}/close   finance.periods.close
//	POST /api/v1/finance/periods/{year}/{month}/reopen  finance.periods.reopen
//
// Closing a month refuses later postings into it. It does not block on open
// discrepancies: the response carries them as a warning.
package periods

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
	ledgerstore "github.com/manovaspace/falak/apps/api/internal/modules/ledger/store"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

const (
	minJalaliYear = 1300
	maxJalaliYear = 1700

	// WarningOpenDiscrepancies is the code of the close warning for open
	// discrepancies of the organization.
	WarningOpenDiscrepancies = "open_discrepancies"
)

// Store closes and reopens fiscal periods. ledger/store.PeriodStore implements it.
type Store interface {
	Close(ctx context.Context, month ledger.JalaliMonth, actor string, now time.Time) (ledgerstore.Period, bool, error)
	Reopen(ctx context.Context, month ledger.JalaliMonth, actor string, now time.Time) (ledgerstore.Period, error)
}

// OpenDiscrepancies counts the open discrepancies of the organization. The
// discrepancies module answers it; ledger SQL never reads its tables.
type OpenDiscrepancies interface {
	OpenDiscrepancyCount(ctx context.Context) (int, error)
}

// Handler mounts the fiscal period routes. A nil Store answers 503. A nil
// Discrepancies leaves out the open-discrepancy warning.
type Handler struct {
	Store         Store
	Discrepancies OpenDiscrepancies
	Auth          identity.Authenticator
	Now           func() time.Time
}

// RegisterRoutes mounts the routes on api. The caller's /api/v1/finance prefix
// middleware (authentication, module entitlement) runs first.
func (h Handler) RegisterRoutes(api fiber.Router) {
	api.Post("/finance/periods/:year/:month/close", h.Auth.Middleware(identity.PermFinancePeriodsClose), h.closePeriod)
	api.Post("/finance/periods/:year/:month/reopen", h.Auth.Middleware(identity.PermFinancePeriodsReopen), h.reopenPeriod)
}

// PeriodJSON is one fiscal period in a response.
type PeriodJSON struct {
	JalaliYear  int        `json:"jalali_year"`
	JalaliMonth int        `json:"jalali_month"`
	Status      string     `json:"status"`
	ClosedAt    *time.Time `json:"closed_at"`
	ClosedBy    *string    `json:"closed_by"`
	ReopenedAt  *time.Time `json:"reopened_at"`
	ReopenedBy  *string    `json:"reopened_by"`
}

// WarningJSON is a non-blocking warning returned with a successful close.
type WarningJSON struct {
	Code  string `json:"code"`
	Count int    `json:"count"`
}

// CloseResponse is the body of a close. Changed is false when the month was
// already closed; the stored period is returned either way.
type CloseResponse struct {
	Period   PeriodJSON    `json:"period"`
	Changed  bool          `json:"changed"`
	Warnings []WarningJSON `json:"warnings"`
}

// ReopenResponse is the body of a reopen.
type ReopenResponse struct {
	Period PeriodJSON `json:"period"`
}

func (h Handler) closePeriod(c fiber.Ctx) error {
	month, err := parseMonth(c)
	if err != nil {
		return err
	}
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "fiscal periods are not configured")
	}
	period, changed, err := h.Store.Close(c.Context(), month, identity.Subject(c), h.now())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to close the fiscal period")
	}
	warnings := []WarningJSON{}
	if h.Discrepancies != nil {
		open, err := h.Discrepancies.OpenDiscrepancyCount(c.Context())
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to count open discrepancies")
		}
		if open > 0 {
			warnings = append(warnings, WarningJSON{Code: WarningOpenDiscrepancies, Count: open})
		}
	}
	return c.JSON(CloseResponse{Period: periodJSON(period), Changed: changed, Warnings: warnings})
}

func (h Handler) reopenPeriod(c fiber.Ctx) error {
	month, err := parseMonth(c)
	if err != nil {
		return err
	}
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "fiscal periods are not configured")
	}
	period, err := h.Store.Reopen(c.Context(), month, identity.Subject(c), h.now())
	if errors.Is(err, ledgerstore.ErrPeriodNotClosed) {
		return apierr.New(fiber.StatusConflict, apierr.Conflict, err.Error())
	}
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to reopen the fiscal period")
	}
	return c.JSON(ReopenResponse{Period: periodJSON(period)})
}

func (h Handler) now() time.Time {
	if h.Now != nil {
		return h.Now().UTC()
	}
	return time.Now().UTC()
}

func parseMonth(c fiber.Ctx) (ledger.JalaliMonth, error) {
	year, err := strconv.Atoi(c.Params("year"))
	if err != nil || year < minJalaliYear || year > maxJalaliYear {
		return ledger.JalaliMonth{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "fiscal period year must be a Jalali year between 1300 and 1700")
	}
	month, err := strconv.Atoi(c.Params("month"))
	if err != nil || month < 1 || month > 12 {
		return ledger.JalaliMonth{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "fiscal period month must be between 1 and 12")
	}
	return ledger.JalaliMonth{Year: year, Month: month}, nil
}

func periodJSON(p ledgerstore.Period) PeriodJSON {
	status := "open"
	if p.Closed {
		status = "closed"
	}
	return PeriodJSON{
		JalaliYear:  p.Month.Year,
		JalaliMonth: p.Month.Month,
		Status:      status,
		ClosedAt:    p.ClosedAt,
		ClosedBy:    optionalString(p.ClosedBy),
		ReopenedAt:  p.ReopenedAt,
		ReopenedBy:  optionalString(p.ReopenedBy),
	}
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
