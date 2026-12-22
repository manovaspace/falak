package sales

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

type tipPayoutRequestBody struct {
	SiteID            string   `json:"site_id"`
	Pool              string   `json:"pool"`
	PersonPartyID     string   `json:"person_party_id"`
	Kind              string   `json:"kind"`
	MenuValueMinor    int64    `json:"menu_value_minor"`
	SplitMode         string   `json:"split_mode"`
	Period            string   `json:"period"`
	RecipientPartyIDs []string `json:"recipient_party_ids"`
	IdempotencyKey    string   `json:"idempotency_key"`
}

type tipBalancesBody struct {
	SiteID      uuid.UUID          `json:"site_id"`
	SharedMinor int64              `json:"shared_minor"`
	Persons     []tipPersonBalance `json:"persons"`
}

type tipPersonBalance struct {
	PartyID     uuid.UUID `json:"party_id"`
	PartyName   string    `json:"party_name,omitempty"`
	AmountMinor int64     `json:"amount_minor"`
}

type tipSplitPreviewRequestBody struct {
	SiteID            string   `json:"site_id"`
	TotalMinor        *int64   `json:"total_minor,omitempty"`
	SplitMode         string   `json:"split_mode"`
	Period            string   `json:"period,omitempty"`
	RecipientPartyIDs []string `json:"recipient_party_ids"`
}

type tipSplitPreviewBody struct {
	SiteID      uuid.UUID             `json:"site_id"`
	SplitMode   string                `json:"split_mode"`
	Period      *string               `json:"period,omitempty"`
	TotalMinor  int64                 `json:"total_minor"`
	Allocations []tipSplitPreviewLine `json:"allocations"`
}

type tipSplitPreviewLine struct {
	RecipientPartyID uuid.UUID `json:"recipient_party_id"`
	PartyName        string    `json:"party_name,omitempty"`
	Minutes          *int64    `json:"minutes,omitempty"`
	AmountMinor      int64     `json:"amount_minor"`
}

// maxTipIdempotencyKeyLen matches the database check on sales.tip_payouts.idempotency_key.
const maxTipIdempotencyKeyLen = 64

const (
	defaultTipPayoutLimit = 50
	maxTipPayoutLimit     = 200
)

// listTipPayouts returns recorded tip payouts, newest first, optionally filtered to one site.
func (h Handler) listTipPayouts(c fiber.Ctx) error {
	if h.TipPayouts == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales tip service unavailable")
	}
	var siteID *uuid.UUID
	if raw := strings.TrimSpace(c.Query("site_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil || parsed == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid site_id")
		}
		if err := requireSiteAnyPermission(c.Context(), parsed, identity.PermSalesTipsPayout); err != nil {
			return err
		}
		siteID = &parsed
	}
	scope, err := siteScopeFor(c.Context(), identity.PermSalesTipsPayout)
	if err != nil {
		return err
	}
	if scope.Restrict && len(scope.SiteIDs) == 0 {
		return c.JSON([]TipPayout{})
	}
	if siteID == nil && scope.Restrict && len(scope.SiteIDs) == 1 {
		only := scope.SiteIDs[0]
		siteID = &only
	}

	limit := defaultTipPayoutLimit
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "limit must be a positive integer")
		}
		if parsed > maxTipPayoutLimit {
			parsed = maxTipPayoutLimit
		}
		limit = parsed
	}

	payouts, err := h.TipPayouts.ListTipPayouts(c.Context(), siteID, limit)
	if err != nil {
		return salesError(err)
	}
	if payouts == nil {
		payouts = []TipPayout{}
	}
	if scope.Restrict && siteID == nil {
		allowed := make(map[uuid.UUID]struct{}, len(scope.SiteIDs))
		for _, id := range scope.SiteIDs {
			allowed[id] = struct{}{}
		}
		filtered := make([]TipPayout, 0, len(payouts))
		for _, p := range payouts {
			if _, ok := allowed[p.SiteID]; ok {
				filtered = append(filtered, p)
			}
		}
		payouts = filtered
	}
	return c.JSON(payouts)
}

// getTipBalances answers the shared pool and each person's tip balance at one site.
func (h Handler) getTipBalances(c fiber.Ctx) error {
	if h.TipPayouts == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales tip service unavailable")
	}
	siteID, err := uuid.Parse(strings.TrimSpace(c.Query("site_id")))
	if err != nil || siteID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "site_id query parameter is required")
	}
	view, err := h.TipPayouts.TipBalances(c.Context(), siteID)
	if err != nil {
		return salesError(err)
	}
	ids := make([]uuid.UUID, 0, len(view.Persons))
	for id, amount := range view.Persons {
		if amount == 0 {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	names := map[uuid.UUID]string{}
	if h.Parties != nil && len(ids) > 0 {
		resolved, err := h.Parties.PartyNames(c.Context(), ids)
		if err != nil {
			return salesError(err)
		}
		names = resolved
	}
	persons := make([]tipPersonBalance, 0, len(ids))
	for _, id := range ids {
		persons = append(persons, tipPersonBalance{PartyID: id, PartyName: names[id], AmountMinor: view.Persons[id]})
	}
	return c.JSON(tipBalancesBody{SiteID: siteID, SharedMinor: view.SharedMinor, Persons: persons})
}

// createTipPayout pays tips out of the tip box: a person's whole balance (cash, or part
// of it as food at menu value), or the shared pool split among the listed recipients.
func (h Handler) createTipPayout(c fiber.Ctx) error {
	if h.TipPayouts == nil || h.Parties == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales tip service unavailable")
	}
	var body tipPayoutRequestBody
	if err := json.Unmarshal(c.Body(), &body); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid tip payout body")
	}
	siteID, err := uuid.Parse(strings.TrimSpace(body.SiteID))
	if err != nil || siteID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "site_id must be a valid UUID")
	}
	if err := requireSiteAnyPermission(c.Context(), siteID, identity.PermSalesTipsPayout); err != nil {
		return err
	}
	key := strings.TrimSpace(body.IdempotencyKey)
	if key == "" || len(key) > maxTipIdempotencyKeyLen {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "idempotency_key is required and at most 64 characters")
	}
	if h.TipFinance == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, errTipPayoutFinanceUnavailable.Error())
	}

	req := TipPayoutRequest{
		SiteID:         siteID,
		Pool:           strings.TrimSpace(body.Pool),
		Kind:           strings.TrimSpace(body.Kind),
		MenuValueMinor: body.MenuValueMinor,
		SplitMode:      strings.TrimSpace(body.SplitMode),
		IdempotencyKey: key,
		ActorSubject:   identity.Subject(c),
		OccurredAt:     time.Now().UTC(),
	}
	if req.Kind == "" {
		req.Kind = TipPayoutKindCash
	}
	if req.Kind != TipPayoutKindCash && req.Kind != TipPayoutKindFood {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "kind must be cash or food")
	}
	switch req.Pool {
	case TipPoolPerson:
		if req.Kind == TipPayoutKindFood {
			if req.MenuValueMinor <= 0 {
				return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "menu_value_minor must be positive for a food payout")
			}
			if req.MenuValueMinor%minorUnitsPerToman != 0 {
				return apierr.New(fiber.StatusBadRequest, apierr.FractionalToman, "menu_value_minor must be a whole Toman (a multiple of 10 Rial minor units)")
			}
		}
		if req.SplitMode != "" && req.SplitMode != TipSplitDirect {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "a person payout takes no split_mode")
		}
		person, err := uuid.Parse(strings.TrimSpace(body.PersonPartyID))
		if err != nil || person == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "person_party_id must be a valid UUID")
		}
		if err := h.requirePartyExists(c, person); err != nil {
			return err
		}
		req.PersonPartyID = &person
		req.SplitMode = TipSplitDirect
	case TipPoolShared:
		if req.Kind == TipPayoutKindFood {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "a food payout is made from one person's balance")
		}
		if req.SplitMode != TipSplitEqual && req.SplitMode != TipSplitHours {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "split_mode must be equal or hours for a shared payout")
		}
		if len(body.RecipientPartyIDs) == 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "recipient_party_ids is required for a shared payout")
		}
		for _, raw := range body.RecipientPartyIDs {
			id, err := uuid.Parse(strings.TrimSpace(raw))
			if err != nil || id == uuid.Nil {
				return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "recipient_party_ids must be valid UUIDs")
			}
			if err := h.requirePartyExists(c, id); err != nil {
				return err
			}
			req.Recipients = append(req.Recipients, TipRecipient{PartyID: id})
		}
	default:
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "pool must be shared or person")
	}
	if req.SplitMode == TipSplitHours {
		period := strings.TrimSpace(body.Period)
		if _, err := time.Parse("2006-01", period); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period must be YYYY-MM for an hours split")
		}
		if h.TipHours == nil {
			return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales tip hours service unavailable")
		}
		minutes, err := h.TipHours.WorkMinutesByParty(c.Context(), siteID, period)
		if err != nil {
			return salesError(err)
		}
		for i := range req.Recipients {
			req.Recipients[i].Minutes = minutes[req.Recipients[i].PartyID]
		}
		req.Period = &period
	}

	payout, replayed, err := h.TipPayouts.PayTips(c.Context(), req, h.TipFinance)
	if err != nil {
		return salesError(err)
	}
	if replayed {
		return c.Status(fiber.StatusOK).JSON(payout)
	}
	return c.Status(fiber.StatusCreated).JSON(payout)
}

// previewTipSplit computes a dry-run shared tip split using SplitSharedTip without
// recording a payout or posting any Finance entry.
func (h Handler) previewTipSplit(c fiber.Ctx) error {
	var body tipSplitPreviewRequestBody
	if err := json.Unmarshal(c.Body(), &body); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid tip split preview body")
	}
	siteID, err := uuid.Parse(strings.TrimSpace(body.SiteID))
	if err != nil || siteID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "site_id must be a valid UUID")
	}
	if err := requireSiteAnyPermission(c.Context(), siteID, identity.PermSalesTipsPayout); err != nil {
		return err
	}
	splitMode := strings.TrimSpace(body.SplitMode)
	if splitMode != TipSplitEqual && splitMode != TipSplitHours {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "split_mode must be equal or hours for a shared payout")
	}
	if len(body.RecipientPartyIDs) == 0 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "recipient_party_ids is required for a shared payout")
	}

	recipients := make([]TipRecipient, 0, len(body.RecipientPartyIDs))
	ids := make([]uuid.UUID, 0, len(body.RecipientPartyIDs))
	for _, raw := range body.RecipientPartyIDs {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "recipient_party_ids must be valid UUIDs")
		}
		if h.Parties != nil {
			if err := h.requirePartyExists(c, id); err != nil {
				return err
			}
		}
		recipients = append(recipients, TipRecipient{PartyID: id})
		ids = append(ids, id)
	}

	var periodPtr *string
	if splitMode == TipSplitHours {
		period := strings.TrimSpace(body.Period)
		if _, err := time.Parse("2006-01", period); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period must be YYYY-MM for an hours split")
		}
		if h.TipHours == nil {
			return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales tip hours service unavailable")
		}
		minutes, err := h.TipHours.WorkMinutesByParty(c.Context(), siteID, period)
		if err != nil {
			return salesError(err)
		}
		for i := range recipients {
			recipients[i].Minutes = minutes[recipients[i].PartyID]
		}
		periodPtr = &period
	}

	var totalMinor int64
	if body.TotalMinor != nil {
		totalMinor = *body.TotalMinor
	} else {
		if h.TipPayouts == nil {
			return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "sales tip service unavailable")
		}
		balances, err := h.TipPayouts.TipBalances(c.Context(), siteID)
		if err != nil {
			return salesError(err)
		}
		totalMinor = balances.SharedMinor
	}

	shares, err := SplitSharedTip(totalMinor, recipients, splitMode)
	if err != nil {
		return salesError(err)
	}

	names := map[uuid.UUID]string{}
	if h.Parties != nil && len(ids) > 0 {
		resolved, err := h.Parties.PartyNames(c.Context(), ids)
		if err != nil {
			return salesError(err)
		}
		names = resolved
	}

	allocations := make([]tipSplitPreviewLine, 0, len(shares))
	for _, share := range shares {
		line := tipSplitPreviewLine{
			RecipientPartyID: share.PartyID,
			PartyName:        names[share.PartyID],
			AmountMinor:      share.AmountMinor,
		}
		if splitMode == TipSplitHours {
			m := share.Minutes
			line.Minutes = &m
		}
		allocations = append(allocations, line)
	}

	return c.Status(fiber.StatusOK).JSON(tipSplitPreviewBody{
		SiteID:      siteID,
		SplitMode:   splitMode,
		Period:      periodPtr,
		TotalMinor:  totalMinor,
		Allocations: allocations,
	})
}

// requirePartyExists checks a party through the party port, without reading parties tables.
func (h Handler) requirePartyExists(c fiber.Ctx, id uuid.UUID) error {
	ok, err := h.Parties.PartyExists(c.Context(), id)
	if err != nil {
		return salesError(err)
	}
	if !ok {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "party not found")
	}
	return nil
}
