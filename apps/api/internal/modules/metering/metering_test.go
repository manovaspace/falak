package metering_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

func setupDB(t *testing.T) (*sql.DB, *metering.PostgresStore) {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	store := metering.NewPostgresStore(db)
	return db, store
}

func makeEnvelope(t *testing.T, id string, subject string, payload any) messagebus.Envelope {
	t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	if id == "" {
		id = uuid.NewString()
	}
	env := messagebus.Envelope{
		ID:            id,
		Type:          subject,
		Timestamp:     time.Now().UTC(),
		CorrelationID: id,
		Payload:       data,
		Metadata: map[string]string{
			"source":  metering.EventSource,
			"version": metering.EventVersion,
		},
	}
	if err := env.Validate(); err != nil {
		t.Fatalf("validate envelope: %v", err)
	}
	return env
}

// TestIdempotency proves that replaying the same meter event multiple times
// is idempotent and the projection does not double-count.
func TestIdempotency(t *testing.T) {
	_, store := setupDB(t)
	ctx := context.Background()
	orgID := uuid.New()

	eventID := uuid.NewString()
	payload := metering.ExpensesCreatedPayload{
		OrgID:     orgID.String(),
		ExpenseID: uuid.NewString(),
		Delta:     1,
	}
	env := makeEnvelope(t, eventID, metering.SubjectExpensesCreated, payload)

	// Apply the event the first time.
	if err := store.ApplyEvent(ctx, env); err != nil {
		t.Fatalf("initial ApplyEvent: %v", err)
	}

	proj, err := store.GetProjection(ctx, orgID)
	if err != nil {
		t.Fatalf("GetProjection: %v", err)
	}
	if proj.Expenses != 1 {
		t.Fatalf("Expenses = %d, want 1", proj.Expenses)
	}

	// Replay the exact same event 5 times.
	for i := 0; i < 5; i++ {
		if err := store.ApplyEvent(ctx, env); err != nil {
			t.Fatalf("replay ApplyEvent iteration %d: %v", i, err)
		}
	}

	projAfter, err := store.GetProjection(ctx, orgID)
	if err != nil {
		t.Fatalf("GetProjection after replay: %v", err)
	}
	if projAfter.Expenses != 1 {
		t.Fatalf("Expenses after replay = %d, want 1 (double-counted!)", projAfter.Expenses)
	}
}

// TestProjectionSurvivesReplay simulates the outbox replaying events (at-least-once delivery)
// and verifies that the projection remains completely accurate.
func TestProjectionSurvivesReplay(t *testing.T) {
	_, store := setupDB(t)
	ctx := context.Background()
	orgID := uuid.New()

	events := []messagebus.Envelope{
		// 2 expenses
		makeEnvelope(t, uuid.NewString(), metering.SubjectExpensesCreated, metering.ExpensesCreatedPayload{
			OrgID:     orgID.String(),
			ExpenseID: uuid.NewString(),
			Delta:     1,
		}),
		makeEnvelope(t, uuid.NewString(), metering.SubjectExpensesCreated, metering.ExpensesCreatedPayload{
			OrgID:     orgID.String(),
			ExpenseID: uuid.NewString(),
			Delta:     1,
		}),
		// Active items: +1, +1, -1 = 1
		makeEnvelope(t, uuid.NewString(), metering.SubjectItemsActive, metering.ItemsActivePayload{
			OrgID:  orgID.String(),
			ItemID: uuid.NewString(),
			Delta:  1,
		}),
		makeEnvelope(t, uuid.NewString(), metering.SubjectItemsActive, metering.ItemsActivePayload{
			OrgID:  orgID.String(),
			ItemID: uuid.NewString(),
			Delta:  1,
		}),
		makeEnvelope(t, uuid.NewString(), metering.SubjectItemsActive, metering.ItemsActivePayload{
			OrgID:  orgID.String(),
			ItemID: uuid.NewString(),
			Delta:  -1,
		}),
		// Seats: +4, -1 = 3
		makeEnvelope(t, uuid.NewString(), metering.SubjectSeatsChanged, metering.SeatsChangedPayload{
			OrgID: orgID.String(),
			Delta: 4,
		}),
		makeEnvelope(t, uuid.NewString(), metering.SubjectSeatsChanged, metering.SeatsChangedPayload{
			OrgID: orgID.String(),
			Delta: -1,
		}),
		// Storage: +1048576, -524288 = 524288
		makeEnvelope(t, uuid.NewString(), metering.SubjectStorageBytes, metering.StorageBytesPayload{
			OrgID: orgID.String(),
			Bytes: 1048576,
			Delta: 1048576,
		}),
		makeEnvelope(t, uuid.NewString(), metering.SubjectStorageBytes, metering.StorageBytesPayload{
			OrgID: orgID.String(),
			Bytes: -524288,
			Delta: -524288,
		}),
	}

	// First pass: apply all events.
	for _, env := range events {
		if err := store.ApplyEvent(ctx, env); err != nil {
			t.Fatalf("first pass ApplyEvent(%s): %v", env.Type, err)
		}
	}

	// Verify projection before replay.
	proj, err := store.GetProjection(ctx, orgID)
	if err != nil {
		t.Fatalf("GetProjection: %v", err)
	}
	if proj.Expenses != 2 {
		t.Errorf("Expenses = %d, want 2", proj.Expenses)
	}
	if proj.ActiveItems != 1 {
		t.Errorf("ActiveItems = %d, want 1", proj.ActiveItems)
	}
	if proj.Seats != 3 {
		t.Errorf("Seats = %d, want 3", proj.Seats)
	}
	if proj.StorageBytes != 524288 {
		t.Errorf("StorageBytes = %d, want 524288", proj.StorageBytes)
	}

	// Replay pass: simulate outbox relaying duplicate messages in arbitrary order.
	for round := 0; round < 3; round++ {
		for i := len(events) - 1; i >= 0; i-- {
			if err := store.ApplyEvent(ctx, events[i]); err != nil {
				t.Fatalf("replay round %d event %s: %v", round, events[i].Type, err)
			}
		}
	}

	// Verify projection after replay survives intact.
	replayedProj, err := store.GetProjection(ctx, orgID)
	if err != nil {
		t.Fatalf("GetProjection after replay: %v", err)
	}
	if replayedProj.Expenses != 2 {
		t.Errorf("After replay Expenses = %d, want 2", replayedProj.Expenses)
	}
	if replayedProj.ActiveItems != 1 {
		t.Errorf("After replay ActiveItems = %d, want 1", replayedProj.ActiveItems)
	}
	if replayedProj.Seats != 3 {
		t.Errorf("After replay Seats = %d, want 3", replayedProj.Seats)
	}
	if replayedProj.StorageBytes != 524288 {
		t.Errorf("After replay StorageBytes = %d, want 524288", replayedProj.StorageBytes)
	}
}

// TestRecordUsageTxAndOutbox verifies that RecordUsageTx atomically writes to outbox,
// marks processed_events, and updates the projection.
func TestRecordUsageTxAndOutbox(t *testing.T) {
	db, store := setupDB(t)
	ctx := context.Background()
	orgID := uuid.New()
	eventID := uuid.NewString()

	tx, err := database.BeginTx(tenancy.WithOrg(ctx, orgID), db, nil)
	if err != nil {
		t.Fatalf("BeginTx: %v", err)
	}

	payload := metering.ExpensesCreatedPayload{
		OrgID:     orgID.String(),
		ExpenseID: uuid.NewString(),
		Delta:     1,
	}
	if err := metering.RecordUsageTx(ctx, tx, orgID, metering.MeterExpenses, 1, eventID, metering.SubjectExpensesCreated, payload); err != nil {
		t.Fatalf("RecordUsageTx: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	// Projection must reflect the change.
	proj, err := store.GetProjection(ctx, orgID)
	if err != nil {
		t.Fatalf("GetProjection: %v", err)
	}
	if proj.Expenses != 1 {
		t.Fatalf("Expenses = %d, want 1", proj.Expenses)
	}

	// Outbox must contain the event.
	var count int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM public.outbox_events WHERE subject = $1`,
		metering.SubjectExpensesCreated,
	).Scan(&count); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	if count != 1 {
		t.Fatalf("outbox count = %d, want 1", count)
	}

	// Replaying this event via ApplyEvent must be a no-op because RecordUsageTx
	// already inserted it into metering.processed_events.
	env := makeEnvelope(t, eventID, metering.SubjectExpensesCreated, payload)
	if err := store.ApplyEvent(ctx, env); err != nil {
		t.Fatalf("ApplyEvent on already recorded event: %v", err)
	}

	proj2, err := store.GetProjection(ctx, orgID)
	if err != nil {
		t.Fatalf("GetProjection after replay: %v", err)
	}
	if proj2.Expenses != 1 {
		t.Fatalf("Expenses = %d, want 1 (double-counted!)", proj2.Expenses)
	}
}

// TestStorageHelpers verifies RecordStorageBytesTx and RecordStorageBytes.
func TestStorageHelpers(t *testing.T) {
	db, store := setupDB(t)
	ctx := context.Background()
	orgID := uuid.New()

	if err := metering.RecordStorageBytes(ctx, db, orgID, "asset-1", 4096); err != nil {
		t.Fatalf("RecordStorageBytes: %v", err)
	}

	proj, err := store.GetProjection(ctx, orgID)
	if err != nil {
		t.Fatalf("GetProjection: %v", err)
	}
	if proj.StorageBytes != 4096 {
		t.Fatalf("StorageBytes = %d, want 4096", proj.StorageBytes)
	}

	// Now inside transaction
	tx, err := database.BeginTx(tenancy.WithOrg(ctx, orgID), db, nil)
	if err != nil {
		t.Fatalf("BeginTx: %v", err)
	}
	if err := metering.RecordStorageBytesTx(ctx, tx, orgID, "asset-2", 2048); err != nil {
		t.Fatalf("RecordStorageBytesTx: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	proj2, err := store.GetProjection(ctx, orgID)
	if err != nil {
		t.Fatalf("GetProjection: %v", err)
	}
	if proj2.StorageBytes != 6144 {
		t.Fatalf("StorageBytes = %d, want 6144", proj2.StorageBytes)
	}
}

// TestTenancyIsolation verifies that usage projections are strictly isolated per organization.
func TestTenancyIsolation(t *testing.T) {
	_, store := setupDB(t)
	ctx := context.Background()
	orgA := uuid.New()
	orgB := uuid.New()

	envA := makeEnvelope(t, uuid.NewString(), metering.SubjectSeatsChanged, metering.SeatsChangedPayload{
		OrgID: orgA.String(),
		Delta: 10,
	})
	envB := makeEnvelope(t, uuid.NewString(), metering.SubjectSeatsChanged, metering.SeatsChangedPayload{
		OrgID: orgB.String(),
		Delta: 5,
	})

	if err := store.ApplyEvent(ctx, envA); err != nil {
		t.Fatalf("ApplyEvent A: %v", err)
	}
	if err := store.ApplyEvent(ctx, envB); err != nil {
		t.Fatalf("ApplyEvent B: %v", err)
	}

	projA, err := store.GetProjection(ctx, orgA)
	if err != nil {
		t.Fatalf("GetProjection A: %v", err)
	}
	if projA.Seats != 10 {
		t.Fatalf("OrgA seats = %d, want 10", projA.Seats)
	}

	projB, err := store.GetProjection(ctx, orgB)
	if err != nil {
		t.Fatalf("GetProjection B: %v", err)
	}
	if projB.Seats != 5 {
		t.Fatalf("OrgB seats = %d, want 5", projB.Seats)
	}
}
