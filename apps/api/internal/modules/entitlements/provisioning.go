package entitlements

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
)

// InsertDefaultsTx enables the given modules for one organization inside the
// caller's transaction. An existing row is never overwritten, so an operator's
// choice and any expiry survive an event replay.
func InsertDefaultsTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, modules []Module) error {
	queries := sqlcgen.New(tx)
	for _, module := range modules {
		if err := queries.InsertModuleIfAbsent(ctx, sqlcgen.InsertModuleIfAbsentParams{
			OrgID:  orgID,
			Module: string(module),
		}); err != nil {
			return err
		}
	}
	return nil
}
