package structure

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetOrgData deletes all structure data for the organization in ctx and
// restores the day-1 initial «مرکز اصلی» branch site.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	org := tenancy.MustOrg(ctx)
	if _, err := tx.ExecContext(ctx, `DELETE FROM structure.org_settings WHERE org_id = $1`, org); err != nil {
		return fmt.Errorf("reset structure org_settings: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM structure.sites WHERE org_id = $1`, org); err != nil {
		return fmt.Errorf("reset structure sites: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO structure.sites (id, org_id, name, type, active)
		VALUES ($1, $2, $3, $4, TRUE)`,
		uuid.New(), org, DefaultSiteName, string(SiteBranch)); err != nil {
		return fmt.Errorf("restore initial site: %w", err)
	}
	return nil
}
