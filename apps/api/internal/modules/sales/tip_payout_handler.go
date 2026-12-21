package sales

import (
	"encoding/json"
	"sort"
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

// maxTipIdempotencyKeyLen matches the database check on sales.tip_payouts.idempotency_key.
const maxTipIdempotencyKeyLen = 64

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
