// Package testutil provides opt-in integration-test infrastructure.
package testutil

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/pressly/goose/v3"
)

// testDatabaseConfig is the disposable-database decision for one test run.
type testDatabaseConfig struct {
	// URL is the database to use. Empty means the test skips.
	URL string
	// AllowReset reports whether the suite may reset this database.
	AllowReset bool
	// RequireSuffix keeps the historic rule for the explicit variable: the
	// connected database name must end in _test.
	RequireSuffix bool
}

// resolveTestDatabase chooses the database a database test may use.
// FRYTO_TEST_DATABASE_URL is the explicit opt-in and still requires
// FRYTO_TEST_ALLOW_DB_RESET=true. TEST_DATABASE_URL is the fallback the CI
// release job sets; it is trusted only when its database name starts with
// "test", and that name is then the reset guard. Anything else skips.
func resolveTestDatabase(primary, fallback, allowReset string) testDatabaseConfig {
	primary = strings.TrimSpace(primary)
	fallback = strings.TrimSpace(fallback)
	if primary != "" {
		return testDatabaseConfig{
			URL:           primary,
			AllowReset:    strings.TrimSpace(allowReset) == "true",
			RequireSuffix: true,
		}
	}
	if fallback != "" {
		name, err := testDatabaseName(fallback)
		if err != nil || !strings.HasPrefix(name, "test") {
			return testDatabaseConfig{}
		}
		return testDatabaseConfig{URL: fallback, AllowReset: true}
	}
	return testDatabaseConfig{}
}

// testDatabaseName returns the database name from a PostgreSQL URL.
func testDatabaseName(rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	name := strings.TrimPrefix(parsed.Path, "/")
	if name == "" {
		return "", fmt.Errorf("database URL has no database name")
	}
	return name, nil
}

// defaultTestOrgID is the organization migration 00019 backfills in tests that
// do not care which organization owns the fixture rows.
const defaultTestOrgID = "461c9ad2-afef-4f6c-810c-0a828a51c23f"

// OpenPostgres creates a fresh database for one test and returns its
// connection. A receipts schema is database-wide, so schema-only isolation can
// no longer keep tests apart; a disposable database per test keeps every test
// isolated while leaving the release-tier variables unchanged. The database is
// dropped on cleanup. It sets fryto.default_org_id so migration 00019 can
// backfill; use OpenPostgresWithoutDefaultOrgID to prove the missing setting
// fails.
func OpenPostgres(t testing.TB) *sql.DB {
	t.Helper()
	return openPostgres(t, map[string]string{
		"fryto.default_org_id": defaultTestOrgID,
	})
}

// OpenPostgresWithoutDefaultOrgID is OpenPostgres without the migration-time
// organization setting.
func OpenPostgresWithoutDefaultOrgID(t testing.TB) *sql.DB {
	t.Helper()
	return openPostgres(t, nil)
}

// OpenPostgresWithRuntimeParams creates a fresh database with the given
// PostgreSQL runtime parameters set on every connection. A migration-time
// setting such as fryto.default_org_id must travel in the connection string
// because a session-level SET is lost when goose discards a connection that
// carried an explicit BEGIN/COMMIT from a NO TRANSACTION migration.
func OpenPostgresWithRuntimeParams(t testing.TB, runtimeParams map[string]string) *sql.DB {
	t.Helper()
	return openPostgres(t, runtimeParams)
}

func openPostgres(t testing.TB, runtimeParams map[string]string) *sql.DB {
	t.Helper()
	config := resolveTestDatabase(
		os.Getenv("FRYTO_TEST_DATABASE_URL"),
		os.Getenv("TEST_DATABASE_URL"),
		os.Getenv("FRYTO_TEST_ALLOW_DB_RESET"),
	)
	if config.URL == "" {
		t.Skip("set FRYTO_TEST_DATABASE_URL to an isolated disposable database")
	}
	if !config.AllowReset {
		t.Fatal("set FRYTO_TEST_ALLOW_DB_RESET=true only for a disposable test database")
	}
	databaseURL := config.URL

	baseDB, err := database.Open(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	baseDB.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var databaseName string
	if err := baseDB.QueryRowContext(ctx, "SELECT current_database()").Scan(&databaseName); err != nil {
		_ = baseDB.Close()
		t.Fatal(err)
	}
	if config.RequireSuffix {
		if !strings.HasSuffix(databaseName, "_test") {
			_ = baseDB.Close()
			t.Fatalf("refusing integration tests against database %q; name must end in _test", databaseName)
		}
	} else if !strings.HasPrefix(databaseName, "test") {
		_ = baseDB.Close()
		t.Fatalf("refusing integration tests against database %q; name must start with test", databaseName)
	}

	isolatedName := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := baseDB.ExecContext(ctx, `CREATE DATABASE "`+isolatedName+`"`); err != nil {
		_ = baseDB.Close()
		t.Fatalf("create isolated test database: %v", err)
	}

	parsedURL, err := url.Parse(databaseURL)
	if err != nil {
		_, _ = baseDB.ExecContext(ctx, `DROP DATABASE IF EXISTS "`+isolatedName+`" WITH (FORCE)`)
		_ = baseDB.Close()
		t.Fatalf("parse test database URL: %v", err)
	}
	parsedURL.Path = "/" + isolatedName
	query := parsedURL.Query()
	// Receipts tables live in the receipts schema, identity tables in the
	// identity schema and inventory tables in the inventory schema. Tests may
	// still use unqualified names for their fixtures; production code always
	// qualifies.
	query.Set("search_path", "public,receipts,identity,inventory")
	for key, value := range runtimeParams {
		query.Set(key, value)
	}
	parsedURL.RawQuery = query.Encode()
	// The default table is per database now; clear any name a previous test set.
	goose.SetTableName("goose_db_version")

	db, err := database.Open(ctx, parsedURL.String())
	if err != nil {
		_, _ = baseDB.ExecContext(ctx, `DROP DATABASE IF EXISTS "`+isolatedName+`" WITH (FORCE)`)
		_ = baseDB.Close()
		t.Fatalf("open isolated test database: %v", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		_, _ = baseDB.ExecContext(ctx, `DROP DATABASE IF EXISTS "`+isolatedName+`" WITH (FORCE)`)
		_ = baseDB.Close()
		t.Fatalf("connect to isolated test database: %v", err)
	}
	// Extensions are database-wide; install them once before the migrations.
	for _, extension := range []string{"ltree", "pg_trgm"} {
		if _, err := db.ExecContext(ctx, `CREATE EXTENSION IF NOT EXISTS `+extension+` WITH SCHEMA public`); err != nil {
			_ = db.Close()
			_, _ = baseDB.ExecContext(ctx, `DROP DATABASE IF EXISTS "`+isolatedName+`" WITH (FORCE)`)
			_ = baseDB.Close()
			t.Fatalf("install %s in public schema for isolated test database: %v", extension, err)
		}
	}
	t.Cleanup(func() {
		_ = db.Close()
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := baseDB.ExecContext(cleanupCtx, `DROP DATABASE IF EXISTS "`+isolatedName+`" WITH (FORCE)`); err != nil {
			t.Errorf("drop isolated test database: %v", err)
		}
		if err := baseDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	return db
}
