package entitlements_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
)

// TestModuleChangesWriteAuditRows covers the operator switch: the before/after
// state and the operator actor are recorded with each enable and disable.
func TestModuleChangesWriteAuditRows(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := config.DefaultOrganizationID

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
