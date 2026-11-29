package structure

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

var (
	ErrInvalid  = errors.New("invalid structure input")
	ErrNotFound = errors.New("site not found")
	ErrConflict = errors.New("site state conflict")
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

func conflictError(code apierr.Code, message string) error {
	return &codedError{base: ErrConflict, status: fiber.StatusConflict, code: code, message: message}
}
