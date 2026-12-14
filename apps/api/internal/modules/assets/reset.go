package assets

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetOrgData deletes all fixed-asset records, counts, events, and classes for the organization in ctx.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	return database.DeleteOrgRows(ctx, tx, tenancy.MustOrg(ctx),
		"assets.asset_count_lines",
		"assets.asset_counts",
		"assets.asset_events",
		"assets.asset_revisions",
		"assets.assets",
		"assets.asset_drafts",
		"assets.voided_bill_lines",
		"assets.links",
		"assets.processed_events",
		"assets.code_counters",
		"assets.asset_classes",
	)
}
