package provisioning

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func openProvisioningStore(t *testing.T, modules ...entitlements.Module) (*sql.DB, *Store) {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if len(modules) == 0 {
		modules = []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance}
	}
	return db, NewStore(db, modules, "pilot")
}

// TestProvisionOrgIsIdempotent proves the use case writes one provisioning
// row, one set of roles and one set of entitlements no matter how often the
// same event arrives.
func TestProvisionOrgIsIdempotent(t *testing.T) {
	db, store := openProvisioningStore(t)
	ctx := context.Background()
	orgID := uuid.New()

	if err := store.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("first ProvisionOrg: %v", err)
	}
	first := provisioningCounts(t, db, orgID)
	if err := store.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("second ProvisionOrg: %v", err)
	}
	second := provisioningCounts(t, db, orgID)

	if first != second {
		t.Fatalf("provisioning is not idempotent: counts changed from %+v to %+v", first, second)
	}
	if first.orgs != 1 {
		t.Fatalf("provisioning rows = %d, want 1", first.orgs)
	}
	if first.roles != len(systemRoleKeys()) {
		t.Fatalf("roles = %d, want %d", first.roles, len(systemRoleKeys()))
	}
	if first.permissions == 0 {
		t.Fatal("no role permissions were written")
	}
	if first.entitlements != 2 {
		t.Fatalf("entitlements = %d, want inventory and finance", first.entitlements)
	}

	var source string
	if err := db.QueryRowContext(ctx, `SELECT source FROM provisioning.orgs WHERE org_id=$1`, orgID).Scan(&source); err != nil {
		t.Fatal(err)
	}
	if source != eventSource {
		t.Fatalf("source = %q, want %q", source, eventSource)
	}
}

func TestProvisionOrgWritesOnlyConfiguredModules(t *testing.T) {
	db, store := openProvisioningStore(t, entitlements.ModuleInventory)
	orgID := uuid.New()

	if err := store.ProvisionOrg(context.Background(), orgID); err != nil {
		t.Fatal(err)
	}
	counts := provisioningCounts(t, db, orgID)
	if counts.entitlements != 1 {
		t.Fatalf("entitlements = %d, want only inventory", counts.entitlements)
	}
}

func TestProvisionedCachesPositiveAnswers(t *testing.T) {
	db, store := openProvisioningStore(t)
	ctx := context.Background()
	orgID := uuid.New()

	provisioned, err := store.Provisioned(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if provisioned {
		t.Fatal("an unprovisioned organization reported provisioned")
	}

	if err := store.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatal(err)
	}
	if provisioned, err = store.Provisioned(ctx, orgID); err != nil || !provisioned {
		t.Fatalf("Provisioned after provision = %v, %v", provisioned, err)
	}

	// The positive answer is cached: removing the row behind the store's back
	// does not turn the organization off again.
	if _, err := db.ExecContext(ctx, `DELETE FROM provisioning.orgs WHERE org_id=$1`, orgID); err != nil {
		t.Fatal(err)
	}
	if provisioned, err = store.Provisioned(ctx, orgID); err != nil || !provisioned {
		t.Fatalf("cached Provisioned = %v, %v", provisioned, err)
	}
}

func TestMigrationProvisionsTheDefaultOrganization(t *testing.T) {
	_, store := openProvisioningStore(t)
	provisioned, err := store.Provisioned(context.Background(), testutil.OrgID)
	if err != nil {
		t.Fatal(err)
	}
	if !provisioned {
		t.Fatal("the tenancy fallback organization is not provisioned by the migration seed")
	}
}

// TestRemoveSubjectAssignmentsOnlyRemovesThatOrganization proves the removal is
// scoped by organization and subject.
func TestRemoveSubjectAssignmentsOnlyRemovesThatOrganization(t *testing.T) {
	db, store := openProvisioningStore(t)
	ctx := context.Background()
	orgA, orgB := uuid.New(), uuid.New()
	subject := "orbit-subject-1"
	other := "orbit-subject-2"

	// The same subject holds a different role in the second organization and
	// both rows can exist.
	insertAssignment(t, db, orgA, subject, "staff")
	insertAssignment(t, db, orgB, subject, "admin")
	insertAssignment(t, db, orgA, other, "staff")

	removed, err := store.RemoveSubjectAssignments(ctx, orgA, subject)
	if err != nil {
		t.Fatal(err)
	}
	if removed.Scoped != 1 {
		t.Fatalf("removed = %+v, want one scoped row", removed)
	}

	if count := assignmentCount(t, db, "identity.role_assignments", "subject", orgA, subject); count != 0 {
		t.Fatalf("org A subject scoped rows = %d, want 0", count)
	}
	if count := assignmentCount(t, db, "identity.role_assignments", "subject", orgB, subject); count != 1 {
		t.Fatalf("org B subject scoped rows = %d, want 1", count)
	}
	if count := assignmentCount(t, db, "identity.role_assignments", "subject", orgB, other); count != 0 {
		t.Fatalf("org B other-subject scoped rows = %d, want 0", count)
	}
	if count := assignmentCount(t, db, "identity.role_assignments", "subject", orgA, other); count != 1 {
		t.Fatalf("org A other-subject scoped rows = %d, want 1", count)
	}
}

func TestRemoveSubjectAssignmentsIsIdempotent(t *testing.T) {
	db, store := openProvisioningStore(t)
	ctx := context.Background()
	orgID := uuid.New()
	insertAssignment(t, db, orgID, "orbit-subject", "staff")

	if _, err := store.RemoveSubjectAssignments(ctx, orgID, "orbit-subject"); err != nil {
		t.Fatal(err)
	}
	removed, err := store.RemoveSubjectAssignments(ctx, orgID, "orbit-subject")
	if err != nil {
		t.Fatal(err)
	}
	if removed != (Removal{}) {
		t.Fatalf("second removal = %+v, want zero counts", removed)
	}
}

type counts struct {
	orgs         int
	roles        int
	permissions  int
	entitlements int
}

func provisioningCounts(t *testing.T, db *sql.DB, orgID uuid.UUID) counts {
	t.Helper()
	var result counts
	queries := []struct {
		query string
		into  *int
	}{
		{`SELECT COUNT(*) FROM provisioning.orgs WHERE org_id=$1`, &result.orgs},
		{`SELECT COUNT(*) FROM identity.roles WHERE org_id=$1`, &result.roles},
		{`SELECT COUNT(*) FROM identity.role_permissions WHERE org_id=$1`, &result.permissions},
		{`SELECT COUNT(*) FROM entitlements.org_modules WHERE org_id=$1`, &result.entitlements},
	}
	for _, query := range queries {
		if err := db.QueryRow(query.query, orgID).Scan(query.into); err != nil {
			t.Fatal(err)
		}
	}
	return result
}

func systemRoleKeys() []string {
	return []string{"accountant", "admin", "cashier", "developer", "mcp_user", "owner", "site_manager", "staff", "supervisor"}
}

func insertAssignment(t *testing.T, db *sql.DB, orgID uuid.UUID, subject, role string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO identity.role_assignments (org_id, subject, role_key) VALUES ($1, $2, $3)`, orgID, subject, role); err != nil {
		t.Fatalf("insert scoped assignment: %v", err)
	}
}

func assignmentCount(t *testing.T, db *sql.DB, table, subjectColumn string, orgID uuid.UUID, subject string) int {
	t.Helper()
	var count int
	query := `SELECT COUNT(*) FROM ` + table + ` WHERE org_id=$1 AND ` + subjectColumn + `=$2`
	if err := db.QueryRow(query, orgID, subject).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

// TestGrantTierRoleProvisionsAndGrantsOnce proves an owner or admin membership
// gives its Falak role without database access, that the organization is
// provisioned first when its events arrive out of order, that a redelivery is a
// no-op, that a second owner membership is granted its own role, and that a
// member tier is granted nothing.
func TestGrantTierRoleProvisionsAndGrantsOnce(t *testing.T) {
	db, store := openProvisioningStore(t)
	ctx := context.Background()
	orgID := uuid.New()

	granted, err := store.GrantTierRole(ctx, orgID, "creator", "owner")
	if err != nil || !granted {
		t.Fatalf("first grant = %v, %v; want granted", granted, err)
	}
	if counts := provisioningCounts(t, db, orgID); counts.orgs != 1 {
		t.Fatalf("provisioning rows = %d, the organization must be provisioned first", counts.orgs)
	}

	grants := func(role string) []string {
		t.Helper()
		rows, err := db.QueryContext(ctx, `
			SELECT subject FROM identity.role_assignments
			WHERE org_id = $1 AND role_key = $2 AND scope_type = '' AND scope_id = ''
			ORDER BY subject`, orgID, role)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		var out []string
		for rows.Next() {
			var subject string
			if err := rows.Scan(&subject); err != nil {
				t.Fatal(err)
			}
			out = append(out, subject)
		}
		return out
	}
	if got := grants("owner"); len(got) != 1 || got[0] != "creator" {
		t.Fatalf("owners = %v, want [creator]", got)
	}

	var audited int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM identity.iam_audit WHERE org_id = $1 AND action = 'assignment.granted' AND actor_subject = 'system:auth-event'`, orgID).Scan(&audited); err != nil || audited != 1 {
		t.Fatalf("grant audit rows = %d, %v; want 1", audited, err)
	}

	granted, err = store.GrantTierRole(ctx, orgID, "creator", "owner")
	if err != nil || granted {
		t.Fatalf("redelivery = %v, %v; want a no-op", granted, err)
	}
	if got := grants("owner"); len(got) != 1 {
		t.Fatalf("owners after redelivery = %v, want [creator]", got)
	}

	granted, err = store.GrantTierRole(ctx, orgID, "someone-else", "owner")
	if err != nil || !granted {
		t.Fatalf("second owner = %v, %v; want the role granted", granted, err)
	}
	if got := grants("owner"); len(got) != 2 {
		t.Fatalf("owners = %v, want the creator and the second owner", got)
	}

	granted, err = store.GrantTierRole(ctx, orgID, "manager", "admin")
	if err != nil || !granted {
		t.Fatalf("admin = %v, %v; want granted", granted, err)
	}
	if got := grants("admin"); len(got) != 1 || got[0] != "manager" {
		t.Fatalf("admins = %v, want [manager]", got)
	}

	granted, err = store.GrantTierRole(ctx, orgID, "member-user", "member")
	if err != nil || granted {
		t.Fatalf("member tier = %v, %v; want nothing granted", granted, err)
	}
	if got := grants("staff"); len(got) != 0 {
		t.Fatalf("member tier granted a role: %v", got)
	}

	if _, err := store.GrantTierRole(ctx, uuid.Nil, "creator", "owner"); err == nil {
		t.Fatal("nil organization accepted")
	}
	if _, err := store.GrantTierRole(ctx, orgID, " ", "owner"); err == nil {
		t.Fatal("blank subject accepted")
	}
}

func TestProvisionOrgSeedsRestaurantCategoriesAcrossAllTenNatures(t *testing.T) {
	db, store := openProvisioningStore(t)
	ctx := context.Background()
	orgID := uuid.New()

	if err := store.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("first ProvisionOrg: %v", err)
	}
	if err := store.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("second ProvisionOrg: %v", err)
	}

	expStore := expenses.NewPostgresStore(db, nil)
	cats, err := expStore.Categories(tenancy.WithOrg(ctx, orgID), true)
	if err != nil {
		t.Fatalf("list provisioned categories: %v", err)
	}
	wantTemplate := expenses.RestaurantTemplate()
	if len(cats) != len(wantTemplate) {
		t.Fatalf("provisioned categories = %d, want %d", len(cats), len(wantTemplate))
	}

	naturesSeen := make(map[expenses.CategoryNature]int)
	depthsSeen := make(map[int]int)
	for _, cat := range cats {
		naturesSeen[cat.Nature]++
		depthsSeen[cat.Depth]++
		if cat.Nature == expenses.NatureStaff || cat.Nature == expenses.NatureOwner {
			if cat.FieldToggles.Person != expenses.FieldRequired {
				t.Fatalf("category %q (%s) person toggle = %q, want required", cat.Slug, cat.Nature, cat.FieldToggles.Person)
			}
		}
	}
	for _, n := range expenses.AllNatures() {
		if naturesSeen[n] == 0 {
			t.Fatalf("missing nature %q in provisioned restaurant template", n)
		}
	}
	for d := 1; d <= 2; d++ {
		if depthsSeen[d] == 0 {
			t.Fatalf("missing depth %d in provisioned restaurant template", d)
		}
	}
}
