package app

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/people"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func openPeopleWithParties(t *testing.T) (*people.Store, *sql.DB) {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	return people.NewStore(db).WithParties(peoplePartyPort{store: parties.NewPostgresStore(db)}), db
}

func orgContext(org uuid.UUID) context.Context { return tenancy.WithOrg(context.Background(), org) }

func countRows(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}
	return n
}

func TestSavingEmployeesKeepsOnePartyAndEngagementEach(t *testing.T) {
	store, db := openPeopleWithParties(t)
	org := uuid.New()
	ctx := orgContext(org)

	const first = `{"schemaVersion":1,"employees":[` +
		`{"id":"emp-1","name":"Ahmad","nameFa":"احمد","position":"Cook","positionFa":"آشپز","subject":"orbit-sub-1","active":true},` +
		`{"id":"emp-2","name":"Sara","active":false}],"categories":[],"evaluations":[]}`
	saved, err := store.Put(ctx, 0, []byte(first), "manager-1")
	if err != nil {
		t.Fatalf("first save: %v", err)
	}

	if got := countRows(t, db, `SELECT COUNT(*) FROM people.employee_parties WHERE org_id = $1`, org); got != 2 {
		t.Fatalf("links after first save = %d, want 2", got)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM parties.engagements WHERE org_id = $1 AND type = 'full_time' AND is_active`, org); got != 1 {
		t.Fatalf("active full_time engagements = %d, want 1 (emp-2 is inactive)", got)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM parties.party_roles WHERE org_id = $1 AND role = 'staff'`, org); got != 2 {
		t.Fatalf("staff roles = %d, want 2", got)
	}
	var display string
	var subject sql.NullString
	var active bool
	if err := db.QueryRowContext(ctx, `
		SELECT p.display_name, p.user_subject, p.is_active
		FROM people.employee_parties m JOIN parties.parties p ON p.org_id = m.org_id AND p.id = m.party_id
		WHERE m.org_id = $1 AND m.employee_id = 'emp-1'`, org).Scan(&display, &subject, &active); err != nil {
		t.Fatalf("read emp-1 party: %v", err)
	}
	if display != "احمد" || !subject.Valid || subject.String != "orbit-sub-1" || !active {
		t.Fatalf("emp-1 party = %q subject=%v active=%v", display, subject, active)
	}

	// Saving the same document again changes nothing: no new party, link,
	// engagement or revision.
	revisionsBefore := countRows(t, db, `SELECT COUNT(*) FROM parties.party_revisions WHERE org_id = $1`, org)
	if _, err := store.Put(ctx, saved.Version, []byte(first), "manager-1"); err != nil {
		t.Fatalf("second save: %v", err)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM parties.parties WHERE org_id = $1`, org); got != 2 {
		t.Fatalf("parties after identical save = %d, want 2", got)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM parties.engagements WHERE org_id = $1`, org); got != 2 {
		t.Fatalf("engagements after identical save = %d, want 2", got)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM parties.party_revisions WHERE org_id = $1`, org); got != revisionsBefore {
		t.Fatalf("revisions after identical save = %d, want %d", got, revisionsBefore)
	}
}

func TestEmployeeWithSubjectIsTheMembersParty(t *testing.T) {
	store, db := openPeopleWithParties(t)
	org := uuid.New()
	ctx := orgContext(org)

	memberParty, err := parties.NewPostgresStore(db).EnsureMemberParty(ctx, "orbit-sub-9", "Member", "", "")
	if err != nil {
		t.Fatalf("ensure member party: %v", err)
	}
	const doc = `{"schemaVersion":1,"employees":[{"id":"emp-9","name":"Member","subject":"orbit-sub-9"}],"categories":[],"evaluations":[]}`
	if _, err := store.Put(ctx, 0, []byte(doc), "manager-1"); err != nil {
		t.Fatalf("save: %v", err)
	}
	var partyID uuid.UUID
	if err := db.QueryRowContext(ctx, `SELECT party_id FROM people.employee_parties WHERE org_id = $1 AND employee_id = 'emp-9'`, org).Scan(&partyID); err != nil {
		t.Fatalf("read link: %v", err)
	}
	if partyID != memberParty {
		t.Fatalf("employee party = %s, want the member's party %s", partyID, memberParty)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM parties.parties WHERE org_id = $1 AND user_subject = 'orbit-sub-9'`, org); got != 1 {
		t.Fatalf("parties with the member subject = %d, want 1", got)
	}
}

func TestRenamingAndRemovingAnEmployeeUpdatesItsParty(t *testing.T) {
	store, db := openPeopleWithParties(t)
	org := uuid.New()
	ctx := orgContext(org)

	// No subject here: a party with a subject keeps its directory name, which is
	// covered by TestSharedOwnerPartyStays....
	const first = `{"schemaVersion":1,"employees":[{"id":"emp-1","name":"Ahmad"},{"id":"emp-2","name":"Sara"}],"categories":[],"evaluations":[]}`
	saved, err := store.Put(ctx, 0, []byte(first), "manager-1")
	if err != nil {
		t.Fatalf("first save: %v", err)
	}
	const renamed = `{"schemaVersion":1,"employees":[{"id":"emp-1","name":"Ahmad Renamed"}],"categories":[],"evaluations":[]}`
	saved, err = store.Put(ctx, saved.Version, []byte(renamed), "manager-1")
	if err != nil {
		t.Fatalf("rename save: %v", err)
	}
	var display string
	if err := db.QueryRowContext(ctx, `
		SELECT p.display_name FROM people.employee_parties m JOIN parties.parties p ON p.org_id = m.org_id AND p.id = m.party_id
		WHERE m.org_id = $1 AND m.employee_id = 'emp-1'`, org).Scan(&display); err != nil {
		t.Fatalf("read renamed party: %v", err)
	}
	if display != "Ahmad Renamed" {
		t.Fatalf("renamed party display_name = %q", display)
	}
	// emp-2 was removed from the document: its link is gone and its party,
	// which has no other role or subject, is retired.
	var removedActive bool
	if err := db.QueryRowContext(ctx, `SELECT is_active FROM parties.parties WHERE org_id = $1 AND display_name = 'Sara'`, org).Scan(&removedActive); err != nil {
		t.Fatalf("read removed employee party: %v", err)
	}
	if removedActive {
		t.Fatal("removed employee's party is still active")
	}
	// A removed employee's link is deleted, so its id no longer holds a party.
	if got := countRows(t, db, `SELECT COUNT(*) FROM people.employee_parties WHERE org_id = $1`, org); got != 1 {
		t.Fatalf("links after removal = %d, want 1", got)
	}
	if _, err := store.Put(ctx, saved.Version, []byte(first), "manager-1"); err != nil {
		t.Fatalf("restore save: %v", err)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM parties.parties WHERE org_id = $1 AND is_active`, org); got != 2 {
		t.Fatalf("active parties after re-adding emp-2 = %d, want 2", got)
	}
}

func TestSubjectLinkedToAnotherPartyIsRefused(t *testing.T) {
	_, db := openPeopleWithParties(t)
	org := uuid.New()
	ctx := orgContext(org)
	dir := parties.NewPostgresStore(db)

	if _, err := dir.EnsureMemberParty(ctx, "orbit-sub-7", "Member", "", ""); err != nil {
		t.Fatalf("ensure member party: %v", err)
	}
	other, err := dir.CreateParty(ctx, parties.CreatePartyInput{Kind: parties.KindPerson, DisplayName: "Other", ActorSubject: "manager-1"})
	if err != nil {
		t.Fatalf("create other party: %v", err)
	}
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	subject := "orbit-sub-7"
	_, err = dir.SyncEmployeePartyTx(ctx, tx, parties.EmployeePartySync{
		PartyID: &other.ID, DisplayName: "Other", Subject: &subject, IsActive: true, ActorSubject: "manager-1",
	})
	if !errors.Is(err, parties.ErrEmployeeSubjectLinked) {
		t.Fatalf("sync err = %v, want ErrEmployeeSubjectLinked", err)
	}
}

// partyEngagementActive reports the active flag of the full-time engagement an
// employee holds, read from the link.
func partyEngagementActive(t *testing.T, db *sql.DB, org uuid.UUID, employeeID string) bool {
	t.Helper()
	var active bool
	if err := db.QueryRowContext(context.Background(), `
		SELECT eg.is_active FROM people.employee_parties m
		JOIN parties.engagements eg ON eg.org_id = m.org_id AND eg.id = m.engagement_id
		WHERE m.org_id = $1 AND m.employee_id = $2`, org, employeeID).Scan(&active); err != nil {
		t.Fatalf("read engagement of %s: %v", employeeID, err)
	}
	return active
}

func hasRole(p parties.Party, role parties.PartyRole) bool {
	for _, r := range p.Roles {
		if r.Role == role {
			return true
		}
	}
	return false
}

func TestSharedOwnerPartyStaysActiveThroughDeactivationRemovalAndSubjectlessSave(t *testing.T) {
	store, db := openPeopleWithParties(t)
	org := uuid.New()
	ctx := orgContext(org)
	dir := parties.NewPostgresStore(db)

	member, err := dir.EnsureMemberParty(ctx, "orbit-owner-1", "Owner Member", "", "")
	if err != nil {
		t.Fatalf("ensure member party: %v", err)
	}
	if _, err := dir.AddRole(ctx, member, parties.RoleInput{Role: parties.RoleOwner}, "manager-1"); err != nil {
		t.Fatalf("add owner role: %v", err)
	}

	const withSubject = `{"schemaVersion":1,"employees":[{"id":"emp-1","name":"Dana","nameFa":"دانا","subject":"orbit-owner-1","active":true}],"categories":[],"evaluations":[]}`
	saved, err := store.Put(ctx, 0, []byte(withSubject), "manager-1")
	if err != nil {
		t.Fatalf("save employee sharing the owner party: %v", err)
	}
	var linked uuid.UUID
	if err := db.QueryRowContext(ctx, `SELECT party_id FROM people.employee_parties WHERE org_id = $1 AND employee_id = 'emp-1'`, org).Scan(&linked); err != nil {
		t.Fatalf("read link: %v", err)
	}
	if linked != member {
		t.Fatalf("employee linked to %s, want the owner's party %s", linked, member)
	}

	// Deactivated: the staff engagement follows, the shared party does not.
	const deactivated = `{"schemaVersion":1,"employees":[{"id":"emp-1","name":"Dana","nameFa":"دانا","subject":"orbit-owner-1","active":false}],"categories":[],"evaluations":[]}`
	if saved, err = store.Put(ctx, saved.Version, []byte(deactivated), "manager-1"); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	if partyEngagementActive(t, db, org, "emp-1") {
		t.Fatal("deactivated employee's engagement is still active")
	}
	p, err := dir.GetParty(ctx, member)
	if err != nil {
		t.Fatalf("get party after deactivation: %v", err)
	}
	if !p.IsActive || p.DisplayName != "Owner Member" || p.UserSubject == nil || *p.UserSubject != "orbit-owner-1" || !hasRole(p, parties.RoleOwner) {
		t.Fatalf("shared party after deactivation = active %v, name %q, subject %v, owner %v; want active, Owner Member, orbit-owner-1, owner kept",
			p.IsActive, p.DisplayName, p.UserSubject, hasRole(p, parties.RoleOwner))
	}

	// Saved without a subject: the subject already on the party is kept.
	const subjectless = `{"schemaVersion":1,"employees":[{"id":"emp-1","name":"Dana","nameFa":"دانا","active":false}],"categories":[],"evaluations":[]}`
	if saved, err = store.Put(ctx, saved.Version, []byte(subjectless), "manager-1"); err != nil {
		t.Fatalf("save without subject: %v", err)
	}
	p, err = dir.GetParty(ctx, member)
	if err != nil {
		t.Fatalf("get party after subjectless save: %v", err)
	}
	if p.UserSubject == nil || *p.UserSubject != "orbit-owner-1" {
		t.Fatalf("subject after subjectless save = %v, want orbit-owner-1 kept", p.UserSubject)
	}
	if !p.IsActive || p.DisplayName != "Owner Member" {
		t.Fatalf("party after subjectless save = active %v, name %q; want active, Owner Member", p.IsActive, p.DisplayName)
	}

	// Removed: the link goes, the party stays active with its subject and owner role.
	if saved, err = store.Put(ctx, saved.Version, []byte(`{"schemaVersion":1,"employees":[],"categories":[],"evaluations":[]}`), "manager-1"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM people.employee_parties WHERE org_id = $1 AND employee_id = 'emp-1'`, org); got != 0 {
		t.Fatalf("link of removed employee still stored (%d rows)", got)
	}
	p, err = dir.GetParty(ctx, member)
	if err != nil {
		t.Fatalf("get party after removal: %v", err)
	}
	if !p.IsActive || p.UserSubject == nil || *p.UserSubject != "orbit-owner-1" || !hasRole(p, parties.RoleOwner) || p.DisplayName != "Owner Member" {
		t.Fatalf("shared party after removal = active %v, subject %v, owner %v, name %q; want active, subject kept, owner kept, Owner Member",
			p.IsActive, p.UserSubject, hasRole(p, parties.RoleOwner), p.DisplayName)
	}

	// Re-added under a new id with the same subject: the same member party is
	// reused and the link moves to the new id.
	const readded = `{"schemaVersion":1,"employees":[{"id":"emp-2","name":"Dana","subject":"orbit-owner-1","active":true}],"categories":[],"evaluations":[]}`
	if _, err := store.Put(ctx, saved.Version, []byte(readded), "manager-1"); err != nil {
		t.Fatalf("re-add under a new id: %v", err)
	}
	var relinked uuid.UUID
	if err := db.QueryRowContext(ctx, `SELECT party_id FROM people.employee_parties WHERE org_id = $1 AND employee_id = 'emp-2'`, org).Scan(&relinked); err != nil {
		t.Fatalf("read new link: %v", err)
	}
	if relinked != member {
		t.Fatalf("re-added employee linked to %s, want %s", relinked, member)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM people.employee_parties WHERE org_id = $1`, org); got != 1 {
		t.Fatalf("links after re-add = %d, want 1", got)
	}
	if !partyEngagementActive(t, db, org, "emp-2") {
		t.Fatal("re-added employee's engagement is not active")
	}
}

func TestSharedCustomerPartyKeepsNameAndStaysActiveWithoutSubject(t *testing.T) {
	store, db := openPeopleWithParties(t)
	org := uuid.New()
	ctx := orgContext(org)
	dir := parties.NewPostgresStore(db)

	saved, err := store.Put(ctx, 0, []byte(`{"schemaVersion":1,"employees":[{"id":"emp-3","name":"Ali"}],"categories":[],"evaluations":[]}`), "manager-1")
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	var partyID uuid.UUID
	if err := db.QueryRowContext(ctx, `SELECT party_id FROM people.employee_parties WHERE org_id = $1 AND employee_id = 'emp-3'`, org).Scan(&partyID); err != nil {
		t.Fatalf("read link: %v", err)
	}
	if _, err := dir.AddRole(ctx, partyID, parties.RoleInput{Role: parties.RoleCustomer}, "manager-1"); err != nil {
		t.Fatalf("add customer role: %v", err)
	}

	// Renamed and deactivated: the directory name stays (the party has another
	// active role) and the party stays active.
	if saved, err = store.Put(ctx, saved.Version, []byte(`{"schemaVersion":1,"employees":[{"id":"emp-3","name":"Ali Renamed","nameFa":"علی","active":false}],"categories":[],"evaluations":[]}`), "manager-1"); err != nil {
		t.Fatalf("rename and deactivate: %v", err)
	}
	p, err := dir.GetParty(ctx, partyID)
	if err != nil {
		t.Fatalf("get party: %v", err)
	}
	if p.DisplayName != "Ali" || !p.IsActive || !hasRole(p, parties.RoleCustomer) {
		t.Fatalf("customer party = name %q, active %v, customer %v; want Ali, active, customer kept", p.DisplayName, p.IsActive, hasRole(p, parties.RoleCustomer))
	}
	if partyEngagementActive(t, db, org, "emp-3") {
		t.Fatal("deactivated employee's engagement is still active")
	}

	// Removed: the party stays active because it is a customer too.
	if _, err := store.Put(ctx, saved.Version, []byte(`{"schemaVersion":1,"employees":[],"categories":[],"evaluations":[]}`), "manager-1"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	p, err = dir.GetParty(ctx, partyID)
	if err != nil {
		t.Fatalf("get party after removal: %v", err)
	}
	if !p.IsActive || !hasRole(p, parties.RoleCustomer) {
		t.Fatalf("customer party after removal = active %v, customer %v; want active, customer kept", p.IsActive, hasRole(p, parties.RoleCustomer))
	}
}
