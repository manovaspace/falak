package sales

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// ChannelKind is the closed set of sales channel kinds (Money doc §17.1).
type ChannelKind string

const (
	KindDineIn      ChannelKind = "dine_in"
	KindTakeaway    ChannelKind = "takeaway"
	KindOwnDelivery ChannelKind = "own_delivery"
	KindMarketplace ChannelKind = "marketplace"
	KindOnline      ChannelKind = "online"
)

const (
	maxChannelNameLen       = 120
	maxCommissionBasisPoint = 10000
)

// ValidChannelKind reports whether k is one of the 5 closed channel kinds.
func ValidChannelKind(k ChannelKind) bool {
	switch k {
	case KindDineIn, KindTakeaway, KindOwnDelivery, KindMarketplace, KindOnline:
		return true
	default:
		return false
	}
}

// Channel is one sales channel for an organization.
type Channel struct {
	ID                    uuid.UUID   `json:"id"`
	Kind                  ChannelKind `json:"kind"`
	Name                  string      `json:"name"`
	PartyID               *uuid.UUID  `json:"party_id,omitempty"`
	PartyName             *string     `json:"party_name,omitempty"`
	CommissionBasisPoints *int32      `json:"commission_basis_points,omitempty"`
	SettlementDelayDays   *int32      `json:"settlement_delay_days,omitempty"`
	IsActive              bool        `json:"is_active"`
	CreatedAt             time.Time   `json:"created_at"`
	UpdatedAt             time.Time   `json:"updated_at"`
}

// PaymentMethod is one entry in the closed payment-method list served to clients.
type PaymentMethod struct {
	Key    string `json:"key"`
	NameFA string `json:"name_fa"`
	NameEN string `json:"name_en"`
}

// PartyReader checks party existence and resolves display names across module
// boundaries without querying parties tables directly (ADR-052).
type PartyReader interface {
	PartyExists(ctx context.Context, id uuid.UUID) (bool, error)
	PartyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
}

// PaymentMethodProvider supplies the closed payment-method catalog through a
// Go port so sales never duplicates the enum in expenses (ADR-052).
type PaymentMethodProvider interface {
	PaymentMethods() []PaymentMethod
}

// CreateChannelInput creates a new sales channel.
type CreateChannelInput struct {
	Kind                  ChannelKind
	Name                  string
	PartyID               *uuid.UUID
	CommissionBasisPoints *int32
	SettlementDelayDays   *int32
	IsActive              *bool
}

// UpdateChannelInput partially updates a sales channel.
type UpdateChannelInput struct {
	Kind                     *ChannelKind
	Name                     *string
	SetPartyID               bool
	PartyID                  *uuid.UUID
	SetCommissionBasisPoints bool
	CommissionBasisPoints    *int32
	SetSettlementDelayDays   bool
	SettlementDelayDays      *int32
	IsActive                 *bool
}

// Store persists and reads organization sales channels.
type Store interface {
	ListChannels(ctx context.Context, includeInactive bool) ([]Channel, error)
	GetChannel(ctx context.Context, id uuid.UUID) (Channel, error)
	CreateChannel(ctx context.Context, input CreateChannelInput) (Channel, error)
	UpdateChannel(ctx context.Context, id uuid.UUID, input UpdateChannelInput) (Channel, error)
}

func validateChannelState(kind ChannelKind, rawName string, partyID *uuid.UUID, commission *int32, delay *int32) (string, error) {
	if !ValidChannelKind(kind) {
		return "", invalidError(apierr.SalesChannelInvalidKind, "kind must be dine_in, takeaway, own_delivery, marketplace, or online")
	}
	name := strings.TrimSpace(rawName)
	nLen := utf8.RuneCountInString(name)
	if nLen == 0 {
		return "", invalidError(apierr.NameRequired, "name is required")
	}
	if nLen > maxChannelNameLen {
		return "", invalidError(apierr.InvalidName, "name must be 120 characters or fewer")
	}
	if partyID != nil && *partyID == uuid.Nil {
		return "", invalidError(apierr.InvalidID, "party_id must be a valid UUID")
	}
	if kind == KindMarketplace && partyID == nil {
		return "", invalidError(apierr.SalesChannelPartyRequired, "marketplace channel requires party_id")
	}
	if commission != nil && (*commission < 0 || *commission > maxCommissionBasisPoint) {
		return "", invalidError(apierr.SalesChannelInvalidCommission, "commission_basis_points must be between 0 and 10000")
	}
	if delay != nil && *delay < 0 {
		return "", invalidError(apierr.SalesChannelInvalidDelay, "settlement_delay_days must be zero or positive")
	}
	return name, nil
}
