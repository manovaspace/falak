package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/models"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/pagination"
)

type ReasonFilters struct {
	Q        string
	Type     string
	IsActive *bool
}

func (s *Store) GetReasons(ctx context.Context, page pagination.Params, filter ReasonFilters) (pagination.Result[models.Reason], error) {
	const source = ` FROM reasons
		WHERE ($1::text = '' OR name_fa ILIKE $1 OR name_en ILIKE $1 OR slug ILIKE $1)
		AND ($2::text = '' OR type=$2)
		AND ($3::boolean IS NULL OR is_active=$3)`
	rows, total, err := s.pageRows(ctx, page, `
		SELECT id, slug, name_fa, name_en, type, is_other, is_active, created_at`,
		source, ` ORDER BY type, name_en, id`, searchPattern(filter.Q), filter.Type, filter.IsActive)
	if err != nil {
		return pagination.Result[models.Reason]{}, err
	}
	defer rows.Close()
	list := make([]models.Reason, 0)
	for rows.Next() {
		var r models.Reason
		if err := rows.Scan(&r.ID, &r.Slug, &r.NameFa, &r.NameEn, &r.Type, &r.IsOther, &r.IsActive, &r.CreatedAt); err != nil {
			return pagination.Result[models.Reason]{}, err
		}
		list = append(list, r)
	}
	return pagination.Result[models.Reason]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total}, rows.Err()
}

func (s *Store) SaveReason(ctx context.Context, id uuid.UUID, input models.ReasonInput) (models.Reason, error) {
	nameFa := strings.TrimSpace(input.NameFa)
	nameEn := strings.TrimSpace(input.NameEn)
	reasonType := strings.TrimSpace(input.Type)
	if nameFa == "" || nameEn == "" {
		return models.Reason{}, fmt.Errorf("%w: name_fa and name_en are required", ErrInvalid)
	}
	if reasonType != "waste" && reasonType != "consume" {
		return models.Reason{}, fmt.Errorf("%w: type must be waste or consume", ErrInvalid)
	}
	if len(nameFa) > 100 || len(nameEn) > 100 {
		return models.Reason{}, fmt.Errorf("%w: names must be at most 100 characters", ErrInvalid)
	}
	if input.Slug != nil && len(*input.Slug) > 50 {
		return models.Reason{}, fmt.Errorf("%w: slug must be at most 50 characters", ErrInvalid)
	}
	if id == uuid.Nil {
		id = newID()
	}
	var exists bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM reasons WHERE id=$1)`, id).Scan(&exists); err != nil {
		return models.Reason{}, err
	}
	var err error
	if exists {
		_, err = s.db.ExecContext(ctx, `UPDATE reasons SET slug=$2, name_fa=$3, name_en=$4, type=$5, is_other=$6 WHERE id=$1`, id, input.Slug, nameFa, nameEn, reasonType, input.IsOther)
	} else {
		_, err = s.db.ExecContext(ctx, `INSERT INTO reasons(id, slug, name_fa, name_en, type, is_other, is_active, created_at) VALUES($1, $2, $3, $4, $5, $6, TRUE, now())`, id, input.Slug, nameFa, nameEn, reasonType, input.IsOther)
	}
	if err != nil {
		return models.Reason{}, classifyDBError(err)
	}
	return s.getReason(ctx, id)
}

func (s *Store) getReason(ctx context.Context, id uuid.UUID) (models.Reason, error) {
	var r models.Reason
	err := s.db.QueryRowContext(ctx, `SELECT id, slug, name_fa, name_en, type, is_other, is_active, created_at FROM reasons WHERE id=$1`, id).Scan(&r.ID, &r.Slug, &r.NameFa, &r.NameEn, &r.Type, &r.IsOther, &r.IsActive, &r.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Reason{}, ErrNotFound
	}
	return r, err
}

func (s *Store) SetReasonActive(ctx context.Context, id uuid.UUID, active bool) error {
	result, err := s.db.ExecContext(ctx, `UPDATE reasons SET is_active=$2 WHERE id=$1`, id, active)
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
