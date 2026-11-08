package testutil

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
)

func TestResolveTestDatabase(t *testing.T) {
	const (
		primary  = "postgres://postgres:postgres@localhost:5432/falak_test?sslmode=disable"
		fallback = "postgres://postgres:postgres@localhost:5432/test?sslmode=disable"
		other    = "postgres://postgres:postgres@localhost:5432/falak_test?sslmode=disable"
	)
	for _, test := range []struct {
		name          string
		primary       string
		fallback      string
		reset         string
		wantURL       string
		wantReset     bool
		wantSuffixReq bool
	}{
		{
			name:          "both set uses the explicit variable",
			primary:       primary,
			fallback:      fallback,
			reset:         "true",
			wantURL:       primary,
			wantReset:     true,
			wantSuffixReq: true,
		},
		{
			name:      "fallback named test is allowed",
			fallback:  fallback,
			wantURL:   fallback,
			wantReset: true,
		},
		{
			name:     "fallback with another name is refused",
			fallback: other,
		},
		{
			name: "none set skips",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := resolveTestDatabase(test.primary, test.fallback, test.reset)
			if got.URL != test.wantURL {
				t.Fatalf("URL = %q, want %q", got.URL, test.wantURL)
			}
			if got.AllowReset != test.wantReset {
				t.Fatalf("AllowReset = %t, want %t", got.AllowReset, test.wantReset)
			}
			if got.RequireSuffix != test.wantSuffixReq {
				t.Fatalf("RequireSuffix = %t, want %t", got.RequireSuffix, test.wantSuffixReq)
			}
		})
	}
}

func TestResolveTestDatabaseExplicitVariableNeedsResetGate(t *testing.T) {
	const primary = "postgres://postgres:postgres@localhost:5432/falak_test?sslmode=disable"
	got := resolveTestDatabase(primary, "", "")
	if got.URL != primary || got.AllowReset {
		t.Fatalf("resolveTestDatabase() = %+v, want the URL with the reset gate closed", got)
	}
}

func TestStaleIsolatedDatabase(t *testing.T) {
	now := time.Unix(1794157641, 0)
	const maxAge = 6 * time.Hour
	for _, test := range []struct {
		name string
		db   string
		want bool
	}{
		{name: "fresh name is not stale", db: fmt.Sprintf("test_%d_9bc9e736083b4335", now.Add(-time.Hour).Unix()), want: false},
		{name: "seven hours old is stale", db: fmt.Sprintf("test_%d_9bc9e736083b4335", now.Add(-7*time.Hour).Unix()), want: true},
		{name: "exactly at the boundary is not stale", db: fmt.Sprintf("test_%d_9bc9e736083b4335", now.Add(-maxAge).Unix()), want: false},
		{name: "future timestamp is not stale", db: fmt.Sprintf("test_%d_9bc9e736083b4335", now.Add(time.Hour).Unix()), want: false},
		{name: "legacy uuid name is never swept", db: "test_9bc9e736083b4335a25c73825158e958", want: false},
		{name: "falak_test is not swept", db: "falak_test", want: false},
		{name: "malformed name is not swept", db: "test_123_abc", want: false},
		{name: "uppercase hex is not swept", db: fmt.Sprintf("test_%d_9BC9E736083B4335", now.Add(-7*time.Hour).Unix()), want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := staleIsolatedDatabase(test.db, now, maxAge); got != test.want {
				t.Fatalf("staleIsolatedDatabase(%q) = %t, want %t", test.db, got, test.want)
			}
		})
	}
}

func TestIsolatedDatabaseNameRoundTrip(t *testing.T) {
	now := time.Unix(1794157641, 0)
	name := isolatedDatabaseName(now)
	if !isolatedDatabasePattern.MatchString(name) {
		t.Fatalf("isolatedDatabaseName(now) = %q, does not match %s", name, isolatedDatabasePattern)
	}
	if len(name) > 63 {
		t.Fatalf("isolatedDatabaseName(now) = %q is %d bytes, want at most 63", name, len(name))
	}
	if !strings.HasPrefix(name, "test_1794157641_") {
		t.Fatalf("isolatedDatabaseName(now) = %q, want prefix test_1794157641_", name)
	}
	if !staleIsolatedDatabase(name, now.Add(7*time.Hour), 6*time.Hour) {
		t.Fatalf("name %q created at now is not stale 7h later", name)
	}
	if staleIsolatedDatabase(name, now.Add(time.Hour), 6*time.Hour) {
		t.Fatalf("name %q created at now is stale 1h later", name)
	}
}

func TestSweepDropsOnlyStaleOwnedDatabases(t *testing.T) {
	// Same opt-in as openPostgres, so the CI release tier (TEST_DATABASE_URL)
	// runs this test instead of skipping it.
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
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := database.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	// Cleanups run last-in first-out, so the drops below run before db.Close.
	t.Cleanup(func() { _ = db.Close() })

	now := time.Now()
	stale := fmt.Sprintf("test_%d_5f1e2d3c4b5a6978", now.Add(-7*time.Hour).Unix())
	fresh := isolatedDatabaseName(now)
	// Random, so concurrent runs against one cluster do not collide.
	legacy := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	for _, name := range []string{stale, fresh, legacy} {
		if _, err := db.ExecContext(ctx, `CREATE DATABASE "`+name+`"`); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		t.Cleanup(func() {
			cleanupCtx, cancelCleanup := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancelCleanup()
			_, _ = db.ExecContext(cleanupCtx, `DROP DATABASE IF EXISTS "`+name+`" WITH (FORCE)`)
		})
	}

	sweepStaleIsolatedDatabases(ctx, db, now)

	exists := func(name string) bool {
		var count int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM pg_database WHERE datname = $1`, name).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count == 1
	}
	if exists(stale) {
		t.Errorf("stale database %q still exists after sweep", stale)
	}
	if !exists(fresh) {
		t.Errorf("fresh database %q was dropped by sweep", fresh)
	}
	if !exists(legacy) {
		t.Errorf("legacy database %q was dropped by sweep", legacy)
	}
}
