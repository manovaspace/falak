package metering

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// PostgresStore implements Store using PostgreSQL.
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore creates a new PostgresStore.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

var _ Store = (*PostgresStore)(nil)

// GetProjection reads the organization's aggregated usage projection.
// It sets app.org_id for RLS compliance.
func (s *PostgresStore) GetProjection(ctx context.Context, orgID uuid.UUID) (UsageProjection, error) {
	if orgID == uuid.Nil {
		return UsageProjection{}, ErrInvalidOrg
	}
	ctx = tenancy.WithOrg(ctx, orgID)

	rows, err := s.db.QueryContext(ctx,
		`SELECT meter, value, updated_at
		 FROM metering.org_usage_projections
		 WHERE org_id = $1`,
		orgID,
	)
	if err != nil {
		return UsageProjection{}, fmt.Errorf("metering: get projection: %w", err)
	}
	defer func() { _ = rows.Close() }()

	proj := UsageProjection{
		OrgID: orgID,
	}

	for rows.Next() {
		var (
			meter     string
			val       int64
			updatedAt time.Time
		)
		if err := rows.Scan(&meter, &val, &updatedAt); err != nil {
			return UsageProjection{}, fmt.Errorf("metering: scan projection: %w", err)
		}
		if updatedAt.After(proj.UpdatedAt) {
			proj.UpdatedAt = updatedAt
		}
		switch meter {
		case MeterSeats:
			proj.Seats = val
		case MeterActiveItems:
			proj.ActiveItems = val
		case MeterExpenses:
			proj.Expenses = val
		case MeterStorageBytes:
			proj.StorageBytes = val
		}
	}
	if err := rows.Err(); err != nil {
		return UsageProjection{}, fmt.Errorf("metering: read projection rows: %w", err)
	}

	return proj, nil
}

// ApplyEvent processes a meter event idempotently using metering.processed_events.
// If the event has already been processed, it returns nil without updating the projection.
func (s *PostgresStore) ApplyEvent(ctx context.Context, env messagebus.Envelope) error {
	if err := env.Validate(); err != nil {
		return fmt.Errorf("metering: invalid envelope: %w", err)
	}

	var (
		meter string
		delta int64
		orgID uuid.UUID
	)

	switch env.Type {
	case SubjectExpensesCreated:
		meter = MeterExpenses
		var p ExpensesCreatedPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return fmt.Errorf("metering: unmarshal expenses payload: %w", err)
		}
		delta = p.Delta
		if delta == 0 {
			delta = 1
		}
		id, err := uuid.Parse(p.OrgID)
		if err != nil {
			return fmt.Errorf("metering: parse org_id: %w", err)
		}
		orgID = id

	case SubjectItemsActive:
		meter = MeterActiveItems
		var p ItemsActivePayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return fmt.Errorf("metering: unmarshal items payload: %w", err)
		}
		delta = p.Delta
		id, err := uuid.Parse(p.OrgID)
		if err != nil {
			return fmt.Errorf("metering: parse org_id: %w", err)
		}
		orgID = id

	case SubjectSeatsChanged:
		meter = MeterSeats
		var p SeatsChangedPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return fmt.Errorf("metering: unmarshal seats payload: %w", err)
		}
		delta = p.Delta
		id, err := uuid.Parse(p.OrgID)
		if err != nil {
			return fmt.Errorf("metering: parse org_id: %w", err)
		}
		orgID = id

	case SubjectStorageBytes:
		meter = MeterStorageBytes
		var p StorageBytesPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return fmt.Errorf("metering: unmarshal storage payload: %w", err)
		}
		delta = p.Delta
		if delta == 0 && p.Bytes != 0 {
			delta = p.Bytes
		}
		id, err := uuid.Parse(p.OrgID)
		if err != nil {
			return fmt.Errorf("metering: parse org_id: %w", err)
		}
		orgID = id

	default:
		return fmt.Errorf("%w: %s", ErrUnknownSubject, env.Type)
	}

	if orgID == uuid.Nil {
		return ErrInvalidOrg
	}

	tx, err := database.BeginTx(tenancy.WithOrg(ctx, orgID), s.db, nil)
	if err != nil {
		return fmt.Errorf("metering: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx,
		`INSERT INTO metering.processed_events (envelope_id, org_id, meter, delta, processed_at)
		 VALUES ($1, $2, $3, $4, now())
		 ON CONFLICT (envelope_id) DO NOTHING`,
		env.ID, orgID, meter, delta,
	)
	if err != nil {
		return fmt.Errorf("metering: insert processed event: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("metering: processed event rows affected: %w", err)
	}
	if rowsAffected == 0 {
		// Already processed; idempotent no-op.
		return nil
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO metering.org_usage_projections (org_id, meter, value, updated_at)
		 VALUES ($1, $2, $3, now())
		 ON CONFLICT (org_id, meter)
		 DO UPDATE SET
		   value = metering.org_usage_projections.value + EXCLUDED.value,
		   updated_at = now()`,
		orgID, meter, delta,
	); err != nil {
		return fmt.Errorf("metering: update projection: %w", err)
	}

	return tx.Commit()
}

// RecordUsageTx delegates to the package-level RecordUsageTx function.
func (s *PostgresStore) RecordUsageTx(
	ctx context.Context,
	tx *sql.Tx,
	orgID uuid.UUID,
	meter string,
	delta int64,
	eventID string,
	subject string,
	payload any,
) error {
	return RecordUsageTx(ctx, tx, orgID, meter, delta, eventID, subject, payload)
}
