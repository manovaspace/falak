package people

import (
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
)

// Work-log limits: a day holds at most 1440 minutes and 10 shifts.
const (
	maxWorkLogMinutes = 1440
	maxWorkLogShifts  = 10
	maxWorkLogNote    = 500
	workLogDateLayout = "2006-01-02"
)

// registerWorkLogRoutes mounts the work-log and engagement-rate routes. Logs are gated
// per site: the route checks the permission at any site, and the handler checks the
// site of each record. Rates are pay terms, so they need the same two permissions as
// the People document.
func (h Handler) registerWorkLogRoutes(api fiber.Router) {
	record := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermPeopleWorkLogsRecord)
	api.Post("/people/work-logs", record, h.recordWorkLog)
	api.Get("/people/work-logs", record, h.listWorkLogs)
	api.Post("/people/engagement-rates", h.Auth.Middleware(identity.PermPeopleManage), h.Auth.Middleware(identity.PermPeoplePayrollRead), h.recordEngagementRate)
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
	site := identity.SiteScope(in.SiteID.String())
	if !identity.HasPermissionOn(c, identity.PermPeopleWorkLogsRecord, site) {
		return identity.ForbiddenError(c, identity.PermPeopleWorkLogsRecord, site)
	}
	saved, err := h.WorkLogs.RecordWorkLog(c.Context(), in, identity.Subject(c))
	switch {
	case errors.Is(err, ErrWorkLogDayTaken):
		return apierr.New(fiber.StatusConflict, apierr.Conflict, "this engagement already has a work log on that day")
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
	all, values, err := identity.AllowedSites(c.Context(), identity.PermPeopleWorkLogsRecord)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve site access")
	}
	sites := WorkLogSites{All: all}
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil {
			continue
		}
		sites.SiteIDs = append(sites.SiteIDs, id)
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
		return apierr.New(fiber.StatusConflict, apierr.Conflict, "this engagement already has a rate from that date")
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
	}
}
