package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/models"
)

var locationCodePattern = regexp.MustCompile(`[^a-z0-9_]`)
var classZones = map[string]string{
	"perishable": "inventory_storage", "non_perishable": "inventory_storage", "controlled_access": "inventory_storage",
	"cold_line": "active_service", "hot_line": "active_service", "foh_station": "active_service",
	"chemical_hazardous": "operational_utility", "packaging_paper": "operational_utility", "hardware_ffe": "operational_utility",
}
var validUnits = map[string]bool{"each": true, "g": true, "kg": true, "ml": true, "l": true, "box": true, "pack": true, "portion": true}

func (s *Store) SaveCategory(ctx context.Context, id uuid.UUID, input models.CategoryInput) (models.Category, error) {
	input.Slug = strings.TrimSpace(strings.ToLower(input.Slug))
	input.NameFA = strings.TrimSpace(input.NameFA)
	input.NameEN = strings.TrimSpace(input.NameEN)
	input.Icon = strings.TrimSpace(input.Icon)
	if input.Slug == "" || len(input.Slug) > 50 || input.NameFA == "" || input.NameEN == "" || input.SortOrder < 0 {
		return models.Category{}, fmt.Errorf("%w: category fields are required", ErrInvalid)
	}
	if input.Icon == "" {
		input.Icon = "package"
	}
	if id == uuid.Nil {
		id = newID()
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Category{}, err
	}
	defer tx.Rollback()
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
	oldPath, existed, err := currentTreePath(ctx, tx, "categories", id)
	if err != nil {
		return models.Category{}, err
	}
	oldDepth := 0
	if existed {
		if err := tx.QueryRowContext(ctx, `SELECT depth FROM categories WHERE id=$1`, id).Scan(&oldDepth); err != nil {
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
			UPDATE categories SET parent_id=$2, slug=$3, name_fa=$4, name_en=$5,
			icon=$6, sort_order=$7, path=text2ltree($8), depth=$9
			WHERE id=$1`, id, input.ParentID, input.Slug, input.NameFA, input.NameEN, input.Icon, input.SortOrder, path, depth)
	} else {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO categories (id,parent_id,slug,name_fa,name_en,icon,sort_order,path,depth,is_active)
			VALUES ($1,$2,$3,$4,$5,$6,$7,text2ltree($8),$9,TRUE)`, id, input.ParentID, input.Slug, input.NameFA, input.NameEN, input.Icon, input.SortOrder, path, depth)
	}
	if err != nil {
		return models.Category{}, classifyDBError(err)
	}
	if existed && oldPath != path {
		_, err = tx.ExecContext(ctx, `
			UPDATE categories SET path=text2ltree($2) || subpath(path,nlevel(text2ltree($1))),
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

func (s *Store) getCategory(ctx context.Context, id uuid.UUID) (models.Category, error) {
	var item models.Category
	err := s.db.QueryRowContext(ctx, `
		SELECT id,parent_id,slug,name_fa,name_en,icon,sort_order,path::text,depth,is_active,created_at
		FROM categories WHERE id=$1`, id).Scan(&item.ID, &item.ParentID, &item.Slug, &item.NameFA, &item.NameEN, &item.Icon, &item.SortOrder, &item.Path, &item.Depth, &item.IsActive, &item.CreatedAt)
	return item, err
}

func (s *Store) DeactivateCategory(ctx context.Context, id uuid.UUID) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE categories SET is_active=FALSE
		WHERE id=$1 AND NOT EXISTS (SELECT 1 FROM categories child WHERE child.parent_id=categories.id AND child.is_active)
		AND NOT EXISTS (SELECT 1 FROM items WHERE category_id=categories.id AND is_active)`, id)
	if err != nil {
		return classifyDBError(err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM categories WHERE id=$1)`, id).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		return ErrConflict
	}
	return nil
}

func (s *Store) SetCategoryActive(ctx context.Context, id uuid.UUID, active bool) error {
	if !active {
		return s.DeactivateCategory(ctx, id)
	}
	result, err := s.db.ExecContext(ctx, `UPDATE categories c SET is_active=TRUE WHERE c.id=$1 AND (c.parent_id IS NULL OR EXISTS(SELECT 1 FROM categories p WHERE p.id=c.parent_id AND p.is_active))`, id)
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

func (s *Store) SaveLocation(ctx context.Context, id uuid.UUID, input models.LocationInput) (models.Location, error) {
	input.Code = strings.TrimSpace(strings.ToUpper(input.Code))
	input.NameFA = strings.TrimSpace(input.NameFA)
	input.NameEN = strings.TrimSpace(input.NameEN)
	input.Type = strings.TrimSpace(strings.ToUpper(input.Type))
	input.ZoneSlug = strings.TrimSpace(input.ZoneSlug)
	input.ClassSlug = strings.TrimSpace(input.ClassSlug)
	if input.Code == "" || len(input.Code) > 30 || input.NameFA == "" || input.NameEN == "" || input.Type == "" {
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
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Location{}, err
	}
	defer tx.Rollback()
	parentPath, _, err := getLocationParent(ctx, tx, input.ParentID)
	if err != nil {
		return models.Location{}, err
	}
	path := treeLabel(input.Code, "l_")
	if parentPath != "" {
		path = parentPath + "." + treeLabel(input.Code, "l_")
	}
	oldPath, existed, err := currentTreePath(ctx, tx, "locations", id)
	if err != nil {
		return models.Location{}, err
	}
	if existed && input.ParentID != nil {
		var parentIsDescendant bool
		if err := tx.QueryRowContext(ctx, `SELECT path <@ text2ltree($1) FROM locations WHERE id=$2`, oldPath, *input.ParentID).Scan(&parentIsDescendant); err != nil {
			return models.Location{}, err
		}
		if parentIsDescendant {
			return models.Location{}, fmt.Errorf("%w: location cannot be moved below itself", ErrInvalid)
		}
	}
	if existed {
		_, err = tx.ExecContext(ctx, `UPDATE locations SET parent_id=$2, code=$3, name_fa=$4, name_en=$5, type=$6,
		path=text2ltree($7), is_facility=$8, zone_slug=$9, class_slug=$10,
		storage_capability=$11, updated_at=now() WHERE id=$1`, id, input.ParentID, input.Code, input.NameFA, input.NameEN, input.Type, path, input.IsFacility, input.ZoneSlug, input.ClassSlug, input.StorageCapability)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO locations (id,parent_id,code,name_fa,name_en,type,path,is_active,is_facility,zone_slug,class_slug,storage_capability)
		VALUES ($1,$2,$3,$4,$5,$6,text2ltree($7),TRUE,$8,$9,$10,$11)`, id, input.ParentID, input.Code, input.NameFA, input.NameEN, input.Type, path, input.IsFacility, input.ZoneSlug, input.ClassSlug, input.StorageCapability)
	}
	if err != nil {
		return models.Location{}, classifyDBError(err)
	}
	if existed && oldPath != path {
		_, err = tx.ExecContext(ctx, `UPDATE locations SET path=text2ltree($2) || subpath(path,nlevel(text2ltree($1))), updated_at=now()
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

func (s *Store) getLocation(ctx context.Context, id uuid.UUID) (models.Location, error) {
	var item models.Location
	err := s.db.QueryRowContext(ctx, `SELECT id,parent_id,code,name_fa,name_en,type,path::text,is_active,is_facility,zone_slug,class_slug,storage_capability,nlevel(path)-1,created_at,updated_at FROM locations WHERE id=$1`, id).Scan(&item.ID, &item.ParentID, &item.Code, &item.NameFA, &item.NameEN, &item.Type, &item.Path, &item.IsActive, &item.IsFacility, &item.ZoneSlug, &item.ClassSlug, &item.StorageCapability, &item.Depth, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func (s *Store) DeactivateLocation(ctx context.Context, id uuid.UUID) error {
	result, err := s.db.ExecContext(ctx, `UPDATE locations SET is_active=FALSE,updated_at=now()
	WHERE id=$1 AND NOT EXISTS (SELECT 1 FROM locations child WHERE child.parent_id=locations.id AND child.is_active)
	AND NOT EXISTS (SELECT 1 FROM stock_movements sm WHERE sm.location_id=locations.id AND (
	  SELECT COALESCE(SUM(x.quantity),0) FROM stock_movements x WHERE x.item_id=sm.item_id AND x.location_id=locations.id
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
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM locations WHERE id=$1)`, id).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		return ErrConflict
	}
	return nil
}

func (s *Store) SetLocationActive(ctx context.Context, id uuid.UUID, active bool) error {
	if !active {
		return s.DeactivateLocation(ctx, id)
	}
	result, err := s.db.ExecContext(ctx, `UPDATE locations l SET is_active=TRUE,updated_at=now() WHERE l.id=$1 AND (l.parent_id IS NULL OR EXISTS(SELECT 1 FROM locations p WHERE p.id=l.parent_id AND p.is_active))`, id)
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

func (s *Store) SaveItem(ctx context.Context, id uuid.UUID, input models.ItemInput) (models.Item, error) {
	input.SKU = strings.TrimSpace(strings.ToUpper(input.SKU))
	input.NameFA = strings.TrimSpace(input.NameFA)
	input.NameEN = strings.TrimSpace(input.NameEN)
	input.Unit = strings.TrimSpace(strings.ToLower(input.Unit))
	input.StorageRequirement = strings.TrimSpace(strings.ToLower(input.StorageRequirement))
	if input.CategoryID == uuid.Nil || input.SKU == "" || len(input.SKU) > 30 || input.NameFA == "" || input.NameEN == "" || !validUnits[input.Unit] || input.MinThreshold < 0 || !validScale(input.MinThreshold) || input.WarnThreshold != nil && (*input.WarnThreshold < input.MinThreshold || !validScale(*input.WarnThreshold)) || input.ImageSlug != nil && len(*input.ImageSlug) > 100 {
		return models.Item{}, fmt.Errorf("%w: item fields are invalid", ErrInvalid)
	}
	if input.StorageRequirement != "ambient" && input.StorageRequirement != "fridge" && input.StorageRequirement != "icebox" {
		return models.Item{}, fmt.Errorf("%w: unsupported storage requirement", ErrInvalid)
	}
	if id == uuid.Nil {
		id = newID()
	}
	var categoryActive bool
	if err := s.db.QueryRowContext(ctx, `SELECT is_active FROM categories WHERE id=$1 FOR SHARE`, input.CategoryID).Scan(&categoryActive); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Item{}, ErrNotFound
		}
		return models.Item{}, err
	}
	if !categoryActive {
		return models.Item{}, fmt.Errorf("%w: category is inactive", ErrConflict)
	}
	var exists bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM items WHERE id=$1)`, id).Scan(&exists); err != nil {
		return models.Item{}, err
	}
	var err error
	color := input.Color
	if color == "" {
		color = "sage"
	}
	if exists {
		_, err = s.db.ExecContext(ctx, `UPDATE items SET category_id=$2,sku=$3,name_fa=$4,name_en=$5,unit=$6,min_threshold=$7,warn_threshold=$8,storage_requirement=$9,image_slug=$10,glyph=$11,color=$12,updated_at=now() WHERE id=$1`, id, input.CategoryID, input.SKU, input.NameFA, input.NameEN, input.Unit, input.MinThreshold, input.WarnThreshold, input.StorageRequirement, input.ImageSlug, input.Glyph, color)
	} else {
		_, err = s.db.ExecContext(ctx, `INSERT INTO items(id,category_id,sku,name_fa,name_en,unit,min_threshold,warn_threshold,storage_requirement,image_slug,glyph,color,is_active) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,TRUE)`, id, input.CategoryID, input.SKU, input.NameFA, input.NameEN, input.Unit, input.MinThreshold, input.WarnThreshold, input.StorageRequirement, input.ImageSlug, input.Glyph, color)
	}
	if err != nil {
		return models.Item{}, classifyDBError(err)
	}
	return s.getItem(ctx, id)
}

func (s *Store) getItem(ctx context.Context, id uuid.UUID) (models.Item, error) {
	var item models.Item
	err := s.db.QueryRowContext(ctx, `SELECT i.id,i.category_id,c.slug,i.sku,i.name_fa,i.name_en,i.unit,i.min_threshold,i.warn_threshold,i.target_stock,i.storage_requirement,i.image_slug,i.glyph,i.color,i.is_active,i.created_at,i.updated_at FROM items i JOIN categories c ON c.id=i.category_id WHERE i.id=$1`, id).Scan(&item.ID, &item.CategoryID, &item.CategorySlug, &item.SKU, &item.NameFA, &item.NameEN, &item.Unit, &item.MinThreshold, &item.WarnThreshold, &item.TargetStock, &item.StorageRequirement, &item.ImageSlug, &item.Glyph, &item.Color, &item.IsActive, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func (s *Store) DeactivateItem(ctx context.Context, id uuid.UUID) error {
	result, err := s.db.ExecContext(ctx, `UPDATE items SET is_active=FALSE,updated_at=now() WHERE id=$1`, id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) SetItemActive(ctx context.Context, id uuid.UUID, active bool) error {
	if !active {
		return s.DeactivateItem(ctx, id)
	}
	result, err := s.db.ExecContext(ctx, `UPDATE items i SET is_active=TRUE,updated_at=now() WHERE i.id=$1 AND EXISTS(SELECT 1 FROM categories c WHERE c.id=i.category_id AND c.is_active)`, id)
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

func (s *Store) SaveLocationSettings(ctx context.Context, itemID, locationID uuid.UUID, input models.ItemLocationSettingsInput) (models.ItemLocationSettings, error) {
	if input.MinThreshold < 0 || !validScale(input.MinThreshold) || input.WarnThreshold != nil && (*input.WarnThreshold < input.MinThreshold || !validScale(*input.WarnThreshold)) {
		return models.ItemLocationSettings{}, fmt.Errorf("%w: thresholds are invalid", ErrInvalid)
	}
	var itemActive, locationActive bool
	err := s.db.QueryRowContext(ctx, `SELECT i.is_active,l.is_active FROM items i CROSS JOIN locations l WHERE i.id=$1 AND l.id=$2`, itemID, locationID).Scan(&itemActive, &locationActive)
	if errors.Is(err, sql.ErrNoRows) {
		return models.ItemLocationSettings{}, ErrNotFound
	}
	if err != nil {
		return models.ItemLocationSettings{}, err
	}
	if !itemActive || !locationActive {
		return models.ItemLocationSettings{}, ErrConflict
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO item_location_settings(id,item_id,location_id,min_threshold,warn_threshold) VALUES($1,$2,$3,$4,$5)
	ON CONFLICT(item_id,location_id) DO UPDATE SET min_threshold=EXCLUDED.min_threshold,warn_threshold=EXCLUDED.warn_threshold,updated_at=now()`, newID(), itemID, locationID, input.MinThreshold, input.WarnThreshold)
	if err != nil {
		return models.ItemLocationSettings{}, err
	}
	var result models.ItemLocationSettings
	err = s.db.QueryRowContext(ctx, `SELECT id,item_id,location_id,min_threshold,warn_threshold,target_stock,created_at,updated_at FROM item_location_settings WHERE item_id=$1 AND location_id=$2`, itemID, locationID).Scan(&result.ID, &result.ItemID, &result.LocationID, &result.MinThreshold, &result.WarnThreshold, &result.TargetStock, &result.CreatedAt, &result.UpdatedAt)
	return result, err
}

func getCategoryParent(ctx context.Context, tx *sql.Tx, id *uuid.UUID) (string, int, error) {
	if id == nil {
		return "", -1, nil
	}
	var path string
	var depth int
	err := tx.QueryRowContext(ctx, `SELECT path::text,depth FROM categories WHERE id=$1 AND is_active FOR SHARE`, *id).Scan(&path, &depth)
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
	err := tx.QueryRowContext(ctx, `SELECT path::text,nlevel(path)-1 FROM locations WHERE id=$1 AND is_active FOR SHARE`, *id).Scan(&path, &depth)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, ErrNotFound
	}
	return path, depth, err
}
func currentTreePath(ctx context.Context, tx *sql.Tx, table string, id uuid.UUID) (string, bool, error) {
	if table != "categories" && table != "locations" {
		return "", false, ErrInvalid
	}
	var path string
	err := tx.QueryRowContext(ctx, `SELECT path::text FROM `+table+` WHERE id=$1 FOR UPDATE`, id).Scan(&path)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return path, err == nil, err
}
func treeLabel(value, prefix string) string {
	label := locationCodePattern.ReplaceAllString(strings.ToLower(strings.TrimSpace(value)), "_")
	label = strings.Trim(label, "_")
	if label == "" || label[0] < 'a' || label[0] > 'z' {
		label = prefix + label
	}
	return label
}
func classifyDBError(err error) error {
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "duplicate key") || strings.Contains(message, "unique constraint") {
		return fmt.Errorf("%w: duplicate code or slug", ErrConflict)
	}
	if strings.Contains(message, "foreign key constraint") {
		return fmt.Errorf("%w: referenced entity is missing or in use", ErrConflict)
	}
	return err
}

var _ = sql.ErrNoRows
