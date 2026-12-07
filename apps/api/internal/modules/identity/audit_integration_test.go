package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/testutil"

	"github.com/google/uuid"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// auditRow is the part of identity.iam_audit an assertion reads.
type auditRow struct {
	id           uuid.UUID
	actorSubject string
	action       string
	targetType   string
	targetID     string
	before       []byte
	after        []byte
	createdAt    time.Time
}

func auditRows(t *testing.T, harness iamHarness, action, targetID string) []auditRow {
	t.Helper()
	rows, err := harness.db.Query(`
		SELECT id, actor_subject, action, target_type, target_id, before, after, created_at
		FROM identity.iam_audit
		WHERE org_id=$1 AND action=$2 AND target_id=$3
		ORDER BY created_at ASC, id ASC`, testutil.OrgID, action, targetID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	result := make([]auditRow, 0)
	for rows.Next() {
		var row auditRow
		if err := rows.Scan(&row.id, &row.actorSubject, &row.action, &row.targetType, &row.targetID, &row.before, &row.after, &row.createdAt); err != nil {
			t.Fatal(err)
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return result
}

func mustOneAuditRow(t *testing.T, rows []auditRow) auditRow {
	t.Helper()
	if len(rows) != 1 {
		t.Fatalf("audit rows = %d, want 1", len(rows))
	}
	return rows[0]
}

// TestIAMActionsWriteOneAuditRow covers role create/edit/delete, assignment
// grant/revoke, subject first seen and store assignment replacement. Each
// successful change writes exactly one row with the before/after value, and a
// refused change writes none.
func TestIAMActionsWriteOneAuditRow(t *testing.T) {
	h := newIAMHarness(t)

	created := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-admin", roleInput{
		Key: "audit-role", Name: "Audit role",
		Permissions: []string{string(PermInventoryCatalogRead)},
	})
	iamStatus(t, created, http.StatusCreated)
	_ = created.Body.Close()

	createdRows := auditRows(t, h, AuditActionRoleCreated, "audit-role")
	createdRow := mustOneAuditRow(t, createdRows)
	if createdRow.actorSubject != "iam-admin" || createdRow.targetType != "role" || createdRow.before != nil {
		t.Fatalf("role.created row = %+v", createdRow)
	}
	var createdAfter RoleDefinition
	if err := json.Unmarshal(createdRow.after, &createdAfter); err != nil {
		t.Fatal(err)
	}
	if createdAfter.Key != "audit-role" || createdAfter.Name != "Audit role" {
		t.Fatalf("role.created after = %+v", createdAfter)
	}

	// A failed create writes no second row.
	duplicate := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-admin", roleInput{
		Key: "audit-role", Name: "Duplicate",
		Permissions: []string{string(PermInventoryCatalogRead)},
	})
	iamCodeError(t, duplicate, http.StatusConflict, "role_exists")
	if got := len(auditRows(t, h, AuditActionRoleCreated, "audit-role")); got != 1 {
		t.Fatalf("role.created rows after failed create = %d, want 1", got)
	}

	updated := h.request(t, http.MethodPatch, "/api/v1/iam/roles/audit-role", "iam-admin", rolePatch{
		Name:        stringPointer("Audit role renamed"),
		Permissions: stringSlicePointer([]string{string(PermReportsRead)}),
	})
	iamStatus(t, updated, http.StatusOK)
	_ = updated.Body.Close()
	updatedRow := mustOneAuditRow(t, auditRows(t, h, AuditActionRoleUpdated, "audit-role"))
	var updatedBefore, updatedAfter RoleDefinition
	if err := json.Unmarshal(updatedRow.before, &updatedBefore); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(updatedRow.after, &updatedAfter); err != nil {
		t.Fatal(err)
	}
	if updatedBefore.Name != "Audit role" || len(updatedBefore.Permissions) != 1 ||
		updatedAfter.Name != "Audit role renamed" || len(updatedAfter.Permissions) != 1 ||
		updatedAfter.Permissions[0] != PermReportsRead {
		t.Fatalf("role.updated before/after = %+v / %+v", updatedBefore, updatedAfter)
	}

	// A developer edit is refused as an escalation (Manova-only), and an unknown permission write no audit row.
	systemEdit := h.request(t, http.MethodPatch, "/api/v1/iam/roles/developer", "iam-admin", rolePatch{
		Name: stringPointer("Not allowed"),
	})
	iamCodeError(t, systemEdit, http.StatusForbidden, "role_escalation")
	if got := len(auditRows(t, h, AuditActionRoleUpdated, "developer")); got != 0 {
		t.Fatalf("system role edit wrote %d audit rows, want 0", got)
	}
	unknown := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-admin", roleInput{
		Key: "audit-unknown", Name: "Unknown", Permissions: []string{"not.in.the.catalog"},
	})
	iamCodeError(t, unknown, http.StatusBadRequest, "unknown_permission")
	if got := len(auditRows(t, h, AuditActionRoleCreated, "audit-unknown")); got != 0 {
		t.Fatalf("unknown permission wrote %d audit rows, want 0", got)
	}

	granted := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", assignmentInput{
		Subject: "audit-target", Role: "audit-role",
	})
	iamStatus(t, granted, http.StatusCreated)
	assignment := iamDecode[IAMAssignment](t, granted)
	grantedRows := auditRows(t, h, AuditActionAssignmentGranted, assignment.ID)
	grantedRow := mustOneAuditRow(t, grantedRows)
	if grantedRow.actorSubject != "iam-admin" || grantedRow.targetType != "assignment" || grantedRow.before != nil {
		t.Fatalf("assignment.granted row = %+v", grantedRow)
	}
	var grantedAfter AssignmentEntry
	if err := json.Unmarshal(grantedRow.after, &grantedAfter); err != nil {
		t.Fatal(err)
	}
	if grantedAfter.Subject != "audit-target" || grantedAfter.Role != "audit-role" {
		t.Fatalf("assignment.granted after = %+v", grantedAfter)
	}

	// Deleting a role still in use writes no audit row.
	inUse := h.request(t, http.MethodDelete, "/api/v1/iam/roles/audit-role", "iam-admin", nil)
	iamCodeError(t, inUse, http.StatusConflict, "role_in_use")
	if got := len(auditRows(t, h, AuditActionRoleDeleted, "audit-role")); got != 0 {
		t.Fatalf("failed role delete wrote %d audit rows, want 0", got)
	}

	revoked := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+assignment.ID, "iam-admin", nil)
	iamStatus(t, revoked, http.StatusNoContent)
	_ = revoked.Body.Close()
	revokedRow := mustOneAuditRow(t, auditRows(t, h, AuditActionAssignmentRevoked, assignment.ID))
	var revokedBefore AssignmentEntry
	if err := json.Unmarshal(revokedRow.before, &revokedBefore); err != nil {
		t.Fatal(err)
	}
	if revokedBefore.Subject != "audit-target" || revokedBefore.Role != "audit-role" || revokedRow.after != nil {
		t.Fatalf("assignment.revoked before/after = %+v / %v", revokedBefore, revokedRow.after)
	}

	// The org-wide developer grant in the second organization is Manova-only, so
	// the tenant revoke is refused and no audit row is written.
	bAssignments := h.request(t, http.MethodGet, "/api/v1/iam/assignments?subject=iam-b-developer", "iam-b-developer", nil)
	iamStatus(t, bAssignments, http.StatusOK)
	bEntries := iamDecode[[]IAMAssignment](t, bAssignments)
	if len(bEntries) != 1 {
		t.Fatalf("org B assignments = %+v, want one", bEntries)
	}
	lastAdmin := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+bEntries[0].ID+"?reason=cleanup", "iam-b-developer", nil)
	iamCodeError(t, lastAdmin, http.StatusForbidden, "role_escalation")
	var lastAdminRows int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action=$2 AND target_id=$3`, identityOtherOrg, AuditActionAssignmentRevoked, bEntries[0].ID).Scan(&lastAdminRows); err != nil {
		t.Fatal(err)
	}
	if lastAdminRows != 0 {
		t.Fatalf("refused developer revoke wrote %d audit rows, want 0", lastAdminRows)
	}

	deleted := h.request(t, http.MethodDelete, "/api/v1/iam/roles/audit-role", "iam-admin", nil)
	iamStatus(t, deleted, http.StatusNoContent)
	_ = deleted.Body.Close()
	deletedRow := mustOneAuditRow(t, auditRows(t, h, AuditActionRoleDeleted, "audit-role"))
	var deletedBefore RoleDefinition
	if err := json.Unmarshal(deletedRow.before, &deletedBefore); err != nil {
		t.Fatal(err)
	}
	if deletedBefore.Name != "Audit role renamed" || deletedRow.after != nil {
		t.Fatalf("role.deleted before/after = %+v / %v", deletedBefore, deletedRow.after)
	}

	// The first session for a subject writes one row; the second only moves
	// last_seen_at.
	ctxA := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := h.store.TouchSubject(ctxA, "audit-first-seen"); err != nil {
		t.Fatal(err)
	}
	if err := h.store.TouchSubject(ctxA, "audit-first-seen"); err != nil {
		t.Fatal(err)
	}
	firstSeen := mustOneAuditRow(t, auditRows(t, h, AuditActionSubjectFirstSeen, "audit-first-seen"))
	if firstSeen.actorSubject != "audit-first-seen" || firstSeen.targetType != "subject" || firstSeen.before != nil {
		t.Fatalf("subject.first_seen row = %+v", firstSeen)
	}

	// Store replacement writes one row with the complete before and after role sets.
	if err := h.store.ReplaceAssignment(ctxA, ReplaceAssignmentInput{
		Subject: "audit-replace", Roles: []string{"staff"}, ActorSubject: "iam-admin", CanManageAdmins: false,
	}); err != nil {
		t.Fatalf("first ReplaceAssignment: %v", err)
	}
	time.Sleep(5 * time.Millisecond)
	if err := h.store.ReplaceAssignment(ctxA, ReplaceAssignmentInput{
		Subject: "audit-replace", Roles: []string{"supervisor"}, ActorSubject: "iam-admin", CanManageAdmins: false,
	}); err != nil {
		t.Fatalf("second ReplaceAssignment: %v", err)
	}
	replaced := auditRows(t, h, AuditActionAssignmentReplaced, "audit-replace")
	if len(replaced) != 2 {
		t.Fatalf("assignment.replaced rows = %d, want 2", len(replaced))
	}
	var firstAfter, secondBefore, secondAfter struct {
		Assignments []AssignmentEntry `json:"assignments"`
	}
	if err := json.Unmarshal(replaced[0].after, &firstAfter); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(replaced[1].before, &secondBefore); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(replaced[1].after, &secondAfter); err != nil {
		t.Fatal(err)
	}
	if len(firstAfter.Assignments) != 1 || firstAfter.Assignments[0].Role != "staff" ||
		len(secondBefore.Assignments) != 1 || secondBefore.Assignments[0].Role != "staff" ||
		len(secondAfter.Assignments) != 1 || secondAfter.Assignments[0].Role != "supervisor" {
		t.Fatalf("store replacement before/after = %+v / %+v / %+v", firstAfter, secondBefore, secondAfter)
	}

	// An Admin cannot grant a privileged role or revoke a Developer's grant, so
	// refused IAM assignment calls write no audit row.
	var totalGrantsBefore, totalRevokesBefore int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action=$2`, testutil.OrgID, AuditActionAssignmentGranted).Scan(&totalGrantsBefore); err != nil {
		t.Fatal(err)
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action=$2`, testutil.OrgID, AuditActionAssignmentRevoked).Scan(&totalRevokesBefore); err != nil {
		t.Fatal(err)
	}
	refusedGrant := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", assignmentInput{
		Subject: "audit-target", Role: string(RoleDeveloper),
	})
	iamCodeError(t, refusedGrant, http.StatusForbidden, "role_escalation")
	devEntries, err := h.store.ListRoleAssignmentEntries(ctxA, "iam-developer")
	if err != nil || len(devEntries) != 1 {
		t.Fatalf("iam-developer assignments = %+v, err=%v; want 1", devEntries, err)
	}
	refusedRevoke := h.request(t, http.MethodDelete, "/api/v1/iam/assignments/"+devEntries[0].ID.String(), "iam-admin", nil)
	iamCodeError(t, refusedRevoke, http.StatusForbidden, "role_escalation")
	var totalGrantsAfter, totalRevokesAfter int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action=$2`, testutil.OrgID, AuditActionAssignmentGranted).Scan(&totalGrantsAfter); err != nil {
		t.Fatal(err)
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action=$2`, testutil.OrgID, AuditActionAssignmentRevoked).Scan(&totalRevokesAfter); err != nil {
		t.Fatal(err)
	}
	if totalGrantsAfter != totalGrantsBefore || totalRevokesAfter != totalRevokesBefore {
		t.Fatalf("refused escalation wrote audit rows: granted %d->%d, revoked %d->%d", totalGrantsBefore, totalGrantsAfter, totalRevokesBefore, totalRevokesAfter)
	}

	// The creator actor is recorded for every role change.
	for _, action := range []string{AuditActionRoleCreated, AuditActionRoleUpdated, AuditActionRoleDeleted} {
		rows := auditRows(t, h, action, "audit-role")
		for _, row := range rows {
			if row.actorSubject != "iam-admin" {
				t.Fatalf("%s actor = %q, want iam-admin", action, row.actorSubject)
			}
		}
	}
}

// TestIAMAuditPaginationAndFilters exercises the endpoint contract: newest
// first, cursor pages without duplicates, action and subject filters, permission
// checks and organization isolation.
func TestIAMAuditPaginationAndFilters(t *testing.T) {
	h := newIAMHarness(t)
	now := time.Now().UTC()
	for i := 0; i < 5; i++ {
		target := "target-" + strconv.Itoa(i)
		payload := `{"subject":"` + target + `"}`
		if _, err := h.db.Exec(`
			INSERT INTO identity.iam_audit (org_id, actor_subject, action, target_type, target_id, after, created_at)
			VALUES ($1, 'audit-pager', 'test.pagination', 'subject', $2, $3::jsonb, $4)`,
			testutil.OrgID, target, payload, now.Add(-time.Duration(4-i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	// Another organization's row with the same action must stay invisible.
	if _, err := h.db.Exec(`
		INSERT INTO identity.iam_audit (org_id, actor_subject, action, target_type, target_id, after)
		VALUES ($1, 'audit-pager', 'test.pagination', 'subject', 'target-other', '{"subject":"target-other"}'::jsonb)`,
		identityOtherOrg); err != nil {
		t.Fatal(err)
	}

	first := h.request(t, http.MethodGet, "/api/v1/iam/audit?action=test.pagination&subject=audit-pager&page_size=2", "iam-admin", nil)
	iamStatus(t, first, http.StatusOK)
	page := iamDecode[IAMAuditPage](t, first)
	if page.Total != 5 || len(page.Items) != 2 || page.Items[0].TargetID != "target-4" || page.Items[1].TargetID != "target-3" {
		t.Fatalf("first page = %+v, want targets 4 and 3 with total 5", page)
	}
	if page.NextCursor == "" {
		t.Fatal("first page has no next cursor")
	}

	second := h.request(t, http.MethodGet, "/api/v1/iam/audit?action=test.pagination&subject=audit-pager&page_size=2&cursor="+page.NextCursor, "iam-admin", nil)
	iamStatus(t, second, http.StatusOK)
	page = iamDecode[IAMAuditPage](t, second)
	if len(page.Items) != 2 || page.Items[0].TargetID != "target-2" || page.Items[1].TargetID != "target-1" || page.NextCursor == "" {
		t.Fatalf("second page = %+v, want targets 2 and 1", page)
	}

	third := h.request(t, http.MethodGet, "/api/v1/iam/audit?action=test.pagination&subject=audit-pager&page_size=2&cursor="+page.NextCursor, "iam-admin", nil)
	iamStatus(t, third, http.StatusOK)
	page = iamDecode[IAMAuditPage](t, third)
	if len(page.Items) != 1 || page.Items[0].TargetID != "target-0" || page.NextCursor != "" {
		t.Fatalf("third page = %+v, want target 0 with no cursor", page)
	}

	filtered := h.request(t, http.MethodGet, "/api/v1/iam/audit?action=test.pagination&subject=target-2", "iam-admin", nil)
	iamStatus(t, filtered, http.StatusOK)
	page = iamDecode[IAMAuditPage](t, filtered)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].TargetID != "target-2" {
		t.Fatalf("subject filter = %+v, want only target-2", page)
	}

	actionOnly := h.request(t, http.MethodGet, "/api/v1/iam/audit?action=test.pagination", "iam-admin", nil)
	iamStatus(t, actionOnly, http.StatusOK)
	page = iamDecode[IAMAuditPage](t, actionOnly)
	if page.Total != 5 || len(page.Items) != 5 {
		t.Fatalf("action filter = %+v, want five rows", page)
	}

	invalid := h.request(t, http.MethodGet, "/api/v1/iam/audit?cursor=not-a-cursor", "iam-admin", nil)
	iamCodeError(t, invalid, http.StatusBadRequest, "invalid_cursor")

	denied := h.request(t, http.MethodGet, "/api/v1/iam/audit", "iam-supervisor", nil)
	iamStatus(t, denied, http.StatusForbidden)
	_ = denied.Body.Close()

	developer := h.request(t, http.MethodGet, "/api/v1/iam/audit", "iam-developer", nil)
	iamStatus(t, developer, http.StatusOK)
	_ = developer.Body.Close()
}

// TestIAMAuditIsAppendOnly proves the trigger refuses UPDATE and DELETE even
// for the table owner, which is the application's role in this repository.
func TestIAMAuditIsAppendOnly(t *testing.T) {
	h := newIAMHarness(t)
	var id uuid.UUID
	if err := h.db.QueryRow(`
		INSERT INTO identity.iam_audit (org_id, actor_subject, action, target_type, target_id, after)
		VALUES ($1, 'audit-owner', 'test.append-only', 'subject', 'target', '{"subject":"target"}'::jsonb)
		RETURNING id`, testutil.OrgID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`UPDATE identity.iam_audit SET actor_subject='tampered' WHERE id=$1`, id); err == nil {
		t.Fatal("UPDATE on identity.iam_audit succeeded, want append-only error")
	}
	if _, err := h.db.Exec(`DELETE FROM identity.iam_audit WHERE id=$1`, id); err == nil {
		t.Fatal("DELETE on identity.iam_audit succeeded, want append-only error")
	}
	var actor string
	if err := h.db.QueryRow(`SELECT actor_subject FROM identity.iam_audit WHERE id=$1`, id).Scan(&actor); err != nil {
		t.Fatal(err)
	}
	if actor != "audit-owner" {
		t.Fatalf("audit row actor = %q, want the original value", actor)
	}
}
