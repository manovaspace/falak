package provisioning

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
)

// roleGrantCount counts one subject's organization-wide grants of one role.
func roleGrantCount(t *testing.T, db *sql.DB, org uuid.UUID, subject, role string) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), `
		SELECT COUNT(*) FROM identity.role_assignments
		WHERE org_id = $1 AND subject = $2 AND role_key = $3 AND scope_type = '' AND scope_id = ''`,
		org, subject, role).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// auditCount counts audit rows of one action for one target in an organization.
func auditCount(t *testing.T, db *sql.DB, org uuid.UUID, action, actor, target string) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), `
		SELECT COUNT(*) FROM identity.iam_audit
		WHERE org_id = $1 AND action = $2 AND actor_subject = $3 AND target_id = $4`,
		org, action, actor, target).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// membershipStatus reads the stored status of one membership, or "" with no row.
func membershipStatus(t *testing.T, db *sql.DB, org uuid.UUID, subject string) string {
	t.Helper()
	var status string
	err := db.QueryRowContext(context.Background(), `
		SELECT status FROM identity.membership_states WHERE org_id = $1 AND subject = $2`, org, subject).Scan(&status)
	if err == sql.ErrNoRows {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return status
}

// seedOrg provisions one organization so its role rows exist.
func seedOrg(t *testing.T, store *Store) uuid.UUID {
	t.Helper()
	org := uuid.New()
	if err := store.ProvisionOrg(context.Background(), org); err != nil {
		t.Fatal(err)
	}
	return org
}

// TestOutOfOrderSuspensionAndReactivationConverge proves a reactivation that
// arrives before an older suspension leaves the member active.
func TestOutOfOrderSuspensionAndReactivationConverge(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if applied, err := store.SetMembershipReactivated(ctx, org, "p", t1.Add(2*time.Minute)); err != nil || !applied {
		t.Fatalf("reactivation = %v, %v", applied, err)
	}
	if applied, err := store.SetMembershipSuspended(ctx, org, "p", t1.Add(time.Minute)); err != nil || applied {
		t.Fatalf("older suspension = %v, %v; want not applied", applied, err)
	}
	if got := membershipStatus(t, db, org, "p"); got != "active" {
		t.Fatalf("status = %q, want active", got)
	}
}

// TestRemovalOlderThanAddKeepsRoles proves a stale removal, older than the add that
// granted the role, changes nothing: the role stays and no audit row is written.
func TestRemovalOlderThanAddKeepsRoles(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if _, err := store.AddMembership(ctx, org, "p", "admin", true, t1.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	removed, err := store.RemoveMembership(ctx, org, "p", t1)
	if err != nil {
		t.Fatal(err)
	}
	if removed.Applied || removed.Scoped != 0 {
		t.Fatalf("stale removal = %+v, want not applied", removed)
	}
	if got := roleGrantCount(t, db, org, "p", "admin"); got != 1 {
		t.Fatalf("admin grants after stale removal = %d, want 1", got)
	}
}

// TestRemovalDeletesRolesOnceAndReplayAuditsNothing proves the first newer removal
// deletes the roles and writes one audit row, and a replay writes nothing more.
func TestRemovalDeletesRolesOnceAndReplayAuditsNothing(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if _, err := store.AddMembership(ctx, org, "p", "admin", true, t1); err != nil {
		t.Fatal(err)
	}
	first, err := store.RemoveMembership(ctx, org, "p", t1.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if !first.Applied || first.Scoped != 1 {
		t.Fatalf("first removal = %+v, want applied with one grant deleted", first)
	}
	replay, err := store.RemoveMembership(ctx, org, "p", t1.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if replay.Applied {
		t.Fatalf("replayed removal = %+v, want not applied", replay)
	}
	if got := auditCount(t, db, org, "assignments.removed", "system:auth-event", "p"); got != 1 {
		t.Fatalf("assignment removal audit rows = %d, want 1", got)
	}
}

// TestSuspensionKeepsRoles proves a suspension sets the state and leaves the Falak
// roles in place.
func TestSuspensionKeepsRoles(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if _, err := store.AddMembership(ctx, org, "p", "admin", true, t1); err != nil {
		t.Fatal(err)
	}
	if applied, err := store.SetMembershipSuspended(ctx, org, "p", t1.Add(time.Minute)); err != nil || !applied {
		t.Fatalf("suspension = %v, %v", applied, err)
	}
	if got := membershipStatus(t, db, org, "p"); got != "suspended" {
		t.Fatalf("status = %q, want suspended", got)
	}
	if got := roleGrantCount(t, db, org, "p", "admin"); got != 1 {
		t.Fatalf("admin grants after suspension = %d, want 1", got)
	}
}

// TestAddRedeliveryGrantsOnce proves a repeated add event grants the tier role
// once and reports no new grant the second time.
func TestAddRedeliveryGrantsOnce(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	at := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	first, err := store.AddMembership(ctx, org, "p", "admin", true, at)
	if err != nil || !first.Granted {
		t.Fatalf("first add = %+v, %v; want granted", first, err)
	}
	second, err := store.AddMembership(ctx, org, "p", "admin", true, at)
	if err != nil || second.Granted {
		t.Fatalf("redelivered add = %+v, %v; want not granted", second, err)
	}
	if got := roleGrantCount(t, db, org, "p", "admin"); got != 1 {
		t.Fatalf("admin grants = %d, want 1", got)
	}
}

// TestAddAfterRemovalStaysRemoved proves an add older than a stored removal grants
// nothing and leaves the membership removed.
func TestAddAfterRemovalStaysRemoved(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if _, err := store.RemoveMembership(ctx, org, "p", t1.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	added, err := store.AddMembership(ctx, org, "p", "admin", true, t1)
	if err != nil {
		t.Fatal(err)
	}
	if added.Granted {
		t.Fatalf("add older than the removal granted a role: %+v", added)
	}
	if got := membershipStatus(t, db, org, "p"); got != "removed" {
		t.Fatalf("status = %q, want removed", got)
	}
	if got := roleGrantCount(t, db, org, "p", "admin"); got != 0 {
		t.Fatalf("admin grants = %d, want 0", got)
	}
}

// TestRoleChangedDemotionSwapsTheOwnerRoleForAdmin proves a demotion from owner to
// admin grants admin, revokes owner, and audits the revoke with the system actor.
func TestRoleChangedDemotionSwapsTheOwnerRoleForAdmin(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if _, err := store.AddMembership(ctx, org, "o1", "owner", true, t1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddMembership(ctx, org, "o2", "owner", true, t1); err != nil {
		t.Fatal(err)
	}
	change, err := store.ChangeMembershipTier(ctx, org, "o1", "admin", "owner", t1.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if !change.Applied || !change.Granted || !change.Revoked || change.KeptRole != "" {
		t.Fatalf("demotion = %+v, want applied, admin granted, owner revoked", change)
	}
	if got := roleGrantCount(t, db, org, "o1", "admin"); got != 1 {
		t.Fatalf("admin grants = %d, want 1", got)
	}
	if got := roleGrantCount(t, db, org, "o1", "owner"); got != 0 {
		t.Fatalf("owner grants = %d, want 0", got)
	}
	var revokeAudits int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM identity.iam_audit
		WHERE org_id = $1 AND action = 'assignment.revoked' AND actor_subject = 'system:auth-event'`,
		org).Scan(&revokeAudits); err != nil {
		t.Fatal(err)
	}
	if revokeAudits != 1 {
		t.Fatalf("system revoke audit rows = %d, want 1", revokeAudits)
	}
}

// TestRoleChangedKeepsTheLastOwner proves the last owner's demotion keeps the owner
// role, reports it, and still grants the new tier.
func TestRoleChangedKeepsTheLastOwner(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if _, err := store.AddMembership(ctx, org, "solo", "owner", true, t1); err != nil {
		t.Fatal(err)
	}
	change, err := store.ChangeMembershipTier(ctx, org, "solo", "admin", "owner", t1.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if change.Revoked || change.KeptRole != "owner" || !change.Granted {
		t.Fatalf("last owner demotion = %+v, want owner kept and admin granted", change)
	}
	if got := roleGrantCount(t, db, org, "solo", "owner"); got != 1 {
		t.Fatalf("owner grants = %d, want 1", got)
	}
}

// TestStaleRoleChangedIsANoOp proves an older tier event changes no role.
func TestStaleRoleChangedIsANoOp(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if _, err := store.ChangeMembershipTier(ctx, org, "p", "admin", "member", t1.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	stale, err := store.ChangeMembershipTier(ctx, org, "p", "member", "admin", t1)
	if err != nil {
		t.Fatal(err)
	}
	if stale.Applied || stale.Granted || stale.Revoked {
		t.Fatalf("stale tier change = %+v, want nothing applied", stale)
	}
	if got := roleGrantCount(t, db, org, "p", "admin"); got != 1 {
		t.Fatalf("admin grants = %d, want the admin granted by the newer event", got)
	}
}

// TestRoleChangedAfterRemovalGrantsNothing proves a newer tier event for a removed
// membership records the tier but grants no role.
func TestRoleChangedAfterRemovalGrantsNothing(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if _, err := store.RemoveMembership(ctx, org, "p", t1); err != nil {
		t.Fatal(err)
	}
	change, err := store.ChangeMembershipTier(ctx, org, "p", "admin", "", t1.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if !change.Applied || change.Granted {
		t.Fatalf("tier change after removal = %+v, want applied without a grant", change)
	}
	if got := roleGrantCount(t, db, org, "p", "admin"); got != 0 {
		t.Fatalf("admin grants = %d, want 0", got)
	}
}

// TestOrgStatusOrderingAndUnknownOrg proves org status applies only when newer,
// and an organization without a provisioning row answers not found.
func TestOrgStatusOrderingAndUnknownOrg(t *testing.T) {
	_, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if change, err := store.SetOrgStatus(ctx, org, "suspended", t1.Add(time.Minute)); err != nil || !change.Found || !change.Applied {
		t.Fatalf("suspend = %+v, %v", change, err)
	}
	if change, err := store.SetOrgStatus(ctx, org, "active", t1); err != nil || change.Applied {
		t.Fatalf("older reactivation = %+v, %v; want not applied", change, err)
	}
	if change, err := store.SetOrgStatus(ctx, org, "active", t1.Add(2*time.Minute)); err != nil || !change.Applied {
		t.Fatalf("newer reactivation = %+v, %v", change, err)
	}
	change, err := store.SetOrgStatus(ctx, uuid.New(), "suspended", t1)
	if err != nil || change.Found || change.Applied {
		t.Fatalf("unknown org = %+v, %v; want not found", change, err)
	}
}

// TestAccountStatusOrdering proves an older enable cannot re-enable a disabled
// account.
func TestAccountStatusOrdering(t *testing.T) {
	_, store := openProvisioningStore(t)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if applied, err := store.SetAccountStatus(ctx, "acct-order", "disabled", t1.Add(time.Minute)); err != nil || !applied {
		t.Fatalf("disable = %v, %v", applied, err)
	}
	if applied, err := store.SetAccountStatus(ctx, "acct-order", "active", t1); err != nil || applied {
		t.Fatalf("older enable = %v, %v; want not applied", applied, err)
	}
}

// TestRemovingTheLastOwnerRecordsRemovalAndReportsNoOwner proves an event-driven
// removal of the last owner still records the removed state, deletes the grant,
// and reports NoOwnerLeft instead of failing, so the event is acknowledged.
func TestRemovingTheLastOwnerRecordsRemovalAndReportsNoOwner(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	if _, err := store.AddMembership(ctx, org, "solo", "owner", true, t1); err != nil {
		t.Fatal(err)
	}
	removed, err := store.RemoveMembership(ctx, org, "solo", t1.Add(time.Minute))
	if err != nil {
		t.Fatalf("removal of the last owner failed: %v", err)
	}
	if !removed.Applied || !removed.NoOwnerLeft || removed.Scoped != 1 {
		t.Fatalf("removal = %+v, want applied, NoOwnerLeft and one grant deleted", removed)
	}
	if got := membershipStatus(t, db, org, "solo"); got != "removed" {
		t.Fatalf("status = %q, want removed", got)
	}
	if got := roleGrantCount(t, db, org, "solo", "owner"); got != 0 {
		t.Fatalf("owner grants = %d, want 0", got)
	}
}

// TestRemovingAnOwnerWithAnotherActingOwnerReportsNoGap proves NoOwnerLeft stays
// false when another active owner remains, and that a suspended second owner does
// not count as one who can act.
func TestRemovingAnOwnerCountsOnlyActingOwners(t *testing.T) {
	db, store := openProvisioningStore(t)
	org := seedOrg(t, store)
	ctx := context.Background()
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	for _, subject := range []string{"o1", "o2"} {
		if _, err := store.AddMembership(ctx, org, subject, "owner", true, t1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.SetMembershipSuspended(ctx, org, "o2", t1.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	removed, err := store.RemoveMembership(ctx, org, "o1", t1.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if !removed.Applied || !removed.NoOwnerLeft {
		t.Fatalf("removal with only a suspended second owner = %+v, want NoOwnerLeft", removed)
	}
	if got := roleGrantCount(t, db, org, "o2", "owner"); got != 1 {
		t.Fatalf("suspended owner keeps its grant: got %d, want 1", got)
	}

	if _, err := store.AddMembership(ctx, org, "o3", "owner", true, t1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetMembershipReactivated(ctx, org, "o2", t1.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	removed, err = store.RemoveMembership(ctx, org, "o2", t1.Add(4*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if removed.NoOwnerLeft {
		t.Fatalf("removal with an active owner o3 left = %+v, want NoOwnerLeft false", removed)
	}
}
