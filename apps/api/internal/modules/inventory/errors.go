package inventory

import "errors"

var (
	ErrInvalid   = errors.New("invalid inventory input")
	ErrNotFound  = errors.New("inventory entity not found")
	ErrConflict  = errors.New("inventory entity conflicts with existing data")
	ErrForbidden = errors.New("forbidden")
)
