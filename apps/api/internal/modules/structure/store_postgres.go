package structure

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PostgresStore persists organization sites in structure.sites.
type PostgresStore struct {
	db        *sql.DB
	queries   *sqlcgen.Queries
	locations ActiveLocationChecker
}

// NewPostgresStore builds a site store over an already-open database.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db, queries: sqlcgen.New(db)}
}

// WithLocationChecker wires the inventory port checked before deactivating a site.
func (s *PostgresStore) WithLocationChecker(checker ActiveLocationChecker) *PostgresStore {
	s.locations = checker
	return s
}

func orgID(ctx context.Context) uuid.UUID { return tenancy.MustOrg(ctx) }

func mapSiteRow(row sqlcgen.StructureSite) Site {
	return Site{
		ID:        row.ID,
		Name:      row.Name,
		Type:      SiteType(row.Type),
		Active:    row.Active,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

// EnsureDefaultSiteTx inserts «مرکز اصلی» inside tx when orgID has no sites
// yet. Provisioning calls it so every new organization starts with one site
// without touching structure.sites SQL outside this module.
func EnsureDefaultSiteTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) (uuid.UUID, error) {
	if orgID == uuid.Nil {
		return uuid.Nil, errors.New("organization id is required")
	}
	var id uuid.UUID
	err := tx.QueryRowContext(ctx, `
		INSERT INTO structure.sites (id, org_id, name, type, active)
		SELECT $1, $2, $3, $4, TRUE
		WHERE NOT EXISTS (SELECT 1 FROM structure.sites WHERE org_id = $2)
		RETURNING id`,
		uuid.New(), orgID, DefaultSiteName, string(DefaultSiteType)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		if err := tx.QueryRowContext(ctx, `
			SELECT id FROM structure.sites WHERE org_id = $1 ORDER BY created_at ASC, id ASC LIMIT 1`,
			orgID).Scan(&id); err != nil {
			return uuid.Nil, fmt.Errorf("read existing default site: %w", err)
		}
		return id, nil
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert default site: %w", err)
	}
	return id, nil
}

// DefaultSite returns the organization's oldest site (typically «مرکز اصلی»).
func (s *PostgresStore) DefaultSite(ctx context.Context) (Site, error) {
	row, err := s.queries.ListSites(ctx, sqlcgen.ListSitesParams{OrgID: orgID(ctx), Column2: true})
	if err != nil {
		return Site{}, err
	}
	if len(row) == 0 {
		return Site{}, ErrNotFound
	}
	return mapSiteRow(row[0]), nil
}

func (s *PostgresStore) ListSites(ctx context.Context, includeInactive bool) ([]Site, error) {
	rows, err := s.queries.ListSites(ctx, sqlcgen.ListSitesParams{
		OrgID:   orgID(ctx),
		Column2: includeInactive,
	})
	if err != nil {
		return nil, err
	}
	sites := make([]Site, 0, len(rows))
	for _, row := range rows {
		sites = append(sites, mapSiteRow(row))
	}
	return sites, nil
}

func (s *PostgresStore) GetSite(ctx context.Context, id uuid.UUID) (Site, error) {
	row, err := s.queries.GetSite(ctx, sqlcgen.GetSiteParams{ID: id, OrgID: orgID(ctx)})
	if errors.Is(err, sql.ErrNoRows) {
		return Site{}, ErrNotFound
	}
	if err != nil {
		return Site{}, err
	}
	return mapSiteRow(row), nil
}

func (s *PostgresStore) CreateSite(ctx context.Context, input CreateSiteInput) (Site, error) {
	name, err := normalizeSiteName(input.Name)
	if err != nil {
		return Site{}, err
	}
	siteType := SiteType(strings.TrimSpace(string(input.Type)))
	if !ValidSiteType(siteType) {
		return Site{}, invalidError(apierr.InvalidSiteType, "type must be branch, production, warehouse, office, or virtual")
	}
	row, err := s.queries.InsertSite(ctx, sqlcgen.InsertSiteParams{
		ID:    uuid.New(),
		OrgID: orgID(ctx),
		Name:  name,
		Type:  string(siteType),
	})
	if err != nil {
		return Site{}, err
	}
	return mapSiteRow(row), nil
}

func (s *PostgresStore) RenameSite(ctx context.Context, id uuid.UUID, input RenameSiteInput) (Site, error) {
	name, err := normalizeSiteName(input.Name)
	if err != nil {
		return Site{}, err
	}
	row, err := s.queries.RenameSite(ctx, sqlcgen.RenameSiteParams{
		ID:    id,
		OrgID: orgID(ctx),
		Name:  name,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Site{}, ErrNotFound
	}
	if err != nil {
		return Site{}, err
	}
	return mapSiteRow(row), nil
}

func (s *PostgresStore) SetSiteActive(ctx context.Context, id uuid.UUID, active bool) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var currentActive bool
	err = tx.QueryRowContext(ctx, `SELECT active FROM structure.sites WHERE id = $1 AND org_id = $2 FOR UPDATE`, id, org).Scan(&currentActive)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	if !active && currentActive && s.locations != nil {
		hasActive, err := s.locations.HasActiveLocationsForSite(database.WithTx(ctx, tx), id)
		if err != nil {
			return fmt.Errorf("check active locations for site: %w", err)
		}
		if hasActive {
			return conflictError(apierr.SiteHasActiveLocations, "site has active locations and cannot be deactivated")
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE structure.sites SET active = $3, updated_at = now() WHERE id = $1 AND org_id = $2`, id, org, active); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresStore) SiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	if id == uuid.Nil {
		return false, nil
	}
	return s.queries.SiteExists(ctx, sqlcgen.SiteExistsParams{ID: id, OrgID: orgID(ctx)})
}
