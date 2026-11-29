package inventory

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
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

type testSiteReader struct{ store *structure.PostgresStore }

func (a testSiteReader) ListStructureSites(ctx context.Context) ([]SiteRef, error) {
	sites, err := a.store.ListSites(ctx, false)
	if err != nil {
		return nil, err
	}
	out := make([]SiteRef, 0, len(sites))
	for _, s := range sites {
		out = append(out, SiteRef{ID: s.ID, Name: s.Name, Active: s.Active})
	}
	return out, nil
}

func (a testSiteReader) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.store.SiteExists(ctx, id)
}

// newTestStore wires the in-process identity client and structure port, matching production.
func newTestStore(db *sql.DB) *PostgresStore {
	return NewPostgresStore(db, identity.NewClient(identity.NewPostgresAccessStore(db))).
		WithSites(testSiteReader{store: structure.NewPostgresStore(db)})
}

func ensureDefaultSite(t *testing.T, ctx context.Context, db *sql.DB) uuid.UUID {
	t.Helper()
	store := structure.NewPostgresStore(db)
	site, err := store.DefaultSite(ctx)
	if err == nil {
		return site.ID
	}
	if !errors.Is(err, structure.ErrNotFound) {
		t.Fatalf("read default site: %v", err)
	}
	created, err := store.CreateSite(ctx, structure.CreateSiteInput{
		Name: structure.DefaultSiteName,
		Type: structure.DefaultSiteType,
	})
	if err != nil {
		t.Fatalf("create default site: %v", err)
	}
	return created.ID
}
