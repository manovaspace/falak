package main

import (
	"context"
	"log"

	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/inventory"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/receipts"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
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
	orgID, err := config.OrganizationIDFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	// The seed has no request to inherit an organization from.
	ctx := tenancy.WithOrg(context.Background(), orgID)
	identityClient := identity.NewClient(identity.NewPostgresAccessStore(db))
	if err := inventory.NewPostgresStore(db, identityClient).SeedDemoData(ctx); err != nil {
		log.Fatal(err)
	}
	if err := receipts.SeedDemoReceipts(ctx, db, identityClient); err != nil {
		log.Fatal(err)
	}
	log.Print("development inventory and receipt samples inserted; schema migration remains a separate command")
}
