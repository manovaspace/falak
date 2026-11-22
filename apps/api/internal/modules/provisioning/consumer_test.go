package provisioning

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

type fakeEventStore struct {
	provisioned    []uuid.UUID
	provisionCalls []provisionCall
	updateCalls    []updateMetadataCall
	removals       []removalCall
	provisionErr   error
	removeErr      error
	tierCalls      []tierCall
	tierGranted    bool
	tierErr        error
}

type tierCall struct {
	orgID   uuid.UUID
	subject string
	tier    string
}

type provisionCall struct {
	orgID uuid.UUID
	name  string
	slug  string
}

type updateMetadataCall struct {
	orgID uuid.UUID
	name  string
	slug  string
}

type removalCall struct {
	orgID   uuid.UUID
	subject string
}

func (f *fakeEventStore) ProvisionOrg(_ context.Context, orgID uuid.UUID) error {
	return f.ProvisionOrgWithMetadata(context.Background(), orgID, "", "")
}

func (f *fakeEventStore) ProvisionOrgWithMetadata(_ context.Context, orgID uuid.UUID, name, slug string) error {
	if f.provisionErr != nil {
		return f.provisionErr
	}
	f.provisioned = append(f.provisioned, orgID)
	f.provisionCalls = append(f.provisionCalls, provisionCall{orgID: orgID, name: name, slug: slug})
	return nil
}

func (f *fakeEventStore) UpdateOrgMetadata(_ context.Context, orgID uuid.UUID, name, slug string) error {
	f.updateCalls = append(f.updateCalls, updateMetadataCall{orgID: orgID, name: name, slug: slug})
	return nil
}

func (f *fakeEventStore) RemoveSubjectAssignments(_ context.Context, orgID uuid.UUID, subject string) (Removal, error) {
	if f.removeErr != nil {
		return Removal{}, f.removeErr
	}
	f.removals = append(f.removals, removalCall{orgID: orgID, subject: subject})
	return Removal{Scoped: 1}, nil
}

func (f *fakeEventStore) GrantTierRole(_ context.Context, orgID uuid.UUID, subject, tier string) (bool, error) {
	if f.tierErr != nil {
		return false, f.tierErr
	}
	f.tierCalls = append(f.tierCalls, tierCall{orgID: orgID, subject: subject, tier: tier})
	return f.tierGranted, nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func testEnvelope(t *testing.T, subject string, payload any) messagebus.Envelope {
	t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return messagebus.Envelope{
		ID:            uuid.NewString(),
		Type:          subject,
		Timestamp:     time.Now().UTC(),
		CorrelationID: uuid.NewString(),
		Payload:       data,
		Metadata:      map[string]string{"version": "1"},
	}
}

func TestOrgCreatedProvisionsTheOrganization(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()

	env := testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{OrgID: orgID.String(), Name: "Cafe"})
	if err := consumer.handleOrgCreated(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.provisioned) != 1 || store.provisioned[0] != orgID {
		t.Fatalf("provisioned = %v, want [%s]", store.provisioned, orgID)
	}
}

func TestMembershipAddedOnlyLogs(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()

	env := testEnvelope(t, SubjectMembershipAdded, membershipPayload{
		OrgID: orgID.String(), UserID: "orbit-user", Status: "active",
	})
	if err := consumer.handleMembershipAdded(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.removals) != 0 || len(store.provisioned) != 0 {
		t.Fatalf("membership.added changed state: removals=%v provisioned=%v", store.removals, store.provisioned)
	}
}

func TestMembershipRemovedAndSuspendedRemoveAssignments(t *testing.T) {
	for _, test := range []struct {
		name    string
		subject string
		handle  func(*Consumer, context.Context, messagebus.Envelope) error
	}{
		{"removed", SubjectMembershipRemoved, (*Consumer).handleMembershipRemoved},
		{"suspended", SubjectMembershipSuspended, (*Consumer).handleMembershipSuspended},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeEventStore{}
			consumer := NewConsumer(nil, store, testLogger())
			orgID := uuid.New()
			env := testEnvelope(t, test.subject, membershipPayload{
				OrgID: orgID.String(), UserID: "orbit-user", Status: test.name,
			})
			if err := test.handle(consumer, context.Background(), env); err != nil {
				t.Fatal(err)
			}
			if len(store.removals) != 1 {
				t.Fatalf("removals = %v, want one", store.removals)
			}
			if store.removals[0].orgID != orgID || store.removals[0].subject != "orbit-user" {
				t.Fatalf("removal = %+v, want the payload's org and subject", store.removals[0])
			}
		})
	}
}

// TestMalformedEventsAreAcknowledged proves a payload the consumer can never
// understand is dropped instead of being retried forever.
func TestMalformedEventsAreAcknowledged(t *testing.T) {
	orgID := uuid.New()
	validMembership := membershipPayload{OrgID: orgID.String(), UserID: "orbit-user", Status: "active"}

	cases := []struct {
		name   string
		handle func(*Consumer, context.Context, messagebus.Envelope) error
		env    func() messagebus.Envelope
	}{
		{
			name:   "org created invalid json",
			handle: (*Consumer).handleOrgCreated,
			env: func() messagebus.Envelope {
				return messagebus.Envelope{ID: uuid.NewString(), Type: SubjectOrgCreated, Payload: json.RawMessage(`{`), Metadata: map[string]string{"version": "1"}}
			},
		},
		{
			name:   "org created missing org id",
			handle: (*Consumer).handleOrgCreated,
			env: func() messagebus.Envelope {
				return testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{Name: "Cafe"})
			},
		},
		{
			name:   "org created invalid org id",
			handle: (*Consumer).handleOrgCreated,
			env: func() messagebus.Envelope {
				return testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{OrgID: "not-a-uuid"})
			},
		},
		{
			name:   "unsupported version",
			handle: (*Consumer).handleOrgCreated,
			env: func() messagebus.Envelope {
				return withVersion(testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{OrgID: orgID.String()}), "2")
			},
		},
		{
			name:   "membership added invalid json",
			handle: (*Consumer).handleMembershipAdded,
			env: func() messagebus.Envelope {
				return messagebus.Envelope{ID: uuid.NewString(), Type: SubjectMembershipAdded, Payload: json.RawMessage(`[`), Metadata: map[string]string{"version": "1"}}
			},
		},
		{
			name:   "membership removed without user id",
			handle: (*Consumer).handleMembershipRemoved,
			env: func() messagebus.Envelope {
				return testEnvelope(t, SubjectMembershipRemoved, membershipPayload{OrgID: orgID.String()})
			},
		},
		{
			name:   "membership suspended invalid org id",
			handle: (*Consumer).handleMembershipSuspended,
			env: func() messagebus.Envelope {
				return testEnvelope(t, SubjectMembershipSuspended, membershipPayload{OrgID: "bad", UserID: "orbit-user"})
			},
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeEventStore{}
			consumer := NewConsumer(nil, store, testLogger())
			if err := test.handle(consumer, context.Background(), test.env()); err != nil {
				t.Fatalf("malformed event returned an error: %v", err)
			}
			if len(store.provisioned) != 0 || len(store.removals) != 0 {
				t.Fatalf("malformed event changed state: provisioned=%v removals=%v", store.provisioned, store.removals)
			}
		})
	}

	// Sanity check that the shared membership fixture itself is valid.
	if err := NewConsumer(nil, &fakeEventStore{}, testLogger()).handleMembershipAdded(context.Background(), testEnvelope(t, SubjectMembershipAdded, validMembership)); err != nil {
		t.Fatal(err)
	}
}

func TestTransientErrorsAreReturnedForRetry(t *testing.T) {
	orgID := uuid.New()
	env := testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{OrgID: orgID.String()})

	store := &fakeEventStore{provisionErr: errors.New("database unavailable")}
	if err := NewConsumer(nil, store, testLogger()).handleOrgCreated(context.Background(), env); err == nil {
		t.Fatal("provisioning failure was not returned")
	}

	removeEnv := testEnvelope(t, SubjectMembershipRemoved, membershipPayload{OrgID: orgID.String(), UserID: "orbit-user"})
	store = &fakeEventStore{removeErr: errors.New("database unavailable")}
	if err := NewConsumer(nil, store, testLogger()).handleMembershipRemoved(context.Background(), removeEnv); err == nil {
		t.Fatal("assignment removal failure was not returned")
	}
}

func TestEnvelopeIDIsHandledOnce(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	env := testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{OrgID: uuid.NewString()})
	handle := consumer.idempotent(consumer.handleOrgCreated)

	for i := 0; i < 2; i++ {
		if err := handle(context.Background(), env); err != nil {
			t.Fatal(err)
		}
	}
	if len(store.provisioned) != 1 {
		t.Fatalf("provisioned %d times, want one", len(store.provisioned))
	}
}

func withVersion(env messagebus.Envelope, version string) messagebus.Envelope {
	metadata := make(map[string]string, len(env.Metadata)+1)
	for key, value := range env.Metadata {
		metadata[key] = value
	}
	metadata["version"] = version
	env.Metadata = metadata
	return env
}

func TestOwnerMembershipAddedGrantsTheOwnerRole(t *testing.T) {
	store := &fakeEventStore{tierGranted: true}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()

	env := testEnvelope(t, SubjectMembershipAdded, membershipPayload{
		OrgID: orgID.String(), UserID: "creator", Status: "active", Role: "owner",
	})
	if err := consumer.handleMembershipAdded(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.tierCalls) != 1 || store.tierCalls[0] != (tierCall{orgID: orgID, subject: "creator", tier: "owner"}) {
		t.Fatalf("tier calls = %+v, want one owner grant for creator in %s", store.tierCalls, orgID)
	}
}

func TestAdminMembershipAddedGrantsTheAdminRole(t *testing.T) {
	store := &fakeEventStore{tierGranted: true}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()

	env := testEnvelope(t, SubjectMembershipAdded, membershipPayload{
		OrgID: orgID.String(), UserID: "manager", Status: "active", Role: "admin",
	})
	if err := consumer.handleMembershipAdded(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.tierCalls) != 1 || store.tierCalls[0] != (tierCall{orgID: orgID, subject: "manager", tier: "admin"}) {
		t.Fatalf("tier calls = %+v, want one admin grant for manager in %s", store.tierCalls, orgID)
	}
}

// A second owner is not refused: the tier is the source of the role, so every
// active owner membership reaches the store. The store makes a repeat a no-op.
func TestSecondOwnerMembershipAddedAlsoReachesTheStore(t *testing.T) {
	store := &fakeEventStore{tierGranted: true}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()

	for _, subject := range []string{"first-owner", "second-owner"} {
		env := testEnvelope(t, SubjectMembershipAdded, membershipPayload{
			OrgID: orgID.String(), UserID: subject, Status: "active", Role: "owner",
		})
		if err := consumer.handleMembershipAdded(context.Background(), env); err != nil {
			t.Fatal(err)
		}
	}
	if len(store.tierCalls) != 2 || store.tierCalls[1].subject != "second-owner" {
		t.Fatalf("tier calls = %+v, want a grant for both owners", store.tierCalls)
	}
}

func TestMembershipAddedWithoutAnActiveOwnerOrAdminTierGrantsNothing(t *testing.T) {
	for _, payload := range []membershipPayload{
		{UserID: "member", Status: "active", Role: "member"},
		{UserID: "legacy", Status: "active"},
		{UserID: "invited-owner", Status: "invited", Role: "owner"},
		{UserID: "suspended-owner", Status: "suspended", Role: "owner"},
		{UserID: "invited-admin", Status: "invited", Role: "admin"},
	} {
		store := &fakeEventStore{tierGranted: true}
		consumer := NewConsumer(nil, store, testLogger())
		payload.OrgID = uuid.NewString()
		env := testEnvelope(t, SubjectMembershipAdded, payload)
		if err := consumer.handleMembershipAdded(context.Background(), env); err != nil {
			t.Fatal(err)
		}
		if len(store.tierCalls) != 0 {
			t.Fatalf("%+v granted a role: %+v", payload, store.tierCalls)
		}
	}
}

func TestTierRoleErrorsAreReturnedForRetry(t *testing.T) {
	store := &fakeEventStore{tierErr: errors.New("db down")}
	consumer := NewConsumer(nil, store, testLogger())
	env := testEnvelope(t, SubjectMembershipAdded, membershipPayload{
		OrgID: uuid.NewString(), UserID: "creator", Status: "active", Role: "owner",
	})
	if err := consumer.handleMembershipAdded(context.Background(), env); err == nil {
		t.Fatal("a failed role grant was acknowledged instead of retried")
	}
}

func TestOrgCreatedPersistsNameAndSlug(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()
	env := testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{
		OrgID: orgID.String(),
		Name:  "Test Organization",
		Slug:  "test-org",
	})
	if err := consumer.handleOrgCreated(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.provisionCalls) != 1 {
		t.Fatalf("provision calls count = %d, want 1", len(store.provisionCalls))
	}
	call := store.provisionCalls[0]
	if call.orgID != orgID || call.name != "Test Organization" || call.slug != "test-org" {
		t.Fatalf("call = %+v, want org=%s name='Test Organization' slug='test-org'", call, orgID)
	}
}

func TestOrgUpdatedUpdatesNameAndSlug(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()
	env := testEnvelope(t, SubjectOrgRenamed, orgUpdatedPayload{
		OrgID: orgID.String(),
		Name:  "New Org Name",
		Slug:  "new-slug",
	})
	if err := consumer.handleOrgUpdated(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.updateCalls) != 1 {
		t.Fatalf("update calls count = %d, want 1", len(store.updateCalls))
	}
	call := store.updateCalls[0]
	if call.orgID != orgID || call.name != "New Org Name" || call.slug != "new-slug" {
		t.Fatalf("call = %+v, want org=%s name='New Org Name' slug='new-slug'", call, orgID)
	}
}
