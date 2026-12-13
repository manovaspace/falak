package discrepancies

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetOrgData deletes all discrepancy records and tolerances for the organization in ctx.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	return database.DeleteOrgRows(ctx, tx, tenancy.MustOrg(ctx),
		"discrepancies.discrepancy_history",
		"discrepancies.discrepancy_refs",
		"discrepancies.discrepancies",
		"discrepancies.tolerances",
		"discrepancies.supplier_unit_conversions",
	)
}
