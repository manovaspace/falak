package provisioning

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

// TestProvisionOrgWithMetadataCreatedReportsTheFirstCall proves that only the
// call which creates the provisioning row reports created, so a retry never
// treats an organization as new.
func TestProvisionOrgWithMetadataCreatedReportsTheFirstCall(t *testing.T) {
	_, store := openProvisioningStore(t)
	ctx := context.Background()
	orgID := uuid.New()

	created, err := store.ProvisionOrgWithMetadataCreated(ctx, orgID, "Acme Co", "acme")
	if err != nil {
		t.Fatalf("first provision: %v", err)
	}
	if !created {
		t.Fatal("first provision must report created")
	}
	created, err = store.ProvisionOrgWithMetadataCreated(ctx, orgID, "Acme Co", "acme")
	if err != nil {
		t.Fatalf("second provision: %v", err)
	}
	if created {
		t.Fatal("replayed provision must not report created")
	}
	org, err := store.GetOrg(ctx, orgID)
	if err != nil {
		t.Fatalf("get org: %v", err)
	}
	if org.Name != "Acme Co" || org.Slug != "acme" {
		t.Fatalf("org = %+v", org)
	}
}
