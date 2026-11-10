package entitlements

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrInvalidLimits is returned when any limit value is negative.
	ErrInvalidLimits = errors.New("invalid limits: limit cannot be negative")
	// ErrReasonRequired is returned when a change reason is less than 3 characters.
	ErrReasonRequired = errors.New("reason required: must be at least 3 characters")
)

// LimitOverrides represents the custom per-tenant limit overrides.
type LimitOverrides struct {
	OrgID     uuid.UUID `json:"org_id"`
	Limits    Limits    `json:"limits"`
	ChangedBy string    `json:"changed_by"`
	Reason    string    `json:"reason"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Usage reflects the billable resource counts read from metering.
type Usage struct {
	Seats            int64     `json:"seats"`
	ActiveItems      int64     `json:"active_items"`
	ReceiptsPerMonth int64     `json:"receipts_per_month"`
	StorageBytes     int64     `json:"storage_bytes"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ValidateLimits verifies that any specified limit is non-negative.
func ValidateLimits(l Limits) error {
	if l.Seats != nil && *l.Seats < 0 {
		return fmt.Errorf("%w: seats", ErrInvalidLimits)
	}
	if l.ActiveItems != nil && *l.ActiveItems < 0 {
		return fmt.Errorf("%w: active_items", ErrInvalidLimits)
	}
	if l.ReceiptsPerMonth != nil && *l.ReceiptsPerMonth < 0 {
		return fmt.Errorf("%w: receipts_per_month", ErrInvalidLimits)
	}
	if l.StorageBytes != nil && *l.StorageBytes < 0 {
		return fmt.Errorf("%w: storage_bytes", ErrInvalidLimits)
	}
	return nil
}

// ValidateReason trims and ensures reason meets the 3-character floor.
func ValidateReason(reason string) (string, error) {
	trimmed := strings.TrimSpace(reason)
	if len([]rune(trimmed)) < 3 {
		return "", ErrReasonRequired
	}
	return trimmed, nil
}
