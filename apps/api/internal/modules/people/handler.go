package people

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// Persister is the storage the handler needs. *Store implements it; a nil
// Persister answers 503 so the route table stays complete without a database.
type Persister interface {
	Get(ctx context.Context) (State, bool, error)
	Put(ctx context.Context, expected int64, data []byte, actor string) (State, error)
}

// SitePartyReader resolves party IDs linked to a site (via engagements).
type SitePartyReader interface {
	PartyIDsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error)
}

// Handler serves GET and PUT /api/v1/people/state.
type Handler struct {
	Store Persister
	// Payslips serves /people/payslips. nil answers 503, like Store.
	Payslips PayslipPersister
	// PaymentGate checks the finance permissions a payslip approval, void or
	// payment needs. nil refuses those actions.
	PaymentGate PaymentGate
	// WorkLogs serves /people/work-logs and /people/engagement-rates. nil answers 503.
	WorkLogs    WorkLogPersister
	SiteParties SitePartyReader
	Auth        identity.Authenticator
}

// Response is the document with its version. State is null until the first
// save, so the web can start from its own defaults without a write.
type Response struct {
	Version   int64           `json:"version"`
	State     json.RawMessage `json:"state"`
	UpdatedBy string          `json:"updated_by,omitempty"`
	UpdatedAt *time.Time      `json:"updated_at,omitempty"`
}

type saveRequest struct {
	// Version is the version the caller read; 0 when it read none.
	Version int64           `json:"version"`
	State   json.RawMessage `json:"state"`
}

// RegisterRoutes mounts the routes. The module guard runs first in the route
// table (httpapi), so a disabled module answers module_not_enabled before the
// permission check here.
func (h Handler) RegisterRoutes(api fiber.Router) {
	// The state document holds every employee's pay (base wage, allowances and
	// deductions), so a read or a save needs people.payroll.read as well as
	// people.manage. The two permissions do not imply each other (#639), so both
	// middlewares run in turn; each one checks its own permission.
	manage := h.Auth.Middleware(identity.PermPeopleManage)
	payrollRead := h.Auth.Middleware(identity.PermPeoplePayrollRead)
	api.Get("/people/state", manage, payrollRead, h.get)
	api.Put("/people/state", manage, payrollRead, h.put)
	// Payslips show amounts, so every read needs people.payroll.read: a member
	// without it is refused, and gets no amounts or persons.
	api.Get("/people/payslips", h.Auth.Middleware(identity.PermPeoplePayrollRead), h.listPayslips)
	api.Post("/people/payslips/generate", h.Auth.Middleware(identity.PermPeopleManage), h.generatePayslips)
	api.Get("/people/payslips/:id", h.Auth.Middleware(identity.PermPeoplePayrollRead), h.getPayslip)
	api.Patch("/people/payslips/:id", h.Auth.Middleware(identity.PermPeopleManage), h.updatePayslip)
	api.Post("/people/payslips/:id/approve", h.Auth.Middleware(identity.PermPeopleManage), h.approvePayslip)
	api.Post("/people/payslips/:id/pay", h.Auth.Middleware(identity.PermPeopleManage), h.payPayslip)
	api.Post("/people/payslips/:id/void", h.Auth.Middleware(identity.PermPeopleManage), h.voidPayslip)
	api.Post("/people/payslips/:id/payment/void", h.Auth.Middleware(identity.PermPeopleManage), h.voidPayslipPayment)
	h.registerWorkLogRoutes(api)
	h.registerAdvanceRoutes(api)
}

func (h Handler) get(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "people is unavailable")
	}
	state, ok, err := h.Store.Get(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load people records")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	if !ok {
		return c.JSON(Response{Version: 0, State: json.RawMessage("null")})
	}
	return c.JSON(responseFor(state))
}

func (h Handler) put(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "people is unavailable")
	}
	var request saveRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be {version, state}")
	}
	if request.Version < 0 {
		return apierr.New(fiber.StatusBadRequest, apierr.VersionConflict, "version must be 0 or the version last read")
	}
	// The link fields are read-only: a client that writes back what it read must
	// not store them, so they are removed before the document is checked and saved.
	state := withoutPartyLinks(request.State)
	if err := Validate(state); err != nil {
		var fractional *FractionalTomanError
		if errors.As(err, &fractional) {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.FractionalToman, "some amounts are not whole Toman; change each listed amount to a whole number of Toman", fiber.Map{"items": fractional.Items})
		}
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPeopleRecord, strings.TrimPrefix(err.Error(), ErrInvalidDocument.Error()+": "))
	}
	saved, err := h.Store.Put(c.Context(), request.Version, state, identity.Subject(c))
	var conflict *ErrVersionConflict
	switch {
	case errors.As(err, &conflict):
		return middleware.RespondError(c, fiber.StatusConflict, apierr.VersionConflict, "the record changed since it was read; reload and try again", fiber.Map{"current_version": conflict.Current})
	case errors.Is(err, ErrEmployeeSubjectLinked):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPeopleRecord, "an employee's account is already linked to another party")
	case err != nil:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to save people records")
	}
	c.Set(fiber.HeaderETag, strconv.Quote(strconv.FormatInt(saved.Version, 10)))
	return c.JSON(responseFor(saved))
}

// responseFor answers with the stored document. Each employee carries its
// read-only party_id and engagement_id from the links, so a client can replace its
// copy with the answer of a save as well as of a read.
func responseFor(state State) Response {
	updated := state.UpdatedAt
	return Response{Version: state.Version, State: withPartyLinks(state.Data, state.Links), UpdatedBy: state.UpdatedBy, UpdatedAt: &updated}
}
