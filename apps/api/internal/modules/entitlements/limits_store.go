package entitlements

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func toNullInt64(v *int64) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *v, Valid: true}
}

func fromNullInt64(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	val := v.Int64
	return &val
}

func limitsToMap(l Limits) map[string]any {
	return map[string]any{
		"seats":              l.Seats,
		"active_items":       l.ActiveItems,
		"expenses_per_month": l.ExpensesPerMonth,
		"storage_bytes":      l.StorageBytes,
	}
}

// GetLimitOverrides loads the organization's limit overrides if any exist.
func (s *PostgresStore) GetLimitOverrides(ctx context.Context, orgID uuid.UUID) (LimitOverrides, bool, error) {
	row, err := s.queries.GetOrgLimitOverrides(tenancy.WithOrg(ctx, orgID), orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return LimitOverrides{}, false, nil
	}
	if err != nil {
		return LimitOverrides{}, false, fmt.Errorf("read limit overrides: %w", err)
	}
	return LimitOverrides{
		OrgID: row.OrgID,
		Limits: Limits{
			Seats:            fromNullInt64(row.LimitSeats),
			ActiveItems:      fromNullInt64(row.LimitActiveItems),
			ExpensesPerMonth: fromNullInt64(row.LimitExpensesPerMonth),
			StorageBytes:     fromNullInt64(row.LimitStorageBytes),
		},
		ChangedBy: row.ChangedBy,
		Reason:    row.Reason,
		UpdatedAt: row.UpdatedAt,
	}, true, nil
}

// SetLimitOverrides updates the per-organization limit overrides within a transaction,
// recording an audit log entry with the staff actor, reason, and before/after diff.
func (s *PostgresStore) SetLimitOverrides(ctx context.Context, orgID uuid.UUID, limits Limits, actor, reason string) (LimitOverrides, error) {
	if orgID == uuid.Nil {
		return LimitOverrides{}, errors.New("organization id is required")
	}
	if err := ValidateLimits(limits); err != nil {
		return LimitOverrides{}, err
	}
	validReason, err := ValidateReason(reason)
	if err != nil {
		return LimitOverrides{}, err
	}
	if actor == "" {
		return LimitOverrides{}, errors.New("actor is required")
	}

	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, s.db, nil)
	if err != nil {
		return LimitOverrides{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	txQueries := s.queries.WithTx(tx)

	// Read existing overrides for audit before
	var beforeLimits Limits
	existing, err := txQueries.GetOrgLimitOverrides(orgCtx, orgID)
	if err == nil {
		beforeLimits = Limits{
			Seats:            fromNullInt64(existing.LimitSeats),
			ActiveItems:      fromNullInt64(existing.LimitActiveItems),
			ExpensesPerMonth: fromNullInt64(existing.LimitExpensesPerMonth),
			StorageBytes:     fromNullInt64(existing.LimitStorageBytes),
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return LimitOverrides{}, fmt.Errorf("read current overrides: %w", err)
	}

	allNil := limits.Seats == nil && limits.ActiveItems == nil && limits.ExpensesPerMonth == nil && limits.StorageBytes == nil
	var result LimitOverrides

	if allNil {
		if err := txQueries.DeleteOrgLimitOverrides(orgCtx, orgID); err != nil {
			return LimitOverrides{}, fmt.Errorf("clear limit overrides: %w", err)
		}
		result = LimitOverrides{
			OrgID:     orgID,
			Limits:    Limits{},
			ChangedBy: actor,
			Reason:    validReason,
			UpdatedAt: time.Now(),
		}
	} else {
		row, err := txQueries.UpsertOrgLimitOverrides(orgCtx, sqlcgen.UpsertOrgLimitOverridesParams{
			OrgID:                 orgID,
			LimitSeats:            toNullInt64(limits.Seats),
			LimitActiveItems:      toNullInt64(limits.ActiveItems),
			LimitExpensesPerMonth: toNullInt64(limits.ExpensesPerMonth),
			LimitStorageBytes:     toNullInt64(limits.StorageBytes),
			ChangedBy:             actor,
			Reason:                validReason,
		})
		if err != nil {
			return LimitOverrides{}, fmt.Errorf("upsert limit overrides: %w", err)
		}
		result = LimitOverrides{
			OrgID: row.OrgID,
			Limits: Limits{
				Seats:            fromNullInt64(row.LimitSeats),
				ActiveItems:      fromNullInt64(row.LimitActiveItems),
				ExpensesPerMonth: fromNullInt64(row.LimitExpensesPerMonth),
				StorageBytes:     fromNullInt64(row.LimitStorageBytes),
			},
			ChangedBy: row.ChangedBy,
			Reason:    row.Reason,
			UpdatedAt: row.UpdatedAt,
		}
	}

	if err := iamaudit.InsertTx(orgCtx, tx, orgID, iamaudit.Entry{
		ActorSubject: actor,
		Action:       iamaudit.ActionLimitsOverridden,
		TargetType:   "limits",
		TargetID:     orgID.String(),
		Before:       limitsToMap(beforeLimits),
		After:        limitsToMap(limits),
		Reason:       validReason,
	}); err != nil {
		return LimitOverrides{}, fmt.Errorf("audit limit overrides: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return LimitOverrides{}, fmt.Errorf("commit transaction: %w", err)
	}

	return result, nil
}

// EffectiveLimits resolves the active limit for each meter: override value if specified,
// otherwise the organization's plan default. A nil pointer indicates unlimited.
func (s *PostgresStore) EffectiveLimits(ctx context.Context, orgID uuid.UUID) (Limits, error) {
	if orgID == uuid.Nil {
		return Limits{}, errors.New("organization id is required")
	}
	sub, err := s.GetSubscription(ctx, orgID)
	if err != nil {
		return Limits{}, fmt.Errorf("load subscription: %w", err)
	}
	plan, err := s.GetPlan(ctx, sub.PlanKey)
	if err != nil {
		return Limits{}, fmt.Errorf("load plan %q: %w", sub.PlanKey, err)
	}

	overrides, ok, err := s.GetLimitOverrides(ctx, orgID)
	if err != nil {
		return Limits{}, err
	}
	if !ok {
		return plan.Limits, nil
	}
	return mergeLimits(plan.Limits, overrides.Limits), nil
}

// mergeLimits applies an override on top of plan limits: a non-nil override
// field replaces the plan's value; nil keeps it.
func mergeLimits(plan Limits, override Limits) Limits {
	effective := plan
	if override.Seats != nil {
		effective.Seats = override.Seats
	}
	if override.ActiveItems != nil {
		effective.ActiveItems = override.ActiveItems
	}
	if override.ExpensesPerMonth != nil {
		effective.ExpensesPerMonth = override.ExpensesPerMonth
	}
	if override.StorageBytes != nil {
		effective.StorageBytes = override.StorageBytes
	}
	return effective
}

// Usage reads the current usage projections for the four billable meters.
func (s *PostgresStore) Usage(ctx context.Context, orgID uuid.UUID) (Usage, error) {
	if orgID == uuid.Nil {
		return Usage{}, errors.New("organization id is required")
	}
	rows, err := s.db.QueryContext(tenancy.WithOrg(ctx, orgID), `
		SELECT meter, value, updated_at
		FROM metering.org_usage_projections
		WHERE org_id = $1`, orgID)
	if err != nil {
		return Usage{}, fmt.Errorf("query usage: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var usage Usage
	for rows.Next() {
		var (
			meter     string
			val       int64
			updatedAt time.Time
		)
		if err := rows.Scan(&meter, &val, &updatedAt); err != nil {
			return Usage{}, fmt.Errorf("scan usage: %w", err)
		}
		switch meter {
		case "seats":
			usage.Seats = val
		case "active_items":
			usage.ActiveItems = val
		case "expenses":
			usage.ExpensesPerMonth = val
		case "storage_bytes":
			usage.StorageBytes = val
		}
		if updatedAt.After(usage.UpdatedAt) {
			usage.UpdatedAt = updatedAt
		}
	}
	return usage, rows.Err()
}

// ListLimitOverrides reads all tenant limit overrides using the SECURITY DEFINER console function.
func (s *PostgresStore) ListLimitOverrides(ctx context.Context) ([]LimitOverrides, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT org_id, limit_seats, limit_active_items, limit_expenses_per_month, limit_storage_bytes, changed_by, reason, updated_at
		FROM entitlements.list_org_limit_overrides()`)
	if err != nil {
		return nil, fmt.Errorf("list limit overrides: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var items []LimitOverrides
	for rows.Next() {
		var (
			item        LimitOverrides
			seats       sql.NullInt64
			activeItems sql.NullInt64
			rcpts       sql.NullInt64
			bytes       sql.NullInt64
		)
		if err := rows.Scan(
			&item.OrgID,
			&seats,
			&activeItems,
			&rcpts,
			&bytes,
			&item.ChangedBy,
			&item.Reason,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan override: %w", err)
		}
		item.Limits = Limits{
			Seats:            fromNullInt64(seats),
			ActiveItems:      fromNullInt64(activeItems),
			ExpensesPerMonth: fromNullInt64(rcpts),
			StorageBytes:     fromNullInt64(bytes),
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
