package expenses

import (
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
)

// newTestExpenseStore wires the in-process identity client, matching production.
func newTestExpenseStore(db *sql.DB) *PostgresStore {
	return NewPostgresStore(db, identity.NewClient(identity.NewPostgresAccessStore(db)))
}
