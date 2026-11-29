package inventory

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestLocationRequiresExactlyOneSite(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	ctx := testContext()
	store := newTestStore(db)
	siteStore := structure.NewPostgresStore(db)
	defaultSiteID := ensureDefaultSite(t, ctx, db)

	// 1. Missing site_id fails.
	if _, err := store.SaveLocation(ctx, uuid.Nil, models.LocationInput{
		Code:   "NO-SITE",
		NameFA: "بدون مرکز",
		Type:   "STORAGE",
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("SaveLocation without site_id = %v, want ErrInvalid", err)
	}

	// 2. Unknown or cross-tenant site_id fails.
	otherCtx := tenancy.WithOrg(context.Background(), uuid.New())
	otherSite, err := siteStore.CreateSite(otherCtx, structure.CreateSiteInput{Name: "سازمان دیگر", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("create cross-org site: %v", err)
	}
	if _, err := store.SaveLocation(ctx, uuid.Nil, models.LocationInput{
		SiteID: otherSite.ID,
		Code:   "X-ORG-LOC",
		NameFA: "سایت نامعتبر",
		Type:   "STORAGE",
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("SaveLocation with cross-org site_id = %v, want ErrInvalid", err)
	}

	// 3. Valid parent location enforces matching site_id across the subtree.
	salman, err := siteStore.CreateSite(ctx, structure.CreateSiteInput{Name: "سلمان", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("CreateSite: %v", err)
	}
	parent, err := store.SaveLocation(ctx, uuid.Nil, models.LocationInput{
		SiteID: salman.ID,
		Code:   "SAL-ROOT",
		NameFA: "انبار سلمان",
		Type:   "STORE",
	})
	if err != nil {
		t.Fatalf("SaveLocation root: %v", err)
	}
	if parent.SiteID != salman.ID {
		t.Fatalf("saved root site_id = %s, want %s", parent.SiteID, salman.ID)
	}
	if _, err := store.SaveLocation(ctx, uuid.Nil, models.LocationInput{
		SiteID:   defaultSiteID,
		ParentID: &parent.ID,
		Code:     "SAL-SUB",
		NameFA:   "سردخانه سلمان",
		Type:     "STORAGE",
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("child location with mismatched site_id = %v, want ErrInvalid", err)
	}

	child, err := store.SaveLocation(ctx, uuid.Nil, models.LocationInput{
		SiteID:   salman.ID,
		ParentID: &parent.ID,
		Code:     "SAL-SUB",
		NameFA:   "سردخانه سلمان",
		Type:     "STORAGE",
	})
	if err != nil || child.SiteID != salman.ID {
		t.Fatalf("child SaveLocation = (%+v, %v), want site_id %s", child, err, salman.ID)
	}
}
