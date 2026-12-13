package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

// DeleteOrgRows deletes all rows belonging to org across tables in order.
// Each table name must be a schema-qualified identifier containing an org_id column.
func DeleteOrgRows(ctx context.Context, tx *sql.Tx, org uuid.UUID, tables ...string) error {
	for _, table := range tables {
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`DELETE FROM %s WHERE org_id = $1`, table), org); err != nil {
			return fmt.Errorf("reset %s: %w", table, err)
		}
	}
	return nil
}
