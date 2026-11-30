package revisions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

func setupRecorderTestSchema(t *testing.T, db *sql.DB) (*Recorder, uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	orgID := testutil.OrgID

	if _, err := db.ExecContext(ctx, `
		CREATE SCHEMA IF NOT EXISTS rev_test;
		CREATE TABLE rev_test.items (
			id uuid PRIMARY KEY,
			org_id uuid NOT NULL,
			version bigint NOT NULL DEFAULT 1,
			record_status text NOT NULL DEFAULT 'posted',
			created_by text NOT NULL DEFAULT 'seed-actor',
			title text NOT NULL,
			amount text NOT NULL,
			created_at timestamptz NOT NULL DEFAULT now(),
			UNIQUE (org_id, id)
		);
		CREATE TABLE rev_test.item_revisions (
			id uuid PRIMARY KEY,
			org_id uuid NOT NULL,
			item_id uuid NOT NULL,
			revision bigint NOT NULL CHECK (revision >= 1),
			parent_revision bigint CHECK (parent_revision IS NULL OR parent_revision >= 1),
			restored_from bigint,
			action text NOT NULL CHECK (action IN ('created','updated','restored','payment_recorded','payment_voided','voided')),
			actor_subject text NOT NULL,
			created_at timestamptz NOT NULL DEFAULT now(),
			snapshot jsonb NOT NULL,
			changes jsonb NOT NULL DEFAULT '[]'::jsonb,
			details jsonb,
			UNIQUE (org_id, item_id, revision),
			FOREIGN KEY (org_id, item_id) REFERENCES rev_test.items (org_id, id)
		);
	`); err != nil {
		t.Fatalf("create recorder test schema: %v", err)
	}

	rec, err := NewRecorder(Config{
		EntityTable:         "rev_test.items",
		RevisionTable:       "rev_test.item_revisions",
		EntityIDColumn:      "item_id",
		BaselineActorColumn: "created_by",
		StatusColumn:        "record_status",
		ExcludedStatuses:    []string{"draft"},
		TerminalStatuses:    []string{"void"},
	})
	if err != nil {
		t.Fatalf("NewRecorder: %v", err)
	}
	return rec, orgID
}

func TestRecorderExpectedVersionConflict(t *testing.T) {
	db := testutil.OpenPostgres(t)
	rec, orgID := setupRecorderTestSchema(t, db)
	ctx := context.Background()

	itemID := uuid.New()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO rev_test.items(id, org_id, version, record_status, created_by, title, amount)
		VALUES($1, $2, 1, 'posted', 'creator-1', 'v1 title', '100')`,
		itemID, orgID,
	); err != nil {
		t.Fatal(err)
	}
	createdSnap := map[string]any{"title": "v1 title", "amount": "100"}
	if _, err := rec.Record(ctx, tx, RecordInput{
		OrgID:           orgID,
		EntityID:        itemID,
		Action:          ActionCreated,
		Actor:           "creator-1",
		After:           createdSnap,
		RecordUnchanged: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	// Advance the entity to version 2 via a valid edit.
	tx2, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	v1 := 1
	v2Snap := map[string]any{"title": "v2 title", "amount": "150"}
	res, err := rec.Record(ctx, tx2, RecordInput{
		OrgID:           orgID,
		EntityID:        itemID,
		ExpectedVersion: &v1,
		Action:          ActionUpdated,
		Actor:           "editor-1",
		Before:          createdSnap,
		After:           v2Snap,
	})
	if err != nil {
		t.Fatalf("valid update Record: %v", err)
	}
	if !res.Changed || res.Version != 2 || len(res.Changes) != 2 {
		t.Fatalf("unexpected result = %+v", res)
	}
	if err := tx2.Commit(); err != nil {
		t.Fatal(err)
	}

	// Now attempt a stale write with expected_version=1 against current version=2.
	// Verify both direct error inspection and HTTP 409 status mapping, and verify
	// no revision row is inserted and version stays at 2 even if the caller commits.
	app := fiber.New()
	app.Put("/items/:id", func(c fiber.Ctx) error {
		txStale, txErr := db.BeginTx(c.Context(), nil)
		if txErr != nil {
			return txErr
		}
		defer func() { _ = txStale.Rollback() }()

		staleVersion := 1
		_, recErr := rec.Record(c.Context(), txStale, RecordInput{
			OrgID:           orgID,
			EntityID:        itemID,
			ExpectedVersion: &staleVersion,
			Action:          ActionUpdated,
			Actor:           "stale-editor",
			Before:          createdSnap,
			After:           map[string]any{"title": "stale overwrite", "amount": "999"},
		})
		if recErr != nil {
			var conflict *VersionConflictError
			if errors.As(recErr, &conflict) {
				return c.Status(conflict.HTTPStatus()).JSON(fiber.Map{
					"error":    "version_conflict",
					"expected": conflict.Expected,
					"current":  conflict.Current,
				})
			}
			return recErr
		}
		return txStale.Commit()
	})

	req := httptest.NewRequest(http.MethodPut, "/items/"+itemID.String(), nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("stale write status = %d, want 409", resp.StatusCode)
	}
	var errBody struct {
		Error    string `json:"error"`
		Expected int    `json:"expected"`
		Current  int    `json:"current"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatal(err)
	}
	if errBody.Error != "version_conflict" || errBody.Expected != 1 || errBody.Current != 2 {
		t.Fatalf("unexpected conflict body = %+v", errBody)
	}

	// Also prove directly in a committed tx that even if a caller called Commit()
	// after ignoring the error (which shouldn't happen), Record returned before
	// inserting any revision or bumping version.
	tx3, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	stale := 1
	_, conflictErr := rec.Record(ctx, tx3, RecordInput{
		OrgID:           orgID,
		EntityID:        itemID,
		ExpectedVersion: &stale,
		Action:          ActionUpdated,
		Actor:           "stale-editor",
		Before:          v2Snap,
		After:           map[string]any{"title": "stale overwrite", "amount": "999"},
	})
	if !errors.Is(conflictErr, ErrVersionConflict) {
		t.Fatalf("err = %v, want ErrVersionConflict", conflictErr)
	}
	var conflict *VersionConflictError
	if !errors.As(conflictErr, &conflict) || conflict.HTTPStatus() != http.StatusConflict {
		t.Fatalf("conflict = %+v, want HTTP 409", conflict)
	}
	if err := tx3.Commit(); err != nil {
		t.Fatal(err)
	}

	var currentVersion, revCount int
	if err := db.QueryRowContext(ctx, `SELECT version FROM rev_test.items WHERE org_id=$1 AND id=$2`, orgID, itemID).Scan(&currentVersion); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM rev_test.item_revisions WHERE org_id=$1 AND item_id=$2`, orgID, itemID).Scan(&revCount); err != nil {
		t.Fatal(err)
	}
	if currentVersion != 2 || revCount != 2 {
		t.Fatalf("after conflict: version=%d revCount=%d, want version=2 revCount=2", currentVersion, revCount)
	}
}

func TestRecorderBaselineNoopAndTerminalStatus(t *testing.T) {
	db := testutil.OpenPostgres(t)
	rec, orgID := setupRecorderTestSchema(t, db)
	ctx := context.Background()

	// Pre-history row (zero revision rows at version 1) synthesizes baseline revision 1
	// on first edit and bumps to revision 2.
	legacyID := uuid.New()
	createdAt := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
	if _, err := db.ExecContext(ctx, `
		INSERT INTO rev_test.items(id, org_id, version, record_status, created_by, title, amount, created_at)
		VALUES($1, $2, 1, 'posted', 'legacy-user', 'legacy', '50', $3)`,
		legacyID, orgID, createdAt,
	); err != nil {
		t.Fatal(err)
	}

	// No-op edit appends nothing and keeps revision count at 0.
	txNoop, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	before := map[string]any{"title": "legacy", "amount": "50"}
	resNoop, err := rec.Record(ctx, txNoop, RecordInput{
		OrgID:    orgID,
		EntityID: legacyID,
		Action:   ActionUpdated,
		Actor:    "editor-1",
		Before:   before,
		After:    map[string]any{"title": "legacy", "amount": "50"},
	})
	if err != nil {
		t.Fatalf("noop Record: %v", err)
	}
	if resNoop.Changed || resNoop.Version != 1 {
		t.Fatalf("noop result = %+v, want unchanged at version 1", resNoop)
	}
	if err := txNoop.Commit(); err != nil {
		t.Fatal(err)
	}

	// Real edit writes baseline revision 1 (legacy-user) + revision 2 (editor-1).
	txEdit, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	after := map[string]any{"title": "legacy edited", "amount": "75"}
	resEdit, err := rec.Record(ctx, txEdit, RecordInput{
		OrgID:    orgID,
		EntityID: legacyID,
		Action:   ActionUpdated,
		Actor:    "editor-1",
		Before:   before,
		After:    after,
	})
	if err != nil {
		t.Fatalf("edit Record: %v", err)
	}
	if !resEdit.Changed || resEdit.Version != 2 {
		t.Fatalf("edit result = %+v, want version 2", resEdit)
	}
	if err := txEdit.Commit(); err != nil {
		t.Fatal(err)
	}

	var rev1Actor string
	if err := db.QueryRowContext(ctx, `SELECT actor_subject FROM rev_test.item_revisions WHERE org_id=$1 AND item_id=$2 AND revision=1`, orgID, legacyID).Scan(&rev1Actor); err != nil {
		t.Fatal(err)
	}
	if rev1Actor != "legacy-user" {
		t.Fatalf("baseline actor = %q, want legacy-user", rev1Actor)
	}

	// Mark void and verify terminal status blocks further revisions.
	if _, err := db.ExecContext(ctx, `UPDATE rev_test.items SET record_status='void' WHERE org_id=$1 AND id=$2`, orgID, legacyID); err != nil {
		t.Fatal(err)
	}
	txVoid, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = txVoid.Rollback() }()
	_, err = rec.Record(ctx, txVoid, RecordInput{
		OrgID:    orgID,
		EntityID: legacyID,
		Action:   ActionUpdated,
		Actor:    "editor-2",
		Before:   after,
		After:    map[string]any{"title": "blocked"},
	})
	if !errors.Is(err, ErrTerminalState) {
		t.Fatalf("terminal Record err = %v, want ErrTerminalState", err)
	}
}

func TestMaskMapAndChanges(t *testing.T) {
	rules := map[string]MaskMode{
		"salary":      MaskRedact,
		"national_id": MaskLast4,
	}
	snapshot := map[string]any{
		"title": "Payroll",
		"extras": map[string]any{
			"salary":      "25000000",
			"national_id": "0012345678",
			"note":        "keep",
		},
	}
	masked := MaskMap(snapshot, rules)
	extras := masked["extras"].(map[string]any)
	if extras["salary"] != RedactedPlaceholder {
		t.Fatalf("salary = %v, want %q", extras["salary"], RedactedPlaceholder)
	}
	if extras["national_id"] != "****5678" {
		t.Fatalf("national_id = %v, want ****5678", extras["national_id"])
	}
	if extras["note"] != "keep" {
		t.Fatalf("note = %v, want keep", extras["note"])
	}
	// Original map must stay untouched.
	if snapshot["extras"].(map[string]any)["salary"] != "25000000" {
		t.Fatal("MaskMap mutated input snapshot")
	}

	changes := []Change{
		{Field: "salary", Before: "100", After: "200"},
		{Field: "extras", Before: map[string]any{"national_id": "0011223344"}, After: map[string]any{"national_id": "0099887766"}},
	}
	maskedChanges := MaskChanges(changes, rules)
	if maskedChanges[0].Before != RedactedPlaceholder || maskedChanges[0].After != RedactedPlaceholder {
		t.Fatalf("masked salary change = %+v", maskedChanges[0])
	}
	if maskedChanges[1].Before.(map[string]any)["national_id"] != "****3344" ||
		maskedChanges[1].After.(map[string]any)["national_id"] != "****7766" {
		t.Fatalf("masked extras change = %+v", maskedChanges[1])
	}
}

func TestNewRecorderRejectsInvalidIdentifiers(t *testing.T) {
	for _, cfg := range []Config{
		{EntityTable: "expenses", RevisionTable: "expenses.expense_revisions", EntityIDColumn: "expense_id"},
		{EntityTable: "expenses.expenses; DROP TABLE x", RevisionTable: "expenses.expense_revisions", EntityIDColumn: "expense_id"},
		{EntityTable: "expenses.expenses", RevisionTable: "expenses.expense_revisions", EntityIDColumn: "1bad"},
	} {
		if _, err := NewRecorder(cfg); !errors.Is(err, ErrInvalidConfig) {
			t.Fatalf("NewRecorder(%+v) err = %v, want ErrInvalidConfig", cfg, err)
		}
	}
}
