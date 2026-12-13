package app

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestPlanStorageUsesImportedRegistryAndMeteringBaseline(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	counter := PlanUsages()[planlimits.MeterStorageBytes]
	legacy := expenses.NewPostgresStore(db, nil)
	draftID := uuid.New()
	if err := legacy.InsertDraft(ctx, expenses.DraftInsert{ID: draftID.String(), UploaderSubject: "storage-test", Step: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.AddAttachment(ctx, expenses.AttachmentInsert{
		ID: uuid.New(), OwnerType: expenses.AttachmentOwnerEntry, OwnerID: draftID,
		Kind: expenses.AttachmentKindReceipt, ObjectKey: "legacy/receipt.pdf", OriginalFilename: "receipt.pdf",
		MediaType: "application/pdf", SizeBytes: 3, CreatedBySubject: "storage-test",
	}, true); err != nil {
		t.Fatal(err)
	}
	if used, err := counter(ctx, db, testutil.OrgID); used != 3 || err != nil {
		t.Fatalf("legacy storage = %d, %v", used, err)
	}
	lifecycle := storageobjects.New(db, nil, nil).WithMeter(storageMeter{})
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	_, err = lifecycle.ImportTx(ctx, tx, "legacy/receipt.pdf", storageobjects.Upload{
		OperationID: "import:receipt", InputFingerprint: strings.Repeat("a", 64),
		SourceModule: "expenses", ResourceType: "attachment", ResourceID: "receipt",
		Filename: "receipt.pdf", MediaType: "application/pdf", SHA256: strings.Repeat("a", 64), SizeBytes: 7,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := lifecycle.InitializeTx(ctx, tx, 1); err != nil {
		t.Fatal(err)
	}
	if used, err := counter(ctx, tx, testutil.OrgID); used != 7 || err != nil {
		t.Fatalf("transaction registry storage = %d, %v", used, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if used, err := counter(ctx, db, testutil.OrgID); used != 7 || err != nil {
		t.Fatalf("committed registry storage = %d, %v", used, err)
	}
	var projected int64
	if err := db.QueryRowContext(ctx, `SELECT value FROM metering.org_usage_projections WHERE org_id = $1 AND meter = $2`, testutil.OrgID, metering.MeterStorageBytes).Scan(&projected); err != nil {
		t.Fatal(err)
	}
	if projected != 7 {
		t.Fatalf("storage projection = %d", projected)
	}
}

// Verify the initializer port accepts the service without depending on provider storage.
var _ interface {
	InitializeTx(context.Context, *sql.Tx, int32) error
} = (*storageobjects.Service)(nil)
