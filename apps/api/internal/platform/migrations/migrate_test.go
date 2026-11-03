package migrations

import (
	"context"
	"testing"
	"time"

	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

func TestLatestVersionIncludesCurrentModuleMigrations(t *testing.T) {
	version, err := latestVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != 31 {
		t.Fatalf("latestVersion() = %d, want 31", version)
	}
}

func TestMigrationsRunFreshAndUpgradePriorSchema(t *testing.T) {
	db := testutil.OpenPostgres(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	currentVersion := func() int64 {
		t.Helper()
		var version int64
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version_id), 0) FROM `+goose.TableName()+` WHERE is_applied = TRUE`).Scan(&version); err != nil {
			t.Fatal(err)
		}
		return version
	}

	latest, err := latestVersion()
	if err != nil {
		t.Fatal(err)
	}
	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 3); err != nil {
		t.Fatalf("apply prior schema revision: %v", err)
	}
	var ltreeSchema string
	if err := db.QueryRowContext(ctx, `
		SELECT n.nspname
		FROM pg_extension e
		JOIN pg_namespace n ON n.oid = e.extnamespace
		WHERE e.extname = 'ltree'
	`).Scan(&ltreeSchema); err != nil {
		t.Fatalf("read ltree extension schema: %v", err)
	}
	if ltreeSchema != "public" {
		t.Fatalf("ltree extension schema = %q, want public for shared test schemas", ltreeSchema)
	}
	if err := EnsureCurrent(db); err == nil {
		t.Fatal("readiness accepted a schema missing migrations after version 3")
	}
	if err := Up(db); err != nil {
		t.Fatalf("upgrade prior schema: %v", err)
	}
	if err := EnsureCurrent(db); err != nil {
		t.Fatalf("upgraded schema readiness: %v", err)
	}
	if got := currentVersion(); got != latest {
		t.Fatalf("upgraded schema version = %d, want %d", got, latest)
	}

	if err := goose.DownTo(db, ".", 0); err != nil {
		t.Fatalf("roll back schema for fresh migration check: %v", err)
	}
	if err := Up(db); err != nil {
		t.Fatalf("fresh migration: %v", err)
	}
	if err := EnsureCurrent(db); err != nil {
		t.Fatalf("fresh schema readiness: %v", err)
	}
	if got := currentVersion(); got != latest {
		t.Fatalf("fresh schema version = %d, want %d", got, latest)
	}
}
