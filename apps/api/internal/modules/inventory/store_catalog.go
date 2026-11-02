package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/models"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
)

func (s *PostgresStore) SaveCategory(ctx context.Context, id uuid.UUID, input models.CategoryInput) (models.Category, error) {
	input.Slug = strings.TrimSpace(strings.ToLower(input.Slug))
	input.NameFA = strings.TrimSpace(input.NameFA)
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

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return models.Category{}, err
	}
	defer func() { _ = tx.Rollback() }()
	parentPath, parentDepth, err := getCategoryParent(ctx, tx, input.ParentID)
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
	oldPath, existed, err := currentTreePath(ctx, tx, "inventory.categories", id)
	if err != nil {
		return models.Category{}, err
	}
	oldDepth := 0
	if existed {
		if err := tx.QueryRowContext(ctx, `SELECT depth FROM inventory.categories WHERE id=$1`, id).Scan(&oldDepth); err != nil {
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
			UPDATE inventory.categories SET parent_id=$2, slug=$3, name_fa=$4, name_en=$5,
			icon=$6, sort_order=$7, path=text2ltree($8), depth=$9
			WHERE id=$1`, id, input.ParentID, input.Slug, input.NameFA, input.NameFA, input.Icon, input.SortOrder, path, depth)
	} else {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO inventory.categories (id,parent_id,slug,name_fa,name_en,icon,sort_order,path,depth,is_active)
			VALUES ($1,$2,$3,$4,$5,$6,$7,text2ltree($8),$9,TRUE)`, id, input.ParentID, input.Slug, input.NameFA, input.NameFA, input.Icon, input.SortOrder, path, depth)
	}
	if err != nil {
		return models.Category{}, classifyDBError(err)
	}
	if existed && oldPath != path {
		_, err = tx.ExecContext(ctx, `
			UPDATE inventory.categories SET path=text2ltree($2) || subpath(path,nlevel(text2ltree($1))),
			depth=depth + $3
			WHERE path <@ text2ltree($1) AND id <> $4`, oldPath, path, depth-oldDepth, id)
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
	row, err := s.queries.GetCategory(ctx, id)
	if err != nil {
		return models.Category{}, err
	}
	return models.Category{
		ID: row.ID, ParentID: pointerUUID(row.ParentID), Slug: row.Slug,
		NameFA: row.NameFa, NameEN: row.NameEn, Icon: row.Icon, SortOrder: int(row.SortOrder),
		Path: row.Path, Depth: int(row.Depth), IsActive: row.IsActive, CreatedAt: row.CreatedAt,
	}, nil
}

func (s *PostgresStore) DeactivateCategory(ctx context.Context, id uuid.UUID) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE inventory.categories SET is_active=FALSE
		WHERE id=$1 AND NOT EXISTS (SELECT 1 FROM inventory.categories child WHERE child.parent_id=inventory.categories.id AND child.is_active)
		AND NOT EXISTS (SELECT 1 FROM inventory.items WHERE category_id=inventory.categories.id AND is_active)`, id)
	if err != nil {
		return classifyDBError(err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.categories WHERE id=$1)`, id).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		return ErrConflict
	}
	return nil
}

func (s *PostgresStore) SetCategoryActive(ctx context.Context, id uuid.UUID, active bool) error {
	if !active {
		return s.DeactivateCategory(ctx, id)
	}
	result, err := s.db.ExecContext(ctx, `UPDATE inventory.categories c SET is_active=TRUE WHERE c.id=$1 AND (c.parent_id IS NULL OR EXISTS(SELECT 1 FROM inventory.categories p WHERE p.id=c.parent_id AND p.is_active))`, id)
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
	if input.Code == "" || len(input.Code) > 30 || input.NameFA == "" || input.Type == "" {
		return models.Location{}, fmt.Errorf("%w: location fields are required", ErrInvalid)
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
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return models.Location{}, err
	}
	defer func() { _ = tx.Rollback() }()
	parentPath, _, err := getLocationParent(ctx, tx, input.ParentID)
	if err != nil {
		return models.Location{}, err
	}
	path := treeLabel(input.Code, "l_")
	if parentPath != "" {
		path = parentPath + "." + treeLabel(input.Code, "l_")
	}
	oldPath, existed, err := currentTreePath(ctx, tx, "inventory.locations", id)
	if err != nil {
		return models.Location{}, err
	}
	if existed && input.ParentID != nil {
		var parentIsDescendant bool
		if err := tx.QueryRowContext(ctx, `SELECT path <@ text2ltree($1) FROM inventory.locations WHERE id=$2`, oldPath, *input.ParentID).Scan(&parentIsDescendant); err != nil {
			return models.Location{}, err
		}
		if parentIsDescendant {
			return models.Location{}, fmt.Errorf("%w: location cannot be moved below itself", ErrInvalid)
		}
	}
	if existed {
		_, err = tx.ExecContext(ctx, `UPDATE inventory.locations SET parent_id=$2, code=$3, name_fa=$4, name_en=$5, type=$6,
		path=text2ltree($7), is_facility=$8, zone_slug=$9, class_slug=$10,
		storage_capability=$11, updated_at=now() WHERE id=$1`, id, input.ParentID, input.Code, input.NameFA, input.NameFA, input.Type, path, input.IsFacility, input.ZoneSlug, input.ClassSlug, input.StorageCapability)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO inventory.locations (id,parent_id,code,name_fa,name_en,type,path,is_active,is_facility,zone_slug,class_slug,storage_capability)
		VALUES ($1,$2,$3,$4,$5,$6,text2ltree($7),TRUE,$8,$9,$10,$11)`, id, input.ParentID, input.Code, input.NameFA, input.NameFA, input.Type, path, input.IsFacility, input.ZoneSlug, input.ClassSlug, input.StorageCapability)
	}
	if err != nil {
		return models.Location{}, classifyDBError(err)
	}
	if existed && oldPath != path {
		_, err = tx.ExecContext(ctx, `UPDATE inventory.locations SET path=text2ltree($2) || subpath(path,nlevel(text2ltree($1))), updated_at=now()
		WHERE path <@ text2ltree($1) AND id <> $3`, oldPath, path, id)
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
	row, err := s.queries.GetLocation(ctx, id)
	if err != nil {
		return models.Location{}, err
	}
	return models.Location{
		ID: row.ID, ParentID: pointerUUID(row.ParentID), Code: row.Code,
		NameFA: row.NameFa, NameEN: row.NameEn, Type: row.Type, Path: row.Path,
		IsActive: row.IsActive, IsFacility: row.IsFacility, ZoneSlug: row.ZoneSlug,
		ClassSlug: row.ClassSlug, StorageCapability: pointerString(row.StorageCapability),
		Depth: int(row.Column13), CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (s *PostgresStore) DeactivateLocation(ctx context.Context, id uuid.UUID) error {
	result, err := s.db.ExecContext(ctx, `UPDATE inventory.locations SET is_active=FALSE,updated_at=now()
	WHERE id=$1 AND NOT EXISTS (SELECT 1 FROM inventory.locations child WHERE child.parent_id=inventory.locations.id AND child.is_active)
	AND NOT EXISTS (SELECT 1 FROM inventory.stock_movements sm WHERE sm.location_id=inventory.locations.id AND (
	  SELECT COALESCE(SUM(x.quantity),0) FROM inventory.stock_movements x WHERE x.item_id=sm.item_id AND x.location_id=inventory.locations.id
	) <> 0)`, id)
	if err != nil {
		return classifyDBError(err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.locations WHERE id=$1)`, id).Scan(&exists); err != nil {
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
	result, err := s.db.ExecContext(ctx, `UPDATE inventory.locations l SET is_active=TRUE,updated_at=now() WHERE l.id=$1 AND (l.parent_id IS NULL OR EXISTS(SELECT 1 FROM inventory.locations p WHERE p.id=l.parent_id AND p.is_active))`, id)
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
func getCategoryParent(ctx context.Context, tx *sql.Tx, id *uuid.UUID) (string, int, error) {
	if id == nil {
		return "", -1, nil
	}
	var path string
	var depth int
	err := tx.QueryRowContext(ctx, `SELECT path::text,depth FROM inventory.categories WHERE id=$1 AND is_active FOR SHARE`, *id).Scan(&path, &depth)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, ErrNotFound
	}
	return path, depth, err
}
func getLocationParent(ctx context.Context, tx *sql.Tx, id *uuid.UUID) (string, int, error) {
	if id == nil {
		return "", -1, nil
	}
	var path string
	var depth int
	err := tx.QueryRowContext(ctx, `SELECT path::text,nlevel(path)-1 FROM inventory.locations WHERE id=$1 AND is_active FOR SHARE`, *id).Scan(&path, &depth)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, ErrNotFound
	}
	return path, depth, err
}
func currentTreePath(ctx context.Context, tx *sql.Tx, table string, id uuid.UUID) (string, bool, error) {
	if table != "inventory.categories" && table != "inventory.locations" {
		return "", false, ErrInvalid
	}
	var path string
	err := tx.QueryRowContext(ctx, `SELECT path::text FROM `+table+` WHERE id=$1 FOR UPDATE`, id).Scan(&path)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return path, err == nil, err
}
