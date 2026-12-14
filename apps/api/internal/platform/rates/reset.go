package rates

import (
	"context"
	"database/sql"
)

// ResetOrgData intentionally clears nothing: rates.rate_quotes and
// rates.reference_units are global reference data with no org_id column,
// so a per-tenant factory reset must preserve them.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	return nil
}
