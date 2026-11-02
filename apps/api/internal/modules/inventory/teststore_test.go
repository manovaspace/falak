package inventory

import (
	"context"
	"database/sql"

	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// testOrg is the organization migration 00019 backfills in test databases.
var testOrg = config.DefaultOrganizationID

func testContext() context.Context { return tenancy.WithOrg(context.Background(), testOrg) }

// newTestStore wires the in-process identity client, matching production.
func newTestStore(db *sql.DB) *PostgresStore {
	return NewPostgresStore(db, identity.NewClient(identity.NewPostgresAccessStore(db)))
}
