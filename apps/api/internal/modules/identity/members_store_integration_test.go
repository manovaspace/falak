package identity

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestMemberReadsUseSearchNormalisation runs the member store reads on a
// disposable database. An Arabic yeh in the stored name matches the Persian yeh
// typed in the search box, the same way every other Falak search matches.
func TestMemberReadsUseSearchNormalisation(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	store := NewPostgresAccessStore(db)

	named := "named-" + uuid.NewString()
	unnamed := "unnamed-" + uuid.NewString()
	if err := store.TouchSubject(ctx, unnamed); err != nil {
		t.Fatal(err)
	}
	if err := store.SetDisplayName(ctx, named, "علي رضایی"); err != nil {
		t.Fatal(err)
	}
	// ReplaceAssignment refuses a change while the organization has no admin, so
	// the fixture grants one admin first.
	if err := store.ReplaceAssignment(ctx, ReplaceAssignmentInput{
		Subject: "admin-" + uuid.NewString(), Roles: []string{"admin"}, ActorSubject: "integration-test", CanManageAdmins: true,
	}); err != nil {
		t.Fatalf("grant fixture admin: %v", err)
	}
	if err := store.ReplaceAssignment(ctx, ReplaceAssignmentInput{
		Subject: named, Roles: []string{"staff"}, ActorSubject: "integration-test", CanManageAdmins: true,
	}); err != nil {
		t.Fatal(err)
	}
	subjects := []string{named, unnamed}

	names, err := store.MemberNames(ctx, subjects)
	if err != nil {
		t.Fatal(err)
	}
	if names[named] != "علي رضایی" || names[unnamed] != "" {
		t.Fatalf("names = %v, want the name for the named subject only", names)
	}
	if _, ok := names[unnamed]; ok {
		t.Fatalf("unnamed subject present in names: %v", names)
	}

	grants, err := store.MemberGrants(ctx, subjects)
	if err != nil {
		t.Fatal(err)
	}
	if len(grants[named]) != 1 || grants[named][0].Role != "staff" || grants[named][0].ScopeType != "" {
		t.Fatalf("grants = %+v, want one organization-wide staff grant", grants[named])
	}
	if len(grants[unnamed]) != 0 {
		t.Fatalf("unnamed subject has grants: %+v", grants[unnamed])
	}

	matched, err := store.MatchMemberSubjects(ctx, subjects, "علی")
	if err != nil {
		t.Fatal(err)
	}
	if !matched[named] || matched[unnamed] {
		t.Fatalf("matched by Arabic yeh = %v, want only the named subject", matched)
	}
	matched, err = store.MatchMemberSubjects(ctx, subjects, unnamed[:10])
	if err != nil {
		t.Fatal(err)
	}
	if !matched[unnamed] {
		t.Fatalf("matched by subject prefix = %v, want the unnamed subject", matched)
	}
	matched, err = store.MatchMemberSubjects(ctx, subjects, `\%`)
	if err != nil {
		t.Fatal(err)
	}
	if len(matched) != 0 {
		t.Fatalf("escaped percent matched %v, want nothing", matched)
	}
}

// TestMemberReadsRunUnderRowLevelSecurity runs the member reads and the paged
// assignment list as a non-owner role. The identity tables force row-level
// security on app.org_id, which the superuser connection used by the other tests
// bypasses. The role is set on the one pooled connection, so every read goes
// through the store's own transactions. Without the organization-bound read
// transaction the policy sees no organization and the reads return nothing or
// fail.
func TestMemberReadsRunUnderRowLevelSecurity(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	orgCtx := tenancy.WithOrg(ctx, testutil.OrgID)
	store := NewPostgresAccessStore(db)

	named := "rls-named-" + uuid.NewString()
	if err := store.ReplaceAssignment(orgCtx, ReplaceAssignmentInput{
		Subject: "rls-admin-" + uuid.NewString(), Roles: []string{"admin"}, ActorSubject: "integration-test", CanManageAdmins: true,
	}); err != nil {
		t.Fatalf("grant fixture admin: %v", err)
	}
	if err := store.SetDisplayName(orgCtx, named, "رضا"); err != nil {
		t.Fatal(err)
	}
	if err := store.ReplaceAssignment(orgCtx, ReplaceAssignmentInput{
		Subject: named, Roles: []string{"staff"}, ActorSubject: "integration-test", CanManageAdmins: true,
	}); err != nil {
		t.Fatal(err)
	}

	role := "falak_member_rls_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	for _, statement := range []string{
		fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA identity TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT ON identity.access_subjects, identity.role_assignments, identity.role_amount_limits TO "%s"`, role),
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	t.Cleanup(func() {
		for _, statement := range []string{
			fmt.Sprintf(`REVOKE ALL ON identity.access_subjects, identity.role_assignments FROM "%s"`, role),
			fmt.Sprintf(`REVOKE USAGE ON SCHEMA identity FROM "%s"`, role),
			fmt.Sprintf(`DROP ROLE "%s"`, role),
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

	subjects := []string{named}
	names, err := store.MemberNames(orgCtx, subjects)
	if err != nil {
		t.Fatalf("MemberNames as %s: %v", role, err)
	}
	if names[named] != "رضا" {
		t.Fatalf("MemberNames as %s = %v, want the organization's name", role, names)
	}
	grants, err := store.MemberGrants(orgCtx, subjects)
	if err != nil {
		t.Fatalf("MemberGrants as %s: %v", role, err)
	}
	if len(grants[named]) != 1 {
		t.Fatalf("MemberGrants as %s = %+v, want one grant", role, grants)
	}
	matched, err := store.MatchMemberSubjects(orgCtx, subjects, "رضا")
	if err != nil {
		t.Fatalf("MatchMemberSubjects as %s: %v", role, err)
	}
	if !matched[named] {
		t.Fatalf("MatchMemberSubjects as %s = %v, want the named subject", role, matched)
	}
	page, total, err := store.ListAssignments(orgCtx, AssignmentQuery{PageSize: 50})
	if err != nil {
		t.Fatalf("ListAssignments as %s: %v", role, err)
	}
	if total == 0 || len(page) == 0 {
		t.Fatalf("ListAssignments as %s returned total %d, want the organization's accounts", role, total)
	}

	// Another organization sees none of these rows.
	otherCtx := tenancy.WithOrg(ctx, uuid.New())
	names, err = store.MemberNames(otherCtx, subjects)
	if err != nil {
		t.Fatalf("MemberNames for another organization as %s: %v", role, err)
	}
	if len(names) != 0 {
		t.Fatalf("another organization saw names %v, want none", names)
	}
}

// TestInviteContactsRoundTripKeepsStoredValues proves the accept path stores the
// invitation's phone and email on the subject, that an empty value never
// overwrites a stored one, and that member reads return the stored contact.
func TestInviteContactsRoundTripKeepsStoredValues(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	store := NewPostgresAccessStore(db)

	subject := "contact-" + uuid.NewString()
	if err := store.TouchSubject(ctx, subject); err != nil {
		t.Fatal(err)
	}
	subjects := []string{subject}

	contacts, err := store.MemberContacts(ctx, subjects)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := contacts[subject]; ok {
		t.Fatalf("contact present before any was recorded: %v", contacts)
	}

	if err := store.RecordInviteContacts(ctx, subject, "+989121234567", "sara@example.com"); err != nil {
		t.Fatalf("record both: %v", err)
	}
	// A later accept that carries only an email keeps the stored phone.
	if err := store.RecordInviteContacts(ctx, subject, "", "reza@example.com"); err != nil {
		t.Fatalf("record email only: %v", err)
	}
	// An accept with neither value writes nothing.
	if err := store.RecordInviteContacts(ctx, subject, "", ""); err != nil {
		t.Fatalf("record nothing: %v", err)
	}

	contacts, err = store.MemberContacts(ctx, subjects)
	if err != nil {
		t.Fatal(err)
	}
	want := MemberContact{Phone: "+989121234567", Email: "reza@example.com"}
	if contacts[subject] != want {
		t.Fatalf("contact = %+v, want %+v", contacts[subject], want)
	}
}
