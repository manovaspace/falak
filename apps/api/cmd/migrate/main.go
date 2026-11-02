package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
)

func main() {
	databaseURL, err := config.DatabaseURLFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	ctx := context.Background()
	switch command {
	case "up":
		orgID := strings.TrimSpace(os.Getenv(migrations.DefaultOrgIDEnv))
		db := openForUp(ctx, databaseURL, orgID)
		defer func() { _ = db.Close() }()
		if err := migrations.PrepareDefaultOrgID(db, orgID); err != nil {
			log.Fatal(err)
		}
		if err := migrations.Up(db); err != nil {
			log.Fatal(err)
		}
		if err := identity.SyncSystemRoles(ctx, db, defaultOrgUUID(orgID)); err != nil {
			log.Fatal(err)
		}
		log.Print("database migrations applied")
	case "down":
		db, err := database.Open(ctx, databaseURL)
		if err != nil {
			log.Fatal(err)
		}
		defer func() { _ = db.Close() }()
		if err := migrations.Down(db); err != nil {
			log.Fatal(err)
		}
		log.Print("one database migration rolled back")
	default:
		log.Fatalf("unknown migrate command %q; use up or down", command)
	}
}

// openForUp carries DEFAULT_ORG_ID as a connection runtime parameter when it
// is set, so every pooled connection sees fryto.default_org_id even after
// goose discards a connection that ran an explicit BEGIN/COMMIT.
func openForUp(ctx context.Context, databaseURL, orgID string) *sql.DB {
	var (
		db  *sql.DB
		err error
	)
	if orgID != "" {
		db, err = database.OpenWithRuntimeParams(ctx, databaseURL, map[string]string{
			migrations.DefaultOrgIDSetting: orgID,
		})
	} else {
		db, err = database.Open(ctx, databaseURL)
	}
	if err != nil {
		log.Fatal(err)
	}
	return db
}

// defaultOrgUUID turns the optional DEFAULT_ORG_ID into a UUID. Empty means
// SyncSystemRoles only visits organizations that already own identity rows.
func defaultOrgUUID(raw string) uuid.UUID {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return uuid.Nil
	}
	orgID, err := uuid.Parse(raw)
	if err != nil {
		log.Fatalf("DEFAULT_ORG_ID must be a UUID: %v", err)
	}
	return orgID
}
