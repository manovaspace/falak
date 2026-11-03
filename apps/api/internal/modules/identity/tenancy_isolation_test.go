package identity

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var identityOtherOrg = mustOrg("2c8c9e44-5d42-4e38-9c8f-4f7b6efc8a01")

func mustOrg(value string) uuid.UUID {
	org, err := uuid.Parse(value)
	if err != nil {
		panic(err)
	}
	return org
}

// TestSameSubjectCanHoldAccessInTwoOrganizations proves the contract keys are
// organization-scoped: one Orbit subject may be a pending or assigned account
// in more than one organization, with a separate display name and role set.
func TestSameSubjectCanHoldAccessInTwoOrganizations(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := NewPostgresAccessStore(db)
	ctxA := tenancy.WithOrg(context.Background(), config.DefaultOrganizationID)
	ctxB := tenancy.WithOrg(context.Background(), identityOtherOrg)
	const subject = "shared-subject"

	if err := store.TouchSubject(ctxA, subject); err != nil {
		t.Fatalf("touch subject in organization A: %v", err)
	}
	if err := store.TouchSubject(ctxB, subject); err != nil {
		t.Fatalf("touch subject in organization B: %v", err)
	}
	if err := store.SetDisplayName(ctxA, subject, "Shared A"); err != nil {
		t.Fatalf("name subject in organization A: %v", err)
	}
	if err := store.SetDisplayName(ctxB, subject, "Shared B"); err != nil {
		t.Fatalf("name subject in organization B: %v", err)
	}
	if err := store.ReplaceAssignment(ctxA, ReplaceAssignmentInput{Subject: subject, Roles: []string{"admin"}, ActorSubject: "actor-a", CanManageAdmins: true}); err != nil {
		t.Fatalf("assign subject in organization A: %v", err)
	}
	if err := store.ReplaceAssignment(ctxB, ReplaceAssignmentInput{Subject: subject, Roles: []string{"admin"}, ActorSubject: "actor-b", CanManageAdmins: true}); err != nil {
		t.Fatalf("assign subject in organization B: %v", err)
	}

	var rows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM identity.fryto_access_subjects WHERE subject_id=$1`, subject).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 2 {
		t.Fatalf("access rows for shared subject = %d, want 2", rows)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM identity.fryto_user_roles WHERE subject_id=$1`, subject).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 2 {
		t.Fatalf("role rows for shared subject = %d, want 2", rows)
	}

	for _, test := range []struct {
		name string
		ctx  context.Context
		want string
	}{
		{name: "organization A", ctx: ctxA, want: "Shared A"},
		{name: "organization B", ctx: ctxB, want: "Shared B"},
	} {
		name, err := store.DisplayName(test.ctx, subject)
		if err != nil || name != test.want {
			t.Fatalf("%s display name = %q, err %v", test.name, name, err)
		}
		roles, err := store.Roles(test.ctx, subject)
		if err != nil || len(roles) != 1 || roles[0] != RoleAdmin {
			t.Fatalf("%s roles = %v, err %v", test.name, roles, err)
		}
	}
}

// TestOrganizationIsolation keeps access subjects and role assignments apart
// between two organizations sharing one database.
func TestOrganizationIsolation(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := NewPostgresAccessStore(db)
	ctxA := tenancy.WithOrg(context.Background(), config.DefaultOrganizationID)
	ctxB := tenancy.WithOrg(context.Background(), identityOtherOrg)

	if err := store.TouchSubject(ctxA, "subject-a"); err != nil {
		t.Fatalf("touch subject A: %v", err)
	}
	if err := store.TouchSubject(ctxB, "subject-b"); err != nil {
		t.Fatalf("touch subject B: %v", err)
	}
	if err := store.SetDisplayName(ctxA, "subject-a", "Alice A"); err != nil {
		t.Fatalf("name subject A: %v", err)
	}
	if err := store.SetDisplayName(ctxB, "subject-b", "Bob B"); err != nil {
		t.Fatalf("name subject B: %v", err)
	}
	if err := store.ReplaceAssignment(ctxA, ReplaceAssignmentInput{Subject: "subject-a", Roles: []string{"admin"}, ActorSubject: "actor-a", CanManageAdmins: true}); err != nil {
		t.Fatalf("assign subject A: %v", err)
	}
	if err := store.ReplaceAssignment(ctxB, ReplaceAssignmentInput{Subject: "subject-b", Roles: []string{"admin"}, ActorSubject: "actor-b", CanManageAdmins: true}); err != nil {
		t.Fatalf("assign subject B: %v", err)
	}

	rolesA, err := store.Roles(ctxA, "subject-a")
	if err != nil || len(rolesA) != 1 || rolesA[0] != RoleAdmin {
		t.Fatalf("organization A roles = %v, err %v", rolesA, err)
	}
	if roles, err := store.Roles(ctxA, "subject-b"); err != nil || len(roles) != 0 {
		t.Fatalf("organization A sees organization B roles = %v, err %v", roles, err)
	}
	rolesB, err := store.Roles(ctxB, "subject-b")
	if err != nil || len(rolesB) != 1 || rolesB[0] != RoleAdmin {
		t.Fatalf("organization B roles = %v, err %v", rolesB, err)
	}

	if name, err := store.DisplayName(ctxA, "subject-a"); err != nil || name != "Alice A" {
		t.Fatalf("organization A display name = %q, err %v", name, err)
	}
	if name, err := store.DisplayName(ctxA, "subject-b"); err != nil || name != "" {
		t.Fatalf("organization A sees organization B display name = %q, err %v", name, err)
	}

	subjectsA, err := store.SubjectsMatching(ctxA, "%")
	if err != nil || len(subjectsA) != 1 || subjectsA[0] != "subject-a" {
		t.Fatalf("organization A matching subjects = %v, err %v", subjectsA, err)
	}
	subjectsB, err := store.SubjectsMatching(ctxB, "%")
	if err != nil || len(subjectsB) != 1 || subjectsB[0] != "subject-b" {
		t.Fatalf("organization B matching subjects = %v, err %v", subjectsB, err)
	}

	if admin, err := store.SubjectIsAdmin(ctxA, "subject-b"); err != nil || admin {
		t.Fatalf("organization A admin check for organization B = %v, err %v", admin, err)
	}
	if admin, err := store.SubjectIsAdmin(ctxB, "subject-b"); err != nil || !admin {
		t.Fatalf("organization B admin check = %v, err %v", admin, err)
	}

	if updated, err := store.UpdateDisplayName(ctxA, "subject-b", "Cross Org"); err != nil || updated {
		t.Fatalf("cross-organization rename = %v, err %v", updated, err)
	}
	if updated, err := store.UpdateDisplayName(ctxA, "subject-a", "Alice Updated"); err != nil || !updated {
		t.Fatalf("same-organization rename = %v, err %v", updated, err)
	}

	itemsA, totalA, err := store.ListAssignments(ctxA, AssignmentQuery{PageSize: 100})
	if err != nil || totalA != 1 || len(itemsA) != 1 || itemsA[0].Subject != "subject-a" || itemsA[0].DisplayName != "Alice Updated" {
		t.Fatalf("organization A assignments = %+v, total %d, err %v", itemsA, totalA, err)
	}
	itemsB, totalB, err := store.ListAssignments(ctxB, AssignmentQuery{PageSize: 100})
	if err != nil || totalB != 1 || len(itemsB) != 1 || itemsB[0].Subject != "subject-b" || itemsB[0].DisplayName != "Bob B" {
		t.Fatalf("organization B assignments = %+v, total %d, err %v", itemsB, totalB, err)
	}
}
