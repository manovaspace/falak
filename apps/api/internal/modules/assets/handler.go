package assets

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

// Handler serves the assets endpoints under /api/v1/assets.
type Handler struct {
	Store   Store
	Sites   SiteReader
	Parties PartyReader
	// Counts opens discrepancies when a count closes and reads them back. nil
	// leaves the discrepancy link empty.
	Counts CountDiscrepancies
	// Bill is the bill-driven store: drafts, links, reminders and disposal with a
	// sale. nil answers 503 on those routes.
	Bill BillStore
	Auth identity.Authenticator
}

// RegisterRoutes mounts /assets routes on api (/api/v1).
func (h Handler) RegisterRoutes(api fiber.Router) {
	g := api.Group("/assets")
	g.Get("/classes", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsRead), h.listClasses)
	g.Post("/classes", h.Auth.Middleware(identity.PermAssetsClassesManage), h.createClass)
	g.Get("/classes/:id", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsRead), h.getClass)
	g.Patch("/classes/:id", h.Auth.Middleware(identity.PermAssetsClassesManage), h.updateClass)

	g.Get("/counts", h.Auth.MiddlewareAnyScopedAcrossSites(assetQueryScopes, identity.PermAssetsRead), h.listCounts)
	g.Post("/counts", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsCountsManage), h.openCount)
	g.Get("/counts/:id", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsRead), h.getCount)
	g.Post("/counts/:id/lines", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsCountsManage), h.recordLine)
	g.Post("/counts/:id/close", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsCountsManage), h.closeCount)

	g.Get("/drafts", h.Auth.MiddlewareAnyScopedAcrossSites(assetQueryScopes, identity.PermAssetsRead), h.listDrafts)
	g.Post("/drafts/:id/complete", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsWrite), h.completeDraft)
	g.Post("/drafts/:id/dismiss", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsWrite), h.dismissDraft)
	g.Get("/reminders", h.Auth.MiddlewareAnyScopedAcrossSites(assetQueryScopes, identity.PermAssetsRead), h.listReminders)

	g.Get("/scan", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsRead), h.scanAsset)
	g.Get("/summary", h.Auth.MiddlewareAnyScopedAcrossSites(assetQueryScopes, identity.PermAssetsRead), h.assetSummary)
	g.Get("", h.Auth.MiddlewareAnyScopedAcrossSites(assetQueryScopes, identity.PermAssetsRead), h.listAssets)
	g.Post("", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsWrite), h.createAsset)
	g.Get("/:id", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsRead), h.getAsset)
	g.Patch("/:id", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsWrite), h.updateAsset)
	g.Post("/:id/move", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsMove), h.moveAsset)
	g.Post("/:id/status", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsWrite, identity.PermAssetsDispose), h.changeStatus)
	g.Get("/:id/links", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsRead), h.listLinks)
	g.Get("/:id/events", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsHistoryRead), h.listEvents)
	g.Get("/:id/revisions", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermAssetsHistoryRead), h.listRevisions)
}

func (h Handler) ready(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "assets service unavailable")
	}
	return nil
}

func pathID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid id")
	}
	return id, nil
}

// assetError maps store and domain errors to the envelope.
func assetError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.AssetNotFound, "asset not found")
	case errors.Is(err, ErrClassNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.AssetClassNotFound, "asset class not found")
	case errors.Is(err, ErrCodeTaken):
		return apierr.New(fiber.StatusConflict, apierr.AssetCodeTaken, "asset code already used")
	case errors.Is(err, ErrVersionConflict):
		return apierr.New(fiber.StatusConflict, apierr.AssetVersionConflict, "asset version conflict")
	case errors.Is(err, ErrInvalidTransition):
		return apierr.New(fiber.StatusConflict, apierr.AssetInvalidTransition, "invalid asset status transition")
	case errors.Is(err, ErrDisposalKindRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.AssetDisposalKindRequired, "disposal_kind is required when disposing an asset")
	case errors.Is(err, ErrInvalidUnit):
		return apierr.New(fiber.StatusBadRequest, apierr.AssetInvalidUnit, "quantity above one needs a unit without serial, custodian or warranty")
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "assets service error")
	}
}

// ---- classes ----

type classRequest struct {
	Name                *string         `json:"name"`
	UsefulLifeMonths    json.RawMessage `json:"useful_life_months"`
	DepreciationMethod  *string         `json:"depreciation_method"`
	ResidualPercent     json.RawMessage `json:"residual_percent"`
	ServiceIntervalDays json.RawMessage `json:"service_interval_days"`
	IsActive            *bool           `json:"is_active"`
}

func (h Handler) listClasses(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	includeInactive := false
	if raw := strings.TrimSpace(c.Query("include_inactive")); raw != "" {
		v, err := parseBool(raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "include_inactive must be true or false")
		}
		includeInactive = v
	}
	items, err := h.Store.ListClasses(c.Context(), includeInactive)
	if err != nil {
		return assetError(err)
	}
	return c.JSON(items)
}

func (h Handler) getClass(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	id, err := pathID(c)
	if err != nil {
		return err
	}
	item, err := h.Store.GetClass(c.Context(), id)
	if err != nil {
		return assetError(err)
	}
	return c.JSON(item)
}

func (h Handler) createClass(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	var req classRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid asset class body")
	}
	if req.Name == nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "name is required")
	}
	class := Class{DepreciationMethod: "none", IsActive: true}
	if err := applyClassRequest(&class, req); err != nil {
		return err
	}
	created, err := h.Store.CreateClass(c.Context(), class)
	if err != nil {
		return assetError(err)
	}
	return c.Status(fiber.StatusCreated).JSON(created)
}

func (h Handler) updateClass(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var req classRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid asset class body")
	}
	updated, err := h.Store.UpdateClass(c.Context(), id, func(class *Class) error {
		return applyClassRequest(class, req)
	})
	if err != nil {
		return assetError(err)
	}
	return c.JSON(updated)
}

// applyClassRequest validates a class body and writes its fields onto class.
// Absent fields keep their value; an explicit null clears a nullable field.
func applyClassRequest(class *Class, req classRequest) error {
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if n := len([]rune(name)); n < 1 || n > 120 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "name must be 1 to 120 characters")
		}
		class.Name = name
	}
	if req.DepreciationMethod != nil {
		switch *req.DepreciationMethod {
		case "none", "straight_line":
			class.DepreciationMethod = *req.DepreciationMethod
		default:
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "depreciation_method must be none or straight_line")
		}
	}
	if req.IsActive != nil {
		class.IsActive = *req.IsActive
	}
	for _, f := range []struct {
		raw  json.RawMessage
		name string
		dst  **int32
		min  int32
		max  int32
	}{
		{req.UsefulLifeMonths, "useful_life_months", &class.UsefulLifeMonths, 1, 1200},
		{req.ResidualPercent, "residual_percent", &class.ResidualPercent, 0, 100},
		{req.ServiceIntervalDays, "service_interval_days", &class.ServiceIntervalDays, 1, 36500},
	} {
		if len(f.raw) == 0 {
			continue
		}
		if bytes.Equal(bytes.TrimSpace(f.raw), []byte("null")) {
			*f.dst = nil
			continue
		}
		var n int32
		if err := json.Unmarshal(f.raw, &n); err != nil || n < f.min || n > f.max {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, f.name+" is out of range")
		}
		v := n
		*f.dst = &v
	}
	return nil
}

// ---- assets ----

func (h Handler) listAssets(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	filter := ListFilter{Page: page.Page, PageSize: page.PageSize, Status: strings.TrimSpace(c.Query("status")), Search: strings.TrimSpace(c.Query("q"))}
	if filter.Status != "" && !ValidStatus(Status(filter.Status)) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "status is not a known asset status")
	}
	if raw := strings.TrimSpace(c.Query("site_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "invalid site_id")
		}
		filter.SiteID = &id
	}
	if raw := strings.TrimSpace(c.Query("class_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "invalid class_id")
		}
		filter.ClassID = &id
	}
	if raw := strings.TrimSpace(c.Query("from")); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD")
		}
		u := t.UTC()
		filter.From = &u
	}
	if raw := strings.TrimSpace(c.Query("to")); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD")
		}
		u := t.UTC()
		filter.To = &u
	}
	scope, err := siteScopeFor(c.Context(), identity.PermAssetsRead)
	if err != nil {
		return err
	}
	filter.Scope = scope
	items, total, err := h.Store.ListAssets(c.Context(), filter)
	if err != nil {
		return assetError(err)
	}
	for i := range items {
		items[i].QRPayload = qrPayloadFor(items[i])
		maskAsset(c.Context(), &items[i])
	}
	return c.JSON(pagination.Result[Asset]{Items: items, Page: filter.Page, PageSize: filter.PageSize, Total: total})
}

func (h Handler) assetSummary(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	filter := ListFilter{Page: 1, PageSize: 5000, Status: strings.TrimSpace(c.Query("status"))}
	if filter.Status != "" && !ValidStatus(Status(filter.Status)) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "status is not a known asset status")
	}
	if raw := strings.TrimSpace(c.Query("site_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "invalid site_id")
		}
		filter.SiteID = &id
	}
	scope, err := siteScopeFor(c.Context(), identity.PermAssetsRead)
	if err != nil {
		return err
	}
	filter.Scope = scope
	items, total, err := h.Store.ListAssets(c.Context(), filter)
	if err != nil {
		return assetError(err)
	}
	type statusBucket struct {
		Status         string `json:"status"`
		Count          int    `json:"count"`
		CostMinorUnits *int64 `json:"cost_minor_units,omitempty"`
	}
	buckets := make(map[string]*statusBucket)
	var totalCost int64
	costVisible := false
	for i := range items {
		maskAsset(c.Context(), &items[i])
		st := string(items[i].Status)
		b, ok := buckets[st]
		if !ok {
			b = &statusBucket{Status: st}
			buckets[st] = b
		}
		b.Count++
		if items[i].CostMinorUnits != nil {
			costVisible = true
			qty := int64(items[i].Quantity)
			if qty <= 0 {
				qty = 1
			}
			lineCost := *items[i].CostMinorUnits * qty
			totalCost += lineCost
			if b.CostMinorUnits == nil {
				var z int64
				b.CostMinorUnits = &z
			}
			*b.CostMinorUnits += lineCost
		}
	}
	byStatus := make([]statusBucket, 0, len(buckets))
	for _, b := range buckets {
		byStatus = append(byStatus, *b)
	}
	resp := fiber.Map{
		"total_count": total,
		"cost_masked": !costVisible,
		"by_status":   byStatus,
	}
	if costVisible {
		resp["cost_minor_units"] = totalCost
	}
	return c.JSON(resp)
}

// assetRequest is the create body. Nullable fields are json.RawMessage so a
// PATCH can tell an absent field from an explicit null.
type assetRequest struct {
	ClassID          *string         `json:"class_id"`
	Code             *string         `json:"code"`
	Name             *string         `json:"name"`
	Brand            json.RawMessage `json:"brand"`
	Model            json.RawMessage `json:"model"`
	Serial           json.RawMessage `json:"serial"`
	SiteID           *string         `json:"site_id"`
	LocationLabel    json.RawMessage `json:"location_label"`
	CustodianPartyID json.RawMessage `json:"custodian_party_id"`
	Ownership        *string         `json:"ownership"`
	AcquiredOn       *string         `json:"acquired_on"`
	Acquisition      *string         `json:"acquisition"`
	CostMinorUnits   json.RawMessage `json:"cost_minor_units"`
	Quantity         *int32          `json:"quantity"`
	WarrantyUntil    json.RawMessage `json:"warranty_until"`
	InsuredUntil     json.RawMessage `json:"insured_until"`
	InsuranceRef     json.RawMessage `json:"insurance_ref"`
	Notes            json.RawMessage `json:"notes"`
}

func (h Handler) createAsset(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	var req assetRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid asset body")
	}
	if req.ClassID == nil || req.Code == nil || req.Name == nil || req.SiteID == nil ||
		req.Ownership == nil || req.AcquiredOn == nil || req.Acquisition == nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "class_id, code, name, site_id, ownership, acquired_on and acquisition are required")
	}
	siteID, err := uuid.Parse(*req.SiteID)
	if err != nil || siteID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid site_id")
	}
	classID, err := uuid.Parse(*req.ClassID)
	if err != nil || classID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid class_id")
	}
	if !hasSitePermission(c.Context(), siteID, identity.PermAssetsWrite) {
		return identity.ContextForbiddenError(c.Context(), identity.PermAssetsWrite, identity.SiteScope(siteID.String()))
	}
	asset := Asset{
		ID:          uuid.New(),
		ClassID:     classID,
		SiteID:      siteID,
		Quantity:    1,
		Status:      StatusInService,
		StatusAt:    time.Now().UTC(),
		Code:        strings.TrimSpace(*req.Code),
		Name:        strings.TrimSpace(*req.Name),
		Ownership:   *req.Ownership,
		Acquisition: *req.Acquisition,
	}
	if req.Quantity != nil {
		asset.Quantity = *req.Quantity
	}
	if err := validateNewAsset(&asset, *req.AcquiredOn); err != nil {
		return err
	}
	if err := applyNullableFields(&asset, req); err != nil {
		return err
	}
	if len(req.CostMinorUnits) > 0 && !bytes.Equal(bytes.TrimSpace(req.CostMinorUnits), []byte("null")) {
		if !canSeeCost(c.Context(), siteID) {
			return identity.ContextForbiddenError(c.Context(), identity.PermAssetsCostRead, identity.SiteScope(siteID.String()))
		}
	}
	if err := h.checkReferences(c.Context(), asset); err != nil {
		return err
	}
	created, err := h.Store.CreateAsset(c.Context(), asset, identity.Subject(c), nil)
	if err != nil {
		return assetError(err)
	}
	maskAsset(c.Context(), &created)
	return c.Status(fiber.StatusCreated).JSON(created)
}

// checkReferences verifies the site, custodian and class exist in the org.
func (h Handler) checkReferences(ctx context.Context, a Asset) error {
	if h.Sites != nil {
		ok, err := h.Sites.SiteExists(ctx, a.SiteID)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify site")
		}
		if !ok {
			return apierr.New(fiber.StatusNotFound, apierr.SiteNotFound, "site not found")
		}
	}
	if a.CustodianPartyID != nil && h.Parties != nil {
		ok, err := h.Parties.PartyExists(ctx, *a.CustodianPartyID)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify custodian")
		}
		if !ok {
			return apierr.New(fiber.StatusNotFound, apierr.AssetCustodianNotFound, "custodian party not found")
		}
	}
	return nil
}

// validateNewAsset checks the required fields and closed sets of a new asset.
func validateNewAsset(a *Asset, acquiredOn string) error {
	if n := len([]rune(a.Code)); n < 1 || n > 40 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "code must be 1 to 40 characters")
	}
	if n := len([]rune(a.Name)); n < 1 || n > 160 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "name must be 1 to 160 characters")
	}
	if !validOwnership(a.Ownership) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "ownership is not a known value")
	}
	if !validAcquisition(a.Acquisition) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "acquisition is not a known value")
	}
	if _, err := time.Parse(time.DateOnly, acquiredOn); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "acquired_on must be YYYY-MM-DD")
	}
	a.AcquiredOn = acquiredOn
	if a.Quantity < 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "quantity must be at least 1")
	}
	return nil
}

func validOwnership(v string) bool {
	switch v {
	case OwnershipOwned, OwnershipLeased, OwnershipLandlord, OwnershipOwnerLent:
		return true
	}
	return false
}

func validAcquisition(v string) bool {
	switch v {
	case AcquisitionPurchase, AcquisitionOpening, AcquisitionOwnerContribution, AcquisitionDonation, AcquisitionFound:
		return true
	}
	return false
}

// applyNullableFields writes the optional fields of a request onto a. Used by
// create, where every absent or null field stays empty.
func applyNullableFields(a *Asset, req assetRequest) error {
	return applyOptionalFields(a, optionalFields{
		Brand: req.Brand, Model: req.Model, Serial: req.Serial, LocationLabel: req.LocationLabel,
		CustodianPartyID: req.CustodianPartyID, CostMinorUnits: req.CostMinorUnits,
		WarrantyUntil: req.WarrantyUntil, InsuredUntil: req.InsuredUntil, InsuranceRef: req.InsuranceRef, Notes: req.Notes,
	})
}

type optionalFields struct {
	Brand, Model, Serial, LocationLabel, CustodianPartyID, CostMinorUnits, WarrantyUntil, InsuredUntil, InsuranceRef, Notes json.RawMessage
}

// applyOptionalFields sets nullable fields from raw JSON. An absent field is
// left alone; null clears it; a value is validated.
func applyOptionalFields(a *Asset, f optionalFields) error {
	str := func(raw json.RawMessage, name string, max int, dst **string) error {
		if len(raw) == 0 {
			return nil
		}
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			*dst = nil
			return nil
		}
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, name+" must be a string")
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*dst = nil
			return nil
		}
		if len([]rune(s)) > max {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, name+" is too long")
		}
		*dst = &s
		return nil
	}
	date := func(raw json.RawMessage, name string, dst **string) error {
		if len(raw) == 0 {
			return nil
		}
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			*dst = nil
			return nil
		}
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, name+" must be YYYY-MM-DD")
		}
		if _, err := time.Parse(time.DateOnly, s); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, name+" must be YYYY-MM-DD")
		}
		*dst = &s
		return nil
	}
	for _, step := range []func() error{
		func() error { return str(f.Brand, "brand", 120, &a.Brand) },
		func() error { return str(f.Model, "model", 120, &a.Model) },
		func() error { return str(f.Serial, "serial", 120, &a.Serial) },
		func() error { return str(f.LocationLabel, "location_label", 120, &a.LocationLabel) },
		func() error { return str(f.InsuranceRef, "insurance_ref", 120, &a.InsuranceRef) },
		func() error { return str(f.Notes, "notes", 2000, &a.Notes) },
		func() error { return date(f.WarrantyUntil, "warranty_until", &a.WarrantyUntil) },
		func() error { return date(f.InsuredUntil, "insured_until", &a.InsuredUntil) },
		func() error { return costField(a, f.CostMinorUnits) },
		func() error { return custodianField(a, f.CustodianPartyID) },
	} {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func costField(a *Asset, raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		a.CostMinorUnits = nil
		return nil
	}
	var v int64
	if err := json.Unmarshal(raw, &v); err != nil || v < 0 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "cost_minor_units must be a non-negative integer")
	}
	a.CostMinorUnits = &v
	return nil
}

func custodianField(a *Asset, raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		a.CustodianPartyID = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "custodian_party_id must be a uuid")
	}
	id, err := uuid.Parse(s)
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "custodian_party_id must be a uuid")
	}
	a.CustodianPartyID = &id
	return nil
}

func (h Handler) getAsset(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	id, err := pathID(c)
	if err != nil {
		return err
	}
	item, err := h.Store.GetAsset(c.Context(), id)
	if err != nil {
		return assetError(err)
	}
	if err := requireSitePermission(c.Context(), item.SiteID, identity.PermAssetsRead); err != nil {
		return err
	}
	item.QRPayload = qrPayloadFor(item)
	maskAsset(c.Context(), &item)
	return c.JSON(item)
}

// scanAsset is GET /assets/scan?code=AST-0042: it resolves a scanned tag code
// to the asset. An unknown code and a code whose asset is outside the caller's
// sites get the same 404 response, so the endpoint cannot be used to probe for
// assets the caller may not read. Cost is masked as on the asset read.
func (h Handler) scanAsset(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	code := strings.TrimSpace(c.Query("code"))
	if code == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "code is required")
	}
	item, err := h.Store.GetAssetByCode(c.Context(), code)
	if errors.Is(err, ErrNotFound) {
		return assetError(ErrNotFound)
	}
	if err != nil {
		return assetError(err)
	}
	if !hasSitePermission(c.Context(), item.SiteID, identity.PermAssetsRead) {
		return assetError(ErrNotFound)
	}
	item.QRPayload = qrPayloadFor(item)
	maskAsset(c.Context(), &item)
	return c.JSON(item)
}

// patchRequest is the asset PATCH body: details only. Site, location, custodian
// and status change through move and status.
type patchRequest struct {
	ClassID         *string         `json:"class_id"`
	Code            *string         `json:"code"`
	Name            *string         `json:"name"`
	Brand           json.RawMessage `json:"brand"`
	Model           json.RawMessage `json:"model"`
	Serial          json.RawMessage `json:"serial"`
	Ownership       *string         `json:"ownership"`
	AcquiredOn      *string         `json:"acquired_on"`
	Acquisition     *string         `json:"acquisition"`
	CostMinorUnits  json.RawMessage `json:"cost_minor_units"`
	Quantity        *int32          `json:"quantity"`
	WarrantyUntil   json.RawMessage `json:"warranty_until"`
	InsuredUntil    json.RawMessage `json:"insured_until"`
	InsuranceRef    json.RawMessage `json:"insurance_ref"`
	Notes           json.RawMessage `json:"notes"`
	ExpectedVersion *int            `json:"expected_version"`
	Note            *string         `json:"note"`
}

func (h Handler) updateAsset(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var req patchRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid asset body")
	}
	current, err := h.Store.GetAsset(c.Context(), id)
	if err != nil {
		return assetError(err)
	}
	if err := requireSitePermission(c.Context(), current.SiteID, identity.PermAssetsWrite); err != nil {
		return err
	}
	if len(req.CostMinorUnits) > 0 && !canSeeCost(c.Context(), current.SiteID) {
		return identity.ContextForbiddenError(c.Context(), identity.PermAssetsCostRead, identity.SiteScope(current.SiteID.String()))
	}
	var refClass *uuid.UUID
	if req.ClassID != nil {
		cid, err := uuid.Parse(*req.ClassID)
		if err != nil || cid == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid class_id")
		}
		refClass = &cid
	}
	updated, err := h.Store.UpdateAsset(c.Context(), id, Mutation{
		Actor:           identity.Subject(c),
		Note:            req.Note,
		ExpectedVersion: req.ExpectedVersion,
		Apply: func(a *Asset) error {
			if refClass != nil {
				a.ClassID = *refClass
			}
			if req.Code != nil {
				a.Code = strings.TrimSpace(*req.Code)
			}
			if req.Name != nil {
				a.Name = strings.TrimSpace(*req.Name)
			}
			if req.Ownership != nil {
				if !validOwnership(*req.Ownership) {
					return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "ownership is not a known value")
				}
				a.Ownership = *req.Ownership
			}
			if req.Acquisition != nil {
				if !validAcquisition(*req.Acquisition) {
					return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "acquisition is not a known value")
				}
				a.Acquisition = *req.Acquisition
			}
			if req.AcquiredOn != nil {
				if _, err := time.Parse(time.DateOnly, *req.AcquiredOn); err != nil {
					return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "acquired_on must be YYYY-MM-DD")
				}
				a.AcquiredOn = *req.AcquiredOn
			}
			if req.Quantity != nil {
				if *req.Quantity < 1 {
					return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "quantity must be at least 1")
				}
				a.Quantity = *req.Quantity
			}
			if n := len([]rune(a.Code)); n < 1 || n > 40 {
				return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "code must be 1 to 40 characters")
			}
			if n := len([]rune(a.Name)); n < 1 || n > 160 {
				return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "name must be 1 to 160 characters")
			}
			return applyOptionalFields(a, optionalFields{
				Brand: req.Brand, Model: req.Model, Serial: req.Serial,
				CostMinorUnits: req.CostMinorUnits, WarrantyUntil: req.WarrantyUntil,
				InsuredUntil: req.InsuredUntil, InsuranceRef: req.InsuranceRef, Notes: req.Notes,
			})
		},
	})
	if err != nil {
		return assetError(err)
	}
	maskAsset(c.Context(), &updated)
	return c.JSON(updated)
}

type moveRequest struct {
	ToSiteID         *string         `json:"to_site_id"`
	LocationLabel    json.RawMessage `json:"location_label"`
	CustodianPartyID json.RawMessage `json:"custodian_party_id"`
	Note             *string         `json:"note"`
	ExpectedVersion  *int            `json:"expected_version"`
}

func (h Handler) moveAsset(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var req moveRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid move body")
	}
	current, err := h.Store.GetAsset(c.Context(), id)
	if err != nil {
		return assetError(err)
	}
	if err := requireSitePermission(c.Context(), current.SiteID, identity.PermAssetsMove); err != nil {
		return err
	}
	var target *uuid.UUID
	if req.ToSiteID != nil {
		sid, err := uuid.Parse(*req.ToSiteID)
		if err != nil || sid == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid to_site_id")
		}
		target = &sid
	}
	if target != nil && *target != current.SiteID {
		// A move to another site needs the permission on both sites.
		if err := requireSitePermission(c.Context(), *target, identity.PermAssetsMove); err != nil {
			return err
		}
		if h.Sites != nil {
			ok, err := h.Sites.SiteExists(c.Context(), *target)
			if err != nil {
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify site")
			}
			if !ok {
				return apierr.New(fiber.StatusNotFound, apierr.SiteNotFound, "site not found")
			}
		}
	}
	if len(req.CustodianPartyID) > 0 && !bytes.Equal(bytes.TrimSpace(req.CustodianPartyID), []byte("null")) {
		probe := Asset{}
		if err := custodianField(&probe, req.CustodianPartyID); err != nil {
			return err
		}
		if err := h.checkReferences(c.Context(), probe); err != nil {
			return err
		}
	}
	updated, err := h.Store.UpdateAsset(c.Context(), id, Mutation{
		Actor:           identity.Subject(c),
		Note:            req.Note,
		ExpectedVersion: req.ExpectedVersion,
		Apply: func(a *Asset) error {
			if target != nil {
				a.SiteID = *target
			}
			if len(req.LocationLabel) > 0 {
				if err := applyOptionalFields(a, optionalFields{LocationLabel: req.LocationLabel}); err != nil {
					return err
				}
			} else if target != nil && *target != current.SiteID {
				a.LocationLabel = nil
			}
			if len(req.CustodianPartyID) > 0 {
				if err := custodianField(a, req.CustodianPartyID); err != nil {
					return err
				}
			}
			return nil
		},
	})
	if err != nil {
		return assetError(err)
	}
	maskAsset(c.Context(), &updated)
	return c.JSON(updated)
}

type statusRequest struct {
	ToStatus        *string `json:"to_status"`
	DisposalKind    *string `json:"disposal_kind"`
	Note            *string `json:"note"`
	ExpectedVersion *int    `json:"expected_version"`
	// SaleAmountMinorUnits and BuyerPartyID describe a sale (disposal kind sale).
	// A priced sale asks finance for a draft in entry; nothing is posted here.
	SaleAmountMinorUnits *string `json:"sale_amount_minor_units"`
	BuyerPartyID         *string `json:"buyer_party_id"`
}

func (h Handler) changeStatus(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var req statusRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid status body")
	}
	if req.ToStatus == nil || !ValidStatus(Status(*req.ToStatus)) {
		return apierr.New(fiber.StatusBadRequest, apierr.AssetInvalidStatus, "to_status is not a known asset status")
	}
	to := Status(*req.ToStatus)
	var disposal *DisposalKind
	if req.DisposalKind != nil {
		k := DisposalKind(*req.DisposalKind)
		if !ValidDisposalKind(k) {
			return apierr.New(fiber.StatusBadRequest, apierr.AssetDisposalKindRequired, "disposal_kind is not a known value")
		}
		disposal = &k
	}
	current, err := h.Store.GetAsset(c.Context(), id)
	if err != nil {
		return assetError(err)
	}
	perm := identity.PermAssetsWrite
	if to == StatusDisposed {
		perm = identity.PermAssetsDispose
	}
	if err := requireSitePermission(c.Context(), current.SiteID, perm); err != nil {
		return err
	}
	mutation := Mutation{
		Actor:           identity.Subject(c),
		Note:            req.Note,
		ExpectedVersion: req.ExpectedVersion,
		Apply: func(a *Asset) error {
			if err := CheckTransition(a.Status, to); err != nil {
				return err
			}
			a.Status = to
			if to == StatusDisposed {
				if disposal == nil {
					return ErrDisposalKindRequired
				}
				a.DisposalKind = disposal
			} else {
				a.DisposalKind = nil
			}
			return nil
		},
	}
	var updated Asset
	if to == StatusDisposed && h.Bill != nil {
		sale, err := h.disposalSale(c, req, disposal)
		if err != nil {
			return err
		}
		updated, err = h.Bill.DisposeAsset(c.Context(), id, mutation, sale)
		if err != nil {
			return assetError(err)
		}
	} else {
		updated, err = h.Store.UpdateAsset(c.Context(), id, mutation)
		if err != nil {
			return assetError(err)
		}
	}
	maskAsset(c.Context(), &updated)
	return c.JSON(updated)
}

func (h Handler) listEvents(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	id, err := pathID(c)
	if err != nil {
		return err
	}
	item, err := h.Store.GetAsset(c.Context(), id)
	if err != nil {
		return assetError(err)
	}
	if err := requireSitePermission(c.Context(), item.SiteID, identity.PermAssetsHistoryRead); err != nil {
		return err
	}
	events, err := h.Store.ListEvents(c.Context(), id)
	if err != nil {
		return assetError(err)
	}
	return c.JSON(events)
}

func (h Handler) listRevisions(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	id, err := pathID(c)
	if err != nil {
		return err
	}
	item, err := h.Store.GetAsset(c.Context(), id)
	if err != nil {
		return assetError(err)
	}
	if err := requireSitePermission(c.Context(), item.SiteID, identity.PermAssetsHistoryRead); err != nil {
		return err
	}
	revs, err := h.Store.ListRevisions(c.Context(), id)
	if err != nil {
		return assetError(err)
	}
	return c.JSON(maskRevisions(c.Context(), item.SiteID, revs))
}

func parseBool(raw string) (bool, error) {
	switch strings.ToLower(raw) {
	case "true", "1":
		return true, nil
	case "false", "0":
		return false, nil
	}
	return false, errors.New("not a bool")
}
