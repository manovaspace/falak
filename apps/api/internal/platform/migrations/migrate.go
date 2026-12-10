package migrations

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
)

//go:embed *.sql
var files embed.FS

const (
	// DefaultOrgIDEnv names the environment variable cmd/migrate reads.
	DefaultOrgIDEnv = "DEFAULT_ORG_ID"
	// DefaultOrgIDSetting is the migration-time PostgreSQL setting that
	// 00019_org_id_expand.sql reads for its backfill.
	DefaultOrgIDSetting = "falak.default_org_id"
	// AppRoleEnv names the environment variable cmd/migrate reads for the
	// application role that 00030, 00034 and 00035 grant privileges to.
	AppRoleEnv = "APP_DB_ROLE"
	// DefaultAppRole is the application role when AppRoleEnv is unset.
	DefaultAppRole = "falak"
	// AppRoleSetting is the migration-time PostgreSQL setting those grant
	// migrations read; cmd/migrate sets it from AppRoleEnv.
	AppRoleSetting = "falak.app_role"
	// defaultOrgIDMigration is the expand migration that needs the setting.
	defaultOrgIDMigration = 19
)

// ErrDefaultOrgIDRequired is returned when 00019 is pending and no
// DEFAULT_ORG_ID was provided.
var ErrDefaultOrgIDRequired = errors.New("DEFAULT_ORG_ID is required to apply migration 00019: set it to the organization id that owns existing rows")

// DefaultOrgIDRequired reports whether the pending migrations include the
// org_id expand step (00019). A fresh database needs it, and a database at
// revision 18 or earlier needs it; once 00019 is applied it is no longer
// required.
func DefaultOrgIDRequired(db *sql.DB) (bool, error) {
	latest, err := latestVersion()
	if err != nil {
		return false, err
	}
	if latest < defaultOrgIDMigration {
		return false, nil
	}
	var table sql.NullString
	if err := db.QueryRow(`SELECT to_regclass($1)::text`, goose.TableName()).Scan(&table); err != nil {
		return false, fmt.Errorf("check migration table: %w", err)
	}
	if !table.Valid {
		return true, nil
	}
	var current int64
	if err := db.QueryRow(`SELECT COALESCE(MAX(version_id), 0) FROM ` + goose.TableName() + ` WHERE is_applied = TRUE`).Scan(&current); err != nil {
		return false, fmt.Errorf("read migration version: %w", err)
	}
	return current < defaultOrgIDMigration, nil
}

// SetDefaultOrgID sets the migration-time organization id on the current
// session. The caller must pin the pool to one connection
// (db.SetMaxOpenConns(1)) before calling this or PrepareDefaultOrgID, so the
// setting and the migration that reads it run on the same connection.
func SetDefaultOrgID(db *sql.DB, orgID string) error {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" {
		return ErrDefaultOrgIDRequired
	}
	if _, err := uuid.Parse(orgID); err != nil {
		return fmt.Errorf("DEFAULT_ORG_ID must be a UUID: %w", err)
	}
	if _, err := db.Exec(`SELECT set_config($1, $2, false)`, DefaultOrgIDSetting, orgID); err != nil {
		return fmt.Errorf("set %s for migration 00019: %w", DefaultOrgIDSetting, err)
	}
	return nil
}

// PrepareDefaultOrgID requires and sets DEFAULT_ORG_ID only while 00019 is
// pending. When the caller has not supplied the setting as a connection
// runtime parameter, it must pin the pool to one connection first.
func PrepareDefaultOrgID(db *sql.DB, orgID string) error {
	required, err := DefaultOrgIDRequired(db)
	if err != nil {
		return err
	}
	if !required {
		return nil
	}
	return SetDefaultOrgID(db, orgID)
}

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

// UpTo applies migrations up to and including version. It exists for tests that
// build the schema at an earlier revision; the service always uses Up.
func UpTo(db *sql.DB, version int64) error {
	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("configure migration dialect: %w", err)
	}
	if err := goose.UpTo(db, ".", version); err != nil {
		return fmt.Errorf("apply database migrations up to %d: %w", version, err)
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

// DownTo rolls back migrations down to the target version.
func DownTo(db *sql.DB, version int64) error {
	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("configure migration dialect: %w", err)
	}
	if err := goose.DownTo(db, ".", version); err != nil {
		return fmt.Errorf("roll back database migrations to %d: %w", version, err)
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
