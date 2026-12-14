package expenses

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

func (h Handler) listReferenceUnits(c fiber.Ctx) error {
	items, err := h.Store.ListReferenceUnits(c.Context())
	if err != nil {
		if errors.Is(err, errRatesUnavailable) {
			return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, err.Error())
		}
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list reference units")
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h Handler) listRateQuotes(c fiber.Ctx) error {
	filter := RateQuoteFilter{
		UnitCode: strings.TrimSpace(c.Query("unit")),
		Limit:    50,
		Offset:   0,
	}
	if rawFrom := strings.TrimSpace(c.Query("from")); rawFrom != "" {
		from, err := parseFilterTime(rawFrom, false)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD or an ISO-8601 instant")
		}
		filter.From = &from
	}
	if rawTo := strings.TrimSpace(c.Query("to")); rawTo != "" {
		to, err := parseFilterTime(rawTo, true)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD or an ISO-8601 instant")
		}
		filter.To = &to
	}
	if rawLimit := strings.TrimSpace(c.Query("limit")); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil || limit < 1 || limit > 200 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, "limit must be between 1 and 200")
		}
		filter.Limit = limit
	}
	if rawOffset := strings.TrimSpace(c.Query("offset")); rawOffset != "" {
		offset, err := strconv.Atoi(rawOffset)
		if err != nil || offset < 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, "offset must be a non-negative integer")
		}
		filter.Offset = offset
	}

	items, total, err := h.Store.ListRateQuotes(c.Context(), filter)
	if err != nil {
		if errors.Is(err, errRatesUnavailable) {
			return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, err.Error())
		}
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list rate quotes")
	}
	return c.JSON(fiber.Map{
		"items":  items,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}

func (h Handler) listEntryValuations(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid entry ID")
	}
	item, err := h.findEntry(c)
	if err != nil {
		return err
	}
	if err := requireEntryReadAccess(c, item); err != nil {
		return err
	}
	items, err := h.Store.ListEntryValuations(c.Context(), id)
	if err != nil {
		return paymentError(err, "unable to load entry valuations")
	}
	if isPayrollEntry(item) && !canUnmaskPayroll(c.Context()) {
		items = maskValuationHistoryForPayroll(items)
	}
	if !canViewOverrideActor(c, item) {
		for i := range items {
			items[i].OverrideActor = nil
		}
	}
	return c.JSON(fiber.Map{"items": items})
}

func entryOverrideSites(item Entry) []*string {
	if item.Type == EntryTypeTransfer {
		return []*string{item.fromAccountSiteID, item.toAccountSiteID}
	}
	return []*string{item.SiteID}
}

func canViewOverrideActor(c fiber.Ctx, item Entry) bool {
	for _, siteID := range entryOverrideSites(item) {
		if !hasSitePermission(c.Context(), siteID, identity.PermFinanceRatesOverride) {
			return false
		}
	}
	return true
}

func (h Handler) overrideEntryValuation(c fiber.Ctx) error {
	if err := h.refusePayrollEntry(c, c.Params("id")); err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid entry ID")
	}
	current, err := h.findEntry(c)
	if err != nil {
		return err
	}
	if err := requireOverrideEntryRatePermissions(c.Context(), current); err != nil {
		return err
	}
	if current.RecordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}

	var request struct {
		RateInIRR string `json:"rate_in_irr"`
		Reason    string `json:"reason"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid valuation override body")
	}

	val, err := h.Store.OverrideEntryValuation(c.Context(), OverrideValuationInput{
		EntryID:   id,
		UnitCode:  c.Params("unit"),
		RateInIRR: request.RateInIRR,
		Reason:    request.Reason,
		Actor:     identity.Subject(c),
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrValuationUnitNotFound):
			return apierr.New(fiber.StatusNotFound, apierr.ValuationUnitNotFound, err.Error())
		case errors.Is(err, ErrValuationRateInvalid):
			return apierr.New(fiber.StatusBadRequest, apierr.ValuationRateInvalid, err.Error())
		case errors.Is(err, ErrValuationReason):
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidReason, err.Error())
		default:
			return paymentError(err, "unable to override entry valuation")
		}
	}
	return c.JSON(val)
}
