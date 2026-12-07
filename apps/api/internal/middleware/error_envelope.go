package middleware

import (
	"errors"
	"fmt"
	"html"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	orbit "github.com/manovaspace/orbit-kit/observability"

	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// ErrorResponse represents a Goldstein-style standardized API error envelope.
type ErrorResponse struct {
	StatusCode        int            `json:"statusCode"`
	Error             string         `json:"error"`
	Message           string         `json:"message"`
	RequestID         string         `json:"requestId"`
	Timestamp         string         `json:"timestamp"`
	Reason            string         `json:"reason,omitempty"`
	MissingPermission string         `json:"missing_permission,omitempty"`
	FixableBy         []string       `json:"fixable_by,omitempty"`
	Module            string         `json:"module,omitempty"`
	LimitMinorUnits   any            `json:"limit_minor_units,omitempty"`
	Details           map[string]any `json:"details,omitempty"`
}

// internalErrorMessage is the only message clients see for an unexpected error.
// The real cause is logged server-side and never returned.
const internalErrorMessage = "internal server error"

// resolveRequestID returns the request ID from locals or request header, or generates a new one.
// It ensures the correlation ID is stored on c.Locals and the response header X-Request-ID is set.
func resolveRequestID(c fiber.Ctx) string {
	reqID, _ := c.Locals("requestId").(string)
	if reqID == "" {
		reqID = c.Get("X-Request-ID")
	}
	if reqID == "" {
		reqID = uuid.New().String()
	}
	c.Locals("requestId", reqID)
	c.Set("X-Request-ID", reqID)
	return reqID
}

// RespondError renders a standardized ErrorResponse envelope.
func RespondError(c fiber.Ctx, status int, errorCode apierr.Code, message string, extra ...fiber.Map) error {
	reqID := resolveRequestID(c)

	resp := ErrorResponse{
		StatusCode: status,
		Error:      string(errorCode),
		Message:    message,
		RequestID:  reqID,
		Timestamp:  time.Now().Format(time.RFC3339),
	}

	if len(extra) > 0 {
		var details map[string]any
		for _, m := range extra {
			for k, v := range m {
				if k == "module" {
					if modStr, ok := v.(string); ok {
						resp.Module = modStr
					} else if v != nil {
						resp.Module = fmt.Sprint(v)
					}
					continue
				}
				if status == fiber.StatusForbidden {
					switch k {
					case "reason":
						if s, ok := v.(string); ok {
							resp.Reason = s
						} else if v != nil {
							resp.Reason = fmt.Sprint(v)
						}
						continue
					case "missing_permission":
						if s, ok := v.(string); ok {
							resp.MissingPermission = s
						} else if v != nil {
							resp.MissingPermission = fmt.Sprint(v)
						}
						continue
					case "fixable_by":
						if roles, ok := v.([]string); ok {
							resp.FixableBy = roles
						}
						continue
					case "limit_minor_units":
						resp.LimitMinorUnits = v
						continue
					}
				}
				if k == "details" {
					if dMap, ok := v.(map[string]any); ok {
						for dk, dv := range dMap {
							if details == nil {
								details = make(map[string]any)
							}
							details[dk] = dv
						}
						continue
					}
					if fMap, ok := v.(fiber.Map); ok {
						for dk, dv := range fMap {
							if details == nil {
								details = make(map[string]any)
							}
							details[dk] = dv
						}
						continue
					}
				}
				if details == nil {
					details = make(map[string]any)
				}
				details[k] = v
			}
		}
		if len(details) > 0 {
			resp.Details = details
		}
	}

	if status == fiber.StatusForbidden {
		applyForbiddenDefaults(&resp, errorCode)
	}

	return c.Status(status).JSON(resp)
}

// FixableByResolver resolves fixable_by roles from role definitions when a
// 403 error does not carry an explicit fixable_by list. Wired at startup.
var FixableByResolver func(code apierr.Code) []string

func applyForbiddenDefaults(resp *ErrorResponse, code apierr.Code) {
	var defaultReason string
	var defaultFixable []string
	switch code {
	case apierr.ModuleNotEnabled:
		defaultReason = "module_not_enabled"
		defaultFixable = []string{"owner"}
	case apierr.PeriodClosed:
		defaultReason = "period_closed"
		defaultFixable = []string{"owner", "admin", "accountant"}
	case apierr.MembershipSuspended:
		defaultReason = "member_suspended"
		defaultFixable = []string{"owner", "admin"}
	case apierr.AmountLimitExceeded:
		defaultReason = "amount_limit_exceeded"
		defaultFixable = []string{"owner", "admin"}
	case apierr.MembershipRemoved:
		defaultReason = "membership_removed"
		defaultFixable = []string{"owner", "admin"}
	case apierr.OrgNotProvisioned:
		defaultReason = "org_not_provisioned"
	case apierr.OrgSuspended:
		defaultReason = "org_suspended"
	case apierr.SubscriptionSuspended:
		defaultReason = "subscription_suspended"
		defaultFixable = []string{"owner"}
	case apierr.SubscriptionExpired:
		defaultReason = "subscription_expired"
		defaultFixable = []string{"owner"}
	case apierr.WorkspaceFull:
		defaultReason = "workspace_full"
		defaultFixable = []string{"owner"}
	case apierr.RoleEscalation, apierr.AccountRenameForbidden:
		defaultReason = "forbidden"
		defaultFixable = []string{"owner"}
	case apierr.AccessNotAssigned, apierr.Forbidden, apierr.PermissionRequired:
		defaultReason = "forbidden"
		defaultFixable = []string{"owner", "admin"}
	default:
		defaultReason = string(code)
	}
	if resp.Reason == "" {
		resp.Reason = defaultReason
	}
	if len(resp.FixableBy) == 0 && FixableByResolver != nil {
		resp.FixableBy = FixableByResolver(code)
	}
	if len(resp.FixableBy) == 0 && len(defaultFixable) > 0 {
		resp.FixableBy = defaultFixable
	}
	resp.FixableBy = filterOutDeveloper(resp.FixableBy)
}

func filterOutDeveloper(roles []string) []string {
	if len(roles) == 0 {
		return nil
	}
	out := make([]string, 0, len(roles))
	for _, r := range roles {
		if r == "" || r == "developer" {
			continue
		}
		out = append(out, r)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func renderFailure(c fiber.Ctx, failure *apierr.Failure) error {
	if failure.Status != fiber.StatusForbidden && failure.Module == "" && len(failure.Details) == 0 {
		return RespondError(c, failure.Status, failure.Code, failure.Message)
	}
	extra := fiber.Map{}
	if failure.Module != "" {
		extra["module"] = failure.Module
	}
	if failure.Reason != "" {
		extra["reason"] = failure.Reason
	}
	if failure.MissingPermission != "" {
		extra["missing_permission"] = failure.MissingPermission
	}
	fixableBy := failure.FixableBy
	if len(fixableBy) == 0 && failure.Status == fiber.StatusForbidden && len(failure.Details) > 0 {
		if fb, ok := failure.Details["fixable_by"].([]string); ok {
			fixableBy = fb
		}
	}
	if len(fixableBy) > 0 {
		extra["fixable_by"] = fixableBy
	}
	if failure.LimitMinorUnits != nil {
		extra["limit_minor_units"] = failure.LimitMinorUnits
	}
	if len(failure.Details) > 0 {
		extra["details"] = failure.Details
	}
	if len(extra) == 0 {
		return RespondError(c, failure.Status, failure.Code, failure.Message)
	}
	return RespondError(c, failure.Status, failure.Code, failure.Message, extra)
}

// ErrorHandler is the global Go Fiber error handler middleware.
func ErrorHandler(c fiber.Ctx, err error) error {
	var failure *apierr.Failure
	if errors.As(err, &failure) {
		return renderFailure(c, failure)
	}
	status := fiber.StatusInternalServerError
	code := apierr.InternalError
	message := internalErrorMessage
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		status = fiberErr.Code
		code = apierr.FromStatus(fiberErr.Code)
		message = fiberErr.Message
		// Fiber v2 rendered an unmatched route as "Cannot <METHOD> <path>"; v3
		// returns the bare "Not Found". The published error body keeps the old
		// message.
		if errors.Is(err, fiber.ErrNotFound) {
			message = "Cannot " + c.Method() + " " + html.EscapeString(string(c.RequestCtx().URI().PathOriginal()))
		}
	} else {
		reqID := resolveRequestID(c)
		orbit.Logger().ErrorContext(c.Context(), "unhandled request error",
			"correlation_id", reqID,
			"error.type", fmt.Sprintf("%T", err),
			"error", err.Error(),
			"http.request.method", c.Method(),
			"http.route", c.Route().Path,
		)
	}

	return RespondError(c, status, code, message)
}

// Failure is a refusal with a stable machine code. Helpers that have no response
// to write return it, and the handler renders it with RespondFailure.
type Failure = apierr.Failure

// RespondFailure renders a Failure through RespondError. Any other error is
// returned unchanged for the central error handler.
func RespondFailure(c fiber.Ctx, err error) error {
	var failure *Failure
	if errors.As(err, &failure) {
		return renderFailure(c, failure)
	}
	return err
}
