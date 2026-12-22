package sales

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// Handler serves the Sales module endpoints under /api/v1/sales.
type Handler struct {
	Store          Store
	DayCloses      DayCloseStore
	Parties        PartyReader
	PaymentMethods PaymentMethodProvider
	Sites          SiteReader
	Accounts       AccountReader
	Boxes          SiteCashBoxReader
	Finance        FinancePoster
	Discrepancies  DiscrepancyWriter
	TipPayouts     TipPayoutStore
	TipFinance     TipPayoutFinance
	TipHours       TipHoursReader
	Auth           identity.Authenticator
}

// RegisterRoutes mounts /sales routes on api (/api/v1).
func (h Handler) RegisterRoutes(api fiber.Router) {
	g := api.Group("/sales")
	g.Get("/payment-methods",
		h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermSalesDayCloseRead, identity.PermSalesChannelsRead),
		h.listPaymentMethods,
	)
	g.Get("/channels",
		h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermSalesDayCloseRead, identity.PermSalesChannelsRead),
		h.listChannels,
	)
	g.Get("/channels/:id", h.Auth.Middleware(identity.PermSalesChannelsRead), h.getChannel)
	g.Post("/channels", h.Auth.Middleware(identity.PermSalesChannelsManage), h.createChannel)
	g.Patch("/channels/:id", h.Auth.Middleware(identity.PermSalesChannelsManage), h.updateChannel)

	g.Get("/sites/:siteId/payment-method-accounts",
		h.Auth.MiddlewareAnyScopedAcrossSites(siteParamScopes, identity.PermSalesDayCloseRead, identity.PermSalesChannelsRead),
		h.listPaymentMethodAccounts,
	)
	g.Put("/sites/:siteId/payment-method-accounts",
		h.Auth.MiddlewareAnyScopedAcrossSites(siteParamScopes, identity.PermSalesChannelsManage, identity.PermSalesDayCloseFinalize),
		h.replacePaymentMethodAccounts,
	)

	g.Get("/tips/balances",
		h.Auth.MiddlewareAnyScopedAcrossSites(siteQueryScopes, identity.PermSalesDayCloseRead),
		h.getTipBalances,
	)
	g.Get("/tips/payouts",
		h.Auth.MiddlewareAnyScopedAcrossSites(siteQueryScopes, identity.PermSalesTipsPayout),
		h.listTipPayouts,
	)
	g.Post("/tips/split-preview",
		h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermSalesTipsPayout),
		h.previewTipSplit,
	)
	g.Post("/tips/payouts",
		h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermSalesTipsPayout),
		h.createTipPayout,
	)

	g.Get("/day-closes",
		h.Auth.MiddlewareAnyScopedAcrossSites(siteQueryScopes, identity.PermSalesDayCloseRead),
		h.listDayCloses,
	)
	g.Get("/day-closes/summary",
		h.Auth.MiddlewareAnyScopedAcrossSites(siteQueryScopes, identity.PermSalesDayCloseRead),
		h.dayCloseSummary,
	)
	g.Get("/day-closes/revenue-summary",
		h.Auth.MiddlewareAnyScopedAcrossSites(siteQueryScopes, identity.PermSalesDayCloseRead),
		h.dayCloseRevenueSummary,
	)
	g.Post("/day-closes",
		h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermSalesDayCloseWrite),
		h.createDayClose,
	)
	g.Get("/day-closes/:id",
		h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermSalesDayCloseRead),
		h.getDayClose,
	)
	g.Patch("/day-closes/:id",
		h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermSalesDayCloseWrite),
		h.updateDayClose,
	)
	g.Post("/day-closes/:id/close",
		h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermSalesDayCloseFinalize),
		h.closeDayClose,
	)
	g.Post("/day-closes/:id/reopen",
		h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermSalesDayCloseReopen),
		h.reopenDayClose,
	)
	g.Get("/day-closes/:id/revisions",
		h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermSalesDayCloseRead),
		h.listDayCloseRevisions,
	)
}

func (h Handler) listPaymentMethods(c fiber.Ctx) error {
	if h.PaymentMethods == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "payment methods unavailable")
	}
	return c.JSON(h.PaymentMethods.PaymentMethods())
}

func (h Handler) listChannels(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales service unavailable")
	}
	includeInactive := false
	if raw := strings.TrimSpace(c.Query("include_inactive")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "include_inactive must be true or false")
		}
		includeInactive = parsed
	}
	channels, err := h.Store.ListChannels(c.Context(), includeInactive)
	if err != nil {
		return salesError(err)
	}
	if err := h.enrichPartyNames(c.Context(), channels); err != nil {
		return salesError(err)
	}
	return c.JSON(channels)
}

func (h Handler) getChannel(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales service unavailable")
	}
	id, err := pathChannelID(c)
	if err != nil {
		return err
	}
	channel, err := h.Store.GetChannel(c.Context(), id)
	if err != nil {
		return salesError(err)
	}
	channels := []Channel{channel}
	if err := h.enrichPartyNames(c.Context(), channels); err != nil {
		return salesError(err)
	}
	return c.JSON(channels[0])
}

type createChannelRequest struct {
	Kind                  string          `json:"kind"`
	Name                  string          `json:"name"`
	PartyID               json.RawMessage `json:"party_id"`
	CommissionBasisPoints json.RawMessage `json:"commission_basis_points"`
	SettlementDelayDays   json.RawMessage `json:"settlement_delay_days"`
	IsActive              *bool           `json:"is_active"`
}

func (h Handler) createChannel(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales service unavailable")
	}
	var req createChannelRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid sales channel body")
	}
	partyID, _, err := parseOptionalUUID(req.PartyID, "party_id")
	if err != nil {
		return err
	}
	commission, _, err := parseOptionalInt32(req.CommissionBasisPoints, "commission_basis_points", apierr.SalesChannelInvalidCommission)
	if err != nil {
		return err
	}
	delay, _, err := parseOptionalInt32(req.SettlementDelayDays, "settlement_delay_days", apierr.SalesChannelInvalidDelay)
	if err != nil {
		return err
	}

	kind := ChannelKind(strings.TrimSpace(req.Kind))
	name, err := validateChannelState(kind, req.Name, partyID, commission, delay)
	if err != nil {
		return salesError(err)
	}
	if err := h.validatePartyExists(c.Context(), partyID); err != nil {
		return err
	}

	created, err := h.Store.CreateChannel(c.Context(), CreateChannelInput{
		Kind:                  kind,
		Name:                  name,
		PartyID:               partyID,
		CommissionBasisPoints: commission,
		SettlementDelayDays:   delay,
		IsActive:              req.IsActive,
	})
	if err != nil {
		return salesError(err)
	}
	channels := []Channel{created}
	if err := h.enrichPartyNames(c.Context(), channels); err != nil {
		return salesError(err)
	}
	return c.Status(fiber.StatusCreated).JSON(channels[0])
}

type patchChannelRequest struct {
	Kind                  *string         `json:"kind"`
	Name                  *string         `json:"name"`
	PartyID               json.RawMessage `json:"party_id"`
	CommissionBasisPoints json.RawMessage `json:"commission_basis_points"`
	SettlementDelayDays   json.RawMessage `json:"settlement_delay_days"`
	IsActive              *bool           `json:"is_active"`
}

func (h Handler) updateChannel(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales service unavailable")
	}
	id, err := pathChannelID(c)
	if err != nil {
		return err
	}
	var req patchChannelRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid sales channel body")
	}

	patch, hasField, err := parsePatchChannel(req)
	if err != nil {
		return err
	}
	if !hasField {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "at least one field is required")
	}

	current, err := h.Store.GetChannel(c.Context(), id)
	if err != nil {
		return salesError(err)
	}
	mergedKind := current.Kind
	if patch.Kind != nil {
		mergedKind = *patch.Kind
	}
	mergedName := current.Name
	if patch.Name != nil {
		mergedName = *patch.Name
	}
	mergedPartyID := current.PartyID
	if patch.SetPartyID {
		mergedPartyID = patch.PartyID
	}
	mergedCommission := current.CommissionBasisPoints
	if patch.SetCommissionBasisPoints {
		mergedCommission = patch.CommissionBasisPoints
	}
	mergedDelay := current.SettlementDelayDays
	if patch.SetSettlementDelayDays {
		mergedDelay = patch.SettlementDelayDays
	}

	if _, err := validateChannelState(mergedKind, mergedName, mergedPartyID, mergedCommission, mergedDelay); err != nil {
		return salesError(err)
	}
	if patch.SetPartyID && patch.PartyID != nil {
		if err := h.validatePartyExists(c.Context(), patch.PartyID); err != nil {
			return err
		}
	}

	updated, err := h.Store.UpdateChannel(c.Context(), id, patch)
	if err != nil {
		return salesError(err)
	}
	channels := []Channel{updated}
	if err := h.enrichPartyNames(c.Context(), channels); err != nil {
		return salesError(err)
	}
	return c.JSON(channels[0])
}

func parsePatchChannel(req patchChannelRequest) (UpdateChannelInput, bool, error) {
	var patch UpdateChannelInput
	hasField := false

	if req.Kind != nil {
		hasField = true
		k := ChannelKind(strings.TrimSpace(*req.Kind))
		if !ValidChannelKind(k) {
			return UpdateChannelInput{}, false, apierr.New(fiber.StatusBadRequest, apierr.SalesChannelInvalidKind, "kind must be dine_in, takeaway, own_delivery, marketplace, or online")
		}
		patch.Kind = &k
	}
	if req.Name != nil {
		hasField = true
		trimmed := strings.TrimSpace(*req.Name)
		patch.Name = &trimmed
	}
	partyID, setParty, err := parseOptionalUUID(req.PartyID, "party_id")
	if err != nil {
		return UpdateChannelInput{}, false, err
	}
	if setParty {
		hasField = true
		patch.SetPartyID = true
		patch.PartyID = partyID
	}
	commission, setComm, err := parseOptionalInt32(req.CommissionBasisPoints, "commission_basis_points", apierr.SalesChannelInvalidCommission)
	if err != nil {
		return UpdateChannelInput{}, false, err
	}
	if setComm {
		hasField = true
		patch.SetCommissionBasisPoints = true
		patch.CommissionBasisPoints = commission
	}
	delay, setDelay, err := parseOptionalInt32(req.SettlementDelayDays, "settlement_delay_days", apierr.SalesChannelInvalidDelay)
	if err != nil {
		return UpdateChannelInput{}, false, err
	}
	if setDelay {
		hasField = true
		patch.SetSettlementDelayDays = true
		patch.SettlementDelayDays = delay
	}
	if req.IsActive != nil {
		hasField = true
		patch.IsActive = req.IsActive
	}
	return patch, hasField, nil
}

func parseOptionalUUID(raw json.RawMessage, field string) (*uuid.UUID, bool, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, false, nil
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return nil, true, nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return nil, false, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, field+" must be a UUID or null")
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, true, nil
	}
	parsed, err := uuid.Parse(s)
	if err != nil || parsed == uuid.Nil {
		return nil, false, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid "+field)
	}
	return &parsed, true, nil
}

func parseOptionalInt32(raw json.RawMessage, field string, code apierr.Code) (*int32, bool, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, false, nil
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return nil, true, nil
	}
	var v int32
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return nil, false, apierr.New(fiber.StatusBadRequest, code, field+" must be an integer or null")
	}
	return &v, true, nil
}

func (h Handler) validatePartyExists(ctx context.Context, partyID *uuid.UUID) error {
	if partyID == nil {
		return nil
	}
	if h.Parties == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "party lookup unavailable")
	}
	exists, err := h.Parties.PartyExists(ctx, *partyID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify party")
	}
	if !exists {
		return apierr.New(fiber.StatusNotFound, apierr.PartyNotFound, "party not found")
	}
	return nil
}

func (h Handler) enrichPartyNames(ctx context.Context, channels []Channel) error {
	if h.Parties == nil || len(channels) == 0 {
		return nil
	}
	seen := make(map[uuid.UUID]struct{})
	ids := make([]uuid.UUID, 0, len(channels))
	for _, ch := range channels {
		if ch.PartyID == nil {
			continue
		}
		if _, dup := seen[*ch.PartyID]; dup {
			continue
		}
		seen[*ch.PartyID] = struct{}{}
		ids = append(ids, *ch.PartyID)
	}
	if len(ids) == 0 {
		return nil
	}
	names, err := h.Parties.PartyNames(ctx, ids)
	if err != nil {
		return err
	}
	for i := range channels {
		if channels[i].PartyID == nil {
			continue
		}
		if name, ok := names[*channels[i].PartyID]; ok {
			n := name
			channels[i].PartyName = &n
		}
	}
	return nil
}

func pathChannelID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid channel id")
	}
	return id, nil
}

func salesError(err error) error {
	var coded *codedError
	var unmapped *UnmappedPaymentMethodError
	switch {
	case errors.As(err, &coded):
		return apierr.New(coded.status, coded.code, coded.message)
	case errors.As(err, &unmapped):
		return apierr.New(fiber.StatusBadRequest, apierr.SalesPaymentMethodAccountMissing, unmapped.Error())
	case errors.Is(err, ErrInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, strings.TrimSpace(strings.TrimPrefix(err.Error(), ErrInvalid.Error()+": ")))
	case errors.Is(err, ErrNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.SalesChannelNotFound, "sales channel not found")
	case errors.Is(err, ErrDayCloseNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.SalesDayCloseNotFound, "day close not found")
	case errors.Is(err, ErrVersionConflict):
		return apierr.New(fiber.StatusConflict, apierr.SalesDayCloseVersionConflict, "day close version conflict")
	case errors.Is(err, ErrMoneyAccountNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.SalesMoneyAccountNotFound, "money account not found")
	case errors.Is(err, ErrTipBoxNotFound):
		return apierr.New(fiber.StatusBadRequest, apierr.SalesTipBoxNotFound, "no active tip box configured for site")
	case errors.Is(err, ErrPeriodClosed):
		return apierr.New(fiber.StatusForbidden, apierr.PeriodClosed, "fiscal period is closed")
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "sales operation failed")
	}
}
