package metering

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ErrInvalidStorageEvent reports invalid storage event metadata.
var ErrInvalidStorageEvent = errors.New("metering: invalid storage event")

// RecordStorageEventTx records one storage change with a stable event identity.
// The context organization must match orgID. The caller commits the transaction.
// Repeated event identities do not change usage or create another outbox row.
func RecordStorageEventTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, resourceID, eventID string, delta int64) error {
	if err := validateStorageTransaction(ctx, tx, orgID); err != nil {
		return err
	}
	if !validStorageIdentity(resourceID) || !validStorageIdentity(eventID) {
		return ErrInvalidStorageEvent
	}
	if err := tenancy.SetLocalOrg(ctx, tx); err != nil {
		return fmt.Errorf("metering: set storage organization: %w", err)
	}
	payload := StorageBytesPayload{
		OrgID:      orgID.String(),
		ResourceID: resourceID,
		Bytes:      delta,
		Delta:      delta,
	}
	return RecordUsageTx(ctx, tx, orgID, MeterStorageBytes, delta,
		storageEventID(orgID, "event", eventID), SubjectStorageBytes, payload)
}

// SetStorageBaselineTx reconciles stored usage with an imported object total.
// The caller must serialize initialization and prevent concurrent storage writes.
// The context organization must match orgID. The caller commits the transaction.
// Reusing baselineID never resets usage after later storage events.
func SetStorageBaselineTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, baselineID string, total int64) error {
	if err := validateStorageTransaction(ctx, tx, orgID); err != nil {
		return err
	}
	if !validStorageIdentity(baselineID) || total < 0 {
		return ErrInvalidStorageEvent
	}
	if err := tenancy.SetLocalOrg(ctx, tx); err != nil {
		return fmt.Errorf("metering: set storage organization: %w", err)
	}
	eventID := storageEventID(orgID, "baseline", baselineID)
	var processed bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM metering.processed_events
			WHERE org_id = $1 AND meter = $2 AND envelope_id = $3
		)`, orgID, MeterStorageBytes, eventID).Scan(&processed); err != nil {
		return fmt.Errorf("metering: read storage baseline event: %w", err)
	}
	if processed {
		return nil
	}

	var current int64
	err := tx.QueryRowContext(ctx, `
		SELECT value FROM metering.org_usage_projections
		WHERE org_id = $1 AND meter = $2
		FOR UPDATE`, orgID, MeterStorageBytes).Scan(&current)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("metering: read storage baseline usage: %w", err)
	}
	// A nonnegative total minus a negative projection can exceed bigint.
	const maxInt64 = int64(^uint64(0) >> 1)
	if current < 0 && total > maxInt64+current {
		return ErrInvalidStorageEvent
	}
	delta := total - current
	payload := struct {
		StorageBytesPayload
		Baseline bool  `json:"baseline"`
		Total    int64 `json:"total_bytes"`
	}{
		StorageBytesPayload: StorageBytesPayload{OrgID: orgID.String(), ResourceID: baselineID, Bytes: total, Delta: delta},
		Baseline:            true,
		Total:               total,
	}
	return RecordUsageTx(ctx, tx, orgID, MeterStorageBytes, delta, eventID, SubjectStorageBytes, payload)
}

func validateStorageTransaction(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) error {
	contextOrg, ok := tenancy.OrgFrom(ctx)
	if !ok || orgID == uuid.Nil || contextOrg != orgID {
		return ErrInvalidOrg
	}
	if tx == nil {
		return ErrInvalidStorageEvent
	}
	return nil
}

// storageEventID converts a tenant-scoped operation into a stable envelope UUID.
// The event and baseline namespaces cannot share an envelope identity.
func storageEventID(orgID uuid.UUID, kind, identity string) string {
	return uuid.NewSHA1(orgID, []byte("storage:"+kind+":"+identity)).String()
}

func validStorageIdentity(value string) bool {
	if value == "" || len(value) > 512 || strings.TrimSpace(value) != value {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
