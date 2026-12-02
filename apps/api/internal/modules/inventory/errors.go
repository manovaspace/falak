package inventory

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

var (
	ErrInvalid   = errors.New("invalid inventory input")
	ErrNotFound  = errors.New("inventory entity not found")
	ErrConflict  = errors.New("inventory entity conflicts with existing data")
	ErrForbidden = errors.New("forbidden")
)

// codedError is a refusal with a stable machine code. It unwraps to its
// sentinel, so errors.Is(err, ErrConflict) and ErrForbidden keep holding for
// existing callers. Error returns only the client-safe message.
type codedError struct {
	base    error
	status  int
	code    apierr.Code
	message string
	perm    authorization.Permission
}

func (e *codedError) Error() string { return e.message }

func (e *codedError) Unwrap() error { return e.base }

// conflictError returns a 409 refusal that unwraps to ErrConflict.
func conflictError(code apierr.Code, message string) error {
	return &codedError{base: ErrConflict, status: fiber.StatusConflict, code: code, message: message}
}

// forbiddenError returns a 403 refusal that unwraps to ErrForbidden.
func forbiddenError(code apierr.Code, message string, perm ...authorization.Permission) error {
	var p authorization.Permission
	if len(perm) > 0 {
		p = perm[0]
	}
	return &codedError{base: ErrForbidden, status: fiber.StatusForbidden, code: code, message: message, perm: p}
}
