package ledger

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetOrgData deletes all ledger journal entries, fiscal periods, and settings for the organization in ctx.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	return database.DeleteOrgRows(ctx, tx, tenancy.MustOrg(ctx),
		"ledger.journal_lines",
		"ledger.journal_entries",
		"ledger.fiscal_periods",
		"ledger.report_settings",
	)
}
