package imports

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

// MaxLinesPerBatch bounds one import request.
const MaxLinesPerBatch = 1000

var sourceKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// SiteReader answers whether a site exists. nil skips the check; the foreign key
// still refuses an unknown site.
type SiteReader interface {
	SiteExists(ctx context.Context, id uuid.UUID) (bool, error)
}

// Handler serves the imports endpoints under /api/v1/imports.
type Handler struct {
	Store Store
	Sites SiteReader
	Auth  identity.Authenticator
}

// RegisterRoutes mounts /imports routes on api (/api/v1).
func (h Handler) RegisterRoutes(api fiber.Router) {
	g := api.Group("/imports")
	g.Post("/batches", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermImportsReview), h.createBatch)
	g.Post("/bank-statements", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermImportsReview), h.importBankStatement)
	g.Get("/batches", h.Auth.MiddlewareAnyScopedAcrossSites(batchQueryScopes, identity.PermImportsRead), h.listBatches)
	g.Get("/batches/:id", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermImportsRead), h.getBatch)
	g.Post("/batches/:id/lines/:line_id/review", h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermImportsReview), h.reviewLine)
}

func (h Handler) ready(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "imports service unavailable")
	}
	return nil
}

func importError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.NotFound, "import not found")
	case errors.Is(err, ErrLineAlreadyReviewed):
		return apierr.New(fiber.StatusConflict, apierr.Conflict, "line already reviewed; a skipped or reviewed line cannot change without a new batch")
	case errors.Is(err, ErrInvalidAction):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "action must be accept_as_draft, match or skip")
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "imports service error")
	}
}

func pathUUID(c fiber.Ctx, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params(name))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid id")
	}
	return id, nil
}

// ---- create ----

type createRequest struct {
	IdempotencyKey string        `json:"idempotency_key"`
	ScopeKind      string        `json:"scope_kind"`
	SiteID         *string       `json:"site_id"`
	AccountID      *string       `json:"account_id"`
	SourceKey      string        `json:"source_key"`
	PeriodStart    string        `json:"period_start"`
	PeriodEnd      string        `json:"period_end"`
	Lines          []lineRequest `json:"lines"`
}

type lineRequest struct {
	ExternalID     string          `json:"external_id"`
	RawValues      json.RawMessage `json:"raw_values"`
	MappingResult  json.RawMessage `json:"mapping_result"`
	SuggestedMatch json.RawMessage `json:"suggested_match"`
}

type createResponse struct {
	Batch        Batch    `json:"batch"`
	CreatedCount int      `json:"created_count"`
	AlreadySeen  []string `json:"already_seen_external_ids"`
	Replayed     bool     `json:"replayed"`
}

func (h Handler) createBatch(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	var req createRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid import batch body")
	}
	in, err := h.validateCreate(c, req)
	if err != nil {
		return err
	}
	subject := strings.TrimSpace(middleware.SubjectFromContext(c.Context()))
	if subject == "" {
		return apierr.New(fiber.StatusUnauthorized, apierr.AuthenticationRequired, "authentication required")
	}
	in.CreatedBy = subject
	result, err := h.Store.CreateBatch(c.Context(), in)
	if err != nil {
		return importError(err)
	}
	if result.Replayed {
		// The key named an existing batch. Its scope must be visible to the caller too.
		if err := requireBatchPermission(c.Context(), result.Batch, identity.PermImportsReview); err != nil {
			return err
		}
	}
	if result.AlreadySeen == nil {
		result.AlreadySeen = []string{}
	}
	status := fiber.StatusCreated
	if result.Replayed {
		status = fiber.StatusOK
	}
	return c.Status(status).JSON(createResponse{
		Batch:        result.Batch,
		CreatedCount: result.Created,
		AlreadySeen:  result.AlreadySeen,
		Replayed:     result.Replayed,
	})
}

// validateCreate checks the body and the caller's permission on the batch scope.
func (h Handler) validateCreate(c fiber.Ctx, req createRequest) (CreateInput, error) {
	key := strings.TrimSpace(req.IdempotencyKey)
	if n := len([]rune(key)); n < 1 || n > 128 {
		return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "idempotency_key must be 1 to 128 characters")
	}
	source := strings.TrimSpace(req.SourceKey)
	if !sourceKeyPattern.MatchString(source) {
		return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "source_key must be lowercase letters, digits and underscores")
	}
	start, err := time.Parse(time.DateOnly, req.PeriodStart)
	if err != nil {
		return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period_start must be a YYYY-MM-DD date")
	}
	end, err := time.Parse(time.DateOnly, req.PeriodEnd)
	if err != nil {
		return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period_end must be a YYYY-MM-DD date")
	}
	if end.Before(start) {
		return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDateRange, "period_end is before period_start")
	}
	if n := len(req.Lines); n < 1 || n > MaxLinesPerBatch {
		return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "lines must hold 1 to 1000 entries")
	}

	in := CreateInput{
		IdempotencyKey: key,
		SourceKey:      source,
		PeriodStart:    start.Format(time.DateOnly),
		PeriodEnd:      end.Format(time.DateOnly),
		Lines:          make([]LineInput, 0, len(req.Lines)),
	}
	switch ScopeKind(req.ScopeKind) {
	case ScopeSite:
		if req.SiteID == nil || req.AccountID != nil {
			return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "a site batch needs site_id and no account_id")
		}
		siteID, err := uuid.Parse(*req.SiteID)
		if err != nil || siteID == uuid.Nil {
			return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid site_id")
		}
		if err := requireSitePermission(c.Context(), siteID, identity.PermImportsReview); err != nil {
			return CreateInput{}, err
		}
		if h.Sites != nil {
			exists, err := h.Sites.SiteExists(c.Context(), siteID)
			if err != nil {
				return CreateInput{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check site")
			}
			if !exists {
				return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "site_id does not name a site")
			}
		}
		in.ScopeKind = ScopeSite
		in.SiteID = &siteID
	case ScopeAccount:
		if req.AccountID == nil || req.SiteID != nil {
			return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "an account batch needs account_id and no site_id")
		}
		accountID, err := uuid.Parse(*req.AccountID)
		if err != nil || accountID == uuid.Nil {
			return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid account_id")
		}
		if !identity.HasAuthorization(c.Context()) {
			return CreateInput{}, identity.ContextForbiddenError(c.Context(), identity.PermImportsReview)
		}
		if allowed, err := identity.ContextHasPermission(c.Context(), identity.PermImportsReview); err != nil || !allowed {
			return CreateInput{}, identity.ContextForbiddenError(c.Context(), identity.PermImportsReview)
		}
		in.ScopeKind = ScopeAccount
		in.AccountID = &accountID
	default:
		return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "scope_kind must be site or account")
	}

	for i, line := range req.Lines {
		externalID := strings.TrimSpace(line.ExternalID)
		if n := len([]rune(externalID)); n < 1 || n > 200 {
			return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "lines["+strconv.Itoa(i)+"].external_id must be 1 to 200 characters")
		}
		raw, err := objectOrAbsent(line.RawValues)
		if err != nil {
			return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "lines["+strconv.Itoa(i)+"].raw_values must be a JSON object")
		}
		mapping, err := objectOrAbsent(line.MappingResult)
		if err != nil {
			return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "lines["+strconv.Itoa(i)+"].mapping_result must be a JSON object")
		}
		suggested, err := objectOrAbsent(line.SuggestedMatch)
		if err != nil {
			return CreateInput{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "lines["+strconv.Itoa(i)+"].suggested_match must be a JSON object")
		}
		if raw == nil {
			raw = json.RawMessage(`{}`)
		}
		in.Lines = append(in.Lines, LineInput{ExternalID: externalID, RawValues: raw, MappingResult: mapping, SuggestedMatch: suggested})
	}
	return in, nil
}

// objectOrAbsent returns nil for an absent or JSON null value, the raw object
// for an object and an error for anything else.
func objectOrAbsent(raw json.RawMessage) (json.RawMessage, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}
	var probe map[string]json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &probe); err != nil || probe == nil {
		return nil, errors.New("not an object")
	}
	return json.RawMessage(trimmed), nil
}

// ---- list and get ----

func (h Handler) listBatches(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	filter := ListFilter{Page: page.Page, PageSize: page.PageSize}
	if raw := strings.TrimSpace(c.Query("site_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "invalid site_id")
		}
		filter.SiteID = &id
	}
	scope, err := siteScopeFor(c.Context(), identity.PermImportsRead)
	if err != nil {
		return err
	}
	filter.Scope = scope
	items, total, err := h.Store.ListBatches(c.Context(), filter)
	if err != nil {
		return importError(err)
	}
	return c.JSON(pagination.Result[Batch]{Items: items, Page: filter.Page, PageSize: filter.PageSize, Total: total})
}

func (h Handler) getBatch(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	id, err := pathUUID(c, "id")
	if err != nil {
		return err
	}
	batch, err := h.Store.GetBatch(c.Context(), id)
	if err != nil {
		return importError(err)
	}
	if err := requireBatchPermission(c.Context(), batch, identity.PermImportsRead); err != nil {
		return err
	}
	return c.JSON(batch)
}

// ---- review ----

type reviewRequest struct {
	Action          string  `json:"action"`
	MatchedRecordID *string `json:"matched_record_id"`
}

func (h Handler) reviewLine(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	batchID, err := pathUUID(c, "id")
	if err != nil {
		return err
	}
	lineID, err := pathUUID(c, "line_id")
	if err != nil {
		return err
	}
	var req reviewRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid review body")
	}
	in := ReviewInput{Action: ReviewAction(req.Action)}
	switch in.Action {
	case ActionAcceptAsDraft, ActionSkip:
		if req.MatchedRecordID != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "matched_record_id is only for action match")
		}
	case ActionMatch:
		if req.MatchedRecordID == nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "matched_record_id is required for action match")
		}
		recordID, err := uuid.Parse(*req.MatchedRecordID)
		if err != nil || recordID == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid matched_record_id")
		}
		in.MatchedRecordID = &recordID
	default:
		return importError(ErrInvalidAction)
	}
	subject := strings.TrimSpace(middleware.SubjectFromContext(c.Context()))
	if subject == "" {
		return apierr.New(fiber.StatusUnauthorized, apierr.AuthenticationRequired, "authentication required")
	}
	in.ReviewedBy = subject

	batch, err := h.Store.BatchHeader(c.Context(), batchID)
	if err != nil {
		return importError(err)
	}
	if err := requireBatchPermission(c.Context(), batch, identity.PermImportsReview); err != nil {
		return err
	}
	line, err := h.Store.ReviewLine(c.Context(), batchID, lineID, in)
	if err != nil {
		return importError(err)
	}
	return c.JSON(line)
}
