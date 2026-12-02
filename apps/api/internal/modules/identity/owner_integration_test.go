package identity

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestLastOwnerGuard covers the four guard outcomes: removing or demoting the
// only owner is refused with the typed error mapped to 409, while the same
// write succeeds when another owner exists.
func TestLastOwnerGuard(t *testing.T) {
	h := newIAMHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	denied := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", assignmentInput{
		Subject: "iam-target", Role: string(RoleOwner),
	})
	iamCodeError(t, denied, http.StatusForbidden, "role_escalation")

	granted := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-developer", assignmentInput{
		Subject: "iam-admin", Role: string(RoleOwner), Reason: "promote owner",
	})
	iamStatus(t, granted, http.StatusCreated)
	firstAssignment := iamDecode[IAMAssignment](t, granted)
	firstID, err := uuid.Parse(firstAssignment.ID)
	if err != nil {
		t.Fatalf("parse owner assignment id: %v", err)
	}

	removed := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+firstID.String()+"?reason=test", "iam-developer", nil)
	iamCodeError(t, removed, http.StatusConflict, "last_owner")
	if err := h.store.DeleteRoleAssignmentEntry(ctx, firstID, "iam-developer"); !errors.Is(err, ErrLastOwner) {
		t.Fatalf("store delete the only owner = %v, want ErrLastOwner", err)
	}

	second, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "iam-supervisor", Role: string(RoleOwner), ActorSubject: "iam-developer",
	})
	if err != nil {
		t.Fatalf("grant owner to iam-supervisor: %v", err)
	}
	if second.ID == firstID {
		t.Fatal("owner grants share an id")
	}

	removed = h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+firstID.String()+"?reason=test", "iam-developer", nil)
	iamStatus(t, removed, http.StatusNoContent)
	_ = removed.Body.Close()

	demoted := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+second.ID.String()+"?reason=test", "iam-developer", nil)
	iamCodeError(t, demoted, http.StatusConflict, "last_owner")
	if err := h.store.ReplaceAssignment(ctx, ReplaceAssignmentInput{
		Subject: "iam-supervisor", Roles: []string{"staff"},
		ActorSubject: "iam-developer", CanManageAdmins: true,
	}); !errors.Is(err, ErrLastOwner) {
		t.Fatalf("store demote the only owner = %v, want ErrLastOwner", err)
	}

	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "iam-admin", Role: string(RoleOwner), ActorSubject: "iam-developer",
	}); err != nil {
		t.Fatalf("grant a second owner back to iam-admin: %v", err)
	}
	demoted = h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+second.ID.String()+"?reason=test", "iam-developer", nil)
	iamStatus(t, demoted, http.StatusNoContent)
	_ = demoted.Body.Close()
}

// TestLastOwnerCannotBeSuspended covers the provisioning removal path used by
// an Orbit membership removal or suspension.
func TestLastOwnerCannotBeSuspended(t *testing.T) {
	h := newIAMHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "iam-admin", Role: string(RoleOwner), ActorSubject: "iam-developer",
	}); err != nil {
		t.Fatalf("grant owner: %v", err)
	}

	// The event-driven removal does not apply the Falak guard: Orbit Auth owns
	// membership. It deletes the grant and reports that no owner is left.
	tx, err := database.BeginTx(ctx, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	sole, err := RemoveSubjectAssignmentsTx(ctx, tx, testutil.OrgID, "iam-admin")
	if err != nil {
		t.Fatalf("event removal of the only owner: %v", err)
	}
	if !sole.NoOwnerLeft || sole.Scoped == 0 {
		t.Fatalf("sole owner removal = %+v, want NoOwnerLeft and the grant deleted", sole)
	}
	_ = tx.Rollback()
	// The Falak HTTP path keeps its guard for the same grant.
	var grantID uuid.UUID
	entries, err := h.store.ListRoleAssignmentEntries(ctx, "iam-admin")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Role == string(RoleOwner) {
			grantID = entry.ID
		}
	}
	if err := h.store.DeleteRoleAssignmentEntry(ctx, grantID, "iam-developer"); !errors.Is(err, ErrLastOwner) {
		t.Fatalf("Falak revoke of the only owner = %v, want ErrLastOwner", err)
	}

	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "iam-supervisor", Role: string(RoleOwner), ActorSubject: "iam-developer",
	}); err != nil {
		t.Fatalf("grant a second owner: %v", err)
	}
	tx, err = database.BeginTx(ctx, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	removed, err := RemoveSubjectAssignmentsTx(ctx, tx, testutil.OrgID, "iam-admin")
	if err != nil {
		t.Fatalf("remove one of two owners: %v", err)
	}
	if removed.Scoped == 0 {
		t.Fatalf("removal = %+v, want scoped rows removed", removed)
	}
}

// TestBackfillOwnerRoles exercises the deterministic rule directly. Migration
// 00038 retires the function, so the schema is built to 00037, the revision
// where the function and identity.user_roles still exist. The migration ran
// the function once on a fresh database; a second call proves idempotency.
func TestBackfillOwnerRoles(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.UpTo(db, 37); err != nil {
		t.Fatalf("apply migrations up to 37: %v", err)
	}

	adminOrg := uuid.New()
	creatorOrg := uuid.New()
	legacyOwnerOrg := uuid.New()
	emptyOrg := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)

	execInOrg(t, db, adminOrg, `
		INSERT INTO identity.user_roles (subject_id, role, assigned_by, org_id, assigned_at)
		VALUES ('admin-late', 'admin', 'test', $1, $2)`, adminOrg, now.Add(-time.Hour))
	execInOrg(t, db, adminOrg, `
		INSERT INTO identity.user_roles (subject_id, role, assigned_by, org_id, assigned_at)
		VALUES ('admin-legacy', 'admin', 'test', $1, $2)`, adminOrg, now.Add(-2*time.Hour))
	execInOrg(t, db, adminOrg, `
		INSERT INTO identity.role_assignments (org_id, subject, role_key, created_at)
		VALUES ($1, 'admin-scoped-early', 'admin', $2)`, adminOrg, now.Add(-3*time.Hour))

	execInOrg(t, db, creatorOrg, `
		INSERT INTO identity.access_subjects (subject_id, org_id, first_seen_at)
		VALUES ('creator-late', $1, $2)`, creatorOrg, now.Add(-time.Hour))
	execInOrg(t, db, creatorOrg, `
		INSERT INTO identity.access_subjects (subject_id, org_id, first_seen_at)
		VALUES ('creator-early', $1, $2)`, creatorOrg, now.Add(-2*time.Hour))

	// An owner that only the legacy table knows about is kept and mirrored into
	// the scoped table instead of choosing the earlier admin.
	execInOrg(t, db, legacyOwnerOrg, `
		INSERT INTO identity.user_roles (subject_id, role, assigned_by, org_id, assigned_at)
		VALUES ('existing-owner', 'owner', 'test', $1, $2)`, legacyOwnerOrg, now)
	execInOrg(t, db, legacyOwnerOrg, `
		INSERT INTO identity.user_roles (subject_id, role, assigned_by, org_id, assigned_at)
		VALUES ('admin-earlier', 'admin', 'test', $1, $2)`, legacyOwnerOrg, now.Add(-3*time.Hour))

	if _, err := db.Exec(`SELECT identity.backfill_owner_roles()`); err != nil {
		t.Fatalf("backfill owner roles: %v", err)
	}

	if got := ownersForOrg(t, db, adminOrg); len(got) != 1 || got[0] != "admin-scoped-early" {
		t.Fatalf("earliest admin owner = %v, want [admin-scoped-early]", got)
	}
	if got := ownersForOrg(t, db, creatorOrg); len(got) != 1 || got[0] != "creator-early" {
		t.Fatalf("creator fallback owner = %v, want [creator-early]", got)
	}
	if got := ownersForOrg(t, db, legacyOwnerOrg); len(got) != 1 || got[0] != "existing-owner" {
		t.Fatalf("existing legacy owner = %v, want [existing-owner]", got)
	}
	if got := legacyOwnersForOrg(t, db, legacyOwnerOrg); len(got) != 1 || got[0] != "existing-owner" {
		t.Fatalf("existing legacy owner after mirror = %v, want [existing-owner]", got)
	}
	if got := ownersForOrg(t, db, emptyOrg); len(got) != 0 {
		t.Fatalf("unmanaged organization owners = %v, want none", got)
	}

	// The backfill mirrors the owner into the legacy table the previous binary
	// and the legacy Evaluator read.
	legacy := legacyOwnersForOrg(t, db, adminOrg)
	if len(legacy) != 1 || legacy[0] != "admin-scoped-early" {
		t.Fatalf("legacy owner = %v, want [admin-scoped-early]", legacy)
	}

	if _, err := db.Exec(`SELECT identity.backfill_owner_roles()`); err != nil {
		t.Fatalf("repeat backfill owner roles: %v", err)
	}
	if got := ownersForOrg(t, db, adminOrg); len(got) != 1 {
		t.Fatalf("owners after a repeat = %v, want one", got)
	}
}

func execInOrg(t *testing.T, db *sql.DB, orgID uuid.UUID, query string, args ...any) {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), orgID)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		t.Fatalf("exec fixture: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func ownersForOrg(t *testing.T, db *sql.DB, orgID uuid.UUID) []string {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), orgID)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `
		SELECT subject FROM identity.role_assignments
		WHERE org_id = $1 AND role_key = 'owner' AND scope_type = '' AND scope_id = ''
		ORDER BY subject`, orgID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var subjects []string
	for rows.Next() {
		var subject string
		if err := rows.Scan(&subject); err != nil {
			t.Fatal(err)
		}
		subjects = append(subjects, subject)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return subjects
}

func legacyOwnersForOrg(t *testing.T, db *sql.DB, orgID uuid.UUID) []string {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), orgID)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `
		SELECT subject_id FROM identity.user_roles
		WHERE org_id = $1 AND role = 'owner'
		ORDER BY subject_id`, orgID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var subjects []string
	for rows.Next() {
		var subject string
		if err := rows.Scan(&subject); err != nil {
			t.Fatal(err)
		}
		subjects = append(subjects, subject)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return subjects
}
