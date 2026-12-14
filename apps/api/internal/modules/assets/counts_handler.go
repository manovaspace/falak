package assets

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// countLineView is one line with its proposed resolution and the discrepancy
// the close opened for it (null while the line is found).
type countLineView struct {
	AssetCountLine
	ProposedResolution string     `json:"proposed_resolution"`
	DiscrepancyID      *uuid.UUID `json:"discrepancy_id"`
}

// countView is one count with its lines.
type countView struct {
	AssetCount
	Lines []countLineView `json:"lines"`
}

// closeView is the close response: the count and how many discrepancies this
// call opened (zero when the count was already closed).
type closeView struct {
	countView
	OpenedDiscrepancies int `json:"opened_discrepancies"`
}

type openCountRequest struct {
	SiteID *string `json:"site_id"`
}

type lineRequest struct {
	AssetID            *string `json:"asset_id"`
	Result             *string `json:"result"`
	Note               *string `json:"note"`
	FoundLocationLabel *string `json:"found_location_label"`
}

func countError(err error) error {
	switch {
	case errors.Is(err, ErrCountNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.AssetCountNotFound, "asset count not found")
	case errors.Is(err, ErrCountNotOpen):
		return apierr.New(fiber.StatusConflict, apierr.AssetCountNotOpen, "asset count is closed")
	case errors.Is(err, ErrCountAlreadyOpen):
		return apierr.New(fiber.StatusConflict, apierr.AssetCountAlreadyOpen, "an asset count is already open for this site")
	case errors.Is(err, ErrCountLineInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.AssetCountLineInvalid, err.Error())
	case errors.Is(err, ErrNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.AssetNotFound, "asset not found")
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "asset count service error")
	}
}

// loadCount reads a count and checks the caller may read it on its site.
func (h Handler) loadCount(c fiber.Ctx, perm ...authorization.Permission) (AssetCount, error) {
	id, err := pathID(c)
	if err != nil {
		return AssetCount{}, err
	}
	count, err := h.Store.GetCount(c.Context(), id)
	if err != nil {
		return AssetCount{}, countError(err)
	}
	for _, p := range perm {
		if err := requireSitePermission(c.Context(), count.SiteID, p); err != nil {
			return AssetCount{}, err
		}
	}
	return count, nil
}

func (h Handler) buildCountView(c fiber.Ctx, count AssetCount) (countView, error) {
	lines, err := h.Store.ListCountLines(c.Context(), count.ID)
	if err != nil {
		return countView{}, countError(err)
	}
	ids := make([]uuid.UUID, 0, len(lines))
	for _, l := range lines {
		ids = append(ids, l.ID)
	}
	var byLine map[uuid.UUID]uuid.UUID
	if h.Counts != nil && len(ids) > 0 {
		byLine, err = h.Counts.LineDiscrepancies(c.Context(), ids)
		if err != nil {
			return countView{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to read count discrepancies")
		}
	}
	view := countView{AssetCount: count, Lines: make([]countLineView, 0, len(lines))}
	for _, l := range lines {
		lv := countLineView{AssetCountLine: l, ProposedResolution: ProposedResolution(l.Result)}
		if d, ok := byLine[l.ID]; ok {
			dd := d
			lv.DiscrepancyID = &dd
		}
		view.Lines = append(view.Lines, lv)
	}
	return view, nil
}

func (h Handler) listCounts(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	scope, err := siteScopeFor(c.Context(), identity.PermAssetsRead)
	if err != nil {
		return err
	}
	var siteID *uuid.UUID
	if raw := strings.TrimSpace(c.Query("site_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "site_id must be a uuid")
		}
		siteID = &id
	}
	items, err := h.Store.ListCounts(c.Context(), scope, siteID)
	if err != nil {
		return countError(err)
	}
	return c.JSON(items)
}

func (h Handler) openCount(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	var req openCountRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil || req.SiteID == nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "site_id is required")
	}
	siteID, err := uuid.Parse(*req.SiteID)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "site_id must be a uuid")
	}
	if err := requireSitePermission(c.Context(), siteID, identity.PermAssetsCountsManage); err != nil {
		return err
	}
	if h.Sites != nil {
		ok, err := h.Sites.SiteExists(c.Context(), siteID)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify site")
		}
		if !ok {
			return apierr.New(fiber.StatusNotFound, apierr.SiteNotFound, "site not found")
		}
	}
	count, err := h.Store.OpenCount(c.Context(), siteID, identity.Subject(c))
	if err != nil {
		return countError(err)
	}
	view, err := h.buildCountView(c, count)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(view)
}

func (h Handler) getCount(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	count, err := h.loadCount(c, identity.PermAssetsRead)
	if err != nil {
		return err
	}
	view, err := h.buildCountView(c, count)
	if err != nil {
		return err
	}
	return c.JSON(view)
}

func (h Handler) recordLine(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	count, err := h.loadCount(c, identity.PermAssetsCountsManage)
	if err != nil {
		return err
	}
	var req lineRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil || req.AssetID == nil || req.Result == nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "asset_id and result are required")
	}
	assetID, err := uuid.Parse(*req.AssetID)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "asset_id must be a uuid")
	}
	switch *req.Result {
	case ResultFound, ResultMissing, ResultDamaged, ResultWrongLocation, ResultUnexpected:
	default:
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "result must be found, missing, damaged, wrong_location or unexpected")
	}
	if req.Note != nil && len([]rune(*req.Note)) > 1000 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "note must be at most 1000 characters")
	}
	if req.FoundLocationLabel != nil && len([]rune(*req.FoundLocationLabel)) > 120 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "found_location_label must be at most 120 characters")
	}
	if _, err := h.Store.RecordCountLine(c.Context(), count.ID, identity.Subject(c), LineInput{
		AssetID:            assetID,
		Result:             *req.Result,
		Note:               req.Note,
		FoundLocationLabel: req.FoundLocationLabel,
	}); err != nil {
		return countError(err)
	}
	view, err := h.buildCountView(c, count)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(view)
}

func (h Handler) closeCount(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	count, err := h.loadCount(c, identity.PermAssetsCountsManage)
	if err != nil {
		return err
	}
	closed, opened, err := h.Store.CloseCount(c.Context(), count.ID, identity.Subject(c), h.Counts)
	if err != nil {
		return countError(err)
	}
	view, err := h.buildCountView(c, closed)
	if err != nil {
		return err
	}
	return c.JSON(closeView{countView: view, OpenedDiscrepancies: opened})
}
