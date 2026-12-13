package storageinventory

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/itemlogos"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ModuleSources composes source-owned inventory ports without cross-module SQL.
type ModuleSources struct {
	Expenses  *expenses.PostgresStore
	Branding  *branding.Store
	Inventory *inventory.PostgresStore
	Logos     itemlogos.Store
}

func NewModuleSources(db *sql.DB, objects storage.ObjectStore) ModuleSources {
	return ModuleSources{Expenses: expenses.NewPostgresStore(db, nil), Branding: branding.NewStore(db, objects), Inventory: inventory.NewPostgresStore(db, nil), Logos: itemlogos.NewStore(db, objects, nil, nil)}
}

func (s ModuleSources) References(ctx context.Context) ([]Reference, error) {
	attachments, err := s.Expenses.ListStorageObjects(ctx)
	if err != nil {
		return nil, err
	}
	refs := make([]Reference, 0, len(attachments)+2)
	for _, a := range attachments {
		refs = append(refs, Reference{Key: a.ObjectKey, Module: "expenses", ResourceType: a.ResourceType, ResourceID: a.ResourceID, Filename: a.Filename, MediaType: a.MediaType, RecordedBytes: a.SizeBytes, RecordedSHA256: a.SHA256})
	}
	assets, err := s.Branding.ListStorageObjects(ctx)
	if err != nil {
		return nil, err
	}
	for _, a := range assets {
		refs = append(refs, Reference{Key: a.ObjectKey, Module: "branding", ResourceType: string(a.Kind), ResourceID: tenancy.MustOrg(ctx).String()})
	}
	logos, err := s.Logos.ListStorageObjects(ctx)
	if err != nil {
		return nil, err
	}
	for _, a := range logos {
		refs = append(refs, logoReference(a.ObjectKey, a.Slug))
	}
	return refs, nil
}
func (s ModuleSources) LogoSlugs(ctx context.Context) ([]string, error) {
	return s.Inventory.ListItemLogoSlugs(ctx)
}
