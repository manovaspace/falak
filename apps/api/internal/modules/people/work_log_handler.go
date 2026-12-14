package people

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/jalali"
)

// Work-log limits: a day holds at most 1440 minutes and 10 shifts.
const (
	maxWorkLogMinutes = 1440
	maxWorkLogShifts  = 10
	maxWorkLogNote    = 500
	// maxWorkLogVoidReason bounds the reason a log is voided with.
	maxWorkLogVoidReason = 500
	workLogDateLayout    = "2006-01-02"
)

// registerWorkLogRoutes mounts the work-log and engagement-rate routes. Logs are gated
// per site: the route checks the permission at any site, and the handler checks the
// site of each record. Rates are pay terms, so writing one needs the same two permissions
// as the People document, and reading one needs people.payroll.read.
func (h Handler) registerWorkLogRoutes(api fiber.Router) {
	record := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermPeopleWorkLogsRecord)
	api.Post("/people/work-logs", record, h.recordWorkLog)
	api.Get("/people/work-logs", record, h.listWorkLogs)
	api.Post("/people/work-logs/:id/void", record, h.voidWorkLog)
	api.Post("/people/engagement-rates", h.Auth.Middleware(identity.PermPeopleManage), h.Auth.Middleware(identity.PermPeoplePayrollRead), h.recordEngagementRate)
	api.Get("/people/engagement-rates", h.Auth.Middleware(identity.PermPeoplePayrollRead), h.getEngagementRates)
}

// workLogJSON is one work log. It carries hours and shifts only, never money.
type workLogJSON struct {
	ID           string    `json:"id"`
	EngagementID string    `json:"engagement_id"`
	PartyID      string    `json:"party_id"`
	SiteID       string    `json:"site_id"`
	LogDate      string    `json:"log_date"`
	Minutes      *int64    `json:"minutes"`
	Shifts       *int64    `json:"shifts"`
	Note         *string   `json:"note"`
	RecordedBy   string    `json:"recorded_by"`
	CreatedAt    time.Time `json:"created_at"`
	// The void fields are null on a live log. A voided log is returned only by the void route.
	VoidedAt   *time.Time `json:"voided_at"`
	VoidedBy   *string    `json:"voided_by"`
	VoidReason *string    `json:"void_reason"`
}

type voidWorkLogRequest struct {
	Reason string `json:"reason"`
}

type recordWorkLogRequest struct {
	EngagementID string  `json:"engagement_id"`
	PartyID      string  `json:"party_id"`
	SiteID       string  `json:"site_id"`
	LogDate      string  `json:"log_date"`
	Minutes      *int64  `json:"minutes"`
	Shifts       *int64  `json:"shifts"`
	Note         *string `json:"note"`
}

type recordEngagementRateRequest struct {
	EngagementID  string `json:"engagement_id"`
	EffectiveFrom string `json:"effective_from"`
	RateMinor     string `json:"rate_minor_units"`
}

func (h Handler) recordWorkLog(c fiber.Ctx) error {
	if h.WorkLogs == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "work logs are unavailable")
	}
	var request recordWorkLogRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be a work log")
	}
	in, err := request.toNewWorkLog()
	if err != nil {
		return err
	}
	if !hasWorkLogSitePermission(c.Context(), in.SiteID) {
		return identity.ContextForbiddenError(c.Context(), identity.PermPeopleWorkLogsRecord, identity.SiteScope(in.SiteID.String()))
	}
	saved, err := h.WorkLogs.RecordWorkLog(c.Context(), in, identity.Subject(c))
	switch {
	case errors.Is(err, ErrWorkLogDayTaken):
		return apierr.New(fiber.StatusConflict, apierr.WorkLogDayTaken, "this engagement already has a work log on that day")
	case errors.Is(err, ErrWorkLogNoRate):
		return apierr.New(fiber.StatusBadRequest, apierr.WorkLogNoRate, strings.TrimPrefix(err.Error(), ErrWorkLogNoRate.Error()+": "))
	case errors.Is(err, ErrWorkLogOutsideEngagement):
		return apierr.New(fiber.StatusBadRequest, apierr.WorkLogOutsideEngagement, strings.TrimPrefix(err.Error(), ErrWorkLogOutsideEngagement.Error()+": "))
	case errors.Is(err, ErrWorkLogWrongEngagementType):
		return apierr.New(fiber.StatusBadRequest, apierr.WorkLogWrongEngagementType, strings.TrimPrefix(err.Error(), ErrWorkLogWrongEngagementType.Error()+": "))
	case errors.Is(err, ErrWorkLogRefused):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, strings.TrimPrefix(err.Error(), ErrWorkLogRefused.Error()+": "))
	case err != nil:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to record the work log")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Status(fiber.StatusCreated).JSON(workLogResponse(saved))
}

func (h Handler) listWorkLogs(c fiber.Ctx) error {
	if h.WorkLogs == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "work logs are unavailable")
	}
	period := strings.TrimSpace(c.Query("period"))
	if !ValidPeriod(period) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, ErrPayslipPeriod.Error())
	}
	sites, err := workLogSitesFor(c.Context())
	if err != nil {
		return err
	}
	logs, err := h.WorkLogs.ListWorkLogs(c.Context(), period, sites)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load work logs")
	}
	items := make([]workLogJSON, 0, len(logs))
	for _, log := range logs {
		items = append(items, workLogResponse(log))
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(fiber.Map{"period": period, "items": items})
}

// voidWorkLog voids one live log with a reason. The log keeps its row and its void fields,
// stops counting for pay, and the same engagement may record that day again. The caller
// must hold people.work_logs.record at the log's site.
func (h Handler) voidWorkLog(c fiber.Ctx) error {
	if h.WorkLogs == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "work logs are unavailable")
	}
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "work log id must be a UUID")
	}
	var request voidWorkLogRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be {reason}")
	}
	reason := strings.TrimSpace(request.Reason)
	if reason == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.ReasonRequired, "reason is required to void a work log")
	}
	if utf8.RuneCountInString(reason) > maxWorkLogVoidReason {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidReason, "reason is at most 500 characters")
	}
	// The permit callback sees the locked log, so the site it names is the one checked.
	var denied WorkLog
	saved, err := h.WorkLogs.VoidWorkLog(c.Context(), id, reason, identity.Subject(c), func(log WorkLog) bool {
		denied = log
		return hasWorkLogSitePermission(c.Context(), log.SiteID)
	})
	switch {
	case errors.Is(err, ErrWorkLogNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.NotFound, "work log not found")
	case errors.Is(err, ErrWorkLogForbidden):
		return identity.ContextForbiddenError(c.Context(), identity.PermPeopleWorkLogsRecord, identity.SiteScope(denied.SiteID.String()))
	case errors.Is(err, ErrWorkLogAlreadyVoid):
		return apierr.New(fiber.StatusConflict, apierr.Conflict, "this work log is already void")
	case err != nil:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to void the work log")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(workLogResponse(saved))
}

// hasWorkLogSitePermission reports whether ctx carries authorization and holds
// people.work_logs.record on siteID. Missing authorization fails closed.
func hasWorkLogSitePermission(ctx context.Context, siteID uuid.UUID) bool {
	if !identity.HasAuthorization(ctx) {
		return false
	}
	allowed, err := identity.ContextHasPermission(ctx, identity.PermPeopleWorkLogsRecord, identity.SiteScope(siteID.String()))
	return err == nil && allowed
}

// workLogSitesFor resolves the caller's allowed sites for work-log list queries.
// Without an attached authorization context it fails closed (no sites).
func workLogSitesFor(ctx context.Context) (WorkLogSites, error) {
	if !identity.HasAuthorization(ctx) {
		return WorkLogSites{All: false, SiteIDs: []uuid.UUID{}}, nil
	}
	all, values, err := identity.AllowedSites(ctx, identity.PermPeopleWorkLogsRecord)
	if err != nil {
		return WorkLogSites{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve site access")
	}
	sites := WorkLogSites{All: all}
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil {
			continue
		}
		sites.SiteIDs = append(sites.SiteIDs, id)
	}
	return sites, nil
}

// engagementRateJSON is one rate row: the date it takes effect and the amount as text.
type engagementRateJSON struct {
	EffectiveFrom string `json:"effective_from"`
	RateMinor     string `json:"rate_minor_units"`
}

// getEngagementRates answers the rate in effect today and the rate history of one engagement.
// Rates are money, so the caller needs people.payroll.read; the route refuses it otherwise.
func (h Handler) getEngagementRates(c fiber.Ctx) error {
	if h.WorkLogs == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "engagement rates are unavailable")
	}
	engagement, err := uuid.Parse(strings.TrimSpace(c.Query("engagement_id")))
	if err != nil || engagement == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "engagement_id must be a UUID")
	}
	now := time.Now()
	history, err := h.WorkLogs.EngagementRates(c.Context(), engagement, now)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load the engagement rates")
	}
	items := make([]engagementRateJSON, 0, len(history.History))
	for _, rate := range history.History {
		items = append(items, engagementRateJSON{
			EffectiveFrom: rate.EffectiveFrom.Format(workLogDateLayout),
			RateMinor:     strconv.FormatInt(rate.RateMinor, 10),
		})
	}
	var inEffect *engagementRateJSON
	if history.InEffect != nil {
		inEffect = &engagementRateJSON{
			EffectiveFrom: history.InEffect.EffectiveFrom.Format(workLogDateLayout),
			RateMinor:     strconv.FormatInt(history.InEffect.RateMinor, 10),
		}
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(fiber.Map{
		"engagement_id":  engagement.String(),
		"as_of":          now.In(jalali.Tehran).Format(workLogDateLayout),
		"rate_in_effect": inEffect,
		"history":        items,
	})
}

func (h Handler) recordEngagementRate(c fiber.Ctx) error {
	if h.WorkLogs == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "engagement rates are unavailable")
	}
	var request recordEngagementRateRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "request body must be an engagement rate")
	}
	in, err := request.toNewRate()
	if err != nil {
		return err
	}
	err = h.WorkLogs.RecordEngagementRate(c.Context(), in, identity.Subject(c))
	switch {
	case errors.Is(err, ErrEngagementRateDateTaken):
		return apierr.New(fiber.StatusConflict, apierr.EngagementRateDateTaken, "this engagement already has a rate from that date")
	case errors.Is(err, ErrWorkLogWrongEngagementType):
		return apierr.New(fiber.StatusBadRequest, apierr.WorkLogWrongEngagementType, strings.TrimPrefix(err.Error(), ErrWorkLogWrongEngagementType.Error()+": "))
	case errors.Is(err, ErrWorkLogRefused):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, strings.TrimPrefix(err.Error(), ErrWorkLogRefused.Error()+": "))
	case err != nil:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to record the engagement rate")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"engagement_id":    in.EngagementID.String(),
		"effective_from":   in.EffectiveFrom.Format(workLogDateLayout),
		"rate_minor_units": strconv.FormatInt(in.RateMinor, 10),
	})
}

// toNewWorkLog checks the request shape. The database checks the log against its
// engagement; this only checks what the request alone can show.
func (r recordWorkLogRequest) toNewWorkLog() (NewWorkLog, error) {
	engagement, err := uuid.Parse(strings.TrimSpace(r.EngagementID))
	if err != nil || engagement == uuid.Nil {
		return NewWorkLog{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "engagement_id must be a UUID")
	}
	party, err := uuid.Parse(strings.TrimSpace(r.PartyID))
	if err != nil || party == uuid.Nil {
		return NewWorkLog{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "party_id must be a UUID")
	}
	site, err := uuid.Parse(strings.TrimSpace(r.SiteID))
	if err != nil || site == uuid.Nil {
		return NewWorkLog{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "site_id must be a UUID")
	}
	logDate, err := time.Parse(workLogDateLayout, strings.TrimSpace(r.LogDate))
	if err != nil {
		return NewWorkLog{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "log_date must be YYYY-MM-DD")
	}
	if (r.Minutes == nil) == (r.Shifts == nil) {
		return NewWorkLog{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "record minutes for an hourly engagement or shifts for a daily one, not both or neither")
	}
	if r.Minutes != nil && (*r.Minutes < 1 || *r.Minutes > maxWorkLogMinutes) {
		return NewWorkLog{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "minutes must be between 1 and 1440")
	}
	if r.Shifts != nil && (*r.Shifts < 1 || *r.Shifts > maxWorkLogShifts) {
		return NewWorkLog{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "shifts must be between 1 and 10")
	}
	if r.Note != nil && utf8.RuneCountInString(*r.Note) > maxWorkLogNote {
		return NewWorkLog{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "note must be at most 500 characters")
	}
	return NewWorkLog{
		EngagementID: engagement,
		PartyID:      party,
		SiteID:       site,
		LogDate:      logDate,
		Minutes:      r.Minutes,
		Shifts:       r.Shifts,
		Note:         r.Note,
	}, nil
}

// toNewRate checks an engagement rate request. The rate is text, as money is elsewhere
// in People, so no digit is lost in a JSON number.
func (r recordEngagementRateRequest) toNewRate() (NewEngagementRate, error) {
	engagement, err := uuid.Parse(strings.TrimSpace(r.EngagementID))
	if err != nil || engagement == uuid.Nil {
		return NewEngagementRate{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "engagement_id must be a UUID")
	}
	effective, err := time.Parse(workLogDateLayout, strings.TrimSpace(r.EffectiveFrom))
	if err != nil {
		return NewEngagementRate{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "effective_from must be YYYY-MM-DD")
	}
	rate, err := strconv.ParseInt(strings.TrimSpace(r.RateMinor), 10, 64)
	if err != nil || rate < 0 || rate > maxWorkRateMinor {
		return NewEngagementRate{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "rate_minor_units must be a whole number of Rial minor units, zero or more")
	}
	if !isWholeTomanMinor(rate) {
		return NewEngagementRate{}, apierr.New(fiber.StatusBadRequest, apierr.FractionalToman, "the rate is not a whole Toman; rate_minor_units must be a multiple of 10")
	}
	return NewEngagementRate{EngagementID: engagement, EffectiveFrom: effective, RateMinor: rate}, nil
}

func workLogResponse(log WorkLog) workLogJSON {
	return workLogJSON{
		ID:           log.ID.String(),
		EngagementID: log.EngagementID.String(),
		PartyID:      log.PartyID.String(),
		SiteID:       log.SiteID.String(),
		LogDate:      log.LogDate.Format(workLogDateLayout),
		Minutes:      log.Minutes,
		Shifts:       log.Shifts,
		Note:         log.Note,
		RecordedBy:   log.RecordedBy,
		CreatedAt:    log.CreatedAt,
		VoidedAt:     log.VoidedAt,
		VoidedBy:     log.VoidedBy,
		VoidReason:   log.VoidReason,
	}
}
