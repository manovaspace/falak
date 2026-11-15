package entitlements_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/testutil"

	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
)

// TestModuleChangesWriteAuditRows covers the operator switch: the before/after
// state and the operator actor are recorded with each enable and disable.
func TestModuleChangesWriteAuditRows(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := testutil.OrgID

	if err := store.Disable(ctx, orgID, entitlements.ModuleInventory, "operator:tester"); err != nil {
		t.Fatal(err)
	}
	if err := store.Enable(ctx, orgID, entitlements.ModuleInventory, "operator:tester"); err != nil {
		t.Fatal(err)
	}

	var actor, action string
	var before, after []byte
	if err := db.QueryRow(`
		SELECT actor_subject, action, before, after
		FROM identity.iam_audit
		WHERE org_id=$1 AND target_type='module' AND target_id='inventory'
		ORDER BY created_at DESC, id DESC LIMIT 1`, orgID).
		Scan(&actor, &action, &before, &after); err != nil {
		t.Fatal(err)
	}
	if actor != "operator:tester" || action != "module.enabled" {
		t.Fatalf("latest module audit = %q/%q, want operator:tester/module.enabled", actor, action)
	}
	var beforeState, afterState struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(before, &beforeState); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(after, &afterState); err != nil {
		t.Fatal(err)
	}
	if beforeState.Enabled || !afterState.Enabled {
		t.Fatalf("module.enabled before/after = %+v / %+v, want false/true", beforeState, afterState)
	}

	var disabledRows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action='module.disabled' AND target_id='inventory'`, orgID).
		Scan(&disabledRows); err != nil {
		t.Fatal(err)
	}
	if disabledRows != 1 {
		t.Fatalf("module.disabled rows = %d, want 1", disabledRows)
	}
}

// TestStaffModuleChangesRecordReason covers the staff toggle: the reason given
// with EnableByStaff and DisableByStaff is written to the audit row's after state.
func TestStaffModuleChangesRecordReason(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := testutil.OrgID

	if err := store.DisableByStaff(ctx, orgID, entitlements.ModuleInventory, "staff:tester", "emergency pause"); err != nil {
		t.Fatal(err)
	}
	var after []byte
	if err := db.QueryRow(`
		SELECT after FROM identity.iam_audit
		WHERE org_id=$1 AND target_type='module' AND target_id='inventory' AND action='module.disabled'
		ORDER BY created_at DESC, id DESC LIMIT 1`, orgID).Scan(&after); err != nil {
		t.Fatal(err)
	}
	var state struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(after, &state); err != nil {
		t.Fatal(err)
	}
	if state.Reason != "emergency pause" {
		t.Fatalf("module.disabled reason = %q, want %q", state.Reason, "emergency pause")
	}
	if err := store.EnableByStaff(ctx, orgID, entitlements.ModuleInventory, "staff:tester", "restored"); err != nil {
		t.Fatal(err)
	}
}
