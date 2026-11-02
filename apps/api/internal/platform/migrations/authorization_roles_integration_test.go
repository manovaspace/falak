package migrations_test

import (
	"testing"

	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

// TestAuthorizationRoleAssignmentCopy proves the expand migration copies the
// legacy role assignments into the organization-scoped table with an
// organization-wide scope. The Down/Up pair exercises the real migration, not
// a copy of its SQL.
func TestAuthorizationRoleAssignmentCopy(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	for _, grant := range []struct{ subject, role string }{
		{"copy-admin", "admin"},
		{"copy-supervisor", "supervisor"},
		{"copy-admin", "staff"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.fryto_user_roles(subject_id,role,assigned_by,org_id) VALUES($1,$2,'test',$3)`, grant.subject, grant.role, config.DefaultOrganizationID); err != nil {
			t.Fatalf("insert legacy assignment: %v", err)
		}
	}
	// A legacy row without an organization is not visible to a tenant and must
	// not be copied.
	if _, err := db.Exec(`INSERT INTO identity.fryto_user_roles(subject_id,role,assigned_by) VALUES('copy-unowned','staff','test')`); err != nil {
		t.Fatalf("insert unowned legacy assignment: %v", err)
	}

	// Roll back every migration after the authorization expand step (the
	// location-scope index and entitlements), then the expand step itself, so
	// the Up section copies the legacy rows again. A loop keeps the test
	// correct when a later migration is added.
	for {
		var current int64
		if err := db.QueryRow(`SELECT COALESCE(MAX(version_id), 0) FROM ` + goose.TableName() + ` WHERE is_applied = TRUE`).Scan(&current); err != nil {
			t.Fatal(err)
		}
		if current < 21 {
			break
		}
		if err := migrations.Down(db); err != nil {
			t.Fatalf("roll back migration %d: %v", current, err)
		}
	}
	if err := migrations.Up(db); err != nil {
		t.Fatalf("re-apply the authorization migrations: %v", err)
	}

	rows, err := db.Query(`
		SELECT subject, role_key, scope_type, scope_id
		FROM identity.role_assignments
		WHERE org_id = $1
		ORDER BY subject, role_key`, config.DefaultOrganizationID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	type assignment struct {
		subject, role, scopeType, scopeID string
	}
	var got []assignment
	for rows.Next() {
		var item assignment
		if err := rows.Scan(&item.subject, &item.role, &item.scopeType, &item.scopeID); err != nil {
			t.Fatal(err)
		}
		got = append(got, item)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	want := []assignment{
		{subject: "copy-admin", role: "admin"},
		{subject: "copy-admin", role: "staff"},
		{subject: "copy-supervisor", role: "supervisor"},
	}
	if len(got) != len(want) {
		t.Fatalf("copied assignments = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("copied assignment %d = %+v, want %+v", i, got[i], want[i])
		}
	}

	var unowned int
	if err := db.QueryRow(`SELECT COUNT(*) FROM identity.role_assignments WHERE subject = 'copy-unowned'`).Scan(&unowned); err != nil {
		t.Fatal(err)
	}
	if unowned != 0 {
		t.Fatalf("copied %d assignments without an organization, want 0", unowned)
	}
}
