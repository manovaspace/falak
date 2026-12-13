package inventory

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetOrgData deletes all inventory items, locations, stock movements, and
// settings for the organization in ctx.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	return database.DeleteOrgRows(ctx, tx, tenancy.MustOrg(ctx),
		"inventory.stock_movements",
		"inventory.inventory_movement_batches",
		"inventory.stock_balances",
		"inventory.item_location_settings",
		"inventory.voided_purchase_lines",
		"inventory.links",
		"inventory.processed_events",
		"inventory.items",
		"inventory.locations",
		"inventory.reasons",
		"inventory.org_field_configs",
	)
}
