package migrations

import (
	"context"
	"database/sql"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

// TestMigration00093PayslipsUpAndDownAsNonSuperuserOwner runs 00093 as the
// database owner without BYPASSRLS: Up creates forced-RLS tables and the unique
// index, Down removes them (and the parties key it added), and Up works again.
func TestMigration00093PayslipsUpAndDownAsNonSuperuserOwner(t *testing.T) {
	configureGoose(t)
	db := testutil.OpenPostgresAsOwner(t, map[string]string{
		"falak.default_org_id": testutil.OrgID.String(),
	}, func(adminDB *sql.DB) error {
		return goose.UpTo(adminDB, ".", 90)
	})
	ctx := context.Background()

	var isSuper, bypassRLS bool
	if err := db.QueryRowContext(ctx, `SELECT rolsuper, rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&isSuper, &bypassRLS); err != nil {
		t.Fatal(err)
	}
	if isSuper || bypassRLS {
		t.Fatalf("owner role flags = (rolsuper=%t, rolbypassrls=%t), want (false, false)", isSuper, bypassRLS)
	}

	if err := goose.UpTo(db, ".", 93); err != nil {
		t.Fatalf("Up to 93 as owner: %v", err)
	}
	assertPayslipTables(t, db, true)

	if err := goose.DownTo(db, ".", 90); err != nil {
		t.Fatalf("Down to 90 as owner: %v", err)
	}
	assertPayslipTables(t, db, false)
	var keys int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM pg_constraint WHERE conname = 'engagements_org_id_id_key'`).Scan(&keys); err != nil {
		t.Fatal(err)
	}
	if keys != 0 {
		t.Fatalf("parties engagements key left behind after Down: %d", keys)
	}

	if err := goose.UpTo(db, ".", 93); err != nil {
		t.Fatalf("second Up as owner: %v", err)
	}
	assertPayslipTables(t, db, true)
}

func assertPayslipTables(t *testing.T, db *sql.DB, present bool) {
	t.Helper()
	for _, name := range []string{"people.payslips", "people.payslip_lines", "people.payslip_revisions"} {
		var forced bool
		err := db.QueryRowContext(context.Background(), `
			SELECT relforcerowsecurity FROM pg_class
			WHERE oid = to_regclass($1)`, name).Scan(&forced)
		if !present {
			if err != sql.ErrNoRows && err != nil {
				t.Fatal(err)
			}
			var exists bool
			if err := db.QueryRowContext(context.Background(), `SELECT to_regclass($1) IS NOT NULL`, name).Scan(&exists); err != nil {
				t.Fatal(err)
			}
			if exists {
				t.Fatalf("%s still exists after Down", name)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s missing after Up: %v", name, err)
		}
		if !forced {
			t.Fatalf("%s lacks FORCE ROW LEVEL SECURITY", name)
		}
	}
}
