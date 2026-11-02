package receipts

import (
	"database/sql"

	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
)

// newTestReceiptStore wires the in-process identity client, matching production.
func newTestReceiptStore(db *sql.DB) *PostgresStore {
	return NewPostgresStore(db, identity.NewClient(identity.NewPostgresAccessStore(db)))
}
