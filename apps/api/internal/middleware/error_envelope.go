package middleware

import (
	"errors"
	"fmt"
	"html"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	orbit "github.com/manovaspace/orbit-observability"
)

// ErrorResponse represents a Goldstein-style standardized API error envelope.
type ErrorResponse struct {
	StatusCode int    `json:"statusCode"`
	Error      string `json:"error"`
	Message    string `json:"message"`
	RequestID  string `json:"requestId"`
	Timestamp  string `json:"timestamp"`
}

// internalErrorMessage is the only message clients see for an unexpected error.
// The real cause is logged server-side and never returned.
const internalErrorMessage = "internal server error"

// ErrorHandler is the global Go Fiber error handler middleware.
func ErrorHandler(c fiber.Ctx, err error) error {
	reqID, _ := c.Locals("requestId").(string)
	if reqID == "" {
		reqID = uuid.New().String()
		c.Set("X-Request-ID", reqID)
	}

	code := fiber.StatusInternalServerError
	message := internalErrorMessage
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		code = fiberErr.Code
		message = fiberErr.Message
		// Fiber v2 rendered an unmatched route as "Cannot <METHOD> <path>"; v3
		// returns the bare "Not Found". The published error body keeps the old
		// message.
		if errors.Is(err, fiber.ErrNotFound) {
			message = "Cannot " + c.Method() + " " + html.EscapeString(string(c.RequestCtx().URI().PathOriginal()))
		}
	} else {
		orbit.Logger().ErrorContext(c.Context(), "unhandled request error",
			"correlation_id", reqID,
			"error.type", fmt.Sprintf("%T", err),
			"error", err.Error(),
			"http.request.method", c.Method(),
			"http.route", c.Route().Path,
		)
	}

	return c.Status(code).JSON(ErrorResponse{
		StatusCode: code,
		Error:      "API_ERROR",
		Message:    message,
		RequestID:  reqID,
		Timestamp:  time.Now().Format(time.RFC3339),
	})
}
