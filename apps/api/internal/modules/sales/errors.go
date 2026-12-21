package sales

import (
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

var (
	// ErrInvalid indicates invalid caller input for a sales channel or day close.
	ErrInvalid = errors.New("invalid sales input")
	// ErrNotFound indicates the requested sales channel does not exist in the organization.
	ErrNotFound = errors.New("sales channel not found")
	// ErrDayCloseNotFound indicates the requested day close does not exist in the organization.
	ErrDayCloseNotFound = errors.New("day close not found")
	// ErrDayCloseConflict indicates a duplicate or invalid-state transition on a day close.
	ErrDayCloseConflict = errors.New("day close conflict")
	// ErrVersionConflict indicates an optimistic-concurrency version mismatch.
	ErrVersionConflict = errors.New("day close version conflict")
	// ErrMoneyAccountNotFound indicates a referenced money account does not exist in the organization.
	ErrMoneyAccountNotFound = errors.New("money account not found")
	// ErrPeriodClosed indicates the target fiscal period is closed for posting.
	ErrPeriodClosed = errors.New("fiscal period is closed")
	// ErrTipBoxNotFound indicates the site has no active tip box to pay tips from.
	ErrTipBoxNotFound = errors.New("no active tip box configured for site")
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
	return &codedError{base: ErrDayCloseConflict, status: fiber.StatusConflict, code: code, message: message}
}

// UnmappedPaymentMethodError reports a day close line whose payment method (and
// optional channel) has no configured money account mapping on the site.
type UnmappedPaymentMethodError struct {
	PaymentMethod string
	ChannelID     *uuid.UUID
	ChannelName   string
}

func (e *UnmappedPaymentMethodError) Error() string {
	if e.ChannelID != nil {
		label := e.ChannelName
		if label == "" {
			label = e.ChannelID.String()
		}
		return fmt.Sprintf("missing money account mapping for channel '%s' and payment method '%s'", label, e.PaymentMethod)
	}
	return fmt.Sprintf("missing money account mapping for payment method '%s'", e.PaymentMethod)
}
