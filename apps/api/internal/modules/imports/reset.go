package imports

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetOrgData deletes all import batches and staged lines for the organization in ctx.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	return database.DeleteOrgRows(ctx, tx, tenancy.MustOrg(ctx),
		"imports.staged_lines",
		"imports.batches",
	)
}
