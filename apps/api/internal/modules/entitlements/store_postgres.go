package entitlements

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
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
	queries *sqlcgen.Queries
}

// NewPostgresStore builds the store over an already-open database.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{queries: sqlcgen.New(db)}
}

// Enabled reports whether the module is on and not expired. A missing row is
// disabled: a new organization is provisioned with defaults by ADR-045 D11,
// not served everything implicitly.
func (s *PostgresStore) Enabled(ctx context.Context, orgID uuid.UUID, module Module) (bool, error) {
	row, err := s.queries.GetModuleEntitlement(ctx, sqlcgen.GetModuleEntitlementParams{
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

// Enable turns a module on and clears any expiry. It is idempotent.
func (s *PostgresStore) Enable(ctx context.Context, orgID uuid.UUID, module Module) error {
	return s.queries.EnableModule(ctx, sqlcgen.EnableModuleParams{
		OrgID:  orgID,
		Module: string(module),
	})
}

// Disable turns a module off. It is idempotent.
func (s *PostgresStore) Disable(ctx context.Context, orgID uuid.UUID, module Module) error {
	return s.queries.DisableModule(ctx, sqlcgen.DisableModuleParams{
		OrgID:  orgID,
		Module: string(module),
	})
}

// List returns one row per (organization, module), optionally filtered by
// organization and module. The operator command uses it and filters in Go
// because the table is small (two rows per organization).
func (s *PostgresStore) List(ctx context.Context, orgID *uuid.UUID, module *Module) ([]Record, error) {
	rows, err := s.queries.ListModuleEntitlements(ctx)
	if err != nil {
		return nil, err
	}
	records := make([]Record, 0, len(rows))
	for _, row := range rows {
		if orgID != nil && row.OrgID != *orgID {
			continue
		}
		if module != nil && row.Module != string(*module) {
			continue
		}
		records = append(records, Record{
			OrgID:      row.OrgID,
			Module:     Module(row.Module),
			Enabled:    row.Enabled,
			ValidUntil: row.ValidUntil,
			UpdatedAt:  row.UpdatedAt,
		})
	}
	return records, nil
}
