package entitlements_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

// TestRecordStaffAuditWritesOneRowForTheOrganization proves a staff action lands
// in the platform audit of the organization it names, with the staff actor.
func TestRecordStaffAuditWritesOneRowForTheOrganization(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := context.Background()
	orgID := uuid.New()
	store := entitlements.NewPostgresStore(db)

	if err := store.RecordStaffAudit(ctx, orgID, iamaudit.Entry{
		ActorSubject: "staff:test-admin",
		Action:       iamaudit.ActionStaffTenantCreate,
		TargetType:   "org",
		TargetID:     orgID.String(),
		After:        map[string]any{"slug": "acme"},
		Reason:       "onboarding",
	}); err != nil {
		t.Fatalf("record staff audit: %v", err)
	}
	var count int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM identity.iam_audit
		WHERE org_id=$1 AND action=$2 AND actor_subject=$3 AND reason=$4`,
		orgID, iamaudit.ActionStaffTenantCreate, "staff:test-admin", "onboarding").Scan(&count); err != nil {
		t.Fatalf("count audit rows: %v", err)
	}
	if count != 1 {
		t.Fatalf("audit rows = %d, want 1", count)
	}
}
