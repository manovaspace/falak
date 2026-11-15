package inventory

import (
	"context"
	"database/sql"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/testutil"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// newErrorEnvelopeApp mounts the production error handler, so a refusal returned
// as an apierr.Failure renders its status and machine code, as it does in the
// server.
func newErrorEnvelopeApp() *fiber.App {
	return fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
}

// testOrg is the organization migration 00019 backfills in test databases.
var testOrg = testutil.OrgID

func testContext() context.Context { return tenancy.WithOrg(context.Background(), testOrg) }

// newTestStore wires the in-process identity client, matching production.
func newTestStore(db *sql.DB) *PostgresStore {
	return NewPostgresStore(db, identity.NewClient(identity.NewPostgresAccessStore(db)))
}
