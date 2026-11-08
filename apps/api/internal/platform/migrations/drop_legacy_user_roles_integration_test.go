package migrations

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

// TestDropLegacyUserRolesRoundTrip proves 00038 retires identity.user_roles
// without losing authorization: an organization that exists only as a scoped
// role assignment is still listed, Down restores the table with its
// organization-wide system roles and row-level security, and Up can run again.
func TestDropLegacyUserRolesRoundTrip(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	configureGoose(t)
	if err := goose.UpTo(db, ".", 37); err != nil {
		t.Fatalf("apply schema revision 37: %v", err)
	}

	orgA := testutil.OrgID
	orgB := uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.access_subjects(subject_id,org_id) VALUES('a-user',$1)`, orgA); err != nil {
		t.Fatalf("insert organization A access subject: %v", err)
	}
	// Organization B is known only through role assignments and the legacy row.
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.user_roles(subject_id,role,assigned_by,org_id) VALUES('b-admin','admin','test',$1)`, orgB); err != nil {
		t.Fatalf("insert legacy role for organization B: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,'b-admin','admin')`, orgB); err != nil {
		t.Fatalf("insert scoped role for organization B: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,'a-custom','custom-x')`, orgA); err != nil {
		t.Fatalf("insert custom role assignment: %v", err)
	}
	// A system role held at one location: the legacy table held such a grant
	// as a plain (subject, role) row, so Down must restore it.
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,'a-staff','staff','location','loc-1')`, orgA); err != nil {
		t.Fatalf("insert location-scoped staff assignment: %v", err)
	}

	if err := goose.UpTo(db, ".", 38); err != nil {
		t.Fatalf("apply 00038: %v", err)
	}
	assertRelation(t, db, "identity", "user_roles", false)
	var backfill sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT to_regprocedure('identity.backfill_owner_roles()')::text`).Scan(&backfill); err != nil {
		t.Fatal(err)
	}
	if backfill.Valid {
		t.Fatalf("identity.backfill_owner_roles() still exists at 38: %s", backfill.String)
	}
	assertOrgsListed(t, db, orgA, orgB)

	if err := goose.DownTo(db, ".", 37); err != nil {
		t.Fatalf("roll back 00038: %v", err)
	}
	assertRelation(t, db, "identity", "user_roles", true)
	var rowSecurity, forceRowSecurity bool
	if err := db.QueryRowContext(ctx, `
		SELECT c.relrowsecurity, c.relforcerowsecurity
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'identity' AND c.relname = 'user_roles'`).Scan(&rowSecurity, &forceRowSecurity); err != nil {
		t.Fatal(err)
	}
	if !rowSecurity || !forceRowSecurity {
		t.Fatalf("identity.user_roles row security = %t, force = %t; want both true", rowSecurity, forceRowSecurity)
	}
	var policies int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pg_policies WHERE schemaname='identity' AND tablename='user_roles' AND policyname='tenant_isolation'`).Scan(&policies); err != nil {
		t.Fatal(err)
	}
	if policies != 1 {
		t.Fatalf("tenant_isolation policies on identity.user_roles = %d, want 1", policies)
	}

	var bAdmin int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity.user_roles WHERE subject_id='b-admin' AND role='admin' AND org_id=$1`, orgB).Scan(&bAdmin); err != nil {
		t.Fatal(err)
	}
	if bAdmin != 1 {
		t.Fatalf("restored organization B admin rows = %d, want 1", bAdmin)
	}
	var scopedStaff int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity.user_roles WHERE subject_id='a-staff' AND role='staff' AND org_id=$1`, orgA).Scan(&scopedStaff); err != nil {
		t.Fatal(err)
	}
	if scopedStaff != 1 {
		t.Fatalf("location-scoped staff grant restored as %d legacy rows, want 1", scopedStaff)
	}
	var custom int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity.user_roles WHERE subject_id='a-custom'`).Scan(&custom); err != nil {
		t.Fatal(err)
	}
	if custom != 0 {
		t.Fatalf("custom role restored into the legacy table: %d rows", custom)
	}

	for _, signature := range []string{"identity.list_authorization_orgs()", "identity.backfill_owner_roles()"} {
		var regprocedure sql.NullString
		if err := db.QueryRowContext(ctx, `SELECT to_regprocedure($1)::text`, signature).Scan(&regprocedure); err != nil {
			t.Fatal(err)
		}
		if !regprocedure.Valid {
			t.Fatalf("%s missing after Down", signature)
		}
	}

	// Up again after Down: the same schema change applies cleanly a second time.
	if err := goose.UpTo(db, ".", 38); err != nil {
		t.Fatalf("apply 00038 again: %v", err)
	}
	assertRelation(t, db, "identity", "user_roles", false)
	assertOrgsListed(t, db, orgA, orgB)
}

// assertOrgsListed checks that identity.list_authorization_orgs() returns both
// organizations, including the one that has no access subject.
func assertOrgsListed(t *testing.T, db *sql.DB, orgs ...uuid.UUID) {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), `SELECT * FROM identity.list_authorization_orgs()`)
	if err != nil {
		t.Fatalf("list authorization orgs: %v", err)
	}
	defer func() { _ = rows.Close() }()
	listed := map[uuid.UUID]bool{}
	for rows.Next() {
		var org uuid.UUID
		if err := rows.Scan(&org); err != nil {
			t.Fatal(err)
		}
		listed[org] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, org := range orgs {
		if !listed[org] {
			t.Fatalf("list_authorization_orgs() = %v, missing %s", listed, org)
		}
	}
}
