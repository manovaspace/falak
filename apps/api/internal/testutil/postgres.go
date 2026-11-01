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
	_ "github.com/jackc/pgx/v5/stdlib"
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

// OpenPostgres opens an isolated schema in a disposable test database. Tests
// skip unless a dedicated test database and an explicit reset guard are set.
func OpenPostgres(t testing.TB) *sql.DB {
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

	baseDB, err := sql.Open("pgx", databaseURL)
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
	extensionTx, err := baseDB.BeginTx(ctx, nil)
	if err != nil {
		_ = baseDB.Close()
		t.Fatalf("begin shared extension setup: %v", err)
	}
	if _, err := extensionTx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(756291845321)`); err != nil {
		_ = extensionTx.Rollback()
		_ = baseDB.Close()
		t.Fatalf("lock shared extension setup: %v", err)
	}
	// Extensions are database-wide, so install them once in public before the
	// isolated schema exists. Searches keep public in search_path for the
	// functions and operator classes even though the tables live in the schema.
	for _, extension := range []string{"ltree", "pg_trgm"} {
		if _, err := extensionTx.ExecContext(ctx, `CREATE EXTENSION IF NOT EXISTS `+extension+` WITH SCHEMA public`); err != nil {
			_ = extensionTx.Rollback()
			_ = baseDB.Close()
			t.Fatalf("install %s in public schema for isolated test schemas: %v", extension, err)
		}
	}
	if err := extensionTx.Commit(); err != nil {
		_ = baseDB.Close()
		t.Fatalf("commit shared extension setup: %v", err)
	}

	schema := "fryto_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := baseDB.ExecContext(ctx, `CREATE SCHEMA "`+schema+`"`); err != nil {
		_ = baseDB.Close()
		t.Fatalf("create isolated test schema: %v", err)
	}

	parsedURL, err := url.Parse(databaseURL)
	if err != nil {
		_, _ = baseDB.ExecContext(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		_ = baseDB.Close()
		t.Fatalf("parse test database URL: %v", err)
	}
	query := parsedURL.Query()
	query.Set("search_path", schema+",public")
	parsedURL.RawQuery = query.Encode()
	goose.SetTableName(schema + ".goose_db_version")

	db, err := sql.Open("pgx", parsedURL.String())
	if err != nil {
		_, _ = baseDB.ExecContext(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		_ = baseDB.Close()
		t.Fatalf("open isolated test schema: %v", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		_, _ = baseDB.ExecContext(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		_ = baseDB.Close()
		t.Fatalf("connect to isolated test schema: %v", err)
	}
	var currentSchema string
	if err := db.QueryRowContext(ctx, "SELECT current_schema()").Scan(&currentSchema); err != nil || currentSchema != schema {
		_ = db.Close()
		_, _ = baseDB.ExecContext(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		_ = baseDB.Close()
		t.Fatalf("test connection search_path selected %q, want isolated schema %q (error: %v)", currentSchema, schema, err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := baseDB.ExecContext(cleanupCtx, `DROP SCHEMA "`+schema+`" CASCADE`); err != nil {
			t.Errorf("drop isolated test schema: %v", err)
		}
		if err := baseDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	return db
}
