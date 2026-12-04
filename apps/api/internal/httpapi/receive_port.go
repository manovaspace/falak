package httpapi

import (
	"context"

	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// receivePort adapts the inventory store's read-only ValidateReceive to the
// expenses module's ReceivePort (ADR-082). Expenses never imports inventory, and
// the port answers module_not_enabled before any inventory row is read when the
// organization has no inventory entitlement.
type receivePort struct {
	inventory    *inventory.PostgresStore
	entitlements entitlements.Entitlements
}

// NewReceivePort builds the expenses receive port over the inventory store and
// the entitlement checker of the same process.
func NewReceivePort(store *inventory.PostgresStore, checker entitlements.Entitlements) expenses.ReceivePort {
	return receivePort{inventory: store, entitlements: checker}
}

func (p receivePort) ValidateReceive(ctx context.Context, checks []expenses.ReceiveCheck) ([]expenses.ReceiveVerdict, error) {
	orgID := tenancy.MustOrg(ctx)
	if p.entitlements == nil || p.inventory == nil {
		return nil, expenses.ErrReceiveModuleNotEnabled
	}
	enabled, err := p.entitlements.Enabled(ctx, orgID, entitlements.ModuleInventory)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, expenses.ErrReceiveModuleNotEnabled
	}
	inventoryChecks := make([]inventory.ReceiveCheck, len(checks))
	for i, check := range checks {
		inventoryChecks[i] = inventory.ReceiveCheck{ItemID: check.ItemID, LocationID: check.LocationID}
	}
	verdicts, err := p.inventory.ValidateReceive(ctx, inventoryChecks)
	if err != nil {
		return nil, err
	}
	out := make([]expenses.ReceiveVerdict, len(verdicts))
	for i, verdict := range verdicts {
		out[i] = expenses.ReceiveVerdict{Refusal: verdict.Refusal, SiteID: verdict.SiteID}
	}
	return out, nil
}
