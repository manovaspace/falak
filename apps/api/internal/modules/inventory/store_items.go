package inventory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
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
	extras, err := encodeExtras(input.Extras)
	if err != nil {
		return models.Item{}, fmt.Errorf("%w: extras must be a JSON object", ErrInvalid)
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return models.Item{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var categoryActive bool
	if err := tx.QueryRowContext(ctx, `SELECT is_active FROM inventory.categories WHERE id=$1 AND org_id=$2 FOR SHARE`, input.CategoryID, org).Scan(&categoryActive); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Item{}, ErrNotFound
		}
		return models.Item{}, err
	}
	if !categoryActive {
		return models.Item{}, conflictError(apierr.CategoryInactive, "category is inactive")
	}
	var exists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.items WHERE id=$1 AND org_id=$2)`, id, org).Scan(&exists); err != nil {
		return models.Item{}, err
	}
	if !exists {
		var inAnotherOrg bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.items WHERE id=$1)`, id).Scan(&inAnotherOrg); err != nil {
			return models.Item{}, err
		}
		if inAnotherOrg {
			return models.Item{}, ErrNotFound
		}
	}
	color := input.Color
	if color == "" {
		color = "sage"
	}
	if exists {
		_, err = tx.ExecContext(ctx, `UPDATE inventory.items SET category_id=$2,sku=$3,name_fa=$4,name_en=$5,unit=$6,min_threshold=$7,warn_threshold=$8,storage_requirement=$9,image_slug=$10,glyph=$11,color=$12,extras=$14,updated_at=now() WHERE id=$1 AND org_id=$13`, id, input.CategoryID, input.SKU, input.NameFA, input.NameFA, input.Unit, input.MinThreshold, input.WarnThreshold, input.StorageRequirement, input.ImageSlug, input.Glyph, color, org, extras)
	} else {
		if err := s.admitActiveItemTx(ctx, tx, org); err != nil {
			return models.Item{}, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO inventory.items(id,category_id,sku,name_fa,name_en,unit,min_threshold,warn_threshold,storage_requirement,image_slug,glyph,color,is_active,org_id,extras) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,TRUE,$13,$14)`, id, input.CategoryID, input.SKU, input.NameFA, input.NameFA, input.Unit, input.MinThreshold, input.WarnThreshold, input.StorageRequirement, input.ImageSlug, input.Glyph, color, org, extras)
		if err == nil {
			payload := metering.ItemsActivePayload{
				OrgID:  org.String(),
				ItemID: id.String(),
				Delta:  1,
			}
			err = metering.RecordUsageTx(ctx, tx, org, metering.MeterActiveItems, 1, uuid.NewString(), metering.SubjectItemsActive, payload)
		}
	}
	if err != nil {
		return models.Item{}, classifyDBError(err)
	}
	if err := tx.Commit(); err != nil {
		return models.Item{}, err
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
	extras, err := decodeExtras(row.Extras)
	if err != nil {
		return models.Item{}, err
	}
	return models.Item{
		ID: row.ID, CategoryID: row.CategoryID, CategorySlug: row.Slug, SKU: row.Sku,
		NameFA: row.NameFa, NameEN: row.NameEn, Unit: row.Unit,
		MinThreshold: minThreshold, WarnThreshold: warnThreshold, TargetStock: targetStock,
		StorageRequirement: row.StorageRequirement, ImageSlug: pointerString(row.ImageSlug),
		Glyph: row.Glyph.String, Color: row.Color.String, Extras: extras, IsActive: row.IsActive,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

// GetItemByID is the ADR-052 item port adapter. An item from another
// organization reads as not found, exactly like the catalog itself.
func (s *PostgresStore) GetItemByID(ctx context.Context, id uuid.UUID) (*models.Item, error) {
	item, err := s.getItem(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func encodeExtras(extras map[string]any) (json.RawMessage, error) {
	if extras == nil {
		return json.RawMessage(`{}`), nil
	}
	encoded, err := json.Marshal(extras)
	if err != nil {
		return nil, err
	}
	return encoded, nil
}

func decodeExtras(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	var extras map[string]any
	if err := json.Unmarshal(raw, &extras); err != nil {
		return nil, fmt.Errorf("decode item extras: %w", err)
	}
	if extras == nil {
		extras = map[string]any{}
	}
	return extras, nil
}

func (s *PostgresStore) DeactivateItem(ctx context.Context, id uuid.UUID) error {
	return s.SetItemActive(ctx, id, false)
}

func (s *PostgresStore) SetItemActive(ctx context.Context, id uuid.UUID, active bool) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if !active {
		var currentActive bool
		err := tx.QueryRowContext(ctx, `SELECT is_active FROM inventory.items WHERE id=$1 AND org_id=$2 FOR UPDATE`, id, org).Scan(&currentActive)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if currentActive {
			var hasBalance bool
			err = tx.QueryRowContext(ctx, `
				SELECT EXISTS(
					SELECT 1 FROM inventory.stock_balances sb
					WHERE sb.org_id = $1 AND sb.item_id = $2 AND sb.quantity <> 0
				)`, org, id).Scan(&hasBalance)
			if err != nil {
				return err
			}
			if hasBalance {
				return ErrConflict
			}

			if _, err := tx.ExecContext(ctx, `UPDATE inventory.items SET is_active=FALSE,updated_at=now() WHERE id=$1 AND org_id=$2`, id, org); err != nil {
				return err
			}
			payload := metering.ItemsActivePayload{
				OrgID:  org.String(),
				ItemID: id.String(),
				Delta:  -1,
			}
			if err := metering.RecordUsageTx(ctx, tx, org, metering.MeterActiveItems, -1, uuid.NewString(), metering.SubjectItemsActive, payload); err != nil {
				return err
			}
		}
		return tx.Commit()
	}

	var currentActive bool
	var categoryID uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT is_active, category_id FROM inventory.items WHERE id=$1 AND org_id=$2 FOR UPDATE`, id, org).Scan(&currentActive, &categoryID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrConflict
	}
	if err != nil {
		return err
	}

	var categoryActive bool
	if err := tx.QueryRowContext(ctx, `SELECT is_active FROM inventory.categories WHERE id=$1 AND org_id=$2`, categoryID, org).Scan(&categoryActive); err != nil || !categoryActive {
		return ErrConflict
	}

	if !currentActive {
		if err := s.admitActiveItemTx(ctx, tx, org); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE inventory.items SET is_active=TRUE,updated_at=now() WHERE id=$1 AND org_id=$2`, id, org); err != nil {
			return err
		}
		payload := metering.ItemsActivePayload{
			OrgID:  org.String(),
			ItemID: id.String(),
			Delta:  1,
		}
		if err := metering.RecordUsageTx(ctx, tx, org, metering.MeterActiveItems, 1, uuid.NewString(), metering.SubjectItemsActive, payload); err != nil {
			return err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `UPDATE inventory.items SET updated_at=now() WHERE id=$1 AND org_id=$2`, id, org); err != nil {
			return err
		}
	}

	return tx.Commit()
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
