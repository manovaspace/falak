package main

import (
	"context"
	"log"

	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/inventory"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/receipts"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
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
	identityClient := identity.NewClient(identity.NewPostgresAccessStore(db))
	if err := inventory.NewPostgresStore(db, identityClient).SeedDemoData(context.Background()); err != nil {
		log.Fatal(err)
	}
	if err := receipts.SeedDemoReceipts(context.Background(), db, identityClient); err != nil {
		log.Fatal(err)
	}
	log.Print("development inventory and receipt samples inserted; schema migration remains a separate command")
}
