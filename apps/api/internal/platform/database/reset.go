package database

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var resetTablePattern = regexp.MustCompile(`^[a-z_]+\.[a-z0-9_]+$`)

// DeleteOrgRows deletes all rows belonging to org across tables in order.
// Each table name must be a schema-qualified identifier containing an org_id column.
// The delete runs through public.reset_org_rows so append-only guard triggers and
// restricted grants do not block a tenant factory reset.
func DeleteOrgRows(ctx context.Context, tx *sql.Tx, org uuid.UUID, tables ...string) error {
	if len(tables) == 0 {
		return nil
	}
	quoted := make([]string, len(tables))
	for i, table := range tables {
		if !resetTablePattern.MatchString(table) {
			return fmt.Errorf("reset: invalid table name %q", table)
		}
		quoted[i] = "'" + strings.ReplaceAll(table, "'", "''") + "'"
	}
	query := fmt.Sprintf(`SELECT public.reset_org_rows($1, ARRAY[%s]::text[])`, strings.Join(quoted, ","))
	if _, err := tx.ExecContext(ctx, query, org); err != nil {
		return fmt.Errorf("reset rows: %w", err)
	}
	return nil
}
