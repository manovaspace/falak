// Package testutil provides opt-in integration-test infrastructure.
package testutil

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// OpenPostgres opens an isolated schema in a disposable test database. Tests
// skip unless a dedicated *_test database and an explicit reset guard are set.
func OpenPostgres(t testing.TB) *sql.DB {
	t.Helper()
	databaseURL := strings.TrimSpace(os.Getenv("FRYTO_TEST_DATABASE_URL"))
	if databaseURL == "" {
		t.Skip("set FRYTO_TEST_DATABASE_URL to an isolated disposable database")
	}
	if os.Getenv("FRYTO_TEST_ALLOW_DB_RESET") != "true" {
		t.Fatal("set FRYTO_TEST_ALLOW_DB_RESET=true only for a disposable test database")
	}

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
	if !strings.HasSuffix(databaseName, "_test") {
		_ = baseDB.Close()
		t.Fatalf("refusing integration tests against database %q; name must end in _test", databaseName)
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
