package entitlements

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
)

// RecordStaffAudit writes one platform audit row for a staff action on an
// organization. It runs in the organization's tenancy transaction, like the
// other entitlement writes.
func (s *PostgresStore) RecordStaffAudit(ctx context.Context, orgID uuid.UUID, entry iamaudit.Entry) error {
	return s.withOrgTx(ctx, orgID, func(orgCtx context.Context, tx *sql.Tx) error {
		return iamaudit.InsertTx(orgCtx, tx, orgID, entry)
	})
}
