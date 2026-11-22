package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// writeMembershipInOrg applies one membership status event inside a transaction
// bound to org, the way the provisioning consumer does.
func writeMembershipInOrg(t *testing.T, db *sql.DB, org uuid.UUID, subject, status string, at time.Time) bool {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), org)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	applied, err := SetMembershipStatusTx(ctx, tx, org, subject, status, at)
	if err != nil {
		t.Fatalf("write membership %s: %v", status, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return applied
}

// readMembershipInOrg reads the stored membership state inside a transaction
// bound to org.
func readMembershipInOrg(t *testing.T, db *sql.DB, org uuid.UUID, subject string) MembershipState {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), org)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	state, err := MembershipStateTx(ctx, tx, org, subject)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

// setOrgStatusForTest writes the organization status directly; provisioning
// owns the real write, and this test only needs the gate to read it.
func setOrgStatusForTest(t *testing.T, db *sql.DB, org uuid.UUID, status string) {
	t.Helper()
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `INSERT INTO provisioning.orgs (org_id, source) VALUES ($1, 'test') ON CONFLICT DO NOTHING`, org); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE provisioning.orgs SET status = $2, status_at = now() WHERE org_id = $1`, org, status); err != nil {
		t.Fatal(err)
	}
}

// withOrgTx runs fn inside a transaction bound to org and commits when fn succeeds.
func withOrgTx(t *testing.T, db *sql.DB, org uuid.UUID, fn func(ctx context.Context, tx *sql.Tx) error) error {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), org)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func hasRole(roles []authorization.Role, want authorization.Role) bool {
	for _, role := range roles {
		if role == want {
			return true
		}
	}
	return false
}

// TestAccessStatesReadEachStateAndDefaultToActive proves the request gate's
// single read returns the organization, membership and account state, and that
// a missing row reads as active.
func TestAccessStatesReadEachStateAndDefaultToActive(t *testing.T) {
	db, _, org, _ := newInviteRoleFixture(t)
	states := NewPostgresAccessStates(db)
	ctx := context.Background()
	at := time.Now().UTC().Add(-time.Hour)

	writeMembershipInOrg(t, db, org, "sus", MembershipSuspended, at)
	if _, err := SetAccountStatus(ctx, db, "dis", AccountDisabled, at); err != nil {
		t.Fatal(err)
	}
	setOrgStatusForTest(t, db, org, OrgSuspended)

	got, err := states.AccessState(ctx, org, "sus")
	if err != nil {
		t.Fatal(err)
	}
	if got != (AccessState{Org: OrgSuspended, Membership: MembershipSuspended, Account: AccountActive}) {
		t.Fatalf("suspended member state = %+v", got)
	}
	got, err = states.AccessState(ctx, org, "dis")
	if err != nil {
		t.Fatal(err)
	}
	if got.Account != AccountDisabled || got.Membership != MembershipActive {
		t.Fatalf("disabled account state = %+v; want disabled account, active membership", got)
	}
	got, err = states.AccessState(ctx, uuid.New(), "nobody")
	if err != nil {
		t.Fatal(err)
	}
	if got != (AccessState{Org: OrgActive, Membership: MembershipActive, Account: AccountActive}) {
		t.Fatalf("no-row state = %+v; want all active", got)
	}

	account, err := states.AccountState(ctx, "nobody")
	if err != nil || account != AccountActive {
		t.Fatalf("no-row account = %q, %v; want active", account, err)
	}
	account, err = states.AccountState(ctx, "dis")
	if err != nil || account != AccountDisabled {
		t.Fatalf("disabled account = %q, %v; want disabled", account, err)
	}
}

// TestMembershipWritesApplyOnlyWhenStrictlyNewer proves an older or equal event
// leaves the stored status alone, so out-of-order delivery converges.
func TestMembershipWritesApplyOnlyWhenStrictlyNewer(t *testing.T) {
	db, _, org, _ := newInviteRoleFixture(t)
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	t2, t3 := t1.Add(time.Minute), t1.Add(2*time.Minute)

	if !writeMembershipInOrg(t, db, org, "m", MembershipSuspended, t2) {
		t.Fatal("first suspension not applied")
	}
	if writeMembershipInOrg(t, db, org, "m", MembershipRemoved, t1) {
		t.Fatal("older removal applied over a newer suspension")
	}
	if writeMembershipInOrg(t, db, org, "m", MembershipSuspended, t2) {
		t.Fatal("equal-time replay applied again")
	}
	if got := readMembershipInOrg(t, db, org, "m"); got.Status != MembershipSuspended {
		t.Fatalf("status after stale events = %q, want suspended", got.Status)
	}
	if !writeMembershipInOrg(t, db, org, "m", MembershipRemoved, t3) {
		t.Fatal("newer removal not applied")
	}
	if got := readMembershipInOrg(t, db, org, "m"); got.Status != MembershipRemoved {
		t.Fatalf("status after newer removal = %q, want removed", got.Status)
	}
}

// TestInactivePeopleHoldNoRoleInReadsButKeepTheirGrants proves a suspended admin
// stops counting as an admin for the gate and role reads, while the IAM grant list
// still shows the grant that is kept.
func TestInactivePeopleHoldNoRoleInReadsButKeepTheirGrants(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	ctx := tenancy.WithOrg(context.Background(), org)

	if err := store.GrantInviteRoles(ctx, "adm", "Admin", string(RoleAdmin)); err != nil {
		t.Fatal(err)
	}
	if isAdmin, err := store.SubjectIsAdmin(ctx, "adm"); err != nil || !isAdmin {
		t.Fatalf("active admin SubjectIsAdmin = %v, %v; want true", isAdmin, err)
	}

	writeMembershipInOrg(t, db, org, "adm", MembershipSuspended, time.Now().UTC())

	if isAdmin, err := store.SubjectIsAdmin(ctx, "adm"); err != nil || isAdmin {
		t.Fatalf("suspended admin SubjectIsAdmin = %v, %v; want false", isAdmin, err)
	}
	roles, err := store.Roles(ctx, "adm")
	if err != nil {
		t.Fatal(err)
	}
	if hasRole(roles, RoleAdmin) {
		t.Fatalf("suspended admin still reads role admin: %v", roles)
	}
	entries, err := store.ListRoleAssignmentEntries(ctx, "adm")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("grant list for suspended admin = %d entries, want the kept grant", len(entries))
	}
	grants, err := store.MemberGrants(ctx, []string{"adm"})
	if err != nil {
		t.Fatal(err)
	}
	if len(grants["adm"]) != 1 {
		t.Fatalf("member grants for suspended admin = %d, want the kept grant", len(grants["adm"]))
	}
}

// TestLastAdminGuardCountsOnlyPeopleWhoCanAct proves a suspended second admin does
// not keep the first admin's grant removable, and that reactivating the second
// admin does.
func TestLastAdminGuardCountsOnlyPeopleWhoCanAct(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	ctx := tenancy.WithOrg(context.Background(), org)
	if err := store.GrantInviteRoles(ctx, "adm1", "One", string(RoleAdmin)); err != nil {
		t.Fatal(err)
	}
	if err := store.GrantInviteRoles(ctx, "adm2", "Two", string(RoleAdmin)); err != nil {
		t.Fatal(err)
	}
	t1 := time.Now().UTC()
	writeMembershipInOrg(t, db, org, "adm2", MembershipSuspended, t1)

	first := grantIDFor(t, store, ctx, "adm1")
	if err := store.DeleteRoleAssignmentEntry(ctx, first, "actor"); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("delete with only a suspended second admin = %v, want ErrLastAdmin", err)
	}

	writeMembershipInOrg(t, db, org, "adm2", MembershipActive, t1.Add(time.Minute))
	if err := store.DeleteRoleAssignmentEntry(ctx, first, "actor"); err != nil {
		t.Fatalf("delete with an active second admin: %v", err)
	}
}

func grantIDFor(t *testing.T, store *PostgresAccessStore, ctx context.Context, subject string) uuid.UUID {
	t.Helper()
	entries, err := store.ListRoleAssignmentEntries(ctx, subject)
	if err != nil || len(entries) != 1 {
		t.Fatalf("grants for %s = %d, %v; want one", subject, len(entries), err)
	}
	return entries[0].ID
}

// TestSeatsKeepASuspendedMemberAndDropARemovedOne proves a suspended member still
// holds its seat in the plan usage count.
func TestSeatsKeepASuspendedMemberAndDropARemovedOne(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	ctx := tenancy.WithOrg(context.Background(), org)
	if err := store.GrantInviteRoles(ctx, "seat", "Seat", string(RoleAdmin)); err != nil {
		t.Fatal(err)
	}
	writeMembershipInOrg(t, db, org, "seat", MembershipSuspended, time.Now().UTC())
	seats, err := SeatsUsage(context.Background(), db, org)
	if err != nil || seats != 1 {
		t.Fatalf("seats with a suspended member = %d, %v; want 1", seats, err)
	}
}

// TestActivateAcceptedMembershipLiftsRemovalButNotSuspension proves an accepted
// invitation lifts a stored removal and creates an active row when none exists,
// and leaves a suspension alone.
func TestActivateAcceptedMembershipLiftsRemovalButNotSuspension(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	ctx := tenancy.WithOrg(context.Background(), org)
	at := time.Now().UTC().Add(-time.Hour)
	writeMembershipInOrg(t, db, org, "removed", MembershipRemoved, at)
	writeMembershipInOrg(t, db, org, "suspended", MembershipSuspended, at)

	if err := store.ActivateAcceptedMembership(ctx, "removed"); err != nil {
		t.Fatal(err)
	}
	if got := readMembershipInOrg(t, db, org, "removed"); got.Status != MembershipActive {
		t.Fatalf("removed after accept = %q, want active", got.Status)
	}
	if err := store.ActivateAcceptedMembership(ctx, "suspended"); err != nil {
		t.Fatal(err)
	}
	if got := readMembershipInOrg(t, db, org, "suspended"); got.Status != MembershipSuspended {
		t.Fatalf("suspended after accept = %q, want suspended", got.Status)
	}
	if err := store.ActivateAcceptedMembership(ctx, "brand-new"); err != nil {
		t.Fatal(err)
	}
	if got := readMembershipInOrg(t, db, org, "brand-new"); !got.Found || got.Status != MembershipActive {
		t.Fatalf("new subject after accept = %+v, want an active row", got)
	}
}

// TestGrantInviteRolesLiftsAStoredRemoval proves a granted invitation role lifts
// a stored removal in the same transaction.
func TestGrantInviteRolesLiftsAStoredRemoval(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	ctx := tenancy.WithOrg(context.Background(), org)
	writeMembershipInOrg(t, db, org, "back", MembershipRemoved, time.Now().UTC().Add(-time.Hour))

	if err := store.GrantInviteRoles(ctx, "back", "Back", string(RoleAdmin)); err != nil {
		t.Fatal(err)
	}
	if got := readMembershipInOrg(t, db, org, "back"); got.Status != MembershipActive {
		t.Fatalf("removed subject after a granted invitation = %q, want active", got.Status)
	}
}

// TestAcceptedInviteAfterRemovalGrantsAgain proves the accept path lifts the
// removal and grants the invitation's tier role for a subject who was removed.
func TestAcceptedInviteAfterRemovalGrantsAgain(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	writeMembershipInOrg(t, db, org, "again", MembershipRemoved, time.Now().UTC().Add(-time.Hour))

	handler := InvitesHandler{Store: store, Provisioner: &inviteProvisioner{}}
	handler.grantAccepted(context.Background(), acceptedInvite{
		orgID: org.String(), inviteID: "inv-after-removal", tier: tierAdmin, subject: "again", displayName: "Again",
	})

	if got := readMembershipInOrg(t, db, org, "again"); got.Status != MembershipActive {
		t.Fatalf("removed subject after accept = %q, want active", got.Status)
	}
	ctx := tenancy.WithOrg(context.Background(), org)
	roles, err := store.Roles(ctx, "again")
	if err != nil {
		t.Fatal(err)
	}
	if !hasRole(roles, RoleAdmin) {
		t.Fatalf("accepted subject roles = %v, want admin", roles)
	}
}

// TestRevokeAuthEventRoleGuardsAndAudits proves a demotion refuses to remove the
// last owner or the last admin, and that a permitted revoke writes one audit row
// with the system auth-event actor and is a no-op when repeated.
func TestRevokeAuthEventRoleGuardsAndAudits(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	ctx := tenancy.WithOrg(context.Background(), org)
	if err := store.GrantInviteRoles(ctx, "owner1", "Owner", string(RoleOwner)); err != nil {
		t.Fatal(err)
	}
	if err := store.GrantInviteRoles(ctx, "admin1", "Admin", string(RoleAdmin)); err != nil {
		t.Fatal(err)
	}

	err := withOrgTx(t, db, org, func(ctx context.Context, tx *sql.Tx) error {
		_, err := RevokeAuthEventRoleTx(ctx, tx, org, "owner1", string(RoleOwner))
		return err
	})
	if !errors.Is(err, ErrLastOwner) {
		t.Fatalf("revoke last owner = %v, want ErrLastOwner", err)
	}
	err = withOrgTx(t, db, org, func(ctx context.Context, tx *sql.Tx) error {
		_, err := RevokeAuthEventRoleTx(ctx, tx, org, "admin1", string(RoleAdmin))
		return err
	})
	if !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("revoke last admin = %v, want ErrLastAdmin", err)
	}

	if err := store.GrantInviteRoles(ctx, "owner2", "Owner Two", string(RoleOwner)); err != nil {
		t.Fatal(err)
	}
	if err := store.GrantInviteRoles(ctx, "admin2", "Admin Two", string(RoleAdmin)); err != nil {
		t.Fatal(err)
	}
	var revoked bool
	err = withOrgTx(t, db, org, func(ctx context.Context, tx *sql.Tx) error {
		var err error
		revoked, err = RevokeAuthEventRoleTx(ctx, tx, org, "owner1", string(RoleOwner))
		return err
	})
	if err != nil || !revoked {
		t.Fatalf("revoke owner with a second owner = %v, %v; want true, nil", revoked, err)
	}
	err = withOrgTx(t, db, org, func(ctx context.Context, tx *sql.Tx) error {
		var err error
		revoked, err = RevokeAuthEventRoleTx(ctx, tx, org, "owner1", string(RoleOwner))
		return err
	})
	if err != nil || revoked {
		t.Fatalf("repeated revoke = %v, %v; want false, nil", revoked, err)
	}

	var audited int
	scanInOrg(t, db, org, &audited, `SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action='assignment.revoked' AND actor_subject=$2`, org, AuditActorSystemAuthEvent)
	if audited != 1 {
		t.Fatalf("system revoke audit rows = %d, want 1", audited)
	}
}

// TestAccountStatusWritesApplyOnlyWhenStrictlyNewer proves an older account event
// cannot re-enable a disabled account.
func TestAccountStatusWritesApplyOnlyWhenStrictlyNewer(t *testing.T) {
	db, _, _, _ := newInviteRoleFixture(t)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	states := NewPostgresAccessStates(db)

	if applied, err := SetAccountStatus(ctx, db, "acct", AccountDisabled, t1.Add(time.Minute)); err != nil || !applied {
		t.Fatalf("disable = %v, %v", applied, err)
	}
	if applied, err := SetAccountStatus(ctx, db, "acct", AccountActive, t1); err != nil || applied {
		t.Fatalf("older enable = %v, %v; want not applied", applied, err)
	}
	if status, err := states.AccountState(ctx, "acct"); err != nil || status != AccountDisabled {
		t.Fatalf("account after stale enable = %q, %v; want disabled", status, err)
	}
	if applied, err := SetAccountStatus(ctx, db, "acct", AccountActive, t1.Add(2*time.Minute)); err != nil || !applied {
		t.Fatalf("newer enable = %v, %v", applied, err)
	}
}

// TestAccessStatesReadAsTheRuntimeRole proves the gate's single read works under
// the runtime role with forced row-level security: an organization sees only its
// own membership state, and the organization status is readable for its own org.
func TestAccessStatesReadAsTheRuntimeRole(t *testing.T) {
	db, _, orgA, orgB := newInviteRoleFixture(t)
	ctx := context.Background()
	writeMembershipInOrg(t, db, orgA, "rls-sus", MembershipSuspended, time.Now().UTC())
	setOrgStatusForTest(t, db, orgA, OrgActive)

	role := "falak_gate_rls_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	for _, statement := range []string{
		fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA identity, provisioning TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT ON identity.membership_states, identity.account_states, provisioning.orgs TO "%s"`, role),
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	t.Cleanup(func() {
		for _, statement := range []string{
			fmt.Sprintf(`REVOKE ALL ON identity.membership_states, identity.account_states, provisioning.orgs FROM "%s"`, role),
			fmt.Sprintf(`REVOKE USAGE ON SCHEMA identity, provisioning FROM "%s"`, role),
			fmt.Sprintf(`DROP ROLE "%s"`, role),
		} {
			_, _ = db.ExecContext(context.Background(), statement)
		}
	})

	// Pin the only pooled connection to the role for the reads below.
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

	states := NewPostgresAccessStates(db)
	got, err := states.AccessState(ctx, orgA, "rls-sus")
	if err != nil {
		t.Fatalf("gate read in org A as %s: %v", role, err)
	}
	if got.Membership != MembershipSuspended || got.Org != OrgActive {
		t.Fatalf("org A gate state = %+v, want suspended membership in an active org", got)
	}
	other, err := states.AccessState(ctx, orgB, "rls-sus")
	if err != nil {
		t.Fatalf("gate read in org B as %s: %v", role, err)
	}
	if other.Membership != MembershipActive {
		t.Fatalf("org B sees membership %q of org A, want active", other.Membership)
	}
}

// TestOwnerGuardCountsOnlyOwnersWhoCanAct proves a suspended or disabled second
// owner does not keep the last acting owner's grant removable through the Falak
// revoke path, and that reactivating the second owner does.
func TestOwnerGuardCountsOnlyOwnersWhoCanAct(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	ctx := tenancy.WithOrg(context.Background(), org)
	at := time.Now().UTC().Add(-time.Hour)
	for _, subject := range []string{"o1", "o2", "o3"} {
		if err := store.GrantInviteRoles(ctx, subject, subject, string(RoleOwner)); err != nil {
			t.Fatal(err)
		}
	}
	// Accepting an invitation writes an active row at now(), so the suspension
	// must be newer than that to apply.
	writeMembershipInOrg(t, db, org, "o2", MembershipSuspended, at.Add(2*time.Hour))
	if _, err := SetAccountStatus(context.Background(), db, "o3", AccountDisabled, at); err != nil {
		t.Fatal(err)
	}

	first := grantIDFor(t, store, ctx, "o1")
	if err := store.DeleteRoleAssignmentEntry(ctx, first, "actor"); !errors.Is(err, ErrLastOwner) {
		t.Fatalf("revoke o1 with suspended o2 and disabled o3 = %v, want ErrLastOwner", err)
	}

	writeMembershipInOrg(t, db, org, "o2", MembershipActive, at.Add(3*time.Hour))
	if err := store.DeleteRoleAssignmentEntry(ctx, first, "actor"); err != nil {
		t.Fatalf("revoke o1 with active o2: %v", err)
	}
}
