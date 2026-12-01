package sales

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

var (
	// ErrInvalid indicates invalid caller input for a sales channel.
	ErrInvalid = errors.New("invalid sales input")
	// ErrNotFound indicates the requested sales channel does not exist in the organization.
	ErrNotFound = errors.New("sales channel not found")
)

type codedError struct {
	base    error
	status  int
	code    apierr.Code
	message string
}

func (e *codedError) Error() string { return e.message }

func (e *codedError) Unwrap() error { return e.base }

func invalidError(code apierr.Code, message string) error {
	return &codedError{base: ErrInvalid, status: fiber.StatusBadRequest, code: code, message: message}
}
