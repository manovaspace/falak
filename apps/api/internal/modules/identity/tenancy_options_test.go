package identity

import (
	"testing"

	"github.com/google/uuid"
)

func TestTenancyOptionsNeverInventAFallbackOrganization(t *testing.T) {
	tests := []struct {
		name string
		auth Authenticator
		want int
	}{
		{"claim required", Authenticator{RequireOrgClaim: true, FallbackOrg: uuid.New()}, 0},
		{"no fallback configured", Authenticator{}, 0},
		{"explicit fallback", Authenticator{FallbackOrg: uuid.New()}, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := len(tc.auth.tenancyOptions()); got != tc.want {
				t.Fatalf("tenancyOptions() = %d options, want %d", got, tc.want)
			}
		})
	}
}
