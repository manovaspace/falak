package entitlements

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// Event metadata for subscription events, the same values metering writes.
const (
	eventSource  = "falak"
	eventVersion = "1"
)

// subscriptionChangedPayload is the outbox payload for SubjectSubscriptionChanged.
type subscriptionChangedPayload struct {
	OrgID     string `json:"org_id"`
	PlanKey   string `json:"plan_key"`
	Status    string `json:"status"`
	ChangedBy string `json:"changed_by"`
}

// ListPlans returns every plan in the catalog, active or not, ordered by key.
// The catalog is global, so no organization is needed.
func (s *PostgresStore) ListPlans(ctx context.Context) ([]Plan, error) {
	rows, err := s.queries.ListPlans(ctx)
	if err != nil {
		return nil, err
	}
	plans := make([]Plan, 0, len(rows))
	for _, row := range rows {
		plans = append(plans, planFromRow(row.Key, row.NameFa, row.NameEn, row.ModulesCsv,
			row.LimitSeats, row.LimitActiveItems, row.LimitExpensesPerMonth, row.LimitStorageBytes, row.Active))
	}
	return plans, nil
}

// GetPlan returns one plan by key, or ErrPlanNotFound.
func (s *PostgresStore) GetPlan(ctx context.Context, key string) (Plan, error) {
	row, err := s.queries.GetPlan(ctx, key)
	if errors.Is(err, sql.ErrNoRows) {
		return Plan{}, fmt.Errorf("%w: %s", ErrPlanNotFound, key)
	}
	if err != nil {
		return Plan{}, err
	}
	return planFromRow(row.Key, row.NameFa, row.NameEn, row.ModulesCsv,
		row.LimitSeats, row.LimitActiveItems, row.LimitExpensesPerMonth, row.LimitStorageBytes, row.Active), nil
}

// UpsertPlan validates and stores a plan. Plans are global, so the write has no
// audit row: iam_audit is per organization.
func (s *PostgresStore) UpsertPlan(ctx context.Context, plan Plan) (Plan, error) {
	plan.Key = strings.TrimSpace(plan.Key)
	plan.NameFa = strings.TrimSpace(plan.NameFa)
	plan.NameEn = strings.TrimSpace(plan.NameEn)
	if err := ValidatePlan(plan); err != nil {
		return Plan{}, err
	}
	modules := make([]string, 0, len(plan.Modules))
	for _, module := range plan.Modules {
		modules = append(modules, string(module))
	}
	row, err := s.queries.UpsertPlan(ctx, sqlcgen.UpsertPlanParams{
		Key:                   plan.Key,
		NameFa:                plan.NameFa,
		NameEn:                plan.NameEn,
		ModulesCsv:            strings.Join(modules, ","),
		LimitSeats:            nullInt64(plan.Limits.Seats),
		LimitActiveItems:      nullInt64(plan.Limits.ActiveItems),
		LimitExpensesPerMonth: nullInt64(plan.Limits.ExpensesPerMonth),
		LimitStorageBytes:     nullInt64(plan.Limits.StorageBytes),
		Active:                plan.Active,
	})
	if err != nil {
		return Plan{}, err
	}
	return planFromRow(row.Key, row.NameFa, row.NameEn, row.ModulesCsv,
		row.LimitSeats, row.LimitActiveItems, row.LimitExpensesPerMonth, row.LimitStorageBytes, row.Active), nil
}

// GetSubscription returns the organization's subscription, or nil when it has
// none.
func (s *PostgresStore) GetSubscription(ctx context.Context, orgID uuid.UUID) (*Subscription, error) {
	row, err := s.queries.GetOrgSubscription(tenancy.WithOrg(ctx, orgID), orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	subscription := subscriptionFromRow(row)
	return &subscription, nil
}

// SetSubscription moves an organization to a plan. In one transaction it
// stores the subscription, disables every enabled module the new plan does not
// allow, writes a subscription.changed audit row and queues a
// falak.subscription.changed event. Upgrades never enable modules: a module
// comes on only through Enable.
func (s *PostgresStore) SetSubscription(ctx context.Context, orgID uuid.UUID, planKey, status, actor, reason string) (Subscription, error) {
	planKey = strings.TrimSpace(planKey)
	status = strings.TrimSpace(status)
	actor = strings.TrimSpace(actor)
	reason = strings.TrimSpace(reason)
	if !ValidSubscriptionStatus(status) {
		return Subscription{}, fmt.Errorf("%w: status %q; valid statuses: %s, %s, %s",
			ErrInvalidSubscription, status, SubscriptionActive, SubscriptionTrial, SubscriptionSuspended)
	}
	if actor == "" {
		return Subscription{}, fmt.Errorf("%w: actor is required", ErrInvalidSubscription)
	}

	var result Subscription
	err := s.withOrgTx(ctx, orgID, func(orgCtx context.Context, tx *sql.Tx) error {
		queries := sqlcgen.New(tx)
		planRow, err := queries.GetPlan(orgCtx, planKey)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %s", ErrPlanNotFound, planKey)
		}
		if err != nil {
			return err
		}
		if !planRow.Active {
			return fmt.Errorf("%w: plan %s is inactive", ErrInvalidPlan, planKey)
		}
		planModules := parseModulesCSV(planRow.ModulesCsv)

		before, err := subscriptionSnapshotTx(orgCtx, queries, orgID)
		if err != nil {
			return err
		}
		row, err := queries.UpsertOrgSubscription(orgCtx, sqlcgen.UpsertOrgSubscriptionParams{
			OrgID:     orgID,
			PlanKey:   planKey,
			Status:    status,
			EndsAt:    sql.NullTime{},
			ChangedBy: actor,
			Reason:    reason,
		})
		if err != nil {
			return err
		}

		enabledNames, err := queries.ListEnabledOrgModules(orgCtx, orgID)
		if err != nil {
			return err
		}
		for _, name := range enabledNames {
			module := Module(name)
			if planAllows(planModules, module) {
				continue
			}
			if err := setEnabledTx(orgCtx, tx, orgID, module, false, actor, ""); err != nil {
				return err
			}
		}

		result = subscriptionFromRow(row)
		if err := iamaudit.InsertTx(orgCtx, tx, orgID, iamaudit.Entry{
			ActorSubject: actor,
			Action:       iamaudit.ActionSubscriptionChanged,
			TargetType:   "subscription",
			TargetID:     orgID.String(),
			Before:       before,
			After:        map[string]any{"plan_key": result.PlanKey, "status": result.Status, "reason": result.Reason},
		}); err != nil {
			return err
		}
		return insertSubscriptionEventTx(orgCtx, tx, result, actor)
	})
	if err != nil {
		return Subscription{}, err
	}
	return result, nil
}

// SessionPlan returns the plan the organization is subscribed to, or nil when it
// has no subscription. The session response shows it so the web app can name
// the plan.
func (s *PostgresStore) SessionPlan(ctx context.Context, orgID uuid.UUID) (*PlanSummary, error) {
	subscription, err := s.GetSubscription(ctx, orgID)
	if err != nil || subscription == nil {
		return nil, err
	}
	plan, err := s.GetPlan(ctx, subscription.PlanKey)
	if err != nil {
		return nil, err
	}
	return &PlanSummary{Key: plan.Key, NameFa: plan.NameFa, NameEn: plan.NameEn, State: EffectiveState(subscription.Status, subscription.EndsAt, time.Now())}, nil
}

// ListSubscriptions returns every organization's subscription, ordered by
// organization. It reads through the operator reader from migration 00039, so
// the rows of every tenant are visible to the operator command only. The reader
// does not return changed_by or reason, so those fields are empty here.
func (s *PostgresStore) ListSubscriptions(ctx context.Context) ([]Subscription, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT org_id, plan_key, status, started_at, ends_at, updated_at
		FROM entitlements.list_org_subscriptions()
		ORDER BY org_id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	subscriptions := make([]Subscription, 0)
	for rows.Next() {
		var (
			subscription Subscription
			endsAt       sql.NullTime
		)
		if err := rows.Scan(&subscription.OrgID, &subscription.PlanKey, &subscription.Status,
			&subscription.StartedAt, &endsAt, &subscription.UpdatedAt); err != nil {
			return nil, err
		}
		if endsAt.Valid {
			value := endsAt.Time
			subscription.EndsAt = &value
		}
		subscriptions = append(subscriptions, subscription)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return subscriptions, nil
}

// requireModuleInPlanTx refuses a module the organization's plan does not allow.
// An organization without a subscription is refused with ErrNoSubscription:
// provisioning assigns one, so a missing row means the organization was never
// provisioned. The subscription row is locked for share, so a plan change
// running at the same time commits before or after this check.
func requireModuleInPlanTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, module Module) error {
	queries := sqlcgen.New(tx)
	subscription, err := queries.GetOrgSubscriptionForShare(ctx, orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: organization %s; assign a plan with subscription set", ErrNoSubscription, orgID)
	}
	if err != nil {
		return err
	}
	planRow, err := queries.GetPlan(ctx, subscription.PlanKey)
	if err != nil {
		return err
	}
	if !planAllows(parseModulesCSV(planRow.ModulesCsv), module) {
		return fmt.Errorf("%w: %s is not in plan %s", ErrModuleNotInPlan, module, planRow.Key)
	}
	return nil
}

// subscriptionSnapshotTx reads the subscription before a change. A missing row
// is recorded as null before, as the module snapshot does.
func subscriptionSnapshotTx(ctx context.Context, queries *sqlcgen.Queries, orgID uuid.UUID) (any, error) {
	row, err := queries.GetOrgSubscription(ctx, orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"plan_key": row.PlanKey, "status": row.Status}, nil
}

// insertSubscriptionEventTx queues the subscription change for the bus in the
// caller's transaction, so the event commits only with the change.
func insertSubscriptionEventTx(ctx context.Context, tx *sql.Tx, subscription Subscription, actor string) error {
	payload, err := json.Marshal(subscriptionChangedPayload{
		OrgID:     subscription.OrgID.String(),
		PlanKey:   subscription.PlanKey,
		Status:    subscription.Status,
		ChangedBy: actor,
	})
	if err != nil {
		return fmt.Errorf("entitlements: marshal subscription event: %w", err)
	}
	env := messagebus.Envelope{
		ID:            uuid.NewString(),
		Type:          SubjectSubscriptionChanged,
		Timestamp:     time.Now().UTC(),
		CorrelationID: uuid.NewString(),
		Payload:       payload,
		Metadata: map[string]string{
			"source":  eventSource,
			"version": eventVersion,
		},
	}
	return outbox.Insert(ctx, tx, SubjectSubscriptionChanged, env)
}

// planFromRow maps the columns every plan query returns. The sqlc row types
// are one struct per query, so the columns are passed separately.
func planFromRow(key, nameFa, nameEn, modulesCSV string, seats, activeItems, expenses, storage sql.NullInt64, active bool) Plan {
	return Plan{
		Key:     key,
		NameFa:  nameFa,
		NameEn:  nameEn,
		Modules: parseModulesCSV(modulesCSV),
		Limits: Limits{
			Seats:            int64Ptr(seats),
			ActiveItems:      int64Ptr(activeItems),
			ExpensesPerMonth: int64Ptr(expenses),
			StorageBytes:     int64Ptr(storage),
		},
		Active: active,
	}
}

func subscriptionFromRow(row sqlcgen.EntitlementsOrgSubscription) Subscription {
	subscription := Subscription{
		OrgID:     row.OrgID,
		PlanKey:   row.PlanKey,
		Status:    row.Status,
		StartedAt: row.StartedAt,
		ChangedBy: row.ChangedBy,
		Reason:    row.Reason,
		UpdatedAt: row.UpdatedAt,
	}
	if row.EndsAt.Valid {
		endsAt := row.EndsAt.Time
		subscription.EndsAt = &endsAt
	}
	return subscription
}

// parseModulesCSV reads the comma-separated module list the plan queries
// return. The catalog stores modules as text[]; the queries convert it so the
// generated code does not need a pq array dependency.
func parseModulesCSV(csv string) []Module {
	modules := []Module{}
	if csv == "" {
		return modules
	}
	for _, name := range strings.Split(csv, ",") {
		modules = append(modules, Module(name))
	}
	return modules
}

func nullInt64(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}

func int64Ptr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	converted := value.Int64
	return &converted
}
