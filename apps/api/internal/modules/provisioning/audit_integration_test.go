package provisioning

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
)

// TestProvisionOrgWritesOneAuditRow proves an auth.org.created action records
// the operator actor, the organization target and the provisioned modules,
// and that replaying the same event does not append a duplicate row.
func TestProvisionOrgWritesOneAuditRow(t *testing.T) {
	db, store := openProvisioningStore(t)
	orgID := uuid.New()

	if err := store.ProvisionOrg(context.Background(), orgID); err != nil {
		t.Fatal(err)
	}
	if err := store.ProvisionOrg(context.Background(), orgID); err != nil {
		t.Fatal(err)
	}

	var actor, targetType string
	var after []byte
	if err := db.QueryRow(`
		SELECT actor_subject, target_type, after
		FROM identity.iam_audit
		WHERE org_id=$1 AND action=$2 AND target_id=$3`,
		orgID, identity.AuditActionOrgProvisioned, orgID.String()).
		Scan(&actor, &targetType, &after); err != nil {
		t.Fatal(err)
	}
	if actor != identity.AuditActorSystemAuthEvent || targetType != "org" {
		t.Fatalf("org.provisioned actor/target = %q/%q", actor, targetType)
	}
	var snapshot struct {
		Source  string   `json:"source"`
		Modules []string `json:"modules"`
	}
	if err := json.Unmarshal(after, &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.Source != eventSource || len(snapshot.Modules) != 2 {
		t.Fatalf("org.provisioned after = %+v", snapshot)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action=$2`, orgID, identity.AuditActionOrgProvisioned).
		Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("org.provisioned rows = %d, want 1 after a replay", count)
	}
}

// TestRemoveSubjectAssignmentsWritesOneAuditRow covers a membership removal:
// the assignments removed by the consumer are recorded with the system actor,
// and an empty replay writes nothing.
func TestRemoveSubjectAssignmentsWritesOneAuditRow(t *testing.T) {
	db, store := openProvisioningStore(t)
	orgID := uuid.New()
	subject := "audit-membership-subject"
	insertAssignment(t, db, orgID, subject, "staff")

	if _, err := store.RemoveSubjectAssignments(context.Background(), orgID, subject); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RemoveSubjectAssignments(context.Background(), orgID, subject); err != nil {
		t.Fatal(err)
	}

	var actor, targetType string
	var before []byte
	if err := db.QueryRow(`
		SELECT actor_subject, target_type, before
		FROM identity.iam_audit
		WHERE org_id=$1 AND action=$2 AND target_id=$3`,
		orgID, identity.AuditActionAssignmentsRemoved, subject).
		Scan(&actor, &targetType, &before); err != nil {
		t.Fatal(err)
	}
	if actor != identity.AuditActorSystemAuthEvent || targetType != "subject" {
		t.Fatalf("assignments.removed actor/target = %q/%q", actor, targetType)
	}
	var snapshot struct {
		Assignments []identity.AssignmentEntry `json:"assignments"`
	}
	if err := json.Unmarshal(before, &snapshot); err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Assignments) != 1 || snapshot.Assignments[0].Role != "staff" || snapshot.Assignments[0].Subject != subject {
		t.Fatalf("assignments.removed before = %+v", snapshot)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action=$2`, orgID, identity.AuditActionAssignmentsRemoved).
		Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("assignments.removed rows = %d, want 1 after an empty replay", count)
	}
}
