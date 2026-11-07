package migrations

import (
	"context"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	"github.com/pressly/goose/v3"
)

// TestIdentitySchemaAdoptionAndRollback prepares a database at the previous
// migration revision with a role assignment and a named account, applies the
// identity schema move, proves the rows are intact and reachable through the
// store, proves a second Up is a no-op, and proves Down returns the tables to
// public with the rows unchanged.
func TestIdentitySchemaAdoptionAndRollback(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 16); err != nil {
		t.Fatalf("apply previous schema revision: %v", err)
	}

	if _, err := db.ExecContext(ctx, `INSERT INTO public.fryto_access_subjects(subject_id,display_name) VALUES('schema-admin','Schema Admin')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO public.fryto_user_roles(subject_id,role,assigned_by) VALUES('schema-admin','admin','bootstrap')`); err != nil {
		t.Fatal(err)
	}

	if err := goose.UpTo(db, ".", 17); err != nil {
		t.Fatalf("apply identity schema migration: %v", err)
	}
	assertRelation(t, db, "public", "fryto_access_subjects", false)
	assertRelation(t, db, "public", "fryto_user_roles", false)
	assertRelation(t, db, "identity", "fryto_access_subjects", true)
	assertRelation(t, db, "identity", "fryto_user_roles", true)

	var name, role string
	if err := db.QueryRowContext(ctx, `SELECT display_name FROM identity.fryto_access_subjects WHERE subject_id='schema-admin'`).Scan(&name); err != nil {
		t.Fatalf("read moved account: %v", err)
	}
	if name != "Schema Admin" {
		t.Fatalf("moved account name = %q", name)
	}
	if err := db.QueryRowContext(ctx, `SELECT role FROM identity.fryto_user_roles WHERE subject_id='schema-admin'`).Scan(&role); err != nil {
		t.Fatalf("read moved role: %v", err)
	}
	if role != "admin" {
		t.Fatalf("moved role = %q", role)
	}

	// Indexes and constraints follow their table.
	assertIndexSchema(t, db, "fryto_user_roles_role_idx", "identity")
	assertConstraintSchema(t, db, "fryto_user_roles_pkey", "identity")
	assertConstraintSchema(t, db, "fryto_access_subjects_pkey", "identity")
	assertConstraintSchema(t, db, "fryto_access_subjects_display_name_check", "identity")
	assertConstraintSchema(t, db, "fryto_user_roles_role_check", "identity")

	// The store is organization-scoped, so apply through the org_id expand step
	// before reading. The rows inserted above are backfilled to the default
	// organization by 00019.
	if err := goose.UpTo(db, ".", 20); err != nil {
		t.Fatalf("apply organization columns: %v", err)
	}

	// Re-running the Up section is a no-op.
	up := migrationSection(t, "00017_identity_schema.sql", "Up")
	for _, statement := range up {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("second Up failed on %q: %v", statement, err)
		}
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM identity.fryto_user_roles`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("second Up changed role rows: count=%d err=%v", count, err)
	}

	// The store reads the names from 00036 (identity.access_subjects and
	// identity.user_roles), so apply the latest schema before reading.
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("apply latest schema: %v", err)
	}
	storeCtx := tenancy.WithOrg(ctx, testutil.OrgID)

	// The store reads through the qualified names without a search_path.
	store := identity.NewPostgresAccessStore(db)
	roles, err := store.Roles(storeCtx, "schema-admin")
	if err != nil {
		t.Fatalf("store roles after Up: %v", err)
	}
	// 00031 backfills the owner role for the earliest admin, so the latest
	// schema reports both roles, ordered by name.
	if len(roles) != 2 || string(roles[0]) != "admin" || string(roles[1]) != "owner" {
		t.Fatalf("store roles after Up = %v", roles)
	}
	displayName, err := store.DisplayName(storeCtx, "schema-admin")
	if err != nil || displayName != "Schema Admin" {
		t.Fatalf("store display name after Up = %q, err = %v", displayName, err)
	}
	matches, err := store.SubjectsMatching(storeCtx, "%Schema%")
	if err != nil || len(matches) != 1 || matches[0] != "schema-admin" {
		t.Fatalf("store subjects after Up = %v, err = %v", matches, err)
	}

	// Down restores the previous shape and keeps every row.
	if err := goose.DownTo(db, ".", 16); err != nil {
		t.Fatalf("roll back identity schema migration: %v", err)
	}
	assertRelation(t, db, "public", "fryto_access_subjects", true)
	assertRelation(t, db, "public", "fryto_user_roles", true)
	assertRelation(t, db, "identity", "fryto_access_subjects", false)
	assertRelation(t, db, "identity", "fryto_user_roles", false)
	assertIndexSchema(t, db, "fryto_user_roles_role_idx", "public")
	if err := db.QueryRowContext(ctx, `SELECT display_name FROM public.fryto_access_subjects WHERE subject_id='schema-admin'`).Scan(&name); err != nil {
		t.Fatalf("read account after Down: %v", err)
	}
	if name != "Schema Admin" {
		t.Fatalf("account name after Down = %q", name)
	}
	// The owner row 00031 backfilled stays through its Down, so both rows remain.
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM public.fryto_user_roles WHERE subject_id='schema-admin'`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("role rows after Down: count=%d err=%v", count, err)
	}
}
