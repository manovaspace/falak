package imports_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/imports"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestImportsExternalIDIdempotency proves the unique (org, source, external id)
// key: an external id stored by an earlier batch is reported as already seen and
// never inserted a second time. A repeated idempotency key writes nothing.
func TestImportsExternalIDIdempotency(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := context.Background()
	orgID := uuid.New()
	prov := provisioning.NewStore(db, []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleImports}, "pilot")
	if err := prov.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("ProvisionOrg: %v", err)
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	sites, err := structure.NewPostgresStore(db).ListSites(orgCtx, true)
	if err != nil || len(sites) == 0 {
		t.Fatalf("ListSites: %v", err)
	}
	siteID := sites[0].ID
	store := imports.NewPostgresStore(db)

	first, err := store.CreateBatch(orgCtx, imports.CreateInput{
		IdempotencyKey: "day-1", ScopeKind: imports.ScopeSite, SiteID: &siteID, SourceKey: "csv_test",
		PeriodStart: "2026-12-01", PeriodEnd: "2026-12-01", CreatedBy: "importer",
		Lines: []imports.LineInput{{ExternalID: "ext-a"}, {ExternalID: "ext-b"}},
	})
	if err != nil || first.Created != 2 || first.Replayed {
		t.Fatalf("first batch = %+v, err %v; want 2 created", first, err)
	}

	second, err := store.CreateBatch(orgCtx, imports.CreateInput{
		IdempotencyKey: "day-1-again", ScopeKind: imports.ScopeSite, SiteID: &siteID, SourceKey: "csv_test",
		PeriodStart: "2026-12-01", PeriodEnd: "2026-12-01", CreatedBy: "importer",
		Lines: []imports.LineInput{{ExternalID: "ext-b"}, {ExternalID: "ext-c"}},
	})
	if err != nil {
		t.Fatalf("second batch: %v", err)
	}
	if second.Created != 1 || len(second.AlreadySeen) != 1 || second.AlreadySeen[0] != "ext-b" {
		t.Fatalf("second batch created=%d alreadySeen=%v, want 1 created and [ext-b] seen", second.Created, second.AlreadySeen)
	}

	replay, err := store.CreateBatch(orgCtx, imports.CreateInput{
		IdempotencyKey: "day-1", ScopeKind: imports.ScopeSite, SiteID: &siteID, SourceKey: "csv_test",
		PeriodStart: "2026-12-01", PeriodEnd: "2026-12-01", CreatedBy: "importer",
		Lines: []imports.LineInput{{ExternalID: "ext-z"}},
	})
	if err != nil || !replay.Replayed || replay.Batch.ID != first.Batch.ID || replay.Created != 0 {
		t.Fatalf("replay = %+v, err %v; want replayed existing batch with nothing created", replay, err)
	}

	batch, err := store.GetBatch(orgCtx, first.Batch.ID)
	if err != nil || len(batch.Lines) != 2 {
		t.Fatalf("GetBatch lines = %d, err %v; want 2", len(batch.Lines), err)
	}
}

// TestImportsReviewSkipIsFinal proves a skipped line cannot be accepted later,
// and that the batch becomes reviewed once no line is pending.
func TestImportsReviewSkipIsFinal(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := context.Background()
	orgID := uuid.New()
	prov := provisioning.NewStore(db, []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleImports}, "pilot")
	if err := prov.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("ProvisionOrg: %v", err)
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	sites, err := structure.NewPostgresStore(db).ListSites(orgCtx, true)
	if err != nil || len(sites) == 0 {
		t.Fatalf("ListSites: %v", err)
	}
	siteID := sites[0].ID
	store := imports.NewPostgresStore(db)

	created, err := store.CreateBatch(orgCtx, imports.CreateInput{
		IdempotencyKey: "review-1", ScopeKind: imports.ScopeSite, SiteID: &siteID, SourceKey: "csv_test",
		PeriodStart: "2026-12-01", PeriodEnd: "2026-12-01", CreatedBy: "importer",
		Lines: []imports.LineInput{{ExternalID: "r-1"}, {ExternalID: "r-2"}},
	})
	if err != nil {
		t.Fatalf("CreateBatch: %v", err)
	}
	batch, err := store.GetBatch(orgCtx, created.Batch.ID)
	if err != nil {
		t.Fatalf("GetBatch: %v", err)
	}
	skipped, err := store.ReviewLine(orgCtx, batch.ID, batch.Lines[0].ID, imports.ReviewInput{Action: imports.ActionSkip, ReviewedBy: "reviewer"})
	if err != nil || skipped.ReviewState != imports.ReviewSkipped {
		t.Fatalf("skip = %+v, err %v", skipped, err)
	}
	if _, err := store.ReviewLine(orgCtx, batch.ID, batch.Lines[0].ID, imports.ReviewInput{Action: imports.ActionAcceptAsDraft, ReviewedBy: "reviewer"}); !errors.Is(err, imports.ErrLineAlreadyReviewed) {
		t.Fatalf("accept after skip err = %v, want ErrLineAlreadyReviewed", err)
	}

	matchID := uuid.New()
	if _, err := store.ReviewLine(orgCtx, batch.ID, batch.Lines[1].ID, imports.ReviewInput{Action: imports.ActionMatch, MatchedRecordID: &matchID, ReviewedBy: "reviewer"}); err != nil {
		t.Fatalf("match: %v", err)
	}
	after, err := store.GetBatch(orgCtx, batch.ID)
	if err != nil || after.Status != imports.BatchReviewed {
		t.Fatalf("batch status = %q, err %v; want reviewed", after.Status, err)
	}
}
