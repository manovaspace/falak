package expenses

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

// Receive first, the finance side (ADR-082, #621). Finance lists the receipts no
// bill has taken, and links bill lines to them. Linking writes only in finance;
// inventory is never called. Every route checks the permission, the entry's site
// and owner, and the receipt's site.

const (
	receiptLinkMaxBatch     = 50
	unbilledDefaultLimit    = 50
	unbilledMaxLimit        = 200
	receiptInventoryModule  = "inventory"
	receiptInventoryRefType = "receive_batch"
)

// unbilledReceiptView is one receipt of the unbilled list. It carries names and
// quantities only; no price, cost or party identifier.
type unbilledReceiptView struct {
	ID           string                    `json:"id"`
	SiteID       string                    `json:"site_id"`
	SupplierName string                    `json:"supplier_name,omitempty"`
	ReceivedAt   time.Time                 `json:"received_at"`
	Lines        []unbilledReceiptLineView `json:"lines"`
}

type unbilledReceiptLineView struct {
	ItemID     string  `json:"item_id"`
	LocationID string  `json:"location_id"`
	Quantity   float64 `json:"quantity"`
}

// receiptLinkView is one active link of a bill line. Summary is the inventory
// describer's answer for the receipt, scoped to the caller.
type receiptLinkView struct {
	ID        string        `json:"id"`
	BatchID   string        `json:"batch_id"`
	CreatedAt time.Time     `json:"created_at"`
	Summary   *refs.Summary `json:"summary,omitempty"`
}

type linkReceiptsRequest struct {
	BatchIDs []string `json:"batch_ids"`
}

func toUnbilledView(receipt UnbilledReceipt) unbilledReceiptView {
	view := unbilledReceiptView{
		ID: receipt.BatchID.String(), SiteID: receipt.SiteID.String(),
		SupplierName: receipt.SupplierName, ReceivedAt: receipt.ReceivedAt,
		Lines: make([]unbilledReceiptLineView, 0, len(receipt.Lines)),
	}
	for _, line := range receipt.Lines {
		view.Lines = append(view.Lines, unbilledReceiptLineView{
			ItemID: line.ItemID.String(), LocationID: line.LocationID.String(), Quantity: line.Quantity.Float64(),
		})
	}
	return view
}

// describeLinks attaches the describer's summary to each link. A missing describer
// leaves the summaries out.
func (h Handler) describeLinks(c fiber.Ctx, links []ReceiptLink) ([]receiptLinkView, error) {
	summaries := make([]refs.Summary, len(links))
	if h.Describer != nil && len(links) > 0 {
		targets := make([]refs.Ref, 0, len(links))
		for _, link := range links {
			targets = append(targets, refs.Ref{Module: receiptInventoryModule, Type: receiptInventoryRefType, ID: link.BatchID})
		}
		described, err := h.Describer.DescribeMany(c.Context(), targets)
		if err != nil {
			return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to describe receipts")
		}
		summaries = described
	}
	out := make([]receiptLinkView, 0, len(links))
	for i, link := range links {
		view := receiptLinkView{ID: link.ID.String(), BatchID: link.BatchID.String(), CreatedAt: link.CreatedAt}
		if h.Describer != nil && i < len(summaries) {
			summary := summaries[i]
			view.Summary = &summary
		}
		out = append(out, view)
	}
	return out, nil
}

// listUnbilledReceipts is GET /api/v1/unbilled-receipts?site_id=&limit=. Site scope
// limits the list to the sites the caller can read.
func (h Handler) listUnbilledReceipts(c fiber.Ctx) error {
	filter := UnbilledReceiptFilter{Limit: unbilledDefaultLimit}
	scope, err := siteScopeFor(c.Context(), identity.PermFinanceEntriesRead)
	if err != nil {
		return err
	}
	filter.RestrictSites = scope.Restrict
	filter.SiteIDs = scope.SiteIDs
	if raw := strings.TrimSpace(c.Query("site_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "invalid site_id")
		}
		filter.SiteID = &id
	}
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "limit must be a positive number")
		}
		filter.Limit = min(limit, unbilledMaxLimit)
	}
	receipts, err := h.Store.UnbilledReceipts(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list unbilled receipts")
	}
	out := make([]unbilledReceiptView, 0, len(receipts))
	for _, receipt := range receipts {
		out = append(out, toUnbilledView(receipt))
	}
	return c.JSON(fiber.Map{"items": out})
}

// listReceiptLinks is GET /api/v1/entries/:id/lines/:lineId/receipt-links.
func (h Handler) listReceiptLinks(c fiber.Ctx) error {
	entry, lineID, err := h.receiptLineTarget(c)
	if err != nil {
		return err
	}
	if err := refusePayrollEntryRead(c, entry); err != nil {
		return err
	}
	if err := requireEntryReadAccess(c, entry); err != nil {
		return err
	}
	links, err := h.Store.ActiveReceiptLinks(c.Context(), mustUUID(entry.ID), lineID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list receipt links")
	}
	views, err := h.describeLinks(c, links)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"links": views})
}

// linkReceipts is POST /api/v1/entries/:id/lines/:lineId/receipt-links with the
// body {"batch_ids": [...]}. The caller needs write access to the bill's site (or
// its own bill) and to the site of every receipt named.
func (h Handler) linkReceipts(c fiber.Ctx) error {
	entry, lineID, err := h.receiptLineTarget(c)
	if err != nil {
		return err
	}
	if err := refusePayrollEntryWrite(entry); err != nil {
		return err
	}
	if err := requireSiteEntryAccess(c.Context(), entry.SiteID, entry.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	if entry.RecordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	if entry.Type != EntryTypeOut {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "receipts link to an out entry only")
	}
	line, err := receiptLine(entry, lineID)
	if err != nil {
		return err
	}
	var request linkReceiptsRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "batch_ids must be a JSON object")
	}
	if len(request.BatchIDs) == 0 || len(request.BatchIDs) > receiptLinkMaxBatch {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "batch_ids must name between 1 and 50 receipts")
	}
	batchIDs := make([]uuid.UUID, 0, len(request.BatchIDs))
	for _, raw := range request.BatchIDs {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid receipt id")
		}
		batchIDs = append(batchIDs, id)
	}
	if err := h.requireReceiptSites(c, batchIDs, line.ItemID); err != nil {
		return err
	}
	itemID := mustUUID(*line.ItemID)
	links, err := h.Store.LinkReceipts(c.Context(), mustUUID(entry.ID), lineID, itemID, batchIDs, identity.Subject(c))
	if err != nil {
		return receiptError(err)
	}
	views, err := h.describeLinks(c, links)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"links": views})
}

// unlinkReceipt is DELETE /api/v1/entries/:id/lines/:lineId/receipt-links/:batchId.
func (h Handler) unlinkReceipt(c fiber.Ctx) error {
	entry, lineID, err := h.receiptLineTarget(c)
	if err != nil {
		return err
	}
	if err := refusePayrollEntryWrite(entry); err != nil {
		return err
	}
	if err := requireSiteEntryAccess(c.Context(), entry.SiteID, entry.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	if entry.RecordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	batchID, err := uuid.Parse(c.Params("batchId"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid receipt id")
	}
	receipts, err := h.Store.ReceiptsByBatch(c.Context(), []uuid.UUID{batchID})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load receipt")
	}
	receipt, found := receipts[batchID]
	if !found {
		return apierr.New(fiber.StatusNotFound, apierr.ReceiptLinkNotFound, ErrReceiptLinkNotFound.Error())
	}
	site := receipt.SiteID.String()
	if err := requireSiteAnyPermission(c.Context(), &site, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	if err := h.Store.UnlinkReceipt(c.Context(), mustUUID(entry.ID), lineID, batchID, identity.Subject(c)); err != nil {
		return receiptError(err)
	}
	links, err := h.Store.ActiveReceiptLinks(c.Context(), mustUUID(entry.ID), lineID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list receipt links")
	}
	views, err := h.describeLinks(c, links)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"links": views})
}

// requireReceiptSites loads the named receipts and checks each one: it must exist,
// must not be voided, must hold stock of the line's item, and the caller must have
// write access on its site. The store repeats the state checks under lock.
func (h Handler) requireReceiptSites(c fiber.Ctx, batchIDs []uuid.UUID, itemID *string) error {
	receipts, err := h.Store.ReceiptsByBatch(c.Context(), batchIDs)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load receipts")
	}
	for _, id := range batchIDs {
		receipt, found := receipts[id]
		if !found {
			return apierr.New(fiber.StatusNotFound, apierr.ReceiptNotFound, ErrReceiptNotFound.Error())
		}
		site := receipt.SiteID.String()
		if err := requireSiteAnyPermission(c.Context(), &site, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
			return err
		}
		if receipt.Voided {
			return apierr.New(fiber.StatusConflict, apierr.ReceiptVoided, ErrReceiptVoided.Error())
		}
		if itemID == nil || !receiptHoldsItem(receipt, mustUUID(*itemID)) {
			return apierr.New(fiber.StatusConflict, apierr.ReceiptItemMismatch, ErrReceiptItemMismatch.Error())
		}
	}
	return nil
}

func receiptHoldsItem(receipt UnbilledReceipt, itemID uuid.UUID) bool {
	for _, line := range receipt.Lines {
		if line.ItemID == itemID {
			return true
		}
	}
	return false
}

// receiptLineTarget loads the entry and reads the line id, applying the entry
// lookup's own error answers.
func (h Handler) receiptLineTarget(c fiber.Ctx) (Entry, uuid.UUID, error) {
	entry, err := h.findEntry(c)
	if err != nil {
		return Entry{}, uuid.Nil, err
	}
	lineID, err := uuid.Parse(c.Params("lineId"))
	if err != nil {
		return Entry{}, uuid.Nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid line ID")
	}
	return entry, lineID, nil
}

// receiptLine returns the bill line with an item. A line without an item cannot
// take receipts.
func receiptLine(entry Entry, lineID uuid.UUID) (ExpenseLine, error) {
	for _, line := range entry.Lines {
		if line.ID == lineID.String() {
			if line.ItemID == nil {
				return ExpenseLine{}, apierr.New(fiber.StatusConflict, apierr.ReceiptItemMismatch, ErrReceiptItemMismatch.Error())
			}
			return line, nil
		}
	}
	return ExpenseLine{}, apierr.New(fiber.StatusNotFound, apierr.InvalidRequest, ErrReceiptLineNotFound.Error())
}

func receiptError(err error) error {
	switch {
	case errors.Is(err, ErrExpenseNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseNotFound, "entry not found")
	case errors.Is(err, ErrExpenseVoided):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	case errors.Is(err, ErrReceiptNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ReceiptNotFound, ErrReceiptNotFound.Error())
	case errors.Is(err, ErrReceiptVoided):
		return apierr.New(fiber.StatusConflict, apierr.ReceiptVoided, ErrReceiptVoided.Error())
	case errors.Is(err, ErrReceiptAlreadyLinked):
		return apierr.New(fiber.StatusConflict, apierr.ReceiptAlreadyLinked, ErrReceiptAlreadyLinked.Error())
	case errors.Is(err, ErrReceiptItemMismatch):
		return apierr.New(fiber.StatusConflict, apierr.ReceiptItemMismatch, ErrReceiptItemMismatch.Error())
	case errors.Is(err, ErrReceiptLinkNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ReceiptLinkNotFound, ErrReceiptLinkNotFound.Error())
	case errors.Is(err, ErrReceiptLineNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.InvalidRequest, ErrReceiptLineNotFound.Error())
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to update receipt links")
	}
}

// mustUUID parses an id the caller has already validated or that the store wrote.
func mustUUID(raw string) uuid.UUID {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil
	}
	return id
}
