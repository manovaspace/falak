package migrations

import (
	"database/sql"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
)

//go:embed *.sql
var files embed.FS

func Up(db *sql.DB) error {
	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("configure migration dialect: %w", err)
	}
	if err := goose.Up(db, "."); err != nil {
		return fmt.Errorf("apply database migrations: %w", err)
	}
	return nil
}

// Down rolls back exactly one migration. It is the named rollback for a schema
// step, not a deployment rollback; take a pg_dump first.
func Down(db *sql.DB) error {
	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("configure migration dialect: %w", err)
	}
	if err := goose.Down(db, "."); err != nil {
		return fmt.Errorf("roll back one database migration: %w", err)
	}
	return nil
}

func EnsureCurrent(db *sql.DB) error {
	var current int64
	err := db.QueryRow(`SELECT COALESCE(MAX(version_id), 0) FROM ` + goose.TableName() + ` WHERE is_applied = TRUE`).Scan(&current)
	if err != nil {
		return fmt.Errorf("read migration version (run `go run ./cmd/migrate`): %w", err)
	}
	latest, err := latestVersion()
	if err != nil {
		return fmt.Errorf("read latest migration version: %w", err)
	}
	if current != latest {
		return fmt.Errorf("database schema is at migration %d; service requires migration %d (run `go run ./cmd/migrate`)", current, latest)
	}
	return nil
}

func latestVersion() (int64, error) {
	goose.SetBaseFS(files)
	available, err := goose.CollectMigrations(".", 0, goose.MaxVersion)
	if err != nil {
		return 0, fmt.Errorf("collect embedded migrations: %w", err)
	}
	if len(available) == 0 {
		return 0, fmt.Errorf("no embedded migrations are available")
	}
	return available[len(available)-1].Version, nil
}
