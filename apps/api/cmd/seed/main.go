package main

import (
	"context"
	"log"

	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/inventory"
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
	defer db.Close()
	if err := inventory.NewStoreFromDB(db).SeedDemoData(context.Background()); err != nil {
		log.Fatal(err)
	}
	log.Print("development inventory sample inserted; schema migration remains a separate command")
}
