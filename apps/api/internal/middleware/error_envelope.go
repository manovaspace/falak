package middleware

import (
	"errors"
	"html"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// ErrorResponse represents a Goldstein-style standardized API error envelope.
type ErrorResponse struct {
	StatusCode int    `json:"statusCode"`
	Error      string `json:"error"`
	Message    string `json:"message"`
	RequestID  string `json:"requestId"`
	Timestamp  string `json:"timestamp"`
}

// ErrorHandler is the global Go Fiber error handler middleware.
func ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	reqID, _ := c.Locals("requestId").(string)
	if reqID == "" {
		reqID = uuid.New().String()
		c.Set("X-Request-ID", reqID)
	}

	// Fiber v2 rendered an unmatched route as "Cannot <METHOD> <path>"; v3
	// returns the bare "Not Found". The published error body keeps the old
	// message.
	message := err.Error()
	if errors.Is(err, fiber.ErrNotFound) {
		message = "Cannot " + c.Method() + " " + html.EscapeString(string(c.RequestCtx().URI().PathOriginal()))
	}

	return c.Status(code).JSON(ErrorResponse{
		StatusCode: code,
		Error:      "API_ERROR",
		Message:    message,
		RequestID:  reqID,
		Timestamp:  time.Now().Format(time.RFC3339),
	})
}
