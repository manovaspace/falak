package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

func (s *PostgresStore) GetReasons(ctx context.Context, page pagination.Params, filter ReasonFilters) (pagination.Result[models.Reason], error) {
	const source = ` FROM inventory.reasons
		WHERE org_id=$1
		AND ($2::text = '' OR name_fa ILIKE $2 OR name_en ILIKE $2 OR slug ILIKE $2)
		AND ($3::text = '' OR type=$3)
		AND ($4::boolean IS NULL OR is_active=$4)`
	rows, total, err := s.pageRows(ctx, page, orgID(ctx), `
		SELECT id, slug, name_fa, name_en, type, is_other, is_active, created_at`,
		source, ` ORDER BY type, name_en, id`, searchPattern(filter.Q), filter.Type, filter.IsActive)
	if err != nil {
		return pagination.Result[models.Reason]{}, err
	}
	defer func() { _ = rows.Close() }()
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

func (s *PostgresStore) SaveReason(ctx context.Context, id uuid.UUID, input models.ReasonInput) (models.Reason, error) {
	nameFa := strings.TrimSpace(input.NameFa)
	reasonType := strings.TrimSpace(input.Type)
	if nameFa == "" {
		return models.Reason{}, fmt.Errorf("%w: name_fa is required", ErrInvalid)
	}
	if reasonType != "waste" && reasonType != "consume" {
		return models.Reason{}, fmt.Errorf("%w: type must be waste or consume", ErrInvalid)
	}
	if len(nameFa) > 100 {
		return models.Reason{}, fmt.Errorf("%w: names must be at most 100 characters", ErrInvalid)
	}
	if input.Slug != nil && len(*input.Slug) > 50 {
		return models.Reason{}, fmt.Errorf("%w: slug must be at most 50 characters", ErrInvalid)
	}
	if id == uuid.Nil {
		id = newID()
	}
	exists, err := s.queries.ReasonExists(ctx, sqlcgen.ReasonExistsParams{ID: id, OrgID: orgArg(ctx)})
	if err != nil {
		return models.Reason{}, err
	}
	if !exists {
		var inAnotherOrg bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.reasons WHERE id=$1 AND org_id<>$2)`, id, orgID(ctx)).Scan(&inAnotherOrg); err != nil {
			return models.Reason{}, err
		}
		if inAnotherOrg {
			return models.Reason{}, ErrNotFound
		}
	}
	slug := nullableString(input.Slug)
	if exists {
		err = s.queries.UpdateReason(ctx, sqlcgen.UpdateReasonParams{
			ID: id, Slug: slug, NameFa: nameFa, NameEn: nameFa, Type: reasonType, IsOther: input.IsOther, OrgID: orgArg(ctx),
		})
	} else {
		err = s.queries.InsertReason(ctx, sqlcgen.InsertReasonParams{
			ID: id, Slug: slug, NameFa: nameFa, NameEn: nameFa, Type: reasonType, IsOther: input.IsOther, OrgID: orgArg(ctx),
		})
	}
	if err != nil {
		return models.Reason{}, classifyDBError(err)
	}
	return s.getReason(ctx, id)
}

func nullableString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

func (s *PostgresStore) getReason(ctx context.Context, id uuid.UUID) (models.Reason, error) {
	row, err := s.queries.GetReason(ctx, sqlcgen.GetReasonParams{ID: id, OrgID: orgArg(ctx)})
	if errors.Is(err, sql.ErrNoRows) {
		return models.Reason{}, ErrNotFound
	}
	if err != nil {
		return models.Reason{}, err
	}
	return models.Reason{
		ID: row.ID, Slug: pointerString(row.Slug), NameFa: row.NameFa, NameEn: row.NameEn,
		Type: row.Type, IsOther: row.IsOther, IsActive: row.IsActive, CreatedAt: row.CreatedAt,
	}, nil
}

func (s *PostgresStore) SetReasonActive(ctx context.Context, id uuid.UUID, active bool) error {
	n, err := s.queries.SetReasonActive(ctx, sqlcgen.SetReasonActiveParams{ID: id, IsActive: active, OrgID: orgArg(ctx)})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) ActiveReasonExists(ctx context.Context, code string, reasonType string) (bool, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return false, nil
	}
	const query = `SELECT
		EXISTS(SELECT 1 FROM inventory.reasons WHERE org_id = $1 AND type = $2),
		EXISTS(SELECT 1 FROM inventory.reasons WHERE org_id = $1 AND type = $2 AND is_active = TRUE AND (slug = $3 OR id::text = $3))`
	var hasReasons, isActiveReason bool
	if err := s.db.QueryRowContext(ctx, query, orgID(ctx), reasonType, code).Scan(&hasReasons, &isActiveReason); err != nil {
		return false, err
	}
	if !hasReasons {
		switch code {
		case "spoiled", "damaged", "prep_error", "other":
			return true, nil
		default:
			return false, nil
		}
	}
	return isActiveReason, nil
}

