package people

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
)

const maxPayslipTextLength = 500

// payslipJSON is one payslip without its lines. Amounts are Rial minor units as
// text, as in the expenses module, so no digit is lost in a JSON number.
type payslipJSON struct {
	ID                  string  `json:"id"`
	Period              string  `json:"period"`
	EmployeeID          string  `json:"employee_id"`
	PartyID             string  `json:"party_id"`
	EngagementID        string  `json:"engagement_id"`
	Status              string  `json:"status"`
	Version             int64   `json:"version"`
	Currency            string  `json:"currency"`
	Note                *string `json:"note"`
	VoidReason          *string `json:"void_reason"`
	AllowanceMinorUnits string  `json:"allowance_minor_units"`
	GrossMinorUnits     string  `json:"gross_minor_units"`
	KPIBonusMinorUnits  string  `json:"kpi_bonus_minor_units"`
	DeductionMinorUnits string  `json:"deduction_minor_units"`
	NetMinorUnits       string  `json:"net_minor_units"`
}

type payslipLineJSON struct {
	Position         int    `json:"position"`
	Kind             string `json:"kind"`
	Code             string `json:"code"`
	AmountMinorUnits string `json:"amount_minor_units"`
}

type payslipDetailJSON struct {
	payslipJSON
	// AdvanceSettlementMinorUnits is the advance the payslip settles on pay, "0" when none.
	AdvanceSettlementMinorUnits string             `json:"advance_settlement_minor_units"`
	Lines                       []payslipLineJSON  `json:"lines"`
	Finance                     payslipFinanceJSON `json:"finance"`
}

// payslipFinanceJSON is the finance side of an approved payslip. behind is true
// when the People document changed after the approval; source_version is the
// payslip version the entry was posted at.
type payslipFinanceJSON struct {
	EntryID        *string    `json:"entry_id"`
	SourceVersion  *int64     `json:"source_version"`
	PaymentID      *string    `json:"payment_id"`
	MoneyAccountID *string    `json:"money_account_id"`
	PaidAt         *time.Time `json:"paid_at"`
	Behind         bool       `json:"behind"`
}

func payslipFinanceResponse(p Payslip) payslipFinanceJSON {
	return payslipFinanceJSON{
		EntryID:        uuidString(p.FinanceEntryID),
		SourceVersion:  p.FinanceSourceVersion,
		PaymentID:      uuidString(p.FinancePaymentID),
		MoneyAccountID: uuidString(p.MoneyAccountID),
		PaidAt:         p.PaidAt,
		Behind:         p.Behind(),
	}
}

func uuidString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	text := id.String()
	return &text
}

func payslipResponse(p Payslip) payslipJSON {
	return payslipJSON{
		ID: p.ID.String(), Period: p.Period, EmployeeID: p.EmployeeID,
		PartyID: p.PartyID.String(), EngagementID: p.EngagementID.String(),
		Status: p.Status, Version: p.Version, Currency: PayslipCurrency,
		Note: p.Note, VoidReason: p.VoidReason,
		AllowanceMinorUnits: formatMinor(p.AllowanceMinor),
		GrossMinorUnits:     formatMinor(p.GrossMinor),
		KPIBonusMinorUnits:  formatMinor(p.KPIBonusMinor),
		DeductionMinorUnits: formatMinor(p.DeductionMinor),
		NetMinorUnits:       formatMinor(p.NetMinor),
	}
}

func payslipDetailResponse(p Payslip) payslipDetailJSON {
	lines := make([]payslipLineJSON, 0, len(p.Lines))
	for _, line := range p.Lines {
		lines = append(lines, payslipLineJSON{
			Position: line.Position, Kind: line.Kind, Code: line.Code,
			AmountMinorUnits: formatMinor(line.AmountMinor),
		})
	}
	return payslipDetailJSON{
		payslipJSON:                 payslipResponse(p),
		AdvanceSettlementMinorUnits: formatMinor(p.AdvanceSettlementMinor),
		Lines:                       lines,
		Finance:                     payslipFinanceResponse(p),
	}
}

func (h Handler) payslipsUnavailable(c fiber.Ctx) error {
	return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "people payslips are unavailable")
}

func (h Handler) listPayslips(c fiber.Ctx) error {
	if h.Payslips == nil {
		return h.payslipsUnavailable(c)
	}
	period := c.Query("period")
	if !ValidPeriod(period) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "period must be YYYY-MM")
	}
	var allowedParties map[uuid.UUID]struct{}
	if rawSite := strings.TrimSpace(c.Query("site_id")); rawSite != "" {
		siteID, err := uuid.Parse(rawSite)
		if err != nil || siteID == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "site_id must be a UUID")
		}
		if h.SiteParties != nil {
			ids, err := h.SiteParties.PartyIDsBySite(c.Context(), siteID)
			if err != nil {
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to filter payslips by site")
			}
			allowedParties = make(map[uuid.UUID]struct{}, len(ids))
			for _, id := range ids {
				allowedParties[id] = struct{}{}
			}
		}
	}
	items, err := h.Payslips.ListPayslips(c.Context(), period)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load payslips")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	list := make([]payslipJSON, 0, len(items))
	for _, item := range items {
		if allowedParties != nil {
			if _, ok := allowedParties[item.PartyID]; !ok {
				continue
			}
		}
		list = append(list, payslipResponse(item))
	}
	return c.JSON(fiber.Map{"period": period, "payslips": list})
}

func (h Handler) getPayslip(c fiber.Ctx) error {
	if h.Payslips == nil {
		return h.payslipsUnavailable(c)
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid id")
	}
	item, err := h.Payslips.GetPayslip(c.Context(), id)
	if err != nil {
		return payslipError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(payslipDetailResponse(item))
}

type generateRequest struct {
	Period string `json:"period"`
}

func (h Handler) generatePayslips(c fiber.Ctx) error {
	if h.Payslips == nil {
		return h.payslipsUnavailable(c)
	}
	var request generateRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be {period}")
	}
	if !ValidPeriod(request.Period) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "period must be YYYY-MM")
	}
	result, err := h.Payslips.GeneratePayslips(c.Context(), request.Period, identity.Subject(c))
	if err != nil {
		return payslipError(c, err)
	}
	return c.JSON(result)
}

type payslipEditRequest struct {
	Version int64   `json:"version"`
	Note    *string `json:"note"`
}

func (h Handler) updatePayslip(c fiber.Ctx) error {
	if h.Payslips == nil {
		return h.payslipsUnavailable(c)
	}
	id, err := payslipTarget(c)
	if err != nil {
		return err
	}
	var request payslipEditRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil || request.Version < 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be {version, note}")
	}
	note := normalizedNote(request.Note)
	if note != nil && utf8.RuneCountInString(*note) > maxPayslipTextLength {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "note is at most 500 characters")
	}
	item, err := h.Payslips.UpdatePayslipNote(c.Context(), id, request.Version, note, identity.Subject(c))
	if err != nil {
		return payslipError(c, err)
	}
	return c.JSON(payslipMutationResponse(c.Context(), item))
}

type versionRequest struct {
	Version int64 `json:"version"`
}

func (h Handler) approvePayslip(c fiber.Ctx) error {
	if h.Payslips == nil {
		return h.payslipsUnavailable(c)
	}
	id, err := payslipTarget(c)
	if err != nil {
		return err
	}
	var request versionRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil || request.Version < 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be {version}")
	}
	if h.PaymentGate == nil {
		return h.payslipsUnavailable(c)
	}
	if err := h.PaymentGate.CheckEntryPermission(c.Context(), PermPayslipApprove); err != nil {
		return err
	}
	item, err := h.Payslips.ApprovePayslip(c.Context(), id, request.Version, identity.Subject(c))
	if err != nil {
		return payslipError(c, err)
	}
	return c.JSON(payslipMutationResponse(c.Context(), item))
}

type voidRequest struct {
	Version int64  `json:"version"`
	Reason  string `json:"reason"`
}

func (h Handler) voidPayslip(c fiber.Ctx) error {
	if h.Payslips == nil {
		return h.payslipsUnavailable(c)
	}
	id, err := payslipTarget(c)
	if err != nil {
		return err
	}
	var request voidRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil || request.Version < 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be {version, reason}")
	}
	reason := strings.TrimSpace(request.Reason)
	if reason == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.ReasonRequired, "reason is required to void a payslip")
	}
	if utf8.RuneCountInString(reason) > maxPayslipTextLength {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidReason, "reason is at most 500 characters")
	}
	if h.PaymentGate == nil {
		return h.payslipsUnavailable(c)
	}
	if err := h.PaymentGate.CheckEntryPermission(c.Context(), PermPayslipVoid); err != nil {
		return err
	}
	item, err := h.Payslips.VoidPayslip(c.Context(), id, request.Version, reason, identity.Subject(c))
	if err != nil {
		return payslipError(c, err)
	}
	return c.JSON(payslipMutationResponse(c.Context(), item))
}

type payRequest struct {
	Version        int64  `json:"version"`
	MoneyAccountID string `json:"money_account_id"`
	Method         string `json:"method"`
}

// payPayslip settles an approved payslip's net pay from a money account. The
// gate checks finance.payments.record on the account's site and the amount limit
// before anything is written; the store repeats the status and version checks.
func (h Handler) payPayslip(c fiber.Ctx) error {
	if h.Payslips == nil {
		return h.payslipsUnavailable(c)
	}
	id, err := payslipTarget(c)
	if err != nil {
		return err
	}
	var request payRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil || request.Version < 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be {version, money_account_id, method}")
	}
	accountID, err := uuid.Parse(strings.TrimSpace(request.MoneyAccountID))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "money_account_id must be a UUID")
	}
	if h.PaymentGate == nil {
		return h.payslipsUnavailable(c)
	}
	current, err := h.Payslips.GetPayslip(c.Context(), id)
	if err != nil {
		return payslipError(c, err)
	}
	settled, err := h.Payslips.AdvanceSettlementMinor(c.Context(), id)
	if err != nil {
		return payslipError(c, err)
	}
	// The cash paid is the net pay less the advance settlement the payslip carries.
	cashMinor := current.NetMinor - settled
	if settled > 0 && cashMinor <= 0 {
		return payslipError(c, ErrPayslipNetNotPayable)
	}
	if err := h.PaymentGate.CheckPayslipPayment(c.Context(), accountID, cashMinor, request.Method); err != nil {
		return err
	}
	item, err := h.Payslips.PayPayslip(c.Context(), id, request.Version, accountID, request.Method, identity.Subject(c))
	if err != nil {
		return payslipError(c, err)
	}
	return c.JSON(payslipMutationResponse(c.Context(), item))
}

type voidPaymentRequest struct {
	Version int64  `json:"version"`
	Reason  string `json:"reason"`
}

// payslipStateJSON is what a caller without people.payroll.read gets back from an
// action on a payslip: its identity and status, with no amounts and no person.
type payslipStateJSON struct {
	ID      string `json:"id"`
	Period  string `json:"period"`
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

// payslipMutationResponse answers an edit or a money action on a payslip. A caller
// with people.payroll.read gets the full payslip; any other caller gets its state only.
func payslipMutationResponse(ctx context.Context, item Payslip) any {
	if allowed, err := identity.ContextHasPermission(ctx, identity.PermPeoplePayrollRead); err != nil || !allowed {
		return payslipStateJSON{ID: item.ID.String(), Period: item.Period, Status: item.Status, Version: item.Version}
	}
	return payslipDetailResponse(item)
}

// voidPayslipPayment reverses a paid payslip's payment. The route needs people.manage;
// the gate checks finance.payments.void on the payment's site, the rule a finance
// payment void uses.
func (h Handler) voidPayslipPayment(c fiber.Ctx) error {
	if h.Payslips == nil {
		return h.payslipsUnavailable(c)
	}
	id, err := payslipTarget(c)
	if err != nil {
		return err
	}
	var request voidPaymentRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil || request.Version < 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be {version, reason}")
	}
	reason := strings.TrimSpace(request.Reason)
	if reason == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.ReasonRequired, "reason is required to void a payment")
	}
	if utf8.RuneCountInString(reason) > maxPayslipTextLength {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidReason, "reason is at most 500 characters")
	}
	if h.PaymentGate == nil {
		return h.payslipsUnavailable(c)
	}
	current, err := h.Payslips.GetPayslip(c.Context(), id)
	if err != nil {
		return payslipError(c, err)
	}
	if current.Status != PayslipPaid || current.FinancePaymentID == nil {
		return payslipError(c, ErrPayslipNotPaid)
	}
	if err := h.PaymentGate.CheckPayslipPaymentVoid(c.Context(), *current.FinancePaymentID); err != nil {
		return err
	}
	item, err := h.Payslips.VoidPayslipPayment(c.Context(), id, request.Version, reason, identity.Subject(c))
	if err != nil {
		return payslipError(c, err)
	}
	return c.JSON(payslipMutationResponse(c.Context(), item))
}

// fractionalItemJSON is one amount that is not a whole Toman. Value is the stored
// amount; a caller without people.payroll.read gets the item without it.
type fractionalItemJSON struct {
	Source string `json:"source"`
	ID     string `json:"id"`
	Field  string `json:"field"`
	Value  string `json:"value,omitempty"`
}

func fractionalItemsResponse(ctx context.Context, items []FractionalItem) []fractionalItemJSON {
	allowed, err := identity.ContextHasPermission(ctx, identity.PermPeoplePayrollRead)
	canSeeAmounts := err == nil && allowed
	out := make([]fractionalItemJSON, 0, len(items))
	for _, item := range items {
		entry := fractionalItemJSON{Source: item.Source, ID: item.ID, Field: item.Field}
		if canSeeAmounts {
			entry.Value = item.Value
		}
		out = append(out, entry)
	}
	return out
}

// payslipTarget reads the :id path parameter.
func payslipTarget(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid id")
	}
	return id, nil
}

func normalizedNote(note *string) *string {
	if note == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*note)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// payslipError maps the payslip store errors to HTTP responses.
func payslipError(c fiber.Ctx, err error) error {
	var conflict *revisions.VersionConflictError
	var fractional *FractionalTomanError
	switch {
	case errors.As(err, &fractional):
		return middleware.RespondError(c, fiber.StatusUnprocessableEntity, apierr.FractionalToman, "some amounts are not whole Toman; no payslip was made; correct each listed amount and generate again", fiber.Map{"items": fractionalItemsResponse(c.Context(), fractional.Items)})
	case errors.Is(err, ErrPayslipNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.PayslipNotFound, "payslip not found")
	case errors.Is(err, ErrPayslipNotDraft):
		return apierr.New(fiber.StatusConflict, apierr.PayslipNotDraft, "only a draft payslip can change")
	case errors.Is(err, ErrPayslipNotVoidable), errors.Is(err, revisions.ErrTerminalState):
		return apierr.New(fiber.StatusConflict, apierr.PayslipNotVoidable, "this payslip cannot be voided in its status")
	case errors.As(err, &conflict):
		return middleware.RespondError(c, fiber.StatusConflict, apierr.VersionConflict, "the payslip changed since it was read; reload and try again", fiber.Map{"current_version": conflict.Current})
	case errors.Is(err, ErrPayslipNetNotPayable):
		return apierr.New(fiber.StatusConflict, apierr.PayslipNetNotPayable, "the net pay is zero or negative, so it cannot be paid")
	case errors.Is(err, ErrPayslipNotApproved):
		return apierr.New(fiber.StatusConflict, apierr.PayslipNotApproved, "only an approved payslip can be paid")
	case errors.Is(err, ErrPayslipNotPaid):
		return apierr.New(fiber.StatusConflict, apierr.PayslipNotPaid, "only a paid payslip can have its payment reversed")
	case errors.Is(err, ErrPayslipPaymentAlreadyVoided):
		return apierr.New(fiber.StatusConflict, apierr.PaymentAlreadyVoided, "the payslip's payment is already voided")
	case errors.Is(err, ErrPayslipPeriodClosed):
		return apierr.New(fiber.StatusForbidden, apierr.PeriodClosed, "the fiscal period of the payment is closed")
	case errors.Is(err, ErrPayrollCategoryMissing):
		return apierr.New(fiber.StatusConflict, apierr.PayrollCategoryMissing, "the organization has no active salary category with nature staff")
	case errors.Is(err, ErrPayslipEntryHasPayments):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseHasActivePayments, "the payslip's entry has active payments; void them first")
	case errors.Is(err, ErrFinanceUnavailable):
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "finance is unavailable for payslips")
	case errors.Is(err, ErrPayslipPeriod):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "period must be YYYY-MM")
	case errors.Is(err, ErrAdvanceFractionalToman):
		return apierr.New(fiber.StatusBadRequest, apierr.FractionalToman, err.Error())
	case errors.Is(err, ErrAdvanceAmountInvalid), errors.Is(err, ErrAdvanceSettlementInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, err.Error())
	case errors.Is(err, ErrAdvanceNotStaff):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPeopleRecord, "the advance party is not a staff member")
	case errors.Is(err, ErrAdvanceCategoryMissing):
		return apierr.New(fiber.StatusConflict, apierr.AdvanceCategoryMissing, "the organization has no active staff advance category with nature financing")
	case errors.Is(err, ErrAdvanceSettlementExceedsOpen):
		return apierr.New(fiber.StatusConflict, apierr.AdvanceSettlementExceedsOpen, "the settlement is more than the party owes on its current account")
	case errors.Is(err, ErrWorkPayBlocked):
		return apierr.New(fiber.StatusConflict, apierr.Conflict, "the work logs of this period cannot be priced: check each hourly or daily engagement's rate and dates")
	case errors.Is(err, ErrInvalidDocument):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPeopleRecord, "the stored People document is invalid")
	}
	return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to save payslips")
}
