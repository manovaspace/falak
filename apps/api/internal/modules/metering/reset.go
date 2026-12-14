package metering

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetStorageOrgData clears storage usage projection and event history for an
// organization so a factory reset can establish a new storage baseline.
func ResetStorageOrgData(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) error {
	if tx == nil || orgID == uuid.Nil {
		return ErrInvalidOrg
	}
	if err := tenancy.SetLocalOrg(ctx, tx); err != nil {
		return fmt.Errorf("metering: set storage organization: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM metering.processed_events
		WHERE org_id = $1 AND meter = $2`, orgID, MeterStorageBytes); err != nil {
		return fmt.Errorf("metering: reset storage events: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM metering.org_usage_projections
		WHERE org_id = $1 AND meter = $2`, orgID, MeterStorageBytes); err != nil {
		return fmt.Errorf("metering: reset storage projection: %w", err)
	}
	return nil
}
