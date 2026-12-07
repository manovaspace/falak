// Package metering implements ADR-055 billable usage metering and organization
// usage projections.
package metering

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// Day-one billable meters from ADR-055.
const (
	MeterSeats        = "seats"
	MeterActiveItems  = "active_items"
	MeterExpenses     = "expenses"
	MeterStorageBytes = "storage_bytes"
)

// Messagebus event subjects following {domain}.{entity}.{action}.
const (
	SubjectExpensesCreated = "meter.expenses.created"
	SubjectItemsActive     = "meter.items.active"
	SubjectSeatsChanged    = "meter.seats.changed"
	SubjectStorageBytes    = "meter.storage.bytes"
)

// Event metadata constants.
const (
	EventSource  = "falak"
	EventVersion = "1"
)

var (
	// ErrUnknownSubject is returned when an envelope subject does not match any recognized meter event.
	ErrUnknownSubject = errors.New("metering: unknown subject")
	// ErrInvalidMeter is returned when a meter name is not one of the recognized day-one meters.
	ErrInvalidMeter = errors.New("metering: invalid meter")
	// ErrInvalidOrg is returned when an organization id is nil.
	ErrInvalidOrg = errors.New("metering: invalid organization id")
)

// ExpensesCreatedPayload is emitted when an expense is created.
type ExpensesCreatedPayload struct {
	OrgID     string `json:"org_id"`
	ExpenseID string `json:"expense_id,omitempty"`
	Delta     int64  `json:"delta"`
}

// ItemsActivePayload is emitted when an inventory item becomes active or inactive.
type ItemsActivePayload struct {
	OrgID  string `json:"org_id"`
	ItemID string `json:"item_id,omitempty"`
	Delta  int64  `json:"delta"`
}

// SeatsChangedPayload is emitted when an organization's active seat count changes.
type SeatsChangedPayload struct {
	OrgID   string `json:"org_id"`
	Subject string `json:"subject,omitempty"`
	Delta   int64  `json:"delta"`
}

// StorageBytesPayload is emitted when an organization's asset storage bytes change.
type StorageBytesPayload struct {
	OrgID      string `json:"org_id"`
	ResourceID string `json:"resource_id,omitempty"`
	Bytes      int64  `json:"bytes,omitempty"`
	Delta      int64  `json:"delta"`
}

// UsageProjection is the organization's aggregated billable usage projection.
type UsageProjection struct {
	OrgID        uuid.UUID `json:"org_id"`
	Seats        int64     `json:"seats"`
	ActiveItems  int64     `json:"active_items"`
	Expenses     int64     `json:"expenses"`
	StorageBytes int64     `json:"storage_bytes"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// UsageHistoryPoint is one daily bucket of meter deltas for an organization.
type UsageHistoryPoint struct {
	Date         string `json:"date"`
	Seats        int64  `json:"seats"`
	ActiveItems  int64  `json:"active_items"`
	Expenses     int64  `json:"expenses"`
	StorageBytes int64  `json:"storage_bytes"`
}

// Store defines the interface for metering projection queries and event processing.
type Store interface {
	GetProjection(ctx context.Context, orgID uuid.UUID) (UsageProjection, error)
	GetUsageHistory(ctx context.Context, orgID uuid.UUID, from, to time.Time) ([]UsageHistoryPoint, error)
	ApplyEvent(ctx context.Context, env messagebus.Envelope) error
	RecordUsageTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, meter string, delta int64, eventID, subject string, payload any) error
}

// ValidMeter reports whether the meter name is allowed by the database constraint.
func ValidMeter(meter string) bool {
	switch meter {
	case MeterSeats, MeterActiveItems, MeterExpenses, MeterStorageBytes:
		return true
	default:
		return false
	}
}

// RecordUsageTx writes an event inside the caller's transaction to public.outbox_events,
// records the processed event for idempotency, and updates metering.org_usage_projections.
func RecordUsageTx(
	ctx context.Context,
	tx *sql.Tx,
	orgID uuid.UUID,
	meter string,
	delta int64,
	eventID string,
	subject string,
	payload any,
) error {
	if orgID == uuid.Nil {
		return ErrInvalidOrg
	}
	if !ValidMeter(meter) {
		return fmt.Errorf("%w: %q", ErrInvalidMeter, meter)
	}
	if err := messagebus.ValidateSubject(subject); err != nil {
		return fmt.Errorf("%w: %v", messagebus.ErrInvalidSubject, err)
	}
	if eventID == "" {
		eventID = uuid.NewString()
	}

	if payload == nil {
		switch meter {
		case MeterExpenses:
			payload = ExpensesCreatedPayload{OrgID: orgID.String(), Delta: delta}
		case MeterActiveItems:
			payload = ItemsActivePayload{OrgID: orgID.String(), Delta: delta}
		case MeterSeats:
			payload = SeatsChangedPayload{OrgID: orgID.String(), Delta: delta}
		case MeterStorageBytes:
			payload = StorageBytesPayload{OrgID: orgID.String(), Bytes: delta, Delta: delta}
		}
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("metering: marshal payload: %w", err)
	}

	env := messagebus.Envelope{
		ID:            eventID,
		Type:          subject,
		Timestamp:     time.Now().UTC(),
		CorrelationID: eventID,
		Payload:       payloadBytes,
		Metadata: map[string]string{
			"source":  EventSource,
			"version": EventVersion,
		},
	}
	if err := env.Validate(); err != nil {
		return fmt.Errorf("metering: validate envelope: %w", err)
	}

	// Ensure local RLS tenancy setting on this transaction.
	_ = tenancy.SetLocalOrg(tenancy.WithOrg(ctx, orgID), tx)

	// Idempotency guard: mark event processed.
	res, err := tx.ExecContext(ctx,
		`INSERT INTO metering.processed_events (envelope_id, org_id, meter, delta, processed_at)
		 VALUES ($1, $2, $3, $4, now())
		 ON CONFLICT (envelope_id) DO NOTHING`,
		eventID, orgID, meter, delta,
	)
	if err != nil {
		return fmt.Errorf("metering: insert processed event: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("metering: processed event rows affected: %w", err)
	}
	if rowsAffected == 0 {
		// Already processed; do not double count or re-insert into outbox.
		return nil
	}

	// Update the projection.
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

	// Write to outbox.
	if err := outbox.Insert(ctx, tx, subject, env); err != nil {
		return fmt.Errorf("metering: outbox insert: %w", err)
	}

	return nil
}

// RecordStorageBytesTx records a change in storage bytes for an organization within an existing transaction.
func RecordStorageBytesTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, resourceID string, deltaBytes int64) error {
	payload := StorageBytesPayload{
		OrgID:      orgID.String(),
		ResourceID: resourceID,
		Bytes:      deltaBytes,
		Delta:      deltaBytes,
	}
	return RecordUsageTx(ctx, tx, orgID, MeterStorageBytes, deltaBytes, uuid.NewString(), SubjectStorageBytes, payload)
}

// RecordStorageBytes records a change in storage bytes for an organization by opening a transaction.
func RecordStorageBytes(ctx context.Context, db *sql.DB, orgID uuid.UUID, resourceID string, deltaBytes int64) error {
	tx, err := database.BeginTx(tenancy.WithOrg(ctx, orgID), db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if err := RecordStorageBytesTx(ctx, tx, orgID, resourceID, deltaBytes); err != nil {
		return err
	}
	return tx.Commit()
}
