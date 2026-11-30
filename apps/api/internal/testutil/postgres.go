// Package testutil provides opt-in integration-test infrastructure.
//
// Each integration test runs in its own database named test_<unix>_<hex>, where
// <unix> is the creation time in seconds and <hex> is 16 hex characters. Cleanup
// drops it, but a killed test process cannot run cleanup, so the first database
// opened by each test process drops this role's isolated databases older than
// staleIsolatedDatabaseAge (6 hours). A killed run therefore leaves at most that
// long behind. Legacy test_<uuid> names are never swept and must be dropped by hand.
package testutil

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/pressly/goose/v3"
)

// staleIsolatedDatabaseAge is longer than any suite run, so a concurrent
// package's live database is never dropped.
const staleIsolatedDatabaseAge = 6 * time.Hour

// isolatedDatabasePattern matches only names produced by isolatedDatabaseName.
var isolatedDatabasePattern = regexp.MustCompile(`^test_([0-9]{9,12})_[0-9a-f]{16}$`)

// sweepIsolatedDatabasesOnce limits the stale-database sweep to one run per test process.
var sweepIsolatedDatabasesOnce sync.Once

// isolatedDatabaseName returns a database name carrying the creation time in
// unix seconds, followed by 16 lowercase hex characters from a fresh UUID.
func isolatedDatabaseName(now time.Time) string {
	return fmt.Sprintf("test_%d_%s", now.Unix(), strings.ReplaceAll(uuid.NewString(), "-", "")[:16])
}

// staleIsolatedDatabase reports whether name is an isolated database created
// more than maxAge before now. Names it cannot date, including future
// timestamps, are never stale.
func staleIsolatedDatabase(name string, now time.Time, maxAge time.Duration) bool {
	match := isolatedDatabasePattern.FindStringSubmatch(name)
	if match == nil {
		return false
	}
	created, err := strconv.ParseInt(match[1], 10, 64)
	if err != nil {
		return false
	}
	return now.Sub(time.Unix(created, 0)) > maxAge
}

// sweepStaleIsolatedDatabases drops the stale isolated databases owned by the
// connected role. It is best effort: errors are ignored per database, because
// another process may be dropping the same database.
func sweepStaleIsolatedDatabases(ctx context.Context, baseDB *sql.DB, now time.Time) {
	rows, err := baseDB.QueryContext(ctx, `SELECT datname FROM pg_database WHERE datdba = (SELECT oid FROM pg_roles WHERE rolname = current_user) AND datname LIKE 'test\_%'`)
	if err != nil {
		return
	}
	// The base pool holds one connection, so finish reading before dropping.
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			return
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return
	}
	_ = rows.Close()
	for _, name := range names {
		if !staleIsolatedDatabase(name, now, staleIsolatedDatabaseAge) {
			continue
		}
		_, _ = baseDB.ExecContext(ctx, `DROP DATABASE IF EXISTS "`+name+`" WITH (FORCE)`)
	}
}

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
// FALAK_TEST_DATABASE_URL is the explicit opt-in and still requires
// FALAK_TEST_ALLOW_DB_RESET=true. TEST_DATABASE_URL is the fallback the CI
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
// connection. The expenses schema is database-wide, so schema-only isolation can
// no longer keep tests apart; a disposable database per test keeps every test
// isolated while leaving the release-tier variables unchanged. The database is
// dropped on cleanup. It sets falak.default_org_id so migration 00019 can
// backfill; use OpenPostgresWithoutDefaultOrgID to prove the missing setting
// fails.
func OpenPostgres(t testing.TB) *sql.DB {
	t.Helper()
	return openPostgres(t, map[string]string{
		"falak.default_org_id": defaultTestOrgID,
	}, false, nil)
}

// OpenPostgresWithoutDefaultOrgID is OpenPostgres without the migration-time
// organization setting.
func OpenPostgresWithoutDefaultOrgID(t testing.TB) *sql.DB {
	t.Helper()
	return openPostgres(t, nil, false, nil)
}

// OpenPostgresWithRuntimeParams creates a fresh database with the given
// PostgreSQL runtime parameters set on every connection. A migration-time
// setting such as falak.default_org_id must travel in the connection string
// because a session-level SET is lost when goose discards a connection that
// carried an explicit BEGIN/COMMIT from a NO TRANSACTION migration.
func OpenPostgresWithRuntimeParams(t testing.TB, runtimeParams map[string]string) *sql.DB {
	t.Helper()
	return openPostgres(t, runtimeParams, false, nil)
}

// OpenPostgresAsOwner creates a fresh database, optionally runs setupAsSuperuser
// while connected as the superuser (e.g. to reach an earlier migration version
// whose historical DDL used superuser-only constructs like SET row_security = off),
// transfers ownership of the database and all non-extension objects to a fresh
// non-superuser login role without BYPASSRLS, and returns a pool connected
// directly as that owner role.
func OpenPostgresAsOwner(t testing.TB, runtimeParams map[string]string, setupAsSuperuser func(adminDB *sql.DB) error) *sql.DB {
	t.Helper()
	return openPostgres(t, runtimeParams, true, setupAsSuperuser)
}

func openPostgres(t testing.TB, runtimeParams map[string]string, asNonSuperuserOwner bool, setupAsSuperuser func(adminDB *sql.DB) error) *sql.DB {
	t.Helper()
	config := resolveTestDatabase(
		os.Getenv("FALAK_TEST_DATABASE_URL"),
		os.Getenv("TEST_DATABASE_URL"),
		os.Getenv("FALAK_TEST_ALLOW_DB_RESET"),
	)
	if config.URL == "" {
		t.Skip("set FALAK_TEST_DATABASE_URL to an isolated disposable database")
	}
	if !config.AllowReset {
		t.Fatal("set FALAK_TEST_ALLOW_DB_RESET=true only for a disposable test database")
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

	sweepIsolatedDatabasesOnce.Do(func() {
		// Own deadline: dropping several databases must not eat into ctx, which
		// still has to cover the CREATE DATABASE below.
		sweepCtx, sweepCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer sweepCancel()
		sweepStaleIsolatedDatabases(sweepCtx, baseDB, time.Now())
	})

	isolatedName := isolatedDatabaseName(time.Now())
	if _, err := baseDB.ExecContext(ctx, `CREATE DATABASE "`+isolatedName+`"`); err != nil {
		_ = baseDB.Close()
		t.Fatalf("create isolated test database: %v", err)
	}

	var ownerRole, ownerPass string
	cleanupResources := func(cleanupCtx context.Context) error {
		var firstErr error
		if _, err := baseDB.ExecContext(cleanupCtx, `DROP DATABASE IF EXISTS "`+isolatedName+`" WITH (FORCE)`); err != nil {
			firstErr = fmt.Errorf("drop isolated test database: %w", err)
		}
		if ownerRole != "" {
			if _, err := baseDB.ExecContext(cleanupCtx, `DROP ROLE IF EXISTS "`+ownerRole+`"`); err != nil && firstErr == nil {
				firstErr = fmt.Errorf("drop isolated owner role: %w", err)
			}
		}
		return firstErr
	}
	failSetup := func(format string, args ...any) {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		_ = cleanupResources(cleanupCtx)
		_ = baseDB.Close()
		t.Fatalf(format, args...)
	}

	if asNonSuperuserOwner {
		ownerRole = "falak_owner_it_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
		ownerPass = strings.ReplaceAll(uuid.NewString(), "-", "")
		createRoleSQL := fmt.Sprintf(
			`CREATE ROLE %q LOGIN PASSWORD '%s' NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS NOREPLICATION`,
			ownerRole, ownerPass,
		)
		if _, err := baseDB.ExecContext(ctx, createRoleSQL); err != nil {
			failSetup("create isolated owner role: %v", err)
		}
		if _, err := baseDB.ExecContext(ctx, fmt.Sprintf(`ALTER DATABASE %q OWNER TO %q`, isolatedName, ownerRole)); err != nil {
			failSetup("transfer isolated database ownership: %v", err)
		}
	}

	parsedURL, err := url.Parse(databaseURL)
	if err != nil {
		failSetup("parse test database URL: %v", err)
	}
	parsedURL.Path = "/" + isolatedName
	query := parsedURL.Query()
	// Expenses tables live in the expenses schema, identity tables in the
	// identity schema and inventory tables in the inventory schema. Tests may
	// still use unqualified names for their fixtures; production code always
	// qualifies.
	query.Set("search_path", "public,expenses,identity,inventory")
	for key, value := range runtimeParams {
		query.Set(key, value)
	}
	parsedURL.RawQuery = query.Encode()
	// The default table is per database now; clear any name a previous test set.
	goose.SetTableName("goose_db_version")

	// Extensions are database-wide and require superuser to install, so install
	// them as the base superuser before handing the database to a non-superuser
	// owner role.
	adminDB, err := database.Open(ctx, parsedURL.String())
	if err != nil {
		failSetup("open isolated test database: %v", err)
	}
	adminDB.SetMaxOpenConns(1)
	if err := adminDB.PingContext(ctx); err != nil {
		_ = adminDB.Close()
		failSetup("connect to isolated test database: %v", err)
	}
	for _, extension := range []string{"ltree", "pg_trgm"} {
		if _, err := adminDB.ExecContext(ctx, `CREATE EXTENSION IF NOT EXISTS `+extension+` WITH SCHEMA public`); err != nil {
			_ = adminDB.Close()
			failSetup("install %s in public schema for isolated test database: %v", extension, err)
		}
	}

	db := adminDB
	if asNonSuperuserOwner {
		if setupAsSuperuser != nil {
			if err := setupAsSuperuser(adminDB); err != nil {
				_ = adminDB.Close()
				failSetup("setup isolated database before ownership transfer: %v", err)
			}
		}
		if err := transferDatabaseObjectOwnership(ctx, adminDB, ownerRole); err != nil {
			_ = adminDB.Close()
			failSetup("transfer database object ownership: %v", err)
		}
		_ = adminDB.Close()

		parsedURL.User = url.UserPassword(ownerRole, ownerPass)
		db, err = database.Open(ctx, parsedURL.String())
		if err != nil {
			failSetup("open isolated test database as owner role: %v", err)
		}
		db.SetMaxOpenConns(1)
		if err := db.PingContext(ctx); err != nil {
			_ = db.Close()
			failSetup("connect to isolated test database as owner role: %v", err)
		}
	}

	t.Cleanup(func() {
		_ = db.Close()
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cleanupCancel()
		if err := cleanupResources(cleanupCtx); err != nil {
			t.Error(err)
		}
		if err := baseDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	return db
}

func transferDatabaseObjectOwnership(ctx context.Context, adminDB *sql.DB, ownerRole string) error {
	query := fmt.Sprintf(`
		DO $$
		DECLARE
			r record;
			target_role text := '%s';
		BEGIN
			FOR r IN
				SELECT nspname
				FROM pg_namespace
				WHERE nspname NOT LIKE 'pg\_%%'
				  AND nspname <> 'information_schema'
			LOOP
				EXECUTE format('ALTER SCHEMA %%I OWNER TO %%I', r.nspname, target_role);
			END LOOP;

			FOR r IN
				SELECT n.nspname, c.relname, c.relkind
				FROM pg_class c
				JOIN pg_namespace n ON n.oid = c.relnamespace
				WHERE n.nspname NOT LIKE 'pg\_%%'
				  AND n.nspname <> 'information_schema'
				  AND c.relkind IN ('r', 'p', 'v', 'm', 'S')
				  AND NOT EXISTS (
					  SELECT 1 FROM pg_depend d
					  WHERE d.objid = c.oid AND d.deptype IN ('e', 'a', 'i')
				  )
			LOOP
				CASE r.relkind
					WHEN 'v' THEN
						EXECUTE format('ALTER VIEW %%I.%%I OWNER TO %%I', r.nspname, r.relname, target_role);
					WHEN 'm' THEN
						EXECUTE format('ALTER MATERIALIZED VIEW %%I.%%I OWNER TO %%I', r.nspname, r.relname, target_role);
					WHEN 'S' THEN
						EXECUTE format('ALTER SEQUENCE %%I.%%I OWNER TO %%I', r.nspname, r.relname, target_role);
					ELSE
						EXECUTE format('ALTER TABLE %%I.%%I OWNER TO %%I', r.nspname, r.relname, target_role);
				END CASE;
			END LOOP;

			FOR r IN
				SELECT p.oid::regprocedure AS sig, p.prokind
				FROM pg_proc p
				JOIN pg_namespace n ON n.oid = p.pronamespace
				WHERE n.nspname NOT LIKE 'pg\_%%'
				  AND n.nspname <> 'information_schema'
				  AND NOT EXISTS (
					  SELECT 1 FROM pg_depend d
					  WHERE d.objid = p.oid AND d.deptype = 'e'
				  )
			LOOP
				IF r.prokind = 'p' THEN
					EXECUTE format('ALTER PROCEDURE %%s OWNER TO %%I', r.sig, target_role);
				ELSE
					EXECUTE format('ALTER FUNCTION %%s OWNER TO %%I', r.sig, target_role);
				END IF;
			END LOOP;
		END
		$$`, strings.ReplaceAll(ownerRole, "'", "''"))
	_, err := adminDB.ExecContext(ctx, query)
	return err
}
