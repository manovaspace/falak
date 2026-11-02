package main

import (
	"context"
	"log"
	"os"

	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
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
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	switch command {
	case "up":
		if err := migrations.Up(db); err != nil {
			log.Fatal(err)
		}
		log.Print("database migrations applied")
	case "down":
		if err := migrations.Down(db); err != nil {
			log.Fatal(err)
		}
		log.Print("one database migration rolled back")
	default:
		log.Fatalf("unknown migrate command %q; use up or down", command)
	}
}
