package entitlements

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Record is one (organization, module) entitlement row. valid_until is null
// when the entitlement does not expire.
type Record struct {
	OrgID      uuid.UUID
	Module     Module
	Enabled    bool
	ValidUntil sql.NullTime
	UpdatedAt  time.Time
}

// PostgresStore is the in-process strategy. Every SQL statement the
// entitlements module uses lives in this file.
type PostgresStore struct {
	db      *sql.DB
	queries *sqlcgen.Queries
}

// NewPostgresStore builds the store over an already-open database.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db, queries: sqlcgen.New(db)}
}

// Enabled reports whether the module is on and not expired. A missing row is
// disabled: a new organization is provisioned with defaults by ADR-045 D11,
// not served everything implicitly.
func (s *PostgresStore) Enabled(ctx context.Context, orgID uuid.UUID, module Module) (bool, error) {
	row, err := s.queries.GetModuleEntitlement(tenancy.WithOrg(ctx, orgID), sqlcgen.GetModuleEntitlementParams{
		OrgID:  orgID,
		Module: string(module),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !row.Enabled {
		return false, nil
	}
	if row.ValidUntil.Valid && !row.ValidUntil.Time.After(time.Now()) {
		return false, nil
	}
	return true, nil
}

// Enable turns a module on and clears any expiry. It is idempotent. The
// module must be in the organization's plan: ErrModuleNotInPlan is returned when
// it is not, and ErrNoSubscription when the organization has no subscription.
// Nothing is written on either error. The entitlement and its audit row commit
// together.
func (s *PostgresStore) Enable(ctx context.Context, orgID uuid.UUID, module Module, actor string) error {
	return s.enableWithReason(ctx, orgID, module, actor, "")
}

// EnableByStaff is Enable with the staff reason recorded in the audit row.
func (s *PostgresStore) EnableByStaff(ctx context.Context, orgID uuid.UUID, module Module, actor, reason string) error {
	return s.enableWithReason(ctx, orgID, module, actor, reason)
}

func (s *PostgresStore) enableWithReason(ctx context.Context, orgID uuid.UUID, module Module, actor, reason string) error {
	return s.withOrgTx(ctx, orgID, func(orgCtx context.Context, tx *sql.Tx) error {
		if err := requireModuleInPlanTx(orgCtx, tx, orgID, module); err != nil {
			return err
		}
		return setEnabledTx(orgCtx, tx, orgID, module, true, actor, reason)
	})
}

// Disable turns a module off. It is idempotent. The entitlement and its audit
// row commit together.
func (s *PostgresStore) Disable(ctx context.Context, orgID uuid.UUID, module Module, actor string) error {
	return s.disableWithReason(ctx, orgID, module, actor, "")
}

// DisableByStaff is Disable with the staff reason recorded in the audit row.
func (s *PostgresStore) DisableByStaff(ctx context.Context, orgID uuid.UUID, module Module, actor, reason string) error {
	return s.disableWithReason(ctx, orgID, module, actor, reason)
}

func (s *PostgresStore) disableWithReason(ctx context.Context, orgID uuid.UUID, module Module, actor, reason string) error {
	return s.withOrgTx(ctx, orgID, func(orgCtx context.Context, tx *sql.Tx) error {
		return setEnabledTx(orgCtx, tx, orgID, module, false, actor, reason)
	})
}

// withOrgTx runs fn in one transaction scoped to orgID and commits when fn
// succeeds.
func (s *PostgresStore) withOrgTx(ctx context.Context, orgID uuid.UUID, fn func(context.Context, *sql.Tx) error) error {
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(orgCtx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

// setEnabledTx writes one module row and its audit row inside the caller's
// transaction. Subscription changes share it when they disable modules that the
// new plan does not allow.
func setEnabledTx(orgCtx context.Context, tx *sql.Tx, orgID uuid.UUID, module Module, enabled bool, actor, reason string) error {
	before, err := entitlementSnapshotTx(orgCtx, tx, orgID, module)
	if err != nil {
		return err
	}
	queries := sqlcgen.New(tx)
	if enabled {
		err = queries.EnableModule(orgCtx, sqlcgen.EnableModuleParams{OrgID: orgID, Module: string(module)})
	} else {
		err = queries.DisableModule(orgCtx, sqlcgen.DisableModuleParams{OrgID: orgID, Module: string(module)})
	}
	if err != nil {
		return err
	}
	action := iamaudit.ActionModuleDisabled
	if enabled {
		action = iamaudit.ActionModuleEnabled
	}
	after := map[string]any{"enabled": enabled, "valid_until": nil}
	if reason != "" {
		after["reason"] = reason
	}
	return iamaudit.InsertTx(orgCtx, tx, orgID, iamaudit.Entry{
		ActorSubject: actor,
		Action:       action,
		TargetType:   "module",
		TargetID:     string(module),
		Before:       before,
		After:        after,
	})
}

// entitlementSnapshotTx reads one module row before the change. A missing row
// is recorded as null before, which matches the disabled default.
func entitlementSnapshotTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, module Module) (any, error) {
	var enabled bool
	var validUntil sql.NullTime
	err := tx.QueryRowContext(ctx, `SELECT enabled, valid_until FROM entitlements.org_modules WHERE org_id=$1 AND module=$2`, orgID, string(module)).
		Scan(&enabled, &validUntil)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	snapshot := map[string]any{"enabled": enabled, "valid_until": nil}
	if validUntil.Valid {
		snapshot["valid_until"] = validUntil.Time.UTC()
	}
	return snapshot, nil
}

// List returns one row per (organization, module), optionally filtered by
// organization and module. It is an operator read, so it goes through the
// narrow SECURITY DEFINER function created by 00028; `cmd/entitlements list`
// without --org is the one legitimate cross-tenant path. The table is small
// (two rows per organization), so filtering stays in Go.
func (s *PostgresStore) List(ctx context.Context, orgID *uuid.UUID, module *Module) ([]Record, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT org_id, module, enabled, valid_until, updated_at
		FROM entitlements.list_module_entitlements()
		ORDER BY org_id, module`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	records := make([]Record, 0)
	for rows.Next() {
		var (
			record    Record
			moduleRaw string
		)
		if err := rows.Scan(&record.OrgID, &moduleRaw, &record.Enabled, &record.ValidUntil, &record.UpdatedAt); err != nil {
			return nil, err
		}
		record.Module = Module(moduleRaw)
		if orgID != nil && record.OrgID != *orgID {
			continue
		}
		if module != nil && record.Module != *module {
			continue
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return records, nil
}
