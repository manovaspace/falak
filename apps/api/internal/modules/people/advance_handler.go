package people

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// registerAdvanceRoutes mounts the staff advance routes (#546). Writes need
// people.manage and people.payroll.read; the summary read needs people.payroll.read.
func (h Handler) registerAdvanceRoutes(api fiber.Router) {
	manage := h.Auth.Middleware(identity.PermPeopleManage)
	payrollRead := h.Auth.Middleware(identity.PermPeoplePayrollRead)
	api.Get("/people/advances/summary", payrollRead, h.getAdvanceSummary)
	api.Post("/people/advances", manage, payrollRead, h.recordAdvance)
	api.Put("/people/payslips/:id/advance-settlement", manage, payrollRead, h.setAdvanceSettlement)
}

type advanceSummaryJSON struct {
	PartyID             string  `json:"party_id"`
	EmployeeID          *string `json:"employee_id"`
	Linked              bool    `json:"linked"`
	UnsettledMinorUnits string  `json:"unsettled_minor_units"`
}

// getAdvanceSummary returns the unsettled advance balance owed by the employee
// linked to party_id, in Rial minor units ("0" when none or not linked).
func (h Handler) getAdvanceSummary(c fiber.Ctx) error {
	if h.Payslips == nil {
		return h.payslipsUnavailable(c)
	}
	partyID, err := uuid.Parse(strings.TrimSpace(c.Query("party_id")))
	if err != nil || partyID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "party_id must be a UUID")
	}
	summary, err := h.Payslips.AdvanceSummary(c.Context(), partyID)
	if err != nil {
		return payslipError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(advanceSummaryJSON{
		PartyID:             summary.PartyID.String(),
		EmployeeID:          summary.EmployeeID,
		Linked:              summary.Linked,
		UnsettledMinorUnits: formatMinor(summary.UnsettledMinor),
	})
}

type recordAdvanceRequest struct {
	PartyID          string  `json:"party_id"`
	AmountMinorUnits string  `json:"amount_minor_units"`
	MoneyAccountID   string  `json:"money_account_id"`
	Method           string  `json:"method"`
	PaidAt           *string `json:"paid_at"`
	Note             *string `json:"note"`
}

// advanceJSON is one advance as recorded.
type advanceJSON struct {
	EntryID          string `json:"entry_id"`
	PaymentID        string `json:"payment_id"`
	PartyID          string `json:"party_id"`
	AmountMinorUnits string `json:"amount_minor_units"`
	MoneyAccountID   string `json:"money_account_id"`
	PaidAt           string `json:"paid_at"`
}

// recordAdvance posts an advance: the financing entry and the payment from the money
// account. The route needs people.manage and people.payroll.read; the gate checks
// finance.entries.write, then the account's finance.payments.record on its site and
// the amount limit (#526), the same checks a payslip payment makes.
func (h Handler) recordAdvance(c fiber.Ctx) error {
	if h.Payslips == nil {
		return h.payslipsUnavailable(c)
	}
	var request recordAdvanceRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be {party_id, amount_minor_units, money_account_id, method}")
	}
	partyID, err := uuid.Parse(strings.TrimSpace(request.PartyID))
	if err != nil || partyID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "party_id must be a UUID")
	}
	accountID, err := uuid.Parse(strings.TrimSpace(request.MoneyAccountID))
	if err != nil || accountID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "money_account_id must be a UUID")
	}
	amount, err := parseAdvanceMinor(request.AmountMinorUnits)
	if err != nil {
		return advanceAmountError(err)
	}
	paidAt := time.Now().UTC()
	if request.PaidAt != nil && strings.TrimSpace(*request.PaidAt) != "" {
		parsed, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(*request.PaidAt))
		if parseErr != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "paid_at must be an RFC 3339 instant")
		}
		paidAt = parsed.UTC()
	}
	note := normalizedNote(request.Note)
	if note != nil && utf8.RuneCountInString(*note) > maxPayslipTextLength {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "note is at most 500 characters")
	}
	if h.PaymentGate == nil {
		return h.payslipsUnavailable(c)
	}
	if err := h.PaymentGate.CheckEntryPermission(c.Context(), identity.PermFinanceEntriesWrite); err != nil {
		return err
	}
	if err := h.PaymentGate.CheckPayslipPayment(c.Context(), accountID, amount, request.Method); err != nil {
		return err
	}
	result, err := h.Payslips.RecordAdvance(c.Context(), NewAdvance{
		PartyID: partyID, AmountMinor: amount, MoneyAccountID: accountID,
		Method: request.Method, PaidAt: paidAt, Note: note,
	}, identity.Subject(c))
	if err != nil {
		return payslipError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(advanceJSON{
		EntryID:          result.EntryID.String(),
		PaymentID:        result.PaymentID.String(),
		PartyID:          result.PartyID.String(),
		AmountMinorUnits: formatMinor(result.AmountMinor),
		MoneyAccountID:   result.MoneyAccountID.String(),
		PaidAt:           result.PaidAt.Format(time.RFC3339),
	})
}

type advanceSettlementRequest struct {
	Version          int64  `json:"version"`
	AmountMinorUnits string `json:"amount_minor_units"`
}

// setAdvanceSettlement sets how much of an advance a draft payslip settles on pay.
// Zero removes it. The route needs people.manage and people.payroll.read, and the
// gate checks finance.entries.write, the same permission that approves the payslip.
func (h Handler) setAdvanceSettlement(c fiber.Ctx) error {
	if h.Payslips == nil {
		return h.payslipsUnavailable(c)
	}
	id, err := payslipTarget(c)
	if err != nil {
		return err
	}
	var request advanceSettlementRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil || request.Version < 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be {version, amount_minor_units}")
	}
	amount, err := parseSettlementMinor(request.AmountMinorUnits)
	if err != nil {
		return advanceAmountError(err)
	}
	if h.PaymentGate == nil {
		return h.payslipsUnavailable(c)
	}
	if err := h.PaymentGate.CheckEntryPermission(c.Context(), identity.PermFinanceEntriesWrite); err != nil {
		return err
	}
	item, err := h.Payslips.SetAdvanceSettlement(c.Context(), id, request.Version, amount, identity.Subject(c))
	if err != nil {
		return payslipError(c, err)
	}
	// The detail carries advance_settlement_minor_units, the same value a reload reads.
	return c.JSON(payslipDetailResponse(item))
}

func advanceAmountError(err error) error {
	if errors.Is(err, ErrAdvanceFractionalToman) {
		return apierr.New(fiber.StatusBadRequest, apierr.FractionalToman, err.Error())
	}
	return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, err.Error())
}

// parseAdvanceMinor reads an advance amount in Rial minor units: a positive whole Toman.
func parseAdvanceMinor(raw string) (int64, error) {
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || value <= 0 || value > maxTomanAmount*minorUnitsPerToman {
		return 0, ErrAdvanceAmountInvalid
	}
	if !isWholeTomanMinor(value) {
		return 0, ErrAdvanceFractionalToman
	}
	return value, nil
}

// parseSettlementMinor reads a settlement amount: zero removes it, otherwise a whole Toman.
func parseSettlementMinor(raw string) (int64, error) {
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || value < 0 || value > maxTomanAmount*minorUnitsPerToman {
		return 0, ErrAdvanceSettlementInvalid
	}
	if value > 0 && !isWholeTomanMinor(value) {
		return 0, ErrAdvanceFractionalToman
	}
	return value, nil
}
