package sales

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PostgresStore persists organization sales channels in sales.channels.
type PostgresStore struct {
	db            *sql.DB
	queries       *sqlcgen.Queries
	discrepancies DiscrepancyWriter
}

// NewPostgresStore builds a sales channel store over an already-open database.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db, queries: sqlcgen.New(db)}
}

// WithDiscrepancies wires the cross-module discrepancy port onto the store (ADR-052).
func (s *PostgresStore) WithDiscrepancies(discrepancies DiscrepancyWriter) *PostgresStore {
	s.discrepancies = discrepancies
	return s
}

func orgID(ctx context.Context) uuid.UUID { return tenancy.MustOrg(ctx) }

func mapChannelRow(row sqlcgen.SalesChannel) Channel {
	ch := Channel{
		ID:        row.ID,
		Kind:      ChannelKind(row.Kind),
		Name:      row.Name,
		IsActive:  row.IsActive,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
	if row.PartyID.Valid {
		id := row.PartyID.UUID
		ch.PartyID = &id
	}
	if row.CommissionBasisPoints.Valid {
		v := row.CommissionBasisPoints.Int32
		ch.CommissionBasisPoints = &v
	}
	if row.SettlementDelayDays.Valid {
		v := row.SettlementDelayDays.Int32
		ch.SettlementDelayDays = &v
	}
	return ch
}

func toNullUUID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}

func toNullInt32(v *int32) sql.NullInt32 {
	if v == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: *v, Valid: true}
}

// EnsureRestaurantTemplateTx seeds the default restaurant channels («سالن»
// dine_in and «بیرون‌بر» takeaway) inside tx when orgID has no channels yet.
// Provisioning calls this so new organizations start with standard channels
// without duplicating on idempotent replays.
func EnsureRestaurantTemplateTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) error {
	if orgID == uuid.Nil {
		return errors.New("organization id is required")
	}
	var hasChannels bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sales.channels WHERE org_id = $1)`, orgID).Scan(&hasChannels); err != nil {
		return fmt.Errorf("check existing sales channels: %w", err)
	}
	if hasChannels {
		return nil
	}
	defaults := []struct {
		kind ChannelKind
		name string
	}{
		{kind: KindDineIn, name: "سالن"},
		{kind: KindTakeaway, name: "بیرون‌بر"},
	}
	for _, ch := range defaults {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO sales.channels (id, org_id, kind, name, is_active)
			VALUES ($1, $2, $3, $4, TRUE)`,
			uuid.New(), orgID, string(ch.kind), ch.name,
		); err != nil {
			return fmt.Errorf("insert default channel %q: %w", ch.kind, err)
		}
	}
	return nil
}

// ListChannels lists the organization's sales channels ordered by creation time.
func (s *PostgresStore) ListChannels(ctx context.Context, includeInactive bool) ([]Channel, error) {
	rows, err := s.queries.ListChannels(ctx, sqlcgen.ListChannelsParams{
		OrgID:   orgID(ctx),
		Column2: includeInactive,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Channel, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapChannelRow(row))
	}
	return out, nil
}

// GetChannel returns one sales channel by id in the caller's organization.
func (s *PostgresStore) GetChannel(ctx context.Context, id uuid.UUID) (Channel, error) {
	row, err := s.queries.GetChannel(ctx, sqlcgen.GetChannelParams{
		ID:    id,
		OrgID: orgID(ctx),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Channel{}, ErrNotFound
	}
	if err != nil {
		return Channel{}, err
	}
	return mapChannelRow(row), nil
}

// CreateChannel validates and inserts a new sales channel.
func (s *PostgresStore) CreateChannel(ctx context.Context, input CreateChannelInput) (Channel, error) {
	name, err := validateChannelState(input.Kind, input.Name, input.PartyID, input.CommissionBasisPoints, input.SettlementDelayDays)
	if err != nil {
		return Channel{}, err
	}
	active := true
	if input.IsActive != nil {
		active = *input.IsActive
	}
	row, err := s.queries.InsertChannel(ctx, sqlcgen.InsertChannelParams{
		ID:                    uuid.New(),
		OrgID:                 orgID(ctx),
		Kind:                  string(input.Kind),
		Name:                  name,
		PartyID:               toNullUUID(input.PartyID),
		CommissionBasisPoints: toNullInt32(input.CommissionBasisPoints),
		SettlementDelayDays:   toNullInt32(input.SettlementDelayDays),
		IsActive:              active,
	})
	if err != nil {
		return Channel{}, err
	}
	return mapChannelRow(row), nil
}

// UpdateChannel partially updates an existing sales channel inside a transaction.
func (s *PostgresStore) UpdateChannel(ctx context.Context, id uuid.UUID, input UpdateChannelInput) (Channel, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Channel{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var current sqlcgen.SalesChannel
	err = tx.QueryRowContext(ctx, `
		SELECT id, org_id, kind, name, party_id, commission_basis_points, settlement_delay_days, is_active, created_at, updated_at
		FROM sales.channels
		WHERE id = $1 AND org_id = $2
		FOR UPDATE`, id, org).Scan(
		&current.ID,
		&current.OrgID,
		&current.Kind,
		&current.Name,
		&current.PartyID,
		&current.CommissionBasisPoints,
		&current.SettlementDelayDays,
		&current.IsActive,
		&current.CreatedAt,
		&current.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Channel{}, ErrNotFound
	}
	if err != nil {
		return Channel{}, err
	}

	merged := mapChannelRow(current)
	if input.Kind != nil {
		merged.Kind = *input.Kind
	}
	if input.Name != nil {
		merged.Name = *input.Name
	}
	if input.SetPartyID {
		merged.PartyID = input.PartyID
	}
	if input.SetCommissionBasisPoints {
		merged.CommissionBasisPoints = input.CommissionBasisPoints
	}
	if input.SetSettlementDelayDays {
		merged.SettlementDelayDays = input.SettlementDelayDays
	}
	if input.IsActive != nil {
		merged.IsActive = *input.IsActive
	}

	name, err := validateChannelState(merged.Kind, merged.Name, merged.PartyID, merged.CommissionBasisPoints, merged.SettlementDelayDays)
	if err != nil {
		return Channel{}, err
	}

	qtx := s.queries.WithTx(tx)
	updated, err := qtx.UpdateChannel(ctx, sqlcgen.UpdateChannelParams{
		ID:                    id,
		OrgID:                 org,
		Kind:                  string(merged.Kind),
		Name:                  name,
		PartyID:               toNullUUID(merged.PartyID),
		CommissionBasisPoints: toNullInt32(merged.CommissionBasisPoints),
		SettlementDelayDays:   toNullInt32(merged.SettlementDelayDays),
		IsActive:              merged.IsActive,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Channel{}, ErrNotFound
	}
	if err != nil {
		return Channel{}, err
	}
	if err := tx.Commit(); err != nil {
		return Channel{}, err
	}
	return mapChannelRow(updated), nil
}
