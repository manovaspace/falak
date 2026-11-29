package main

import (
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func main() {
	databaseURL, err := config.DatabaseURLFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Open(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	orgID, err := config.RequiredOrganizationIDFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	// The seed has no request to inherit an organization from.
	ctx := tenancy.WithOrg(context.Background(), orgID)
	identityClient := identity.NewClient(identity.NewPostgresAccessStore(db))
	if _, err := structure.SeedDemoSites(ctx, db); err != nil {
		log.Fatal(err)
	}
	siteStore := structure.NewPostgresStore(db)
	if err := inventory.NewPostgresStore(db, identityClient).WithSites(seedSiteReader{store: siteStore}).SeedDemoData(ctx); err != nil {
		log.Fatal(err)
	}
	if err := expenses.SeedDemoExpenses(ctx, db, identityClient); err != nil {
		log.Fatal(err)
	}
	log.Print("development structure, inventory and expense samples inserted; schema migration remains a separate command")
}

type seedSiteReader struct{ store *structure.PostgresStore }

func (a seedSiteReader) ListStructureSites(ctx context.Context) ([]inventory.SiteRef, error) {
	sites, err := a.store.ListSites(ctx, false)
	if err != nil {
		return nil, err
	}
	out := make([]inventory.SiteRef, 0, len(sites))
	for _, s := range sites {
		out = append(out, inventory.SiteRef{ID: s.ID, Name: s.Name, Active: s.Active})
	}
	return out, nil
}

func (a seedSiteReader) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.store.SiteExists(ctx, id)
}
