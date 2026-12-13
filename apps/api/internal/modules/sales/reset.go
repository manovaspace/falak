package sales

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetOrgData deletes all sales channels, day closes, and tip payouts for the organization in ctx.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	return database.DeleteOrgRows(ctx, tx, tenancy.MustOrg(ctx),
		"sales.tip_payout_lines",
		"sales.tip_payouts",
		"sales.day_close_revisions",
		"sales.day_close_tips",
		"sales.day_close_lines",
		"sales.day_closes",
		"sales.payment_method_accounts",
		"sales.channels",
	)
}
