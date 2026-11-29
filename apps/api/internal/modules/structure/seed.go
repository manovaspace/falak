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

func demoSiteID(key string) uuid.UUID {
	sum := sha256.Sum256([]byte("falak-demo:site:" + key))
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

// DemoSites holds the two demo sites created for Fryto.
type DemoSites struct {
	QarenID  uuid.UUID
	SalmanID uuid.UUID
}

// SeedDemoSites idempotently ensures Fryto has the two demo sites (قارن and سلمان).
// When the organization still holds only the single initial «مرکز اصلی» site
// created at migration/provisioning, it is renamed to «قارن» so existing
// seeded locations stay attached to it without crossing module SQL boundaries.
func SeedDemoSites(ctx context.Context, db *sql.DB) (DemoSites, error) {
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
		case DemoSiteQarenName:
			result.QarenID = row.id
		case DemoSiteSalmanName:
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
				defaultSiteID, org, DemoSiteQarenName, string(SiteBranch)); err != nil {
				return DemoSites{}, fmt.Errorf("rename default site to qaren: %w", err)
			}
			result.QarenID = defaultSiteID
		} else {
			result.QarenID = demoSiteID("qaren")
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO structure.sites (id, org_id, name, type, active)
				VALUES ($1, $2, $3, $4, TRUE)
				ON CONFLICT (id) DO NOTHING`,
				result.QarenID, org, DemoSiteQarenName, string(SiteBranch)); err != nil {
				return DemoSites{}, fmt.Errorf("insert qaren site: %w", err)
			}
		}
	}

	if result.SalmanID == uuid.Nil {
		result.SalmanID = demoSiteID("salman")
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO structure.sites (id, org_id, name, type, active)
			VALUES ($1, $2, $3, $4, TRUE)
			ON CONFLICT (id) DO NOTHING`,
			result.SalmanID, org, DemoSiteSalmanName, string(SiteBranch)); err != nil {
			return DemoSites{}, fmt.Errorf("insert salman site: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return DemoSites{}, err
	}
	return result, nil
}
