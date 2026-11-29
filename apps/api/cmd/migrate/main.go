package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"strings"

	"github.com/google/uuid"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/catalog"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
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
		db := openForMigrations(ctx, databaseURL, orgID)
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
		db, err := database.OpenWithRuntimeParams(ctx, databaseURL, migrationRuntimeParams("", appRole()))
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

// openForMigrations carries DEFAULT_ORG_ID and APP_DB_ROLE as connection
// runtime parameters, so every pooled connection sees falak.default_org_id and
// falak.app_role even after goose discards a connection that ran an explicit
// BEGIN/COMMIT.
func openForMigrations(ctx context.Context, databaseURL, orgID string) *sql.DB {
	db, err := database.OpenWithRuntimeParams(ctx, databaseURL, migrationRuntimeParams(orgID, appRole()))
	if err != nil {
		log.Fatal(err)
	}
	return db
}

// migrationRuntimeParams returns the migration settings for one connection.
// The organization setting is included only when DEFAULT_ORG_ID is set.
func migrationRuntimeParams(orgID, role string) map[string]string {
	params := map[string]string{migrations.AppRoleSetting: role}
	if orgID != "" {
		params[migrations.DefaultOrgIDSetting] = orgID
	}
	return params
}

// appRole reads APP_DB_ROLE, the login role the API connects as. Its grants
// are applied by migrations 00030, 00034 and 00035.
func appRole() string {
	role := strings.TrimSpace(os.Getenv(migrations.AppRoleEnv))
	if role == "" {
		return migrations.DefaultAppRole
	}
	return role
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
