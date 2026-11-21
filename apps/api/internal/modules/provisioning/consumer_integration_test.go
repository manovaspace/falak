package provisioning

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
	"github.com/manovaspace/orbit-kit/messagebus/inproc"
)

// TestOrgCreatedOverTheInprocBus is the end-to-end path: an auth.org.created
// envelope published on the bus reaches the consumer, which seeds the roles,
// the default entitlements and the provisioning row.
func TestOrgCreatedOverTheInprocBus(t *testing.T) {
	db, store := openProvisioningStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bus := inproc.New(messagebus.Config{})
	t.Cleanup(func() { _ = bus.Close() })
	consumer := NewConsumer(bus, store, testLogger())
	if err := consumer.Start(ctx); err != nil {
		t.Fatalf("start consumer: %v", err)
	}

	orgID := uuid.New()
	envelope := testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{OrgID: orgID.String(), Name: "New Cafe"})
	if err := bus.Publish(ctx, SubjectOrgCreated, envelope); err != nil {
		t.Fatalf("publish auth.org.created: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		provisioned, err := store.Provisioned(ctx, orgID)
		if err != nil {
			t.Fatalf("read provisioning state: %v", err)
		}
		if provisioned {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("org.created event was not provisioned before the deadline")
		}
		time.Sleep(10 * time.Millisecond)
	}

	counts := provisioningCounts(t, db, orgID)
	if counts.roles != len(systemRoleKeys()) {
		t.Fatalf("roles = %d, want %d", counts.roles, len(systemRoleKeys()))
	}
	if counts.entitlements != 2 {
		t.Fatalf("entitlements = %d, want inventory and finance", counts.entitlements)
	}
	if counts.orgs != 1 {
		t.Fatalf("provisioning rows = %d, want 1", counts.orgs)
	}
}
