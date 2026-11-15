package entitlements

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// The effective subscription state of an organization. It is computed from the
// stored status, the optional end date and the current time; the stored status
// itself never changes when a subscription ends.
//
//	status     ends_at                 state
//	suspended  any                     suspended
//	active     set and now >= ends_at  expired
//	trial      set and now >= ends_at  expired
//	active     nil or in the future    active
//	trial      nil or in the future    trial
//	(no row)   -                       active (legacy organizations keep working)
//
// An unknown status is treated as suspended (fail closed). active and trial
// allow writes; suspended and expired refuse writes and keep reads. The gate
// covers the module route groups only, see RequireWritableSubscription.

// SubscriptionState is the effective state of an organization's subscription.
type SubscriptionState string

const (
	// StateActive is a paid subscription in good standing.
	StateActive SubscriptionState = "active"
	// StateTrial is a trial that has not ended.
	StateTrial SubscriptionState = "trial"
	// StateSuspended is a subscription the operator suspended. Writes are refused.
	StateSuspended SubscriptionState = "suspended"
	// StateExpired is an active or trial subscription whose end date has passed.
	// Writes are refused.
	StateExpired SubscriptionState = "expired"
)

// EffectiveState maps a stored subscription status and end date to the state
// the product enforces at now. It is pure: callers pass the clock.
func EffectiveState(status string, endsAt *time.Time, now time.Time) SubscriptionState {
	switch status {
	case SubscriptionActive, SubscriptionTrial:
		if endsAt != nil && !now.Before(*endsAt) {
			return StateExpired
		}
		if status == SubscriptionTrial {
			return StateTrial
		}
		return StateActive
	default:
		// suspended, and any unknown status, refuse writes.
		return StateSuspended
	}
}

// AllowsWrites reports whether the state admits writes to the module routes.
func (s SubscriptionState) AllowsWrites() bool {
	return s == StateActive || s == StateTrial
}

// SubscriptionStates reads the effective subscription state of an organization.
// RequireWritableSubscription consumes it.
type SubscriptionStates interface {
	SubscriptionState(ctx context.Context, orgID uuid.UUID) (SubscriptionState, error)
}

// SubscriptionState returns the organization's effective state now. An
// organization without a subscription row is active.
func (s *PostgresStore) SubscriptionState(ctx context.Context, orgID uuid.UUID) (SubscriptionState, error) {
	subscription, err := s.GetSubscription(ctx, orgID)
	if err != nil {
		return "", err
	}
	if subscription == nil {
		return StateActive, nil
	}
	return EffectiveState(subscription.Status, subscription.EndsAt, time.Now()), nil
}
