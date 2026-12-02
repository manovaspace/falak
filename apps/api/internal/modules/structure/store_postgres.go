package structure

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PostgresStore persists organization sites and settings in schema structure.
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

func resolveActor(ctx context.Context, actor string) string {
	if trimmed := strings.TrimSpace(actor); trimmed != "" {
		return trimmed
	}
	if subject := strings.TrimSpace(middleware.SubjectFromContext(ctx)); subject != "" {
		return subject
	}
	return "system"
}

func optionalCutoffPtr(raw string) *string {
	if raw == "" {
		return nil
	}
	value := raw
	return &value
}

func mapSiteFields(id uuid.UUID, name, siteType string, active bool, cutoff string, createdAt, updatedAt time.Time) Site {
	return Site{
		ID:                id,
		Name:              name,
		Type:              SiteType(siteType),
		Active:            active,
		BusinessDayCutoff: optionalCutoffPtr(cutoff),
		CreatedAt:         createdAt,
		UpdatedAt:         updatedAt,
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
	rows, err := s.queries.ListSites(ctx, sqlcgen.ListSitesParams{OrgID: orgID(ctx), Column2: true})
	if err != nil {
		return Site{}, err
	}
	if len(rows) == 0 {
		return Site{}, ErrNotFound
	}
	row := rows[0]
	return mapSiteFields(row.ID, row.Name, row.Type, row.Active, row.BusinessDayCutoff, row.CreatedAt, row.UpdatedAt), nil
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
		sites = append(sites, mapSiteFields(row.ID, row.Name, row.Type, row.Active, row.BusinessDayCutoff, row.CreatedAt, row.UpdatedAt))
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
	return mapSiteFields(row.ID, row.Name, row.Type, row.Active, row.BusinessDayCutoff, row.CreatedAt, row.UpdatedAt), nil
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

	var cutoffParam sql.NullString
	var formattedCutoff string
	if input.BusinessDayCutoff != nil {
		_, formattedCutoff, err = normalizeCutoff(*input.BusinessDayCutoff)
		if err != nil {
			return Site{}, err
		}
		cutoffParam = sql.NullString{String: formattedCutoff + ":00", Valid: true}
	}

	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Site{}, err
	}
	defer func() { _ = tx.Rollback() }()

	row, err := s.queries.WithTx(tx).InsertSite(ctx, sqlcgen.InsertSiteParams{
		ID:                uuid.New(),
		OrgID:             org,
		Name:              name,
		Type:              string(siteType),
		BusinessDayCutoff: cutoffParam,
	})
	if err != nil {
		return Site{}, err
	}
	if cutoffParam.Valid {
		if err := iamaudit.InsertTx(ctx, tx, org, iamaudit.Entry{
			ActorSubject: resolveActor(ctx, input.ActorSubject),
			Action:       iamaudit.ActionSiteBusinessDayCutoffUpdated,
			TargetType:   "site",
			TargetID:     row.ID.String(),
			Before:       map[string]any{"business_day_cutoff": nil},
			After:        map[string]any{"business_day_cutoff": formattedCutoff},
		}); err != nil {
			return Site{}, fmt.Errorf("audit site cutoff: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Site{}, err
	}
	return mapSiteFields(row.ID, row.Name, row.Type, row.Active, row.BusinessDayCutoff, row.CreatedAt, row.UpdatedAt), nil
}

func (s *PostgresStore) RenameSite(ctx context.Context, id uuid.UUID, input RenameSiteInput) (Site, error) {
	name := input.Name
	return s.UpdateSite(ctx, id, UpdateSiteInput{Name: &name})
}

func (s *PostgresStore) UpdateSite(ctx context.Context, id uuid.UUID, input UpdateSiteInput) (Site, error) {
	if input.Name == nil && !input.SetBusinessDayCutoff {
		return Site{}, invalidError(apierr.InvalidRequest, "at least one of name or business_day_cutoff is required")
	}

	var nextName string
	if input.Name != nil {
		normalized, err := normalizeSiteName(*input.Name)
		if err != nil {
			return Site{}, err
		}
		nextName = normalized
	}

	var formattedCutoff string
	if input.SetBusinessDayCutoff && input.BusinessDayCutoff != nil {
		var err error
		_, formattedCutoff, err = normalizeCutoff(*input.BusinessDayCutoff)
		if err != nil {
			return Site{}, err
		}
	}

	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Site{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var currentName, currentCutoff string
	err = tx.QueryRowContext(ctx, `
		SELECT name, COALESCE(to_char(business_day_cutoff, 'HH24:MI'), '')::text
		FROM structure.sites
		WHERE id = $1 AND org_id = $2
		FOR UPDATE`, id, org).Scan(&currentName, &currentCutoff)
	if errors.Is(err, sql.ErrNoRows) {
		return Site{}, ErrNotFound
	}
	if err != nil {
		return Site{}, err
	}

	if input.Name == nil {
		nextName = currentName
	}

	var cutoffParam sql.NullString
	if input.SetBusinessDayCutoff {
		if input.BusinessDayCutoff != nil {
			cutoffParam = sql.NullString{String: formattedCutoff + ":00", Valid: true}
		}
	} else if currentCutoff != "" {
		cutoffParam = sql.NullString{String: currentCutoff + ":00", Valid: true}
	}

	row, err := s.queries.WithTx(tx).UpdateSite(ctx, sqlcgen.UpdateSiteParams{
		ID:                id,
		OrgID:             org,
		Name:              nextName,
		BusinessDayCutoff: cutoffParam,
	})
	if err != nil {
		return Site{}, err
	}

	if input.SetBusinessDayCutoff {
		var beforeVal, afterVal any
		if currentCutoff != "" {
			beforeVal = currentCutoff
		}
		if input.BusinessDayCutoff != nil {
			afterVal = formattedCutoff
		}
		if err := iamaudit.InsertTx(ctx, tx, org, iamaudit.Entry{
			ActorSubject: resolveActor(ctx, input.ActorSubject),
			Action:       iamaudit.ActionSiteBusinessDayCutoffUpdated,
			TargetType:   "site",
			TargetID:     id.String(),
			Before:       map[string]any{"business_day_cutoff": beforeVal},
			After:        map[string]any{"business_day_cutoff": afterVal},
		}); err != nil {
			return Site{}, fmt.Errorf("audit site cutoff: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return Site{}, err
	}
	return mapSiteFields(row.ID, row.Name, row.Type, row.Active, row.BusinessDayCutoff, row.CreatedAt, row.UpdatedAt), nil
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

func (s *PostgresStore) GetOrgSettings(ctx context.Context) (OrgSettings, error) {
	row, err := s.queries.GetOrgSettings(ctx, orgID(ctx))
	if errors.Is(err, sql.ErrNoRows) {
		return OrgSettings{BusinessDayCutoff: businessday.DefaultCutoffString}, nil
	}
	if err != nil {
		return OrgSettings{}, err
	}
	return OrgSettings{BusinessDayCutoff: row.BusinessDayCutoff}, nil
}

func (s *PostgresStore) UpdateOrgSettings(ctx context.Context, input UpdateOrgSettingsInput) (OrgSettings, error) {
	_, formatted, err := normalizeCutoff(input.BusinessDayCutoff)
	if err != nil {
		return OrgSettings{}, err
	}

	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return OrgSettings{}, err
	}
	defer func() { _ = tx.Rollback() }()

	before := businessday.DefaultCutoffString
	var current string
	err = tx.QueryRowContext(ctx, `
		SELECT to_char(business_day_cutoff, 'HH24:MI')::text
		FROM structure.org_settings
		WHERE org_id = $1
		FOR UPDATE`, org).Scan(&current)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return OrgSettings{}, err
	}
	if err == nil && current != "" {
		before = current
	}

	row, err := s.queries.WithTx(tx).UpsertOrgSettings(ctx, sqlcgen.UpsertOrgSettingsParams{
		OrgID:             org,
		BusinessDayCutoff: formatted + ":00",
	})
	if err != nil {
		return OrgSettings{}, err
	}

	if err := iamaudit.InsertTx(ctx, tx, org, iamaudit.Entry{
		ActorSubject: resolveActor(ctx, input.ActorSubject),
		Action:       iamaudit.ActionStructureSettingsUpdated,
		TargetType:   "org_settings",
		TargetID:     org.String(),
		Before:       map[string]any{"business_day_cutoff": before},
		After:        map[string]any{"business_day_cutoff": formatted},
	}); err != nil {
		return OrgSettings{}, fmt.Errorf("audit org settings: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return OrgSettings{}, err
	}
	return OrgSettings{BusinessDayCutoff: row.BusinessDayCutoff}, nil
}

// BusinessDayCutoff resolves the effective business-day cut-off for siteID:
// the site's override if set, otherwise the organization's cut-off (default 04:00).
// When siteID is uuid.Nil, it returns the organization's cut-off.
func (s *PostgresStore) BusinessDayCutoff(ctx context.Context, siteID uuid.UUID) (time.Duration, error) {
	org := orgID(ctx)
	conn := database.Conn(ctx, s.db)

	if siteID != uuid.Nil {
		var siteCutoff string
		err := conn.QueryRowContext(ctx, `
			SELECT COALESCE(to_char(business_day_cutoff, 'HH24:MI'), '')::text
			FROM structure.sites
			WHERE id = $1 AND org_id = $2`, siteID, org).Scan(&siteCutoff)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		if err != nil {
			return 0, err
		}
		if siteCutoff != "" {
			return businessday.ParseCutoff(siteCutoff)
		}
	}

	var orgCutoff string
	err := conn.QueryRowContext(ctx, `
		SELECT to_char(business_day_cutoff, 'HH24:MI')::text
		FROM structure.org_settings
		WHERE org_id = $1`, org).Scan(&orgCutoff)
	if errors.Is(err, sql.ErrNoRows) {
		return businessday.DefaultCutoff, nil
	}
	if err != nil {
		return 0, err
	}
	return businessday.ParseCutoff(orgCutoff)
}
