package httpapi

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type receiveEntitlements struct{ enabled bool }

func (e receiveEntitlements) Enabled(context.Context, uuid.UUID, entitlements.Module) (bool, error) {
	return e.enabled, nil
}

// TestReceivePortContractRefusesWithoutInventoryEntitlement pins the module gate of
// the receive port: an organization without the inventory entitlement gets
// ErrReceiveModuleNotEnabled before the inventory store is read, so a nil store is
// never reached.
func TestReceivePortContractRefusesWithoutInventoryEntitlement(t *testing.T) {
	ctx := tenancy.WithOrg(context.Background(), uuid.New())
	checks := []expenses.ReceiveCheck{{ItemID: uuid.New(), LocationID: uuid.New()}}

	port := NewReceivePort(nil, receiveEntitlements{enabled: false})
	if _, err := port.ValidateReceive(ctx, checks); err != expenses.ErrReceiveModuleNotEnabled {
		t.Fatalf("disabled inventory = %v, want ErrReceiveModuleNotEnabled", err)
	}
	if _, err := NewReceivePort(nil, nil).ValidateReceive(ctx, checks); err != expenses.ErrReceiveModuleNotEnabled {
		t.Fatalf("no entitlement checker = %v, want ErrReceiveModuleNotEnabled", err)
	}
}
