package assets

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// Drafts, links, reminders and the disposal sale (manovaspace/falak#624). Every
// route checks the permission and then the site of the specific draft or asset.

// billError maps the bill-flow errors to the envelope.
func billError(err error) error {
	switch {
	case errors.Is(err, ErrDraftNotOpen):
		return apierr.New(fiber.StatusConflict, apierr.InvalidRequest, "draft is not open")
	case errors.Is(err, ErrCodeExhausted):
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "no free asset code")
	default:
		return assetError(err)
	}
}

func (h Handler) billReady(c fiber.Ctx) error {
	if h.Bill == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "assets service unavailable")
	}
	return nil
}

// maskDraft hides the cost of a draft from a caller who may not see cost.
func maskDraft(ctx context.Context, d *Draft) {
	if d.CostMinorUnits != nil && !canSeeCost(ctx, d.SiteID) {
		d.CostMinorUnits = nil
		d.CostMasked = true
	}
}

func (h Handler) listDrafts(c fiber.Ctx) error {
	if err := h.billReady(c); err != nil {
		return err
	}
	scope, err := siteScopeFor(c.Context(), identity.PermAssetsRead)
	if err != nil {
		return err
	}
	items, err := h.Bill.ListDrafts(c.Context(), scope)
	if err != nil {
		return billError(err)
	}
	for i := range items {
		maskDraft(c.Context(), &items[i])
	}
	return c.JSON(map[string]any{"items": items})
}

type completeDraftRequest struct {
	ClassID          *string `json:"class_id"`
	Name             *string `json:"name"`
	Brand            *string `json:"brand"`
	Model            *string `json:"model"`
	Serial           *string `json:"serial"`
	LocationLabel    *string `json:"location_label"`
	CustodianPartyID *string `json:"custodian_party_id"`
	WarrantyUntil    *string `json:"warranty_until"`
}

// completeDraft is POST /assets/drafts/:id/complete. The caller names the class and
// the details; the server assigns the code and the draft's cost and site.
func (h Handler) completeDraft(c fiber.Ctx) error {
	if err := h.billReady(c); err != nil {
		return err
	}
	id, err := pathID(c)
	if err != nil {
		return err
	}
	draft, err := h.Bill.GetDraft(c.Context(), id)
	if err != nil {
		return billError(err)
	}
	if err := requireSitePermission(c.Context(), draft.SiteID, identity.PermAssetsWrite); err != nil {
		return err
	}
	var req completeDraftRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid draft body")
	}
	if req.ClassID == nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "class_id is required")
	}
	classID, err := uuid.Parse(*req.ClassID)
	if err != nil || classID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid class_id")
	}
	if _, err := h.Store.GetClass(c.Context(), classID); err != nil {
		return assetError(err)
	}
	in := CompleteInput{ClassID: classID, Name: req.Name, Brand: req.Brand, Model: req.Model,
		Serial: req.Serial, LocationLabel: req.LocationLabel, WarrantyUntil: req.WarrantyUntil}
	if req.WarrantyUntil != nil && *req.WarrantyUntil != "" {
		if _, err := time.Parse(time.DateOnly, *req.WarrantyUntil); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "warranty_until must be YYYY-MM-DD")
		}
	} else {
		in.WarrantyUntil = nil
	}
	if req.CustodianPartyID != nil && *req.CustodianPartyID != "" {
		custodian, err := uuid.Parse(*req.CustodianPartyID)
		if err != nil || custodian == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid custodian_party_id")
		}
		if err := h.checkCustodian(c.Context(), custodian); err != nil {
			return err
		}
		in.CustodianPartyID = &custodian
	}
	asset, err := h.Bill.CompleteDraft(c.Context(), id, in, identity.Subject(c))
	if err != nil {
		return billError(err)
	}
	maskAsset(c.Context(), &asset)
	return c.Status(fiber.StatusCreated).JSON(asset)
}

func (h Handler) checkCustodian(ctx context.Context, id uuid.UUID) error {
	if h.Parties == nil {
		return nil
	}
	ok, err := h.Parties.PartyExists(ctx, id)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify custodian")
	}
	if !ok {
		return apierr.New(fiber.StatusNotFound, apierr.AssetCustodianNotFound, "custodian party not found")
	}
	return nil
}

// dismissDraft is POST /assets/drafts/:id/dismiss.
func (h Handler) dismissDraft(c fiber.Ctx) error {
	if err := h.billReady(c); err != nil {
		return err
	}
	id, err := pathID(c)
	if err != nil {
		return err
	}
	draft, err := h.Bill.GetDraft(c.Context(), id)
	if err != nil {
		return billError(err)
	}
	if err := requireSitePermission(c.Context(), draft.SiteID, identity.PermAssetsWrite); err != nil {
		return err
	}
	out, err := h.Bill.DismissDraft(c.Context(), id, identity.Subject(c))
	if err != nil {
		return billError(err)
	}
	maskDraft(c.Context(), &out)
	return c.JSON(out)
}

// listLinks is GET /assets/:id/links. Amounts are masked without cost access.
func (h Handler) listLinks(c fiber.Ctx) error {
	if err := h.billReady(c); err != nil {
		return err
	}
	id, err := pathID(c)
	if err != nil {
		return err
	}
	asset, err := h.Store.GetAsset(c.Context(), id)
	if err != nil {
		return assetError(err)
	}
	if err := requireSitePermission(c.Context(), asset.SiteID, identity.PermAssetsRead); err != nil {
		return err
	}
	links, err := h.Bill.ListLinks(c.Context(), id)
	if err != nil {
		return billError(err)
	}
	canCost := canSeeCost(c.Context(), asset.SiteID)
	for i := range links {
		l := &links[i]
		if l.Relation == RelationRepairs && asset.WarrantyUntil != nil {
			until, _ := time.Parse(time.DateOnly, *asset.WarrantyUntil)
			occurred, _ := time.Parse(time.DateOnly, l.OccurredOn)
			l.WarrantyCovered = !occurred.After(until)
		}
		if !canCost && l.AmountMinorUnits != nil {
			l.AmountMinorUnits = nil
			l.CostMasked = true
		}
	}
	return c.JSON(map[string]any{"items": links})
}

// listReminders is GET /assets/reminders?within_days=N. It lists warranty ends and
// service due dates in the caller's sites; the default horizon is 30 days.
func (h Handler) listReminders(c fiber.Ctx) error {
	if err := h.billReady(c); err != nil {
		return err
	}
	within := 30
	if raw := c.Query("within_days"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 365 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "within_days must be 1 to 365")
		}
		within = n
	}
	scope, err := siteScopeFor(c.Context(), identity.PermAssetsRead)
	if err != nil {
		return err
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	items, err := h.Bill.Reminders(c.Context(), scope, today, within)
	if err != nil {
		return billError(err)
	}
	if items == nil {
		items = []Reminder{}
	}
	return c.JSON(map[string]any{"items": items})
}

// disposalSale reads the optional sale of a disposal. A price needs the sale kind,
// and a buyer must be a party of the organization.
func (h Handler) disposalSale(c fiber.Ctx, req statusRequest, disposal *DisposalKind) (SaleInput, error) {
	var sale SaleInput
	if req.SaleAmountMinorUnits != nil && *req.SaleAmountMinorUnits != "" {
		if disposal == nil || *disposal != DisposalSale {
			return sale, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "a sale price needs the sale disposal kind")
		}
		amount, err := strconv.ParseInt(*req.SaleAmountMinorUnits, 10, 64)
		if err != nil || amount < 0 {
			return sale, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "sale_amount_minor_units must be a whole non-negative amount")
		}
		sale.AmountMinorUnits = &amount
	}
	if req.BuyerPartyID != nil && *req.BuyerPartyID != "" {
		buyer, err := uuid.Parse(*req.BuyerPartyID)
		if err != nil || buyer == uuid.Nil {
			return sale, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid buyer_party_id")
		}
		if err := h.checkCustodian(c.Context(), buyer); err != nil {
			return sale, err
		}
		sale.BuyerPartyID = &buyer
	}
	return sale, nil
}
