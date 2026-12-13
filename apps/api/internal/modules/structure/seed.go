package structure

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const (
	// DemoSiteQarenName and DemoSiteSalmanName are Fryto's two demo sites
	// (money design doc §9 & §27).
	DemoSiteQarenName  = "قارن"
	DemoSiteSalmanName = "سلمان"
)

func demoSiteID(org uuid.UUID, key string) uuid.UUID {
	sum := sha256.Sum256([]byte("falak-demo:" + org.String() + ":site:" + key))
	var raw [16]byte
	copy(raw[:], sum[:16])
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	return uuid.MustParse(hex.EncodeToString(raw[:4]) + "-" +
		hex.EncodeToString(raw[4:6]) + "-" +
		hex.EncodeToString(raw[6:8]) + "-" +
		hex.EncodeToString(raw[8:10]) + "-" +
		hex.EncodeToString(raw[10:16]))
}

// SeedOptions configures demo site names for generic seeding.
type SeedOptions struct {
	PrimarySiteName   string
	SecondarySiteName string
}

// DemoSites holds the two demo sites created for a tenant.
type DemoSites struct {
	QarenID  uuid.UUID
	SalmanID uuid.UUID
}

// SeedDemoSites idempotently ensures the org has the two demo sites (قارن and سلمان).
func SeedDemoSites(ctx context.Context, db *sql.DB) (DemoSites, error) {
	return SeedDemoSitesWithOptions(ctx, db, SeedOptions{})
}

// SeedDemoSitesWithOptions idempotently ensures the org has two demo sites,
// using custom names when provided or falling back to قارن and سلمان.
func SeedDemoSitesWithOptions(ctx context.Context, db *sql.DB, opts SeedOptions) (DemoSites, error) {
	primaryName := opts.PrimarySiteName
	if primaryName == "" {
		primaryName = DemoSiteQarenName
	}
	secondaryName := opts.SecondarySiteName
	if secondaryName == "" {
		secondaryName = DemoSiteSalmanName
	}
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		return DemoSites{}, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `SELECT id, name FROM structure.sites WHERE org_id = $1 ORDER BY created_at ASC, id ASC`, org)
	if err != nil {
		return DemoSites{}, err
	}
	type existingSite struct {
		id   uuid.UUID
		name string
	}
	var existing []existingSite
	for rows.Next() {
		var row existingSite
		if err := rows.Scan(&row.id, &row.name); err != nil {
			_ = rows.Close()
			return DemoSites{}, err
		}
		existing = append(existing, row)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return DemoSites{}, err
	}

	var result DemoSites
	var defaultSiteID uuid.UUID
	for _, row := range existing {
		switch row.name {
		case primaryName:
			result.QarenID = row.id
		case secondaryName:
			result.SalmanID = row.id
		case DefaultSiteName:
			defaultSiteID = row.id
		}
	}

	if result.QarenID == uuid.Nil {
		if defaultSiteID != uuid.Nil {
			if _, err := tx.ExecContext(ctx, `
				UPDATE structure.sites SET name = $3, type = $4, active = TRUE, updated_at = now()
				WHERE id = $1 AND org_id = $2`,
				defaultSiteID, org, primaryName, string(SiteBranch)); err != nil {
				return DemoSites{}, fmt.Errorf("rename default site: %w", err)
			}
			result.QarenID = defaultSiteID
		} else {
			result.QarenID = demoSiteID(org, "qaren")
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO structure.sites (id, org_id, name, type, active)
				VALUES ($1, $2, $3, $4, TRUE)
				ON CONFLICT (id) DO NOTHING`,
				result.QarenID, org, primaryName, string(SiteBranch)); err != nil {
				return DemoSites{}, fmt.Errorf("insert primary demo site: %w", err)
			}
		}
	}

	if result.SalmanID == uuid.Nil {
		result.SalmanID = demoSiteID(org, "salman")
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO structure.sites (id, org_id, name, type, active)
			VALUES ($1, $2, $3, $4, TRUE)
			ON CONFLICT (id) DO NOTHING`,
			result.SalmanID, org, secondaryName, string(SiteBranch)); err != nil {
			return DemoSites{}, fmt.Errorf("insert secondary demo site: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return DemoSites{}, err
	}
	return result, nil
}
