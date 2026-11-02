package inventory

import (
	"database/sql"

	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
)

// newTestStore wires the in-process identity client, matching production.
func newTestStore(db *sql.DB) *PostgresStore {
	return NewPostgresStore(db, identity.NewClient(identity.NewPostgresAccessStore(db)))
}
