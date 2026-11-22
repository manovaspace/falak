package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

// TestMembershipAndAccountStatesMigrationRoundTrip proves migration 00054 adds
// the membership and account state tables, the organization status columns, the
// row-level security flags the design calls for, and that its down step removes
// them again while a second up step restores them.
func TestMembershipAndAccountStatesMigrationRoundTrip(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	configureGoose(t)
	if err := goose.UpTo(db, ".", 53); err != nil {
		t.Fatalf("migrate to 53: %v", err)
	}
	if statesExist(t, ctx, db) {
		t.Fatal("identity state tables exist before migration 54")
	}

	if err := goose.UpTo(db, ".", 54); err != nil {
		t.Fatalf("migrate to 54: %v", err)
	}
	var membershipEnabled, membershipForced, accountEnabled bool
	if err := db.QueryRowContext(ctx, `
		SELECT relrowsecurity, relforcerowsecurity FROM pg_class WHERE oid = 'identity.membership_states'::regclass`).
		Scan(&membershipEnabled, &membershipForced); err != nil {
		t.Fatalf("read membership row security: %v", err)
	}
	if !membershipEnabled || !membershipForced {
		t.Fatalf("membership_states row security enabled=%v forced=%v; want both true", membershipEnabled, membershipForced)
	}
	if err := db.QueryRowContext(ctx, `
		SELECT relrowsecurity FROM pg_class WHERE oid = 'identity.account_states'::regclass`).Scan(&accountEnabled); err != nil {
		t.Fatalf("read account row security: %v", err)
	}
	if accountEnabled {
		t.Fatal("account_states has row-level security enabled; it has no tenant column and must not")
	}

	var orgStatus string
	var orgStatusAt sql.NullTime
	if err := db.QueryRowContext(ctx, `
		SELECT status, status_at FROM provisioning.orgs LIMIT 1`).Scan(&orgStatus, &orgStatusAt); err != nil && err != sql.ErrNoRows {
		t.Fatalf("read organization status: %v", err)
	}

	if err := goose.DownTo(db, ".", 53); err != nil {
		t.Fatalf("down to 53: %v", err)
	}
	if statesExist(t, ctx, db) {
		t.Fatal("identity state tables still exist after the down step")
	}
	var columns int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = 'provisioning' AND table_name = 'orgs' AND column_name IN ('status', 'status_at')`).Scan(&columns); err != nil {
		t.Fatalf("count organization status columns: %v", err)
	}
	if columns != 0 {
		t.Fatalf("provisioning.orgs still has %d status columns after the down step", columns)
	}

	if err := goose.UpTo(db, ".", 54); err != nil {
		t.Fatalf("up again to 54: %v", err)
	}
	if !statesExist(t, ctx, db) {
		t.Fatal("identity state tables missing after the second up step")
	}
}

func statesExist(t *testing.T, ctx context.Context, db *sql.DB) bool {
	t.Helper()
	var exists bool
	if err := db.QueryRowContext(ctx, `
		SELECT to_regclass('identity.membership_states') IS NOT NULL
		   AND to_regclass('identity.account_states') IS NOT NULL`).Scan(&exists); err != nil {
		t.Fatalf("check state tables: %v", err)
	}
	return exists
}

// TestMembershipStatesRowLevelSecurityAppliesToTheRuntimeRole runs the same
// statements as the runtime role: an organization sees only its own membership
// states, a write for another organization is refused by the policy, and the
// account states table is readable without an organization.
func TestMembershipStatesRowLevelSecurityAppliesToTheRuntimeRole(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	if err := Up(db); err != nil {
		t.Fatal(err)
	}

	role := "falak_states_rls_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	for _, statement := range []string{
		fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA identity, provisioning TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE ON identity.membership_states, identity.account_states TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT ON provisioning.orgs TO "%s"`, role),
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	t.Cleanup(func() {
		for _, statement := range []string{
			fmt.Sprintf(`REVOKE ALL ON identity.membership_states, identity.account_states FROM "%s"`, role),
			fmt.Sprintf(`REVOKE ALL ON provisioning.orgs FROM "%s"`, role),
			fmt.Sprintf(`REVOKE USAGE ON SCHEMA identity, provisioning FROM "%s"`, role),
			fmt.Sprintf(`DROP ROLE "%s"`, role),
		} {
			_, _ = db.ExecContext(context.Background(), statement)
		}
	})

	orgA, orgB := uuid.New(), uuid.New()
	subject := "rls-" + uuid.NewString()
	if _, err := db.ExecContext(ctx, `
		INSERT INTO identity.membership_states (org_id, subject, status, status_at)
		VALUES ($1, $2, 'suspended', now())`, orgA, subject); err != nil {
		t.Fatalf("seed membership state: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO identity.account_states (subject, status, status_at) VALUES ($1, 'disabled', now())`, subject); err != nil {
		t.Fatalf("seed account state: %v", err)
	}

	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`SET ROLE "%s"`, role)); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), `RESET ROLE`) }()

	countIn := func(org uuid.UUID) int {
		t.Helper()
		var count int
		if err := conn.QueryRowContext(ctx, fmt.Sprintf(`SELECT set_config('app.org_id', '%s', false)`, org)).Scan(new(string)); err != nil {
			t.Fatal(err)
		}
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity.membership_states WHERE subject = $1`, subject).Scan(&count); err != nil {
			t.Fatalf("count membership states as runtime role: %v", err)
		}
		return count
	}
	if got := countIn(orgA); got != 1 {
		t.Fatalf("org A sees %d membership states, want 1", got)
	}
	if got := countIn(orgB); got != 0 {
		t.Fatalf("org B sees %d membership states of org A, want 0", got)
	}

	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`SELECT set_config('app.org_id', '%s', false)`, orgB)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, `
		INSERT INTO identity.membership_states (org_id, subject, status, status_at)
		VALUES ($1, $2, 'removed', now())`, orgA, subject+"-other"); err == nil {
		t.Fatal("org B wrote a membership state for org A; the policy must refuse it")
	}

	var accounts int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity.account_states WHERE subject = $1`, subject).Scan(&accounts); err != nil {
		t.Fatalf("read account states as runtime role: %v", err)
	}
	if accounts != 1 {
		t.Fatalf("account states visible to the runtime role = %d, want 1", accounts)
	}
}
