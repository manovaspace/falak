package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/models"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
)

func (s *PostgresStore) SaveItem(ctx context.Context, id uuid.UUID, input models.ItemInput) (models.Item, error) {
	input.SKU = strings.TrimSpace(strings.ToUpper(input.SKU))
	input.NameFA = strings.TrimSpace(input.NameFA)
	input.Unit = strings.TrimSpace(strings.ToLower(input.Unit))
	input.StorageRequirement = strings.TrimSpace(strings.ToLower(input.StorageRequirement))
	if input.CategoryID == uuid.Nil || input.SKU == "" || len(input.SKU) > 30 || input.NameFA == "" || !validUnits[input.Unit] || input.MinThreshold < 0 || !validScale(input.MinThreshold) || input.WarnThreshold != nil && (*input.WarnThreshold < input.MinThreshold || !validScale(*input.WarnThreshold)) || input.ImageSlug != nil && len(*input.ImageSlug) > 100 {
		return models.Item{}, fmt.Errorf("%w: item fields are invalid", ErrInvalid)
	}
	if input.StorageRequirement != "ambient" && input.StorageRequirement != "fridge" && input.StorageRequirement != "icebox" {
		return models.Item{}, fmt.Errorf("%w: unsupported storage requirement", ErrInvalid)
	}
	if id == uuid.Nil {
		id = newID()
	}
	org := orgID(ctx)
	var categoryActive bool
	if err := s.db.QueryRowContext(ctx, `SELECT is_active FROM inventory.categories WHERE id=$1 AND org_id=$2 FOR SHARE`, input.CategoryID, org).Scan(&categoryActive); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Item{}, ErrNotFound
		}
		return models.Item{}, err
	}
	if !categoryActive {
		return models.Item{}, fmt.Errorf("%w: category is inactive", ErrConflict)
	}
	var exists bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.items WHERE id=$1 AND org_id=$2)`, id, org).Scan(&exists); err != nil {
		return models.Item{}, err
	}
	if !exists {
		var inAnotherOrg bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.items WHERE id=$1)`, id).Scan(&inAnotherOrg); err != nil {
			return models.Item{}, err
		}
		if inAnotherOrg {
			return models.Item{}, ErrNotFound
		}
	}
	var err error
	color := input.Color
	if color == "" {
		color = "sage"
	}
	if exists {
		_, err = s.db.ExecContext(ctx, `UPDATE inventory.items SET category_id=$2,sku=$3,name_fa=$4,name_en=$5,unit=$6,min_threshold=$7,warn_threshold=$8,storage_requirement=$9,image_slug=$10,glyph=$11,color=$12,updated_at=now() WHERE id=$1 AND org_id=$13`, id, input.CategoryID, input.SKU, input.NameFA, input.NameFA, input.Unit, input.MinThreshold, input.WarnThreshold, input.StorageRequirement, input.ImageSlug, input.Glyph, color, org)
	} else {
		_, err = s.db.ExecContext(ctx, `INSERT INTO inventory.items(id,category_id,sku,name_fa,name_en,unit,min_threshold,warn_threshold,storage_requirement,image_slug,glyph,color,is_active,org_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,TRUE,$13)`, id, input.CategoryID, input.SKU, input.NameFA, input.NameFA, input.Unit, input.MinThreshold, input.WarnThreshold, input.StorageRequirement, input.ImageSlug, input.Glyph, color, org)
	}
	if err != nil {
		return models.Item{}, classifyDBError(err)
	}
	return s.getItem(ctx, id)
}

func (s *PostgresStore) getItem(ctx context.Context, id uuid.UUID) (models.Item, error) {
	row, err := s.queries.GetItem(ctx, sqlcgen.GetItemParams{ID: id, OrgID: orgArg(ctx)})
	if err != nil {
		return models.Item{}, err
	}
	minThreshold, err := parseNumeric(row.MinThreshold)
	if err != nil {
		return models.Item{}, err
	}
	targetStock, err := parseNumeric(row.TargetStock)
	if err != nil {
		return models.Item{}, err
	}
	warnThreshold, err := parseNullableNumeric(row.WarnThreshold)
	if err != nil {
		return models.Item{}, err
	}
	return models.Item{
		ID: row.ID, CategoryID: row.CategoryID, CategorySlug: row.Slug, SKU: row.Sku,
		NameFA: row.NameFa, NameEN: row.NameEn, Unit: row.Unit,
		MinThreshold: minThreshold, WarnThreshold: warnThreshold, TargetStock: targetStock,
		StorageRequirement: row.StorageRequirement, ImageSlug: pointerString(row.ImageSlug),
		Glyph: row.Glyph.String, Color: row.Color.String, IsActive: row.IsActive,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (s *PostgresStore) DeactivateItem(ctx context.Context, id uuid.UUID) error {
	result, err := s.db.ExecContext(ctx, `UPDATE inventory.items SET is_active=FALSE,updated_at=now() WHERE id=$1 AND org_id=$2`, id, orgID(ctx))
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

func (s *PostgresStore) SetItemActive(ctx context.Context, id uuid.UUID, active bool) error {
	if !active {
		return s.DeactivateItem(ctx, id)
	}
	org := orgID(ctx)
	result, err := s.db.ExecContext(ctx, `UPDATE inventory.items i SET is_active=TRUE,updated_at=now() WHERE i.id=$1 AND i.org_id=$2 AND EXISTS(SELECT 1 FROM inventory.categories c WHERE c.org_id=$2 AND c.id=i.category_id AND c.is_active)`, id, org)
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

func (s *PostgresStore) SaveLocationSettings(ctx context.Context, itemID, locationID uuid.UUID, input models.ItemLocationSettingsInput) (models.ItemLocationSettings, error) {
	if input.MinThreshold < 0 || !validScale(input.MinThreshold) || input.WarnThreshold != nil && (*input.WarnThreshold < input.MinThreshold || !validScale(*input.WarnThreshold)) {
		return models.ItemLocationSettings{}, fmt.Errorf("%w: thresholds are invalid", ErrInvalid)
	}
	org := orgID(ctx)
	var itemActive, locationActive bool
	err := s.db.QueryRowContext(ctx, `SELECT i.is_active,l.is_active FROM inventory.items i CROSS JOIN inventory.locations l WHERE i.org_id=$3 AND l.org_id=$3 AND i.id=$1 AND l.id=$2`, itemID, locationID, org).Scan(&itemActive, &locationActive)
	if errors.Is(err, sql.ErrNoRows) {
		return models.ItemLocationSettings{}, ErrNotFound
	}
	if err != nil {
		return models.ItemLocationSettings{}, err
	}
	if !itemActive || !locationActive {
		return models.ItemLocationSettings{}, ErrConflict
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO inventory.item_location_settings(id,item_id,location_id,min_threshold,warn_threshold,org_id) VALUES($1,$2,$3,$4,$5,$6)
	ON CONFLICT(org_id,item_id,location_id) DO UPDATE SET min_threshold=EXCLUDED.min_threshold,warn_threshold=EXCLUDED.warn_threshold,updated_at=now()`, newID(), itemID, locationID, input.MinThreshold, input.WarnThreshold, org)
	if err != nil {
		return models.ItemLocationSettings{}, err
	}
	var result models.ItemLocationSettings
	err = s.db.QueryRowContext(ctx, `SELECT id,item_id,location_id,min_threshold,warn_threshold,target_stock,created_at,updated_at FROM inventory.item_location_settings WHERE org_id=$3 AND item_id=$1 AND location_id=$2`, itemID, locationID, org).Scan(&result.ID, &result.ItemID, &result.LocationID, &result.MinThreshold, &result.WarnThreshold, &result.TargetStock, &result.CreatedAt, &result.UpdatedAt)
	return result, err
}
