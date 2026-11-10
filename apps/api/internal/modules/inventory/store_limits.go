package inventory

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
)

// ActiveItemsUsage counts the organization's active items, the usage of the
// active_items meter. The plan check passes its transaction, so the count sees
// every item the earlier checked writes committed.
func ActiveItemsUsage(ctx context.Context, q planlimits.Querier, org uuid.UUID) (int64, error) {
	var count int64
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM inventory.items WHERE org_id=$1 AND is_active`, org).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// admitActiveItemTx refuses one more active item when the plan has no room for
// it. It runs in the caller's transaction before the write, so the organization's
// subscription lock serializes the count with every other checked write.
func (s *PostgresStore) admitActiveItemTx(ctx context.Context, tx *sql.Tx, org uuid.UUID) error {
	if s.limits == nil {
		return nil
	}
	return s.limits.AdmitTx(ctx, tx, org, planlimits.MeterActiveItems, 1, ActiveItemsUsage)
}
