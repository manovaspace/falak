package app_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
	"github.com/manovaspace/orbit-kit/messagebus/inproc"
)

// TestMembershipRemovedRevokesFalakGrantsOverTheBus is the end-to-end path for
// a removed Orbit membership: an auth.membership.removed envelope on the bus
// reaches the provisioning consumer, which deletes that member's Falak role
// grants in the organization, writes one assignment.removed audit row and leaves
// other members alone. A replay removes nothing and writes no second row.
func TestMembershipRemovedRevokesFalakGrantsOverTheBus(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	orgCtx := tenancy.WithOrg(ctx, testutil.OrgID)

	access := identity.NewPostgresAccessStore(db)
	// ReplaceAssignment refuses a change while the organization has no admin, so
	// the fixture grants one admin first.
	if err := access.ReplaceAssignment(orgCtx, identity.ReplaceAssignmentInput{
		Subject: "admin-" + uuid.NewString(), Roles: []string{"admin"}, ActorSubject: "integration-test", CanManageAdmins: true,
	}); err != nil {
		t.Fatalf("grant fixture admin: %v", err)
	}
	removed := "removed-" + uuid.NewString()
	kept := "kept-" + uuid.NewString()
	for _, subject := range []string{removed, kept} {
		if err := access.ReplaceAssignment(orgCtx, identity.ReplaceAssignmentInput{
			Subject: subject, Roles: []string{"staff"}, ActorSubject: "integration-test", CanManageAdmins: true,
		}); err != nil {
			t.Fatalf("grant staff to %s: %v", subject, err)
		}
	}

	store := provisioning.NewStore(db, []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance}, "pilot")
	bus := inproc.New(messagebus.Config{})
	t.Cleanup(func() { _ = bus.Close() })
	consumer := provisioning.NewConsumer(bus, store, slog.Default())
	if err := consumer.Start(ctx); err != nil {
		t.Fatalf("start consumer: %v", err)
	}

	publish := func(subjectType, status, subject string) {
		t.Helper()
		payload, err := json.Marshal(map[string]string{"org_id": testutil.OrgID.String(), "user_id": subject, "status": status})
		if err != nil {
			t.Fatal(err)
		}
		envelope := messagebus.Envelope{
			ID: uuid.NewString(), Type: subjectType, Timestamp: time.Now().UTC(),
			CorrelationID: uuid.NewString(), Payload: payload, Metadata: map[string]string{"version": "1"},
		}
		if err := bus.Publish(ctx, subjectType, envelope); err != nil {
			t.Fatalf("publish %s: %v", subjectType, err)
		}
	}
	publishRemoved := func(subject string) {
		t.Helper()
		publish(provisioning.SubjectMembershipRemoved, "removed", subject)
	}
	membershipStatus := func(subject string) string {
		t.Helper()
		var status string
		err := db.QueryRowContext(ctx,
			`SELECT status FROM identity.membership_states WHERE org_id = $1 AND subject = $2`,
			testutil.OrgID, subject).Scan(&status)
		if errors.Is(err, sql.ErrNoRows) {
			return ""
		}
		if err != nil {
			t.Fatal(err)
		}
		return status
	}
	grantCount := func(subject string) int {
		t.Helper()
		var count int
		if err := db.QueryRowContext(ctx,
			`SELECT count(*) FROM identity.role_assignments WHERE org_id = $1 AND subject = $2`,
			testutil.OrgID, subject).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
	auditCount := func(subject string) int {
		t.Helper()
		var count int
		if err := db.QueryRowContext(ctx,
			`SELECT count(*) FROM identity.iam_audit WHERE org_id = $1 AND action = $2 AND target_id = $3`,
			testutil.OrgID, identity.AuditActionAssignmentsRemoved, subject).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}

	publishRemoved(removed)
	deadline := time.Now().Add(3 * time.Second)
	for grantCount(removed) != 0 {
		if time.Now().After(deadline) {
			t.Fatal("membership.removed did not revoke the Falak grants before the deadline")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := grantCount(kept); got != 1 {
		t.Fatalf("other member's grants = %d, want 1", got)
	}
	if got := auditCount(removed); got != 1 {
		t.Fatalf("assignment.removed audit rows = %d, want 1", got)
	}

	// Replay of the same removal: no grant is left to delete, so the store
	// returns zero counts and writes no second audit row.
	replay, err := store.RemoveSubjectAssignments(ctx, testutil.OrgID, removed)
	if err != nil {
		t.Fatalf("replay removal: %v", err)
	}
	if replay.Scoped != 0 {
		t.Fatalf("replay removed %d scoped grants, want 0", replay.Scoped)
	}
	if got := auditCount(removed); got != 1 {
		t.Fatalf("audit rows after replay = %d, want 1", got)
	}

	// A suspension records the state and keeps the Falak grants: the member is
	// only refused at request time, and the roles come back on reactivation.
	suspended := "suspended-" + uuid.NewString()
	if err := access.ReplaceAssignment(orgCtx, identity.ReplaceAssignmentInput{
		Subject: suspended, Roles: []string{"staff"}, ActorSubject: "integration-test", CanManageAdmins: true,
	}); err != nil {
		t.Fatalf("grant staff to suspended member: %v", err)
	}
	publish(provisioning.SubjectMembershipSuspended, "suspended", suspended)
	deadline = time.Now().Add(3 * time.Second)
	for membershipStatus(suspended) != "suspended" {
		if time.Now().After(deadline) {
			t.Fatal("membership.suspended did not record the suspended state before the deadline")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := grantCount(suspended); got != 1 {
		t.Fatalf("suspended member's grants = %d, want 1 kept", got)
	}
	if got := auditCount(suspended); got != 0 {
		t.Fatalf("assignment.removed audit rows for suspended member = %d, want 0", got)
	}
}
