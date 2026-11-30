package parties

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

var (
	ErrNotFound              = errors.New("party not found")
	ErrConflict              = errors.New("party conflict")
	ErrInvalid               = errors.New("invalid party")
	ErrVersionConflict       = errors.New("party version conflict")
	ErrPaymentDetailNotFound = errors.New("party payment detail not found")
	ErrPaymentDetailInactive = errors.New("party payment detail is inactive")
	ErrEngagementNotFound    = errors.New("party engagement not found")
	ErrRevisionNotFound      = errors.New("party revision not found")
	ErrSiteNotFound          = errors.New("site not found")
)

type codedError struct {
	status  int
	code    apierr.Code
	message string
	base    error
}

func (e *codedError) Error() string { return e.message }
func (e *codedError) Unwrap() error { return e.base }

func invalidError(code apierr.Code, message string) error {
	return &codedError{status: fiber.StatusBadRequest, code: code, message: message, base: ErrInvalid}
}

func conflictError(code apierr.Code, message string) error {
	return &codedError{status: fiber.StatusConflict, code: code, message: message, base: ErrConflict}
}
