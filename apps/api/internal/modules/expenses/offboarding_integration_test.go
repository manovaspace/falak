package expenses

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestOffboardingDraftsAreBillDraftsOnly proves that the member offboarding
// checklist and draft handover treat only bill drafts (type 'out') as draft
// items. An asset-sale draft (type 'in', source_type 'asset_disposal') owned by
// the same member must not be listed, and handing it over must be refused with
// ErrOffboardingItemNotFound, leaving its owner unchanged.
func TestOffboardingDraftsAreBillDraftsOnly(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	store := NewPostgresStore(db, nil)

	const leaver = "offb-leaver"
	const successor = "offb-successor"

	billDraftID := uuid.New()
	title := "پیش‌نویس هزینه"
	if err := store.InsertDraft(ctx, DraftInsert{
		ID:              billDraftID.String(),
		Title:           &title,
		Step:            1,
		UploaderSubject: leaver,
	}); err != nil {
		t.Fatalf("insert bill draft: %v", err)
	}

	disposalDraftID := uuid.New()
	if _, err := db.ExecContext(ctx, `
		INSERT INTO expenses.expenses (
			id, org_id, type, record_status, title, currency_code, denomination_code,
			source_module, source_type, source_id, source_version, draft_step, uploader_subject
		) VALUES (
			$1, $2, 'in', 'draft', 'فروش دارایی', 'IRR', 'toman',
			'assets', 'asset_disposal', $3, 1, 1, $4
		)`, disposalDraftID, testutil.OrgID, uuid.New(), leaver,
	); err != nil {
		t.Fatalf("insert asset disposal draft: %v", err)
	}

	drafts, err := store.ListMemberOpenDrafts(ctx, leaver)
	if err != nil {
		t.Fatalf("list member open drafts: %v", err)
	}
	if len(drafts) != 1 || drafts[0].ID != billDraftID {
		t.Fatalf("checklist drafts = %+v, want only bill draft %s", drafts, billDraftID)
	}

	err = store.HandoverDraft(ctx, disposalDraftID, leaver, successor, "offb-admin")
	if !errors.Is(err, ErrOffboardingItemNotFound) {
		t.Fatalf("handover asset disposal draft error = %v, want ErrOffboardingItemNotFound", err)
	}
	var owner string
	if err := db.QueryRowContext(ctx,
		`SELECT uploader_subject FROM expenses.expenses WHERE org_id = $1 AND id = $2`,
		testutil.OrgID, disposalDraftID,
	).Scan(&owner); err != nil {
		t.Fatalf("read disposal draft owner: %v", err)
	}
	if owner != leaver {
		t.Fatalf("disposal draft owner = %q after refused handover, want %q", owner, leaver)
	}

	if err := store.HandoverDraft(ctx, billDraftID, leaver, successor, "offb-admin"); err != nil {
		t.Fatalf("handover bill draft: %v", err)
	}
	drafts, err = store.ListMemberOpenDrafts(ctx, successor)
	if err != nil {
		t.Fatalf("list successor open drafts: %v", err)
	}
	if len(drafts) != 1 || drafts[0].ID != billDraftID {
		t.Fatalf("successor drafts = %+v, want bill draft %s", drafts, billDraftID)
	}
}
