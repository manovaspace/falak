package entitlements_test

import (
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
)

func TestEffectiveStateFollowsSubscriptionTable(t *testing.T) {
	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)
	for _, tc := range []struct {
		name   string
		status string
		endsAt *time.Time
		want   entitlements.SubscriptionState
	}{
		{"suspended without end date", entitlements.SubscriptionSuspended, nil, entitlements.StateSuspended},
		{"suspended with future end date", entitlements.SubscriptionSuspended, &future, entitlements.StateSuspended},
		{"suspended with past end date", entitlements.SubscriptionSuspended, &past, entitlements.StateSuspended},
		{"active without end date", entitlements.SubscriptionActive, nil, entitlements.StateActive},
		{"active with future end date", entitlements.SubscriptionActive, &future, entitlements.StateActive},
		{"active with past end date", entitlements.SubscriptionActive, &past, entitlements.StateExpired},
		{"active ending exactly now", entitlements.SubscriptionActive, &now, entitlements.StateExpired},
		{"trial without end date", entitlements.SubscriptionTrial, nil, entitlements.StateTrial},
		{"trial with future end date", entitlements.SubscriptionTrial, &future, entitlements.StateTrial},
		{"trial with past end date", entitlements.SubscriptionTrial, &past, entitlements.StateExpired},
		{"trial ending exactly now", entitlements.SubscriptionTrial, &now, entitlements.StateExpired},
		{"unknown status fails closed", "cancelled", nil, entitlements.StateSuspended},
		{"empty status fails closed", "", &future, entitlements.StateSuspended},
	} {
		if got := entitlements.EffectiveState(tc.status, tc.endsAt, now); got != tc.want {
			t.Fatalf("%s: EffectiveState(%q) = %q, want %q", tc.name, tc.status, got, tc.want)
		}
	}
}

func TestSubscriptionStateAllowsWritesOnlyWhenActiveOrTrial(t *testing.T) {
	for state, want := range map[entitlements.SubscriptionState]bool{
		entitlements.StateActive:    true,
		entitlements.StateTrial:     true,
		entitlements.StateSuspended: false,
		entitlements.StateExpired:   false,
	} {
		if got := state.AllowsWrites(); got != want {
			t.Fatalf("%q.AllowsWrites() = %v, want %v", state, got, want)
		}
	}
}
