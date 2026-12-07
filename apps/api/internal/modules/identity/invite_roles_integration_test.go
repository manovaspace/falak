package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// scanInOrg reads one row inside a transaction bound to org, so the forced
// row-level security policy applies to the read.
func scanInOrg(t *testing.T, db *sql.DB, org uuid.UUID, dest any, query string, args ...any) {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), org)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := tx.QueryRowContext(ctx, query, args...).Scan(dest); err != nil {
		t.Fatalf("read in org %s: %v", org, err)
	}
}

// newInviteRoleFixture migrates a fresh database and provisions two
// organizations with the system roles.
func newInviteRoleFixture(t *testing.T) (*sql.DB, *PostgresAccessStore, uuid.UUID, uuid.UUID) {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	orgA, orgB := uuid.New(), uuid.New()
	for _, org := range []uuid.UUID{orgA, orgB} {
		if err := SyncSystemRoles(context.Background(), db, org); err != nil {
			t.Fatal(err)
		}
	}
	return db, NewPostgresAccessStore(db), orgA, orgB
}

// TestGrantInviteRolesGrantsOnceAndAuditsEachNewGrant proves an accepted
// invitation grants its role once, names the subject only when no name is
// stored, writes one audit row per new grant with the invite actor, and refuses
// a missing role.
func TestGrantInviteRolesGrantsOnceAndAuditsEachNewGrant(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	ctx := tenancy.WithOrg(context.Background(), org)

	if err := store.GrantInviteRoles(ctx, "invitee", "  Ali   Rezaei ", "staff"); err != nil {
		t.Fatalf("first grant: %v", err)
	}
	if err := store.GrantInviteRoles(ctx, "invitee", "Other Name", "staff", "staff"); err != nil {
		t.Fatalf("repeat grant: %v", err)
	}

	var name string
	scanInOrg(t, db, org, &name, `SELECT display_name FROM identity.access_subjects WHERE org_id=$1 AND subject_id='invitee'`, org)
	if name != "Ali Rezaei" {
		t.Fatalf("display name = %q, want the first normalised name", name)
	}
	var assignments, audited int
	scanInOrg(t, db, org, &assignments, `SELECT COUNT(*) FROM identity.role_assignments WHERE org_id=$1 AND subject='invitee' AND role_key='staff' AND scope_type='' AND scope_id=''`, org)
	scanInOrg(t, db, org, &audited, `SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action='assignment.granted' AND actor_subject='system:invite'`, org)
	if assignments != 1 || audited != 1 {
		t.Fatalf("assignments = %d, audit rows = %d; want one of each after a repeat", assignments, audited)
	}

	if err := store.GrantInviteRoles(ctx, "invitee", "", "nope"); !errors.Is(err, ErrRoleNotFound) {
		t.Fatalf("missing role error = %v, want ErrRoleNotFound", err)
	}
	if err := store.GrantInviteRoles(ctx, " ", "Name", "staff"); err == nil {
		t.Fatal("blank subject accepted")
	}

	// A name longer than the display-name rule is not stored.
	if err := store.GrantInviteRoles(ctx, "long-name", strings.Repeat("ع", 121), "staff"); err != nil {
		t.Fatalf("long name grant: %v", err)
	}
	var stored sql.NullString
	scanInOrg(t, db, org, &stored, `SELECT display_name FROM identity.access_subjects WHERE org_id=$1 AND subject_id='long-name'`, org)
	if stored.Valid {
		t.Fatalf("over-long display name stored: %q", stored.String)
	}
}

// TestGrantAuthEventRoleGrantsOnceWithTheAuthEventActor proves a membership
// event grants its tier role once, with the system auth-event actor, and that a
// repeated event and a second subject with the same role follow the same rules.
func TestGrantAuthEventRoleGrantsOnceWithTheAuthEventActor(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	ctx := tenancy.WithOrg(context.Background(), org)

	granted, err := store.GrantAuthEventRole(ctx, "creator", string(RoleOwner))
	if err != nil || !granted {
		t.Fatalf("first owner = %v, %v; want granted", granted, err)
	}
	granted, err = store.GrantAuthEventRole(ctx, "creator", string(RoleOwner))
	if err != nil || granted {
		t.Fatalf("repeated owner event = %v, %v; want a no-op", granted, err)
	}
	granted, err = store.GrantAuthEventRole(ctx, "second-owner", string(RoleOwner))
	if err != nil || !granted {
		t.Fatalf("second owner = %v, %v; want granted", granted, err)
	}
	var audited int
	scanInOrg(t, db, org, &audited, `SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action='assignment.granted' AND actor_subject='system:auth-event'`, org)
	if audited != 2 {
		t.Fatalf("auth-event grant rows = %d, want 2 (one per new grant)", audited)
	}
}

// TestInviteRolesAreIsolatedByOrganization proves a stored invitation role is
// visible and deletable only in its own organization, and that the forced
// row-level security policy refuses a row written for another organization. The
// reads and writes run as a non-owner role: the owning superuser bypasses RLS.
func TestInviteRolesAreIsolatedByOrganization(t *testing.T) {
	db, store, orgA, orgB := newInviteRoleFixture(t)
	ctx := context.Background()
	ctxA := tenancy.WithOrg(ctx, orgA)
	ctxB := tenancy.WithOrg(ctx, orgB)

	if err := store.PutInviteRole(ctxA, "inv-1", "staff", "owner-sub"); err != nil {
		t.Fatal(err)
	}
	if err := store.PutInviteRole(ctxB, "inv-1", "staff", "owner-sub"); err != nil {
		t.Fatalf("same id in B: %v", err)
	}

	role := "falak_invite_rls_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	for _, statement := range []string{
		fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA identity TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, INSERT, DELETE ON identity.invite_roles TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT ON identity.roles TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT ON identity.role_amount_limits TO "%s"`, role),
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	t.Cleanup(func() {
		for _, statement := range []string{
			fmt.Sprintf(`DROP OWNED BY "%s"`, role),
			fmt.Sprintf(`DROP ROLE IF EXISTS "%s"`, role),
		} {
			_, _ = db.ExecContext(context.Background(), statement)
		}
	})

	// Pin the only pooled connection to the role for the rest of the test.
	db.SetMaxOpenConns(1)
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`SET ROLE "%s"`, role)); err != nil {
		t.Fatal(err)
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		reset, err := db.Conn(context.Background())
		if err == nil {
			_, _ = reset.ExecContext(context.Background(), `RESET ROLE`)
			_ = reset.Close()
		}
	})

	roles, err := store.InviteRoles(ctxA, []string{"inv-1", "missing"})
	if err != nil || len(roles) != 1 || roles["inv-1"] != "staff" {
		t.Fatalf("roles in A = %v, %v; want inv-1 -> staff", roles, err)
	}
	roles, err = store.InviteRoles(ctxB, []string{"inv-1"})
	if err != nil || roles["inv-1"] != "staff" || len(roles) != 1 {
		t.Fatalf("roles in B = %v, %v; want its own inv-1 -> staff", roles, err)
	}

	// A delete in B leaves the row of A in place.
	if err := store.DeleteInviteRole(ctxB, "inv-1"); err != nil {
		t.Fatalf("delete in B: %v", err)
	}
	roles, err = store.InviteRoles(ctxA, []string{"inv-1"})
	if err != nil || roles["inv-1"] != "staff" {
		t.Fatalf("roles in A after a delete in B = %v, %v; want the row kept", roles, err)
	}

	// The policy refuses a row written for another organization, even by a
	// direct statement that names it.
	tx, err := database.BeginTx(ctxA, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctxA, `INSERT INTO identity.invite_roles (org_id, invite_id, role_key, created_by) VALUES ($1, 'cross', 'staff', 'x')`, orgB)
	if err == nil {
		t.Fatal("a row for another organization was written under RLS")
	}
}

// TestInviteRoleRowsFollowTheRoleAndNeedTheRoleToExist proves the foreign key:
// a stored role must exist, and deleting the role removes the rows that name it.
func TestInviteRoleRowsFollowTheRoleAndNeedTheRoleToExist(t *testing.T) {
	_, store, org, _ := newInviteRoleFixture(t)
	ctx := tenancy.WithOrg(context.Background(), org)

	if err := store.PutInviteRole(ctx, "inv-missing", "no-such-role", "owner-sub"); err == nil {
		t.Fatal("a role that does not exist was stored")
	}
	if err := store.CreateRoleDefinition(ctx, RoleDefinition{Key: "auditor", Name: "Auditor"}, "owner-sub"); err != nil {
		t.Fatal(err)
	}
	if err := store.PutInviteRole(ctx, "inv-c", "auditor", "owner-sub"); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteRoleDefinition(ctx, "auditor", "owner-sub"); err != nil {
		t.Fatalf("delete the unassigned role: %v", err)
	}
	roles, err := store.InviteRoles(ctx, []string{"inv-c"})
	if err != nil || len(roles) != 0 {
		t.Fatalf("roles after the role was deleted = %v, %v; want the row cascaded away", roles, err)
	}
}
