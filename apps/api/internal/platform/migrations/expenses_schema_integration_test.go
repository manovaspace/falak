package migrations

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	"github.com/pressly/goose/v3"
)

// TestExpensesSchemaAdoptionAndRollback prepares a database at the previous
// migration revision with real-shaped receipt and payment rows, applies the
// receipts schema move (00016), checks the names it leaves, proves a second 00016
// Up is a no-op, then applies the remaining migrations (00050 renames the schema
// and tables to expenses) and proves the rows are intact and reachable through
// the expenses store. Down to revision 15 returns the tables to public with the
// rows unchanged. Names asserted before revision 50 are the receipts names that
// those revisions create.
func TestExpensesSchemaAdoptionAndRollback(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 15); err != nil {
		t.Fatalf("apply previous schema revision: %v", err)
	}

	receiptID := uuid.NewString()
	paymentID := uuid.NewString()
	if _, err := db.ExecContext(ctx, `INSERT INTO fryto_access_subjects(subject_id,display_name) VALUES('schema-actor','Schema Actor')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO receipts(id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,purchase_at,uploader_subject,original_filename,media_type,file_size,object_key,due_on)
		VALUES($1,'adoption receipt','c1111111-1111-1111-1111-111111111111','IRR','toman','125.5','1255',now(),'schema-actor','receipt.pdf','application/pdf',42,$2,'2026-12-01')`,
		receiptID, "receipts/"+receiptID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO receipt_payments(id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key)
		VALUES($1,$2,'25.5','255',now(),'cash','schema-actor',$3)`, paymentID, receiptID, uuid.NewString()); err != nil {
		t.Fatal(err)
	}

	if err := goose.UpTo(db, ".", 16); err != nil {
		t.Fatalf("apply receipts schema migration: %v", err)
	}
	assertRelation(t, db, "public", "receipts", false)
	assertRelation(t, db, "receipts", "receipts", true)
	assertRelation(t, db, "receipts", "receipt_payments", true)
	assertRelation(t, db, "receipts", "receipt_categories", true)
	assertRelation(t, db, "receipts", "currencies", true)
	assertRelation(t, db, "receipts", "currency_denominations", true)
	assertRelation(t, db, "receipts", "exchange_rates", true)

	var title, paid string
	if err := db.QueryRowContext(ctx, `SELECT title FROM receipts.receipts WHERE id=$1`, receiptID).Scan(&title); err != nil {
		t.Fatalf("read moved receipt: %v", err)
	}
	if title != "adoption receipt" {
		t.Fatalf("moved receipt title = %q", title)
	}
	if err := db.QueryRowContext(ctx, `SELECT amount_minor_units::text FROM receipts.receipt_payments WHERE id=$1`, paymentID).Scan(&paid); err != nil {
		t.Fatalf("read moved payment: %v", err)
	}
	if paid != "255" {
		t.Fatalf("moved payment amount = %q, want 255", paid)
	}

	// Indexes, constraints and the append-only trigger follow their table.
	assertIndexSchema(t, db, "receipts_purchase_at_idx", "receipts")
	assertIndexSchema(t, db, "receipt_payments_active_idx", "receipts")
	assertIndexSchema(t, db, "receipts_title_trgm_idx", "receipts")
	assertConstraintSchema(t, db, "receipts_category_id_fkey", "receipts")
	assertConstraintSchema(t, db, "receipt_payments_receipt_id_fkey", "receipts")
	assertTriggerOn(t, db, "receipt_payments", "receipt_payments_append_only")

	// Apply the org_id expand and contract migrations (00019 to 00033) and the
	// reference-list, payer, receiver, version and idempotency columns (00043
	// to 00049). The store reads those columns, and they must exist before
	// the rename in 00050 moves the receipt names to expense names.
	if err := goose.UpTo(db, ".", 49); err != nil {
		t.Fatalf("apply org_id migrations: %v", err)
	}

	// Re-running the Up section is a no-op.
	up := migrationSection(t, "00016_receipts_schema.sql", "Up")
	for _, statement := range up {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("second Up failed on %q: %v", statement, err)
		}
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM receipts.receipts`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("second Up changed receipts: count=%d err=%v", count, err)
	}

	// 00050 renames the receipts schema, tables and keys to expenses. Apply the
	// remaining migrations, then read through the expenses store, which queries
	// the expenses names. A static identity port keeps this test independent of
	// the identity schema move; that adoption is covered by its own test.
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("apply migrations after the schema move: %v", err)
	}
	store := expenses.NewPostgresStore(db, schemaActorNames{})
	storeCtx := tenancy.WithOrg(ctx, testutil.OrgID)
	got, _, err := store.Expense(storeCtx, receiptID)
	if err != nil {
		t.Fatalf("store read after Up: %v", err)
	}
	if got.ID != receiptID || got.UploaderName != "Schema Actor" || len(got.Payments) != 1 {
		t.Fatalf("store read after Up = %+v", got)
	}
	if got.Payments[0].RecordedByName != "Schema Actor" {
		t.Fatalf("payment display name = %q, want Schema Actor", got.Payments[0].RecordedByName)
	}

	// Down restores the previous shape and keeps every row. The Down path runs
	// 00050 back to receipts first.
	if err := goose.DownTo(db, ".", 15); err != nil {
		t.Fatalf("roll back receipts schema migration: %v", err)
	}
	assertRelation(t, db, "public", "receipts", true)
	assertRelation(t, db, "public", "receipt_payments", true)
	assertRelation(t, db, "receipts", "receipts", false)
	assertIndexSchema(t, db, "receipts_purchase_at_idx", "public")
	if err := db.QueryRowContext(ctx, `SELECT title FROM public.receipts WHERE id=$1`, receiptID).Scan(&title); err != nil {
		t.Fatalf("read receipt after Down: %v", err)
	}
	if title != "adoption receipt" {
		t.Fatalf("receipt title after Down = %q", title)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM public.receipt_payments WHERE receipt_id=$1`, receiptID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("payments after Down: count=%d err=%v", count, err)
	}
}

// migrationSection returns the statements in one goose section, without the
// section marker or comments. The receipts schema file has no StatementBegin
// block, so splitting on semicolons is enough.
func migrationSection(t *testing.T, path, section string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")
	marker := "-- +goose " + section
	var kept []string
	inside := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == marker {
			inside = true
			continue
		}
		if inside && strings.HasPrefix(trimmed, "-- +goose ") {
			break
		}
		if !inside || strings.HasPrefix(trimmed, "--") {
			continue
		}
		kept = append(kept, line)
	}
	var statements []string
	for _, part := range strings.Split(strings.Join(kept, "\n"), ";") {
		if statement := strings.TrimSpace(part); statement != "" {
			statements = append(statements, statement)
		}
	}
	return statements
}

func assertRelation(t *testing.T, db *sql.DB, schema, table string, want bool) {
	t.Helper()
	var regclass sql.NullString
	if err := db.QueryRow(`SELECT to_regclass($1)::text`, schema+"."+table).Scan(&regclass); err != nil {
		t.Fatal(err)
	}
	if got := regclass.Valid; got != want {
		t.Fatalf("relation %s.%s exists = %t, want %t", schema, table, got, want)
	}
}

func assertIndexSchema(t *testing.T, db *sql.DB, index, want string) {
	t.Helper()
	var schema string
	if err := db.QueryRow(`SELECT schemaname FROM pg_indexes WHERE indexname=$1`, index).Scan(&schema); err != nil {
		t.Fatalf("index %s: %v", index, err)
	}
	if schema != want {
		t.Fatalf("index %s schema = %q, want %q", index, schema, want)
	}
}

func assertConstraintSchema(t *testing.T, db *sql.DB, constraint, want string) {
	t.Helper()
	var schema string
	if err := db.QueryRow(`
		SELECT n.nspname FROM pg_constraint c JOIN pg_namespace n ON n.oid=c.connamespace WHERE c.conname=$1`, constraint).Scan(&schema); err != nil {
		t.Fatalf("constraint %s: %v", constraint, err)
	}
	if schema != want {
		t.Fatalf("constraint %s schema = %q, want %q", constraint, schema, want)
	}
}

// schemaActorNames is the receipts test's display-name port. It keeps the
// receipts-schema adoption test independent of identity's own schema.
type schemaActorNames struct{}

func (schemaActorNames) DisplayNames(_ context.Context, subjects []string) (map[string]string, error) {
	names := make(map[string]string, len(subjects))
	for _, subject := range subjects {
		if subject == "schema-actor" {
			names[subject] = "Schema Actor"
		}
	}
	return names, nil
}

func assertTriggerOn(t *testing.T, db *sql.DB, table, trigger string) {
	t.Helper()
	var got string
	if err := db.QueryRow(`
		SELECT t.tgname FROM pg_trigger t
		JOIN pg_class c ON c.oid=t.tgrelid
		JOIN pg_namespace n ON n.oid=c.relnamespace
		WHERE n.nspname='receipts' AND c.relname=$1 AND t.tgname=$2`, table, trigger).Scan(&got); err != nil {
		t.Fatalf("trigger %s on %s: %v", trigger, table, err)
	}
}
