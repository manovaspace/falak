package inventory

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

func (s *PostgresStore) GetInventoryBalances(ctx context.Context, page pagination.Params, filter BalanceFilters) (pagination.Result[models.InventoryBalance], error) {
	if filter.Status == "" {
		return s.getInventoryBalancesPage(ctx, page, filter)
	}
	const severity = `($7::text = '' OR
		($7 = 'critical' AND ` + criticalStockPredicate + `) OR
		($7 = 'approaching' AND ` + approachingStockPredicate + `) OR
		($7 = 'ok' AND current_stock > min_threshold AND (warn_threshold IS NULL OR current_stock > warn_threshold)) OR
		($7 = 'alert' AND (` + criticalStockPredicate + ` OR ` + approachingStockPredicate + `)))`
	args := []any{orgID(ctx), searchPattern(filter.Q), filter.ItemID, filter.LocationID, filter.WithMovements, locationFilterArg(filter.RestrictLocations, filter.AllowedLocations), filter.Status}
	var total int
	if err := s.db.QueryRowContext(ctx, inventoryBalancesCTE+` SELECT COUNT(*) FROM balances WHERE `+severity, args...).Scan(&total); err != nil {
		return pagination.Result[models.InventoryBalance]{}, err
	}
	query := inventoryBalancesCTE + ` SELECT item_id, location_id, item_name_fa, item_name_en, unit,
		min_threshold, warn_threshold, target_stock, current_stock, stock_status, last_movement_at
		FROM balances WHERE ` + severity + `
		ORDER BY sku, path, item_id, location_id LIMIT $8 OFFSET $9`
	args = append(args, page.PageSize, page.Offset())
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return pagination.Result[models.InventoryBalance]{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]models.InventoryBalance, 0)
	for rows.Next() {
		var item models.InventoryBalance
		var lastAt sql.NullTime
		if err := rows.Scan(&item.ItemID, &item.LocationID, &item.ItemNameFA, &item.ItemNameEN, &item.Unit, &item.MinThreshold, &item.WarnThreshold, &item.TargetStock, &item.CurrentStock, &item.StockStatus, &lastAt); err != nil {
			return pagination.Result[models.InventoryBalance]{}, err
		}
		if lastAt.Valid {
			item.LastMovementAt = &lastAt.Time
		}
		list = append(list, item)
	}
	return pagination.Result[models.InventoryBalance]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total}, rows.Err()
}

func (s *PostgresStore) GetDashboardSummary(ctx context.Context, recentLimit int, scope DashboardScope) (DashboardSummary, error) {
	var summary DashboardSummary
	movLocArg := locationFilterArg(scope.RestrictLocations, scope.AllowedLocations)
	if err := s.db.QueryRowContext(ctx, `
		SELECT
		  (SELECT COUNT(*) FROM inventory.items WHERE org_id=$1 AND is_active),
		  (SELECT COUNT(*) FROM inventory.locations WHERE org_id=$1 AND is_active),
		  (SELECT COUNT(*) FROM inventory.stock_movements sm WHERE sm.org_id=$1 AND sm.movement_type <> 'TRANSFER_IN'
		     AND ($2::text = '' OR sm.operator_id = $2)
		     AND ($3::uuid[] IS NULL OR sm.location_id = ANY($3::uuid[]) OR (sm.movement_type='TRANSFER_OUT' AND EXISTS (
		       SELECT 1 FROM inventory.stock_movements incoming
		       WHERE incoming.org_id=$1 AND incoming.movement_type='TRANSFER_IN' AND incoming.location_id = ANY($3::uuid[]) AND incoming.item_id=sm.item_id
		       AND ((sm.batch_id IS NOT NULL AND incoming.batch_id=sm.batch_id)
		         OR (sm.batch_id IS NULL AND sm.reference_id IS NOT NULL AND incoming.reference_id=sm.reference_id))))))`,
		orgID(ctx), scope.OperatorID, movLocArg).Scan(
		&summary.ActiveItems, &summary.ActiveLocations, &summary.MovementTotal,
	); err != nil {
		return DashboardSummary{}, err
	}
	if scope.IncludeSeverity {
		if err := s.db.QueryRowContext(ctx, inventoryBalancesCTE+` SELECT
			COUNT(*) FILTER (WHERE `+criticalStockPredicate+`),
			COUNT(*) FILTER (WHERE `+approachingStockPredicate+`)
			FROM balances`, orgID(ctx), "", nil, nil, false, locationFilterArg(scope.RestrictSeverityLocations, scope.SeverityLocations)).Scan(&summary.CriticalStock, &summary.ApproachingStock); err != nil {
			return DashboardSummary{}, err
		}
		summary.SeverityVisible = true
	}
	recent, err := s.GetRecentMovements(ctx, recentLimit, MovementFilters{
		OperatorID: scope.OperatorID,
		Visibility: MovementVisibility{
			Restrict:    scope.RestrictLocations,
			ReadAllLocs: scope.AllowedLocations,
		},
	})
	if err != nil {
		return DashboardSummary{}, err
	}
	summary.RecentMovements = recent
	return summary, nil
}

func (s *PostgresStore) getInventoryBalancesPage(ctx context.Context, page pagination.Params, filter BalanceFilters) (pagination.Result[models.InventoryBalance], error) {
	const pairs = ` FROM inventory.items i CROSS JOIN inventory.locations l WHERE i.org_id=$1 AND l.org_id=$1 AND i.is_active AND l.is_active
		AND ($2::text = '' OR i.sku ILIKE $2 OR i.name_fa ILIKE $2 OR i.name_en ILIKE $2 OR l.code ILIKE $2 OR l.name_fa ILIKE $2 OR l.name_en ILIKE $2)
		AND ($3::uuid IS NULL OR i.id=$3) AND ($4::uuid IS NULL OR l.id=$4)
		AND ($5::boolean = false OR EXISTS (SELECT 1 FROM inventory.stock_balances sb0 WHERE sb0.org_id=$1 AND sb0.item_id=i.id AND sb0.location_id=l.id))
		AND ($6::uuid[] IS NULL OR l.id = ANY($6::uuid[]))`
	args := []any{orgID(ctx), searchPattern(filter.Q), filter.ItemID, filter.LocationID, filter.WithMovements, locationFilterArg(filter.RestrictLocations, filter.AllowedLocations)}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+pairs, args...).Scan(&total); err != nil {
		return pagination.Result[models.InventoryBalance]{}, err
	}
	query := `WITH selected_pairs AS (SELECT i.id AS item_id,l.id AS location_id` + pairs + `
		ORDER BY i.sku,l.path,i.id,l.id LIMIT $7 OFFSET $8)
		SELECT i.id, l.id, i.name_fa, i.name_en, i.unit,
		       COALESCE(ils.min_threshold, i.min_threshold),
		       COALESCE(ils.warn_threshold, i.warn_threshold),
		       COALESCE(ils.target_stock, i.target_stock),
		       COALESCE(sb.quantity, 0)::float8,
		       CASE
		         WHEN COALESCE(sb.quantity, 0) < 0 THEN 'NEGATIVE_STOCK'
		         WHEN COALESCE(sb.quantity, 0) = 0 THEN 'OUT_OF_STOCK'
		         WHEN COALESCE(sb.quantity, 0) <= COALESCE(ils.min_threshold, i.min_threshold) THEN 'LOW_STOCK'
		         ELSE 'NORMAL'
		       END,
		       sb.last_movement_at
		FROM selected_pairs p JOIN inventory.items i ON i.id=p.item_id JOIN inventory.locations l ON l.id=p.location_id
		LEFT JOIN inventory.item_location_settings ils ON ils.item_id=i.id AND ils.location_id=l.id AND ils.org_id=$1
		LEFT JOIN inventory.stock_balances sb ON sb.org_id=$1 AND sb.item_id=i.id AND sb.location_id=l.id
		ORDER BY i.sku, l.path, i.id, l.id`
	args = append(args, page.PageSize, page.Offset())
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return pagination.Result[models.InventoryBalance]{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]models.InventoryBalance, 0)
	for rows.Next() {
		var item models.InventoryBalance
		var lastAt sql.NullTime
		if err := rows.Scan(&item.ItemID, &item.LocationID, &item.ItemNameFA, &item.ItemNameEN, &item.Unit, &item.MinThreshold, &item.WarnThreshold, &item.TargetStock, &item.CurrentStock, &item.StockStatus, &lastAt); err != nil {
			return pagination.Result[models.InventoryBalance]{}, err
		}
		if lastAt.Valid {
			item.LastMovementAt = &lastAt.Time
		}
		list = append(list, item)
	}
	return pagination.Result[models.InventoryBalance]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total}, rows.Err()
}
