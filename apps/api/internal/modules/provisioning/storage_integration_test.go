package provisioning

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestStorageInitializationOnlyForNewOrganizations(t *testing.T) {
	db, store := openProvisioningStore(t)
	lifecycle := storageobjects.New(db, nil, nil)
	store.WithStorageInitializer(lifecycle)
	ctx := context.Background()

	if err := store.ProvisionOrg(ctx, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	newOrg := uuid.New()
	if err := store.ProvisionOrg(ctx, newOrg); err != nil {
		t.Fatal(err)
	}
	if initialized, err := lifecycle.Initialized(tenancy.WithOrg(ctx, newOrg)); !initialized || err != nil {
		t.Fatalf("new organization initialized = %t, %v", initialized, err)
	}
	if err := store.ProvisionOrg(ctx, newOrg); err != nil {
		t.Fatal(err)
	}

	// The migration seed already represents a tenant with possible legacy objects.
	if err := store.ProvisionOrg(ctx, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	if initialized, err := lifecycle.Initialized(tenancy.WithOrg(ctx, testutil.OrgID)); initialized || err != nil {
		t.Fatalf("existing organization initialized = %t, %v", initialized, err)
	}
}

type failedStorageInitializer struct{}

func (failedStorageInitializer) InitializeTx(context.Context, *sql.Tx, int32) error {
	return errors.New("storage initialization unavailable")
}

func TestStorageInitializationFailureRollsBackProvisioning(t *testing.T) {
	db, store := openProvisioningStore(t)
	store.WithStorageInitializer(failedStorageInitializer{})
	orgID := uuid.New()
	if err := store.ProvisionOrg(context.Background(), orgID); err == nil {
		t.Fatal("provisioning accepted failed storage initialization")
	}
	var exists bool
	if err := db.QueryRowContext(context.Background(), `SELECT EXISTS (SELECT 1 FROM provisioning.orgs WHERE org_id = $1)`, orgID).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("failed storage initialization committed provisioning")
	}
}
