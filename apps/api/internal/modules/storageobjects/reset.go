package storageobjects

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetOrgData clears tenant-owned storage records while preserving retained
// item-logo registry rows and their mappings, which stay valid across reset.
// The organization storage account returns to the uninitialized state so the
// storage reconciliation command can import the reseeded evidence again.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	if tx == nil {
		return ErrInvalid
	}
	orgID := tenancy.MustOrg(ctx)
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM storageobjects.objects
		WHERE org_id = $1 AND source_module <> 'itemlogos'`, orgID); err != nil {
		return fmt.Errorf("reset storage objects: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE storageobjects.org_accounts
		SET backfill_version = 0, backfilled_at = NULL
		WHERE org_id = $1`, orgID); err != nil {
		return fmt.Errorf("reset storage account: %w", err)
	}
	return nil
}
