package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

func (s *PostgresStore) SaveCategory(ctx context.Context, id uuid.UUID, input models.CategoryInput) (models.Category, error) {
	input.Slug = strings.TrimSpace(strings.ToLower(input.Slug))
	input.NameFA = strings.TrimSpace(input.NameFA)
	input.NameEN = strings.TrimSpace(input.NameEN)
	input.Icon = strings.TrimSpace(input.Icon)
	if input.Slug == "" || len(input.Slug) > 50 || input.NameFA == "" || input.SortOrder < 0 {
		return models.Category{}, fmt.Errorf("%w: category fields are required", ErrInvalid)
	}
	if input.Icon == "" {
		input.Icon = "package"
	}
	if id == uuid.Nil {
		id = newID()
	}
	org := orgID(ctx)

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return models.Category{}, err
	}
	defer func() { _ = tx.Rollback() }()
	parentPath, parentDepth, err := getCategoryParent(ctx, tx, org, input.ParentID)
	if err != nil {
		return models.Category{}, err
	}
	label := treeLabel(input.Slug, "c_")
	path := label
	depth := 0
	if parentPath != "" {
		path = parentPath + "." + label
		depth = parentDepth + 1
	}
	oldPath, existed, err := currentTreePath(ctx, tx, org, "inventory.categories", id)
	if err != nil {
		return models.Category{}, err
	}
	if !existed {
		existsElsewhere, err := treeRowInAnotherOrg(ctx, tx, "inventory.categories", id, org)
		if err != nil {
			return models.Category{}, err
		}
		if existsElsewhere {
			return models.Category{}, ErrNotFound
		}
	}
	oldDepth := 0
	if existed {
		if err := tx.QueryRowContext(ctx, `SELECT depth FROM inventory.categories WHERE id=$1 AND org_id=$2`, id, org).Scan(&oldDepth); err != nil {
			return models.Category{}, err
		}
	}
	if existed && input.ParentID != nil {
		var parentIsDescendant bool
		if err := tx.QueryRowContext(ctx, `SELECT text2ltree($1) <@ text2ltree($2)`, parentPath, oldPath).Scan(&parentIsDescendant); err != nil {
			return models.Category{}, err
		}
		if parentIsDescendant {
			return models.Category{}, fmt.Errorf("%w: category cannot be moved below itself", ErrInvalid)
		}
	}
	if existed {
		_, err = tx.ExecContext(ctx, `
			UPDATE inventory.categories SET parent_id=$2, slug=$3, name_fa=$4,
			name_en=CASE WHEN $5='' THEN name_en ELSE $5 END,
			icon=$6, sort_order=$7, path=text2ltree($8), depth=$9
			WHERE id=$1 AND org_id=$10`, id, input.ParentID, input.Slug, input.NameFA, input.NameEN, input.Icon, input.SortOrder, path, depth, org)
	} else {
		nameEN := input.NameEN
		if nameEN == "" {
			nameEN = input.NameFA
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO inventory.categories (id,parent_id,slug,name_fa,name_en,icon,sort_order,path,depth,is_active,org_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,text2ltree($8),$9,TRUE,$10)`, id, input.ParentID, input.Slug, input.NameFA, nameEN, input.Icon, input.SortOrder, path, depth, org)
	}
	if err != nil {
		return models.Category{}, classifyDBError(err)
	}
	if existed && oldPath != path {
		_, err = tx.ExecContext(ctx, `
			UPDATE inventory.categories SET path=text2ltree($2) || subpath(path,nlevel(text2ltree($1))),
			depth=depth + $3
			WHERE path <@ text2ltree($1) AND id <> $4 AND org_id=$5`, oldPath, path, depth-oldDepth, id, org)
		if err != nil {
			return models.Category{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return models.Category{}, classifyDBError(err)
	}
	return s.getCategory(ctx, id)
}

func (s *PostgresStore) getCategory(ctx context.Context, id uuid.UUID) (models.Category, error) {
	row, err := s.queries.GetCategory(ctx, sqlcgen.GetCategoryParams{ID: id, OrgID: orgArg(ctx)})
	if err != nil {
		return models.Category{}, err
	}
	return models.Category{
		ID: row.ID, ParentID: pointerUUID(row.ParentID), Slug: row.Slug,
		NameFA: row.NameFa, NameEN: row.NameEn, Icon: row.Icon, SortOrder: int(row.SortOrder),
		Path: row.Path, Depth: int(row.Depth), IsActive: row.IsActive, CreatedAt: row.CreatedAt,
	}, nil
}

// GetCategoryByID reads one category of the caller's organization. A category
// from another organization reads as not found, like the catalog itself.
func (s *PostgresStore) GetCategoryByID(ctx context.Context, id uuid.UUID) (*models.Category, error) {
	category, err := s.getCategory(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (s *PostgresStore) DeactivateCategory(ctx context.Context, id uuid.UUID) error {
	org := orgID(ctx)
	result, err := s.db.ExecContext(ctx, `
		UPDATE inventory.categories SET is_active=FALSE
		WHERE id=$1 AND org_id=$2
		AND NOT EXISTS (SELECT 1 FROM inventory.categories child WHERE child.org_id=$2 AND child.parent_id=inventory.categories.id AND child.is_active)
		AND NOT EXISTS (SELECT 1 FROM inventory.items WHERE org_id=$2 AND category_id=inventory.categories.id AND is_active)`, id, org)
	if err != nil {
		return classifyDBError(err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.categories WHERE id=$1 AND org_id=$2)`, id, org).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		var hasActiveChildren bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.categories WHERE org_id=$2 AND parent_id=$1 AND is_active)`, id, org).Scan(&hasActiveChildren); err != nil {
			return err
		}
		if hasActiveChildren {
			return conflictError(apierr.CategoryHasActiveChildren, "category has active child categories")
		}
		var hasActiveItems bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.items WHERE org_id=$2 AND category_id=$1 AND is_active)`, id, org).Scan(&hasActiveItems); err != nil {
			return err
		}
		if hasActiveItems {
			return conflictError(apierr.CategoryHasActiveItems, "category has active items")
		}
		return ErrConflict
	}
	return nil
}

func (s *PostgresStore) SetCategoryActive(ctx context.Context, id uuid.UUID, active bool) error {
	if !active {
		return s.DeactivateCategory(ctx, id)
	}
	org := orgID(ctx)
	result, err := s.db.ExecContext(ctx, `UPDATE inventory.categories c SET is_active=TRUE WHERE c.id=$1 AND c.org_id=$2 AND (c.parent_id IS NULL OR EXISTS(SELECT 1 FROM inventory.categories p WHERE p.org_id=$2 AND p.id=c.parent_id AND p.is_active))`, id, org)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrConflict
	}
	return nil
}

func (s *PostgresStore) SaveLocation(ctx context.Context, id uuid.UUID, input models.LocationInput) (models.Location, error) {
	input.Code = strings.TrimSpace(strings.ToUpper(input.Code))
	input.NameFA = strings.TrimSpace(input.NameFA)
	input.Type = strings.TrimSpace(strings.ToUpper(input.Type))
	input.ZoneSlug = strings.TrimSpace(input.ZoneSlug)
	input.ClassSlug = strings.TrimSpace(input.ClassSlug)
	if input.SiteID == uuid.Nil {
		return models.Location{}, fmt.Errorf("%w: site_id is required", ErrInvalid)
	}
	if input.Code == "" || len(input.Code) > 30 || input.NameFA == "" || input.Type == "" {
		return models.Location{}, fmt.Errorf("%w: location fields are required", ErrInvalid)
	}
	if s.sites != nil {
		exists, err := s.sites.StructureSiteExists(ctx, input.SiteID)
		if err != nil {
			return models.Location{}, err
		}
		if !exists {
			return models.Location{}, fmt.Errorf("%w: site not found", ErrInvalid)
		}
	}
	if input.ZoneSlug == "" {
		input.ZoneSlug = "inventory_storage"
	}
	if input.ClassSlug == "" {
		input.ClassSlug = "perishable"
	}
	if classZones[input.ClassSlug] == "" || classZones[input.ClassSlug] != input.ZoneSlug {
		return models.Location{}, fmt.Errorf("%w: location class does not belong to its zone", ErrInvalid)
	}
	if input.StorageCapability != nil && *input.StorageCapability != "ambient" && *input.StorageCapability != "fridge" && *input.StorageCapability != "icebox" {
		return models.Location{}, fmt.Errorf("%w: unsupported storage capability", ErrInvalid)
	}
	if id == uuid.Nil {
		id = newID()
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return models.Location{}, err
	}
	defer func() { _ = tx.Rollback() }()
	parentPath, parentSiteID, _, err := getLocationParent(ctx, tx, org, input.ParentID)
	if err != nil {
		return models.Location{}, err
	}
	if parentSiteID != nil && *parentSiteID != input.SiteID {
		return models.Location{}, fmt.Errorf("%w: location site_id must match parent location", ErrInvalid)
	}
	path := treeLabel(input.Code, "l_")
	if parentPath != "" {
		path = parentPath + "." + treeLabel(input.Code, "l_")
	}
	oldPath, existed, err := currentTreePath(ctx, tx, org, "inventory.locations", id)
	if err != nil {
		return models.Location{}, err
	}
	if !existed {
		existsElsewhere, err := treeRowInAnotherOrg(ctx, tx, "inventory.locations", id, org)
		if err != nil {
			return models.Location{}, err
		}
		if existsElsewhere {
			return models.Location{}, ErrNotFound
		}
	}
	if existed && input.ParentID != nil {
		var parentIsDescendant bool
		if err := tx.QueryRowContext(ctx, `SELECT path <@ text2ltree($1) FROM inventory.locations WHERE id=$2 AND org_id=$3`, oldPath, *input.ParentID, org).Scan(&parentIsDescendant); err != nil {
			return models.Location{}, err
		}
		if parentIsDescendant {
			return models.Location{}, fmt.Errorf("%w: location cannot be moved below itself", ErrInvalid)
		}
	}
	if existed {
		_, err = tx.ExecContext(ctx, `UPDATE inventory.locations SET site_id=$2, parent_id=$3, code=$4, name_fa=$5, name_en=$6, type=$7,
		path=text2ltree($8), is_facility=$9, zone_slug=$10, class_slug=$11,
		storage_capability=$12, updated_at=now() WHERE id=$1 AND org_id=$13`, id, input.SiteID, input.ParentID, input.Code, input.NameFA, input.NameFA, input.Type, path, input.IsFacility, input.ZoneSlug, input.ClassSlug, input.StorageCapability, org)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO inventory.locations (id,site_id,parent_id,code,name_fa,name_en,type,path,is_active,is_facility,zone_slug,class_slug,storage_capability,org_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,text2ltree($8),TRUE,$9,$10,$11,$12,$13)`, id, input.SiteID, input.ParentID, input.Code, input.NameFA, input.NameFA, input.Type, path, input.IsFacility, input.ZoneSlug, input.ClassSlug, input.StorageCapability, org)
	}
	if err != nil {
		return models.Location{}, classifyDBError(err)
	}
	if existed {
		if oldPath != path {
			_, err = tx.ExecContext(ctx, `UPDATE inventory.locations SET path=text2ltree($2) || subpath(path,nlevel(text2ltree($1))), site_id=$5, updated_at=now()
			WHERE path <@ text2ltree($1) AND id <> $3 AND org_id=$4`, oldPath, path, id, org, input.SiteID)
		} else {
			_, err = tx.ExecContext(ctx, `UPDATE inventory.locations SET site_id=$4, updated_at=now()
			WHERE path <@ text2ltree($1) AND id <> $2 AND org_id=$3 AND site_id <> $4`, oldPath, id, org, input.SiteID)
		}
		if err != nil {
			return models.Location{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return models.Location{}, classifyDBError(err)
	}
	return s.getLocation(ctx, id)
}

func (s *PostgresStore) getLocation(ctx context.Context, id uuid.UUID) (models.Location, error) {
	row, err := s.queries.GetLocation(ctx, sqlcgen.GetLocationParams{ID: id, OrgID: orgArg(ctx)})
	if err != nil {
		return models.Location{}, err
	}
	return models.Location{
		ID: row.ID, SiteID: row.SiteID, ParentID: pointerUUID(row.ParentID), Code: row.Code,
		NameFA: row.NameFa, NameEN: row.NameEn, Type: row.Type, Path: row.Path,
		IsActive: row.IsActive, IsFacility: row.IsFacility, ZoneSlug: row.ZoneSlug,
		ClassSlug: row.ClassSlug, StorageCapability: pointerString(row.StorageCapability),
		Depth: int(row.Column14), CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (s *PostgresStore) DeactivateLocation(ctx context.Context, id uuid.UUID) error {
	org := orgID(ctx)
	result, err := s.db.ExecContext(ctx, `UPDATE inventory.locations SET is_active=FALSE,updated_at=now()
	WHERE id=$1 AND org_id=$2
	AND NOT EXISTS (SELECT 1 FROM inventory.locations child WHERE child.org_id=$2 AND child.parent_id=inventory.locations.id AND child.is_active)
	AND NOT EXISTS (SELECT 1 FROM inventory.stock_balances sb WHERE sb.org_id=$2 AND sb.location_id=inventory.locations.id AND sb.quantity <> 0)`, id, org)
	if err != nil {
		return classifyDBError(err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.locations WHERE id=$1 AND org_id=$2)`, id, org).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		return ErrConflict
	}
	return nil
}

func (s *PostgresStore) SetLocationActive(ctx context.Context, id uuid.UUID, active bool) error {
	if !active {
		return s.DeactivateLocation(ctx, id)
	}
	org := orgID(ctx)
	result, err := s.db.ExecContext(ctx, `UPDATE inventory.locations l SET is_active=TRUE,updated_at=now() WHERE l.id=$1 AND l.org_id=$2 AND (l.parent_id IS NULL OR EXISTS(SELECT 1 FROM inventory.locations p WHERE p.org_id=$2 AND p.id=l.parent_id AND p.is_active))`, id, org)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrConflict
	}
	return nil
}
func getCategoryParent(ctx context.Context, tx *sql.Tx, org uuid.UUID, id *uuid.UUID) (string, int, error) {
	if id == nil {
		return "", -1, nil
	}
	var path string
	var depth int
	err := tx.QueryRowContext(ctx, `SELECT path::text,depth FROM inventory.categories WHERE id=$1 AND org_id=$2 AND is_active FOR SHARE`, *id, org).Scan(&path, &depth)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, ErrNotFound
	}
	return path, depth, err
}
func getLocationParent(ctx context.Context, tx *sql.Tx, org uuid.UUID, id *uuid.UUID) (string, *uuid.UUID, int, error) {
	if id == nil {
		return "", nil, -1, nil
	}
	var path string
	var siteID uuid.UUID
	var depth int
	err := tx.QueryRowContext(ctx, `SELECT path::text,site_id,nlevel(path)-1 FROM inventory.locations WHERE id=$1 AND org_id=$2 AND is_active FOR SHARE`, *id, org).Scan(&path, &siteID, &depth)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, 0, ErrNotFound
	}
	return path, &siteID, depth, err
}
func treeRowInAnotherOrg(ctx context.Context, tx *sql.Tx, table string, id uuid.UUID, org uuid.UUID) (bool, error) {
	if table != "inventory.categories" && table != "inventory.locations" {
		return false, ErrInvalid
	}
	var exists bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM `+table+` WHERE id=$1 AND org_id<>$2)`, id, org).Scan(&exists)
	return exists, err
}

func currentTreePath(ctx context.Context, tx *sql.Tx, org uuid.UUID, table string, id uuid.UUID) (string, bool, error) {
	if table != "inventory.categories" && table != "inventory.locations" {
		return "", false, ErrInvalid
	}
	var path string
	err := tx.QueryRowContext(ctx, `SELECT path::text FROM `+table+` WHERE id=$1 AND org_id=$2 FOR UPDATE`, id, org).Scan(&path)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return path, err == nil, err
}
